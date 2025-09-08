package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"background-job-service/internal/domain/job/entity"
	"background-job-service/internal/domain/job/repository"
	"github.com/google/uuid"
)

type ExecutionRepositoryImpl struct {
	db *sql.DB
}

func NewExecutionRepositoryImpl(db *sql.DB) repository.ExecutionRepository {
	return &ExecutionRepositoryImpl{db: db}
}

func (r *ExecutionRepositoryImpl) Save(ctx context.Context, execution *entity.JobExecution) error {
	query := `
		INSERT INTO job_executions (id, job_id, start_time, end_time, status, result, error_msg, executed_by, duration_ms)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`

	var durationMs *int64
	if execution.EndTime() != nil {
		duration := execution.Duration().Milliseconds()
		durationMs = &duration
	}

	_, err := r.db.ExecContext(ctx, query,
		execution.ID(),
		execution.JobID(),
		execution.StartTime(),
		execution.EndTime(),
		int(execution.Status()),
		execution.Result(),
		execution.ErrorMsg(),
		execution.ExecutedBy(),
		durationMs,
	)

	return err
}

func (r *ExecutionRepositoryImpl) FindByID(ctx context.Context, id uuid.UUID) (*entity.JobExecution, error) {
	query := `
		SELECT id, job_id, start_time, end_time, status, result, error_msg, executed_by, duration_ms
		FROM job_executions WHERE id = $1`

	return r.scanExecution(ctx, query, id)
}

func (r *ExecutionRepositoryImpl) FindByJobID(ctx context.Context, jobID uuid.UUID, limit, offset int) ([]*entity.JobExecution, error) {
	query := `
		SELECT id, job_id, start_time, end_time, status, result, error_msg, executed_by, duration_ms
		FROM job_executions WHERE job_id = $1 ORDER BY start_time DESC LIMIT $2 OFFSET $3`

	return r.scanExecutions(ctx, query, jobID, limit, offset)
}

func (r *ExecutionRepositoryImpl) FindByJobIDAndStatus(ctx context.Context, jobID uuid.UUID, status entity.ExecutionStatus, limit, offset int) ([]*entity.JobExecution, error) {
	query := `
		SELECT id, job_id, start_time, end_time, status, result, error_msg, executed_by, duration_ms
		FROM job_executions WHERE job_id = $1 AND status = $2 ORDER BY start_time DESC LIMIT $3 OFFSET $4`

	return r.scanExecutions(ctx, query, jobID, int(status), limit, offset)
}

func (r *ExecutionRepositoryImpl) FindByDateRange(ctx context.Context, from, to time.Time, limit, offset int) ([]*entity.JobExecution, error) {
	query := `
		SELECT id, job_id, start_time, end_time, status, result, error_msg, executed_by, duration_ms
		FROM job_executions WHERE start_time >= $1 AND start_time <= $2 ORDER BY start_time DESC LIMIT $3 OFFSET $4`

	return r.scanExecutions(ctx, query, from, to, limit, offset)
}

func (r *ExecutionRepositoryImpl) FindRunningExecutions(ctx context.Context) ([]*entity.JobExecution, error) {
	query := `
		SELECT id, job_id, start_time, end_time, status, result, error_msg, executed_by, duration_ms
		FROM job_executions WHERE status = $1 ORDER BY start_time DESC`

	return r.scanExecutions(ctx, query, int(entity.ExecutionStatusRunning))
}

func (r *ExecutionRepositoryImpl) FindLastExecution(ctx context.Context, jobID uuid.UUID) (*entity.JobExecution, error) {
	query := `
		SELECT id, job_id, start_time, end_time, status, result, error_msg, executed_by, duration_ms
		FROM job_executions WHERE job_id = $1 ORDER BY start_time DESC LIMIT 1`

	return r.scanExecution(ctx, query, jobID)
}

