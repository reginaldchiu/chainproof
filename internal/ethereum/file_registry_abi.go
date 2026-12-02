// Package ethereum
package ethereum

import (
	_ "embed"
	"encoding/hex"
	"fmt"
	"math/big"
	"strings"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
)

//go:embed abi/FileRegistry.json
var fileRegistryABIJSON string

type FileRegistryCodec struct {
	contractABI abi.ABI
}

func NewFileRegistryCodec() (*FileRegistryCodec, error) {
	contractABI, err := abi.JSON(strings.NewReader(fileRegistryABIJSON))
	if err != nil {
		return nil, fmt.Errorf("parse FileRegistry ABI: %w", err)
	}

	return &FileRegistryCodec{
		contractABI: contractABI,
	}, nil
}

func ParseDigest(value string) (common.Hash, error) {
	value = strings.TrimPrefix(value, "0x")

	if len(value) != 64 {
		return common.Hash{}, fmt.Errorf(
			"%w: SHA-256 digest must contain exactly 64 hexadecimal characters",
			ErrInvalidArgument,
		)
	}

	decoded, err := hex.DecodeString(value)
	if err != nil {
		return common.Hash{}, fmt.Errorf(
			"%w: invalid SHA-256 digest: %w",
			ErrInvalidArgument,
			err,
		)
	}

	return common.BytesToHash(decoded), nil
}

func (c *FileRegistryCodec) PackRegister(digest common.Hash) ([]byte, error) {
	if c == nil {
		return nil, fmt.Errorf("%w: codec is nil", ErrInvalidArgument)
	}

	data, err := c.contractABI.Pack("register", digest)
	if err != nil {
		return nil, fmt.Errorf("pack register call: %w", err)
	}

	return data, nil
}

func (c *FileRegistryCodec) PackExists(digest common.Hash) ([]byte, error) {
	if c == nil {
		return nil, fmt.Errorf("%w: codec is nil", ErrInvalidArgument)
	}

	data, err := c.contractABI.Pack("exists", digest)
	if err != nil {
		return nil, fmt.Errorf("pack exists call: %w", err)
	}

	return data, nil
}

func (c *FileRegistryCodec) UnpackExists(data []byte) (bool, error) {
	if c == nil {
		return false, fmt.Errorf("%w: codec is nil", ErrInvalidArgument)
	}

	values, err := c.contractABI.Unpack("exists", data)
	if err != nil {
		return false, fmt.Errorf("unpack exists result: %w", err)
	}

	if len(values) != 1 {
		return false, fmt.Errorf("unpack exists result: expected 1 value, got %d", len(values))
	}

	exists, ok := values[0].(bool)
	if !ok {
		return false, fmt.Errorf("unpack exists result: unexpected value type %T", values[0])
	}

	return exists, nil
}

// PackGetRecord encodes getRecoard(bytes32)
func (c *FileRegistryCodec) PackGetRecord(digest common.Hash) ([]byte, error) {
	if c == nil {
		return nil, fmt.Errorf("%w: codec is nil", ErrInvalidArgument)
	}

	data, err := c.contractABI.Pack("getRecord", digest)
	if err != nil {
		return nil, fmt.Errorf("pack getRecord call: %w", err)
	}

	return data, nil
}

// UnpackGetRecord decodes the result of getRecord(bytes32)
func (c *FileRegistryCodec) UnpackGetRecord(data []byte) (common.Address, *big.Int, error) {
	if c == nil {
		return common.Address{}, nil, fmt.Errorf("%w: codec is nil", ErrInvalidArgument)
	}

	values, err := c.contractABI.Unpack("getRecord", data)
	if err != nil {
		return common.Address{}, nil, fmt.Errorf("unpack getRecord result: %w", err)
	}

	if len(values) != 2 {
		return common.Address{}, nil, fmt.Errorf("unpack getRecord result: expected 2 values, got %d", len(values))
	}

	registrant, ok := values[0].(common.Address)
	if !ok {
		return common.Address{}, nil, fmt.Errorf("unpack getRecord result: unexpected registrant type %T", values[0])
	}

	timestamp, ok := values[1].(*big.Int)
	if !ok {
		return common.Address{}, nil, fmt.Errorf("unpack getRecord result: unexpected timestamp type %T", values[1])
	}

	return registrant, new(big.Int).Set(timestamp), nil
}
