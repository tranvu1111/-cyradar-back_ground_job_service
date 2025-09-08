package query

import (
	"github.com/google/uuid"
)

type GetExecutionHistoryQuery struct {
	JobID     uuid.UUID `json:"job_id"`
	RequestBy uuid.UUID `json:"request_by validate:"required"`
	Limit     int       `json:"limit" validate:"min=1,max=100`
	Offset    int       `json:"offset" validate:"min=0"`
	Status    *string   `json:"status,omitempty"`
}

type GetExecutionHistoryResult struct {
	Executions []GetExecResult `json:"executions"`
	Total      int             `json:"total"`
	Limit      int             `json:"limit"`
	Offset     int             `json:"offset"`
	HasMore    bool            `json:"has_more"`
}
