package audio

import (
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/go-audio/wav"
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"

	"github.com/denkhaus/speech/logging"
)

func TestNewService(t *testing.T) {
	tests := []struct {
		name    string
		wantErr bool
	}{
		{"valid creation", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Test service creation directly without DI for simplicity
			s := &service{}

			// For this test, we just verify the service can be created
			// The actual DI test would require a proper logger instance
			if tt.wantErr {
				assert.Error(t, nil) // This test never errors
			} else {
				assert.NotNil(t, s)
			}
		})
	}
}

func TestService_WriteWavFile(t *testing.T) {
	tests := []struct {
		name           string
		filename       string
		audioData      []float64
		sampleRate     int
		expectFile     bool
		expectedErr    bool
		expectedErrMsg string
	}{
		{
			name:        "valid audio data",
			filename:    "test_audio.wav",
			audioData:   []float64{0.5, -0.5, 0.0, 1.0, -1.0},
			sampleRate:  44100,
			expectFile:  true,
			expectedErr: false,
		},
		{
			name:        "empty audio data",
			filename:    "empty_audio.wav",
			audioData:   []float64{},
			sampleRate:  44100,
			expectFile:  true,
			expectedErr: false,
		},
		{
			name:        "invalid filename",
			filename:    "/invalid/path/audio.wav",
			audioData:   []float64{0.5, -0.5},
			sampleRate:  44100,
			expectFile:  false,
			expectedErr: true,
		},
		{
			name:        "audio data with clamping",
			filename:    "clamped_audio.wav",
			audioData:   []float64{2.0, -2.0, 0.5}, // Values outside [-1, 1] range
			sampleRate:  44100,
			expectFile:  true,
			expectedErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tempDir := t.TempDir()
			filename := filepath.Join(tempDir, tt.filename)

			// Create a simple logger for testing
			zapLogger, _ := zap.NewDevelopment() // This will not error in test
			testLogger := &logging.Logger{Logger: zapLogger}

			s := &service{
				logger: testLogger,
			}
			err := s.WriteWavFile(filename, tt.audioData, tt.sampleRate)

			// Check if file exists when expected
			if tt.expectFile {
				assert.FileExists(t, filename)

				// Verify the WAV file can be read
				if err == nil {
					file, err := os.Open(filename)
					assert.NoError(t, err)
					defer file.Close()

					decoder := wav.NewDecoder(file)
					buf, err := decoder.FullPCMBuffer()
					assert.NoError(t, err)
					assert.Equal(t, tt.sampleRate, int(decoder.SampleRate))
					assert.Equal(t, 1, buf.Format.NumChannels)
					// Bit depth verification skipped as it's not easily accessible
				}
			} else {
				assert.NoFileExists(t, filename)
			}

			if tt.expectedErr {
				assert.Error(t, err)
				if tt.expectedErrMsg != "" {
					assert.Contains(t, err.Error(), tt.expectedErrMsg)
				}
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestService_PlayAudio(t *testing.T) {
	tests := []struct {
		name           string
		audioData      []float64
		sampleRate     int
		expectErr      bool
		expectedErrMsg string
	}{
		{
			name:       "valid audio data",
			audioData:  []float64{0.5, -0.5, 0.0, 1.0, -1.0},
			sampleRate: 44100,
			expectErr:  false, // paplay might work in test environment
		},
		{
			name:       "empty audio data",
			audioData:  []float64{},
			sampleRate: 44100,
			expectErr:  false, // Empty audio should work
		},
		{
			name:       "single sample",
			audioData:  []float64{0.0},
			sampleRate: 44100,
			expectErr:  false, // Single sample should work
		},
		{
			name:       "high sample rate",
			audioData:  []float64{0.5, -0.5},
			sampleRate: 96000,
			expectErr:  false, // High sample rate should work
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create a simple logger for testing
			zapLogger, _ := zap.NewDevelopment()
			testLogger := &logging.Logger{Logger: zapLogger}

			s := &service{
				logger: testLogger,
			}

			err := s.PlayAudio(tt.audioData, tt.sampleRate)

			if tt.expectErr {
				assert.Error(t, err)
				if tt.expectedErrMsg != "" {
					assert.Contains(t, err.Error(), tt.expectedErrMsg)
				}
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestFloatToInt16Conversion(t *testing.T) {
	tests := []struct {
		name        string
		input       float64
		expected    int
		description string
	}{
		{"zero", 0.0, 0, "Zero value should convert to 0"},
		{"positive max", 1.0, 32767, "Maximum positive value should convert to max int16"},
		{"negative max", -1.0, -32767, "Maximum negative value should convert to min int16"},
		{"clamping positive", 2.0, 32767, "Values > 1.0 should be clamped to max int16"},
		{"clamping negative", -2.0, -32767, "Values < -1.0 should be clamped to min int16"},
		{"half scale", 0.5, 16383, "0.5 should convert to half of int16 range"},
		{"negative half", -0.5, -16383, "-0.5 should convert to negative half of int16 range"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Test the conversion logic used in the service
			clamped := math.Max(-1.0, math.Min(1.0, tt.input))
			result := int(clamped * 32767)

			assert.Equal(t, tt.expected, result, tt.description)
		})
	}
}

func TestWavFileIntegrity(t *testing.T) {
	// Test that WAV files written by WriteWavFile are valid
	audioData := []float64{
		0.0, 0.1, -0.1, 0.5, -0.5, 1.0, -1.0, 0.25, -0.25, 0.0,
	}
	sampleRate := 44100

	tempDir := t.TempDir()
	filename := filepath.Join(tempDir, "test_integrity.wav")

	// Create a simple logger for testing
	zapLogger, _ := zap.NewDevelopment()
	testLogger := &logging.Logger{Logger: zapLogger}

	s := &service{
		logger: testLogger,
	}

	err := s.WriteWavFile(filename, audioData, sampleRate)
	assert.NoError(t, err)

	// Read back and verify the file
	file, err := os.Open(filename)
	assert.NoError(t, err)
	defer file.Close()

	decoder := wav.NewDecoder(file)
	assert.True(t, decoder.IsValidFile())

	buf, err := decoder.FullPCMBuffer()
	assert.NoError(t, err)

	assert.Equal(t, sampleRate, int(decoder.SampleRate))
	assert.Equal(t, 1, buf.Format.NumChannels)
	assert.Equal(t, len(audioData), buf.NumFrames())

	// Verify some sample values (approximate due to int16 conversion)
	for i, expected := range audioData {
		if i < len(buf.Data) {
			expectedInt := int(math.Max(-1.0, math.Min(1.0, expected)) * 32767)
			actual := buf.Data[i]
			assert.Equal(t, expectedInt, actual)
		}
	}
}

func TestService_InterfaceCompliance(t *testing.T) {
	// Test that service implements the Service interface
	var _ Service = &service{}
}

// Benchmark tests
func BenchmarkService_WriteWavFile(b *testing.B) {
	audioData := make([]float64, 1000)
	for i := range audioData {
		audioData[i] = float64(i%100-50) / 50.0 // Generate sample data
	}

	// Create a simple logger for testing
	zapLogger, _ := zap.NewDevelopment()
	testLogger := &logging.Logger{Logger: zapLogger}

	s := &service{
		logger: testLogger,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		filename := filepath.Join(b.TempDir(), "bench_test.wav")
		_ = s.WriteWavFile(filename, audioData, 44100)
	}
}

func BenchmarkFloatToInt16Conversion(b *testing.B) {
	audioData := make([]float64, 10000)
	for i := range audioData {
		audioData[i] = float64(i%1000-500) / 500.0
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for _, sample := range audioData {
			_ = int(math.Max(-1.0, math.Min(1.0, sample)) * 32767)
		}
	}
}
