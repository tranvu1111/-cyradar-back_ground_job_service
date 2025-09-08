// internal/application/service/job_application_service.go
package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"background-job-service/internal/application/command"
	"background-job-service/internal/application/query"
	"background-job-service/internal/domain/job/entity"
	"background-job-service/internal/domain/job/repository"
	"background-job-service/internal/domain/job/valueobject"

	"github.com/google/uuid"
)

type JobApplicationService struct {
	jobRepo       repository.JobRepository
	userRepo      repository.UserRepository
	executionRepo repository.ExecutionRepository
	cacheRepo     repository.CacheRepository
}

func NewJobApplicationService(
	jobRepo repository.JobRepository,
	userRepo repository.UserRepository,
	executionRepo repository.ExecutionRepository,
	cacheRepo repository.CacheRepository,
) *JobApplicationService {
	return &JobApplicationService{
		jobRepo:       jobRepo,
		userRepo:      userRepo,
		executionRepo: executionRepo,
		cacheRepo:     cacheRepo,
	}
}

func (s *JobApplicationService) RegisterJob(ctx context.Context, cmd command.RegisterJobCommand) (*command.RegisterJobResult, error) {
	// Validate user permissions
	user, err := s.userRepo.FindByID(ctx, cmd.CreatorID)
	if err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	if !user.CanCreateJob() {
		return nil, errors.New("user does not have permission to create jobs")
	}

	// Create value objects
	jobName, err := valueobject.NewJobName(cmd.Name)
	if err != nil {
		return nil, fmt.Errorf("invalid job name: %w", err)
	}

	schedule, err := valueobject.NewCronExpression(cmd.Schedule)
	if err != nil {
		return nil, fmt.Errorf("invalid schedule: %w", err)
	}

	source, err := valueobject.NewExecutionSource(
		valueobject.SourceType(cmd.SourceType),
		cmd.Endpoint,
		cmd.Method,
	)
	if err != nil {
		return nil, fmt.Errorf("invalid execution source: %w", err)
	}

	inputData := valueobject.NewInputDataFromMap(cmd.InputData)

	// Check for duplicates
	isDuplicate, err := s.jobRepo.ExistsDuplicate(ctx, jobName, schedule, source, inputData)
	if err != nil {
		return nil, fmt.Errorf("failed to check for duplicates: %w", err)
	}
	if isDuplicate {
		return nil, errors.New("a job with the same name, schedule, source, and input data already exists")
	}

	// Create and save job
	job, err := entity.NewBackgroundJob(jobName, schedule, source, inputData, cmd.CreatorID)
	if err != nil {
		return nil, fmt.Errorf("failed to create job: %w", err)
	}

	if err := s.jobRepo.Save(ctx, job); err != nil {
		return nil, fmt.Errorf("failed to save job: %w", err)
	}

	// Cache the job
	_ = s.cacheRepo.SetJob(ctx, job, time.Hour)

	return &command.RegisterJobResult{
		JobID: job.ID(),
	}, nil
}

func (s *JobApplicationService) UpdateJob(ctx context.Context, cmd command.UpdateJobCommand) error {
	// Get existing job
	job, err := s.jobRepo.FindByID(ctx, cmd.JobID)
	if err != nil {
		return fmt.Errorf("job not found: %w", err)
	}

	// Validate user permissions
	user, err := s.userRepo.FindByID(ctx, cmd.UpdaterID)
	if err != nil {
		return fmt.Errorf("user not found: %w", err)
	}

	if !user.CanEditJob(job.CreatorID()) {
		return errors.New("user does not have permission to edit this job")
	}

	// Create value objects
	jobName, err := valueobject.NewJobName(cmd.Name)
	if err != nil {
		return fmt.Errorf("invalid job name: %w", err)
	}

	schedule, err := valueobject.NewCronExpression(cmd.Schedule)
	if err != nil {
		return fmt.Errorf("invalid schedule: %w", err)
	}

	source, err := valueobject.NewExecutionSource(
		valueobject.SourceType(cmd.SourceType),
		cmd.Endpoint,
		cmd.Method,
	)
	if err != nil {
		return fmt.Errorf("invalid execution source: %w", err)
	}

	inputData := valueobject.NewInputDataFromMap(cmd.InputData)

	// Check for duplicates (excluding current job)
	if !jobName.Equals(job.Name()) {
		exists, err := s.jobRepo.ExistsByNameExcludingID(ctx, jobName, cmd.JobID)
		if err != nil {
			return fmt.Errorf("failed to check name uniqueness: %w", err)
		}
		if exists {
			return errors.New("a job with this name already exists")
		}
	}

	// Update job
	if err := job.Update(jobName, schedule, source, inputData); err != nil {
		return fmt.Errorf("failed to update job: %w", err)
	}

	if err := s.jobRepo.Update(ctx, job); err != nil {
		return fmt.Errorf("failed to save updated job: %w", err)
	}

	// Update cache
	_ = s.cacheRepo.SetJob(ctx, job, time.Hour)

	return nil
}

