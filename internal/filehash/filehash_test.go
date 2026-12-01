package filehash

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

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

			if len(got) != 64 {
				t.Errorf("hash length = %d, want 64", len(got))
			}

			if got != strings.ToLower(got) {
				t.Errorf("hash should be lowercase, got %q", got)
			}
		})
	}
}
