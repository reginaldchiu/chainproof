package filehash

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// failingReader always returns an error.
type failingReader struct{}

func (r *failingReader) Read(p []byte) (int, error) {
	return 0, errors.New("simulated read failure")
}

// chunkReader limits the number of bytes returned by each Read call.
type chunkReader struct {
	reader   io.Reader
	maxChunk int
}

func (r *chunkReader) Read(p []byte) (int, error) {
	if len(p) > r.maxChunk {
		p = p[:r.maxChunk]
	}

	return r.reader.Read(p)
}

// dataAndEORReader returns data and io.EOF in the same Read call.
type dataAndEORReader struct {
	data []byte
	done bool
}

func (r *dataAndEORReader) Read(p []byte) (int, error) {
	if r.done {
		return 0, io.EOF
	}

	r.done = true

	n := copy(p, r.data)

	return n, io.EOF
}

// dataAndErrorReader returns data and an error in the same Read call.
type dataAndErrorReader struct {
	data []byte
	err  error
	done bool
}

func (r *dataAndErrorReader) Read(p []byte) (int, error) {
	if r.done {
		return 0, r.err
	}

	r.done = true

	n := copy(p, r.data)

	return n, r.err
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

func TestCalculateReaderSmallChunks(t *testing.T) {
	input := "ChainProof streaming reader test"

	reader := &chunkReader{
		reader:   strings.NewReader(input),
		maxChunk: 3,
	}

	got, err := CalculateReader(reader)
	if err != nil {
		t.Fatalf("CalculateReader() error = %v", err)
	}

	const want = "42733ff35167838911702ccd4d9fee6da54288790d5c65ca171e95111e9f7f42"

	if got != want {
		t.Errorf("CalculateReader() = %q, want  %q", got, want)
	}
}

func TestCalculateReaderDataAndEOF(t *testing.T) {
	reader := &dataAndEORReader{
		data: []byte("hello world"),
	}

	got, err := CalculateReader(reader)
	if err != nil {
		t.Fatalf("CalculateReader() error = %v", err)
	}

	const want = "b94d27b9934d3e08a52e52d7da7dabfac484efe37a5380ee9088f7ace2efcde9"

	if got != want {
		t.Errorf("CalculateReader() = %q, want %q", got, want)
	}
}

func TestCalculateReaderEmptyDataAndEOF(t *testing.T) {
	reader := &dataAndEORReader{
		data: []byte{},
	}

	got, err := CalculateReader(reader)
	if err != nil {
		t.Fatalf("CalculateReader() error = %v", err)
	}

	const want = "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"

	if got != want {
		t.Errorf("CalculateReader() = %q, want %q", got, want)
	}
}

func TestCalculateReaderDataAndError(t *testing.T) {
	expectedErr := errors.New("simulated read failure")

	reader := &dataAndErrorReader{
		data: []byte("partial content"),
		err:  expectedErr,
	}

	_, err := CalculateReader(reader)

	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if !errors.Is(err, expectedErr) {
		t.Errorf("expected wrapped error %v, got %v", expectedErr, err)
	}
}

func TestCalcuateReaderLargeFile(t *testing.T) {
	pattern := []byte("ChainProof-large-file-test\n")

	const size = 1024 * 1024

	content := bytes.Repeat(pattern, size/len(pattern))
	content = append(content, pattern[:size%len(pattern)]...)

	if len(content) != size {
		t.Fatalf("content size = %d, want %d", len(content), size)
	}

	reader := bytes.NewReader(content)

	got, err := CalculateReader(reader)
	if err != nil {
		t.Fatalf("CalculateReader() error = %v", err)
	}

	const want = "181ff314913bcc1d4335a76057e33265d3060d94517d5ed693dad5f89b6131d4"

	if got != want {
		t.Errorf("CalculateReader() = %q, want %q", got, want)
	}
}

func TestCalcuateReaderConcurrent(t *testing.T) {
	const (
		input   = "ChainProof concurrent fingerprint test"
		workers = 10
	)

	const want = "2088edc05f7e95241ba458751f1cf9b8ec12eb1ad2eaa2e8ffa210415f04c0c4"

	var wg sync.WaitGroup

	errs := make(chan error, workers)

	for i := 0; i < workers; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			reader := strings.NewReader(input)

			got, err := CalculateReader(reader)
			if err != nil {
				errs <- err
				return
			}

			if got != want {
				errs <- errors.New("unexpected hash result: " + got)
			}
		}()
	}

	wg.Wait()
	close(errs)

	for err := range errs {
		t.Error(err)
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
