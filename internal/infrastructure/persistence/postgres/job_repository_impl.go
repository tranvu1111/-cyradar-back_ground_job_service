package postgres

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"background-job-service/internal/domain/job/entity"
	"background-job-service/internal/domain/job/repository"
	"background-job-service/internal/domain/job/valueobject"

	"github.com/google/uuid"
	// "github.com/lib/pq"
)

type JobRepositoryImpl struct {
	db *sql.DB
}

func NewJobRepositoryImpl(db *sql.DB) repository.JobRepository {
	return &JobRepositoryImpl{db: db}
}

func (r *JobRepositoryImpl) Save(ctx context.Context, job *entity.BackgroundJob) error {
	query := `
		INSERT INTO background_jobs (
			id, name, schedule, source_type, endpoint, method, input_data,
			status, creator_id, created_at, updated_at, last_execution, next_execution
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)`

	inputDataJSON, err := job.InputData().ToJSON()
	if err != nil {
		return fmt.Errorf("failed to serialize input data: %w", err)
	}

	// var inputDataInterface interface{}
	// if inputDataJSON != "{}" {
	// 	if err := json.Unmarshal([]byte(inputDataJSON), &inputDataInterface); err != nil {
	// 		return fmt.Errorf("failed to parse input data: %w", err)
	// 	}
	// }

	_, err = r.db.ExecContext(ctx, query,
		job.ID(),
		job.Name().String(),
		job.Schedule().String(),
		string(job.Source().SourceType()),
		job.Source().Endpoint(),
		job.Source().Method(),
		inputDataJSON,
		job.Status().String(),
		job.CreatorID(),
		job.CreatedAt(),
		job.UpdatedAt(),
		job.LastExecution(),
		job.NextExecution(),
	)

	return err
}

func (r *JobRepositoryImpl) FindByID(ctx context.Context, id uuid.UUID) (*entity.BackgroundJob, error) {
	query := `
		SELECT id, name, schedule, source_type, endpoint, method, input_data,
			   status, creator_id, created_at, updated_at, last_execution, next_execution
		FROM background_jobs 
		WHERE id = $1 AND status != 'DELETED'`

	return r.scanJob(ctx, query, id)
}

func (r *JobRepositoryImpl) FindByName(ctx context.Context, name valueobject.JobName) (*entity.BackgroundJob, error) {
	query := `
		SELECT id, name, schedule, source_type, endpoint, method, input_data,
			   status, creator_id, created_at, updated_at, last_execution, next_execution
		FROM background_jobs 
		WHERE name = $1 AND status != 'DELETED'`

	return r.scanJob(ctx, query, name.String())
}

func (r *JobRepositoryImpl) FindByCreator(ctx context.Context, creatorID uuid.UUID, limit, offset int) ([]*entity.BackgroundJob, error) {
	query := `
		SELECT id, name, schedule, source_type, endpoint, method, input_data,
			   status, creator_id, created_at, updated_at, last_execution, next_execution
		FROM background_jobs 
		WHERE creator_id = $1 AND status != 'DELETED'
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3`

	return r.scanJobs(ctx, query, creatorID, limit, offset)
}

func (r *JobRepositoryImpl) FindByCreatorAndRole(ctx context.Context, creatorID uuid.UUID, role entity.Role, limit, offset int) ([]*entity.BackgroundJob, error) {
	var query string
	var args []interface{}

	if role == entity.RoleAdmin {
		// Admin can see all jobs
		query = `
			SELECT id, name, schedule, source_type, endpoint, method, input_data,
				   status, creator_id, created_at, updated_at, last_execution, next_execution
			FROM background_jobs 
			WHERE status != 'DELETED'
			ORDER BY created_at DESC
			LIMIT $1 OFFSET $2`
		args = []interface{}{limit, offset}
	} else {
		// Regular users see only their jobs
		query = `
			SELECT id, name, schedule, source_type, endpoint, method, input_data,
				   status, creator_id, created_at, updated_at, last_execution, next_execution
			FROM background_jobs 
			WHERE creator_id = $1 AND status != 'DELETED'
			ORDER BY created_at DESC
			LIMIT $2 OFFSET $3`
		args = []interface{}{creatorID, limit, offset}
	}

	return r.scanJobs(ctx, query, args...)
}

