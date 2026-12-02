package ethereum

import (
	"crypto/ecdsa"
	"errors"
	"fmt"
	"strings"

	"github.com/ethereum/go-ethereum/common"
	gethcrypto "github.com/ethereum/go-ethereum/crypto"
)

var ErrInvalidPrivateKey = errors.New("invalid private key")

type Account struct {
	privateKey *ecdsa.PrivateKey
	address    common.Address
}

func NewAccount(privateKeyHex string) (*Account, error) {
	privateKeyHex = strings.TrimSpace(privateKeyHex)

	if privateKeyHex == "" {
		return nil, fmt.Errorf("%w: private key is empty", ErrInvalidPrivateKey)
	}

	privateKeyHex = strings.TrimPrefix(privateKeyHex, "0x")
	privateKeyHex = strings.TrimPrefix(privateKeyHex, "0X")

	privateKey, err := gethcrypto.HexToECDSA(privateKeyHex)
	if err != nil {
		return nil, fmt.Errorf("%w: decode hexadecimal private key: %v", ErrInvalidPrivateKey, err)
	}

	publicKey, ok := privateKey.Public().(*ecdsa.PublicKey)
	if !ok {
		return nil, fmt.Errorf("%w: derive public key", ErrInvalidPrivateKey)
	}

	address := gethcrypto.PubkeyToAddress(*publicKey)

	return &Account{
		privateKey: privateKey,
		address:    address,
	}, nil
}

func (a *Account) Address() common.Address {
	if a == nil {
		return common.Address{}
	}

	return a.address
}
