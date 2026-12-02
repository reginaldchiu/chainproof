package ethereum

import (
	"bytes"
	"encoding/hex"
	"errors"
	"math/big"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

func newTestFileRegistryCodec(t *testing.T) *FileRegistryCodec {
	t.Helper()

	codec, err := NewFileRegistryCodec()
	if err != nil {
		t.Fatalf("NewFileRegistryCodec() error = %v", err)
	}

	return codec
}

func TestNewFileRegistryCodec(t *testing.T) {
	codec := newTestFileRegistryCodec(t)

	if codec == nil {
		t.Fatal("expected non-nil codec")
	}

	for _, method := range []string{
		"register",
		"exists",
		"getRecord",
	} {
		if _, ok := codec.contractABI.Methods[method]; !ok {
			t.Errorf("ABI method %q not found", method)
		}
	}

	if _, ok := codec.contractABI.Events["FileRegistered"]; !ok {
		t.Error("FileRegistered event not found")
	}
}

func TestParseDigest(t *testing.T) {
	const digestHex = "328cd45f193ed03704e5af8e685bf0f8c077052ec7fb0080006c15b30bb264de"

	expectedBytes, err := hex.DecodeString(digestHex)
	if err != nil {
		t.Fatal(err)
	}

	expected := common.BytesToHash(expectedBytes)

	tests := []struct {
		name    string
		input   string
		want    common.Hash
		wantErr bool
	}{
		{
			name:  "valid digest",
			input: digestHex,
			want:  expected,
		},
		{
			name:  "valid digest with prefix",
			input: "0x" + digestHex,
			want:  expected,
		},
		{
			name:    "too short",
			input:   "abcd",
			wantErr: true,
		},
		{
			name:    "too long",
			input:   strings.Repeat("a", 66),
			wantErr: true,
		},
		{
			name:    "invalid hexadecimal",
			input:   strings.Repeat("z", 64),
			wantErr: true,
		},
		{
			name:    "empty",
			input:   "",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseDigest(tt.input)

			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error")
				}

				if !errors.Is(err, ErrInvalidArgument) {
					t.Errorf("expected ErrInvalidArgument, got %v", err)
				}

				return
			}

			if err != nil {
				t.Fatalf("ParseDigest() error = %v", err)
			}

			if got != tt.want {
				t.Errorf("ParseDigest() = %s, want %s", got, tt.want)
			}
		})
	}
}

func TestPackRegister(t *testing.T) {
	codec := newTestFileRegistryCodec(t)

	digest := common.HexToHash(
		"0x328cd45f193ed03704e5af8e685bf0f8c077052ec7fb0080006c15b30bb264de",
	)

	got, err := codec.PackRegister(digest)
	if err != nil {
		t.Fatalf("PackRegister() error = %v", err)
	}

	method := codec.contractABI.Methods["register"]

	if len(got) != 4+32 {
		t.Fatalf("unexpected calldata length: got %d, want 36", len(got))
	}

	if !bytes.Equal(got[:4], method.ID) {
		t.Error("incorrect register method selector")
	}

	if !bytes.Equal(got[4:], digest.Bytes()) {
		t.Error("incorrect register digest encoding")
	}
}

func TestPackExists(t *testing.T) {
	codec := newTestFileRegistryCodec(t)

	digest := common.HexToHash(
		"0x328cd45f193ed03704e5af8e685bf0f8c077052ec7fb0080006c15b30bb264de",
	)

	got, err := codec.PackExists(digest)
	if err != nil {
		t.Fatalf("PackExists() error = %v", err)
	}

	method := codec.contractABI.Methods["exists"]

	if len(got) != 36 {
		t.Fatalf("unexpected calldata length: got %d, want 36", len(got))
	}

	if !bytes.Equal(got[:4], method.ID) {
		t.Error("incorrect exists method selector")
	}

	if !bytes.Equal(got[4:], digest.Bytes()) {
		t.Error("incorrect exists digest encoding")
	}
}

