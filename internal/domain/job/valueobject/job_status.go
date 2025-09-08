package valueobject

import (
	"errors"
)

type JobStatus struct {
	value string
}


var (
	JobStatusActive = JobStatus{"ACTIVE"}
	JobStatusInActive = JobStatus{"INACTIVE"}
	JobStatusPaused = JobStatus{"PAUSED"}
	JobStatusDeleted  = JobStatus{"DELETED"}
)

func NewJobStatus(status string) (JobStatus, error) {
	switch status {
	case "ACTIVE":
		return JobStatusActive, nil
	case "INACTIVE":
		return JobStatusInActive, nil
	case "PAUSED":
		return JobStatusPaused, nil
	case "DELETED":
		return JobStatusDeleted, nil
	default:
		return JobStatus{}, errors.New("invalid job status: " + status)
	}
}

func (s JobStatus) String() string {
	return s.value
}

func (s JobStatus) IsExecutable() bool {
	return s == JobStatusActive
}

func (s JobStatus) Equals(other JobStatus) bool {
	return s.value == other.value
}

func (s JobStatus) IsValid() bool {
	return s.value == "ACTIVE" || s.value == "INACTIVE" || s.value == "PAUSED" || s.value == "DELETED"
}

// Helper function for backward compatibility
func JobStatusFromString(status string) JobStatus {
	jobStatus, err := NewJobStatus(status)
	if err != nil {
		return JobStatusInActive // default fallback
	}
	return jobStatus
}

