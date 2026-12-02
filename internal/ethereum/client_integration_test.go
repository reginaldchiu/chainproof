package ethereum

import (
	"context"
	"math/big"
	"os"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
)

func TestClientAnvilIntegration(t *testing.T) {
	rpcURL := os.Getenv("CHAINPROOF_ETHEREUM_RPC_URL")
	if rpcURL == "" {
		t.Skip("CHAINPROOF_ETHEREUM_RPC_URL is not set")
	}

	account := os.Getenv("CHAINPROOF_ETHEREUM_ACCOUNT")
	if account == "" {
		t.Skip("CHAINPROOF_ETHEREUM_ACCOUNT is not set")
	}

	if !common.IsHexAddress(account) {
		t.Fatalf("invalid Ethereum address: %s", account)
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	client, err := NewClient(ctx, rpcURL)
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	defer client.Close()

	chainID, err := client.ChainID(ctx)
	if err != nil {
		t.Fatalf("ChainID() error = %v", err)
	}

	expectedChainID := big.NewInt(31337)

	if chainID.Cmp(expectedChainID) != 0 {
		t.Fatalf(
			"ChainID() = %s, want %s",
			chainID,
			expectedChainID,
		)
	}

	address := common.HexToAddress(account)

	balance, err := client.Balance(ctx, address)
	if err != nil {
		t.Fatalf("Balance() error = %v", err)
	}

	if balance.Sign() <= 0 {
		t.Fatalf(
			"expected positive account balance, got %s Wei",
			balance,
		)
	}

	t.Logf("Chain ID: %s", chainID)
	t.Logf("Account: %s", address.Hex())
	t.Logf("Balance: %s Wei", balance)
}