func (r *ExecutionRepositoryImpl) FindSuccessfulExecutions(ctx context.Context, jobID uuid.UUID, limit int) ([]*entity.JobExecution, error) {
	query := `
		SELECT id, job_id, start_time, end_time, status, result, error_msg, executed_by, duration_ms
		FROM job_executions WHERE job_id = $1 AND status = $2 ORDER BY start_time DESC LIMIT $3`

	return r.scanExecutions(ctx, query, jobID, int(entity.ExecutionStatusSuccess), limit)
}

func (r *ExecutionRepositoryImpl) FindFailedExecutions(ctx context.Context, jobID uuid.UUID, limit int) ([]*entity.JobExecution, error) {
	query := `
		SELECT id, job_id, start_time, end_time, status, result, error_msg, executed_by, duration_ms
		FROM job_executions WHERE job_id = $1 AND status = $2 ORDER BY start_time DESC LIMIT $3`

	return r.scanExecutions(ctx, query, jobID, int(entity.ExecutionStatusFailed), limit)
}

func (r *ExecutionRepositoryImpl) Update(ctx context.Context, execution *entity.JobExecution) error {
	query := `
		UPDATE job_executions 
		SET end_time = $2, status = $3, result = $4, error_msg = $5, duration_ms = $6
		WHERE id = $1`

	var durationMs *int64
	if execution.EndTime() != nil {
		duration := execution.Duration().Milliseconds()
		durationMs = &duration
	}

	_, err := r.db.ExecContext(ctx, query,
		execution.ID(),
		execution.EndTime(),
		int(execution.Status()),
		execution.Result(),
		execution.ErrorMsg(),
		durationMs,
	)

	return err
}

func (r *ExecutionRepositoryImpl) UpdateStatus(ctx context.Context, id uuid.UUID, status entity.ExecutionStatus) error {
	query := `UPDATE job_executions SET status = $2 WHERE id = $1`
	_, err := r.db.ExecContext(ctx, query, id, int(status))
	return err
}

