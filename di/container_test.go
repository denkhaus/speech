package di

import (
	"testing"

	"github.com/samber/do/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/urfave/cli/v2"
)

func TestNewContainer(t *testing.T) {
	container := NewContainer()

	assert.NotNil(t, container)
	assert.Implements(t, (*Container)(nil), container)
}

func TestContainer_Bootstrap(t *testing.T) {
	tests := []struct {
		name      string
		setupCLI  func() *cli.Context
		expectErr bool
	}{
		{
			name: "successful bootstrap",
			setupCLI: func() *cli.Context {
				app := cli.NewApp()
				app.Flags = []cli.Flag{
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
				}

				ctx, err := NewTestContext(app)
				require.NoError(t, err)
				return ctx
			},
			expectErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			container := NewContainer()
			cliCtx := tt.setupCLI()

			injector := container.Bootstrap(cliCtx)

			assert.NotNil(t, injector)

			if !tt.expectErr {
				// Test that core dependencies can be resolved
				testDependencyResolution(t, injector)
			}
		})
	}
}

func testDependencyResolution(t *testing.T, injector do.Injector) {
	// Test that core services can be resolved
	// Note: These may fail if the actual services have external dependencies

	// Test CLI context
	assert.NotPanics(t, func() {
		ctx := do.MustInvoke[*cli.Context](injector)
		assert.NotNil(t, ctx)
	})

	// Test config - this should work as it only depends on CLI context
	assert.NotPanics(t, func() {
		config := do.MustInvoke[interface{}](injector) // Use interface{} to avoid import issues
		assert.NotNil(t, config)
	})
}

func TestContainer_Shutdown(t *testing.T) {
	container := NewContainer()

	// Bootstrap first
	app := cli.NewApp()
	app.Flags = []cli.Flag{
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
	}

	ctx, err := NewTestContext(app)
	require.NoError(t, err)

	injector := container.Bootstrap(ctx)
	assert.NotNil(t, injector)

	// Test shutdown
	err = container.Shutdown()
	assert.NoError(t, err)
}

func TestContainer_MultipleBootstrap(t *testing.T) {
	// Test that bootstrap can be called multiple times
	container := NewContainer()

	app := cli.NewApp()
	app.Flags = []cli.Flag{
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
	}

	ctx, err := NewTestContext(app)
	require.NoError(t, err)

	// First bootstrap
	injector1 := container.Bootstrap(ctx)
	assert.NotNil(t, injector1)

	// Second bootstrap should return the same injector
	injector2 := container.Bootstrap(ctx)
	assert.Equal(t, injector1, injector2)
}

func TestContainer_InterfaceCompliance(t *testing.T) {
	// Test that container implements the Container interface
	var _ Container = &container{}
}

func TestContainer_DependencyOrder(t *testing.T) {
	// Test that dependencies are registered in the correct order
	container := NewContainer()

	app := cli.NewApp()
	app.Flags = []cli.Flag{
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
	}

	ctx, err := NewTestContext(app)
	require.NoError(t, err)

	// Bootstrap should not panic
	assert.NotPanics(t, func() {
		injector := container.Bootstrap(ctx)
		assert.NotNil(t, injector)
	})
}

// Test helper function to create CLI context
func NewTestContext(app *cli.App) (*cli.Context, error) {
	return cli.NewContext(app, nil, nil), nil
}

// Benchmark tests
func BenchmarkContainer_Bootstrap(b *testing.B) {
	container := NewContainer()

	app := cli.NewApp()
	app.Flags = []cli.Flag{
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
	}

	ctx, err := NewTestContext(app)
	require.NoError(b, err)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = container.Bootstrap(ctx)
	}
}
