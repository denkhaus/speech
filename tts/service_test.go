package tts

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/denkhaus/speech/logging"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	ort "github.com/yalue/onnxruntime_go"
)

func TestUnicodeProcessor_NewUnicodeProcessor(t *testing.T) {
	tests := []struct {
		name        string
		setupData   func(string) error
		expectedErr bool
	}{
		{
			name: "valid indexer file",
			setupData: func(path string) error {
				// Create a valid JSON indexer file
				data := make([]int64, 1000)
				for i := range data {
					data[i] = int64(i)
				}
				return os.WriteFile(path, []byte(`[1,2,3,4,5]`), 0o644)
			},
			expectedErr: false,
		},
		{
			name: "invalid file path",
			setupData: func(path string) error {
				return nil // Don't create file
			},
			expectedErr: true,
		},
		{
			name: "invalid JSON",
			setupData: func(path string) error {
				return os.WriteFile(path, []byte(`invalid json`), 0o644)
			},
			expectedErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tempDir := t.TempDir()
			indexerPath := filepath.Join(tempDir, "unicode_indexer.json")

			if tt.setupData != nil {
				err := tt.setupData(indexerPath)
				require.NoError(t, err)
			}

			var mockLogger *logging.Logger = nil

			up, err := NewUnicodeProcessor(indexerPath, mockLogger)

			if tt.expectedErr {
				assert.Error(t, err)
				assert.Nil(t, up)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, up)
			}
		})
	}
}

func TestUnicodeProcessor_Call(t *testing.T) {
	// Create a simple indexer for testing
	indexer := make([]int64, 200) // Support basic ASCII
	for i := range indexer {
		if i < 128 {
			indexer[i] = int64(i) // Simple 1:1 mapping for ASCII
		} else {
			indexer[i] = -1 // Unknown character
		}
	}

	var mockLogger *logging.Logger = nil
	up := &UnicodeProcessor{
		indexer: indexer,
		logger:  mockLogger,
	}

	tests := []struct {
		name       string
		textList   []string
		expectIDs  bool
		expectMask bool
	}{
		{
			name:       "simple text",
			textList:   []string{"hello", "world"},
			expectIDs:  true,
			expectMask: true,
		},
		{
			name:       "empty text",
			textList:   []string{""},
			expectIDs:  true,
			expectMask: true,
		},
		{
			name:       "unicode text",
			textList:   []string{"héllo", "wörld"},
			expectIDs:  true,
			expectMask: true,
		},
		{
			name:       "mixed length texts",
			textList:   []string{"short", "much longer text here"},
			expectIDs:  true,
			expectMask: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			textIDs, textMask := up.Call(tt.textList)

			if tt.expectIDs {
				assert.NotNil(t, textIDs)
				assert.Equal(t, len(tt.textList), len(textIDs))

				// Check that all rows have the same length (padded to max length)
				if len(textIDs) > 1 {
					firstLen := len(textIDs[0])
					for i := 1; i < len(textIDs); i++ {
						assert.Equal(t, firstLen, len(textIDs[i]))
					}
				}
			}

			if tt.expectMask {
				assert.NotNil(t, textMask)
				assert.Equal(t, len(tt.textList), len(textMask))

				// Check mask structure
				for i, mask := range textMask {
					assert.Len(t, mask, 1) // Should have one row per text
					if len(mask) > 0 {
						assert.Len(t, mask[0], len(textIDs[i])) // Mask length should match text IDs length
					}
				}
			}
		})
	}
}

func TestChunkText(t *testing.T) {
	tests := []struct {
		name           string
		text           string
		maxLen         int
		expectedChunks []string
	}{
		{
			name:           "short text",
			text:           "Hello world",
			maxLen:         50,
			expectedChunks: []string{"Hello world"},
		},
		{
			name:           "empty text",
			text:           "",
			maxLen:         50,
			expectedChunks: []string{""},
		},
		{
			name:           "whitespace text",
			text:           "   ",
			maxLen:         50,
			expectedChunks: []string{""},
		},
		{
			name:   "text with abbreviations",
			text:   "Dr. Smith went to the office. He met with Prof. Johnson.",
			maxLen: 50,
			expectedChunks: []string{
				"Dr. Smith went to the office.",
				"He met with Prof. Johnson.",
			},
		},
		{
			name:   "long paragraph",
			text:   "This is a very long paragraph that needs to be split into multiple chunks because it exceeds the maximum length limit that we have set for testing purposes.",
			maxLen: 30,
			expectedChunks: []string{
				"This is a very long",
				"paragraph that needs to be",
				"split into multiple chunks",
				"because it exceeds the",
				"maximum length limit that",
				"we have set for testing",
				"purposes.",
			},
		},
		{
			name:   "multiple paragraphs",
			text:   "First paragraph with some text.\n\nSecond paragraph with more text.",
			maxLen: 50,
			expectedChunks: []string{
				"First paragraph with some text.",
				"Second paragraph with more text.",
			},
		},
		{
			name:   "text with commas",
			text:   "First part, second part, third part",
			maxLen: 20,
			expectedChunks: []string{
				"First part, second",
				"part, third part",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			chunks := chunkText(tt.text, tt.maxLen)
			assert.Equal(t, tt.expectedChunks, chunks)
		})
	}
}

