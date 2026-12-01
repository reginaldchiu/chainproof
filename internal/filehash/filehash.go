// Package filehash
package filehash

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
)

// CalculateReader calculates the SHA-256 fingerprint of data
// read from the provided io.Reader
func CalculateReader(reader io.Reader) (string, error) {
	if reader == nil {
		return "", fmt.Errorf("calculate SHA-256: reader is nil")
	}

	hasher := sha256.New()

	if _, err := io.Copy(hasher, reader); err != nil {
		return "", fmt.Errorf("calculate SHA-256: %w", err)
	}

	return hex.EncodeToString(hasher.Sum(nil)), nil
}

// Calculate calculate the SHA-256 fingerprint of a file.
func Calculate(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", fmt.Errorf("open file %q: %w", path, err)
	}
	defer file.Close()

	hash, err := CalculateReader(file)
	if err != nil {
		return "", fmt.Errorf("calculate fingerprint for file %q: %w", path, err)
	}

	return hash, nil
}
