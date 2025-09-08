package command

import "github.com/google/uuid"

type RegisterJobCommand struct {
	Name         string                 `json:"name" validate:"required,max=100"`
	Schedule     string                 `json:"schedule" validate:"required"`
	SourceType   string                 `json:"source_type" validate:"required,oneof=HTTP GRPC INTERNAL"`
	Endpoint     string                 `json:"endpoint" validate:"required"`
	Method       string                 `json:"method"`
	InputData    map[string]interface{} `json:"input_data"`
	CreatorID    uuid.UUID              `json:"creator_id" validate:"required"`
}

type RegisterJobResult struct {
	JobID uuid.UUID `json:"job_id"`
}