func (s *JobApplicationService) DeleteJob(ctx context.Context, jobID, userID uuid.UUID) error {
	// Get job
	job, err := s.jobRepo.FindByID(ctx, jobID)
	if err != nil {
		return fmt.Errorf("job not found: %w", err)
	}

	// Validate user permissions
	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return fmt.Errorf("user not found: %w", err)
	}

	if !user.CanDeleteJob(job.CreatorID()) {
		return errors.New("user does not have permission to delete this job")
	}

	// Delete job and related executions
	if err := s.executionRepo.DeleteByJobID(ctx, jobID); err != nil {
		return fmt.Errorf("failed to delete job executions: %w", err)
	}

	if err := s.jobRepo.Delete(ctx, jobID); err != nil {
		return fmt.Errorf("failed to delete job: %w", err)
	}

	// Remove from cache
	_ = s.cacheRepo.DeleteJob(ctx, jobID)

	return nil
}

func (s *JobApplicationService) GetJob(ctx context.Context, q query.GetJobQuery) (*query.GetJobResult, error) {
	// Try cache first
	job, err := s.cacheRepo.GetJob(ctx, q.JobID)
	if err != nil || job == nil {
		// Fallback to database
		job, err = s.jobRepo.FindByID(ctx, q.JobID)
		if err != nil {
			return nil, fmt.Errorf("job not found: %w", err)
		}
		// Cache the result
		_ = s.cacheRepo.SetJob(ctx, job, time.Hour)
	}

	// Validate user permissions
	user, err := s.userRepo.FindByID(ctx, q.RequestBy)
	if err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	if !user.CanViewJob(job.CreatorID()) {
		return nil, errors.New("user does not have permission to view this job")
	}

	// Convert to result
	result := &query.GetJobResult{
		ID:         job.ID(),
		Name:       job.Name().String(),
		Schedule:   job.Schedule().String(),
		SourceType: string(job.Source().SourceType()),
		Endpoint:   job.Source().Endpoint(),
		Method:     job.Source().Method(),
		Status:     job.Status().String(),
		CreatorID:  job.CreatorID(),
		CreatedAt:  job.CreatedAt().Format(time.RFC3339),
		UpdatedAt:  job.UpdatedAt().Format(time.RFC3339),
	}

	// Convert input data
	inputDataJSON, _ := job.InputData().ToJSON()
	var inputData map[string]interface{}
	_ = json.Unmarshal([]byte(inputDataJSON), &inputData)
	result.InputData = inputData

	// Add execution times if available
	if job.LastExecution() != nil {
		lastExec := job.LastExecution().Format(time.RFC3339)
		result.LastExecution = &lastExec
	}
	if job.NextExecution() != nil {
		nextExec := job.NextExecution().Format(time.RFC3339)
		result.NextExecution = &nextExec
	}

	return result, nil
}

func (s *JobApplicationService) ListJobs(ctx context.Context, q query.ListJobsQuery) (*query.ListJobsResult, error) {
	// Validate user
	user, err := s.userRepo.FindByID(ctx, q.RequestBy)
	if err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	var jobs []*entity.BackgroundJob
	var total int

	// Get jobs based on user role and filters
	if user.Role() == entity.RoleAdmin {
		// Admin can see all jobs
		if q.CreatorID != nil {
			jobs, err = s.jobRepo.FindByCreator(ctx, *q.CreatorID, q.Limit, q.Offset)
			if err != nil {
				return nil, fmt.Errorf("failed to get jobs: %w", err)
			}
			total, err = s.jobRepo.CountByCreator(ctx, *q.CreatorID)
		} else {
			jobs, err = s.jobRepo.FindByCreatorAndRole(ctx, uuid.Nil, entity.RoleAdmin, q.Limit, q.Offset)
			if err != nil {
				return nil, fmt.Errorf("failed to get jobs: %w", err)
			}
			total, err = s.jobRepo.CountActive(ctx)
		}
	} else {
		// Regular users can only see their own jobs
		jobs, err = s.jobRepo.FindByCreator(ctx, q.RequestBy, q.Limit, q.Offset)
		if err != nil {
			return nil, fmt.Errorf("failed to get jobs: %w", err)
		}
		total, err = s.jobRepo.CountByCreator(ctx, q.RequestBy)
	}

	if err != nil {
		return nil, fmt.Errorf("failed to get job count: %w", err)
	}

	// Convert to results
	results := make([]query.GetJobResult, len(jobs))
	for i, job := range jobs {
		results[i] = query.GetJobResult{
			ID:         job.ID(),
			Name:       job.Name().String(),
			Schedule:   job.Schedule().String(),
			SourceType: string(job.Source().SourceType()),
			Endpoint:   job.Source().Endpoint(),
			Method:     job.Source().Method(),
			Status:     job.Status().String(),
			CreatorID:  job.CreatorID(),
			CreatedAt:  job.CreatedAt().Format(time.RFC3339),
			UpdatedAt:  job.UpdatedAt().Format(time.RFC3339),
		}

		// Convert input data
		inputDataJSON, _ := job.InputData().ToJSON()
		var inputData map[string]interface{}
		_ = json.Unmarshal([]byte(inputDataJSON), &inputData)
		results[i].InputData = inputData

		// Add execution times if available
		if job.LastExecution() != nil {
			lastExec := job.LastExecution().Format(time.RFC3339)
			results[i].LastExecution = &lastExec
		}
		if job.NextExecution() != nil {
			nextExec := job.NextExecution().Format(time.RFC3339)
			results[i].NextExecution = &nextExec
		}
	}

	return &query.ListJobsResult{
		Jobs:    results,
		Total:   total,
		Limit:   q.Limit,
		Offset:  q.Offset,
		HasMore: q.Offset+q.Limit < total,
	}, nil
}
