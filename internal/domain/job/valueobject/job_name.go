package valueobject

import "errors"

type JobName struct {
	value string
}

func NewJobName(n string) (JobName, error) {
	if n == "" {
		return JobName{} , errors.New("Job name cannot be empty string.")
	}

	if len(n)  > 100 {
		return JobName{} , errors.New("job name cannot exceed 100 characters.")

	}

	if !isValidJobName(n) {
		return JobName{} , errors.New("invalid job name.")
	}

	return JobName{value: n} , nil
}

func (j JobName )String() string {
	return j.value
}

func (j JobName) Equals(other JobName) bool {
	return j.value == other.value
}

func isValidJobName(n string ) bool {
	for _, c := range n {
		if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9' ) || (c == ' ' || c == '_' || c == '-') )  {
			return false
		}
	}

	return true
}

