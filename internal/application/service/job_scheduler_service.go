// internal/application/service/job_scheduler_service.go
package service

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"background-job-service/internal/domain/job/repository"
	"github.com/robfig/cron/v3"
)

type JobSchedulerService struct {
	cron         *cron.Cron
	executor     *JobExecutorService
	jobRepo      repository.JobRepository
	isRunning    bool
	stopChan     chan struct{}
	mu           sync.RWMutex
}

func NewJobSchedulerService(
	executor *JobExecutorService,
	jobRepo repository.JobRepository,
) *JobSchedulerService {
	// Create cron with seconds precision
	c := cron.New(cron.WithSeconds())
	
	return &JobSchedulerService{
		cron:      c,
		executor:  executor,
		jobRepo:   jobRepo,
		stopChan:  make(chan struct{}),
	}
}

func (s *JobSchedulerService) Start(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.isRunning {
		return fmt.Errorf("scheduler is already running")
	}

	log.Println("Starting job scheduler...")

	// Add a job that runs every minute to check for ready jobs
	_, err := s.cron.AddFunc("0 * * * * *", func() {
		if err := s.executor.ExecuteReadyJobs(context.Background(), 10); err != nil {
			log.Printf("Error executing ready jobs: %v", err)
		}
	})
	if err != nil {
		return fmt.Errorf("failed to add cron job: %w", err)
	}

	// Start the cron scheduler
	s.cron.Start()
	s.isRunning = true

	log.Println("Job scheduler started successfully")

	// Start background maintenance tasks
	go s.runMaintenanceTasks(ctx)

	return nil
}

func (s *JobSchedulerService) Stop() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.isRunning {
		return fmt.Errorf("scheduler is not running")
	}

	log.Println("Stopping job scheduler...")

	// Stop the cron scheduler
	cronCtx := s.cron.Stop()
	
	// Signal maintenance tasks to stop
	close(s.stopChan)

	// Wait for all cron jobs to finish with timeout
	select {
	case <-cronCtx.Done():
		log.Println("All cron jobs stopped")
	case <-time.After(30 * time.Second):
		log.Println("Timeout waiting for cron jobs to stop")
	}

	s.isRunning = false
	log.Println("Job scheduler stopped")

	return nil
}

func (s *JobSchedulerService) IsRunning() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.isRunning
}

func (s *JobSchedulerService) GetStats() map[string]interface{} {
	s.mu.RLock()
	defer s.mu.RUnlock()

	entries := s.cron.Entries()
	
	stats := map[string]interface{}{
		"is_running":      s.isRunning,
		"cron_entries":    len(entries),
		"next_execution":  nil,
	}

	if len(entries) > 0 {
		nextRun := entries[0].Next
		for _, entry := range entries[1:] {
			if entry.Next.Before(nextRun) {
				nextRun = entry.Next
			}
		}
		stats["next_execution"] = nextRun.Format(time.RFC3339)
	}

	return stats
}

// runMaintenanceTasks runs periodic maintenance tasks
func (s *JobSchedulerService) runMaintenanceTasks(ctx context.Context) {
	ticker := time.NewTicker(1 * time.Hour)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-s.stopChan:
			return
		case <-ticker.C:
			s.performMaintenance(ctx)
		}
	}
}

func (s *JobSchedulerService) performMaintenance(ctx context.Context) {
	log.Println("Running maintenance tasks...")

	// Clean up old execution records (older than 30 days)
	// cutoffDate := time.Now().AddDate(0, 0, -30)
	// This would be implemented in the executor service
	// s.executor.CleanupOldExecutions(ctx, cutoffDate)

	// Update job statistics
	// s.updateJobStatistics(ctx)

	log.Println("Maintenance tasks completed")
}