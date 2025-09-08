package query

import "github.com/google/uuid"

type ListJobsQuery struct {
	RequestBy uuid.UUID  `json:"request_by" validate:"required"`
	CreatorID *uuid.UUID `json:"creator_id,omitempty"`
	Status    *string    `json:"status,omitempty`
	Limit     int        `json:"limit" validate:"min=1,max=100`
	Offset    int        `json:"offset" validate:"min=0"`
}

type ListJobsResult struct {
	Jobs    []GetJobResult `json:"jobs"`
	Total   int            `json:"total"`
	Limit   int            `json:"limit"`
	Offset  int            `json:"offset"`
	HasMore bool           `json:"has_more"`
}