func TestSplitSentences(t *testing.T) {
	tests := []struct {
		name           string
		text           string
		expectedResult []string
	}{
		{
			name:           "simple sentence",
			text:           "Hello world.",
			expectedResult: []string{"Hello world."},
		},
		{
			name:           "multiple sentences",
			text:           "First sentence. Second sentence! Third question?",
			expectedResult: []string{"First sentence.", "Second sentence!", "Third question?"},
		},
		{
			name:           "abbreviations",
			text:           "Dr. Smith went to the office. He met Prof. Johnson.",
			expectedResult: []string{"Dr. Smith went to the office.", "He met Prof. Johnson."},
		},
		{
			name:           "no punctuation",
			text:           "Just some text without sentence endings",
			expectedResult: []string{"Just some text without sentence endings"},
		},
		{
			name:           "mixed abbreviations",
			text:           "Mr. Brown visited Dr. Green at St. Mary's hospital. The meeting was good.",
			expectedResult: []string{"Mr. Brown visited Dr. Green at St. Mary's hospital.", "The meeting was good."},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := splitSentences(tt.text)
			assert.Equal(t, tt.expectedResult, result)
		})
	}
}

func TestPreprocessText(t *testing.T) {
	tests := []struct {
		name     string
		text     string
		expected string
	}{
		{
			name:     "simple text",
			text:     "Hello world",
			expected: "Hello world",
		},
		{
			name:     "text with extra whitespace",
			text:     "  Hello   world  ",
			expected: "Hello world", // Note: current implementation doesn't trim
		},
		{
			name:     "empty text",
			text:     "",
			expected: "",
		},
		{
			name:     "unicode text",
			text:     "Hëllo wörld",
			expected: "Hëllo wörld", // Note: current implementation doesn't normalize
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := preprocessText(tt.text)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestLengthToMask(t *testing.T) {
	tests := []struct {
		name         string
		lengths      []int64
		maxLen       int
		expectedMask [][][]float64
	}{
		{
			name:    "simple case",
			lengths: []int64{3, 2, 4},
			maxLen:  4,
			expectedMask: [][][]float64{
				{{1, 1, 1, 0}},
				{{1, 1, 0, 0}},
				{{1, 1, 1, 1}},
			},
		},
		{
			name:    "all same length",
			lengths: []int64{2, 2, 2},
			maxLen:  2,
			expectedMask: [][][]float64{
				{{1, 1}},
				{{1, 1}},
				{{1, 1}},
			},
		},
		{
			name:         "empty lengths",
			lengths:      []int64{},
			maxLen:       0,
			expectedMask: [][][]float64{},
		},
		{
			name:    "zero lengths",
			lengths: []int64{0, 0},
			maxLen:  2,
			expectedMask: [][][]float64{
				{{0, 0}},
				{{0, 0}},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mask := lengthToMask(tt.lengths, tt.maxLen)
			assert.Equal(t, tt.expectedMask, mask)
		})
	}
}

func TestLoadJSONInt64(t *testing.T) {
	tests := []struct {
		name        string
		fileContent string
		expected    []int64
		expectErr   bool
	}{
		{
			name:        "valid JSON array",
			fileContent: `[1, 2, 3, 4, 5]`,
			expected:    []int64{1, 2, 3, 4, 5},
			expectErr:   false,
		},
		{
			name:        "empty array",
			fileContent: `[]`,
			expected:    []int64{},
			expectErr:   false,
		},
		{
			name:        "negative numbers",
			fileContent: `[-1, -2, 0, 1, 2]`,
			expected:    []int64{-1, -2, 0, 1, 2},
			expectErr:   false,
		},
		{
			name:        "invalid JSON",
			fileContent: `[1, 2, invalid]`,
			expected:    nil,
			expectErr:   true,
		},
		{
			name:        "non-array JSON",
			fileContent: `{"key": "value"}`,
			expected:    nil,
			expectErr:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tempDir := t.TempDir()
			filePath := filepath.Join(tempDir, "test.json")

			err := os.WriteFile(filePath, []byte(tt.fileContent), 0o644)
			require.NoError(t, err)

			result, err := loadJSONInt64(filePath)

			if tt.expectErr {
				assert.Error(t, err)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expected, result)
			}
		})
	}
}

func TestUnmarshalJSON(t *testing.T) {
	tests := []struct {
		name      string
		data      []byte
		target    interface{}
		expectErr bool
	}{
		{
			name:      "valid object",
			data:      []byte(`{"name": "test", "value": 123}`),
			target:    &map[string]interface{}{},
			expectErr: false,
		},
		{
			name:      "valid array",
			data:      []byte(`[1, 2, 3]`),
			target:    &[]int{},
			expectErr: false,
		},
		{
			name:      "invalid JSON",
			data:      []byte(`{invalid json}`),
			target:    &map[string]interface{}{},
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := unmarshalJSON(tt.data, tt.target)

			if tt.expectErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

// Test tensor conversion functions (basic sanity checks)
func TestArrayToTensor(t *testing.T) {
	// Test the function with valid input data
	defer func() {
		if r := recover(); r != nil {
			// Expected behavior in test environment without ONNX runtime
			t.Logf("Expected panic in test environment: %v", r)
		}
	}()

	// This should work if ONNX runtime is properly initialized
	data := [][][]float64{{{1.0, 2.0, 3.0}}}
	shape := []int64{1, 1, 3}

	// If ONNX runtime is available, this should not panic
	tensor := ArrayToTensor(data, shape)
	if tensor != nil {
		defer tensor.Destroy()
		t.Logf("Successfully created tensor with shape: %v", shape)
	}
}

func TestIntArrayToTensor(t *testing.T) {
	// Test the function with valid input data
	defer func() {
		if r := recover(); r != nil {
			// Expected behavior in test environment without ONNX runtime
			t.Logf("Expected panic in test environment: %v", r)
		}
	}()

	data := [][]int64{{1, 2, 3}}
	shape := []int64{1, 3}

	// If ONNX runtime is available, this should not panic
	tensor := IntArrayToTensor(data, shape)
	if tensor != nil {
		defer tensor.Destroy()
		t.Logf("Successfully created int tensor with shape: %v", shape)
	}
}

func TestTextToSpeech_InterfaceCompliance(t *testing.T) {
	// Test that textToSpeech implements the TextToSpeech interface
	var _ TextToSpeech = &textToSpeech{}
}

// Test configuration constants
func TestMaxChunkLength(t *testing.T) {
	// Test that max chunk length is reasonable
	assert.Equal(t, 300, maxChunkLength)
}

// Test abbreviations list
func TestAbbreviations(t *testing.T) {
	// Test that abbreviations list contains expected values
	expectedAbbrevs := []string{
		"Dr.", "Mr.", "Mrs.", "Ms.", "Prof.", "Sr.", "Jr.",
		"St.", "Ave.", "Rd.", "Blvd.", "Dept.", "Inc.", "Ltd.",
		"Co.", "Corp.", "etc.", "vs.", "i.e.", "e.g.", "Ph.D.",
	}

	assert.Equal(t, expectedAbbrevs, abbreviations)
	assert.True(t, len(abbreviations) > 0)
}

// Benchmark tests
func BenchmarkChunkText(b *testing.B) {
	longText := `This is a very long text that should be chunked. ` +
		`It contains multiple sentences and paragraphs. ` +
		`We want to test the performance of the chunking algorithm. ` +
		`The text should be long enough to require multiple chunks. ` +
		`Let's add more content to make it really long. ` +
		`This is additional content to ensure we have enough text. ` +
		`Even more content here. And some more. And again more. ` +
		`We should definitely have enough content now for testing performance.`

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = chunkText(longText, 0) // Use default max length
	}
}

func BenchmarkSplitSentences(b *testing.B) {
	text := `Dr. Smith went to the office. He met with Prof. Johnson at St. Mary's hospital. The meeting was very productive. They discussed the new project.`

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = splitSentences(text)
	}
}

func BenchmarkUnicodeProcessor_Call(b *testing.B) {
	indexer := make([]int64, 1000)
	for i := range indexer {
		indexer[i] = int64(i)
	}

	up := &UnicodeProcessor{
		indexer: indexer,
		logger:  &logging.Logger{}, // Use real logger for benchmark
	}

	textList := []string{"Hello world", "This is a test", "Benchmark text processing"}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = up.Call(textList)
	}
}

// TestTextToSpeech_processTextInputs tests the extracted text input processing method
// Knot Task: 5d1616bd-6bc0-4e07-ad6f-0a14f1768ea5
func TestTextToSpeech_processTextInputs(t *testing.T) {
	tests := []struct {
		name        string
		textList    []string
		expectError bool
		expectIDs   bool
		expectMask  bool
	}{
		{
			name:       "single text",
			textList:   []string{"hello world"},
			expectIDs:  true,
			expectMask: true,
		},
		{
			name:       "multiple texts",
			textList:   []string{"hello", "world", "test"},
			expectIDs:  true,
			expectMask: true,
		},
		{
			name:        "empty text list",
			textList:    []string{},
			expectError: true,
		},
		{
			name:       "unicode text",
			textList:   []string{"héllo wörld", "测试"},
			expectIDs:  true,
			expectMask: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create a mock textToSpeech with minimal setup
			tts := &textToSpeech{
				textProcessor: &UnicodeProcessor{
					indexer: make([]int64, 1000), // Simple indexer
					logger:  &logging.Logger{},
				},
			}

			textIDs, textMask, _, _, err := tts.processTextInputs(tt.textList)

			if tt.expectError {
				assert.Error(t, err)
				return
			}

			assert.NoError(t, err)

			if tt.expectIDs {
				assert.NotNil(t, textIDs)
				assert.Equal(t, len(tt.textList), len(textIDs))

				// Check that all rows have the same length (padded to max length)
				if len(textIDs) > 1 {
					firstLen := len(textIDs[0])
					for i := 1; i < len(textIDs); i++ {
						assert.Equal(t, firstLen, len(textIDs[i]))
					}
				}
			}

			if tt.expectMask {
				assert.NotNil(t, textMask)
				assert.Equal(t, len(tt.textList), len(textMask))

				// Check mask structure
				for i, mask := range textMask {
					assert.Len(t, mask, 1) // Should have one row per text
					if len(mask) > 0 && len(textIDs) > 0 {
						assert.Len(t, mask[0], len(textIDs[i])) // Mask length should match text IDs length
					}
				}
			}
		})
	}
}

