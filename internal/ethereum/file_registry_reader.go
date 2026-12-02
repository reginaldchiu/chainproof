package ethereum

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ethereum/go-ethereum/common"
)

// FileRecord represents a registered file fingerprint record.
type FileRecord struct {
	Registrant common.Address
	Timestamp  *big.Int
}

// FileRegistryReader provides read-only access to a deployed FileRegistry contract.
type FileRegistryReader struct {
	client          *Client
	contractAddress common.Address
	codec           *FileRegistryCodec
}

// NewFileRegistryReader creates a reader for a deployed FileRegistry contract.
func NewFileRegistryReader(
	client *Client,
	contractAddress common.Address,
	codec *FileRegistryCodec,
) (*FileRegistryReader, error) {
	if client == nil {
		return nil, fmt.Errorf(
			"%w: ethereum client is nil",
			ErrInvalidArgument,
		)
	}

	if contractAddress == (common.Address{}) {
		return nil, fmt.Errorf(
			"%w: contract address is zero",
			ErrInvalidArgument,
		)
	}

	if codec == nil {
		return nil, fmt.Errorf(
			"%w: FileRegistry codec is nil",
			ErrInvalidArgument,
		)
	}

	return &FileRegistryReader{
		client:          client,
		contractAddress: contractAddress,
		codec:           codec,
	}, nil
}

// Exists checks whether a file fingerprint has been registered.
func (r *FileRegistryReader) Exists(
	ctx context.Context,
	digest common.Hash,
) (bool, error) {
	if ctx == nil {
		return false, fmt.Errorf(
			"%w: context is nil",
			ErrInvalidArgument,
		)
	}

	if r == nil {
		return false, fmt.Errorf(
			"%w: FileRegistry reader is nil",
			ErrInvalidArgument,
		)
	}

	if r.client == nil {
		return false, fmt.Errorf("%w: ethereum client is nil", ErrInvalidArgument)
	}

	if r.codec == nil {
		return false, fmt.Errorf("%w: FileRegistry codec is nil", ErrInvalidArgument)
	}

	if err := ctx.Err(); err != nil {
		return false, fmt.Errorf(
			"check file existence: %w",
			err,
		)
	}

	data, err := r.codec.PackExists(digest)
	if err != nil {
		return false, fmt.Errorf(
			"check file existence: %w",
			err,
		)
	}

	result, err := r.client.CallContract(
		ctx,
		r.contractAddress,
		data,
	)
	if err != nil {
		return false, fmt.Errorf(
			"check file existence: %w",
			err,
		)
	}

	exists, err := r.codec.UnpackExists(result)
	if err != nil {
		return false, fmt.Errorf(
			"check file existence: %w",
			err,
		)
	}

	return exists, nil
}

// GetRecord retrieves the registrant and registration timestamp for a digest.
//
// The method returns an error when the digest has not been registered.
func (r *FileRegistryReader) GetRecord(
	ctx context.Context,
	digest common.Hash,
) (FileRecord, error) {
	if ctx == nil {
		return FileRecord{}, fmt.Errorf(
			"%w: context is nil",
			ErrInvalidArgument,
		)
	}

	if r == nil {
		return FileRecord{}, fmt.Errorf(
			"%w: FileRegistry reader is nil",
			ErrInvalidArgument,
		)
	}

	if r.client == nil {
		return FileRecord{}, fmt.Errorf("%w: ethereum client is nil", ErrInvalidArgument)
	}

	if r.codec == nil {
		return FileRecord{}, fmt.Errorf("%w: FileRegistry codec is nil", ErrInvalidArgument)
	}

	if err := ctx.Err(); err != nil {
		return FileRecord{}, fmt.Errorf(
			"get file record: %w",
			err,
		)
	}

	data, err := r.codec.PackGetRecord(digest)
	if err != nil {
		return FileRecord{}, fmt.Errorf(
			"get file record: %w",
			err,
		)
	}

	result, err := r.client.CallContract(
		ctx,
		r.contractAddress,
		data,
	)
	if err != nil {
		return FileRecord{}, fmt.Errorf(
			"get file record: %w",
			err,
		)
	}

	registrant, timestamp, err := r.codec.UnpackGetRecord(result)
	if err != nil {
		return FileRecord{}, fmt.Errorf(
			"get file record: %w",
			err,
		)
	}

	return FileRecord{
		Registrant: registrant,
		Timestamp:  new(big.Int).Set(timestamp),
	}, nil
}
