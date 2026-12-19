package erc6551

import (
	"bytes"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip1014"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip1167"
)

// creationPrefix is the registry's 10-byte constructor that returns the 173-byte account runtime.
var creationPrefix = []byte{0x3d, 0x60, 0xad, 0x80, 0x60, 0x0a, 0x3d, 0x39, 0x81, 0xf3}

// AccountRuntimeLength is the size of every account the registry deploys: the 45-byte minimal proxy and four 32-byte words.
const AccountRuntimeLength = eip1167.RuntimeLength + 128

// Runtime returns the account's deployed code: an ERC-1167 proxy to Implementation followed by salt, chainId, tokenContract and tokenId.
func (b *Binding) Runtime() ([]byte, error) {
	if err := b.Validate(); err != nil {
		return nil, fmt.Errorf("erc6551: runtime: %w", err)
	}

	args := make([]byte, 128)
	copy(args[:32], b.Salt[:])
	b.ChainID.FillBytes(args[32:64])
	copy(args[76:96], b.TokenContract.Bytes())
	b.TokenID.FillBytes(args[96:])
	code, err := eip1167.EncodeRuntime(b.Implementation, args)
	if err != nil {
		return nil, fmt.Errorf("erc6551: runtime: %w", err)
	}
	return code, nil
}

// CreationCode returns the init code the registry hands to CREATE2.
func (b *Binding) CreationCode() ([]byte, error) {
	runtime, err := b.Runtime()
	if err != nil {
		return nil, err
	}
	return append(append(make([]byte, 0, len(creationPrefix)+len(runtime)), creationPrefix...), runtime...), nil
}

// Address returns the account the registry at registry derives for b, as its account function does.
func (b *Binding) Address(registry *types.Address) (*types.Address, error) {
	if registry == nil {
		return nil, fmt.Errorf("erc6551: address: %w: registry is nil", bind.ErrInvalidRequest)
	}

	code, err := b.CreationCode()
	if err != nil {
		return nil, err
	}
	return eip1014.Address(registry, b.Salt, code), nil
}

// ParseBinding reads a deployed account's code back into its Binding, with ok false for code the registry did not lay out.
func ParseBinding(code []byte) (*Binding, bool) {
	implementation, args, ok := eip1167.ParseClone(code)
	if !ok || len(args) != 128 || !bytes.Equal(args[64:76], make([]byte, 12)) {
		return nil, false
	}
	return NewBinding(implementation, [32]byte(args[:32]), new(big.Int).SetBytes(args[32:64]), types.NewAddressFromBytes(args[76:96]), new(big.Int).SetBytes(args[96:])), true
}