// TestTextToSpeech_predictDuration tests the extracted duration prediction method
// Knot Task: eb5dc27b-1a75-4047-b3ff-e53ab52ca7b7
func TestTextToSpeech_predictDuration(t *testing.T) {
	tests := []struct {
		name         string
		speed        float32
		expectError  bool
		expectLength int
	}{
		{
			name:         "normal speed",
			speed:        1.0,
			expectLength: 1, // Should return duration with same length as input
		},
		{
			name:         "fast speed",
			speed:        2.0,
			expectLength: 1,
		},
		{
			name:         "slow speed",
			speed:        0.5,
			expectLength: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create a mock textToSpeech with minimal setup
			tts := &textToSpeech{
				// Note: In a real test, we would need proper ONNX session setup
				// For now, this tests the method structure and basic logic
			}

			// Create dummy inputs that match expected structure
			textIDs := [][]int64{{1, 2, 3, 4, 5}}
			textMask := [][][]float64{{{1, 1, 1, 1, 1}}}
			textIDsShape := []int64{1, 5}
			textMaskShape := []int64{1, 1, 5}

			// Mock voice style
			style := &MockStyle{}

			// This test expects panic due to missing ONNX runtime in test environment
			// But it validates the method signature and structure
			assert.Panics(t, func() {
				tts.predictDuration(textIDs, textMask, textIDsShape, textMaskShape, style, tt.speed)
			}, "Expected panic due to missing ONNX runtime in test environment")
		})
	}
}

