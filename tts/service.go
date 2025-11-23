package tts

import (
	"encoding/json"
	"fmt"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/denkhaus/speech/config"
	"github.com/denkhaus/speech/logging"
	"github.com/denkhaus/speech/models"
	"github.com/denkhaus/speech/utils"
	"github.com/denkhaus/speech/voice"

	"github.com/samber/do/v2"
	ort "github.com/yalue/onnxruntime_go"
	"go.uber.org/zap"
)

const maxChunkLength = 300

var abbreviations = []string{
	"Dr.", "Mr.", "Mrs.", "Ms.", "Prof.", "Sr.", "Jr.",
	"St.", "Ave.", "Rd.", "Blvd.", "Dept.", "Inc.", "Ltd.",
	"Co.", "Corp.", "etc.", "vs.", "i.e.", "e.g.", "Ph.D.",
}

// UnicodeProcessor handles text processing
type UnicodeProcessor struct {
	indexer []int64
	logger  *logging.Logger
}

// NewUnicodeProcessor creates a new UnicodeProcessor
func NewUnicodeProcessor(unicodeIndexerPath string, logger *logging.Logger) (*UnicodeProcessor, error) {
	indexer, err := loadJSONInt64(unicodeIndexerPath)
	if err != nil {
		return nil, fmt.Errorf("failed to load unicode indexer: %w", err)
	}

	return &UnicodeProcessor{indexer: indexer, logger: logger}, nil
}

// Call processes text list to text IDs and mask
func (up *UnicodeProcessor) Call(textList []string) ([][]int64, [][][]float64) {
	// Preprocess texts
	processedTexts := make([]string, len(textList))
	for i, text := range textList {
		processedTexts[i] = preprocessText(text)
	}

	// Get text lengths
	textLengths := make([]int64, len(processedTexts))
	maxLen := 0
	for i, text := range processedTexts {
		textLengths[i] = int64(len([]rune(text)))
		if int(textLengths[i]) > maxLen {
			maxLen = int(textLengths[i])
		}
	}

	// Create text IDs
	textIDs := make([][]int64, len(processedTexts))
	for i, text := range processedTexts {
		row := make([]int64, maxLen)
		runes := []rune(text)
		for j, r := range runes {
			unicodeVal := int(r)
			if unicodeVal < len(up.indexer) {
				row[j] = up.indexer[unicodeVal]
			} else {
				row[j] = -1
			}
		}
		textIDs[i] = row
	}

	// Create text mask
	textMask := lengthToMask(textLengths, maxLen)

	return textIDs, textMask
}

// TextToSpeech interface defines TTS functionality
type TextToSpeech interface {
	Call(text string, style voice.Style, totalStep int, speed float32, silenceDuration float32) ([]float32, float32, error)
	GetSampleRate() int
	Destroy()
}

// textToSpeech implements the TTS functionality
type textToSpeech struct {
	cfg           models.Config
	textProcessor *UnicodeProcessor
	dpOrt         *ort.DynamicAdvancedSession
	textEncOrt    *ort.DynamicAdvancedSession
	vectorEstOrt  *ort.DynamicAdvancedSession
	vocoderOrt    *ort.DynamicAdvancedSession
	SampleRate    int
	baseChunkSize int
	chunkCompress int
	ldim          int
	logger        *logging.Logger
}

