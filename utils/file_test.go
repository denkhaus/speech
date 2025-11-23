package utils

import (
	"os"
	"path/filepath"
	"testing"
)

func TestValidateFile(t *testing.T) {
	// Create temporary directory for tests
	tempDir := t.TempDir()

	// Create test files
	txtFile := filepath.Join(tempDir, "test.txt")
	mdFile := filepath.Join(tempDir, "test.md")
	unsupportedFile := filepath.Join(tempDir, "test.pdf")
	directory := filepath.Join(tempDir, "subdir")

	// Write test content
	if err := os.WriteFile(txtFile, []byte("test content"), 0644); err != nil {
		t.Fatalf("Failed to create test txt file: %v", err)
	}
	if err := os.WriteFile(mdFile, []byte("# Test Markdown"), 0644); err != nil {
		t.Fatalf("Failed to create test md file: %v", err)
	}
	if err := os.WriteFile(unsupportedFile, []byte("test content"), 0644); err != nil {
		t.Fatalf("Failed to create test unsupported file: %v", err)
	}
	if err := os.Mkdir(directory, 0755); err != nil {
		t.Fatalf("Failed to create test directory: %v", err)
	}

	tests := []struct {
		name        string
		filePath    string
		expectError bool
		errorMsg    string
		expectedExt string
	}{
		{
			name:        "valid txt file",
			filePath:    txtFile,
			expectError: false,
			expectedExt: ".txt",
		},
		{
			name:        "valid md file",
			filePath:    mdFile,
			expectError: false,
			expectedExt: ".md",
		},
		{
			name:        "empty path",
			filePath:    "",
			expectError: true,
			errorMsg:    "file path cannot be empty",
		},
		{
			name:        "non-existent file",
			filePath:    filepath.Join(tempDir, "nonexistent.txt"),
			expectError: true,
			errorMsg:    "file does not exist",
		},
		{
			name:        "unsupported file format",
			filePath:    unsupportedFile,
			expectError: true,
			errorMsg:    "unsupported file format",
		},
		{
			name:        "directory instead of file",
			filePath:    directory,
			expectError: true,
			errorMsg:    "path is a directory, not a file",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fileInfo, err := ValidateFile(tt.filePath)

			if tt.expectError {
				if err == nil {
					t.Errorf("Expected error but got none")
					return
				}
				if tt.errorMsg != "" && !contains(err.Error(), tt.errorMsg) {
					t.Errorf("Expected error containing '%s', got '%s'", tt.errorMsg, err.Error())
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error: %v", err)
					return
				}
				if fileInfo == nil {
					t.Errorf("Expected FileInfo but got nil")
					return
				}
				if fileInfo.Extension != tt.expectedExt {
					t.Errorf("Expected extension '%s', got '%s'", tt.expectedExt, fileInfo.Extension)
				}
				if !fileInfo.Exists {
					t.Error("Expected Exists to be true")
				}
			}
		})
	}
}

func TestReadTextFile(t *testing.T) {
	tempDir := t.TempDir()

	// Create test file with known content
	testContent := "Hello, World!\nThis is a test file."
	testFile := filepath.Join(tempDir, "test.txt")

	if err := os.WriteFile(testFile, []byte(testContent), 0644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	tests := []struct {
		name         string
		filePath     string
		expectError  bool
		expectedText string
	}{
		{
			name:         "read existing file",
			filePath:     testFile,
			expectError:  false,
			expectedText: testContent,
		},
		{
			name:        "read non-existent file",
			filePath:    filepath.Join(tempDir, "nonexistent.txt"),
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			content, err := ReadTextFile(tt.filePath)

			if tt.expectError {
				if err == nil {
					t.Error("Expected error but got none")
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error: %v", err)
					return
				}
				if content != tt.expectedText {
					t.Errorf("Expected content '%s', got '%s'", tt.expectedText, content)
				}
			}
		})
	}
}

func TestGetSupportedExtensions(t *testing.T) {
	extensions := GetSupportedExtensions()

	if len(extensions) != 2 {
		t.Errorf("Expected 2 extensions, got %d", len(extensions))
	}

	txtFound := false
	mdFound := false
	for _, ext := range extensions {
		if ext == ".txt" {
			txtFound = true
		}
		if ext == ".md" {
			mdFound = true
		}
	}

	if !txtFound {
		t.Error("Expected .txt extension to be supported")
	}
	if !mdFound {
		t.Error("Expected .md extension to be supported")
	}
}

// Helper function to check if string contains substring
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(substr) == 0 ||
		(len(s) > len(substr) && indexOf(s, substr) >= 0))
}

func indexOf(s, substr string) int {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}
