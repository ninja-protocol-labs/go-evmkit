// Package erc6538 is a client for the ERC-6538 stealth meta-address registry; parse what it stores with erc5564.NewMetaAddressFromBytes.
package erc6538

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

// IERC6538Registry is implemented by *ERC6538.
type IERC6538Registry interface {
	StealthMetaAddressOf(ctx context.Context, opts *bind.CallOptions, req *StealthMetaAddressOfRequest) ([]byte, error)
	NonceOf(ctx context.Context, opts *bind.CallOptions, req *NonceOfRequest) (*big.Int, error)
	DomainSeparator(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Hash, error)
	EntryTypeHash(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Hash, error)
	CallRegisterKeys(ctx context.Context, opts *bind.CallOptions, req *RegisterKeysRequest) error
	CallRegisterKeysOnBehalf(ctx context.Context, opts *bind.CallOptions, req *RegisterKeysOnBehalfRequest) error
	CallIncrementNonce(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) error

	RegisterKeys(ctx context.Context, opts *bind.TransactOptions, req *RegisterKeysRequest) (core.Transaction, *types.Hash, error)
	RegisterKeysOnBehalf(ctx context.Context, opts *bind.TransactOptions, req *RegisterKeysOnBehalfRequest) (core.Transaction, *types.Hash, error)
	IncrementNonce(ctx context.Context, opts *bind.TransactOptions, req *ContractRequest) (core.Transaction, *types.Hash, error)
}

var _ IERC6538Registry = (*ERC6538)(nil)

// ERC6538 calls any ERC-6538 registry over a Client; it holds no address.
type ERC6538 struct {
	c rpc.Client
}

// New returns an ERC6538 calling registries via cli.
func New(cli rpc.Client) *ERC6538 {
	return &ERC6538{
		c: cli,
	}
}

// StealthMetaAddressOf returns what req.Registrant registered under req.SchemeID, empty if nothing.
func (e *ERC6538) StealthMetaAddressOf(ctx context.Context, opts *bind.CallOptions, req *StealthMetaAddressOfRequest) ([]byte, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc6538: stealthMetaAddressOf: %w", err)
	}

	calldata, err := EncodeStealthMetaAddressOf(req.Registrant, req.SchemeID)
	if err != nil {
		return nil, fmt.Errorf("erc6538: stealthMetaAddressOf: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc6538: stealthMetaAddressOf: %w", MapRevertError(err))
	}

	b, err := DecodeStealthMetaAddressOf(data)
	if err != nil {
		return nil, fmt.Errorf("erc6538: stealthMetaAddressOf: %w", err)
	}
	return b, nil
}

// NonceOf returns the nonce req.Registrant's next RegistryEntry must carry.
func (e *ERC6538) NonceOf(ctx context.Context, opts *bind.CallOptions, req *NonceOfRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc6538: nonceOf: %w", err)
	}

	calldata, err := EncodeNonceOf(req.Registrant)
	if err != nil {
		return nil, fmt.Errorf("erc6538: nonceOf: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc6538: nonceOf: %w", MapRevertError(err))
	}

	n, err := DecodeNonceOf(data)
	if err != nil {
		return nil, fmt.Errorf("erc6538: nonceOf: %w", err)
	}
	return n, nil
}

// DomainSeparator returns the registry's EIP-712 domain separator.
func (e *ERC6538) DomainSeparator(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc6538: domainSeparator: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, EncodeDomainSeparator())
	if err != nil {
		return nil, fmt.Errorf("erc6538: domainSeparator: %w", MapRevertError(err))
	}

	h, err := DecodeBytes32(data)
	if err != nil {
		return nil, fmt.Errorf("erc6538: domainSeparator: %w", err)
	}
	return h, nil
}