func TestUnpackExists(t *testing.T) {
	codec := newTestFileRegistryCodec(t)

	tests := []struct {
		name string
		want bool
	}{
		{
			name: "exists",
			want: true,
		},
		{
			name: "does not exist",
			want: false,
		},
	}

	outputs := codec.contractABI.Methods["exists"].Outputs

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			encoded, err := outputs.Pack(tt.want)
			if err != nil {
				t.Fatalf("encode result: %v", err)
			}

			got, err := codec.UnpackExists(encoded)
			if err != nil {
				t.Fatalf("UnpackExists() error = %v", err)
			}

			if got != tt.want {
				t.Errorf("UnpackExists() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestUnpackExistsInvalidData(t *testing.T) {
	codec := newTestFileRegistryCodec(t)

	_, err := codec.UnpackExists([]byte{0x01})
	if err == nil {
		t.Fatal("expected error for invalid ABI data")
	}
}

func TestPackGetRecord(t *testing.T) {
	codec := newTestFileRegistryCodec(t)

	digest := common.HexToHash(
		"0x328cd45f193ed03704e5af8e685bf0f8c077052ec7fb0080006c15b30bb264de",
	)

	got, err := codec.PackGetRecord(digest)
	if err != nil {
		t.Fatalf("PackGetRecord() error = %v", err)
	}

	method := codec.contractABI.Methods["getRecord"]

	if len(got) != 36 {
		t.Fatalf("unexpected calldata length: got %d, want 36", len(got))
	}

	if !bytes.Equal(got[:4], method.ID) {
		t.Error("incorrect getRecord method selector")
	}

	if !bytes.Equal(got[4:], digest.Bytes()) {
		t.Error("incorrect getRecord digest encoding")
	}
}

func TestUnpackGetRecord(t *testing.T) {
	codec := newTestFileRegistryCodec(t)

	expectedAddress := common.HexToAddress(
		"0xf39Fd6e51aad88F6F4ce6aB8827279cffFb92266",
	)

	expectedTimestamp := big.NewInt(1796180545)

	outputs := codec.contractABI.Methods["getRecord"].Outputs

	encoded, err := outputs.Pack(
		expectedAddress,
		expectedTimestamp,
	)
	if err != nil {
		t.Fatalf("encode result: %v", err)
	}

	gotAddress, gotTimestamp, err := codec.UnpackGetRecord(encoded)
	if err != nil {
		t.Fatalf("UnpackGetRecord() error = %v", err)
	}

	if gotAddress != expectedAddress {
		t.Errorf(
			"registrant = %s, want %s",
			gotAddress,
			expectedAddress,
		)
	}

	if gotTimestamp.Cmp(expectedTimestamp) != 0 {
		t.Errorf(
			"timestamp = %s, want %s",
			gotTimestamp,
			expectedTimestamp,
		)
	}
}

func TestUnpackGetRecordReturnsTimestampCopy(t *testing.T) {
	codec := newTestFileRegistryCodec(t)

	expectedAddress := common.HexToAddress(
		"0xf39Fd6e51aad88F6F4ce6aB8827279cffFb92266",
	)
	expectedTimestamp := big.NewInt(1796180545)

	encoded, err := codec.contractABI.Methods["getRecord"].Outputs.Pack(
		expectedAddress,
		expectedTimestamp,
	)
	if err != nil {
		t.Fatal(err)
	}

	_, first, err := codec.UnpackGetRecord(encoded)
	if err != nil {
		t.Fatal(err)
	}

	first.SetInt64(1)

	_, second, err := codec.UnpackGetRecord(encoded)
	if err != nil {
		t.Fatal(err)
	}

	if second.Cmp(expectedTimestamp) != 0 {
		t.Errorf("expected independent timestamp value, got %s", second)
	}
}

func TestUnpackGetRecordInvalidData(t *testing.T) {
	codec := newTestFileRegistryCodec(t)

	_, _, err := codec.UnpackGetRecord([]byte{0x01})
	if err == nil {
		t.Fatal("expected error for invalid ABI data")
	}
}

func TestFileRegistryCodecNilReceiver(t *testing.T) {
	var codec *FileRegistryCodec

	digest := common.Hash{}

	if _, err := codec.PackRegister(digest); err == nil {
		t.Error("PackRegister() expected error")
	}

	if _, err := codec.PackExists(digest); err == nil {
		t.Error("PackExists() expected error")
	}

	if _, err := codec.UnpackExists(nil); err == nil {
		t.Error("UnpackExists() expected error")
	}

	if _, err := codec.PackGetRecord(digest); err == nil {
		t.Error("PackGetRecord() expected error")
	}

	if _, _, err := codec.UnpackGetRecord(nil); err == nil {
		t.Error("UnpackGetRecord() expected error")
	}
}
