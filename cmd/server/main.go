package main

import (
	
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	// "background-job-service/internal/application/event"
	"background-job-service/internal/application/service"
	"background-job-service/internal/infrastructure/config"
	"background-job-service/internal/infrastructure/external"
	"background-job-service/internal/infrastructure/persistence/postgres"
	"background-job-service/internal/infrastructure/persistence/redis"
	"background-job-service/internal/interface/http/handler"
	"background-job-service/internal/interface/http/middleware"
	"background-job-service/internal/interface/http/router"
	"background-job-service/internal/interface/http/server"
	"background-job-service/pkg/database"

	
)

func main(){
	cfg , err := config.Load()

	if err != nil {
		log.Fatalf("Failed to load config: %v" , err)
	}

	db, err := database.NewPostgresConnection(cfg.Database)
	if err != nil {
		log.Fatalf("Failed to connect to DB Postgres: %v", err)
	}

	defer db.Close()

	redisClient, err := database.NewRedisConnection(cfg.Redis)
	if err != nil {
		log.Fatalf("Failed to connect to Redis: %v", err)
	}
	defer redisClient.Close()

	jobRepo := postgres.NewJobRepositoryImpl(db)
	userRepo := postgres.NewUserRepositoryImpl(db)
	executionRepo := postgres.NewExecutionRepositoryImpl(db)
	cacheRepo := redis.NewCacheRepositoryImpl(redisClient)

	httpClient := external.NewHTTPClient(30*time.Second)

	jobService := service.NewJobApplicationService(jobRepo, userRepo, executionRepo,cacheRepo)

	executorService ,err := service.NewJobExecutorService(
		userRepo,
		jobRepo,
		executionRepo,
		cacheRepo,
		httpClient,
		cfg.Server.LogFilePath,
	)

	if err != nil {
		log.Fatalf("Failed to initial executor service: %v" , err)

	}

	defer executorService.Close()

	schedulerService := service.NewJobSchedulerService(executorService,jobRepo)

	// eventDispatcher := event.NewEventDispatcher()
	// eventHandler := event.NewJobEventHandler()
	// eventDispatcher.AddHandler(eventHandler)

	jobHandler := handler.NewJobHandler(jobService)
	executionHandler := handler.NewExecutionHandler(executorService)

	authMiddleware := middleware.NewAuthMiddleware()
	roleMiddleware := middleware.NewRoleCheckMiddleware()

		// Initialize router and server
	appRouter := router.NewRouter(jobHandler, executionHandler, authMiddleware, roleMiddleware)
	httpServer := server.NewHTTPServer(cfg.Server.Port, appRouter)

	// Start scheduler
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	if err := schedulerService.Start(ctx); err != nil {
		log.Fatalf("Failed to start scheduler: %v", err)
	}

	// Start HTTP server in goroutine
	go func() {
		if err := httpServer.Start(); err != nil {
			log.Fatalf("HTTP server failed: %v", err)
		}
	}()

	log.Printf("Background Job Service started successfully on port %d", cfg.Server.Port)
	log.Println("Scheduler is running...")

	// Wait for interrupt signal
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	log.Println("Shutting down Background Job Service...")

	// Graceful shutdown
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()

	// Stop scheduler
	if err := schedulerService.Stop(); err != nil {
		log.Printf("Error stopping scheduler: %v", err)
	}

	// Stop HTTP server
	if err := httpServer.Stop(shutdownCtx); err != nil {
		log.Printf("Error stopping HTTP server: %v", err)
	}

	log.Println("Background Job Service stopped gracefully")
}