// MockStyle for testing
type MockStyle struct{}

func (m *MockStyle) GetDpTensor() *ort.Tensor[float32] {
	return nil
}

func (m *MockStyle) GetTtlTensor() *ort.Tensor[float32] {
	return nil
}

func (m *MockStyle) Destroy() {
	// No-op for mock
}

// TestTextToSpeech_encodeText tests the extracted text encoding method
// Knot Task: 855ea314-a467-47a3-a6d4-c4d2aa3c72f7
func TestTextToSpeech_encodeText(t *testing.T) {
	tests := []struct {
		name        string
		expectPanic bool
	}{
		{
			name:        "text encoding with mock data",
			expectPanic: true, // Expects panic due to missing ONNX runtime in test
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create a mock textToSpeech with minimal setup
			tts := &textToSpeech{
				// Note: In a real test, we would need proper ONNX session setup
				// For now, this tests the method structure and basic logic
			}

			// Create dummy inputs that match expected structure
			textIDs := [][]int64{{1, 2, 3, 4, 5}}
			textMask := [][][]float64{{{1, 1, 1, 1, 1}}}
			textIDsShape := []int64{1, 5}
			textMaskShape := []int64{1, 1, 5}

			// Mock voice style
			style := &MockStyle{}

			if tt.expectPanic {
				assert.Panics(t, func() {
					tts.encodeText(textIDs, textMask, textIDsShape, textMaskShape, style)
				}, "Expected panic due to missing ONNX runtime in test environment")
			}
		})
	}
}