// EntryTypeHash returns ERC6538REGISTRY_ENTRY_TYPE_HASH; it equals RegistryEntryTypehash on a conforming registry.
func (e *ERC6538) EntryTypeHash(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc6538: entryTypeHash: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, EncodeEntryTypeHash())
	if err != nil {
		return nil, fmt.Errorf("erc6538: entryTypeHash: %w", MapRevertError(err))
	}

	h, err := DecodeBytes32(data)
	if err != nil {
		return nil, fmt.Errorf("erc6538: entryTypeHash: %w", err)
	}
	return h, nil
}

// CallRegisterKeys simulates registerKeys.
func (e *ERC6538) CallRegisterKeys(ctx context.Context, opts *bind.CallOptions, req *RegisterKeysRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("erc6538: callRegisterKeys: %w", err)
	}

	calldata, err := EncodeRegisterKeys(req.SchemeID, req.StealthMetaAddress)
	if err != nil {
		return fmt.Errorf("erc6538: callRegisterKeys: %w", err)
	}

	if _, err := bind.Call(ctx, e.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("erc6538: callRegisterKeys: %w", MapRevertError(err))
	}
	return nil
}

// CallRegisterKeysOnBehalf simulates registerKeysOnBehalf.
func (e *ERC6538) CallRegisterKeysOnBehalf(ctx context.Context, opts *bind.CallOptions, req *RegisterKeysOnBehalfRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("erc6538: callRegisterKeysOnBehalf: %w", err)
	}

	calldata, err := EncodeRegisterKeysOnBehalf(req.Registrant, req.SchemeID, req.Signature, req.StealthMetaAddress)
	if err != nil {
		return fmt.Errorf("erc6538: callRegisterKeysOnBehalf: %w", err)
	}

	if _, err := bind.Call(ctx, e.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("erc6538: callRegisterKeysOnBehalf: %w", MapRevertError(err))
	}
	return nil
}

// CallIncrementNonce simulates incrementNonce.
func (e *ERC6538) CallIncrementNonce(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("erc6538: callIncrementNonce: %w", err)
	}

	if _, err := bind.Call(ctx, e.c, opts, req.Contract, EncodeIncrementNonce()); err != nil {
		return fmt.Errorf("erc6538: callIncrementNonce: %w", MapRevertError(err))
	}
	return nil
}

// RegisterKeys sends registerKeys, registering the sender's stealth meta-address.
func (e *ERC6538) RegisterKeys(ctx context.Context, opts *bind.TransactOptions, req *RegisterKeysRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("erc6538: registerKeys: %w", err)
	}

	calldata, err := EncodeRegisterKeys(req.SchemeID, req.StealthMetaAddress)
	if err != nil {
		return nil, nil, fmt.Errorf("erc6538: registerKeys: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("erc6538: registerKeys: %w", MapRevertError(err))
	}
	return signed, hash, nil
}

// RegisterKeysOnBehalf sends registerKeysOnBehalf, which consumes the registrant's nonce.
func (e *ERC6538) RegisterKeysOnBehalf(ctx context.Context, opts *bind.TransactOptions, req *RegisterKeysOnBehalfRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("erc6538: registerKeysOnBehalf: %w", err)
	}

	calldata, err := EncodeRegisterKeysOnBehalf(req.Registrant, req.SchemeID, req.Signature, req.StealthMetaAddress)
	if err != nil {
		return nil, nil, fmt.Errorf("erc6538: registerKeysOnBehalf: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("erc6538: registerKeysOnBehalf: %w", MapRevertError(err))
	}
	return signed, hash, nil
}

// IncrementNonce sends incrementNonce, voiding the sender's outstanding signatures.
func (e *ERC6538) IncrementNonce(ctx context.Context, opts *bind.TransactOptions, req *ContractRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("erc6538: incrementNonce: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, e.c, opts, req.Contract, EncodeIncrementNonce())
	if err != nil {
		return signed, nil, fmt.Errorf("erc6538: incrementNonce: %w", MapRevertError(err))
	}
	return signed, hash, nil
}