// NewTextToSpeech creates a new text-to-speech service following the DI pattern
func NewTextToSpeech(injector do.Injector) (TextToSpeech, error) {
	logger := do.MustInvoke[*logging.Logger](injector)
	config := do.MustInvoke[config.Config](injector)

	// Validate ONNX directory and required files
	onnxDir := config.GetOnnxDir()
	if _, err := os.Stat(onnxDir); os.IsNotExist(err) {
		return nil, fmt.Errorf("ONNX directory not found: %s. Please ensure the ONNX models are properly installed", onnxDir)
	}

	// Check for required model files
	requiredFiles := []string{
		"tts.json",
		"duration_predictor.onnx",
		"text_encoder.onnx",
		"vector_estimator.onnx",
		"vocoder.onnx",
		"unicode_indexer.json",
	}

	for _, file := range requiredFiles {
		filePath := filepath.Join(onnxDir, file)
		if _, err := os.Stat(filePath); os.IsNotExist(err) {
			return nil, fmt.Errorf("required ONNX file not found: %s. Please ensure all model files are installed", filePath)
		}
	}

	// Load TTS configuration
	cfgPath := filepath.Join(onnxDir, "tts.json")
	data, err := os.ReadFile(cfgPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read TTS config: %w", err)
	}

	var cfg models.Config
	if err := utils.UnmarshalJSON(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse TTS config: %w", err)
	}

	// Load models
	dpPath := filepath.Join(config.GetOnnxDir(), "duration_predictor.onnx")
	textEncPath := filepath.Join(config.GetOnnxDir(), "text_encoder.onnx")
	vectorEstPath := filepath.Join(config.GetOnnxDir(), "vector_estimator.onnx")
	vocoderPath := filepath.Join(config.GetOnnxDir(), "vocoder.onnx")

	dpOrt, err := ort.NewDynamicAdvancedSession(dpPath, []string{"text_ids", "style_dp", "text_mask"},
		[]string{"duration"}, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to load duration predictor: %w", err)
	}

	textEncOrt, err := ort.NewDynamicAdvancedSession(textEncPath, []string{"text_ids", "style_ttl", "text_mask"},
		[]string{"text_emb"}, nil)
	if err != nil {
		dpOrt.Destroy()
		return nil, fmt.Errorf("failed to load text encoder: %w", err)
	}

	vectorEstOrt, err := ort.NewDynamicAdvancedSession(vectorEstPath,
		[]string{"noisy_latent", "text_emb", "style_ttl", "latent_mask", "text_mask", "current_step", "total_step"},
		[]string{"denoised_latent"}, nil)
	if err != nil {
		dpOrt.Destroy()
		textEncOrt.Destroy()
		return nil, fmt.Errorf("failed to load vector estimator: %w", err)
	}

	vocoderOrt, err := ort.NewDynamicAdvancedSession(vocoderPath, []string{"latent"},
		[]string{"wav_tts"}, nil)
	if err != nil {
		dpOrt.Destroy()
		textEncOrt.Destroy()
		vectorEstOrt.Destroy()
		return nil, fmt.Errorf("failed to load vocoder: %w", err)
	}

	// Load text processor
	unicodeIndexerPath := filepath.Join(config.GetOnnxDir(), "unicode_indexer.json")
	textProcessor, err := NewUnicodeProcessor(unicodeIndexerPath, logger)
	if err != nil {
		dpOrt.Destroy()
		textEncOrt.Destroy()
		vectorEstOrt.Destroy()
		vocoderOrt.Destroy()
		return nil, fmt.Errorf("failed to load text processor: %w", err)
	}

	tts := &textToSpeech{
		cfg:           cfg,
		textProcessor: textProcessor,
		dpOrt:         dpOrt,
		textEncOrt:    textEncOrt,
		vectorEstOrt:  vectorEstOrt,
		vocoderOrt:    vocoderOrt,
		SampleRate:    cfg.AE.SampleRate,
		baseChunkSize: cfg.AE.BaseChunkSize,
		chunkCompress: cfg.TTL.ChunkCompressFactor,
		ldim:          cfg.TTL.LatentDim,
		logger:        logger,
	}

	logger.Debug("TTS service initialized successfully")
	return tts, nil
}

func (tts *textToSpeech) sampleNoisyLatent(durOnnx []float32) ([][][]float64, [][][]float64) {
	bsz := len(durOnnx)
	maxDur := float64(0)
	for _, d := range durOnnx {
		if float64(d) > maxDur {
			maxDur = float64(d)
		}
	}

	wavLenMax := maxDur * float64(tts.SampleRate)
	wavLengths := make([]int64, bsz)
	for i, d := range durOnnx {
		wavLengths[i] = int64(float64(d) * float64(tts.SampleRate))
	}

	chunkSize := tts.baseChunkSize * tts.chunkCompress
	latentLen := int((wavLenMax + float64(chunkSize) - 1) / float64(chunkSize))
	latentDim := tts.ldim * tts.chunkCompress

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	noisyLatent := make([][][]float64, bsz)
	for b := 0; b < bsz; b++ {
		batch := make([][]float64, latentDim)
		for d := 0; d < latentDim; d++ {
			row := make([]float64, latentLen)
			for t := 0; t < latentLen; t++ {
				// Box-Muller transform for normal distribution
				// Add epsilon to avoid log(0)
				const eps = 1e-10
				u1 := math.Max(eps, rng.Float64())
				u2 := rng.Float64()
				row[t] = math.Sqrt(-2.0*math.Log(u1)) * math.Cos(2.0*math.Pi*u2)
			}
			batch[d] = row
		}
		noisyLatent[b] = batch
	}

	latentMask := getLatentMask(wavLengths, tts.cfg)

	// Apply mask
	for b := 0; b < bsz; b++ {
		for d := 0; d < latentDim; d++ {
			for t := 0; t < latentLen; t++ {
				noisyLatent[b][d][t] *= latentMask[b][0][t]
			}
		}
	}

	return noisyLatent, latentMask
}

