# Speech Application Tests

This directory contains comprehensive tests for the speech synthesis application.

## Test Structure

### Unit Tests
- **`dependencies/manager_test.go`** - Tests for dependency management (ONNX Runtime, paplay)
- **`audio/service_test.go`** - Tests for audio playback and WAV file operations
- **`tts/service_test.go`** - Tests for text-to-speech processing and chunking
- **`voice/service_test.go`** - Tests for voice style loading and management
- **`config/config_test.go`** - Tests for configuration management
- **`logging/logger_test.go`** - Tests for logging functionality
- **`commands/speak_test.go`** - Tests for CLI commands
- **`di/container_test.go`** - Tests for dependency injection container
- **`utils/json_test.go`** - Tests for JSON utilities
- **`utils/pipe_test.go`** - Tests for pipe execution utilities
- **`models/models_test.go`** - Tests for data models and serialization

### Integration Tests
- **`integration_test.go`** - End-to-end integration tests

### Mock Utilities
- **`mocks/`** - Shared mock implementations for all packages
  - `logger.go` - Mock logging implementation
  - `config.go` - Mock configuration
  - `audio.go` - Mock audio service
  - `tts.go` - Mock TTS service
  - `voice.go` - Mock voice service and style
  - `dependencies.go` - Mock dependency management
  - `test_utils.go` - Common test utilities
  - `common_test.go` - Shared test patterns and helpers

## Running Tests

### All Tests
```bash
go test ./...
```

### Unit Tests Only
```bash
go test -short ./...
```

### Integration Tests
```bash
go test -v ./tests
```

### Specific Package
```bash
go test -v ./dependencies
go test -v ./audio
go test -v ./tts
```

