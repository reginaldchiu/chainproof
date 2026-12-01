package filehash

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"
	"time"
)

type cancelAfterReadReader struct {
	data   []byte
	cancel context.CancelFunc
	done   bool
}

func (r *cancelAfterReadReader) Read(p []byte) (int, error) {
	if r.done {
		return 0, io.EOF
	}

	r.done = true
	n := copy(p, r.data)
	r.cancel()

	return n, nil
}

type trackingReader struct {
	reader io.Reader
	reads  int
}

func (r *trackingReader) Read(p []byte) (int, error) {
	r.reads++
	return r.reader.Read(p)
}

func TestCalculateReaderContext(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "normal content",
			input:    "hello world",
			expected: "b94d27b9934d3e08a52e52d7da7dabfac484efe37a5380ee9088f7ace2efcde9",
		},
		{
			name:     "empty content",
			input:    "",
			expected: "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()

			got, err := CalculateReaderContext(
				ctx,
				strings.NewReader(tt.input),
			)
			if err != nil {
				t.Fatalf("CalculateReaderContext() error = %v", err)
			}

			if got != tt.expected {
				t.Errorf(
					"CalculateReaderContext() = %q, want %q",
					got,
					tt.expected,
				)
			}
		})
	}
}

func TestCalculateReaderContextCanceledBeforeRead(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	reader := &trackingReader{
		reader: strings.NewReader("hello world"),
	}

	got, err := CalculateReaderContext(ctx, reader)

	if got != "" {
		t.Errorf("expected empty hash, got %q", got)
	}

	if !errors.Is(err, context.Canceled) {
		t.Errorf("expected context.Canceled, got %v", err)
	}

	if reader.reads != 0 {
		t.Errorf("expected no reads, got %d", reader.reads)
	}
}

func TestCalculateReaderContextCanceledDuringRead(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	reader := &cancelAfterReadReader{
		data:   []byte("partial content"),
		cancel: cancel,
	}

	got, err := CalculateReaderContext(ctx, reader)

	if got != "" {
		t.Errorf("expected empty hash, got %q", got)
	}

	if !errors.Is(err, context.Canceled) {
		t.Errorf("expected context.Canceled, got %v", err)
	}

	if errors.Is(err, ErrReadFailed) {
		t.Error("context cancellation should not be classified as ErrReadFailed")
	}
}

func TestCalculateReaderContextDeadlineExceeded(t *testing.T) {
	ctx, cancel := context.WithDeadline(
		context.Background(),
		time.Now().Add(-time.Second),
	)
	defer cancel()

	reader := &trackingReader{
		reader: strings.NewReader("hello world"),
	}

	got, err := CalculateReaderContext(ctx, reader)

	if got != "" {
		t.Errorf("expected empty hash, got %q", got)
	}

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("expected context.DeadlineExceeded, got %v", err)
	}

	if reader.reads != 0 {
		t.Errorf("expected no reads, got %d", reader.reads)
	}
}

func TestCalculateReaderContextNilContext(t *testing.T) {
	got, err := CalculateReaderContext(
		nil,
		strings.NewReader("hello world"),
	)

	if got != "" {
		t.Errorf("expected empty hash, got %q", got)
	}

	if err == nil {
		t.Fatal("expected an error for nil context")
	}

	if !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf("expected ErrInvalidArgument, got %v", err)
	}
}

func TestCalculateReaderContextNilReader(t *testing.T) {
	got, err := CalculateReaderContext(
		context.Background(),
		nil,
	)

	if got != "" {
		t.Errorf("expected empty hash, got %q", got)
	}

	if err == nil {
		t.Fatal("expected an error for nil reader")
	}

	if !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf("expected ErrInvalidArgument, got %v", err)
	}
}
