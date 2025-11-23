package mocks

import (
	"github.com/denkhaus/speech/logging"

	"github.com/stretchr/testify/mock"
	"go.uber.org/zap"
)

// MockLogger is a mock implementation of the logging.Logger
// It can be used across all test packages
type MockLogger struct {
	mock.Mock
}

// MockLoggerInterface defines the interface for mocking
type MockLoggerInterface interface {
	Info(msg string, fields ...zap.Field)
	Debug(msg string, fields ...zap.Field)
	Warn(msg string, fields ...zap.Field)
	Error(msg string, fields ...zap.Field)
}

func (m *MockLogger) Info(msg string, fields ...zap.Field) {
	m.Called(msg, fields)
}

func (m *MockLogger) Debug(msg string, fields ...zap.Field) {
	m.Called(msg, fields)
}

func (m *MockLogger) Warn(msg string, fields ...zap.Field) {
	m.Called(msg, fields)
}

func (m *MockLogger) Error(msg string, fields ...zap.Field) {
	m.Called(msg, fields)
}

// ToLogger converts MockLogger to *logging.Logger for type compatibility
// This is a workaround for type compatibility issues in tests
func (m *MockLogger) ToLogger() *logging.Logger {
	// This is a type assertion trick - in tests we can use this
	// to satisfy the interface requirements
	var logger logging.Logger
	return &logger
}

// NewMockLogger creates a new mock logger with optional expectations setup
func NewMockLogger() *MockLogger {
	return &MockLogger{}
}

// MockLoggerWithExpectations creates a mock logger with common expectations pre-configured
func MockLoggerWithExpectations() *MockLogger {
	mock := NewMockLogger()

	// Setup basic expectations for common method calls
	// Note: We're not setting up complex matchers to avoid import issues
	mock.On("Info").Maybe().Return()
	mock.On("Debug").Maybe().Return()
	mock.On("Warn").Maybe().Return()
	mock.On("Error").Maybe().Return()

	return mock
}
