package redis

import (
    "context"
    "testing"
    "time"

    "background-job-service/internal/domain/job/entity"
    "background-job-service/internal/domain/job/valueobject"
    
    "github.com/alicebob/miniredis/v2"
    "github.com/go-redis/redis/v8"
    "github.com/google/uuid"
    "github.com/stretchr/testify/suite"
)

type CacheRepositoryTestSuite struct {
    suite.Suite
    redis  *miniredis.Miniredis
    client *redis.Client
    repo   *CacheRepositoryImpl
}

func TestCacheRepository(t *testing.T) {
    suite.Run(t, new(CacheRepositoryTestSuite))
}

func (s *CacheRepositoryTestSuite) SetupTest() {
    var err error
    s.redis, err = miniredis.Run()
    s.Require().NoError(err)

    s.client = redis.NewClient(&redis.Options{
        Addr: s.redis.Addr(),
    })
    s.repo = NewCacheRepositoryImpl(s.client).(*CacheRepositoryImpl)
}

func (s *CacheRepositoryTestSuite) TearDownTest() {
    s.client.Close()
    s.redis.Close()
}

func (s *CacheRepositoryTestSuite) createTestJob() *entity.BackgroundJob {
    jobName, _ := valueobject.NewJobName("test-job")
    schedule, _ := valueobject.NewCronExpression("* * * * *")
    source, _ := valueobject.NewExecutionSource("HTTP", "http://test.com", "GET")
    inputData, _ := valueobject.NewInputData(`{"test": "data"}`)
    status := valueobject.JobStatusActive
    now := time.Now()

    job, err := entity.ReconstructBackgroundJob(
        uuid.New(),
        jobName,
        schedule,
        source,
        inputData,
        status,
        uuid.New(),
        now,
        now,
        nil,
        &now,
    )
    s.Require().NoError(err)
    return job
}

func (s *CacheRepositoryTestSuite) TestSetAndGetJob() {
    ctx := context.Background()
    job := s.createTestJob()
    ttl := time.Minute

    // Test Set
    err := s.repo.SetJob(ctx, job, ttl)
    s.NoError(err)

    // Test Get
    cached, err := s.repo.GetJob(ctx, job.ID())
    s.NoError(err)
    s.NotNil(cached)
    s.Equal(job.ID(), cached.ID())
    s.Equal(job.Name().String(), cached.Name().String())
    s.Equal(job.Status().String(), cached.Status().String())
}

func (s *CacheRepositoryTestSuite) TestSetAndGetExecution() {
    ctx := context.Background()
    execution, err := entity.ReconstructJobExecution(
        uuid.New(),
        uuid.New(),
        time.Now(),
        nil,
        entity.ExecutionStatusRunning,
        "test result",
        "",
        "test-executor",
    )
    s.Require().NoError(err)

    ttl := time.Minute
    err = s.repo.SetExecution(ctx, execution, ttl)
    s.NoError(err)

    cached, err := s.repo.GetExecution(ctx, execution.ID())
    s.NoError(err)
    s.NotNil(cached)
    s.Equal(execution.ID(), cached.ID())
    s.Equal(execution.Status(), cached.Status())
}

func (s *CacheRepositoryTestSuite) TestJobLocking() {
    ctx := context.Background()
    jobID := uuid.New()
    ttl := time.Minute

    // Test lock acquisition
    acquired, err := s.repo.AcquireLock(ctx, jobID, ttl)
    s.NoError(err)
    s.True(acquired)

    // Test duplicate lock
    acquired, err = s.repo.AcquireLock(ctx, jobID, ttl)
    s.NoError(err)
    s.False(acquired)

    // Test lock release
    err = s.repo.ReleaseLock(ctx, jobID)
    s.NoError(err)

    // Test lock reacquisition
    acquired, err = s.repo.AcquireLock(ctx, jobID, ttl)
    s.NoError(err)
    s.True(acquired)
}

func (s *CacheRepositoryTestSuite) TestJobQueue() {
    ctx := context.Background()
    jobID := uuid.New()

    // Test enqueue
    err := s.repo.EnqueueJob(ctx, jobID, 1)
    s.NoError(err)

    // Test queue size
    size, err := s.repo.GetQueueSize(ctx)
    s.NoError(err)
    s.Equal(1, size)

    // Test dequeue
    dequeuedID, err := s.repo.DequeueJob(ctx)
    s.NoError(err)
    s.Equal(jobID, dequeuedID)

    // Test empty queue
    size, err = s.repo.GetQueueSize(ctx)
    s.NoError(err)
    s.Equal(0, size)
}

func (s *CacheRepositoryTestSuite) TestMetrics() {
    ctx := context.Background()
    ttl := time.Minute

    // Test counter
    err := s.repo.IncrementCounter(ctx, "test_counter", ttl)
    s.NoError(err)

    count, err := s.repo.GetCounter(ctx, "test_counter")
    s.NoError(err)
    s.Equal(1, count)

    // Test metric
    err = s.repo.SetMetric(ctx, "test_metric", 42, ttl)
    s.NoError(err)

    value, err := s.repo.GetMetric(ctx, "test_metric")
    s.NoError(err)
    s.Equal(float64(42), value)
}