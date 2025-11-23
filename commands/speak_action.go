package commands

import (
	"fmt"
	"os"

	"github.com/denkhaus/speech/audio"
	"github.com/denkhaus/speech/config"
	"github.com/denkhaus/speech/dependencies"
	"github.com/denkhaus/speech/di"
	"github.com/denkhaus/speech/logging"
	"github.com/denkhaus/speech/tts"
	"github.com/denkhaus/speech/voice"

	"github.com/samber/do/v2"
	"github.com/urfave/cli/v2"
)

// NewMainSpeakAction creates the main speak action for the CLI
func NewMainSpeakAction(container di.Container) func(cCtx *cli.Context) error {
	return func(cCtx *cli.Context) error {
		injector := container.Bootstrap(cCtx)

		// Check if dependencies are available before proceeding
		depService := do.MustInvoke[dependencies.Service](injector)
		if err := depService.ValidateDependencies(); err != nil {
			fmt.Fprintf(os.Stderr, "Dependencies validation failed: %v\n", err)
			fmt.Fprintf(os.Stderr, "Please run 'speech deps install' to install missing dependencies.\n")
			return err
		}

		// Initialize the ONNX runtime
		if err := depService.InitializeONNXRuntime(); err != nil {
			fmt.Fprintf(os.Stderr, "Failed to initialize ONNX Runtime: %v\n", err)
			return err
		}
		defer depService.DestroyEnvironment()

		logger, err := do.Invoke[*logging.Logger](injector)
		if err != nil {
			return fmt.Errorf("failed to initialize logger: %w", err)
		}
		cfg, err := do.Invoke[config.Config](injector)
		if err != nil {
			return fmt.Errorf("failed to initialize config: %w", err)
		}
		voiceService, err := do.Invoke[voice.Service](injector)
		if err != nil {
			return fmt.Errorf("failed to initialize voice service: %w", err)
		}
		textToSpeech, err := do.Invoke[tts.TextToSpeech](injector)
		if err != nil {
			return fmt.Errorf("failed to initialize TTS service: %w", err)
		}
		audioService, err := do.Invoke[audio.Service](injector)
		if err != nil {
			return fmt.Errorf("failed to initialize audio service: %w", err)
		}

		speakCmd := NewSpeakCommand(logger, cfg, voiceService, textToSpeech, audioService)
		return speakCmd.Run(cCtx)
	}
}