package entity

import (
	"background-job-service/internal/domain/job/event"
	"background-job-service/internal/domain/job/valueobject"
	"github.com/google/uuid"
	"time"
)

type BackgroundJob struct {
	id            uuid.UUID
	name          valueobject.JobName
	schedule      valueobject.CronExpression
	source        valueobject.ExecutionSource
	inputData     valueobject.InputData
	status        valueobject.JobStatus
	creatorID     uuid.UUID
	createdAt     time.Time
	updatedAt     time.Time
	lastExecution *time.Time
	nextExecution *time.Time
	events        []event.DomainEvent
}

func ReconstructBackgroundJob(
	id uuid.UUID,
	name valueobject.JobName,
	schedule valueobject.CronExpression,
	source valueobject.ExecutionSource,
	inputData valueobject.InputData,
	status valueobject.JobStatus,
	creatorID uuid.UUID,
	createdAt time.Time,
	updatedAt time.Time,
	lastExecution *time.Time,
	nextExecution *time.Time,
) (*BackgroundJob, error) {
	return &BackgroundJob{
		id:            id,
		name:          name,
		schedule:      schedule,
		source:        source,
		inputData:     inputData,
		status:        status,
		creatorID:     creatorID,
		createdAt:     createdAt,
		updatedAt:     updatedAt,
		lastExecution: lastExecution,
		nextExecution: nextExecution,
		events:        make([]event.DomainEvent, 0),
	}, nil
}

func NewBackgroundJob(
	name valueobject.JobName,
	schedule valueobject.CronExpression,
	source valueobject.ExecutionSource,
	inputData valueobject.InputData,
	creatorID uuid.UUID,
) (*BackgroundJob, error) {

	job := &BackgroundJob{
		id:        uuid.New(),
		name:      name,
		schedule:  schedule,
		source:    source,
		inputData: inputData,
		status:    valueobject.JobStatusActive,
		creatorID: creatorID,
		createdAt: time.Now(),
		updatedAt: time.Now(),
		events:    make([]event.DomainEvent, 0),
	}

	// Calculate next execution
	nextExec, err := schedule.NextExecution(time.Now())
	if err != nil {
		return nil, err
	}
	job.nextExecution = &nextExec

	// Add domain event
	job.addEvent(event.NewJobRegistered(job.id, job.name.String(), creatorID))

	return job, nil
}

func (j *BackgroundJob) ID() uuid.UUID {
	return j.id
}

func (j *BackgroundJob) Name() valueobject.JobName {
	return j.name
}

func (j *BackgroundJob) Schedule() valueobject.CronExpression {
	return j.schedule
}

func (j *BackgroundJob) Source() valueobject.ExecutionSource {
	return j.source
}

func (j *BackgroundJob) InputData() valueobject.InputData {
	return j.inputData
}

func (j *BackgroundJob) Status() valueobject.JobStatus {
	return j.status
}

func (j *BackgroundJob) CreatorID() uuid.UUID {
	return j.creatorID
}

func (j *BackgroundJob) CreatedAt() time.Time {
	return j.createdAt
}

func (j *BackgroundJob) UpdatedAt() time.Time {
	return j.updatedAt
}

func (j *BackgroundJob) LastExecution() *time.Time {
	return j.lastExecution
}

func (j *BackgroundJob) NextExecution() *time.Time {
	return j.nextExecution
}

func (j *BackgroundJob) IsReadyToExecute() bool {
	if j.nextExecution == nil {
		return false
	}
	return time.Now().After(*j.nextExecution) && j.status == valueobject.JobStatusActive
}

func (j *BackgroundJob) MarkAsExecuted() error {
	now := time.Now()
	j.lastExecution = &now
	j.updatedAt = now

	// Calculate next execution
	nextExec, err := j.schedule.NextExecution(now)
	if err != nil {
		return err
	}
	j.nextExecution = &nextExec

	j.addEvent(event.NewJobExecuted(j.id, j.name.String(), now))
	return nil
}

func (j *BackgroundJob) MarkAsFailed(reason string) {
	now := time.Now()
	j.updatedAt = now
	j.addEvent(event.NewJobFailed(j.id, j.name.String(), reason, now))
}

func (j *BackgroundJob) Update(
	name valueobject.JobName,
	schedule valueobject.CronExpression,
	source valueobject.ExecutionSource,
	inputData valueobject.InputData,
) error {
	j.name = name
	j.schedule = schedule
	j.source = source
	j.inputData = inputData
	j.updatedAt = time.Now()

	// Recalculate next execution
	nextExec, err := schedule.NextExecution(time.Now())
	if err != nil {
		return err
	}
	j.nextExecution = &nextExec

	// j.addEvent(event.NewJobUpdated(j.id, j.name.String()))
	return nil
}

func (j *BackgroundJob) Deactivate() {
	j.status = valueobject.JobStatusInActive
	j.updatedAt = time.Now()
}

func (j *BackgroundJob) Activate() {
	j.status = valueobject.JobStatusActive
	j.updatedAt = time.Now()

	// Recalculate next execution
	nextExec, _ := j.schedule.NextExecution(time.Now())
	j.nextExecution = &nextExec
}

func (j *BackgroundJob) Events() []event.DomainEvent {
	return j.events
}

func (j *BackgroundJob) ClearEvents() {
	j.events = make([]event.DomainEvent, 0)
}

func (j *BackgroundJob) addEvent(e event.DomainEvent) {
	j.events = append(j.events, e)
}