// processTextInputs processes text inputs and returns text IDs and masks with their tensor shapes
// Knot Task: 5d1616bd-6bc0-4e07-ad6f-0a14f1768ea5
func (tts *textToSpeech) processTextInputs(textList []string) ([][]int64, [][][]float64, []int64, []int64, error) {
	textIDs, textMask := tts.textProcessor.Call(textList)

	if len(textIDs) == 0 {
		// Handle empty text list case
		return nil, nil, nil, nil, fmt.Errorf("empty text input")
	}

	bsz := len(textList)
	textIDsShape := []int64{int64(bsz), int64(len(textIDs[0]))}
	textMaskShape := []int64{int64(bsz), 1, int64(len(textMask[0][0]))}

	return textIDs, textMask, textIDsShape, textMaskShape, nil
}

// predictDuration runs duration prediction and applies speed factor
// Knot Task: eb5dc27b-1a75-4047-b3ff-e53ab52ca7b7
func (tts *textToSpeech) predictDuration(textIDs [][]int64, textMask [][][]float64, textIDsShape, textMaskShape []int64, style voice.Style, speed float32) ([]float32, error) {
	// Create tensors for duration prediction
	textIDsTensor := IntArrayToTensor(textIDs, textIDsShape)
	defer textIDsTensor.Destroy()
	textMaskTensor := ArrayToTensor(textMask, textMaskShape)
	defer textMaskTensor.Destroy()

	// Run duration prediction
	dpOutputs := []ort.Value{nil}
	err := tts.dpOrt.Run(
		[]ort.Value{textIDsTensor, style.GetDpTensor(), textMaskTensor},
		dpOutputs,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to run duration predictor: %w", err)
	}

	durTensor := dpOutputs[0].(*ort.Tensor[float32])
	defer durTensor.Destroy()
	durOnnx := durTensor.GetData()

	// Apply speed factor to duration
	for i := range durOnnx {
		durOnnx[i] /= speed
	}

	return durOnnx, nil
}

// encodeText runs text encoding using the text encoder ONNX model
// Knot Task: 855ea314-a467-47a3-a6d4-c4d2aa3c72f7
func (tts *textToSpeech) encodeText(textIDs [][]int64, textMask [][][]float64, textIDsShape, textMaskShape []int64, style voice.Style) (*ort.Tensor[float32], error) {
	// Create tensors for text encoding
	textIDsTensor := IntArrayToTensor(textIDs, textIDsShape)
	defer textIDsTensor.Destroy()
	textMaskTensor := ArrayToTensor(textMask, textMaskShape)
	defer textMaskTensor.Destroy()

	// Run text encoding
	textEncOutputs := []ort.Value{nil}
	err := tts.textEncOrt.Run(
		[]ort.Value{textIDsTensor, style.GetTtlTensor(), textMaskTensor},
		textEncOutputs,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to run text encoder: %w", err)
	}

	textEmbTensor := textEncOutputs[0].(*ort.Tensor[float32])
	return textEmbTensor, nil
}

