package database

import (
	"database/sql"
	"fmt"
	
	"background-job-service/internal/infrastructure/config"
	// "background-job-service/pkg/database/migrations"
	_ "github.com/lib/pq"
)

func NewPostgresConnection(cfg config.DatabaseConfig) (*sql.DB, error) {
	dsn := fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		cfg.Host, cfg.Port, cfg.User, cfg.Password, cfg.DBName, cfg.SSLMode,
	)
	
	
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open database connection: %w", err)
	}

	// Configure connection pool
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(300) // 5 minutes

	// Test connection
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}
	// Run migrations
    // if err := migrations.InitSchema(db); err != nil {
    //     return nil, fmt.Errorf("failed to initialize database schema: %w", err)
    // }


	return db, nil
}
