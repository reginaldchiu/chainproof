package filehash

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type failingReader struct{}

func (r *failingReader) Read(p []byte) (int, error) {
	return 0, errors.New("simulated read failure")
}

func TestCalculateReader(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		wantHash string
	}{
		{
			name:     "normal content",
			input:    "hello world",
			wantHash: "b94d27b9934d3e08a52e52d7da7dabfac484efe37a5380ee9088f7ace2efcde9",
		},
		{
			name:     "empty content",
			input:    "",
			wantHash: "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855",
		},
		{
			name:     "unicode content",
			input:    "ChainProof 区块链文件存证",
			wantHash: "de55325146f00e1656527db860d813ae1c9d5f827e7ac381868b30661639e6bc",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reader := strings.NewReader(tt.input)

			got, err := CalculateReader(reader)
			if err != nil {
				t.Fatalf("CalculateReader() error = %v", err)
			}

			if got != tt.wantHash {
				t.Errorf("CalculateReader() = %q, want %q", got, tt.wantHash)
			}

			if len(got) != 64 {
				t.Errorf("hash length = %d, want 64", len(got))
			}

			if got != strings.ToLower(got) {
				t.Errorf("hash should be lowercase, got %q", got)
			}
		})
	}
}

func TestCalculateReaderBytesReader(t *testing.T) {
	reader := bytes.NewReader([]byte("ChainProof"))

	got, err := CalculateReader(reader)
	if err != nil {
		t.Fatalf("CalculateReader() error = %v", err)
	}

	const want = "be944409d99808fb959a5c426d86523c8bb988e4bfa211ff72cddeb9693da843"

	if got != want {
		t.Errorf("CalculateReader() = %q, want %q", got, want)
	}
}

func TestCalculateReaderReadError(t *testing.T) {
	reader := &failingReader{}

	_, err := CalculateReader(reader)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestCalculateReaderNil(t *testing.T) {
	_, err := CalculateReader(nil)
	if err == nil {
		t.Fatal("expected error for nil reader, got nil")
	}
}

func TestCalculate(t *testing.T) {
	tests := []struct {
		name       string
		content    []byte
		createFile bool
		wantHash   string
		wantErr    bool
	}{
		{
			name:       "normal file",
			content:    []byte("hello world"),
			createFile: true,
			wantHash:   "b94d27b9934d3e08a52e52d7da7dabfac484efe37a5380ee9088f7ace2efcde9",
		},
		{
			name:       "empty file",
			content:    []byte{},
			createFile: true,
			wantHash:   "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855",
		},
		{
			name:    "file does not exist",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "test.txt")

			if tt.createFile {
				err := os.WriteFile(path, tt.content, 0o600)
				if err != nil {
					t.Fatalf("failed to create test file: %v", err)
				}
			}

			got, err := Calculate(path)

			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if got != tt.wantHash {
				t.Errorf("Calculate() = %q, want %q", got, tt.wantHash)
			}
		})
	}
}

func TestCalculateDirectory(t *testing.T) {
	dir := t.TempDir()

	_, err := Calculate(dir)
	if err == nil {
		t.Fatal("expected error when calculating hash of a directory")
	}
}
