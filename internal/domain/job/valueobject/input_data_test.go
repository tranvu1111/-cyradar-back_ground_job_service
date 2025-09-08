// go
package valueobject

import (
	"reflect"
	"testing"
)

func TestNewInputData(t *testing.T) {
	validJSON := `{"foo":"bar","num":42}`
	invalidJSON := `{"foo":bar}`
	emptyJSON := ""

	id, err := NewInputData(validJSON)
	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}
	if id.data["foo"] != "bar" || id.data["num"] != float64(42) {
		t.Errorf("unexpected data: %v", id.data)
	}

	id, err = NewInputData(invalidJSON)
	if err == nil {
		t.Errorf("expected error for invalid JSON")
	}

	id, err = NewInputData(emptyJSON)
	if err != nil {
		t.Errorf("expected no error for empty JSON, got %v", err)
	}
	if !id.IsEmpty() {
		t.Errorf("expected empty data for empty JSON")
	}
}

func TestNewInputDataFromMap(t *testing.T) {
	m := map[string]interface{}{"a": 1}
	id := NewInputDataFromMap(m)
	if !reflect.DeepEqual(id.data, m) {
		t.Errorf("expected %v, got %v", m, id.data)
	}

	id = NewInputDataFromMap(nil)
	if len(id.data) != 0 {
		t.Errorf("expected empty map for nil input")
	}
}

func TestToJSON(t *testing.T) {
	id := NewInputDataFromMap(map[string]interface{}{"x": "y"})
	jsonStr, err := id.ToJSON()
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if jsonStr != `{"x":"y"}` {
		t.Errorf("unexpected JSON: %s", jsonStr)
	}

	id = NewInputDataFromMap(nil)
	jsonStr, err = id.ToJSON()
	if err != nil || jsonStr != "{}" {
		t.Errorf("expected '{}', got %s, err %v", jsonStr, err)
	}
}

func TestGet(t *testing.T) {
	id := NewInputDataFromMap(map[string]interface{}{"foo": "bar"})
	val, ok := id.Get("foo")
	if !ok || val != "bar" {
		t.Errorf("expected 'bar', got %v", val)
	}
	_, ok = id.Get("missing")
	if ok {
		t.Errorf("expected false for missing key")
	}
}

func TestGetString(t *testing.T) {
	id := NewInputDataFromMap(map[string]interface{}{"foo": "bar", "num": 123})
	str, ok := id.GetString("foo")
	if !ok || str != "bar" {
		t.Errorf("expected 'bar', got %v", str)
	}
	str, ok = id.GetString("num")
	if ok {
		t.Errorf("expected false for non-string value")
	}
	str, ok = id.GetString("missing")
	if ok {
		t.Errorf("expected false for missing key")
	}
}

func TestGetInt(t *testing.T) {
	id := NewInputDataFromMap(map[string]interface{}{"num": float64(42), "str": "notnum"})
	i, ok := id.GetInt("num")
	if !ok || i != 42 {
		t.Errorf("expected 42, got %v", i)
	}
	i, ok = id.GetInt("str")
	if ok {
		t.Errorf("expected false for non-int value")
	}
	i, ok = id.GetInt("missing")
	if ok {
		t.Errorf("expected false for missing key")
	}
}

func TestIsEmpty(t *testing.T) {
	id := NewInputDataFromMap(nil)
	if !id.IsEmpty() {
		t.Errorf("expected empty")
	}
	id = NewInputDataFromMap(map[string]interface{}{"x": 1})
	if id.IsEmpty() {
		t.Errorf("expected not empty")
	}
}

func TestEquals(t *testing.T) {
	id1 := NewInputDataFromMap(map[string]interface{}{"a": 1})
	id2 := NewInputDataFromMap(map[string]interface{}{"a": 1})
	id3 := NewInputDataFromMap(map[string]interface{}{"a": 2})
	if !id1.Equals(id2) {
		t.Errorf("expected equal")
	}
	if id1.Equals(id3) {
		t.Errorf("expected not equal")
	}
}

func TestClone(t *testing.T) {
	orig := NewInputDataFromMap(map[string]interface{}{"a": 1})
	clone := orig.Clone()
	if !orig.Equals(clone) {
		t.Errorf("expected clone to be equal")
	}
	clone.data["a"] = 2
	if orig.data["a"] == 2 {
		t.Errorf("expected original to be unchanged")
	}
}