// performDenoising runs the iterative denoising process on the latent representation
// Knot Task: 5967cf5f-e3b5-4e0a-8b11-cf1bba403d69
func (tts *textToSpeech) performDenoising(xt [][][]float64, latentMask [][][]float64, latentShape, latentMaskShape []int64, textMask [][][]float64, textMaskShape []int64, textEmbTensor *ort.Tensor[float32], style voice.Style, totalStep int) error {
	bsz := len(xt)
	scalarShape := []int64{int64(bsz)}

	// Prepare constant total step tensor
	totalStepArray := make([]float32, bsz)
	for b := 0; b < bsz; b++ {
		totalStepArray[b] = float32(totalStep)
	}
	totalStepTensor, err := ort.NewTensor(scalarShape, totalStepArray)
	if err != nil {
		return fmt.Errorf("failed to create total step tensor: %w", err)
	}
	defer totalStepTensor.Destroy()

	// Denoising loop
	for step := 0; step < totalStep; step++ {
		// Prepare current step tensor
		currentStepArray := make([]float32, bsz)
		for b := 0; b < bsz; b++ {
			currentStepArray[b] = float32(step)
		}

		currentStepTensor, err := ort.NewTensor(scalarShape, currentStepArray)
		if err != nil {
			return fmt.Errorf("failed to create current step tensor: %w", err)
		}

		// Create input tensors for this step
		noisyLatentTensor := ArrayToTensor(xt, latentShape)
		latentMaskTensor := ArrayToTensor(latentMask, latentMaskShape)
		textMaskTensor := ArrayToTensor(textMask, textMaskShape)

		// Run vector estimation
		vectorEstOutputs := []ort.Value{nil}
		err = tts.vectorEstOrt.Run(
			[]ort.Value{
				noisyLatentTensor, textEmbTensor, style.GetTtlTensor(), latentMaskTensor, textMaskTensor,
				currentStepTensor, totalStepTensor,
			},
			vectorEstOutputs,
		)
		if err != nil {
			// Cleanup tensors on error
			currentStepTensor.Destroy()
			noisyLatentTensor.Destroy()
			latentMaskTensor.Destroy()
			textMaskTensor.Destroy()
			return fmt.Errorf("failed to run vector estimator: %w", err)
		}

		denoisedTensor := vectorEstOutputs[0].(*ort.Tensor[float32])
		denoisedData := denoisedTensor.GetData()

		// Update latent with denoised data
		idx := 0
		for b := 0; b < bsz; b++ {
			for d := 0; d < len(xt[b]); d++ {
				for t := 0; t < len(xt[b][d]); t++ {
					xt[b][d][t] = float64(denoisedData[idx])
					idx++
				}
			}
		}

		// Cleanup tensors for this iteration
		currentStepTensor.Destroy()
		noisyLatentTensor.Destroy()
		latentMaskTensor.Destroy()
		textMaskTensor.Destroy()
		denoisedTensor.Destroy()
	}

	return nil
}

// generateWaveform runs the vocoder to generate audio waveform from latents
// Knot Task: a24fad76-10b8-4477-8ca9-8c6dbe7b41e7
func (tts *textToSpeech) generateWaveform(xt [][][]float64, latentShape []int64) ([]float32, error) {
	// Create tensor from final latent representation
	finalLatentTensor := ArrayToTensor(xt, latentShape)
	defer finalLatentTensor.Destroy()

	// Run vocoder to generate waveform
	vocoderOutputs := []ort.Value{nil}
	err := tts.vocoderOrt.Run(
		[]ort.Value{finalLatentTensor},
		vocoderOutputs,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to run vocoder: %w", err)
	}

	wavBatchTensor := vocoderOutputs[0].(*ort.Tensor[float32])
	defer wavBatchTensor.Destroy()
	wav := wavBatchTensor.GetData()

	return wav, nil
}

func (tts *textToSpeech) _infer(textList []string, style voice.Style, totalStep int, speed float32) ([]float32, []float32, error) {
	// Process text inputs
	textIDs, textMask, textIDsShape, textMaskShape, err := tts.processTextInputs(textList)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to process text inputs: %w", err)
	}

	// Predict duration
	durOnnx, err := tts.predictDuration(textIDs, textMask, textIDsShape, textMaskShape, style, speed)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to predict duration: %w", err)
	}

	// Encode text
	textEmbTensor, err := tts.encodeText(textIDs, textMask, textIDsShape, textMaskShape, style)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to encode text: %w", err)
	}
	defer textEmbTensor.Destroy()

	bsz := len(textList)

	// Sample noisy latent
	xt, latentMask := tts.sampleNoisyLatent(durOnnx)
	latentShape := []int64{int64(bsz), int64(len(xt[0])), int64(len(xt[0][0]))}
	latentMaskShape := []int64{int64(bsz), 1, int64(len(latentMask[0][0]))}

	// Perform denoising
	err = tts.performDenoising(xt, latentMask, latentShape, latentMaskShape, textMask, textMaskShape, textEmbTensor, style, totalStep)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to perform denoising: %w", err)
	}

	// Generate waveform
	wav, err := tts.generateWaveform(xt, latentShape)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to generate waveform: %w", err)
	}

	return wav, durOnnx, nil
}

