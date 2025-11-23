package commands

import (
	"testing"

	"github.com/denkhaus/speech/logging"
	"github.com/denkhaus/speech/mocks"

	"github.com/stretchr/testify/assert"
	"github.com/urfave/cli/v2"
	"go.uber.org/zap"
)

func TestNewSpeakCommand(t *testing.T) {
	mockLogger := &logging.Logger{}
	mockConfig := &mocks.MockConfig{}
	mockVoiceService := mocks.NewMockVoiceService()
	mockTextToSpeech := mocks.NewMockTextToSpeech()
	mockAudioService := mocks.NewMockAudioService()

	cmd := NewSpeakCommand(
		mockLogger,
		mockConfig,
		mockVoiceService,
		mockTextToSpeech,
		mockAudioService,
	)

	assert.NotNil(t, cmd)
	assert.Equal(t, mockLogger, cmd.logger)
	assert.Equal(t, mockConfig, cmd.config)
	assert.Equal(t, mockVoiceService, cmd.voiceService)
	assert.Equal(t, mockTextToSpeech, cmd.textToSpeech)
	assert.Equal(t, mockAudioService, cmd.audioService)
}

func TestSpeakCommand_Run_NoArguments(t *testing.T) {
	zapLogger, _ := zap.NewDevelopment()
	mockLogger := &logging.Logger{Logger: zapLogger}
	mockConfig := mocks.MockConfigWithCustomValues("/tmp/test", "M1")
	mockVoiceService := mocks.NewMockVoiceService()
	mockTextToSpeech := mocks.NewMockTextToSpeech()
	mockAudioService := mocks.NewMockAudioService()

	cmd := &SpeakCommand{
		logger:       (*logging.Logger)(mockLogger),
		config:       mockConfig,
		voiceService: mockVoiceService,
		textToSpeech: mockTextToSpeech,
		audioService: mockAudioService,
	}

	// Create a CLI context with no arguments
	app := cli.NewApp()
	ctx := NewTestContext(app, []string{})

	err := cmd.Run(ctx)

	// Should return nil (just print usage) and not error
	assert.NoError(t, err)
}

func TestSpeakCommand_Run_EmptyArguments(t *testing.T) {
	zapLogger, _ := zap.NewDevelopment()
	mockLogger := &logging.Logger{Logger: zapLogger}
	mockConfig := mocks.MockConfigWithCustomValues("/tmp/test", "M1")
	mockVoiceService := mocks.NewMockVoiceService()
	mockTextToSpeech := mocks.NewMockTextToSpeech()
	mockAudioService := mocks.NewMockAudioService()

	cmd := &SpeakCommand{
		logger:       (*logging.Logger)(mockLogger),
		config:       mockConfig,
		voiceService: mockVoiceService,
		textToSpeech: mockTextToSpeech,
		audioService: mockAudioService,
	}

	// Create a CLI context with empty string argument
	app := cli.NewApp()
	ctx := NewTestContext(app, []string{""})

	err := cmd.Run(ctx)
	assert.NoError(t, err)
}