func (r *JobRepositoryImpl) FindActiveJobs(ctx context.Context) ([]*entity.BackgroundJob, error) {
	query := `
		SELECT id, name, schedule, source_type, endpoint, method, input_data,
			   status, creator_id, created_at, updated_at, last_execution, next_execution
		FROM background_jobs 
		WHERE status = 'ACTIVE'
		ORDER BY next_execution ASC`

	return r.scanJobs(ctx, query)
}

func (r *JobRepositoryImpl) FindJobsReadyToExecute(ctx context.Context, limit int) ([]*entity.BackgroundJob, error) {
	query := `
		SELECT id, name, schedule, source_type, endpoint, method, input_data,
			   status, creator_id, created_at, updated_at, last_execution, next_execution
		FROM background_jobs 
		WHERE status = 'ACTIVE' 
		  AND next_execution IS NOT NULL 
		  AND next_execution <= NOW()
		ORDER BY next_execution ASC
		LIMIT $1`

	return r.scanJobs(ctx, query, limit)
}

func (r *JobRepositoryImpl) Update(ctx context.Context, job *entity.BackgroundJob) error {
	query := `
		UPDATE background_jobs 
		SET name = $2, schedule = $3, source_type = $4, endpoint = $5, method = $6,
			input_data = $7, status = $8, updated_at = $9, last_execution = $10, next_execution = $11
		WHERE id = $1`

	inputDataJSON, err := job.InputData().ToJSON()
	if err != nil {
		return fmt.Errorf("failed to serialize input data: %w", err)
	}

	var inputDataInterface interface{}
	if inputDataJSON != "{}" {
		if err := json.Unmarshal([]byte(inputDataJSON), &inputDataInterface); err != nil {
			return fmt.Errorf("failed to parse input data: %w", err)
		}
	}

	_, err = r.db.ExecContext(ctx, query,
		job.ID(),
		job.Name().String(),
		job.Schedule().String(),
		string(job.Source().SourceType()),
		job.Source().Endpoint(),
		job.Source().Method(),
		inputDataInterface,
		job.Status().String(),
		job.UpdatedAt(),
		job.LastExecution(),
		job.NextExecution(),
	)

	return err
}

func (r *JobRepositoryImpl) UpdateStatus(ctx context.Context, id uuid.UUID, status valueobject.JobStatus) error {
	query := `UPDATE background_jobs SET status = $2, updated_at = NOW() WHERE id = $1`
	_, err := r.db.ExecContext(ctx, query, id, status.String())
	return err
}

func (r *JobRepositoryImpl) UpdateNextExecution(ctx context.Context, id uuid.UUID, nextExecution time.Time) error {
	query := `UPDATE background_jobs SET next_execution = $2, updated_at = NOW() WHERE id = $1`
	_, err := r.db.ExecContext(ctx, query, id, nextExecution)
	return err
}

func (r *JobRepositoryImpl) Delete(ctx context.Context, id uuid.UUID) error {
	query := `UPDATE background_jobs SET status = 'DELETED', updated_at = NOW() WHERE id = $1`
	_, err := r.db.ExecContext(ctx, query, id)
	return err
}

func (r *JobRepositoryImpl) ExistsByName(ctx context.Context, name valueobject.JobName) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM background_jobs WHERE name = $1 AND status != 'DELETED')`
	var exists bool
	err := r.db.QueryRowContext(ctx, query, name.String()).Scan(&exists)
	return exists, err
}

func (r *JobRepositoryImpl) ExistsByNameExcludingID(ctx context.Context, name valueobject.JobName, excludeID uuid.UUID) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM background_jobs WHERE name = $1 AND id != $2 AND status != 'DELETED')`
	var exists bool
	err := r.db.QueryRowContext(ctx, query, name.String(), excludeID).Scan(&exists)
	return exists, err
}

func (r *JobRepositoryImpl) ExistsDuplicate(ctx context.Context, name valueobject.JobName, schedule valueobject.CronExpression, source valueobject.ExecutionSource, inputData valueobject.InputData) (bool, error) {
	inputDataJSON, err := inputData.ToJSON()
	if err != nil {
		return false, err
	}

	// var inputDataInterface interface{}
	// if inputDataJSON != "{}" {
	// 	if err := json.Unmarshal([]byte(inputDataJSON), &inputDataInterface); err != nil {
	// 		return false, err
	// 	}
	// }

	query := `
		SELECT EXISTS(
			SELECT 1 FROM background_jobs 
			WHERE name = $1 AND schedule = $2 AND source_type = $3 AND endpoint = $4 AND method = $5 AND input_data = $6 
			AND status != 'DELETED'
		)`
	
	var exists bool
	err = r.db.QueryRowContext(ctx, query,
		name.String(),
		schedule.String(),
		string(source.SourceType()),
		source.Endpoint(),
		source.Method(),
		inputDataJSON,
	).Scan(&exists)
	
	return exists, err
}

