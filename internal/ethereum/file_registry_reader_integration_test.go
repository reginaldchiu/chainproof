package ethereum

import (
	"context"
	"math/big"
	"os"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
)

func TestFileRegistryReaderAnvilIntegration(t *testing.T) {
	rpcURL := os.Getenv("CHAINPROOF_ETHEREUM_RPC_URL")
	if rpcURL == "" {
		t.Skip("CHAINPROOF_ETHEREUM_RPC_URL is not set")
	}

	contractAddress := os.Getenv("CHAINPROOF_FILE_REGISTRY_ADDRESS")
	if contractAddress == "" {
		t.Skip("CHAINPROOF_FILE_REGISTRY_ADDRESS is not set")
	}

	digestValue := os.Getenv("CHAINPROOF_FILE_REGISTRY_DIGEST")
	if digestValue == "" {
		t.Skip("CHAINPROOF_FILE_REGISTRY_DIGEST is not set")
	}

	if !common.IsHexAddress(contractAddress) {
		t.Fatalf("invalid contract address: %s", contractAddress)
	}

	digest, err := ParseDigest(digestValue)
	if err != nil {
		t.Fatalf("ParseDigest() error = %v", err)
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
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

	codec, err := NewFileRegistryCodec()
	if err != nil {
		t.Fatalf("NewFileRegistryCodec() error = %v", err)
	}

	reader, err := NewFileRegistryReader(
		client,
		common.HexToAddress(contractAddress),
		codec,
	)
	if err != nil {
		t.Fatalf("NewFileRegistryReader() error = %v", err)
	}

	exists, err := reader.Exists(ctx, digest)
	if err != nil {
		t.Fatalf("Exists() error = %v", err)
	}

	if !exists {
		t.Fatal("expected registered digest to exist")
	}

	record, err := reader.GetRecord(ctx, digest)
	if err != nil {
		t.Fatalf("GetRecord() error = %v", err)
	}

	if record.Registrant == (common.Address{}) {
		t.Fatal("expected non-zero registrant")
	}

	if record.Timestamp == nil || record.Timestamp.Sign() <= 0 {
		t.Fatalf(
			"expected positive timestamp, got %v",
			record.Timestamp,
		)
	}

	t.Logf("Chain ID: %s", chainID)
	t.Logf("Contract: %s", contractAddress)
	t.Logf("Digest: %s", digest.Hex())
	t.Logf("Exists: %t", exists)
	t.Logf("Registrant: %s", record.Registrant.Hex())
	t.Logf("Timestamp: %s", record.Timestamp.String())

	// A zero digest has not been registered by FileRegistry.
	missingExists, err := reader.Exists(ctx, common.Hash{})
	if err != nil {
		t.Fatalf("Exists(zero digest) error = %v", err)
	}

	if missingExists {
		t.Fatal("expected zero digest not to exist")
	}
}
