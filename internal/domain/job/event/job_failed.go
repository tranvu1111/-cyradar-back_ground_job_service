package event

import (
	"time"
	"github.com/google/uuid"
)

const JobFailedEventType = "job.failed"

type JobFailed struct {
	baseDomainEvent
}

func NewJobFailed(jobID uuid.UUID, jobName, reason string, failedAt time.Time) *JobFailed {
	eventData := map[string]interface{}{
		"job_id":    jobID.String(),
		"job_name":  jobName,
		"reason":    reason,
		"failed_at": failedAt.Format(time.RFC3339),
	}

	return &JobFailed{
		baseDomainEvent: newBaseDomainEvent(JobFailedEventType, jobID, eventData),
	}
}

func (e *JobFailed) JobID() uuid.UUID {
	return e.aggregateID
}

func (e *JobFailed) JobName() string {
	return e.eventData["job_name"].(string)
}

func (e *JobFailed) Reason() string {
	return e.eventData["reason"].(string)
}

func (e *JobFailed) FailedAt() time.Time {
	failedAtStr := e.eventData["failed_at"].(string)
	failedAt, _ := time.Parse(time.RFC3339, failedAtStr)
	return failedAt
}