func (r *JobRepositoryImpl) CountByCreator(ctx context.Context, creatorID uuid.UUID) (int, error) {
	query := `SELECT COUNT(*) FROM background_jobs WHERE creator_id = $1 AND status != 'DELETED'`
	var count int
	err := r.db.QueryRowContext(ctx, query, creatorID).Scan(&count)
	return count, err
}

func (r *JobRepositoryImpl) CountActive(ctx context.Context) (int, error) {
	query := `SELECT COUNT(*) FROM background_jobs WHERE status = 'ACTIVE'`
	var count int
	err := r.db.QueryRowContext(ctx, query).Scan(&count)
	return count, err
}

func (r *JobRepositoryImpl) scanJob(ctx context.Context, query string, args ...interface{}) (*entity.BackgroundJob, error) {
	var (
		id, creatorID                                         uuid.UUID
		name, schedule, sourceType, endpoint, method, status  string
		inputDataJSON                                         []byte
		createdAt, updatedAt                                  time.Time
		lastExecution, nextExecution                          *time.Time
	)

	err := r.db.QueryRowContext(ctx, query, args...).Scan(
		&id, &name, &schedule, &sourceType, &endpoint, &method, &inputDataJSON,
		&status, &creatorID, &createdAt, &updatedAt, &lastExecution, &nextExecution,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("job not found")
		}
		return nil, err
	}

	return r.buildJobEntity(id, name, schedule, sourceType, endpoint, method, inputDataJSON,
		status, creatorID, createdAt, updatedAt, lastExecution, nextExecution)
}

func (r *JobRepositoryImpl) scanJobs(ctx context.Context, query string, args ...interface{}) ([]*entity.BackgroundJob, error) {
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var jobs []*entity.BackgroundJob

	for rows.Next() {
		var (
			id, creatorID                                         uuid.UUID
			name, schedule, sourceType, endpoint, method, status  string
			inputDataJSON                                         []byte
			createdAt, updatedAt                                  time.Time
			lastExecution, nextExecution                          *time.Time
		)

		err := rows.Scan(
			&id, &name, &schedule, &sourceType, &endpoint, &method, &inputDataJSON,
			&status, &creatorID, &createdAt, &updatedAt, &lastExecution, &nextExecution,
		)
		if err != nil {
			return nil, err
		}

		job, err := r.buildJobEntity(id, name, schedule, sourceType, endpoint, method, inputDataJSON,
			status, creatorID, createdAt, updatedAt, lastExecution, nextExecution)
		if err != nil {
			return nil, err
		}

		jobs = append(jobs, job)
	}

	return jobs, rows.Err()
}

func (r *JobRepositoryImpl) buildJobEntity(
	id uuid.UUID, name, schedule, sourceType, endpoint, method string, inputDataJSON []byte,
	status string, creatorID uuid.UUID, createdAt, updatedAt time.Time,
	lastExecution, nextExecution *time.Time,
) (*entity.BackgroundJob, error) {
	// Build value objects
	jobName, err := valueobject.NewJobName(name)
	if err != nil {
		return nil, err
	}

	cronExpr, err := valueobject.NewCronExpression(schedule)
	if err != nil {
		return nil, err
	}

	source, err := valueobject.NewExecutionSource(
		valueobject.SourceType(sourceType),
		endpoint,
		method,
	)
	if err != nil {
		return nil, err
	}

	var inputDataStr string
	if inputDataJSON != nil {
		inputDataStr = string(inputDataJSON)
	} else {
		inputDataStr = "{}"
	}

	inputData, err := valueobject.NewInputData(inputDataStr)
	if err != nil {
		return nil, err
	}

	jobStatus := valueobject.JobStatusFromString(status)

	// Create entity using reflection/reconstruction
	// This is a simplified approach - in production, you might want a factory method
		

	
	// Set private fields using reflection or provide a reconstruction method
	// For demo purposes, we'll assume NewBackgroundJob with additional reconstruction

	return entity.ReconstructBackgroundJob(
		id, jobName, cronExpr, source, inputData, jobStatus,
		creatorID, createdAt, updatedAt, lastExecution, nextExecution,
	) 
}