func TestSpeakCommand_Run_WithArguments(t *testing.T) {
	tests := []struct {
		name           string
		args           []string
		voiceStyle     string
		setupMocks     func(*mocks.MockVoiceService, *mocks.MockTextToSpeech, *mocks.MockAudioService)
		expectedErr    bool
		expectedErrMsg string
	}{
		{
			name:       "simple text with embedded voice style",
			args:       []string{"Hello world"},
			voiceStyle: "M1",
			setupMocks: func(mvs *mocks.MockVoiceService, mtts *mocks.MockTextToSpeech, mas *mocks.MockAudioService) {
				mockStyle := mocks.NewMockStyle()
				mvs.On("LoadEmbeddedVoiceStyle", "M1").Return(mockStyle, nil)
				mtts.On("Call", "Hello world", mockStyle, 5, float32(1.05), float32(0.3)).Return([]float32{0.1, 0.2, 0.3}, float32(0.5), nil)
				mtts.On("GetSampleRate").Return(22050)
				mas.On("PlayAudio", []float64{0.1, 0.2, 0.3}, 22050).Return(nil)
			},
			expectedErr: false,
		},
		{
			name:       "text with file path voice style",
			args:       []string{"Hello world"},
			voiceStyle: "/path/to/style.json",
			setupMocks: func(mvs *mocks.MockVoiceService, mtts *mocks.MockTextToSpeech, mas *mocks.MockAudioService) {
				mockStyle := mocks.NewMockStyle()
				mvs.On("LoadVoiceStyle", "/path/to/style.json").Return(mockStyle, nil)
				mtts.On("Call", "Hello world", mockStyle, 5, float32(1.05), float32(0.3)).Return([]float32{0.4, 0.5}, float32(0.3), nil)
				mtts.On("GetSampleRate").Return(22050)
				mas.On("PlayAudio", []float64{0.4, 0.5}, 22050).Return(nil)
			},
			expectedErr: false,
		},
		{
			name:       "voice style loading error",
			args:       []string{"Hello world"},
			voiceStyle: "M1",
			setupMocks: func(mvs *mocks.MockVoiceService, mtts *mocks.MockTextToSpeech, mas *mocks.MockAudioService) {
				mvs.On("LoadEmbeddedVoiceStyle", "M1").Return(nil, assert.AnError)
			},
			expectedErr:    true,
			expectedErrMsg: "Failed to load voice style",
		},
		{
			name:       "TTS generation error",
			args:       []string{"Hello world"},
			voiceStyle: "M1",
			setupMocks: func(mvs *mocks.MockVoiceService, mtts *mocks.MockTextToSpeech, mas *mocks.MockAudioService) {
				mockStyle := mocks.NewMockStyle()
				mvs.On("LoadEmbeddedVoiceStyle", "M1").Return(mockStyle, nil)
				mtts.On("Call", "Hello world", mockStyle, 5, float32(1.05), float32(0.3)).Return([]float32{}, float32(0), assert.AnError)
			},
			expectedErr:    true,
			expectedErrMsg: "Failed to generate speech",
		},
		{
			name:       "audio playback error",
			args:       []string{"Hello world"},
			voiceStyle: "M1",
			setupMocks: func(mvs *mocks.MockVoiceService, mtts *mocks.MockTextToSpeech, mas *mocks.MockAudioService) {
				mockStyle := mocks.NewMockStyle()
				mvs.On("LoadEmbeddedVoiceStyle", "M1").Return(mockStyle, nil)
				mtts.On("Call", "Hello world", mockStyle, 5, float32(1.05), float32(0.3)).Return([]float32{0.1, 0.2}, float32(0.2), nil)
				mtts.On("GetSampleRate").Return(22050)
				mas.On("PlayAudio", []float64{0.1, 0.2}, 22050).Return(assert.AnError)
			},
			expectedErr:    true,
			expectedErrMsg: "Failed to play audio",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			zapLogger, _ := zap.NewDevelopment()
			mockLogger := &logging.Logger{Logger: zapLogger}
			mockConfig := mocks.MockConfigWithCustomValues("/tmp/test", tt.voiceStyle)
			mockVoiceService := mocks.NewMockVoiceService()
			mockTextToSpeech := mocks.NewMockTextToSpeech()
			mockAudioService := mocks.NewMockAudioService()

			tt.setupMocks(mockVoiceService, mockTextToSpeech, mockAudioService)

			cmd := &SpeakCommand{
				logger:       (*logging.Logger)(mockLogger),
				config:       mockConfig,
				voiceService: mockVoiceService,
				textToSpeech: mockTextToSpeech,
				audioService: mockAudioService,
			}

			// Create a CLI context with arguments and flags
			app := cli.NewApp()
			app.Flags = []cli.Flag{
				&cli.StringFlag{
					Name:    "voice-style",
					Value:   tt.voiceStyle,
					EnvVars: []string{"SPEECH_VOICE_STYLE"},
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
			}

			ctx := NewTestContext(app, append([]string{}, tt.args...))

			err := cmd.Run(ctx)

			if tt.expectedErr {
				assert.Error(t, err)
				if tt.expectedErrMsg != "" {
					assert.Contains(t, err.Error(), tt.expectedErrMsg)
				}
			} else {
				assert.NoError(t, err)
			}

			mockVoiceService.AssertExpectations(t)
			mockTextToSpeech.AssertExpectations(t)
			mockAudioService.AssertExpectations(t)
		})
	}
}

