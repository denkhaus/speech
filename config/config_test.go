package config

import (
	"testing"

	"github.com/samber/do/v2"
	"github.com/stretchr/testify/assert"
	"github.com/urfave/cli/v2"
)

func TestNewConfig(t *testing.T) {
	tests := []struct {
		name      string
		cliFlags  []cli.Flag
		cliArgs   []string
		expected  Config
		expectErr bool
	}{
		{
			name: "default config",
			cliFlags: []cli.Flag{
				&cli.StringFlag{
					Name:    "onnx-dir",
					Value:   "assets/onnx",
					EnvVars: []string{"SPEECH_ONNX_DIR"},
				},
				&cli.IntFlag{
					Name:    "total-step",
					Value:   5,
					EnvVars: []string{"SPEECH_TOTAL_STEP"},
				},
				&cli.Float64Flag{
					Name:    "speed",
					Value:   1.05,
					EnvVars: []string{"SPEECH_SPEED"},
				},
				&cli.StringFlag{
					Name:    "voice-style",
					Value:   "M1",
					EnvVars: []string{"SPEECH_VOICE_STYLE"},
				},
				&cli.BoolFlag{
					Name:    "use-gpu",
					Value:   false,
					EnvVars: []string{"SPEECH_USE_GPU"},
				},
			},
			cliArgs: []string{"speech"},
			expected: &config{
				OnnxDir:    "assets/onnx",
				TotalStep:  5,
				Speed:      1.05,
				VoiceStyle: "M1",
				UseGPU:     false,
			},
			expectErr: false,
		},
		{
			name: "custom config",
			cliFlags: []cli.Flag{
				&cli.StringFlag{
					Name:    "onnx-dir",
					Value:   "assets/onnx",
					EnvVars: []string{"SPEECH_ONNX_DIR"},
				},
				&cli.IntFlag{
					Name:    "total-step",
					Value:   5,
					EnvVars: []string{"SPEECH_TOTAL_STEP"},
				},
				&cli.Float64Flag{
					Name:    "speed",
					Value:   1.05,
					EnvVars: []string{"SPEECH_SPEED"},
				},
				&cli.StringFlag{
					Name:    "voice-style",
					Value:   "M1",
					EnvVars: []string{"SPEECH_VOICE_STYLE"},
				},
				&cli.BoolFlag{
					Name:    "use-gpu",
					Value:   false,
					EnvVars: []string{"SPEECH_USE_GPU"},
				},
			},
			cliArgs: []string{
				"speech",
				"--onnx-dir", "/custom/onnx",
				"--total-step", "10",
				"--speed", "2.0",
				"--voice-style", "F1",
				"--use-gpu",
			},
			expected: &config{
				OnnxDir:    "/custom/onnx",
				TotalStep:  10,
				Speed:      2.0,
				VoiceStyle: "F1",
				UseGPU:     true,
			},
			expectErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app := &cli.App{
				Name:   "speech",
				Flags:  tt.cliFlags,
				Action: func(ctx *cli.Context) error {
					injector := do.New()
					do.ProvideValue[*cli.Context](injector, ctx)

					cfg, err := NewConfig(injector)

					if tt.expectErr {
						assert.Error(t, err)
						assert.Nil(t, cfg)
					} else {
						assert.NoError(t, err)
						assert.NotNil(t, cfg)

						// Test each getter method
						assert.Equal(t, tt.expected.GetOnnxDir(), cfg.GetOnnxDir())
						assert.Equal(t, tt.expected.GetTotalStep(), cfg.GetTotalStep())
						assert.Equal(t, tt.expected.GetSpeed(), cfg.GetSpeed())
						assert.Equal(t, tt.expected.GetVoiceStyle(), cfg.GetVoiceStyle())
						assert.Equal(t, tt.expected.GetUseGPU(), cfg.GetUseGPU())
					}

					return nil
				},
			}

			err := app.Run(tt.cliArgs)
			assert.NoError(t, err)
		})
	}
}

func TestConfig_Getters(t *testing.T) {
	testConfig := &config{
		OnnxDir:    "/test/onnx",
		TotalStep:  15,
		Speed:      1.5,
		VoiceStyle: "M2",
		UseGPU:     true,
		AssetsDir:  "/test/assets",
	}

	tests := []struct {
		name     string
		testFunc func(Config) interface{}
		expected interface{}
	}{
		{
			name:     "GetOnnxDir",
			testFunc: func(c Config) interface{} { return c.GetOnnxDir() },
			expected: "/test/onnx",
		},
		{
			name:     "GetTotalStep",
			testFunc: func(c Config) interface{} { return c.GetTotalStep() },
			expected: 15,
		},
		{
			name:     "GetSpeed",
			testFunc: func(c Config) interface{} { return c.GetSpeed() },
			expected: 1.5,
		},
		{
			name:     "GetVoiceStyle",
			testFunc: func(c Config) interface{} { return c.GetVoiceStyle() },
			expected: "M2",
		},
		{
			name:     "GetUseGPU",
			testFunc: func(c Config) interface{} { return c.GetUseGPU() },
			expected: true,
		},
		{
			name:     "GetSampleRate",
			testFunc: func(c Config) interface{} { return c.GetSampleRate() },
			expected: 22050, // Default value
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.testFunc(testConfig)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestConfig_GetVoiceStylePath(t *testing.T) {
	tests := []struct {
		name           string
		assetsDir      string
		voiceStyleName string
		expected       string
	}{
		{
			name:           "standard voice style",
			assetsDir:      "/assets",
			voiceStyleName: "M1",
			expected:       "/assets/voice_styles/M1.json",
		},
		{
			name:           "custom voice style",
			assetsDir:      "/custom/assets",
			voiceStyleName: "custom_voice",
			expected:       "/custom/assets/voice_styles/custom_voice.json",
		},
		{
			name:           "empty voice style",
			assetsDir:      "/assets",
			voiceStyleName: "",
			expected:       "/assets/voice_styles/.json",
		},
		{
			name:           "voice style with path separators",
			assetsDir:      "/assets",
			voiceStyleName: "style/substyle",
			expected:       "/assets/voice_styles/style/substyle.json",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &config{
				AssetsDir: tt.assetsDir,
			}

			result := cfg.GetVoiceStylePath(tt.voiceStyleName)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestConfig_InterfaceCompliance(t *testing.T) {
	// Test that config implements the Config interface
	var _ Config = &config{}
}

// Edge cases and error conditions
func TestConfig_EdgeCases(t *testing.T) {
	t.Run("empty config", func(t *testing.T) {
		cfg := &config{}

		// Test that getters don't panic on empty config
		assert.NotEmpty(t, cfg.GetSampleRate()) // Should return default value
		assert.Empty(t, cfg.GetOnnxDir())
		assert.Empty(t, cfg.GetVoiceStyle())
	})

	t.Run("zero values", func(t *testing.T) {
		cfg := &config{
			OnnxDir:    "",
			TotalStep:  0,
			Speed:      0.0,
			VoiceStyle: "",
			UseGPU:     false,
			AssetsDir:  "",
		}

		assert.Equal(t, 0, cfg.GetTotalStep())
		assert.Equal(t, 0.0, cfg.GetSpeed())
		assert.Equal(t, "", cfg.GetOnnxDir())
		assert.Equal(t, "", cfg.GetVoiceStyle())
		assert.False(t, cfg.GetUseGPU())
		assert.Equal(t, 22050, cfg.GetSampleRate()) // Should still return default
	})
}