package mocks

import (
	"github.com/denkhaus/speech/voice"

	"github.com/stretchr/testify/mock"
	ort "github.com/yalue/onnxruntime_go"
)

// MockStyle is a mock implementation of voice.Style interface
type MockStyle struct {
	mock.Mock
}

func (m *MockStyle) Destroy() {
	m.Called()
}

func (m *MockStyle) GetTtlTensor() *ort.Tensor[float32] {
	args := m.Called()
	return args.Get(0).(*ort.Tensor[float32])
}

func (m *MockStyle) GetDpTensor() *ort.Tensor[float32] {
	args := m.Called()
	return args.Get(0).(*ort.Tensor[float32])
}

// MockVoiceService is a mock implementation of voice service
type MockVoiceService struct {
	mock.Mock
}

func (m *MockVoiceService) LoadVoiceStyle(voiceStylePath string) (voice.Style, error) {
	args := m.Called(voiceStylePath)
	return args.Get(0).(voice.Style), args.Error(1)
}

func (m *MockVoiceService) LoadEmbeddedVoiceStyle(voiceStyleName string) (voice.Style, error) {
	args := m.Called(voiceStyleName)
	return args.Get(0).(voice.Style), args.Error(1)
}

// NewMockVoiceService creates a new mock voice service
func NewMockVoiceService() *MockVoiceService {
	mock := &MockVoiceService{}

	// Setup default expectations - using simple string patterns to avoid import issues
	mock.On("LoadVoiceStyle").Maybe().Return(&MockStyle{}, nil)
	mock.On("LoadEmbeddedVoiceStyle").Maybe().Return(&MockStyle{}, nil)

	return mock
}

// NewMockStyle creates a new mock style
func NewMockStyle() *MockStyle {
	mock := &MockStyle{}
	mock.On("Destroy").Maybe().Return()
	mock.On("GetTtlTensor").Maybe().Return((*ort.Tensor[float32])(nil))
	mock.On("GetDpTensor").Maybe().Return((*ort.Tensor[float32])(nil))

	return mock
}
