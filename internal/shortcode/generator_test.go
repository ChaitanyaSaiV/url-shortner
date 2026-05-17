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

func TestGenerate(t *testing.T) {
	testData := []struct {
		name           string
		length         int
		expectedLength int
		wantErr        error
	}{
		{
			name:           "Correct Length",
			length:         5,
			expectedLength: 5,
			wantErr:        nil,
		},
		{
			name:           "In-Correct Length",
			length:         3,
			expectedLength: 0,
			wantErr:        ErrInvalidLength,
		},
	}

	for _, tt := range testData {
		t.Run(tt.name, func(t *testing.T) {
			response, err := Generate(tt.length)
			if err != err {
				t.Logf("error while generating the code")
			}
			if len(response) != tt.expectedLength {
				t.Fatalf("error while generating the code, expected length : %v, actual length : %v", tt.length, len(response))
			}
		})
	}
}

func TestUniqueness(t *testing.T) {
	seen := make(map[string]bool)

	for i := 0; i < 1000000; i++ {
		code, err := Generate(8)
		if err != nil {
			t.Fatal("error while generating the code")
		}
		if seen[code] {
			t.Fatal("error: duplicate code generated")
		}
		seen[code] = true
	}
}
