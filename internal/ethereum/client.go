package ethereum

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"net/url"
	"strings"
	"sync"

	geth "github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
)

var (
	ErrInvalidArgument = errors.New("invalid argument")
	ErrDialFailed      = errors.New("ethereum RPC dial failed")
	ErrRPCFailed       = errors.New("ethereum RPC request failed")
	ErrClientClosed    = errors.New("ethereum client is closed")
)

// rpcClient abstracts the underlying Ethereum RPC client.
//
// Keeping this interface private prevents callers from depending
// directly on go-ethereum's ethclient implementation.
type rpcClient interface {
	ChainID(ctx context.Context) (*big.Int, error)

	BalanceAt(
		ctx context.Context,
		account common.Address,
		blockNumber *big.Int,
	) (*big.Int, error)

	CallContract(
		ctx context.Context,
		call geth.CallMsg,
		blockNumber *big.Int,
	) ([]byte, error)

	PendingNonceAt(
		ctx context.Context,
		account common.Address,
	) (uint64, error)

	Close()
}

// Client provides access to an Ethereum JSON-RPC endpoint.
type Client struct {
	rpc    rpcClient
	mu     sync.RWMutex
	closed bool
}

// NewClient creates an Ethereum client.
//
// The endpoint must be an HTTP or HTTPS URL.
//
// Note: HTTP RPC connections may be established lazily.
// A successful constructor call does not guarantee that
// the remote Ethereum node is reachable.
func NewClient(ctx context.Context, rpcURL string) (*Client, error) {
	if ctx == nil {
		return nil, fmt.Errorf(
			"%w: context is nil",
			ErrInvalidArgument,
		)
	}

	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf(
			"%w: %w",
			ErrDialFailed,
			err,
		)
	}

	rpcURL = strings.TrimSpace(rpcURL)

	if rpcURL == "" {
		return nil, fmt.Errorf(
			"%w: RPC URL is empty",
			ErrInvalidArgument,
		)
	}

	parsedURL, err := url.Parse(rpcURL)
	if err != nil {
		return nil, fmt.Errorf(
			"%w: parse RPC URL: %w",
			ErrInvalidArgument,
			err,
		)
	}

	if (parsedURL.Scheme != "http" && parsedURL.Scheme != "https") ||
		parsedURL.Host == "" {
		return nil, fmt.Errorf(
			"%w: RPC URL must be a valid HTTP or HTTPS URL",
			ErrInvalidArgument,
		)
	}

	client, err := ethclient.DialContext(ctx, rpcURL)
	if err != nil {
		return nil, fmt.Errorf(
			"%w: %w",
			ErrDialFailed,
			err,
		)
	}

	return &Client{
		rpc: client,
	}, nil
}

// newClient creates a Client using an abstract RPC implementation.
//
// This constructor is intentionally unexported.
// It is used by unit tests to inject fake RPC clients.
func newClient(rpc rpcClient) *Client {
	return &Client{
		rpc: rpc,
	}
}

// ChainID returns the chain ID of the connected Ethereum network.
func (c *Client) ChainID(ctx context.Context) (*big.Int, error) {
	if ctx == nil {
		return nil, fmt.Errorf(
			"%w: context is nil",
			ErrInvalidArgument,
		)
	}

	if c == nil {
		return nil, fmt.Errorf(
			"%w: client is nil",
			ErrInvalidArgument,
		)
	}

	c.mu.RLock()
	defer c.mu.RUnlock()

	if c.closed {
		return nil, ErrClientClosed
	}

	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf(
			"%w: %w",
			ErrRPCFailed,
			err,
		)
	}

	chainID, err := c.rpc.ChainID(ctx)
	if err != nil {
		return nil, fmt.Errorf(
			"%w: get chain ID: %w",
			ErrRPCFailed,
			err,
		)
	}

	if chainID == nil {
		return nil, fmt.Errorf(
			"%w: chain ID response is nil",
			ErrRPCFailed,
		)
	}

	return new(big.Int).Set(chainID), nil
}

// Balance returns the account balance in Wei.
//
// A nil blockNumber requests the latest block.
func (c *Client) Balance(
	ctx context.Context,
	address common.Address,
) (*big.Int, error) {
	if ctx == nil {
		return nil, fmt.Errorf(
			"%w: context is nil",
			ErrInvalidArgument,
		)
	}

	if c == nil {
		return nil, fmt.Errorf(
			"%w: client is nil",
			ErrInvalidArgument,
		)
	}

	c.mu.RLock()
	defer c.mu.RUnlock()

	if c.closed {
		return nil, ErrClientClosed
	}

	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf(
			"%w: %w",
			ErrRPCFailed,
			err,
		)
	}

	balance, err := c.rpc.BalanceAt(ctx, address, nil)
	if err != nil {
		return nil, fmt.Errorf(
			"%w: get balance for %s: %w",
			ErrRPCFailed,
			address.Hex(),
			err,
		)
	}

	if balance == nil {
		return nil, fmt.Errorf(
			"%w: balance response is nil",
			ErrRPCFailed,
		)
	}

	return new(big.Int).Set(balance), nil
}

func (c *Client) CallContract(
	ctx context.Context,
	to common.Address,
	data []byte,
) ([]byte, error) {
	if ctx == nil {
		return nil, fmt.Errorf("%w: context is nil", ErrInvalidArgument)
	}

	if c == nil {
		return nil, fmt.Errorf("%w: client is nil", ErrInvalidArgument)
	}

	c.mu.RLock()
	defer c.mu.RUnlock()

	if c.closed {
		return nil, ErrClientClosed
	}

	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrRPCFailed, err)
	}

	call := geth.CallMsg{
		To:   &to,
		Data: append([]byte(nil), data...),
	}

	result, err := c.rpc.CallContract(ctx, call, nil)
	if err != nil {
		return nil, fmt.Errorf("%w: call contract at %s: %w", ErrRPCFailed, to.Hex(), err)
	}

	return append([]byte(nil), result...), nil
}

// Close releases the underlying RPC connection.
//
// Calling Close multiple times is safe.
func (c *Client) Close() {
	if c == nil {
		return
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	if c.closed {
		return
	}

	c.closed = true
	c.rpc.Close()
}

func (c *Client) PendingNonce(
	ctx context.Context,
	account common.Address,
) (uint64, error) {
	if c == nil {
		return 0, fmt.Errorf("%w: ethercum client is nil", ErrInvalidArgument)
	}

	if ctx == nil {
		return 0, fmt.Errorf("%w: context is nil", ErrInvalidArgument)
	}

	if err := ctx.Err(); err != nil {
		return 0, err
	}

	if account == (common.Address{}) {
		return 0, fmt.Errorf("%w: account address is zero", ErrInvalidArgument)
	}

	c.mu.RLock()
	defer c.mu.RUnlock()

	if c.closed {
		return 0, ErrClientClosed
	}

	nonce, err := c.rpc.PendingNonceAt(ctx, account)
	if err != nil {
		return 0, fmt.Errorf("%w: get pending nonce: %v", ErrRPCFailed, err)
	}

	return nonce, nil
}
