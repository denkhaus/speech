package audio

import (
	"fmt"
	"math"
	"os"
	"os/exec"

	"github.com/denkhaus/speech/logging"

	"github.com/go-audio/audio"
	"github.com/go-audio/wav"
	"github.com/samber/do/v2"
	"go.uber.org/zap"
)

// Service interface defines audio service functionality
type Service interface {
	PlayAudio(audioData []float64, sampleRate int) error
	WriteWavFile(filename string, audioData []float64, sampleRate int) error
}

// service implements the audio service
type service struct {
	logger *logging.Logger
}

// NewService creates a new audio service instance following the DI pattern
func NewService(injector do.Injector) (Service, error) {
	logger := do.MustInvoke[*logging.Logger](injector)

	return &service{
		logger: logger,
	}, nil
}

// PlayAudio plays audio data using paplay
func (s *service) PlayAudio(audioData []float64, sampleRate int) error {
	s.logger.Debug("Playing audio", zap.Int("sample_rate", sampleRate), zap.Int("data_length", len(audioData)))

	// Create a temporary file for the WAV data
	tempFile, err := os.CreateTemp("", "speech_*.wav")
	if err != nil {
		return fmt.Errorf("creating temp file: %w", err)
	}
	defer os.Remove(tempFile.Name()) // Clean up the temp file
	defer tempFile.Close()

	// Create WAV encoder that writes to the file
	encoder := wav.NewEncoder(tempFile, sampleRate, 16, 1, 1)

	// Convert float64 to int16
	intData := make([]int, len(audioData))
	for i, sample := range audioData {
		// Clamp to [-1, 1] and convert to 16-bit int
		clamped := math.Max(-1.0, math.Min(1.0, sample))
		intData[i] = int(clamped * 32767)
	}

	audioBuf := &audio.IntBuffer{
		Data:           intData,
		Format:         &audio.Format{SampleRate: sampleRate, NumChannels: 1},
		SourceBitDepth: 16,
	}

	if err := encoder.Write(audioBuf); err != nil {
		return fmt.Errorf("writing WAV data: %w", err)
	}

	if err := encoder.Close(); err != nil {
		return fmt.Errorf("closing WAV encoder: %w", err)
	}

	// Close the file before playing it
	tempFile.Close()

	// Create paplay command to play the temporary file
	cmd := exec.Command("paplay", tempFile.Name())

	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("paplay command failed: %v, output: %s", err, string(output))
	}

	s.logger.Debug("Audio played successfully")
	return nil
}

// WriteWavFile writes audio data to a WAV file
func (s *service) WriteWavFile(filename string, audioData []float64, sampleRate int) error {
	s.logger.Info("Writing WAV file", zap.String("filename", filename), zap.Int("sample_rate", sampleRate))

	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	// Convert float64 to int
	intData := make([]int, len(audioData))
	for i, sample := range audioData {
		// Clamp to [-1, 1] and convert to 16-bit int
		clamped := math.Max(-1.0, math.Min(1.0, sample))
		intData[i] = int(clamped * 32767)
	}

	encoder := wav.NewEncoder(file, sampleRate, 16, 1, 1)
	buf := &audio.IntBuffer{
		Data:           intData,
		Format:         &audio.Format{SampleRate: sampleRate, NumChannels: 1},
		SourceBitDepth: 16,
	}

	if err := encoder.Write(buf); err != nil {
		return err
	}

	return encoder.Close()
}
