package utils

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// SupportedFileExtensions defines the allowed file extensions for text input
var SupportedFileExtensions = map[string]bool{
	".txt": true,
	".md":  true,
}

// FileInfo represents information about a text file
type FileInfo struct {
	Path      string
	Extension string
	Size      int64
	Exists    bool
}

// ValidateFile checks if a file is valid for text processing
// Returns FileInfo and an error if the file is not valid
func ValidateFile(filePath string) (*FileInfo, error) {
	if filePath == "" {
		return nil, fmt.Errorf("file path cannot be empty")
	}

	// Clean the path to prevent directory traversal
	cleanPath := filepath.Clean(filePath)
	if cleanPath != filePath {
		return nil, fmt.Errorf("invalid file path: %s", filePath)
	}

	// Check if file exists
	fileInfo, err := os.Stat(filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("file does not exist: %s", filePath)
		}
		return nil, fmt.Errorf("failed to access file: %s", filePath)
	}

	// Check if it's a directory
	if fileInfo.IsDir() {
		return nil, fmt.Errorf("path is a directory, not a file: %s", filePath)
	}

	// Check file extension
	ext := strings.ToLower(filepath.Ext(filePath))
	if !SupportedFileExtensions[ext] {
		return nil, fmt.Errorf("unsupported file format: %s (supported formats: .txt, .md)", ext)
	}

	return &FileInfo{
		Path:      filePath,
		Extension: ext,
		Size:      fileInfo.Size(),
		Exists:    true,
	}, nil
}

// ReadTextFile reads the content of a text file
// Returns the file content as a string
func ReadTextFile(filePath string) (string, error) {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return "", fmt.Errorf("failed to read file: %w", err)
	}

	// Convert bytes to string
	return string(content), nil
}

// GetSupportedExtensions returns a list of supported file extensions
func GetSupportedExtensions() []string {
	extensions := make([]string, 0, len(SupportedFileExtensions))
	for ext := range SupportedFileExtensions {
		extensions = append(extensions, ext)
	}
	return extensions
}

// Knot Task: deed43ef-5d42-40b0-8d8a-83a2eac60b4c | Brain Memory: 3d6472be-e34e-49dd-a6bb-e87cd36217e1
