package redis

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"background-job-service/internal/domain/job/entity"
	"background-job-service/internal/domain/job/repository"
	"background-job-service/internal/domain/job/valueobject"
	"github.com/go-redis/redis/v8"
	"github.com/google/uuid"
)

type CacheRepositoryImpl struct {
	client *redis.Client
}

func NewCacheRepositoryImpl(client *redis.Client) repository.CacheRepository {
	return &CacheRepositoryImpl{client: client}
}

// Job caching
func (r *CacheRepositoryImpl) SetJob(ctx context.Context, job *entity.BackgroundJob, ttl time.Duration) error {
	key := fmt.Sprintf("job:%s", job.ID().String())
	
	jobData := map[string]interface{}{
		"id":             job.ID().String(),
		"name":           job.Name().String(),
		"schedule":       job.Schedule().String(),
		"source_type":    string(job.Source().SourceType()),
		"endpoint":       job.Source().Endpoint(),
		"method":         job.Source().Method(),
		"status":         job.Status().String(),
		"creator_id":     job.CreatorID().String(),
		"created_at":     job.CreatedAt().Unix(),
		"updated_at":     job.UpdatedAt().Unix(),
	}

	// Add input data
	inputDataJSON, err := job.InputData().ToJSON()
	if err != nil {
		return fmt.Errorf("failed to serialize input data: %w", err)
	}
	jobData["input_data"] = inputDataJSON

	// Add execution times if available
	if job.LastExecution() != nil {
		jobData["last_execution"] = job.LastExecution().Unix()
	}
	if job.NextExecution() != nil {
		jobData["next_execution"] = job.NextExecution().Unix()
	}

	jsonData, err := json.Marshal(jobData)
	if err != nil {
		return fmt.Errorf("failed to marshal job data: %w", err)
	}	

	return r.client.Set(ctx, key, jsonData, ttl).Err()
}


func (r *CacheRepositoryImpl) GetJob(ctx context.Context, id uuid.UUID) (*entity.BackgroundJob, error) {

	key := fmt.Sprintf("job:%s", id.String())
	
	result, err := r.client.Get(ctx, key).Result()
	if err != nil {
		if err == redis.Nil {
			return nil, fmt.Errorf("job not found in cache")
		}
		return nil, err
	}

	var jobData map[string]interface{}
	if err := json.Unmarshal([]byte(result), &jobData); err != nil {
		return nil, fmt.Errorf("failed to unmarshal job data: %w", err)
	}

	fmt.Printf("job is taken from cache")

	return r.buildJobFromCacheData(jobData)
}

func (r *CacheRepositoryImpl) DeleteJob(ctx context.Context, id uuid.UUID) error {
	key := fmt.Sprintf("job:%s", id.String())
	return r.client.Del(ctx, key).Err()
}

// Execution caching
func (r *CacheRepositoryImpl) SetExecution(ctx context.Context, execution *entity.JobExecution, ttl time.Duration) error {
	key := fmt.Sprintf("execution:%s", execution.ID().String())
	
	execData := map[string]interface{}{
		"id":          execution.ID().String(),
		"job_id":      execution.JobID().String(),
		"start_time":  execution.StartTime().Unix(),
		"status":      int(execution.Status()),
		"result":      execution.Result(),
		"error_msg":   execution.ErrorMsg(),
		"executed_by": execution.ExecutedBy(),
	}

	if execution.EndTime() != nil {
		execData["end_time"] = execution.EndTime().Unix()
	}

	jsonData, err := json.Marshal(execData)
	if err != nil {
		return fmt.Errorf("failed to marshal execution data: %w", err)
	}

	return r.client.Set(ctx, key, jsonData, ttl).Err()
}

func (r *CacheRepositoryImpl) GetExecution(ctx context.Context, id uuid.UUID) (*entity.JobExecution, error) {
	key := fmt.Sprintf("execution:%s", id.String())
	
	result, err := r.client.Get(ctx, key).Result()
	if err != nil {
		if err == redis.Nil {
			return nil, fmt.Errorf("execution not found in cache")
		}
		return nil, err
	}

	var execData map[string]interface{}
	if err := json.Unmarshal([]byte(result), &execData); err != nil {
		return nil, fmt.Errorf("failed to unmarshal execution data: %w", err)
	}

	return r.buildExecutionFromCacheData(execData)
}

func (r *CacheRepositoryImpl) DeleteExecution(ctx context.Context, id uuid.UUID) error {
	key := fmt.Sprintf("execution:%s", id.String())
	return r.client.Del(ctx, key).Err()
}

