package event

import (
	"time"
	"github.com/google/uuid"
)

const JobExecutedEventType = "job.executed"

type JobExecuted struct {
	baseDomainEvent
}

func NewJobExecuted(jobID uuid.UUID, jobName string, executedAt time.Time) *JobExecuted {
	eventData := map[string]interface{}{
		"job_id":      jobID.String(),
		"job_name":    jobName,
		"executed_at": executedAt.Format(time.RFC3339),
	}

	return &JobExecuted{
		baseDomainEvent: newBaseDomainEvent(JobExecutedEventType, jobID, eventData),
	}
}

func (e *JobExecuted) JobID() uuid.UUID {
	return e.aggregateID
}

func (e *JobExecuted) JobName() string {
	return e.eventData["job_name"].(string)
}

func (e *JobExecuted) ExecutedAt() time.Time {
	executedAtStr := e.eventData["executed_at"].(string)
	executedAt, _ := time.Parse(time.RFC3339, executedAtStr)
	return executedAt
}
