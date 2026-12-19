package erc3448

import (
	"bytes"
	"errors"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip1014"
)

var (
	runtimePrefix  = []byte{0x36, 0x3d, 0x3d, 0x37, 0x3d, 0x3d, 0x3d, 0x3d, 0x60, 0x36, 0x80, 0x38, 0x03, 0x80, 0x91, 0x36, 0x39, 0x36, 0x01, 0x3d, 0x73}
	runtimeSuffix  = []byte{0x5a, 0xf4, 0x3d, 0x3d, 0x93, 0x80, 0x3e, 0x60, 0x34, 0x57, 0xfd, 0x5b, 0xf3}
	creationPrefix = []byte{0x60, 0x0b, 0x38, 0x03, 0x80, 0x60, 0x0b, 0x3d, 0x39, 0x3d, 0xf3}
)

const (
	// RuntimeLength is the size of the MetaProxy code before the metadata and its length word.
	RuntimeLength = 54
	// MaxMetadataLength is the most metadata a MetaProxy can carry under EIP-170's 24,576-byte code limit.
	MaxMetadataLength = 24576 - RuntimeLength - 32
)

var (
	ErrInvalidTarget   = errors.New("invalid target")
	ErrMetadataTooLong = errors.New("metadata too long")
)

// EncodeRuntime returns a MetaProxy's deployed code: the 54-byte proxy to target, the metadata and its length as a uint256.
func EncodeRuntime(target *types.Address, metadata []byte) ([]byte, error) {
	if target.IsZero() {
		return nil, fmt.Errorf("erc3448: encodeRuntime: %w", ErrInvalidTarget)
	}
	if len(metadata) > MaxMetadataLength {
		return nil, fmt.Errorf("erc3448: encodeRuntime: %w: %d bytes", ErrMetadataTooLong, len(metadata))
	}

	code := make([]byte, 0, RuntimeLength+len(metadata)+32)
	code = append(code, runtimePrefix...)
	code = append(code, target.Bytes()...)
	code = append(code, runtimeSuffix...)
	code = append(code, metadata...)
	return append(code, new(big.Int).SetInt64(int64(len(metadata))).FillBytes(make([]byte, 32))...), nil
}

// ParseMetaProxy returns the target and metadata when code is a MetaProxy whose length word matches its metadata.
func ParseMetaProxy(code []byte) (*types.Address, []byte, bool) {
	if len(code) < RuntimeLength+32 || !bytes.HasPrefix(code, runtimePrefix) || !bytes.Equal(code[41:RuntimeLength], runtimeSuffix) {
		return nil, nil, false
	}
	size := len(code) - RuntimeLength - 32
	if new(big.Int).SetBytes(code[len(code)-32:]).Cmp(big.NewInt(int64(size))) != 0 {
		return nil, nil, false
	}
	return types.NewAddressFromBytes(code[21:41]), append([]byte{}, code[RuntimeLength:RuntimeLength+size]...), true
}

// CreationCode returns the init code MetaProxyFactory deploys: the 11-byte constructor followed by EncodeRuntime.
func CreationCode(target *types.Address, metadata []byte) ([]byte, error) {
	runtime, err := EncodeRuntime(target, metadata)
	if err != nil {
		return nil, fmt.Errorf("erc3448: creationCode: %w", err)
	}
	return append(append(make([]byte, 0, len(creationPrefix)+len(runtime)), creationPrefix...), runtime...), nil
}

// PredictDeterministicAddress returns where deployer's CREATE2 puts CreationCode(target, metadata) under salt, though the reference factory uses CREATE instead.
func PredictDeterministicAddress(target *types.Address, metadata []byte, salt [32]byte, deployer *types.Address) (*types.Address, error) {
	if deployer == nil {
		return nil, fmt.Errorf("erc3448: predictDeterministicAddress: %w: deployer is nil", bind.ErrInvalidRequest)
	}
	code, err := CreationCode(target, metadata)
	if err != nil {
		return nil, fmt.Errorf("erc3448: predictDeterministicAddress: %w", err)
	}
	return eip1014.Address(deployer, salt, code), nil
}
