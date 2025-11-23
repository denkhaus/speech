package mocks

import (
	"github.com/denkhaus/speech/voice"

	"github.com/stretchr/testify/mock"
)

// MockTextToSpeech is a mock implementation of TTS service
type MockTextToSpeech struct {
	mock.Mock
}

func (m *MockTextToSpeech) Call(text string, style voice.Style, totalStep int, speed float32, silenceDuration float32) ([]float32, float32, error) {
	args := m.Called(text, style, totalStep, speed, silenceDuration)
	return args.Get(0).([]float32), args.Get(1).(float32), args.Error(2)
}

func (m *MockTextToSpeech) GetSampleRate() int {
	args := m.Called()
	return args.Int(0)
}

func (m *MockTextToSpeech) Destroy() {
	m.Called()
}

// NewMockTextToSpeech creates a new mock TTS service
func NewMockTextToSpeech() *MockTextToSpeech {
	mock := &MockTextToSpeech{}

	// Setup default expectations - using simple patterns
	mock.On("Call").Maybe().Return([]float32{}, float32(0), nil)
	mock.On("GetSampleRate").Maybe().Return(22050)
	mock.On("Destroy").Maybe().Return()

	return mock
}

// MockTextToSpeechWithWaveform creates a mock that returns a test waveform
func MockTextToSpeechWithWaveform(waveform []float32, duration float32) *MockTextToSpeech {
	mock := &MockTextToSpeech{}

	mock.On("Call").Maybe().Return(waveform, duration, nil)
	mock.On("GetSampleRate").Return(22050)
	mock.On("Destroy").Return()

	return mock
}
