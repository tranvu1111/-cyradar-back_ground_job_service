package valueobject

import (
	"errors"
	"net/url"
	"strings"

	
)

type SourceType string

const (
	SourceTypeHTTP     SourceType = "HTTP"

)

type ExecutionSource struct {
	sourceType SourceType
	endpoint string
	method string
}


func NewExecutionSource(sourceType SourceType, endpoint, method string) (ExecutionSource, error) {
	endpoint = strings.TrimSpace(endpoint)

	if endpoint == "" {
		return ExecutionSource{} , errors.New("endpoint cannot be empty")
	}

	switch sourceType {
	case SourceTypeHTTP :
		if _, err := url.ParseRequestURI(endpoint); err != nil {
			return ExecutionSource{} , errors.New("Invalid HTTP url:" + err.Error())
		}

		method = strings.ToUpper(strings.TrimSpace(method))
		if method == "" {
			method = "POST"
		}

		if !isValidHTTPMethod(method) {
			return ExecutionSource{} , errors.New("invalid HTTP method: " + method)
		}

	default:
		return ExecutionSource{}, errors.New("unsupported source type: " + string(sourceType))
	}

	return ExecutionSource{
		sourceType: sourceType,
		endpoint:   endpoint,
		method:     method,
	}, nil
}

func (e ExecutionSource) SourceType() SourceType {
	return e.sourceType
}

func (e ExecutionSource) Endpoint() string {
	return e.endpoint
}

func (e ExecutionSource) Method() string {
	return e.method
}

func (e ExecutionSource) String() string {
	if e.method != "" {
		return string(e.sourceType) + ":" + e.method + ":" + e.endpoint
	}
	return string(e.sourceType) + ":" + e.endpoint
}

func (e ExecutionSource) Equals(other ExecutionSource) bool {
	return e.sourceType == other.sourceType && 
		   e.endpoint == other.endpoint && 
		   e.method == other.method
}

func isValidHTTPMethod(method string ) bool {
	validMethods := []string{"GET", "POST", "PUT", "DELETE", "PATCH", "HEAD", "OPTIONS"}
	for _,v := range validMethods {
		if method == v {
			return true
		}
	}

	return false
}