package mocks

import (
	"github.com/stretchr/testify/mock"
)

// MockAudioService is a mock implementation of audio service
type MockAudioService struct {
	mock.Mock
}

func (m *MockAudioService) PlayAudio(audioData []float64, sampleRate int) error {
	args := m.Called(audioData, sampleRate)
	return args.Error(0)
}

func (m *MockAudioService) WriteWavFile(filename string, audioData []float64, sampleRate int) error {
	args := m.Called(filename, audioData, sampleRate)
	return args.Error(0)
}

// NewMockAudioService creates a new mock audio service
func NewMockAudioService() *MockAudioService {
	mock := &MockAudioService{}

	// Setup default expectations - using simple patterns
	mock.On("PlayAudio").Maybe().Return(nil)
	mock.On("WriteWavFile").Maybe().Return(nil)

	return mock
}