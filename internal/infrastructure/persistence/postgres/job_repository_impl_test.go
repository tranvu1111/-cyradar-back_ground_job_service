package postgres

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"background-job-service/internal/domain/job/entity"
	"background-job-service/internal/domain/job/valueobject"
	
	"github.com/google/uuid"
	_ "github.com/lib/pq"
	"github.com/stretchr/testify/assert"
)

func setupTestDB(t *testing.T) *sql.DB {

	connStr := "host=localhost user=postgres password=tranvu123@ dbname=postgres port=5432 sslmode=disable"
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		t.Fatalf("Failed to connect to test database: %v", err)
	}

	// Create test table
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS background_jobs (
			id UUID PRIMARY KEY,
			name VARCHAR(255) NOT NULL,
			schedule VARCHAR(100) NOT NULL,
			source_type VARCHAR(50) NOT NULL,
			endpoint VARCHAR(255) NOT NULL,
			method VARCHAR(10) NOT NULL,
			input_data JSONB,
			status VARCHAR(20) NOT NULL,
			creator_id UUID NOT NULL,
			created_at TIMESTAMP NOT NULL,
			updated_at TIMESTAMP NOT NULL,
			last_execution TIMESTAMP,
			next_execution TIMESTAMP
		)
	`)
	if err != nil {
		t.Fatalf("Failed to create test table: %v", err)
	}

	return db
}

func cleanupTestDB(t *testing.T, db *sql.DB) {
	_, err := db.Exec("DROP TABLE IF EXISTS background_jobs")
	if err != nil {
		t.Fatalf("Failed to cleanup test database: %v", err)
	}
	db.Close()
}

func createTestJob(t *testing.T) *entity.BackgroundJob {
	jobName, _ := valueobject.NewJobName("test-job")
	schedule, _ := valueobject.NewCronExpression("* * * * *")
	source, _ := valueobject.NewExecutionSource("HTTP", "http://test.com", "GET")
	inputData, _ := valueobject.NewInputData(`{"key": "value"}`)
	status := valueobject.JobStatusActive
	creatorID := uuid.New()
	now := time.Now()

	job, err := entity.ReconstructBackgroundJob(
		uuid.New(),
		jobName,
		schedule,
		source,
		inputData,
		status,
		creatorID,
		now,
		now,
		nil,
		&now,
	)

	if err != nil {
		t.Fatalf("Failed to create test job: %v", err)
	}

	return job
}

func TestJobRepository_Save(t *testing.T) {
	db := setupTestDB(t)
	defer cleanupTestDB(t, db)

	repo := NewJobRepositoryImpl(db)
	ctx := context.Background()
	
	job := createTestJob(t)

	err := repo.Save(ctx, job)
	assert.NoError(t, err)

	// Verify job was saved
	saved, err := repo.FindByID(ctx, job.ID())
	assert.NoError(t, err)
	assert.NotNil(t, saved)
	assert.Equal(t, job.ID(), saved.ID())
	assert.Equal(t, job.Name().String(), saved.Name().String())
}

func TestJobRepository_FindByID(t *testing.T) {
	db := setupTestDB(t)
	defer cleanupTestDB(t, db)

	repo := NewJobRepositoryImpl(db)
	ctx := context.Background()

	// Test non-existing job
	nonExistingID := uuid.New()
	job, err := repo.FindByID(ctx, nonExistingID)
	assert.Error(t, err)
	assert.Nil(t, job)

	// Test existing job
	testJob := createTestJob(t)
	err = repo.Save(ctx, testJob)
	assert.NoError(t, err)

	found, err := repo.FindByID(ctx, testJob.ID())
	assert.NoError(t, err)
	assert.NotNil(t, found)
	assert.Equal(t, testJob.ID(), found.ID())
}

func TestJobRepository_Update(t *testing.T) {
	db := setupTestDB(t)
	defer cleanupTestDB(t, db)

	repo := NewJobRepositoryImpl(db)
	ctx := context.Background()

	job := createTestJob(t)
	err := repo.Save(ctx, job)
	assert.NoError(t, err)

	// Update job status
	newStatus, _ := valueobject.NewJobStatus("PAUSED")
	err = repo.UpdateStatus(ctx, job.ID(), newStatus)
	assert.NoError(t, err)

	// Verify update
	updated, err := repo.FindByID(ctx, job.ID())
	assert.NoError(t, err)
	assert.Equal(t, newStatus.String(), updated.Status().String())
}

func TestJobRepository_Delete(t *testing.T) {
	db := setupTestDB(t)
	defer cleanupTestDB(t, db)

	repo := NewJobRepositoryImpl(db)
	ctx := context.Background()

	job := createTestJob(t)
	err := repo.Save(ctx, job)
	assert.NoError(t, err)

	// Delete job
	err = repo.Delete(ctx, job.ID())
	assert.NoError(t, err)

	// Verify job is deleted (should return error)
	found, err := repo.FindByID(ctx, job.ID())
	assert.Error(t, err)
	assert.Nil(t, found)
}

func TestJobRepository_ExistsByName(t *testing.T) {
	db := setupTestDB(t)
	defer cleanupTestDB(t, db)

	repo := NewJobRepositoryImpl(db)
	ctx := context.Background()

	job := createTestJob(t)
	err := repo.Save(ctx, job)
	assert.NoError(t, err)

	// Test existing name
	exists, err := repo.ExistsByName(ctx, job.Name())
	assert.NoError(t, err)
	assert.True(t, exists)

	// Test non-existing name
	nonExistingName, _ := valueobject.NewJobName("non-existing")
	exists, err = repo.ExistsByName(ctx, nonExistingName)
	assert.NoError(t, err)
	assert.False(t, exists)
}