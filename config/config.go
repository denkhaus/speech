package config

import (
	"path/filepath"

	"github.com/samber/do/v2"
	"github.com/urfave/cli/v2"
)

// Config interface defines the configuration functionality
type Config interface {
	GetOnnxDir() string
	GetTotalStep() int
	GetSpeed() float64
	GetVoiceStyle() string
	GetUseGPU() bool
	GetLogLevel() string
	GetSampleRate() int
	GetVoiceStylePath(voiceStyleName string) string
}

// config holds the application configuration
type config struct {
	OnnxDir    string
	TotalStep  int
	Speed      float64
	VoiceStyle string
	UseGPU     bool
	LogLevel   string
	AssetsDir  string
}

// NewConfig creates a new configuration instance following the DI pattern
func NewConfig(injector do.Injector) (Config, error) {
	cliCtx := do.MustInvoke[*cli.Context](injector)

	return &config{
		OnnxDir:    cliCtx.String("onnx-dir"),
		TotalStep:  cliCtx.Int("total-step"),
		Speed:      cliCtx.Float64("speed"),
		VoiceStyle: cliCtx.String("voice-style"),
		UseGPU:     cliCtx.Bool("use-gpu"),
		LogLevel:   cliCtx.String("log-level"),
	}, nil
}

// GetOnnxDir returns the ONNX directory
func (c *config) GetOnnxDir() string {
	return c.OnnxDir
}

// GetTotalStep returns the total step count
func (c *config) GetTotalStep() int {
	return c.TotalStep
}

// GetSpeed returns the speech speed
func (c *config) GetSpeed() float64 {
	return c.Speed
}

// GetVoiceStyle returns the voice style
func (c *config) GetVoiceStyle() string {
	return c.VoiceStyle
}

// GetUseGPU returns whether to use GPU
func (c *config) GetUseGPU() bool {
	return c.UseGPU
}

// GetLogLevel returns the log level
func (c *config) GetLogLevel() string {
	return c.LogLevel
}

// GetVoiceStylePath returns the path for the given voice style
func (c *config) GetVoiceStylePath(voiceStyleName string) string {
	return filepath.Join(c.AssetsDir, "voice_styles", voiceStyleName+".json")
}

// GetSampleRate returns the sample rate - this will be loaded from the config file
func (c *config) GetSampleRate() int {
	// For now, return a default value - in a real implementation,
	// this would be loaded from the tts config file
	return 22050 // Default sample rate
}
