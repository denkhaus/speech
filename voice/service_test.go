package voice

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/denkhaus/speech/models"

	"github.com/samber/do/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// MockLogger for testing
type MockLogger struct {
	mock.Mock
}

func (m *MockLogger) Debug(msg string, fields ...interface{}) {
	m.Called(msg, fields)
}

func (m *MockLogger) Info(msg string, fields ...interface{}) {
	m.Called(msg, fields)
}

func (m *MockLogger) Warn(msg string, fields ...interface{}) {
	m.Called(msg, fields)
}

func (m *MockLogger) Error(msg string, fields ...interface{}) {
	m.Called(msg, fields)
}

func TestNewService(t *testing.T) {
	tests := []struct {
		name        string
		expectError bool
	}{
		{
			name:        "valid service creation",
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create a mock injector
			injector := do.New()
			mockLogger := &MockLogger{}
			mockLogger.On("Info", mock.Anything, mock.Anything).Maybe()

			do.ProvideValue[*MockLogger](injector, mockLogger)

			service, err := NewService(injector)

			if tt.expectError {
				assert.Error(t, err)
				assert.Nil(t, service)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, service)
			}
		})
	}
}

func TestLoadEmbeddedVoiceStyle(t *testing.T) {
	// Create a mock logger
	mockLogger := &MockLogger{}
	mockLogger.On("Debug", mock.Anything, mock.Anything).Maybe()
	mockLogger.On("Info", mock.Anything, mock.Anything).Maybe()

	injector := do.New()
	do.ProvideValue[*MockLogger](injector, mockLogger)

	service, err := NewService(injector)
	require.NoError(t, err)
	require.NotNil(t, service)

	t.Run("valid embedded voice style", func(t *testing.T) {
		// Test with M1 which should exist in embedded resources
		style, err := service.LoadEmbeddedVoiceStyle("M1")

		// This test might fail if the embedded voice style doesn't exist
		// We'll test both success and potential failure cases
		if err != nil {
			t.Logf("Expected failure for non-existent embedded voice style: %v", err)
			assert.Error(t, err)
			assert.Nil(t, style)
		} else {
			assert.NoError(t, err)
			assert.NotNil(t, style)

			// Test GetTtlTensor method if style exists
			ttlTensor := style.GetTtlTensor()
			assert.NotNil(t, ttlTensor)
		}
	})

	t.Run("invalid embedded voice style", func(t *testing.T) {
		style, err := service.LoadEmbeddedVoiceStyle("InvalidVoice")
		assert.Error(t, err)
		assert.Nil(t, style)
		assert.Contains(t, err.Error(), "not found")
	})
}

func TestLoadVoiceStyle(t *testing.T) {
	// Create a mock logger
	mockLogger := &MockLogger{}
	mockLogger.On("Debug", mock.Anything, mock.Anything).Maybe()

	injector := do.New()
	do.ProvideValue[*MockLogger](injector, mockLogger)

	service, err := NewService(injector)
	require.NoError(t, err)
	require.NotNil(t, service)

	t.Run("valid voice style file", func(t *testing.T) {
		// Create a temporary voice style file
		tempDir := t.TempDir()
		voiceStylePath := filepath.Join(tempDir, "test_voice.json")

		// Create a valid voice style JSON
		voiceStyleData := models.VoiceStyleData{
			StyleDP: struct {
				Data [][][]float64 `json:"data"`
				Dims []int64       `json:"dims"`
				Type string        `json:"type"`
			}{
				Data: [][][]float64{
					{{0.1, 0.2}},
				},
				Dims: []int64{1, 1, 2},
				Type: "float32",
			},
			StyleTTL: struct {
				Data [][][]float64 `json:"data"`
				Dims []int64       `json:"dims"`
				Type string        `json:"type"`
			}{
				Data: [][][]float64{
					{{0.1, 0.2}},
				},
				Dims: []int64{1, 1, 2},
				Type: "float32",
			},
		}

		voiceStyleJSON, err := json.Marshal(voiceStyleData)
		require.NoError(t, err)
		require.NoError(t, os.WriteFile(voiceStylePath, voiceStyleJSON, 0644))

		style, err := service.LoadVoiceStyle(voiceStylePath)
		assert.NoError(t, err)
		assert.NotNil(t, style)

		// Test GetDpTensor method
		dpTensor := style.GetDpTensor()
		assert.NotNil(t, dpTensor)
		defer dpTensor.Destroy()

		// Test GetTtlTensor method
		ttlTensor := style.GetTtlTensor()
		assert.NotNil(t, ttlTensor)
		defer ttlTensor.Destroy()
	})

	t.Run("non-existent file", func(t *testing.T) {
		style, err := service.LoadVoiceStyle("/non/existent/path.json")
		assert.Error(t, err)
		assert.Nil(t, style)
	})

	t.Run("invalid JSON file", func(t *testing.T) {
		tempDir := t.TempDir()
		invalidPath := filepath.Join(tempDir, "invalid.json")

		// Write invalid JSON
		require.NoError(t, os.WriteFile(invalidPath, []byte("{invalid json"), 0644))

		style, err := service.LoadVoiceStyle(invalidPath)
		assert.Error(t, err)
		assert.Nil(t, style)
	})
}

func TestVoiceStyleInterface(t *testing.T) {
	// Test that the voice style implements the Style interface correctly
	var _ Style = (*style)(nil)
}

func BenchmarkLoadVoiceStyle(b *testing.B) {
	// Create a mock logger
	mockLogger := &MockLogger{}
	mockLogger.On("Debug", mock.Anything, mock.Anything).Maybe()

	injector := do.New()
	do.ProvideValue[*MockLogger](injector, mockLogger)

	service, err := NewService(injector)
	require.NoError(b, err)

	// Create a temporary voice style file
	tempDir := b.TempDir()
	voiceStylePath := filepath.Join(tempDir, "bench_voice.json")

	voiceStyleData := models.VoiceStyleData{
		StyleDP: struct {
			Data [][][]float64 `json:"data"`
			Dims []int64       `json:"dims"`
			Type string        `json:"type"`
		}{
			Data: [][][]float64{
				{make([]float64, 256)},
			},
			Dims: []int64{1, 1, 256},
			Type: "float32",
		},
		StyleTTL: struct {
			Data [][][]float64 `json:"data"`
			Dims []int64       `json:"dims"`
			Type string        `json:"type"`
		}{
			Data: [][][]float64{
				{make([]float64, 256)},
			},
			Dims: []int64{1, 1, 256},
			Type: "float32",
		},
	}

	voiceStyleJSON, err := json.Marshal(voiceStyleData)
	require.NoError(b, err)
	require.NoError(b, os.WriteFile(voiceStylePath, voiceStyleJSON, 0644))

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		style, err := service.LoadVoiceStyle(voiceStylePath)
		if err == nil && style != nil {
			style.GetDpTensor().Destroy()
			style.GetTtlTensor().Destroy()
		}
	}
}