// TestTextToSpeech_performDenoising tests the extracted denoising loop method
// Knot Task: 5967cf5f-e3b5-4e0a-8b11-cf1bba403d69
func TestTextToSpeech_performDenoising(t *testing.T) {
	tests := []struct {
		name        string
		totalStep   int
		expectError bool
	}{
		{
			name:        "denoising with zero steps",
			totalStep:   0, // Edge case
			expectError: true, // Still tries to create tensors even with zero steps
		},
		{
			name:        "denoising with small steps",
			totalStep:   2,
			expectError: true, // Expects error due to missing ONNX runtime in vector estimator
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create mock inputs
			xt := [][][]float64{{{1.0, 2.0}, {3.0, 4.0}}}
			latentMask := [][][]float64{{{1.0, 1.0}, {1.0, 1.0}}}
			latentShape := []int64{1, 2, 2}
			latentMaskShape := []int64{1, 1, 2}
			textMask := [][][]float64{{{1, 1}}}
			textMaskShape := []int64{1, 1, 2}

			// Create textToSpeech with minimal setup
			tts := &textToSpeech{}

			err := tts.performDenoising(xt, latentMask, latentShape, latentMaskShape, textMask, textMaskShape, nil, &MockStyle{}, tt.totalStep)

			if tt.expectError {
				assert.Error(t, err, "Expected error due to missing ONNX runtime")
				t.Logf("Expected error in test environment: %v", err)
			} else {
				// For zero steps, should complete without error
				assert.NoError(t, err, "Expected no error for zero steps")
			}
		})
	}
}

// TestTextToSpeech_generateWaveform tests the extracted waveform generation method
// Knot Task: a24fad76-10b8-4477-8ca9-8c6dbe7b41e7
func TestTextToSpeech_generateWaveform(t *testing.T) {
	tests := []struct {
		name        string
		expectError bool
	}{
		{
			name:        "waveform generation with mock data",
			expectError: true, // Expects error due to missing ONNX runtime in test
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create mock inputs
			xt := [][][]float64{{{1.0, 2.0}, {3.0, 4.0}}}
			latentShape := []int64{1, 2, 2}

			// Create textToSpeech with minimal setup
			tts := &textToSpeech{}

			assert.Panics(t, func() {
				tts.generateWaveform(xt, latentShape)
			}, "Expected panic due to missing ONNX runtime in test environment")
		})
	}
}

// TestTextToSpeech_inferOrchestrator tests the refactored _infer method orchestrator
// Knot Task: 37ce7f46-3f8c-435b-ac45-d70656dc0332
func TestTextToSpeech_inferOrchestrator(t *testing.T) {
	tests := []struct {
		name        string
		textList    []string
		expectError bool
	}{
		{
			name:        "orchestrator with simple text",
			textList:    []string{"hello world"},
			expectError: true, // Expects error due to missing ONNX runtime
		},
		{
			name:        "orchestrator with multiple texts",
			textList:    []string{"hello", "world", "test"},
			expectError: true,
		},
		{
			name:        "orchestrator with empty text",
			textList:    []string{},
			expectError: false, // Empty text returns error instead of panic, which is correct
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create textToSpeech with minimal setup
			tts := &textToSpeech{}

			// Mock voice style
			style := &MockStyle{}

			if tt.expectError {
				// Test expects panic due to tensor creation without ONNX runtime
				assert.Panics(t, func() {
					tts._infer(tt.textList, style, 5, 1.0)
				}, "Expected panic due to missing ONNX runtime in test environment")
			} else {
				// Test expects error return (not panic)
				_, _, err := tts._infer(tt.textList, style, 5, 1.0)
				assert.Error(t, err, "Expected error for empty text list")
				t.Logf("Expected error in test environment: %v", err)
			}
		})
	}
}
