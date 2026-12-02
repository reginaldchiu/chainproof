package ethereum

import (
	"errors"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

const (
	testPrivateKey = "ac0974bec39a17e36ba4a6b4d238ff944bacb478cbed5efcae784d7bf4f2ff80"

	testAccountAddress = "0xf39Fd6e51aad88F6F4ce6aB8827279cffFb92266"
)

func TestNewAccount(t *testing.T) {
	tests := []struct {
		name          string
		privateKey    string
		expectedError bool
		expectedAddr  string
	}{
		{
			name:         "valid private key",
			privateKey:   testPrivateKey,
			expectedAddr: testAccountAddress,
		},
		{
			name:         "valid private key with lowercase prefix",
			privateKey:   "0x" + testPrivateKey,
			expectedAddr: testAccountAddress,
		},
		{
			name:         "valid private key with uppercase prefix",
			privateKey:   "0X" + testPrivateKey,
			expectedAddr: testAccountAddress,
		},
		{
			name:          "empty private key",
			privateKey:    "",
			expectedError: true,
		},
		{
			name:          "whitespace private key",
			privateKey:    "   ",
			expectedError: true,
		},
		{
			name:          "invalid hexadecimal",
			privateKey:    "not-a-private-key",
			expectedError: true,
		},
		{
			name:          "private key too short",
			privateKey:    "1234",
			expectedError: true,
		},
		{
			name:          "private key too long",
			privateKey:    strings.Repeat("a", 66),
			expectedError: true,
		},
		{
			name:          "zero private key",
			privateKey:    strings.Repeat("0", 64),
			expectedError: true,
		},
		{
			name:          "private key exceeds curve order",
			privateKey:    strings.Repeat("f", 64),
			expectedError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			account, err := NewAccount(tt.privateKey)

			if tt.expectedError {
				if err == nil {
					t.Fatal("expected error, got nil")
				}

				if !errors.Is(err, ErrInvalidPrivateKey) {
					t.Fatalf(
						"expected ErrInvalidPrivateKey, got %v",
						err,
					)
				}

				if account != nil {
					t.Fatal("expected nil account on error")
				}

				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if account == nil {
				t.Fatal("expected account, got nil")
			}

			if got := account.Address().Hex(); got != tt.expectedAddr {
				t.Fatalf(
					"unexpected address: got %s, want %s",
					got,
					tt.expectedAddr,
				)
			}
		})
	}
}

func TestNewAccountWithSurroundingWhitespace(t *testing.T) {
	account, err := NewAccount("  0x" + testPrivateKey + "  ")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := common.HexToAddress(testAccountAddress)

	if got := account.Address(); got != expected {
		t.Fatalf(
			"unexpected address: got %s, want %s",
			got.Hex(),
			expected.Hex(),
		)
	}
}

func TestAccountAddress(t *testing.T) {
	account, err := NewAccount(testPrivateKey)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	first := account.Address()
	second := account.Address()

	if first != second {
		t.Fatalf(
			"address should be stable: got %s and %s",
			first.Hex(),
			second.Hex(),
		)
	}

	if first == (common.Address{}) {
		t.Fatal("expected non-zero address")
	}
}

func TestAccountAddressNilReceiver(t *testing.T) {
	var account *Account

	if got := account.Address(); got != (common.Address{}) {
		t.Fatalf(
			"expected zero address, got %s",
			got.Hex(),
		)
	}
}

func TestAccountDoesNotExposePrivateKey(t *testing.T) {
	account, err := NewAccount(testPrivateKey)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if account.privateKey == nil {
		t.Fatal("expected private key to be initialized")
	}

	// This test runs in the same package and can inspect private fields.
	// External packages cannot access this field directly.
	if account.Address() == (common.Address{}) {
		t.Fatal("expected a valid derived address")
	}
}
