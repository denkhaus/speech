package main

import (
	"fmt"
	"os"

	"github.com/denkhaus/speech/commands"
	"github.com/denkhaus/speech/di"

	"github.com/urfave/cli/v2"
)

func main() {
	container := di.NewContainer()
	defer container.Shutdown()

	app := &cli.App{
		Name:  "speech",
		Usage: "A text-to-speech application that reads text aloud",
		Commands: []*cli.Command{
			commands.NewDepsCommand(container),
		},
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:    "file",
				Aliases: []string{"f"},
				Value:   "",
				Usage:   "Path to text file (.txt or .md) to read content from",
			},
			// Knot Task: 8839f76f-44c4-4f6c-890b-be7b6491a218 | Brain Memory: 3d6472be-e34e-49dd-a6bb-e87cd36217e1
			&cli.BoolFlag{
				Name:    "use-gpu",
				Aliases: []string{"g"},
				Value:   false,
				Usage:   "Use GPU for inference (default: CPU)",
				EnvVars: []string{"SPEECH_USE_GPU"},
			},
			&cli.StringFlag{
				Name:    "onnx-dir",
				Value:   "onnx",
				Usage:   "Path to ONNX model directory",
				EnvVars: []string{"SPEECH_ONNX_DIR"},
			},
			&cli.IntFlag{
				Name:    "total-step",
				Value:   5,
				Usage:   "Number of denoising steps",
				EnvVars: []string{"SPEECH_TOTAL_STEP"},
			},
			&cli.Float64Flag{
				Name:    "speed",
				Value:   1.05,
				Usage:   "Speech speed factor (higher = faster)",
				EnvVars: []string{"SPEECH_SPEED"},
			},
			&cli.StringFlag{
				Name:    "voice-style",
				Value:   "M1", // Sane default
				Usage:   "Voice style (M1, M2, F1, F2) or path to voice style file",
				EnvVars: []string{"SPEECH_VOICE_STYLE"},
			},
			&cli.StringFlag{
				Name:    "log-level",
				Value:   "info", // Sane default
				Usage:   "Log level (debug, info, warn, error)",
				EnvVars: []string{"SPEECH_LOG_LEVEL"},
			},
		},
		Action: commands.NewMainSpeakAction(container),
	}

	if err := app.Run(os.Args); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
