package service

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"	
	"time"

	"background-job-service/internal/application/query"
	"background-job-service/internal/domain/job/entity"
	"background-job-service/internal/domain/job/repository"
	"background-job-service/internal/domain/job/valueobject"

	"github.com/google/uuid"
)

type JobExecutorService struct {
	userRepo      repository.UserRepository
	jobRepo       repository.JobRepository
	executionRepo repository.ExecutionRepository
	cacheRepo     repository.CacheRepository
	httpClient    HTTPClient
	logFile       *os.File
}

type HTTPClient interface {
	Do(ctx context.Context, method, url string, body map[string]interface{}) (*HTTPResponse, error)
}

type HTTPResponse struct {
	StatusCode int
	Body       string
	Headers    map[string]string
}

func NewJobExecutorService(
	userRepo repository.UserRepository,
	jobRepo repository.JobRepository,
	executionRepo repository.ExecutionRepository,
	cacheRepo repository.CacheRepository,
	httpClient HTTPClient,
	logFilePath string,
) (*JobExecutorService, error) {
	// Open log file for job execution logging
	logFile, err := os.OpenFile(logFilePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		return nil, fmt.Errorf("failed to open log file: %w", err)
	}

	return &JobExecutorService{
		userRepo:      userRepo,
		jobRepo:       jobRepo,
		executionRepo: executionRepo,
		cacheRepo:     cacheRepo,
		httpClient:    httpClient,
		logFile:       logFile,
	}, nil
}

func (s *JobExecutorService) Close() error {
	if s.logFile != nil {
		return s.logFile.Close()
	}
	return nil
}

// ExecuteReadyJobs finds and executes all jobs that are ready to run
func (s *JobExecutorService) ExecuteReadyJobs(ctx context.Context, maxJobs int) error {
	jobs, err := s.jobRepo.FindJobsReadyToExecute(ctx, maxJobs)
	if err != nil {
		return fmt.Errorf("failed to find ready jobs: %w", err)
	}

	log.Printf("Found %d jobs ready to execute", len(jobs))

	for _, job := range jobs {
		// Try to acquire lock to prevent concurrent execution
		locked, err := s.cacheRepo.AcquireLock(ctx, job.ID(), 10*time.Minute)
		if err != nil {
			log.Printf("Failed to acquire lock for job %s: %v", job.Name().String(), err)
			continue
		}
		if !locked {
			log.Printf("Job %s is already being executed", job.Name().String())
			continue
		}

		// Execute job in goroutine
		go func(job *entity.BackgroundJob) {
			defer func() {
				// Release lock when done
				_ = s.cacheRepo.ReleaseLock(context.Background(), job.ID())
			}()

			if err := s.executeJob(context.Background(), job); err != nil {
				log.Printf("Failed to execute job %s: %v", job.Name().String(), err)
			}
		}(job)
	}

	return nil
}

// ExecuteJob executes a specific job by ID
func (s *JobExecutorService) ExecuteJob(ctx context.Context, jobID uuid.UUID) error {
	job, err := s.jobRepo.FindByID(ctx, jobID)
	if err != nil {
		return fmt.Errorf("job not found: %w", err)
	}

	// Try to acquire lock
	locked, err := s.cacheRepo.AcquireLock(ctx, jobID, 10*time.Minute)
	if err != nil {
		return fmt.Errorf("failed to acquire lock: %w", err)
	}
	if !locked {
		return fmt.Errorf("job is already being executed")
	}
	defer func() {
		_ = s.cacheRepo.ReleaseLock(ctx, jobID)
	}()

	return s.executeJob(ctx, job)
}