// Lock operations for job execution
func (r *CacheRepositoryImpl) AcquireLock(ctx context.Context, jobID uuid.UUID, ttl time.Duration) (bool, error) {
	key := fmt.Sprintf("lock:job:%s", jobID.String())
	
	result, err := r.client.SetNX(ctx, key, "locked", ttl).Result()
	if err != nil {
		return false, err
	}
	
	return result, nil
}

func (r *CacheRepositoryImpl) ReleaseLock(ctx context.Context, jobID uuid.UUID) error {
	key := fmt.Sprintf("lock:job:%s", jobID.String())
	return r.client.Del(ctx, key).Err()
}

func (r *CacheRepositoryImpl) ExtendLock(ctx context.Context, jobID uuid.UUID, ttl time.Duration) error {
	key := fmt.Sprintf("lock:job:%s", jobID.String())
	return r.client.Expire(ctx, key, ttl).Err()
}

// Job queue operations
func (r *CacheRepositoryImpl) EnqueueJob(ctx context.Context, jobID uuid.UUID, priority int) error {
	queueKey := "job_queue"
	
	// Use sorted set with priority as score (lower score = higher priority)
	return r.client.ZAdd(ctx, queueKey, &redis.Z{
		Score:  float64(priority),
		Member: jobID.String(),
	}).Err()
}

func (r *CacheRepositoryImpl) DequeueJob(ctx context.Context) (uuid.UUID, error) {
	queueKey := "job_queue"
	
	// Get and remove the job with highest priority (lowest score)
	result, err := r.client.ZPopMin(ctx, queueKey).Result()
	if err != nil {
		if err == redis.Nil {
			return uuid.Nil, fmt.Errorf("no jobs in queue")
		}
		return uuid.Nil, err
	}
	
	if len(result) == 0 {
		return uuid.Nil, fmt.Errorf("no jobs in queue")
	}
	
	jobIDStr, ok := result[0].Member.(string)
	if !ok {
		return uuid.Nil, fmt.Errorf("invalid job ID format in queue")
	}
	
	jobID, err := uuid.Parse(jobIDStr)
	if err != nil {
		return uuid.Nil, fmt.Errorf("failed to parse job ID: %w", err)
	}
	
	return jobID, nil
}

func (r *CacheRepositoryImpl) GetQueueSize(ctx context.Context) (int, error) {
	queueKey := "job_queue"
	
	count, err := r.client.ZCard(ctx, queueKey).Result()
	if err != nil {
		return 0, err
	}
	
	return int(count), nil
}

// Health check and metrics
func (r *CacheRepositoryImpl) SetMetric(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	metricKey := fmt.Sprintf("metric:%s", key)
	
	jsonData, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("failed to marshal metric value: %w", err)
	}
	
	return r.client.Set(ctx, metricKey, jsonData, ttl).Err()
}

func (r *CacheRepositoryImpl) GetMetric(ctx context.Context, key string) (interface{}, error) {
	metricKey := fmt.Sprintf("metric:%s", key)
	
	result, err := r.client.Get(ctx, metricKey).Result()
	if err != nil {
		if err == redis.Nil {
			return nil, fmt.Errorf("metric not found")
		}
		return nil, err
	}
	
	var value interface{}
	if err := json.Unmarshal([]byte(result), &value); err != nil {
		return nil, fmt.Errorf("failed to unmarshal metric value: %w", err)
	}
	
	return value, nil
}

func (r *CacheRepositoryImpl) IncrementCounter(ctx context.Context, key string, ttl time.Duration) error {
	counterKey := fmt.Sprintf("counter:%s", key)
	
	// Increment counter
	_, err := r.client.Incr(ctx, counterKey).Result()
	if err != nil {
		return err
	}
	
	// Set expiration if this is a new counter
	return r.client.Expire(ctx, counterKey, ttl).Err()
}

func (r *CacheRepositoryImpl) GetCounter(ctx context.Context, key string) (int, error) {
	counterKey := fmt.Sprintf("counter:%s", key)
	
	result, err := r.client.Get(ctx, counterKey).Result()
	if err != nil {
		if err == redis.Nil {
			return 0, nil // Return 0 if counter doesn't exist
		}
		return 0, err
	}
	
	count, err := strconv.Atoi(result)
	if err != nil {
		return 0, fmt.Errorf("failed to parse counter value: %w", err)
	}
	
	return count, nil
}

