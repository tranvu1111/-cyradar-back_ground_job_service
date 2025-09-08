
package valueobject

import "testing"

func TestIsValidJobName(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected bool
	}{
		{"ValidAlpha", "JobName", true},
		{"ValidAlphaNum", "Job123", true},
		{"ValidWithSpace", "Job Name", true},
		{"ValidWithUnderscore", "Job_Name", true},
		{"ValidWithDash", "Job-Name", true},
		{"EmptyString", "", true}, // isValidJobName returns true for empty string
		{"InvalidSpecialChar", "Job@Name", false},
		{"InvalidPunctuation", "Job.Name", false},
		{"InvalidSymbol", "Job#Name", false},
		{"ValidMaxLength", string(make([]byte, 100)), true}, // 100 spaces
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result := isValidJobName(tc.input)
			if result != tc.expected {
				t.Errorf("isValidJobName(%q) = %v; want %v", tc.input, result, tc.expected)
			}
		})
	}
}