func (r *ExecutionRepositoryImpl) Delete(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM job_executions WHERE id = $1`
	_, err := r.db.ExecContext(ctx, query, id)
	return err
}

func (r *ExecutionRepositoryImpl) DeleteByJobID(ctx context.Context, jobID uuid.UUID) error {
	query := `DELETE FROM job_executions WHERE job_id = $1`
	_, err := r.db.ExecContext(ctx, query, jobID)
	return err
}

func (r *ExecutionRepositoryImpl) DeleteOlderThan(ctx context.Context, cutoffDate time.Time) error {
	query := `DELETE FROM job_executions WHERE start_time < $1`
	_, err := r.db.ExecContext(ctx, query, cutoffDate)
	return err
}

func (r *ExecutionRepositoryImpl) CountByJobID(ctx context.Context, jobID uuid.UUID) (int, error) {
	query := `SELECT COUNT(*) FROM job_executions WHERE job_id = $1`
	var count int
	err := r.db.QueryRowContext(ctx, query, jobID).Scan(&count)
	return count, err
}

func (r *ExecutionRepositoryImpl) CountByJobIDAndStatus(ctx context.Context, jobID uuid.UUID, status entity.ExecutionStatus) (int, error) {
	query := `SELECT COUNT(*) FROM job_executions WHERE job_id = $1 AND status = $2`
	var count int
	err := r.db.QueryRowContext(ctx, query, jobID, int(status)).Scan(&count)
	return count, err
}

func (r *ExecutionRepositoryImpl) CountByDateRange(ctx context.Context, from, to time.Time) (int, error) {
	query := `SELECT COUNT(*) FROM job_executions WHERE start_time >= $1 AND start_time <= $2`
	var count int
	err := r.db.QueryRowContext(ctx, query, from, to).Scan(&count)
	return count, err
}

func (r *ExecutionRepositoryImpl) GetAverageExecutionTime(ctx context.Context, jobID uuid.UUID) (time.Duration, error) {
	query := `
		SELECT AVG(duration_ms) 
		FROM job_executions 
		WHERE job_id = $1 AND status = $2 AND duration_ms IS NOT NULL`
	
	var avgMs sql.NullFloat64
	err := r.db.QueryRowContext(ctx, query, jobID, int(entity.ExecutionStatusSuccess)).Scan(&avgMs)
	if err != nil {
		return 0, err
	}
	
	if !avgMs.Valid {
		return 0, nil
	}
	
	return time.Duration(avgMs.Float64) * time.Millisecond, nil
}

func (r *ExecutionRepositoryImpl) GetExecutionStats(ctx context.Context, jobID uuid.UUID, days int) (*repository.ExecutionStats, error) {
	since := time.Now().AddDate(0, 0, -days)
	
	query := `
		SELECT 
			COUNT(*) as total,
			COUNT(CASE WHEN status = $2 THEN 1 END) as successful,
			COUNT(CASE WHEN status = $3 THEN 1 END) as failed,
			AVG(CASE WHEN status = $2 AND duration_ms IS NOT NULL THEN duration_ms END) as avg_duration,
			MAX(start_time) as last_execution
		FROM job_executions 
		WHERE job_id = $1 AND start_time >= $4`
	
	var (
		total, successful, failed int
		avgDurationMs            sql.NullFloat64
		lastExecution            sql.NullTime
	)
	
	err := r.db.QueryRowContext(ctx, query, 
		jobID, 
		int(entity.ExecutionStatusSuccess), 
		int(entity.ExecutionStatusFailed),
		since,
	).Scan(&total, &successful, &failed, &avgDurationMs, &lastExecution)
	
	if err != nil {
		return nil, err
	}
	
	stats := &repository.ExecutionStats{
		TotalExecutions:   total,
		SuccessfulCount:   successful,
		FailedCount:       failed,
		AverageRunTime:    0,
		LastExecutionTime: nil,
		SuccessRate:       0,
	}
	
	if avgDurationMs.Valid {
		stats.AverageRunTime = time.Duration(avgDurationMs.Float64) * time.Millisecond
	}
	
	if lastExecution.Valid {
		stats.LastExecutionTime = &lastExecution.Time
	}
	
	if total > 0 {
		stats.SuccessRate = float64(successful) / float64(total) * 100
	}
	
	return stats, nil
}

func (r *ExecutionRepositoryImpl) scanExecution(ctx context.Context, query string, args ...interface{}) (*entity.JobExecution, error) {
	var (
		id, jobID                                    uuid.UUID
		startTime                                    time.Time
		endTime                                      *time.Time
		status                                       int
		result, errorMsg, executedBy                 string
		durationMs                                   *int64
	)

	err := r.db.QueryRowContext(ctx, query, args...).Scan(
		&id, &jobID, &startTime, &endTime, &status, &result, &errorMsg, &executedBy, &durationMs,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("execution not found")
		}
		return nil, err
	}

	return r.buildExecutionEntity(id, jobID, startTime, endTime, status, result, errorMsg, executedBy)
}

func (r *ExecutionRepositoryImpl) scanExecutions(ctx context.Context, query string, args ...interface{}) ([]*entity.JobExecution, error) {
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var executions []*entity.JobExecution

	for rows.Next() {
		var (
			id, jobID                                    uuid.UUID
			startTime                                    time.Time
			endTime                                      *time.Time
			status                                       int
			result, errorMsg, executedBy                 string
			durationMs                                   *int64
		)

		err := rows.Scan(
			&id, &jobID, &startTime, &endTime, &status, &result, &errorMsg, &executedBy, &durationMs,
		)
		if err != nil {
			return nil, err
		}

		execution, err := r.buildExecutionEntity(id, jobID, startTime, endTime, status, result, errorMsg, executedBy)
		if err != nil {
			return nil, err
		}

		executions = append(executions, execution)
	}

	return executions, rows.Err()
}

func (r *ExecutionRepositoryImpl) buildExecutionEntity(
	id, jobID uuid.UUID, startTime time.Time, endTime *time.Time, status int,
	result, errorMsg, executedBy string,
) (*entity.JobExecution, error) {
	return entity.ReconstructJobExecution(
		id, jobID, startTime, endTime, entity.ExecutionStatus(status),
		result, errorMsg, executedBy,
	)
}