// Helper methods
func (r *CacheRepositoryImpl) buildJobFromCacheData(jobData map[string]interface{}) (*entity.BackgroundJob, error) {
	// Extract required fields
	idStr, ok := jobData["id"].(string)
	if !ok {
		return nil, fmt.Errorf("invalid job ID in cache data")
	}
	id, err := uuid.Parse(idStr)
	if err != nil {
		return nil, fmt.Errorf("failed to parse job ID: %w", err)
	}

	creatorIDStr, ok := jobData["creator_id"].(string)
	if !ok {
		return nil, fmt.Errorf("invalid creator ID in cache data")
	}
	creatorID, err := uuid.Parse(creatorIDStr)
	if err != nil {
		return nil, fmt.Errorf("failed to parse creator ID: %w", err)
	}

	// Create value objects
	name, err := valueobject.NewJobName(jobData["name"].(string))
	if err != nil {
		return nil, fmt.Errorf("failed to create job name: %w", err)
	}

	schedule, err := valueobject.NewCronExpression(jobData["schedule"].(string))
	if err != nil {
		return nil, fmt.Errorf("failed to create cron expression: %w", err)
	}

	source, err := valueobject.NewExecutionSource(
		valueobject.SourceType(jobData["source_type"].(string)),
		jobData["endpoint"].(string),
		jobData["method"].(string),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create execution source: %w", err)
	}

	inputData, err := valueobject.NewInputData(jobData["input_data"].(string))
	if err != nil {
		return nil, fmt.Errorf("failed to create input data: %w", err)
	}

	status, err := valueobject.NewJobStatus(jobData["status"].(string))
	if err != nil {
		return nil, fmt.Errorf("failed to create job status: %w", err)
	}

	// Convert timestamps
	createdAt := time.Unix(int64(jobData["created_at"].(float64)), 0)
	updatedAt := time.Unix(int64(jobData["updated_at"].(float64)), 0)

	var lastExecution, nextExecution *time.Time
	if lastExecUnix, exists := jobData["last_execution"]; exists && lastExecUnix != nil {
		lastExec := time.Unix(int64(lastExecUnix.(float64)), 0)
		lastExecution = &lastExec
	}
	if nextExecUnix, exists := jobData["next_execution"]; exists && nextExecUnix != nil {
		nextExec := time.Unix(int64(nextExecUnix.(float64)), 0)
		nextExecution = &nextExec
	}

	return entity.ReconstructBackgroundJob(
		id, name, schedule, source, inputData, status,
		creatorID, createdAt, updatedAt, lastExecution, nextExecution,
	)
}

func (r *CacheRepositoryImpl) buildExecutionFromCacheData(execData map[string]interface{}) (*entity.JobExecution, error) {
	// Extract required fields
	idStr, ok := execData["id"].(string)
	if !ok {
		return nil, fmt.Errorf("invalid execution ID in cache data")
	}
	id, err := uuid.Parse(idStr)
	if err != nil {
		return nil, fmt.Errorf("failed to parse execution ID: %w", err)
	}

	jobIDStr, ok := execData["job_id"].(string)
	if !ok {
		return nil, fmt.Errorf("invalid job ID in cache data")
	}
	jobID, err := uuid.Parse(jobIDStr)
	if err != nil {
		return nil, fmt.Errorf("failed to parse job ID: %w", err)
	}

	// Use comma, ok for other fields to prevent panics
	startTimeFloat, ok := execData["start_time"].(float64)
	if !ok {
		return nil, fmt.Errorf("invalid or missing start time in cache data")
	}
	startTime := time.Unix(int64(startTimeFloat), 0)
	
	statusFloat, ok := execData["status"].(float64)
	if !ok {
		return nil, fmt.Errorf("invalid or missing status in cache data")
	}
	status := entity.ExecutionStatus(int(statusFloat))

	result, ok := execData["result"].(string)
	if !ok {
		return nil, fmt.Errorf("invalid or missing result in cache data")
	}

	errorMsg, ok := execData["error_msg"].(string)
	if !ok {
		return nil, fmt.Errorf("invalid or missing error message in cache data")
	}

	executedBy, ok := execData["executed_by"].(string)
	if !ok {
		return nil, fmt.Errorf("invalid or missing executed by in cache data")
	}

	

	var endTime *time.Time
	if endTimeUnix, exists := execData["end_time"]; exists && endTimeUnix != nil {
		endT := time.Unix(int64(endTimeUnix.(float64)), 0)
		endTime = &endT
	}

	return entity.ReconstructJobExecution(
		id, jobID, startTime, endTime, status, result, errorMsg, executedBy,
	)
}