// Call synthesizes speech from a single text with automatic chunking
func (tts *textToSpeech) Call(text string, style voice.Style, totalStep int, speed float32, silenceDuration float32) ([]float32, float32, error) {
	tts.logger.Info("Generating speech", zap.String("text", text), zap.Int("total_step", totalStep), zap.Float32("speed", speed))

	chunks := chunkText(text, 0)

	var wavCat []float32
	var durCat float32

	for i, chunk := range chunks {
		tts.logger.Debug("Processing text chunk", zap.Int("chunk", i+1), zap.String("chunk_text", chunk))
		wav, duration, err := tts._infer([]string{chunk}, style, totalStep, speed)
		if err != nil {
			return nil, 0, err
		}

		dur := duration[0]
		wavLen := int(float32(tts.SampleRate) * dur)
		wavChunk := wav[:wavLen]

		if i == 0 {
			wavCat = wavChunk
			durCat = dur
		} else {
			silenceLen := int(silenceDuration * float32(tts.SampleRate))
			silence := make([]float32, silenceLen)

			wavCat = append(wavCat, silence...)
			wavCat = append(wavCat, wavChunk...)
			durCat += silenceDuration + dur
		}
	}

	tts.logger.Debug("Speech generation completed", zap.Float32("duration", durCat))
	return wavCat, durCat, nil
}

func (tts *textToSpeech) GetSampleRate() int {
	return tts.SampleRate
}

func (tts *textToSpeech) Destroy() {
	if tts.dpOrt != nil {
		tts.dpOrt.Destroy()
	}
	if tts.textEncOrt != nil {
		tts.textEncOrt.Destroy()
	}
	if tts.vectorEstOrt != nil {
		tts.vectorEstOrt.Destroy()
	}
	if tts.vocoderOrt != nil {
		tts.vocoderOrt.Destroy()
	}
}

// Utility functions
func chunkText(text string, maxLen int) []string {
	if maxLen == 0 {
		maxLen = maxChunkLength
	}

	text = strings.TrimSpace(text)
	if text == "" {
		return []string{""}
	}

	// Split by paragraphs
	paragraphs := regexp.MustCompile(`\n\s*\n`).Split(text, -1)
	var chunks []string

	for _, para := range paragraphs {
		para = strings.TrimSpace(para)
		if para == "" {
			continue
		}

		if len(para) <= maxLen {
			chunks = append(chunks, para)
			continue
		}

		// Split by sentences
		sentences := splitSentences(para)
		var current strings.Builder
		currentLen := 0

		for _, sentence := range sentences {
			sentence = strings.TrimSpace(sentence)
			if sentence == "" {
				continue
			}

			sentenceLen := len(sentence)
			if sentenceLen > maxLen {
				// If sentence is longer than maxLen, split by comma or space
				if current.Len() > 0 {
					chunks = append(chunks, strings.TrimSpace(current.String()))
					current.Reset()
					currentLen = 0
				}

				// Try splitting by comma
				parts := strings.Split(sentence, ",")
				for _, part := range parts {
					part = strings.TrimSpace(part)
					if part == "" {
						continue
					}

					partLen := len(part)
					if partLen > maxLen {
						// Split by space as last resort
						words := strings.Fields(part)
						var wordChunk strings.Builder
						wordChunkLen := 0

						for _, word := range words {
							wordLen := len(word)
							if wordChunkLen+wordLen+1 > maxLen && wordChunk.Len() > 0 {
								chunks = append(chunks, strings.TrimSpace(wordChunk.String()))
								wordChunk.Reset()
								wordChunkLen = 0
							}

							if wordChunk.Len() > 0 {
								wordChunk.WriteString(" ")
								wordChunkLen++
							}
							wordChunk.WriteString(word)
							wordChunkLen += wordLen
						}

						if wordChunk.Len() > 0 {
							chunks = append(chunks, strings.TrimSpace(wordChunk.String()))
						}
					} else {
						if currentLen+partLen+1 > maxLen && current.Len() > 0 {
							chunks = append(chunks, strings.TrimSpace(current.String()))
							current.Reset()
							currentLen = 0
						}

						if current.Len() > 0 {
							current.WriteString(", ")
							currentLen += 2
						}
						current.WriteString(part)
						currentLen += partLen
					}
				}
				continue
			}

			if currentLen+sentenceLen+1 > maxLen && current.Len() > 0 {
				chunks = append(chunks, strings.TrimSpace(current.String()))
				current.Reset()
				currentLen = 0
			}

			if current.Len() > 0 {
				current.WriteString(" ")
				currentLen++
			}
			current.WriteString(sentence)
			currentLen += sentenceLen
		}

		if current.Len() > 0 {
			chunks = append(chunks, strings.TrimSpace(current.String()))
		}
	}

	if len(chunks) == 0 {
		return []string{""}
	}

	return chunks
}

