package di

import (
	"github.com/samber/do/v2"
	"github.com/denkhaus/speech/audio"
	"github.com/denkhaus/speech/config"
	"github.com/denkhaus/speech/dependencies"
	"github.com/denkhaus/speech/logging"
	"github.com/denkhaus/speech/tts"
	"github.com/denkhaus/speech/voice"
	"github.com/urfave/cli/v2"
)

// Container interface defines the DI container functionality
type Container interface {
	Bootstrap(cliCtx *cli.Context) do.Injector
	Shutdown() error
}

// container implements the Container interface
type container struct {
	injector do.Injector
}

// NewContainer creates a new dependency injection container.
func NewContainer() Container {
	return &container{
		injector: do.New(),
	}
}

// Bootstrap registers all application dependencies.
func (c *container) Bootstrap(cliCtx *cli.Context) do.Injector {
	// Register CLI context
	do.ProvideValue(c.injector, cliCtx)

	// Core services first (no dependencies)
	do.Provide(c.injector, config.NewConfig)
	do.Provide(c.injector, logging.NewLogger)

	// Services with minimal dependencies
	do.Provide(c.injector, voice.NewService)
	do.Provide(c.injector, tts.NewTextToSpeech)
	do.Provide(c.injector, audio.NewService)
	do.Provide(c.injector, dependencies.NewService)

	return c.injector
}

func (c *container) Shutdown() error {
	return c.injector.Shutdown()
}