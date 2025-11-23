package mocks

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// CommonTestValues provides commonly used test values
type CommonTestValues struct {
	// Audio test data
	TestAudioData      []float64
	ShortAudioData     []float64
	EmptyAudioData     []float64
	ClampedAudioData   []float64

	// Sample rates
	SampleRate44100    int
	SampleRate22050    int
	SampleRate16000    int

	// Text test data
	ShortText          string
	LongText           string
	EmptyText          string
	TextWithUnicode    string
	TextWithAbbreviations string

	// Configuration test values
	TestOnnxDir        string
	TestVoiceStyle     string
	TestSilenceDuration float32

	// TTS test values
	TestTotalStep      int
	TestSpeed         float32
	TestDuration      float32
	TestWaveform      []float32
}

// GetCommonTestValues returns a set of commonly used test values
func GetCommonTestValues() CommonTestValues {
	return CommonTestValues{
		// Audio data
		TestAudioData:    []float64{0.5, -0.5, 0.0, 1.0, -1.0, 0.25, -0.25, 0.75, -0.75},
		ShortAudioData:   []float64{0.5, -0.5},
		EmptyAudioData:   []float64{},
		ClampedAudioData: []float64{2.0, -2.0, 0.5}, // Values outside [-1, 1] range

		// Sample rates
		SampleRate44100:  44100,
		SampleRate22050:  22050,
		SampleRate16000:  16000,

		// Text data
		ShortText:       "Hello world",
		LongText:        "This is a very long text that contains multiple sentences. It has abbreviations like Dr. Smith and Mr. Johnson. The text should be long enough to test chunking functionality.",
		EmptyText:       "",
		TextWithUnicode: "Hëllo wörld with üñïçødë",
		TextWithAbbreviations: "Dr. Smith met with Prof. Johnson at St. Mary's hospital.",

		// Configuration
		TestOnnxDir:        "/tmp/test_onnx",
		TestVoiceStyle:     "M1",
		TestSilenceDuration: 0.5,

		// TTS values
		TestTotalStep:      5,
		TestSpeed:         1.05,
		TestDuration:      2.5,
		TestWaveform:      make([]float32, 22050*2), // 2 seconds at 22050Hz
	}
}

// AssertNoError is a helper for common error assertion
func AssertNoError(t *testing.T, err error, msgAndArgs ...interface{}) {
	assert.NoError(t, err, msgAndArgs...)
}

// RequireNoError is a helper for common error requirement
func RequireNoError(t *testing.T, err error, msgAndArgs ...interface{}) {
	require.NoError(t, err, msgAndArgs...)
}

// AssertErrorContains checks if error message contains expected text
func AssertErrorContains(t *testing.T, err error, expectedText string, msgAndArgs ...interface{}) {
	assert.Error(t, err)
	assert.Contains(t, err.Error(), expectedText, msgAndArgs...)
}

// AssertEqualFloatSlices compares float64 slices with tolerance
func AssertEqualFloatSlices(t *testing.T, expected, actual []float64, tolerance float64) {
	assert.Equal(t, len(expected), len(actual), "Slices should have same length")

	for i := 0; i < len(expected) && i < len(actual); i++ {
		assert.InDelta(t, expected[i], actual[i], tolerance,
			"Element at index %d should be equal within tolerance", i)
	}
}

// AssertEqualFloat32Slices compares float32 slices with tolerance
func AssertEqualFloat32Slices(t *testing.T, expected, actual []float32, tolerance float32) {
	assert.Equal(t, len(expected), len(actual), "Slices should have same length")

	for i := 0; i < len(expected) && i < len(actual); i++ {
		assert.InDelta(t, float64(expected[i]), float64(actual[i]), float64(tolerance),
			"Element at index %d should be equal within tolerance", i)
	}
}

// TestTable represents a test case table structure
type TestTable[T any] struct {
	Name     string
	Input    T
	Expected T
	Setup    func(*testing.T)
	Teardown func(*testing.T)
}

// RunTestTable executes a table of test cases
func RunTestTable[T any](t *testing.T, testFunc func(*testing.T, T, T), tests []TestTable[T]) {
	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			if tt.Setup != nil {
				tt.Setup(t)
			}

			if tt.Teardown != nil {
				defer tt.Teardown(t)
			}

			testFunc(t, tt.Input, tt.Expected)
		})
	}
}

// ErrorTestTable represents an error test case
type ErrorTestTable struct {
	Name           string
	Input          interface{}
	ExpectedError  string
	ShouldError    bool
	Setup          func(*testing.T)
	Teardown       func(*testing.T)
}

// RunErrorTestTable executes a table of error test cases
func RunErrorTestTable(t *testing.T, testFunc func(*testing.T, interface{}) error, tests []ErrorTestTable) {
	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			if tt.Setup != nil {
				tt.Setup(t)
			}

			if tt.Teardown != nil {
				defer tt.Teardown(t)
			}

			err := testFunc(t, tt.Input)

			if tt.ShouldError {
				AssertErrorContains(t, err, tt.ExpectedError)
			} else {
				AssertNoError(t, err)
			}
		})
	}
}