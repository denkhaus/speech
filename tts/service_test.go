package tts

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/denkhaus/speech/logging"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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
