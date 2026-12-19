package eip1167

import (
	"bytes"
	"errors"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip1014"
)

var (
	runtimePrefix  = []byte{0x36, 0x3d, 0x3d, 0x37, 0x3d, 0x3d, 0x3d, 0x36, 0x3d, 0x73}
	runtimeSuffix  = []byte{0x5a, 0xf4, 0x3d, 0x82, 0x80, 0x3e, 0x90, 0x3d, 0x91, 0x60, 0x2b, 0x57, 0xfd, 0x5b, 0xf3}
	creationPrefix = []byte{0x3d, 0x60, 0x2d, 0x80, 0x60, 0x0a, 0x3d, 0x39, 0x81, 0xf3}
	argsPrefix     = []byte{0x3d, 0x81, 0x60, 0x0a, 0x3d, 0x39, 0xf3}
)

const (
	// RuntimeLength is the size of a minimal proxy's runtime code, before any immutable args.
	RuntimeLength = 45
	// MaxArgsLength is the most immutable args a clone can carry under EIP-170's 24,576-byte code limit.
	MaxArgsLength = 24576 - RuntimeLength
)

var (
	ErrInvalidImplementation = errors.New("invalid implementation")
	ErrArgsTooLong           = errors.New("immutable args too long")
)

// EncodeRuntime returns a clone's runtime code: the 45-byte minimal proxy for implementation, followed by args.
func EncodeRuntime(implementation *types.Address, args []byte) ([]byte, error) {
	if implementation.IsZero() {
		return nil, fmt.Errorf("eip1167: encodeRuntime: %w", ErrInvalidImplementation)
	}
	if len(args) > MaxArgsLength {
		return nil, fmt.Errorf("eip1167: encodeRuntime: %w: %d bytes", ErrArgsTooLong, len(args))
	}

	code := make([]byte, 0, RuntimeLength+len(args))
	code = append(code, runtimePrefix...)
	code = append(code, implementation.Bytes()...)
	code = append(code, runtimeSuffix...)
	return append(code, args...), nil
}

// ParseClone returns the implementation and immutable args when code is a minimal proxy, with or without args.
func ParseClone(code []byte) (*types.Address, []byte, bool) {
	if len(code) < RuntimeLength || !bytes.HasPrefix(code, runtimePrefix) || !bytes.Equal(code[30:RuntimeLength], runtimeSuffix) {
		return nil, nil, false
	}
	return types.NewAddressFromBytes(code[10:30]), append([]byte{}, code[RuntimeLength:]...), true
}

// CreationCode returns the init code OpenZeppelin Clones.clone and cloneDeterministic deploy.
func CreationCode(implementation *types.Address) ([]byte, error) {
	runtime, err := EncodeRuntime(implementation, nil)
	if err != nil {
		return nil, fmt.Errorf("eip1167: creationCode: %w", err)
	}
	return append(append([]byte{}, creationPrefix...), runtime...), nil
}

// CreationCodeWithImmutableArgs returns the init code OpenZeppelin Clones.cloneWithImmutableArgs deploys, which differs from CreationCode even for empty args.
func CreationCodeWithImmutableArgs(implementation *types.Address, args []byte) ([]byte, error) {
	runtime, err := EncodeRuntime(implementation, args)
	if err != nil {
		return nil, fmt.Errorf("eip1167: creationCodeWithImmutableArgs: %w", err)
	}
	size := len(runtime)
	code := make([]byte, 0, 3+len(argsPrefix)+size)
	code = append(code, 0x61, byte(size>>8), byte(size))
	code = append(code, argsPrefix...)
	return append(code, runtime...), nil
}

// PredictDeterministicAddress returns where deployer's CREATE2 puts CreationCode(implementation) under salt, as Clones.predictDeterministicAddress.
func PredictDeterministicAddress(implementation *types.Address, salt [32]byte, deployer *types.Address) (*types.Address, error) {
	code, err := CreationCode(implementation)
	if err != nil {
		return nil, fmt.Errorf("eip1167: predictDeterministicAddress: %w", err)
	}
	return eip1014.Address(deployer, salt, code), nil
}

// PredictDeterministicAddressWithImmutableArgs is PredictDeterministicAddress for CreationCodeWithImmutableArgs.
func PredictDeterministicAddressWithImmutableArgs(implementation *types.Address, args []byte, salt [32]byte, deployer *types.Address) (*types.Address, error) {
	code, err := CreationCodeWithImmutableArgs(implementation, args)
	if err != nil {
		return nil, fmt.Errorf("eip1167: predictDeterministicAddressWithImmutableArgs: %w", err)
	}
	return eip1014.Address(deployer, salt, code), nil
}
