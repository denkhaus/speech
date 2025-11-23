package commands

import (
	"fmt"
	"strings"

	"github.com/denkhaus/speech/audio"
	"github.com/denkhaus/speech/config"
	"github.com/denkhaus/speech/logging"
	"github.com/denkhaus/speech/tts"
	"github.com/denkhaus/speech/utils"
	"github.com/denkhaus/speech/voice"

	"github.com/urfave/cli/v2"
	"go.uber.org/zap"
)

// SpeakCommand handles the speak command
type SpeakCommand struct {
	logger       *logging.Logger
	config       config.Config
	voiceService voice.Service
	textToSpeech tts.TextToSpeech
	audioService audio.Service
}

// NewSpeakCommand creates a new speak command
func NewSpeakCommand(
	logger *logging.Logger,
	config config.Config,
	voiceService voice.Service,
	textToSpeech tts.TextToSpeech,
	audioService audio.Service,
) *SpeakCommand {
	return &SpeakCommand{
		logger:       logger,
		config:       config,
		voiceService: voiceService,
		textToSpeech: textToSpeech,
		audioService: audioService,
	}
}

// Run executes the speak command
func (c *SpeakCommand) Run(cCtx *cli.Context) error {
	var text string
	var readErr error

	// Check for file input first (exclusive behavior)
	filePath := cCtx.String("file")
	if filePath != "" {
		// File input mode
		c.logger.Info("Processing file input", zap.String("file", filePath))

		// Validate file using our utility
		fileInfo, validateErr := utils.ValidateFile(filePath)
		if validateErr != nil {
			return validateErr
		}

		// Read file content
		text, readErr = utils.ReadTextFile(filePath)
		if readErr != nil {
			return readErr
		}

		c.logger.Info("Successfully read file",
			zap.String("file", filePath),
			zap.String("extension", fileInfo.Extension),
			zap.Int64("size", fileInfo.Size))
	} else {
		// Text input mode (original behavior)
		if cCtx.NArg() == 0 {
			fmt.Println("Usage: speech \"text to speak\"")
			fmt.Println("       speech --file path/to/file.txt")
			fmt.Println("       speech -f path/to/file.md")
			fmt.Println("Example: speech \"Hello, this is a test\"")
			fmt.Println("         speech --file README.md")
			return nil
		}

		text = strings.Join(cCtx.Args().Slice(), " ")
	}

	// Get voice style
	// Knot Task: a5ac872b-9e6e-4c49-a06b-fb448084ba41 | Brain Memory: 3d6472be-e34e-49dd-a6bb-e87cd36217e1
	voiceStyleName := cCtx.String("voice-style")
	var voiceStyle voice.Style
	var err error

	if strings.Contains(voiceStyleName, ".json") {
		// It's a path to a voice style file
		voiceStyle, err = c.voiceService.LoadVoiceStyle(voiceStyleName)
	} else {
		// It's a voice style name, load from embedded resources
		voiceStyle, err = c.voiceService.LoadEmbeddedVoiceStyle(voiceStyleName)
	}

	if err != nil {
		c.logger.Error("Failed to load voice style", zap.Error(err))
		return err
	}
	defer voiceStyle.Destroy()

	// Synthesize speech
	c.logger.Info("Generating speech", zap.String("text", text), zap.String("voice_style", voiceStyleName))

	wav, duration, err := c.textToSpeech.Call(text, voiceStyle, cCtx.Int("total-step"), float32(cCtx.Float64("speed")), 0.3)
	if err != nil {
		c.logger.Error("Failed to generate speech", zap.Error(err))
		return err
	}

	// Convert to audio data
	audioData := make([]float64, len(wav))
	for i, sample := range wav {
		audioData[i] = float64(sample)
	}

	// Play audio using paplay
	c.logger.Debug("Playing audio", zap.Float32("duration", duration))
	if err := c.audioService.PlayAudio(audioData, c.textToSpeech.GetSampleRate()); err != nil {
		c.logger.Error("Failed to play audio", zap.Error(err))
		return err
	}

	c.logger.Info("Speech completed successfully")
	return nil
}
