package mocks

import (
	"github.com/stretchr/testify/mock"
)

// MockDependenciesService is a mock implementation of dependencies service
type MockDependenciesService struct {
	mock.Mock
}

func (m *MockDependenciesService) EnsureDependencies() error {
	args := m.Called()
	return args.Error(0)
}

func (m *MockDependenciesService) ValidateDependencies() error {
	args := m.Called()
	return args.Error(0)
}

func (m *MockDependenciesService) SetONNXRuntimeEnv() error {
	args := m.Called()
	return args.Error(0)
}

// NewMockDependenciesService creates a new mock dependencies service
func NewMockDependenciesService() *MockDependenciesService {
	mock := &MockDependenciesService{}

	// Setup default expectations - all operations succeed
	mock.On("EnsureDependencies").Maybe().Return(nil)
	mock.On("ValidateDependencies").Maybe().Return(nil)
	mock.On("SetONNXRuntimeEnv").Maybe().Return(nil)

	return mock
}

// MockDependenciesServiceWithErrors creates a mock that returns errors
func MockDependenciesServiceWithErrors(err error) *MockDependenciesService {
	mock := &MockDependenciesService{}

	mock.On("EnsureDependencies").Return(err)
	mock.On("ValidateDependencies").Return(err)
	mock.On("SetONNXRuntimeEnv").Return(err)

	return mock
}