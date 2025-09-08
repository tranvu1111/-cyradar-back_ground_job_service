package valueobject

import (
	"encoding/json"
	"errors"
	// "testing"
)

type InputData struct {
	data map[string]interface{}
}

func NewInputData(jsonData string) (InputData, error) {
	if jsonData == "" {
		return InputData{data: make(map[string]interface{})}, nil
	}
	
	var data map[string]interface{}
	if err := json.Unmarshal([]byte(jsonData), &data); err != nil {
		return InputData{}, errors.New("invalid JSON data: " + err.Error())
	}
	
	return InputData{data: data}, nil
}

func NewInputDataFromMap(data map[string]interface{}) InputData {
	if data == nil {
		data = make(map[string]interface{})
	}
	return InputData{data: data}
}

func (i InputData) ToJSON() (string, error) {
	if len(i.data) == 0 {
		return "{}", nil
	}
	
	jsonBytes, err := json.Marshal(i.data)
	if err != nil {
		return "", err
	}
	return string(jsonBytes), nil
}

func (i InputData) Get(key string) (interface{}, bool) {
	val, exists := i.data[key]
	return val, exists
}

func (i InputData) GetString(key string) (string, bool) {
	if val, exists := i.data[key]; exists {
		if str, ok := val.(string); ok {
			return str, true
		}
	}
	return "", false
}

func (i InputData) GetInt(key string) (int, bool) {
	if val, exists := i.data[key]; exists {
		if num, ok := val.(float64); ok { // JSON numbers are float64
			return int(num), true
		}
	}
	return 0, false
}

func (i InputData) IsEmpty() bool {
	return len(i.data) == 0
}

func (i InputData) Equals(other InputData) bool {
	if len(i.data) != len(other.data) {
		return false
	}
	
	thisJSON, _ := i.ToJSON()
	otherJSON, _ := other.ToJSON()
	return thisJSON == otherJSON
}

func (i InputData) Clone() InputData {
	clone := make(map[string]interface{})
	for k, v := range i.data {
		clone[k] = v
	}
	return InputData{data: clone}
}


// unit testing 

