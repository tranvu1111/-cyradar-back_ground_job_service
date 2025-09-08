package query

import (
	"github.com/google/uuid"
)

type GetJobQuery struct {
	JobID     uuid.UUID `json:"job_id" validate:"required"`
	RequestBy uuid.UUID `json:"request_by" validate:"required"`
}

type GetJobResult struct {
	ID            uuid.UUID              `json:"id"`
	Name          string                 `json:"name"`
	Schedule      string                 `json:"schedule"`
	SourceType    string                 `json:"source_type"`
	Endpoint      string                 `json:"endpoint"`
	Method        string                 `json:"method,omitempty"`
	InputData     map[string]interface{} `json:"input_data"`
	Status        string                 `json:"status"`
	CreatorID     uuid.UUID              `json:"creator_id"`
	CreatedAt     string                 `json:"created_at"`
	UpdatedAt     string                 `json:"updated_at"`
	LastExecution *string                `json:"last_execution,omitempty"`
	NextExecution *string                `json:"next_execution,omitempty"`
}
