package ethereum

import (
	"context"
	"errors"
	"math/big"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

type fakeRPCClient struct {
	chainID     *big.Int
	chainIDErr  error
	balance     *big.Int
	balanceErr  error
	closeCalled bool

	lastAddress common.Address
}

func (f *fakeRPCClient) ChainID(
	ctx context.Context,
) (*big.Int, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	return f.chainID, f.chainIDErr
}

func (f *fakeRPCClient) BalanceAt(
	ctx context.Context,
	address common.Address,
	blockNumber *big.Int,
) (*big.Int, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	f.lastAddress = address

	return f.balance, f.balanceErr
}

func (f *fakeRPCClient) Close() {
	f.closeCalled = true
}

func TestNewClientRejectsInvalidArguments(t *testing.T) {
	tests := []struct {
		name   string
		ctx    context.Context
		rpcURL string
	}{
		{
			name:   "nil context",
			ctx:    nil,
			rpcURL: "http://127.0.0.1:8545",
		},
		{
			name:   "empty URL",
			ctx:    context.Background(),
			rpcURL: "",
		},
		{
			name:   "whitespace URL",
			ctx:    context.Background(),
			rpcURL: "   ",
		},
		{
			name:   "invalid URL",
			ctx:    context.Background(),
			rpcURL: "://invalid",
		},
		{
			name:   "unsupported scheme",
			ctx:    context.Background(),
			rpcURL: "ws://127.0.0.1:8545",
		},
		{
			name:   "missing host",
			ctx:    context.Background(),
			rpcURL: "http://",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, err := NewClient(tt.ctx, tt.rpcURL)

			if err == nil {
				t.Fatal("expected error, got nil")
			}

			if client != nil {
				t.Fatal("expected nil client")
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

func TestNewClientWithValidURL(t *testing.T) {
	client, err := NewClient(
		context.Background(),
		"http://127.0.0.1:8545",
	)
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}

	if client == nil {
		t.Fatal("expected client, got nil")
	}

	client.Close()
}

func TestNewClientWithCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	client, err := NewClient(
		ctx,
		"http://127.0.0.1:8545",
	)

	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if client != nil {
		t.Fatal("expected nil client")
	}

	if !errors.Is(err, context.Canceled) {
		t.Fatalf(
			"expected context.Canceled, got %v",
			err,
		)
	}
}

func TestClientChainID(t *testing.T) {
	expected := big.NewInt(31337)

	fake := &fakeRPCClient{
		chainID: expected,
	}

	client := newClient(fake)

	got, err := client.ChainID(context.Background())
	if err != nil {
		t.Fatalf("ChainID() error = %v", err)
	}

	if got.Cmp(expected) != 0 {
		t.Fatalf(
			"ChainID() = %s, want %s",
			got,
			expected,
		)
	}

	// Returned values must not expose the internal RPC result.
	got.SetInt64(1)

	if fake.chainID.Cmp(expected) != 0 {
		t.Fatal("ChainID() returned a mutable internal value")
	}
}

func TestClientChainIDRPCError(t *testing.T) {
	expectedErr := errors.New("RPC unavailable")

	client := newClient(&fakeRPCClient{
		chainIDErr: expectedErr,
	})

	_, err := client.ChainID(context.Background())

	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if !errors.Is(err, ErrRPCFailed) {
		t.Fatalf("expected ErrRPCFailed, got %v", err)
	}

	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected underlying error, got %v", err)
	}
}

func TestClientChainIDNilResponse(t *testing.T) {
	client := newClient(&fakeRPCClient{
		chainID: nil,
	})

	_, err := client.ChainID(context.Background())

	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if !errors.Is(err, ErrRPCFailed) {
		t.Fatalf("expected ErrRPCFailed, got %v", err)
	}
}

func TestClientBalance(t *testing.T) {
	expected := big.NewInt(1_000_000_000_000_000_000)

	address := common.HexToAddress(
		"0xf39Fd6e51aad88F6F4ce6aB8827279cffFb92266",
	)

	fake := &fakeRPCClient{
		balance: expected,
	}

	client := newClient(fake)

	got, err := client.Balance(context.Background(), address)
	if err != nil {
		t.Fatalf("Balance() error = %v", err)
	}

	if got.Cmp(expected) != 0 {
		t.Fatalf(
			"Balance() = %s, want %s",
			got,
			expected,
		)
	}

	if fake.lastAddress != address {
		t.Fatalf(
			"Balance() address = %s, want %s",
			fake.lastAddress.Hex(),
			address.Hex(),
		)
	}

	// Returned values must be independent.
	got.SetInt64(1)

	if fake.balance.Cmp(expected) != 0 {
		t.Fatal("Balance() returned a mutable internal value")
	}
}

func TestClientBalanceRPCError(t *testing.T) {
	expectedErr := errors.New("balance query failed")

	client := newClient(&fakeRPCClient{
		balanceErr: expectedErr,
	})

	_, err := client.Balance(
		context.Background(),
		common.Address{},
	)

	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if !errors.Is(err, ErrRPCFailed) {
		t.Fatalf("expected ErrRPCFailed, got %v", err)
	}

	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected underlying error, got %v", err)
	}
}

func TestClientBalanceNilResponse(t *testing.T) {
	client := newClient(&fakeRPCClient{
		balance: nil,
	})

	_, err := client.Balance(
		context.Background(),
		common.Address{},
	)

	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if !errors.Is(err, ErrRPCFailed) {
		t.Fatalf("expected ErrRPCFailed, got %v", err)
	}
}

func TestClientCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	client := newClient(&fakeRPCClient{
		chainID: big.NewInt(31337),
	})

	_, err := client.ChainID(ctx)

	if !errors.Is(err, context.Canceled) {
		t.Fatalf(
			"expected context.Canceled, got %v",
			err,
		)
	}
}

func TestClientNilContext(t *testing.T) {
	client := newClient(&fakeRPCClient{})

	_, err := client.ChainID(nil)

	if !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf(
			"expected ErrInvalidArgument, got %v",
			err,
		)
	}

	_, err = client.Balance(nil, common.Address{})

	if !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf(
			"expected ErrInvalidArgument, got %v",
			err,
		)
	}
}

func TestClientClose(t *testing.T) {
	fake := &fakeRPCClient{}

	client := newClient(fake)

	client.Close()

	if !fake.closeCalled {
		t.Fatal("expected underlying client to be closed")
	}

	_, err := client.ChainID(context.Background())

	if !errors.Is(err, ErrClientClosed) {
		t.Fatalf(
			"expected ErrClientClosed, got %v",
			err,
		)
	}
}

func TestClientCloseMultipleTimes(t *testing.T) {
	fake := &fakeRPCClient{}

	client := newClient(fake)

	client.Close()
	client.Close()
	client.Close()

	if !fake.closeCalled {
		t.Fatal("expected underlying client to be closed")
	}
}

func TestClientNilReceiver(t *testing.T) {
	var client *Client

	_, err := client.ChainID(context.Background())

	if !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf(
			"expected ErrInvalidArgument, got %v",
			err,
		)
	}

	_, err = client.Balance(
		context.Background(),
		common.Address{},
	)

	if !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf(
			"expected ErrInvalidArgument, got %v",
			err,
		)
	}

	client.Close()
}

func TestErrorMessages(t *testing.T) {
	client := newClient(&fakeRPCClient{
		chainIDErr: errors.New("connection refused"),
	})

	_, err := client.ChainID(context.Background())

	if !strings.Contains(err.Error(), "connection refused") {
		t.Fatalf("unexpected error message: %v", err)
	}
}
