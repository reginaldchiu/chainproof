package filehash

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
)

type errorReader struct {
	err error
}

func (r *errorReader) Read([]byte) (int, error) {
	return 0, r.err
}

func TestCalculateReaderContextInvalidArguments(t *testing.T) {
	t.Run("nil context", func(t *testing.T) {
		_, err := CalculateReaderContext(
			nil,
			strings.NewReader("hello"),
		)

		if !errors.Is(err, ErrInvalidArgument) {
			t.Fatalf("expected ErrInvalidArgument, got %v", err)
		}
	})

	t.Run("nil reader", func(t *testing.T) {
		_, err := CalculateReaderContext(
			context.Background(),
			nil,
		)

		if !errors.Is(err, ErrInvalidArgument) {
			t.Fatalf("expected ErrInvalidArgument, got %v", err)
		}
	})
}

func TestCalculateReaderContextReadFailure(t *testing.T) {
	readErr := errors.New("simulated disk failure")

	_, err := CalculateReaderContext(
		context.Background(),
		&errorReader{err: readErr},
	)

	if err == nil {
		t.Fatal("expected an error")
	}

	if !errors.Is(err, ErrReadFailed) {
		t.Errorf("expected ErrReadFailed, got %v", err)
	}

	if !errors.Is(err, readErr) {
		t.Errorf("expected original read error to be preserved, got %v", err)
	}
}

func TestCalculateReaderContextCancellationIsNotReadFailure(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := CalculateReaderContext(
		ctx,
		strings.NewReader("hello"),
	)

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}

	if errors.Is(err, ErrReadFailed) {
		t.Error("context cancellation should not be classified as ErrReadFailed")
	}
}

func TestCalculateOpenFailure(t *testing.T) {
	path := t.TempDir() + "/missing.txt"

	_, err := Calculate(path)

	if err == nil {
		t.Fatal("expected an error")
	}

	if !errors.Is(err, ErrOpenFailed) {
		t.Errorf("expected ErrOpenFailed, got %v", err)
	}

	if !errors.Is(err, os.ErrNotExist) {
		t.Errorf("expected os.ErrNotExist, got %v", err)
	}
}

func TestCalculateOpenFailureAsPathError(t *testing.T) {
	path := t.TempDir() + "/missing.txt"

	_, err := Calculate(path)

	var pathErr *os.PathError
	if !errors.As(err, &pathErr) {
		t.Fatalf("expected *os.PathError in error chain, got %T: %v", err, err)
	}

	if pathErr.Op != "open" {
		t.Errorf("expected operation 'open', got %q", pathErr.Op)
	}
}

func TestCalculateReaderContextReaderReturnsContextCanceled(t *testing.T) {
	_, err := CalculateReaderContext(
		context.Background(),
		&errorReader{
			err: context.Canceled,
		},
	)

	if err == nil {
		t.Fatal("expected an error")
	}

	if !errors.Is(err, ErrReadFailed) {
		t.Errorf("expected ErrReadFailed, got %v", err)
	}

	if !errors.Is(err, context.Canceled) {
		t.Errorf("expected original context.Canceled to be preserved, got %v", err)
	}
}