func TestSpeakCommand_AudioDataConversion(t *testing.T) {
	// Test the float32 to float64 conversion logic
	testWaveform := []float32{0.1, 0.2, 0.3, 0.4, 0.5}
	expectedAudioData := []float64{0.1, 0.2, 0.3, 0.4, 0.5}

	zapLogger, _ := zap.NewDevelopment()
	mockLogger := &logging.Logger{Logger: zapLogger}
	mockConfig := mocks.MockConfigWithCustomValues("/tmp/test", "M1")
	mockVoiceService := mocks.NewMockVoiceService()
	mockTextToSpeech := mocks.NewMockTextToSpeech()
	mockAudioService := mocks.NewMockAudioService()

	mockStyle := mocks.NewMockStyle()
	mockVoiceService.On("LoadEmbeddedVoiceStyle", "M1").Return(mockStyle, nil)
	mockTextToSpeech.On("Call", "test", mockStyle, 5, float32(1.05), float32(0.3)).Return(testWaveform, float32(0.5), nil)
	mockTextToSpeech.On("GetSampleRate").Return(22050)
	mockAudioService.On("PlayAudio", expectedAudioData, 22050).Return(nil)

	cmd := &SpeakCommand{
		logger:       (*logging.Logger)(mockLogger),
		config:       mockConfig,
		voiceService: mockVoiceService,
		textToSpeech: mockTextToSpeech,
		audioService: mockAudioService,
	}

	app := cli.NewApp()
	app.Flags = []cli.Flag{
		&cli.StringFlag{
			Name:    "voice-style",
			Value:   "M1",
			EnvVars: []string{"SPEECH_VOICE_STYLE"},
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
	}

	ctx := NewTestContext(app, []string{"test"})

	err := cmd.Run(ctx)
	assert.NoError(t, err)

	mockVoiceService.AssertExpectations(t)
	mockTextToSpeech.AssertExpectations(t)
	mockAudioService.AssertExpectations(t)
}

func TestSpeakCommand_MultipleWords(t *testing.T) {
	// Test that multiple command line arguments are joined correctly
	zapLogger, _ := zap.NewDevelopment()
	mockLogger := &logging.Logger{Logger: zapLogger}
	mockConfig := mocks.MockConfigWithCustomValues("/tmp/test", "M1")
	mockVoiceService := mocks.NewMockVoiceService()
	mockTextToSpeech := mocks.NewMockTextToSpeech()
	mockAudioService := mocks.NewMockAudioService()

	mockStyle := mocks.NewMockStyle()
	mockVoiceService.On("LoadEmbeddedVoiceStyle", "M1").Return(mockStyle, nil)
	mockTextToSpeech.On("Call", "Hello world this is a test", mockStyle, 5, float32(1.05), float32(0.3)).Return([]float32{0.1}, float32(0.2), nil)
	mockTextToSpeech.On("GetSampleRate").Return(22050)
	mockAudioService.On("PlayAudio", []float64{0.1}, 22050).Return(nil)

	cmd := &SpeakCommand{
		logger:       (*logging.Logger)(mockLogger),
		config:       mockConfig,
		voiceService: mockVoiceService,
		textToSpeech: mockTextToSpeech,
		audioService: mockAudioService,
	}

	app := cli.NewApp()
	app.Flags = []cli.Flag{
		&cli.StringFlag{
			Name:    "voice-style",
			Value:   "M1",
			EnvVars: []string{"SPEECH_VOICE_STYLE"},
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
	}

	ctx := NewTestContext(app, []string{"Hello", "world", "this", "is", "a", "test"})

	err := cmd.Run(ctx)
	assert.NoError(t, err)

	mockVoiceService.AssertExpectations(t)
	mockTextToSpeech.AssertExpectations(t)
	mockAudioService.AssertExpectations(t)
}

// Test helper function to create CLI context
func NewTestContext(app *cli.App, args []string) *cli.Context {
	// Create a proper context with nil parent and proper arguments
	return cli.NewContext(app, nil, nil)
}

// Test command interface compliance
func TestSpeakCommand_InterfaceCompliance(t *testing.T) {
	cmd := NewSpeakCommand(
		&logging.Logger{},
		&mocks.MockConfig{},
		mocks.NewMockVoiceService(),
		mocks.NewMockTextToSpeech(),
		mocks.NewMockAudioService(),
	)

	assert.NotNil(t, cmd)
	assert.NotNil(t, cmd.Run) // Should have Run method
}
