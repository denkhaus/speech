package logging

import (
	"testing"

	"github.com/samber/do/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestNewLogger(t *testing.T) {
	tests := []struct {
		name    string
		wantErr bool
	}{
		{"valid creation", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			injector := do.New()

			got, err := NewLogger(injector)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, got)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, got)

				// Test that the logger implements the zap.Logger interface
				assert.IsType(t, &zap.Logger{}, got.Logger)
			}
		})
	}
}

func TestLogger_WithLogLevel(t *testing.T) {
	// Create a base logger first
	baseLogger := &Logger{}

	// We can't easily test the internal state without exposing it,
	// but we can test that the function returns a valid logger
	tests := []struct {
		name    string
		level   string
		wantErr bool
	}{
		{"debug level", "debug", false},
		{"info level", "info", false},
		{"warn level", "warn", false},
		{"error level", "error", false},
		{"invalid level", "invalid", false}, // Should default to info
		{"empty level", "", false},          // Should default to info
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := baseLogger.WithLogLevel(tt.level)

			// Should return a valid logger even for invalid levels
			assert.NotNil(t, result)
			assert.IsType(t, &Logger{}, result)
		})
	}
}

func TestLogger_LogMethods(t *testing.T) {
	logger, err := NewLogger(do.New())
	require.NoError(t, err)

	// Test that all standard zap logger methods work
	tests := []struct {
		name     string
		testFunc func()
	}{
		{
			name: "debug logging",
			testFunc: func() {
				logger.Debug("test debug message", zap.String("key", "value"))
			},
		},
		{
			name: "info logging",
			testFunc: func() {
				logger.Info("test info message", zap.String("key", "value"))
			},
		},
		{
			name: "warn logging",
			testFunc: func() {
				logger.Warn("test warn message", zap.String("key", "value"))
			},
		},
		{
			name: "error logging",
			testFunc: func() {
				logger.Error("test error message", zap.String("key", "value"))
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// These should not panic
			assert.NotPanics(t, tt.testFunc)
		})
	}
}

func TestLogger_Compatibility(t *testing.T) {
	logger, err := NewLogger(do.New())
	require.NoError(t, err)

	// Test that Logger can be used wherever *zap.Logger is expected
	var zapLogger *zap.Logger = logger.Logger
	assert.NotNil(t, zapLogger)

	// Test that Logger methods delegate to zap.Logger correctly
	t.Run("sync method", func(t *testing.T) {
		// Should not panic
		assert.NotPanics(t, func() {
			logger.Sync()
		})
	})

	t.Run("named logger", func(t *testing.T) {
		named := logger.Named("test")
		assert.NotNil(t, named)
	})

	t.Run("with fields", func(t *testing.T) {
		withFields := logger.With(zap.String("test", "value"))
		assert.NotNil(t, withFields)
	})
}

func TestLogger_Configuration(t *testing.T) {
	logger, err := NewLogger(do.New())
	require.NoError(t, err)

	// Test that the logger is properly configured with ISO8601 time encoding
	t.Run("time encoding", func(t *testing.T) {
		// We can't easily inspect the internal configuration without exposing it,
		// but we can test that logging works without errors
		assert.NotPanics(t, func() {
			logger.Info("test message with timestamp")
		})
	})

	t.Run("production config", func(t *testing.T) {
		// Test that production configuration is applied
		assert.NotPanics(t, func() {
			logger.Info("production config test",
				zap.String("string", "value"),
				zap.Int("int", 42),
				zap.Bool("bool", true),
				zap.Float64("float", 3.14),
			)
		})
	})
}

func TestLogger_WithLogLevel_EdgeCases(t *testing.T) {
	baseLogger, err := NewLogger(do.New())
	require.NoError(t, err)

	t.Run("nil logger", func(t *testing.T) {
		// Create a logger with nil underlying logger to test error handling
		nilLogger := &Logger{}
		result := nilLogger.WithLogLevel("info")
		assert.NotNil(t, result) // Should return original if error
	})

	t.Run("case insensitive levels", func(t *testing.T) {
		// Test case sensitivity
		levels := []string{"DEBUG", "Info", "WARN", "Error"}
		for _, level := range levels {
			result := baseLogger.WithLogLevel(level)
			assert.NotNil(t, result, "Level %s should not return nil", level)
		}
	})
}

// Benchmark tests
func BenchmarkLogger_Info(b *testing.B) {
	logger, err := NewLogger(do.New())
	require.NoError(b, err)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		logger.Info("test message", zap.Int("iteration", i))
	}
}

func BenchmarkLogger_WithFields(b *testing.B) {
	logger, err := NewLogger(do.New())
	require.NoError(b, err)

	withFields := logger.With(
		zap.String("service", "test"),
		zap.Int("version", 1),
		zap.Bool("debug", true),
	)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		withFields.Info("test message", zap.Int("iteration", i))
	}
}

func BenchmarkLogger_WithLogLevel(b *testing.B) {
	baseLogger, err := NewLogger(do.New())
	require.NoError(b, err)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = baseLogger.WithLogLevel("info")
	}
}