func (s *JobExecutorService) executeJob(ctx context.Context, job *entity.BackgroundJob) error {
	// Create execution record
	execution := entity.NewJobExecution(job.ID(), "system")
	execution.Start()

	// Save execution record
	if err := s.executionRepo.Save(ctx, execution); err != nil {
		log.Printf("Failed to save execution record for job %s: %v", job.Name().String(), err)
	}

	// Log job execution start
	s.logJobExecution(job, "STARTED")

	var result string
	var executeErr error

	// Execute based on source type
	switch job.Source().SourceType() {
	case valueobject.SourceTypeHTTP:
		result, executeErr = s.executeHTTPJob(ctx, job)

	default:
		executeErr = fmt.Errorf("unsupported source type: %s", job.Source().SourceType())
	}

	// Update execution record
	if executeErr != nil {
		execution.Fail(executeErr.Error())
		job.MarkAsFailed(executeErr.Error())
		s.logJobExecution(job, fmt.Sprintf("FAILED: %s", executeErr.Error()))
	} else {
		execution.Complete(result)
		if err := job.MarkAsExecuted(); err != nil {
			log.Printf("Failed to mark job as executed: %v", err)
		}
		s.logJobExecution(job, "COMPLETED")
	}

	// Update execution in database
	if err := s.executionRepo.Update(ctx, execution); err != nil {
		log.Printf("Failed to update execution record: %v", err)
	}

	// Update job in database
	if err := s.jobRepo.Update(ctx, job); err != nil {
		log.Printf("Failed to update job: %v", err)
	}

	// Update cache
	_ = s.cacheRepo.SetJob(ctx, job, time.Hour)

	return executeErr
}

func (s *JobExecutorService) executeHTTPJob(ctx context.Context, job *entity.BackgroundJob) (string, error) {
	// Get input data as map
	inputDataJSON, err := job.InputData().ToJSON()
	if err != nil {
		return "", fmt.Errorf("failed to serialize input data: %w", err)
	}

	var inputData map[string]interface{}
	if err := json.Unmarshal([]byte(inputDataJSON), &inputData); err != nil {
		return "", fmt.Errorf("failed to parse input data: %w", err)
	}

	// Make HTTP request
	response, err := s.httpClient.Do(ctx, job.Source().Method(), job.Source().Endpoint(), inputData)
	if err != nil {
		return "", fmt.Errorf("HTTP request failed: %w", err)
	}

	if response.StatusCode >= 400 {
		return "", fmt.Errorf("HTTP request failed with status %d: %s", response.StatusCode, response.Body)
	}

	return fmt.Sprintf("HTTP %d: %s", response.StatusCode, response.Body), nil
}

func (s *JobExecutorService) logJobExecution(job *entity.BackgroundJob, status string) {
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	logMessage := fmt.Sprintf("[%s] Job %s is being executed - Status: %s\n",
		timestamp, job.Name().String(), status)

	if s.logFile != nil {
		_, err := s.logFile.WriteString(logMessage)
		if err != nil {
			log.Printf("Failed to write to log file: %v", err)
		}
	}

	// Also log to standard output
	log.Print(logMessage)
}

func (s *JobExecutorService) GetExecutionHistory(ctx context.Context, q query.GetExecutionHistoryQuery) (*query.GetExecutionHistoryResult, error) {
	job , err := s.jobRepo.FindByID(ctx, q.JobID)
	if err != nil {
		return nil , fmt.Errorf("job not found: %w", err)
	}

	user, err := s.userRepo.FindByID(ctx, q.RequestBy)
	if err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	var executions []*entity.JobExecution
	var total int
	//only admin or who create the job can see the execution of the job
	if user.Role() == entity.RoleAdmin || user.ID() == job.CreatorID() {
		executions, err = s.executionRepo.FindByJobID(ctx,q.JobID,q.Limit,q.Offset)
		if err != nil {
			return nil, fmt.Errorf("failed to get executions: %w", err)
		}
		total, err = s.executionRepo.CountByJobID(ctx,q.JobID)
	}else {
		return nil, fmt.Errorf("user is not admin or user who created this job")
	}

	if err != nil {
		return nil, fmt.Errorf("failed to load the executions: %w", err)
	}

	results := make([]query.GetExecResult, len(executions))
	for i,execution := range(executions) {
		results[i] = query.GetExecResult{
			Id: execution.ID(),
			JobID: execution.JobID(),
			StartTime: execution.StartTime().Format(time.RFC3339),
			EndTime: execution.EndTime().String(),
			Status:execution.StatusString(),
			Result: execution.Result(),
			ErrorMsg: execution.ErrorMsg(),
			ExecutedBy: execution.ExecutedBy(),
		}
	}

	return &query.GetExecutionHistoryResult{
		Executions: results,
		Total: total,
		Limit:   q.Limit,
		Offset:  q.Offset,
		HasMore: q.Offset+q.Limit < total,
	},nil




}

func (s *JobExecutorService) GetExecutionStats(ctx context.Context, q query.GetExecutionStats) (*query.GetExecutionHistoryResult, error)
