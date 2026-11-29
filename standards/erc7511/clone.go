package erc7511

import (
	"bytes"
	"errors"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip1014"
)

var (
	runtimePrefix  = []byte{0x36, 0x5f, 0x5f, 0x37, 0x5f, 0x5f, 0x36, 0x5f, 0x73}
	runtimeSuffix  = []byte{0x5a, 0xf4, 0x3d, 0x5f, 0x5f, 0x3e, 0x5f, 0x3d, 0x91, 0x60, 0x2a, 0x57, 0xfd, 0x5b, 0xf3}
	creationPrefix = []byte{0x60, 0x2c, 0x80, 0x60, 0x09, 0x5f, 0x39, 0x5f, 0xf3}
)

const (
	// RuntimeLength is the size of an ERC-7511 proxy's runtime code.
	RuntimeLength = 44
	// CreationLength is the size of its minimal creation code.
	CreationLength = 53
)

var ErrInvalidImplementation = errors.New("invalid implementation")

// EncodeRuntime returns the 44-byte ERC-7511 runtime code delegating to implementation.
func EncodeRuntime(implementation *types.Address) ([]byte, error) {
	if implementation.IsZero() {
		return nil, fmt.Errorf("erc7511: encodeRuntime: %w", ErrInvalidImplementation)
	}

	code := make([]byte, 0, RuntimeLength)
	code = append(code, runtimePrefix...)
	code = append(code, implementation.Bytes()...)
	return append(code, runtimeSuffix...), nil
}

// ParseClone returns the implementation when code is exactly an ERC-7511 proxy.
func ParseClone(code []byte) (*types.Address, bool) {
	if len(code) != RuntimeLength || !bytes.HasPrefix(code, runtimePrefix) || !bytes.HasSuffix(code, runtimeSuffix) {
		return nil, false
	}
	return types.NewAddressFromBytes(code[len(runtimePrefix) : len(runtimePrefix)+types.AddressLength]), true
}

// CreationCode returns the 53-byte minimal creation code from ERC-7511.
func CreationCode(implementation *types.Address) ([]byte, error) {
	runtime, err := EncodeRuntime(implementation)
	if err != nil {
		return nil, fmt.Errorf("erc7511: creationCode: %w", err)
	}
	return append(append([]byte{}, creationPrefix...), runtime...), nil
}

// PredictDeterministicAddress returns where deployer's CREATE2 puts CreationCode(implementation) under salt.
func PredictDeterministicAddress(implementation *types.Address, salt [32]byte, deployer *types.Address) (*types.Address, error) {
	code, err := CreationCode(implementation)
	if err != nil {
		return nil, fmt.Errorf("erc7511: predictDeterministicAddress: %w", err)
	}
	return eip1014.Address(deployer, salt, code), nil
}
