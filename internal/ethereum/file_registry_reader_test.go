package ethereum

import (
	"context"
	"errors"
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

func newTestFileRegistryReader(
	t *testing.T,
	fake *fakeRPCClient,
) (*FileRegistryReader, *FileRegistryCodec) {
	t.Helper()

	codec := newTestFileRegistryCodec(t)
	client := newClient(fake)

	reader, err := NewFileRegistryReader(
		client,
		common.HexToAddress(
			"0x5FbDB2315678afecb367f032d93F642f64180aa3",
		),
		codec,
	)
	if err != nil {
		t.Fatalf("NewFileRegistryReader() error = %v", err)
	}

	t.Cleanup(client.Close)

	return reader, codec
}

func TestNewFileRegistryReader(t *testing.T) {
	codec := newTestFileRegistryCodec(t)
	client := newClient(&fakeRPCClient{})

	defer client.Close()

	address := common.HexToAddress(
		"0x5FbDB2315678afecb367f032d93F642f64180aa3",
	)

	reader, err := NewFileRegistryReader(
		client,
		address,
		codec,
	)
	if err != nil {
		t.Fatalf("NewFileRegistryReader() error = %v", err)
	}

	if reader == nil {
		t.Fatal("expected non-nil reader")
	}
}

func TestNewFileRegistryReaderInvalidArguments(t *testing.T) {
	codec := newTestFileRegistryCodec(t)
	client := newClient(&fakeRPCClient{})

	defer client.Close()

	address := common.HexToAddress(
		"0x5FbDB2315678afecb367f032d93F642f64180aa3",
	)

	tests := []struct {
		name            string
		client          *Client
		contractAddress common.Address
		codec           *FileRegistryCodec
	}{
		{
			name:            "nil client",
			client:          nil,
			contractAddress: address,
			codec:           codec,
		},
		{
			name:            "zero contract address",
			client:          client,
			contractAddress: common.Address{},
			codec:           codec,
		},
		{
			name:            "nil codec",
			client:          client,
			contractAddress: address,
			codec:           nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reader, err := NewFileRegistryReader(
				tt.client,
				tt.contractAddress,
				tt.codec,
			)

			if err == nil {
				t.Fatal("expected error, got nil")
			}

			if reader != nil {
				t.Fatal("expected nil reader")
			}

			if !errors.Is(err, ErrInvalidArgument) {
				t.Fatalf(
					"expected ErrInvalidArgument, got %v",
					err,
				)
			}
		})
	}
}

func TestFileRegistryReaderExists(t *testing.T) {
	codec := newTestFileRegistryCodec(t)

	digest := common.HexToHash(
		"0x328cd45f193ed03704e5af8e685bf0f8c077052ec7fb0080006c15b30bb264de",
	)

	encoded, err := codec.contractABI.Methods["exists"].Outputs.Pack(true)
	if err != nil {
		t.Fatal(err)
	}

	fake := &fakeRPCClient{
		callResult: encoded,
	}

	reader, _ := newTestFileRegistryReader(t, fake)

	exists, err := reader.Exists(context.Background(), digest)
	if err != nil {
		t.Fatalf("Exists() error = %v", err)
	}

	if !exists {
		t.Fatal("expected file to exist")
	}

	expectedCallData, err := codec.PackExists(digest)
	if err != nil {
		t.Fatal(err)
	}

	if string(fake.callData) != string(expectedCallData) {
		t.Fatalf(
			"unexpected calldata: got %x, want %x",
			fake.callData,
			expectedCallData,
		)
	}
}

func TestFileRegistryReaderExistsFalse(t *testing.T) {
	codec := newTestFileRegistryCodec(t)

	encoded, err := codec.contractABI.Methods["exists"].Outputs.Pack(false)
	if err != nil {
		t.Fatal(err)
	}

	fake := &fakeRPCClient{
		callResult: encoded,
	}

	reader, _ := newTestFileRegistryReader(t, fake)

	exists, err := reader.Exists(
		context.Background(),
		common.HexToHash("0x1234"),
	)
	if err != nil {
		t.Fatalf("Exists() error = %v", err)
	}

	if exists {
		t.Fatal("expected file not to exist")
	}
}

func TestFileRegistryReaderExistsRPCError(t *testing.T) {
	expectedErr := errors.New("RPC unavailable")

	fake := &fakeRPCClient{
		callErr: expectedErr,
	}

	reader, _ := newTestFileRegistryReader(t, fake)

	_, err := reader.Exists(
		context.Background(),
		common.HexToHash("0x1234"),
	)

	if !errors.Is(err, ErrRPCFailed) {
		t.Fatalf("expected ErrRPCFailed, got %v", err)
	}

	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected underlying error, got %v", err)
	}
}

func TestFileRegistryReaderExistsInvalidABIResult(t *testing.T) {
	fake := &fakeRPCClient{
		callResult: []byte{0x01},
	}

	reader, _ := newTestFileRegistryReader(t, fake)

	_, err := reader.Exists(
		context.Background(),
		common.HexToHash("0x1234"),
	)

	if err == nil {
		t.Fatal("expected ABI decoding error")
	}
}

