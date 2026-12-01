// Package filehash
package filehash

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
)

// Calculate calculate the SHA-256 fingerprint of a file.
func Calculate(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", fmt.Errorf("open file %q: %w", path, err)
	}
	defer file.Close()

	hasher := sha256.New()

	if _, err := io.Copy(hasher, file); err != nil {
		return "", fmt.Errorf("calculate SHA-256 for file %q: %w", path, err)
	}

	hash := hasher.Sum(nil)

	return hex.EncodeToString(hash), nil
}