### Tests with Coverage
```bash
go test -cover ./...
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

### Benchmarks
```bash
go test -bench=. ./...
go test -bench=. -benchmem ./...
```

## Test Categories

### 1. Unit Tests
- Test individual components in isolation
- Use mocks for external dependencies
- Fast execution (milliseconds)
- High coverage of business logic

### 2. Integration Tests
- Test component interactions
- Use real dependencies where possible
- Slower execution (seconds)
- Validate end-to-end functionality

### 3. Benchmark Tests
- Performance testing for critical paths
- Memory usage analysis
- Regression detection

## Test Patterns

### Mock Usage
All tests use the centralized mocks in the `mocks/` package:

```go
mockLogger := mocks.MockLoggerWithExpectations()
mockConfig := mocks.MockConfigWithCustomValues("/tmp/test", "M1")
mockVoiceService := mocks.NewMockVoiceService()
```

### Common Test Values
Use the shared test values for consistency:

```go
values := mocks.GetCommonTestValues()
// values.TestAudioData, values.ShortText, etc.
```

### Test Utilities
Helper functions for common operations:

```go
helper := mocks.NewTestFileHelper(t)
onnxDir := helper.CreateMockONNXFiles()
wavFile := helper.CreateMockWAVFile("test.wav")
```

## Test Environment Setup

### Dependencies Required
- Go 1.21+
- Test dependencies (automatically installed)
- For integration tests: paplay, ONNX Runtime (optional - tests are mocked)

### Environment Variables
- `CI=true` - Skip integration tests in CI environment
- `SPEECH_ONNX_DIR` - Override ONNX directory for testing

## Key Test Features

### 1. Dependency Management Tests
- Validates ONNX Runtime version checking
- Tests paplay dependency detection
- Validates strict version matching

### 2. Audio Processing Tests
- WAV file generation and validation
- Audio data conversion (float32 ↔ float64)
- Sample rate handling
- Audio playback simulation

### 3. TTS Processing Tests
- Text chunking for long content
- Unicode text processing
- Abbreviation handling
- Sentence boundary detection

### 4. Voice Management Tests
- Voice style loading (files and embedded)
- Tensor creation and validation
- Voice style data processing

### 5. Configuration Tests
- CLI parameter handling
- Environment variable support
- Default value validation
- Configuration validation

### 6. CLI Integration Tests
- Command parsing and validation
- Argument handling
- Error scenarios and edge cases

### 7. Dependency Injection Tests
- Service registration
- Dependency resolution
- Container lifecycle management
- Error handling

## Mock Design Principles

### 1. Centralized Mocks
- Single source of truth for all mock implementations
- Consistent interfaces across packages
- Easy maintenance and updates

### 2. Realistic Behavior
- Mocks simulate real component behavior
- Proper error handling
- State management where applicable

### 3. Extensible Design
- Easy to add new mock implementations
- Flexible expectation setup
- Support for complex scenarios

## Coverage Goals

### Target Coverage
- Unit tests: ≥ 80%
- Integration tests: Critical paths
- Overall project: ≥ 75%

### Coverage Areas
- ✅ Business logic (text processing, audio handling)
- ✅ Configuration management
- ✅ Dependency management
- ✅ CLI interface
- ✅ Error handling
- ✅ Edge cases and validation

## Continuous Integration

### Test Automation
- All tests run on every commit
- Coverage reports generated
- Performance benchmarks tracked
- Integration tests in isolated environments

### Test Categories in CI
- Unit tests: Always run
- Integration tests: Run when ONNX dependencies available
- Benchmarks: Run on performance branches
- Coverage: Generated on all test runs

## Troubleshooting

### Common Test Issues

#### 1. ONNX Runtime Not Found
- Tests use mocks, so actual ONNX Runtime isn't required
- Integration tests may be skipped if dependencies missing
- Set `CI=true` to skip integration tests

#### 2. Permission Issues
- Tests run in temporary directories
- File operations use test-specific locations
- No system-wide modifications

#### 3. Timeout Issues
- Tests have appropriate timeouts
- Long-running tests are marked as integration tests
- Use `go test -short` to skip integration tests

### Debugging Tips

#### 1. Verbose Output
```bash
go test -v ./specific/package
go test -v -run TestSpecificFunction ./package
```

#### 2. Test with Coverage
```bash
go test -cover -coverprofile=coverage.out ./package
go tool cover -func=coverage.out
```

#### 3. Race Detection
```bash
go test -race ./...
```

#### 4. Memory Profiling
```bash
go test -memprofile=mem.prof -bench=. ./package
```

## Best Practices

### 1. Test Structure
- Follow AAA pattern (Arrange, Act, Assert)
- Use table-driven tests for multiple scenarios
- Keep tests focused and independent
- Use descriptive test names

### 2. Mock Usage
- Use centralized mocks from `mocks/` package
- Set up clear expectations
- Assert mock interactions
- Clean up after tests

### 3. Error Testing
- Test both success and failure scenarios
- Validate error messages
- Test edge cases and boundary conditions
- Ensure proper resource cleanup

### 4. Performance Testing
- Identify critical paths
- Use realistic test data
- Measure both time and memory
- Track performance regressions

## Future Enhancements

### Planned Improvements
1. **Property-based testing** for data validation
2. **Fuzz testing** for input validation
3. **Contract testing** for API boundaries
4. **Visual regression testing** for audio output
5. **Load testing** for concurrent usage

### Test Infrastructure
1. **Test data generation** automation
2. **Mock data factories** for complex scenarios
3. **Test utilities** expansion
4. **CI/CD integration** improvements
5. **Performance benchmarking** dashboard

## Contributing

When adding new tests:

1. Follow existing patterns and conventions
2. Use centralized mocks where possible
3. Add appropriate test categories
4. Update documentation
5. Ensure test independence
6. Maintain coverage targets

### Test Review Checklist
- [ ] Test follows naming conventions
- [ ] Uses centralized mocks
- [ ] Covers both success and failure cases
- [ ] Includes edge cases
- [ ] Proper cleanup and teardown
- [ ] Documentation is updated
- [ ] Coverage impact is considered