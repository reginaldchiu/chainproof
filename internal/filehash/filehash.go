// Package filehash
package filehash

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
)

// contextReader checks the context before each read operation.
type contextReader struct {
	ctx    context.Context
	reader io.Reader
}

func (r *contextReader) Read(p []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}

	return r.reader.Read(p)
}

// CalculateReaderContext calculates the SHA-256 fingerprint of data
// read from the provided io.Reader
func CalculateReaderContext(
	ctx context.Context,
	reader io.Reader,
) (string, error) {
	if ctx == nil {
		return "", fmt.Errorf("calculate SHA-256: context is nul")
	}

	if reader == nil {
		return "", fmt.Errorf("calculate SHA-256: reader is nil")
	}

	if err := ctx.Err(); err != nil {
		return "", fmt.Errorf("calculate SHA-256: %w", err)
	}

	hasher := sha256.New()

	contextReader := &contextReader{
		ctx:    ctx,
		reader: reader,
	}

	if _, err := io.Copy(hasher, contextReader); err != nil {
		return "", fmt.Errorf("calculate SHA-256: %w", err)
	}

	if err := ctx.Err(); err != nil {
		return "", fmt.Errorf("calcuate SHA-256: %w", err)
	}

	return hex.EncodeToString(hasher.Sum(nil)), nil
}

// CalculateReader calculates the SHA-256 fingerprint of data
// read from the provided io.Reader
func CalculateReader(reader io.Reader) (string, error) {
	return CalculateReaderContext(context.Background(), reader)
}

// Calculate calculates the SHA-256 fingerprint of a local file.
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
