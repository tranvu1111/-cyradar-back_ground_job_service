package repository

import (
	"background-job-service/internal/domain/job/entity"
	"background-job-service/internal/domain/job/valueobject"
	"context"
	"time"

	"github.com/google/uuid"
)


type JobRepository interface {
	Save(ctx context.Context, job *entity.BackgroundJob) error

	FindByID(ctx context.Context, id uuid.UUID) (*entity.BackgroundJob, error) 
	FindByName(ctx context.Context, jobName valueobject.JobName ) (*entity.BackgroundJob, error)
	FindByCreator(ctx context.Context, creatorID uuid.UUID, limit, offset int) ([]*entity.BackgroundJob, error)
	FindByCreatorAndRole(ctx context.Context, creatorID uuid.UUID, role entity.Role, limit, offset int)([]*entity.BackgroundJob, error)
	FindActiveJobs(ctx context.Context) ([]*entity.BackgroundJob,error)
	FindJobsReadyToExecute(ctx context.Context, limit int) ([]*entity.BackgroundJob, error)

	Update(ctx context.Context, job *entity.BackgroundJob) error
	UpdateStatus(ctx context.Context, id uuid.UUID, status valueobject.JobStatus) error
	UpdateNextExecution(ctx context.Context, id uuid.UUID, nextExecution time.Time) error
	
	// Delete operations
	Delete(ctx context.Context, id uuid.UUID) error
	
	// Validation operations
	ExistsByName(ctx context.Context, name valueobject.JobName) (bool, error)
	ExistsByNameExcludingID(ctx context.Context, name valueobject.JobName, excludeID uuid.UUID) (bool, error)
	ExistsDuplicate(ctx context.Context, name valueobject.JobName, schedule valueobject.CronExpression, source valueobject.ExecutionSource, inputData valueobject.InputData) (bool, error)
	
	// Count operations
	CountByCreator(ctx context.Context, creatorID uuid.UUID) (int, error)
	CountActive(ctx context.Context) (int, error)


}