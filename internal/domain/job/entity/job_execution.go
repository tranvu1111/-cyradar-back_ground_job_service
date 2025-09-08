// internal/domain/job/entity/job_execution.go
package entity

import (
	// "strconv"
	"time"

	"github.com/google/uuid"
)

type ExecutionStatus int

const (
	ExecutionStatusPending ExecutionStatus = iota // 0
	ExecutionStatusRunning                        // 1
	ExecutionStatusSuccess                        // 2
	ExecutionStatusFailed                         // 3
)



type JobExecution struct {
	id          uuid.UUID
	jobID       uuid.UUID
	startTime   time.Time
	endTime     *time.Time
	status      ExecutionStatus
	result      string
	errorMsg    string
	executedBy  string // system, user, etc.
}

func NewJobExecution(jobID uuid.UUID, executedBy string) *JobExecution {
	return &JobExecution{
		id:         uuid.New(),
		jobID:      jobID,
		startTime:  time.Now(),
		status:     ExecutionStatusPending,
		executedBy: executedBy,
	}
}


func (e *JobExecution) ID() uuid.UUID {
	return e.id
}

func (e *JobExecution) JobID() uuid.UUID {
	return e.jobID
}

func (e *JobExecution) StartTime() time.Time {
	return e.startTime
}

func (e *JobExecution) EndTime() *time.Time {
	return e.endTime
}

func (e *JobExecution) Status() ExecutionStatus {
	return e.status
}

func (e *JobExecution) StatusString() string {
	switch e.status {
	case ExecutionStatusPending:
		return "Pending"
	case ExecutionStatusRunning:
		return "Running"
	case ExecutionStatusSuccess:
		return "Success"
	case ExecutionStatusFailed:
		return "Failed"
	default:
		return "Unknown"
	}
}

func (e *JobExecution) Result() string {
	return e.result
}

func (e *JobExecution) ErrorMsg() string {
	return e.errorMsg
}

func (e *JobExecution) ExecutedBy() string {
	return e.executedBy
}

func (e *JobExecution) Start() {
	e.status = ExecutionStatusRunning
	e.startTime = time.Now()
}

func (e *JobExecution) Complete(result string) {
	now := time.Now()
	e.endTime = &now
	e.status = ExecutionStatusSuccess
	e.result = result
}

func (e *JobExecution) Fail(errorMsg string) {
	now := time.Now()
	e.endTime = &now
	e.status = ExecutionStatusFailed
	e.errorMsg = errorMsg
}

func (e *JobExecution) Duration() time.Duration {
	if e.endTime == nil {
		return time.Since(e.startTime)
	}
	return e.endTime.Sub(e.startTime)
}

func ReconstructJobExecution(
	id uuid.UUID,
	jobID uuid.UUID,
	startTime time.Time,
	endTime *time.Time,
	status ExecutionStatus,
	result string,
	errorMsg string,
	executedBy string,
) (*JobExecution, error) {	
	// If all validations pass, return the new JobExecution struct.
	return &JobExecution{
		id:         id,
		jobID:      jobID,
		startTime:  startTime,
		endTime:    endTime,
		status:     status,
		result:     result,
		errorMsg:   errorMsg,
		executedBy: executedBy,
	}, nil
}

