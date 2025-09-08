package query

import "github.com/google/uuid"

type GetExecResult struct {
	Id          uuid.UUID	`json:"id"`
	JobID       uuid.UUID	`json:"job_id"`
	StartTime   string		`json:"start_time"`
	EndTime     string		`json:"end_time"`
	Status      string		`json:"status"`
	Result      string		`json:"result"`
	ErrorMsg    string		`json:"error_msg"`
	ExecutedBy  string		`json:"executed_by"` 
}