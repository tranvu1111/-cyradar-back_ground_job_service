package query

import "github.com/google/uuid"


type GetExecutionStats struct {
	JobID     uuid.UUID `json:"job_id"`
	RequestBy uuid.UUID `json:"request_by validate:"required"`
	Days		int 	`json:"days" validate:"min=1,max=100`
}