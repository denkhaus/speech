package mocks

import (
	"github.com/stretchr/testify/mock"
)

// MockConfig is a mock implementation of the config.Config interface
type MockConfig struct {
	mock.Mock
	onnxDir    string
	voiceStyle string
	totalStep  int
	speed      float64
	useGPU     bool
	sampleRate int
}

func (m *MockConfig) GetOnnxDir() string {
	return m.onnxDir
}

func (m *MockConfig) GetVoiceStyle() string {
	return m.voiceStyle
}

func (m *MockConfig) GetTotalStep() int {
	return m.totalStep
}

func (m *MockConfig) GetSpeed() float64 {
	return m.speed
}

func (m *MockConfig) GetUseGPU() bool {
	return m.useGPU
}

func (m *MockConfig) GetSampleRate() int {
	return m.sampleRate
}

func (m *MockConfig) GetLogLevel() string {
	return "info"
}

func (m *MockConfig) GetVoiceStylePath(voiceStyleName string) string {
	return m.onnxDir + "/voice_styles/" + voiceStyleName + ".json"
}

// NewMockConfig creates a new mock config with default values
func NewMockConfig() *MockConfig {
	return &MockConfig{
		onnxDir:    "/tmp/test_onnx",
		voiceStyle: "M1",
		totalStep:  5,
		speed:      1.05,
		useGPU:     false,
		sampleRate: 22050,
	}
}

// MockConfigWithCustomValues creates a mock config with custom values
func MockConfigWithCustomValues(onnxDir, voiceStyle string) *MockConfig {
	return &MockConfig{
		onnxDir:    onnxDir,
		voiceStyle: voiceStyle,
		totalStep:  5,
		speed:      1.05,
		useGPU:     false,
		sampleRate: 22050,
	}
}

// MockConfigWithAllValues creates a mock config with all values specified
func MockConfigWithAllValues(onnxDir, voiceStyle string, totalStep int, speed float64, useGPU bool, sampleRate int) *MockConfig {
	return &MockConfig{
		onnxDir:    onnxDir,
		voiceStyle: voiceStyle,
		totalStep:  totalStep,
		speed:      speed,
		useGPU:     useGPU,
		sampleRate: sampleRate,
	}
}
