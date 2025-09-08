package postgres

import (
	"context"
	"database/sql"
	"fmt"
	
	"testing"
	"time"

	"background-job-service/internal/domain/job/entity"

	"github.com/google/uuid"
	_ "github.com/lib/pq"
	"github.com/stretchr/testify/suite"
)

type ExecutionRepositoryTestSuite struct {
	suite.Suite
	db   *sql.DB
	repo *ExecutionRepositoryImpl
}

func TestExecutionRepository(t *testing.T) {
	suite.Run(t, new(ExecutionRepositoryTestSuite))
}

func (s *ExecutionRepositoryTestSuite) SetupSuite() {
	// Database connection parameters
	

	connStr := fmt.Sprintf(
		"host=localhost user=postgres password=tranvu123@ dbname=postgres port=5432 sslmode=disable",
	)

	var err error
	s.db, err = sql.Open("postgres", connStr)
	s.Require().NoError(err)

	// Create test table
	_, err = s.db.Exec(`
        CREATE TABLE IF NOT EXISTS job_executions (
            id UUID PRIMARY KEY,
            job_id UUID NOT NULL,
            start_time TIMESTAMP NOT NULL,
            end_time TIMESTAMP,
            status INTEGER NOT NULL,
            result TEXT,
            error_msg TEXT,
            executed_by TEXT NOT NULL,
            duration_ms BIGINT
        )
    `)
	s.Require().NoError(err)

	s.repo = NewExecutionRepositoryImpl(s.db).(*ExecutionRepositoryImpl)
}

func (s *ExecutionRepositoryTestSuite) TearDownSuite() {
	_, err := s.db.Exec("DROP TABLE IF EXISTS job_executions")
	s.Require().NoError(err)
	s.db.Close()
}

func (s *ExecutionRepositoryTestSuite) SetupTest() {
	// Clean up before each test
	_, err := s.db.Exec("DELETE FROM job_executions")
	s.Require().NoError(err)
}

func (s *ExecutionRepositoryTestSuite) createTestExecution(status entity.ExecutionStatus) *entity.JobExecution {
	execution, err := entity.ReconstructJobExecution(
		uuid.New(),
		uuid.New(),
		time.Now(),
		nil,
		status,
		"test result",
		"",
		"test-executor",
	)
	s.Require().NoError(err)
	return execution
}

func (s *ExecutionRepositoryTestSuite) TestSave() {
	ctx := context.Background()
	execution := s.createTestExecution(entity.ExecutionStatusRunning)

	err := s.repo.Save(ctx, execution)
	s.NoError(err)

	saved, err := s.repo.FindByID(ctx, execution.ID())
	s.NoError(err)
	s.NotNil(saved)
	s.Equal(execution.ID(), saved.ID())
	s.Equal(execution.JobID(), saved.JobID())
	s.Equal(execution.Status(), saved.Status())
}

func (s *ExecutionRepositoryTestSuite) TestUpdate() {
	ctx := context.Background()
	execution := s.createTestExecution(entity.ExecutionStatusRunning)

	// Save initial execution
	err := s.repo.Save(ctx, execution)
	s.NoError(err)

	// Update execution
	endTime := time.Now()
	execution, err = entity.ReconstructJobExecution(
		execution.ID(),
		execution.JobID(),
		execution.StartTime(),
		&endTime,
		entity.ExecutionStatusSuccess,
		"updated result",
		"",
		execution.ExecutedBy(),
	)
	s.Require().NoError(err)

	err = s.repo.Update(ctx, execution)
	s.NoError(err)

	// Verify update
	updated, err := s.repo.FindByID(ctx, execution.ID())
	s.NoError(err)
	s.Equal(entity.ExecutionStatusSuccess, updated.Status())
	s.Equal("updated result", updated.Result())
	s.NotNil(updated.EndTime())
}

func (s *ExecutionRepositoryTestSuite) TestFindByJobID() {
	ctx := context.Background()
	jobID := uuid.New()

	// Create multiple executions for the same job
	for i := 0; i < 3; i++ {
		execution, err := entity.ReconstructJobExecution(
			uuid.New(),
			jobID,
			time.Now(),
			nil,
			entity.ExecutionStatusRunning,
			fmt.Sprintf("result-%d", i),
			"",
			"test-executor",
		)
		s.Require().NoError(err)
		s.NoError(s.repo.Save(ctx, execution))
	}

	// Test finding executions
	executions, err := s.repo.FindByJobID(ctx, jobID, 10, 0)
	s.NoError(err)
	s.Len(executions, 3)
}

func (s *ExecutionRepositoryTestSuite) TestGetExecutionStats() {
	ctx := context.Background()
	jobID := uuid.New()

	// Create mix of successful and failed executions
	for i := 0; i < 5; i++ {
		status := entity.ExecutionStatusSuccess
		if i%2 == 0 {
			status = entity.ExecutionStatusFailed
		}

		startTime := time.Now().Add(-time.Hour * 24)
		endTime := startTime.Add(time.Minute)

		execution, err := entity.ReconstructJobExecution(
			uuid.New(),
			jobID,
			startTime,
			&endTime,
			status,
			fmt.Sprintf("result-%d", i),
			"",
			"test-executor",
		)
		s.Require().NoError(err)
		s.NoError(s.repo.Save(ctx, execution))
	}

	// Get stats
	stats, err := s.repo.GetExecutionStats(ctx, jobID, 7)
	s.NoError(err)
	s.Equal(5, stats.TotalExecutions)
	s.Equal(2, stats.SuccessfulCount)
	s.Equal(3, stats.FailedCount)
	s.InDelta(40.0, stats.SuccessRate, 0.1)
}

func (s *ExecutionRepositoryTestSuite) TestDeleteOlderThan() {
	ctx := context.Background()

	// Create old and new executions
	oldTime := time.Now().Add(-48 * time.Hour)
	newTime := time.Now()

	// Old execution
	oldExec, err := entity.ReconstructJobExecution(
		uuid.New(),
		uuid.New(),
		oldTime,
		&oldTime,
		entity.ExecutionStatusSuccess,
		"old result",
		"",
		"test-executor",
	)
	s.Require().NoError(err)
	s.NoError(s.repo.Save(ctx, oldExec))

	// New execution
	newExec, err := entity.ReconstructJobExecution(
		uuid.New(),
		uuid.New(),
		newTime,
		&newTime,
		entity.ExecutionStatusSuccess,
		"new result",
		"",
		"test-executor",
	)
	s.Require().NoError(err)
	s.NoError(s.repo.Save(ctx, newExec))

	// Delete old executions
	cutoff := time.Now().Add(-24 * time.Hour)
	err = s.repo.DeleteOlderThan(ctx, cutoff)
	s.NoError(err)

	// Verify only new execution remains
	count, err := s.repo.CountByDateRange(ctx, cutoff, time.Now())
	s.NoError(err)
	s.Equal(1, count)
}