func TestFileRegistryReaderGetRecord(t *testing.T) {
	codec := newTestFileRegistryCodec(t)

	expectedRegistrant := common.HexToAddress(
		"0xf39Fd6e51aad88F6F4ce6aB8827279cffFb92266",
	)
	expectedTimestamp := big.NewInt(1796180545)

	encoded, err := codec.contractABI.Methods["getRecord"].Outputs.Pack(
		expectedRegistrant,
		expectedTimestamp,
	)
	if err != nil {
		t.Fatal(err)
	}

	fake := &fakeRPCClient{
		callResult: encoded,
	}

	reader, _ := newTestFileRegistryReader(t, fake)

	record, err := reader.GetRecord(
		context.Background(),
		common.HexToHash(
			"0x328cd45f193ed03704e5af8e685bf0f8c077052ec7fb0080006c15b30bb264de",
		),
	)
	if err != nil {
		t.Fatalf("GetRecord() error = %v", err)
	}

	if record.Registrant != expectedRegistrant {
		t.Errorf(
			"Registrant = %s, want %s",
			record.Registrant.Hex(),
			expectedRegistrant.Hex(),
		)
	}

	if record.Timestamp.Cmp(expectedTimestamp) != 0 {
		t.Errorf(
			"Timestamp = %s, want %s",
			record.Timestamp,
			expectedTimestamp,
		)
	}
}

func TestFileRegistryReaderGetRecordTimestampIsIndependent(t *testing.T) {
	codec := newTestFileRegistryCodec(t)

	expectedTimestamp := big.NewInt(1796180545)

	encoded, err := codec.contractABI.Methods["getRecord"].Outputs.Pack(
		common.HexToAddress(
			"0xf39Fd6e51aad88F6F4ce6aB8827279cffFb92266",
		),
		expectedTimestamp,
	)
	if err != nil {
		t.Fatal(err)
	}

	fake := &fakeRPCClient{
		callResult: encoded,
	}

	reader, _ := newTestFileRegistryReader(t, fake)

	first, err := reader.GetRecord(
		context.Background(),
		common.HexToHash("0x1234"),
	)
	if err != nil {
		t.Fatal(err)
	}

	first.Timestamp.SetInt64(1)

	second, err := reader.GetRecord(
		context.Background(),
		common.HexToHash("0x1234"),
	)
	if err != nil {
		t.Fatal(err)
	}

	if second.Timestamp.Cmp(expectedTimestamp) != 0 {
		t.Fatalf(
			"expected independent timestamp %s, got %s",
			expectedTimestamp,
			second.Timestamp,
		)
	}
}

func TestFileRegistryReaderGetRecordRPCError(t *testing.T) {
	expectedErr := errors.New("execution reverted")

	fake := &fakeRPCClient{
		callErr: expectedErr,
	}

	reader, _ := newTestFileRegistryReader(t, fake)

	_, err := reader.GetRecord(
		context.Background(),
		common.HexToHash("0x1234"),
	)

	if !errors.Is(err, ErrRPCFailed) {
		t.Fatalf("expected ErrRPCFailed, got %v", err)
	}

	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected underlying error, got %v", err)
	}
}

func TestFileRegistryReaderGetRecordInvalidABIResult(t *testing.T) {
	fake := &fakeRPCClient{
		callResult: []byte{0x01},
	}

	reader, _ := newTestFileRegistryReader(t, fake)

	_, err := reader.GetRecord(
		context.Background(),
		common.HexToHash("0x1234"),
	)

	if err == nil {
		t.Fatal("expected ABI decoding error")
	}
}

func TestFileRegistryReaderCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	fake := &fakeRPCClient{}
	reader, _ := newTestFileRegistryReader(t, fake)

	_, err := reader.Exists(ctx, common.Hash{})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}

	_, err = reader.GetRecord(ctx, common.Hash{})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}

	if fake.callTo != nil {
		t.Fatal("RPC should not be called with canceled context")
	}
}

func TestFileRegistryReaderNilContext(t *testing.T) {
	fake := &fakeRPCClient{}
	reader, _ := newTestFileRegistryReader(t, fake)

	_, err := reader.Exists(nil, common.Hash{})
	if !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf("expected ErrInvalidArgument, got %v", err)
	}

	_, err = reader.GetRecord(nil, common.Hash{})
	if !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf("expected ErrInvalidArgument, got %v", err)
	}
}

func TestFileRegistryReaderNilReceiver(t *testing.T) {
	var reader *FileRegistryReader

	_, err := reader.Exists(context.Background(), common.Hash{})
	if !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf("expected ErrInvalidArgument, got %v", err)
	}

	_, err = reader.GetRecord(context.Background(), common.Hash{})
	if !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf("expected ErrInvalidArgument, got %v", err)
	}
}

func TestFileRegistryReaderClosedClient(t *testing.T) {
	fake := &fakeRPCClient{}
	reader, _ := newTestFileRegistryReader(t, fake)

	reader.client.Close()

	_, err := reader.Exists(
		context.Background(),
		common.HexToHash("0x1234"),
	)

	if !errors.Is(err, ErrClientClosed) {
		t.Fatalf("expected ErrClientClosed, got %v", err)
	}
}

func TestFileRegistryReaderZeroValueExists(t *testing.T) {
	var reader FileRegistryReader

	_, err := reader.Exists(
		context.Background(),
		common.Hash{},
	)

	if !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf(
			"expected ErrInvalidArgument, got %v",
			err,
		)
	}
}

func TestFileRegistryReaderZeroValueGetRecord(t *testing.T) {
	var reader FileRegistryReader

	_, err := reader.GetRecord(
		context.Background(),
		common.Hash{},
	)

	if !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf(
			"expected ErrInvalidArgument, got %v",
			err,
		)
	}
}
