package repository

import (
	"context"
	"time"
	"github.com/google/uuid"
	"background-job-service/internal/domain/job/entity"
)

type ExecutionStats struct {
	TotalExecutions    int
	SuccessfulCount    int
	FailedCount        int
	AverageRunTime     time.Duration
	LastExecutionTime  *time.Time
	SuccessRate        float64
}

type ExecutionRepository interface {
	// Create operations
	Save(ctx context.Context, execution *entity.JobExecution) error
	
	// Read operations
	FindByID(ctx context.Context, id uuid.UUID) (*entity.JobExecution, error)
	FindByJobID(ctx context.Context, jobID uuid.UUID, limit, offset int) ([]*entity.JobExecution, error)
	FindByJobIDAndStatus(ctx context.Context, jobID uuid.UUID, status entity.ExecutionStatus, limit, offset int) ([]*entity.JobExecution, error)
	FindByDateRange(ctx context.Context, from, to time.Time, limit, offset int) ([]*entity.JobExecution, error)
	FindRunningExecutions(ctx context.Context) ([]*entity.JobExecution, error)
	FindLastExecution(ctx context.Context, jobID uuid.UUID) (*entity.JobExecution, error)
	FindSuccessfulExecutions(ctx context.Context, jobID uuid.UUID, limit int) ([]*entity.JobExecution, error)
	FindFailedExecutions(ctx context.Context, jobID uuid.UUID, limit int) ([]*entity.JobExecution, error)
	
	// Update operations
	Update(ctx context.Context, execution *entity.JobExecution) error
	UpdateStatus(ctx context.Context, id uuid.UUID, status entity.ExecutionStatus) error
	
	// Delete operations
	Delete(ctx context.Context, id uuid.UUID) error
	DeleteByJobID(ctx context.Context, jobID uuid.UUID) error
	DeleteOlderThan(ctx context.Context, cutoffDate time.Time) error
	
	// Statistics operations
	CountByJobID(ctx context.Context, jobID uuid.UUID) (int, error)
	CountByJobIDAndStatus(ctx context.Context, jobID uuid.UUID, status entity.ExecutionStatus) (int, error)
	CountByDateRange(ctx context.Context, from, to time.Time) (int, error)
	GetAverageExecutionTime(ctx context.Context, jobID uuid.UUID) (time.Duration, error)
	// GetExecutionStats(ctx context.Context, jobID uuid.UUID, days int) (*ExecutionStats, error)
}

