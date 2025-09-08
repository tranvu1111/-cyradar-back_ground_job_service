package repository

import (
	"context"
	"time"
	"github.com/google/uuid"
	"background-job-service/internal/domain/job/entity"
)

type CacheRepository interface {
	// Job caching
	SetJob(ctx context.Context, job *entity.BackgroundJob, ttl time.Duration) error
	GetJob(ctx context.Context, id uuid.UUID) (*entity.BackgroundJob, error)
	DeleteJob(ctx context.Context, id uuid.UUID) error
	
	// Execution caching
	SetExecution(ctx context.Context, execution *entity.JobExecution, ttl time.Duration) error
	GetExecution(ctx context.Context, id uuid.UUID) (*entity.JobExecution, error)
	DeleteExecution(ctx context.Context, id uuid.UUID) error
	
	// Lock operations for job execution
	AcquireLock(ctx context.Context, jobID uuid.UUID, ttl time.Duration) (bool, error)
	ReleaseLock(ctx context.Context, jobID uuid.UUID) error
	ExtendLock(ctx context.Context, jobID uuid.UUID, ttl time.Duration) error
	
	// Job queue operations
	EnqueueJob(ctx context.Context, jobID uuid.UUID, priority int) error
	DequeueJob(ctx context.Context) (uuid.UUID, error)
	GetQueueSize(ctx context.Context) (int, error)
	
	// Health check and metrics
	SetMetric(ctx context.Context, key string, value interface{}, ttl time.Duration) error
	GetMetric(ctx context.Context, key string) (interface{}, error)
	IncrementCounter(ctx context.Context, key string, ttl time.Duration) error
	GetCounter(ctx context.Context, key string) (int, error)
}