func splitSentences(text string) []string {
	// Go's regexp doesn't support lookbehind, so we use a simpler approach
	// Split on sentence boundaries and then check if they're abbreviations
	re := regexp.MustCompile(`([.!?])\s+`)

	// Find all matches
	matches := re.FindAllStringIndex(text, -1)
	if len(matches) == 0 {
		return []string{text}
	}

	var sentences []string
	lastEnd := 0

	for _, match := range matches {
		// Get the text before the punctuation
		beforePunc := text[lastEnd:match[0]]

		// Check if this ends with an abbreviation
		isAbbrev := false
		for _, abbrev := range abbreviations {
			if strings.HasSuffix(strings.TrimSpace(beforePunc+text[match[0]:match[0]+1]), abbrev) {
				isAbbrev = true
				break
			}
		}

		if !isAbbrev {
			// This is a real sentence boundary
			sentences = append(sentences, text[lastEnd:match[1]])
			lastEnd = match[1]
		}
	}

	// Add the remaining text
	if lastEnd < len(text) {
		sentences = append(sentences, text[lastEnd:])
	}

	if len(sentences) == 0 {
		return []string{text}
	}

	return sentences
}

func preprocessText(text string) string {
	// Simple normalization (Go doesn't have built-in NFKD normalization)
	// For full Unicode normalization, use golang.org/x/text/unicode/norm
	return text
}

func lengthToMask(lengths []int64, maxLen int) [][][]float64 {
	bsz := len(lengths)
	mask := make([][][]float64, bsz)

	for i := 0; i < bsz; i++ {
		row := make([]float64, maxLen)
		for j := 0; j < maxLen; j++ {
			if int64(j) < lengths[i] {
				row[j] = 1.0
			} else {
				row[j] = 0.0
			}
		}
		mask[i] = [][]float64{row}
	}

	return mask
}

func getLatentMask(wavLengths []int64, cfg models.Config) [][][]float64 {
	baseChunkSize := int64(cfg.AE.BaseChunkSize)
	chunkCompressFactor := int64(cfg.TTL.ChunkCompressFactor)
	latentSize := baseChunkSize * chunkCompressFactor

	latentLengths := make([]int64, len(wavLengths))
	maxLen := int64(0)
	for i, wavLen := range wavLengths {
		latentLengths[i] = (wavLen + latentSize - 1) / latentSize
		if latentLengths[i] > maxLen {
			maxLen = latentLengths[i]
		}
	}

	return lengthToMask(latentLengths, int(maxLen))
}

// JSON loading helpers
func loadJSONInt64(filePath string) ([]int64, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}

	var result []int64
	if err := utils.UnmarshalJSON(data, &result); err != nil {
		return nil, err
	}

	return result, nil
}

// Tensor conversion utilities
func ArrayToTensor(array [][][]float64, shape []int64) *ort.Tensor[float32] {
	// Flatten array
	totalSize := int64(1)
	for _, dim := range shape {
		totalSize *= dim
	}

	flat := make([]float32, totalSize)
	idx := 0
	for b := 0; b < len(array); b++ {
		for d := 0; d < len(array[b]); d++ {
			for t := 0; t < len(array[b][d]); t++ {
				flat[idx] = float32(array[b][d][t])
				idx++
			}
		}
	}

	tensor, err := ort.NewTensor(shape, flat)
	if err != nil {
		panic(err)
	}

	return tensor
}

func IntArrayToTensor(array [][]int64, shape []int64) *ort.Tensor[int64] {
	// Flatten array
	totalSize := int64(1)
	for _, dim := range shape {
		totalSize *= dim
	}

	flat := make([]int64, totalSize)
	idx := 0
	for b := 0; b < len(array); b++ {
		for t := 0; t < len(array[b]); t++ {
			flat[idx] = array[b][t]
			idx++
		}
	}

	tensor, err := ort.NewTensor(shape, flat)
	if err != nil {
		panic(err)
	}

	return tensor
}

// Helper functions
func unmarshalJSON(data []byte, v interface{}) error {
	return json.Unmarshal(data, v)
}
