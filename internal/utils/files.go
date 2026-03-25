package utils

import (
	"bytes"
	"os"
)

// IsBinaryFile checks if a file is binary by reading the first 512 bytes
func IsBinaryFile(path string) bool {
	file, err := os.Open(path)
	if err != nil {
		return false
	}
	defer file.Close()

	// Read first 512 bytes
	buffer := make([]byte, 512)
	n, err := file.Read(buffer)
	if err != nil {
		return false
	}

	// Check for null bytes (common in binary files)
	if bytes.Contains(buffer[:n], []byte{0}) {
		return true
	}

	// Check for high ratio of non-printable characters
	nonPrintable := 0
	for i := 0; i < n; i++ {
		b := buffer[i]
		// Count characters outside printable ASCII range
		if b < 0x20 && b != '\n' && b != '\r' && b != '\t' {
			nonPrintable++
		}
		if b > 0x7E {
			nonPrintable++
		}
	}

	// If more than 30% non-printable, consider it binary
	return float64(nonPrintable)/float64(n) > 0.3
}
