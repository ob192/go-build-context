package converter

import (
	"fmt"
	"path/filepath"
	"strings"
)

// ConvertFile automatically detects file type and converts it
func ConvertFile(inputPath string) (string, error) {
	ext := strings.ToLower(filepath.Ext(inputPath))

	switch ext {
	case ".docx":
		return ConvertDOCX(inputPath)
	case ".pptx":
		return ConvertPPTX(inputPath)
	case ".xlsx":
		return ConvertXLSX(inputPath)
	default:
		return "", fmt.Errorf("unsupported file format: %s", ext)
	}
}

// IsOfficeFile checks if the file is a supported Office format
func IsOfficeFile(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	return ext == ".docx" || ext == ".pptx" || ext == ".xlsx"
}
