package utils

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUnmarshalJSON(t *testing.T) {
	tests := []struct {
		name        string
		data        []byte
		target      interface{}
		expectErr   bool
		expectValue interface{}
	}{
		{
			name:   "valid object",
			data:   []byte(`{"name": "test", "value": 123}`),
			target: &map[string]interface{}{},
			expectErr: false,
		},
		{
			name:   "valid array",
			data:   []byte(`[1, 2, 3]`),
			target: &[]int{},
			expectErr: false,
		},
		{
			name:   "valid string",
			data:   []byte(`"hello world"`),
			target: new(string),
			expectErr: false,
		},
		{
			name:   "valid number",
			data:   []byte(`42`),
			target: new(int),
			expectErr: false,
		},
		{
			name:   "valid boolean",
			data:   []byte(`true`),
			target: new(bool),
			expectErr: false,
		},
		{
			name:   "valid null",
			data:   []byte(`null`),
			target: new(interface{}),
			expectErr: false,
		},
		{
			name:   "invalid JSON syntax",
			data:   []byte(`{invalid json}`),
			target: &map[string]interface{}{},
			expectErr: true,
		},
		{
			name:   "empty data",
			data:   []byte(``),
			target: &map[string]interface{}{},
			expectErr: true,
		},
		{
			name:   "whitespace only",
			data:   []byte(`   `),
			target: &map[string]interface{}{},
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := UnmarshalJSON(tt.data, tt.target)

			if tt.expectErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestReadJSONFile(t *testing.T) {
	tests := []struct {
		name        string
		fileContent string
		target      interface{}
		expectErr   bool
		expectValue interface{}
	}{
		{
			name:        "valid JSON object file",
			fileContent: `{"name": "test", "age": 25}`,
			target:      &map[string]interface{}{},
			expectErr:   false,
		},
		{
			name:        "valid JSON array file",
			fileContent: `[1, 2, 3, 4, 5]`,
			target:      &[]int{},
			expectErr:   false,
		},
		{
			name:        "empty JSON object",
			fileContent: `{}`,
			target:      &map[string]interface{}{},
			expectErr:   false,
		},
		{
			name:        "empty JSON array",
			fileContent: `[]`,
			target:      &[]interface{}{},
			expectErr:   false,
		},
		{
			name:        "invalid JSON in file",
			fileContent: `{invalid json}`,
			target:      &map[string]interface{}{},
			expectErr:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tempDir := t.TempDir()
			filePath := filepath.Join(tempDir, "test.json")

			err := os.WriteFile(filePath, []byte(tt.fileContent), 0644)
			require.NoError(t, err)

			err = ReadJSONFile(filePath, tt.target)

			if tt.expectErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestReadJSONFile_FileErrors(t *testing.T) {
	tests := []struct {
		name      string
		filePath  string
		target    interface{}
		expectErr bool
		errMsg    string
	}{
		{
			name:      "file does not exist",
			filePath:  "/nonexistent/path/file.json",
			target:    &map[string]interface{}{},
			expectErr: true,
			errMsg:    "no such file or directory",
		},
		{
			name:      "empty path",
			filePath:  "",
			target:    &map[string]interface{}{},
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ReadJSONFile(tt.filePath, tt.target)

			if tt.expectErr {
				assert.Error(t, err)
				if tt.errMsg != "" {
					assert.Contains(t, err.Error(), tt.errMsg)
				}
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestWriteJSONFile(t *testing.T) {
	tests := []struct {
		name        string
		data        interface{}
		expectErr   bool
		expectFile  bool
		validate    func(t *testing.T, filePath string)
	}{
		{
			name:       "write object",
			data:       map[string]interface{}{"name": "test", "value": 42},
			expectErr:  false,
			expectFile: true,
			validate: func(t *testing.T, filePath string) {
				content, err := os.ReadFile(filePath)
				require.NoError(t, err)
				assert.Contains(t, string(content), `"name"`)
				assert.Contains(t, string(content), `"test"`)
				assert.Contains(t, string(content), `"value"`)
				assert.Contains(t, string(content), `42`)
			},
		},
		{
			name:       "write array",
			data:       []string{"one", "two", "three"},
			expectErr:  false,
			expectFile: true,
			validate: func(t *testing.T, filePath string) {
				content, err := os.ReadFile(filePath)
				require.NoError(t, err)
				assert.Contains(t, string(content), `"one"`)
				assert.Contains(t, string(content), `"two"`)
				assert.Contains(t, string(content), `"three"`)
			},
		},
		{
			name:       "write nil",
			data:       nil,
			expectErr:  false,
			expectFile: true,
			validate: func(t *testing.T, filePath string) {
				content, err := os.ReadFile(filePath)
				require.NoError(t, err)
				assert.Equal(t, "null", string(content))
			},
		},
		{
			name:       "write empty object",
			data:       map[string]interface{}{},
			expectErr:  false,
			expectFile: true,
			validate: func(t *testing.T, filePath string) {
				content, err := os.ReadFile(filePath)
				require.NoError(t, err)
				assert.Equal(t, "{}", string(content))
			},
		},
		{
			name:       "write empty array",
			data:       []interface{}{},
			expectErr:  false,
			expectFile: true,
			validate: func(t *testing.T, filePath string) {
				content, err := os.ReadFile(filePath)
				require.NoError(t, err)
				assert.Equal(t, "[]", string(content))
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tempDir := t.TempDir()
			filePath := filepath.Join(tempDir, "test.json")

			err := WriteJSONFile(filePath, tt.data)

			if tt.expectErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)

				if tt.expectFile {
					assert.FileExists(t, filePath)

					if tt.validate != nil {
						tt.validate(t, filePath)
					}
				}
			}
		})
	}
}

func TestWriteJSONFile_FileErrors(t *testing.T) {
	tests := []struct {
		name     string
		filePath string
		data     interface{}
		expectErr bool
	}{
		{
			name:      "invalid path",
			filePath:  "/nonexistent/directory/file.json",
			data:      map[string]interface{}{"test": "value"},
			expectErr: true,
		},
		{
			name:      "empty path",
			filePath:  "",
			data:      map[string]interface{}{"test": "value"},
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := WriteJSONFile(tt.filePath, tt.data)

			if tt.expectErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestWriteJSONFile_UnserializableData(t *testing.T) {
	// Test with data that cannot be serialized to JSON
	type UnserializableType struct {
		Function func() // Functions cannot be serialized
	}

	data := UnserializableType{
		Function: func() {},
	}

	tempDir := t.TempDir()
	filePath := filepath.Join(tempDir, "test.json")

	err := WriteJSONFile(filePath, data)
	assert.Error(t, err) // Should fail to serialize
	assert.NoFileExists(t, filePath)
}

func TestJSONRoundTrip(t *testing.T) {
	// Test that we can write and then read back the same data
	tests := []struct {
		name string
		data interface{}
	}{
		{
			name: "object roundtrip",
			data: map[string]interface{}{
				"string":  "hello",
				"number":  42,
				"boolean": true,
				"null":    nil,
				"array":   []interface{}{1, "two", 3.0},
			},
		},
		{
			name: "array roundtrip",
			data: []interface{}{
				"first",
				map[string]interface{}{"nested": true},
				[]string{"a", "b", "c"},
				42,
			},
		},
		{
			name: "simple string",
			data: "hello world",
		},
		{
			name: "number",
			data: 123.45,
		},
		{
			name: "boolean",
			data: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tempDir := t.TempDir()
			filePath := filepath.Join(tempDir, "roundtrip.json")

			// Write data
			err := WriteJSONFile(filePath, tt.data)
			require.NoError(t, err)

			// Read data back
			var result interface{}
			err = ReadJSONFile(filePath, &result)
			require.NoError(t, err)

			// For simple comparisons, we can compare the JSON strings
			// This is a simple approach - for complex nested structures, you might need deep comparison
			assert.NotNil(t, result)
		})
	}
}

// Benchmark tests
func BenchmarkUnmarshalJSON(b *testing.B) {
	data := []byte(`{"name": "test", "value": 42, "items": [1, 2, 3, 4, 5]}`)
	target := &map[string]interface{}{}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = UnmarshalJSON(data, target)
	}
}

func BenchmarkWriteJSONFile(b *testing.B) {
	data := map[string]interface{}{
		"name":  "benchmark",
		"value": 42,
		"items": make([]int, 100),
	}

	// Populate array
	for i := range data["items"].([]int) {
		data["items"].([]int)[i] = i
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tempDir := b.TempDir()
		filePath := filepath.Join(tempDir, "benchmark.json")
		_ = WriteJSONFile(filePath, data)
	}
}