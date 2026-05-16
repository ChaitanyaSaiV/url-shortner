package shortcode

import "testing"

func TestIsValid(t *testing.T) {
	testData := []struct {
		name   string
		code   string
		result bool
	}{
		{
			name:   "correct data",
			code:   "TestData",
			result: false,
		},
		{
			name:   "code too short",
			code:   "123",
			result: false,
		},
		{
			name:   "code too long",
			code:   "TestData123456",
			result: false,
		},
		{
			name:   "code contains special characters",
			code:   "Test-Data",
			result: false,
		},
	}

	for _, tt := range testData {
		t.Run(tt.name, func(t *testing.T) {
			testResult := isValid(tt.code)
			if testResult != tt.result {
				t.Fatalf("Expected Result: %v, actual result: %v", tt.result, testResult)
			}
		})
	}
}
