package ethereum

import (
	"context"
	"errors"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

func TestClientPendingNonce(t *testing.T) {
	account := common.HexToAddress(
		"0x0000000000000000000000000000000000000001",
	)

	tests := []struct {
		name          string
		nonce         uint64
		rpcErr        error
		expectedNonce uint64
		expectedError error
	}{
		{
			name:          "success",
			nonce:         10,
			expectedNonce: 10,
		},
		{
			name:          "zero nonce",
			nonce:         0,
			expectedNonce: 0,
		},
		{
			name:          "maximum nonce",
			nonce:         ^uint64(0),
			expectedNonce: ^uint64(0),
		},
		{
			name:          "rpc error",
			rpcErr:        errors.New("connection failed"),
			expectedError: ErrRPCFailed,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rpc := &fakeRPCClient{
				pendingNonce:    tt.nonce,
				pendingNonceErr: tt.rpcErr,
			}

			client := newClient(rpc)

			got, err := client.PendingNonce(
				context.Background(),
				account,
			)

			if tt.expectedError != nil {
				if !errors.Is(err, tt.expectedError) {
					t.Fatalf(
						"expected error %v, got %v",
						tt.expectedError,
						err,
					)
				}

				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if got != tt.expectedNonce {
				t.Fatalf(
					"unexpected nonce: got %d, want %d",
					got,
					tt.expectedNonce,
				)
			}

			if rpc.pendingNonceAccount != account {
				t.Fatalf(
					"unexpected account: got %s, want %s",
					rpc.pendingNonceAccount.Hex(),
					account.Hex(),
				)
			}
		})
	}
}

func TestClientPendingNonceNilReceiver(t *testing.T) {
	var client *Client

	_, err := client.PendingNonce(
		context.Background(),
		common.HexToAddress(
			"0x0000000000000000000000000000000000000001",
		),
	)

	if !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf(
			"expected ErrInvalidArgument, got %v",
			err,
		)
	}
}

func TestClientPendingNonceNilContext(t *testing.T) {
	rpc := &fakeRPCClient{}
	client := newClient(rpc)

	_, err := client.PendingNonce(
		nil,
		common.HexToAddress(
			"0x0000000000000000000000000000000000000001",
		),
	)

	if !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf(
			"expected ErrInvalidArgument, got %v",
			err,
		)
	}
}

func TestClientPendingNonceCancelledContext(t *testing.T) {
	rpc := &fakeRPCClient{}
	client := newClient(rpc)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := client.PendingNonce(
		ctx,
		common.HexToAddress(
			"0x0000000000000000000000000000000000000001",
		),
	)

	if !errors.Is(err, context.Canceled) {
		t.Fatalf(
			"expected context.Canceled, got %v",
			err,
		)
	}
}

func TestClientPendingNonceZeroAddress(t *testing.T) {
	rpc := &fakeRPCClient{}
	client := newClient(rpc)

	_, err := client.PendingNonce(
		context.Background(),
		common.Address{},
	)

	if !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf(
			"expected ErrInvalidArgument, got %v",
			err,
		)
	}
}

func TestClientPendingNonceClosedClient(t *testing.T) {
	rpc := &fakeRPCClient{}
	client := newClient(rpc)

	client.Close()

	_, err := client.PendingNonce(
		context.Background(),
		common.HexToAddress(
			"0x0000000000000000000000000000000000000001",
		),
	)

	if !errors.Is(err, ErrClientClosed) {
		t.Fatalf(
			"expected ErrClientClosed, got %v",
			err,
		)
	}
}
