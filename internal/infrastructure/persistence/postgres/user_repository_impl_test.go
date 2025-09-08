package postgres

import (
    "context"
    "database/sql"
    "testing"
    "time"
    "fmt"
    

    "background-job-service/internal/domain/job/entity"
    "background-job-service/internal/domain/job/valueobject"
    
    "github.com/google/uuid"
    _ "github.com/lib/pq"
    "github.com/stretchr/testify/suite"
)

type JobRepositoryTestSuite struct {
    suite.Suite
    db   *sql.DB
    repo *JobRepositoryImpl
}

func TestJobRepository(t *testing.T) {
    suite.Run(t, new(JobRepositoryTestSuite))
}

func (s *JobRepositoryTestSuite) SetupSuite() {
    // Get connection details from environment variables
    

    connStr := fmt.Sprintf(        
        "host=localhost user=postgres password=tranvu123@ dbname=postgres port=5432 sslmode=disable",
    )

    var err error
    s.db, err = sql.Open("postgres", connStr)
    s.Require().NoError(err)

    // Create test table
    _, err = s.db.Exec(`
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
    s.Require().NoError(err)

    s.repo = NewJobRepositoryImpl(s.db).(*JobRepositoryImpl)
}

func (s *JobRepositoryTestSuite) TearDownSuite() {
    _, err := s.db.Exec("DROP TABLE IF EXISTS background_jobs")
    s.Require().NoError(err)
    s.db.Close()
}

func (s *JobRepositoryTestSuite) SetupTest() {
    // Clean up any existing data before each test
    _, err := s.db.Exec("DELETE FROM background_jobs")
    s.Require().NoError(err)
}

func (s *JobRepositoryTestSuite) createTestJob() *entity.BackgroundJob {
    jobName, err := valueobject.NewJobName("test-job")
    s.Require().NoError(err)
    
    schedule, err := valueobject.NewCronExpression("* * * * *")
    s.Require().NoError(err)
    
    source, err := valueobject.NewExecutionSource("HTTP", "http://test.com", "GET")
    s.Require().NoError(err)
    
    inputData, err := valueobject.NewInputData(`{"key": "value"}`)
    s.Require().NoError(err)
    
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
    s.Require().NoError(err)

    return job
}

func (s *JobRepositoryTestSuite) TestSave() {
    job := s.createTestJob()
    ctx := context.Background()

    err := s.repo.Save(ctx, job)
    s.Require().NoError(err)

    saved, err := s.repo.FindByID(ctx, job.ID())
    s.Require().NoError(err)
    s.NotNil(saved)
    s.Equal(job.ID(), saved.ID())
    s.Equal(job.Name().String(), saved.Name().String())
}

func (s *JobRepositoryTestSuite) TestFindByID() {
    ctx := context.Background()

    // Test non-existing job
    nonExistingID := uuid.New()
    job, err := s.repo.FindByID(ctx, nonExistingID)
    s.Error(err)
    s.Nil(job)

    // Test existing job
    testJob := s.createTestJob()
    err = s.repo.Save(ctx, testJob)
    s.Require().NoError(err)

    found, err := s.repo.FindByID(ctx, testJob.ID())
    s.NoError(err)
    s.NotNil(found)
    s.Equal(testJob.ID(), found.ID())
}

func (s *JobRepositoryTestSuite) TestUpdate() {
    ctx := context.Background()
    job := s.createTestJob()
    
    err := s.repo.Save(ctx, job)
    s.Require().NoError(err)

    newStatus, _ := valueobject.NewJobStatus("PAUSED")
    err = s.repo.UpdateStatus(ctx, job.ID(), newStatus)
    s.NoError(err)

    updated, err := s.repo.FindByID(ctx, job.ID())
    s.NoError(err)
    s.Equal(newStatus.String(), updated.Status().String())
}

func (s *JobRepositoryTestSuite) TestDelete() {
    ctx := context.Background()
    job := s.createTestJob()
    
    err := s.repo.Save(ctx, job)
    s.Require().NoError(err)

    err = s.repo.Delete(ctx, job.ID())
    s.NoError(err)

    found, err := s.repo.FindByID(ctx, job.ID())
    s.Error(err)
    s.Nil(found)
}

func (s *JobRepositoryTestSuite) TestExistsByName() {
    ctx := context.Background()
    job := s.createTestJob()
    
    err := s.repo.Save(ctx, job)
    s.Require().NoError(err)

    exists, err := s.repo.ExistsByName(ctx, job.Name())
    s.NoError(err)
    s.True(exists)

    nonExistingName, _ := valueobject.NewJobName("non-existing")
    exists, err = s.repo.ExistsByName(ctx, nonExistingName)
    s.NoError(err)
    s.False(exists)
}