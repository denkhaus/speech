package logging

import (
	"github.com/denkhaus/speech/config"

	"github.com/samber/do/v2"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// logger is the concrete implementation
type Logger struct {
	*zap.Logger
}

// WithLogLevel sets the log level
func (l *Logger) WithLogLevel(level string) *Logger {
	atomicLevel := zap.NewAtomicLevel()

	switch level {
	case "debug":
		atomicLevel.SetLevel(zap.DebugLevel)
	case "info":
		atomicLevel.SetLevel(zap.InfoLevel)
	case "warn":
		atomicLevel.SetLevel(zap.WarnLevel)
	case "error":
		atomicLevel.SetLevel(zap.ErrorLevel)
	default:
		atomicLevel.SetLevel(zap.InfoLevel)
	}

	config := zap.NewProductionConfig()
	config.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	config.Level = atomicLevel

	zapLogger, err := config.Build()
	if err != nil {
		return l // return original if error
	}

	return &Logger{
		Logger: zapLogger,
	}
}

// NewLogger creates a new logger instance following the DI pattern
func NewLogger(injector do.Injector) (*Logger, error) {
	cfg := do.MustInvoke[config.Config](injector)

	// Create logger with configured log level
	baseLogger := &Logger{}
	logger := baseLogger.WithLogLevel(cfg.GetLogLevel())

	return logger, nil
}
