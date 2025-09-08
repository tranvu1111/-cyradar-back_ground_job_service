package event

import (
	
	"github.com/google/uuid"
)

const JobRegisteredEventType = "job.registered"

type JobRegistered struct {
	baseDomainEvent
}

func NewJobRegistered(jobID uuid.UUID , jobName string,creatorID  uuid.UUID ) *JobRegistered {
	eventData := map[string]interface{} {
		"job_id":jobID.String(),
		"job_name" : jobName,
		"creatorID" : creatorID.String(),
	}

	return &JobRegistered{
		baseDomainEvent: newBaseDomainEvent(JobRegisteredEventType,jobID,eventData),
	}
}

func (e *JobRegistered) JobID() uuid.UUID {
	return e.aggregateID
}

func (e *JobRegistered) JobName() string {
	return e.eventData["job_name"].(string)
}

func (e *JobRegistered) CreatorID() uuid.UUID {
	creatorIDStr := e.eventData["creator_id"].(string)
	creatorID, _ := uuid.Parse(creatorIDStr)
	return creatorID
}	