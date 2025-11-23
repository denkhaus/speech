package voice

import (
	"embed"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/denkhaus/speech/config"
	"github.com/denkhaus/speech/logging"
	"github.com/denkhaus/speech/models"

	"github.com/samber/do/v2"
	ort "github.com/yalue/onnxruntime_go"
	"go.uber.org/zap"
)

//go:embed voice_styles/*.json
var voiceStylesFS embed.FS

// Style interface defines voice style functionality
type Style interface {
	Destroy()
	GetTtlTensor() *ort.Tensor[float32]
	GetDpTensor() *ort.Tensor[float32]
}

// style represents a voice style with tensors
type style struct {
	ttlTensor *ort.Tensor[float32]
	dpTensor  *ort.Tensor[float32]
}

// GetTtlTensor returns the TTL tensor
func (s *style) GetTtlTensor() *ort.Tensor[float32] {
	return s.ttlTensor
}

// GetDpTensor returns the DP tensor
func (s *style) GetDpTensor() *ort.Tensor[float32] {
	return s.dpTensor
}

// Destroy releases the tensor resources
func (s *style) Destroy() {
	if s.ttlTensor != nil {
		s.ttlTensor.Destroy()
	}
	if s.dpTensor != nil {
		s.dpTensor.Destroy()
	}
}

// Service interface defines voice service functionality
type Service interface {
	LoadVoiceStyle(voiceStylePath string) (Style, error)
	LoadEmbeddedVoiceStyle(voiceStyleName string) (Style, error)
}

// service implements the voice service
type service struct {
	config config.Config
	logger *logging.Logger
}

// NewService creates a new voice service instance following the DI pattern
func NewService(injector do.Injector) (Service, error) {
	logger := do.MustInvoke[*logging.Logger](injector)
	config := do.MustInvoke[config.Config](injector)

	return &service{
		config: config,
		logger: logger,
	}, nil
}

// LoadVoiceStyle loads voice style from a file path
func (s *service) LoadVoiceStyle(voiceStylePath string) (Style, error) {
	s.logger.Debug("Loading voice style", zap.String("path", voiceStylePath))

	data, err := os.ReadFile(voiceStylePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read voice style file: %w", err)
	}

	var voiceStyle models.VoiceStyleData
	if err := json.Unmarshal(data, &voiceStyle); err != nil {
		return nil, fmt.Errorf("failed to parse voice style JSON: %w", err)
	}

	ttlDims := voiceStyle.StyleTTL.Dims
	dpDims := voiceStyle.StyleDP.Dims

	ttlDim1 := ttlDims[1]
	ttlDim2 := ttlDims[2]
	dpDim1 := dpDims[1]
	dpDim2 := dpDims[2]

	ttlSize := int(ttlDim1 * ttlDim2)
	dpSize := int(dpDim1 * dpDim2)

	ttlFlat := make([]float32, ttlSize)
	dpFlat := make([]float32, dpSize)

	// Flatten TTL data
	ttlIdx := 0
	for _, batch := range voiceStyle.StyleTTL.Data {
		for _, row := range batch {
			for _, val := range row {
				ttlFlat[ttlIdx] = float32(val)
				ttlIdx++
			}
		}
	}

	// Flatten DP data
	dpIdx := 0
	for _, batch := range voiceStyle.StyleDP.Data {
		for _, row := range batch {
			for _, val := range row {
				dpFlat[dpIdx] = float32(val)
				dpIdx++
			}
		}
	}

	ttlShape := []int64{1, ttlDim1, ttlDim2}
	dpShape := []int64{1, dpDim1, dpDim2}

	ttlTensor, err := ort.NewTensor(ttlShape, ttlFlat)
	if err != nil {
		return nil, fmt.Errorf("failed to create TTL tensor: %w", err)
	}

	dpTensor, err := ort.NewTensor(dpShape, dpFlat)
	if err != nil {
		ttlTensor.Destroy()
		return nil, fmt.Errorf("failed to create DP tensor: %w", err)
	}

	return &style{
		ttlTensor: ttlTensor,
		dpTensor:  dpTensor,
	}, nil
}

// LoadEmbeddedVoiceStyle loads voice style from embedded resources
func (s *service) LoadEmbeddedVoiceStyle(voiceStyleName string) (Style, error) {
	s.logger.Debug("Loading embedded voice style", zap.String("name", voiceStyleName))

	embeddedPath := fmt.Sprintf("voice_styles/%s.json", voiceStyleName)
	data, err := voiceStylesFS.ReadFile(embeddedPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read embedded voice style: %w", err)
	}

	// Write to a temporary file
	tempDir, err := os.MkdirTemp("", "speech_voice_")
	if err != nil {
		return nil, fmt.Errorf("creating temp directory: %w", err)
	}
	defer os.RemoveAll(tempDir)

	voiceStylePath := filepath.Join(tempDir, fmt.Sprintf("%s.json", voiceStyleName))
	if err := os.WriteFile(voiceStylePath, data, 0o644); err != nil {
		return nil, fmt.Errorf("writing voice style to temp file: %w", err)
	}

	return s.LoadVoiceStyle(voiceStylePath)
}
