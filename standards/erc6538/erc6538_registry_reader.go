package erc6538

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IERC6538RegistryReader = (*ERC6538RegistryReader)(nil)

// IERC6538RegistryReader is the read surface of IERC6538Registry.
type IERC6538RegistryReader interface {
	StealthMetaAddressOf(ctx context.Context, opts *bind.CallOptions, req *StealthMetaAddressOfRequest) ([]byte, error)
	NonceOf(ctx context.Context, opts *bind.CallOptions, req *NonceOfRequest) (*big.Int, error)
	DomainSeparator(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Hash, error)
	EntryTypeHash(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Hash, error)
	CallRegisterKeys(ctx context.Context, opts *bind.CallOptions, req *RegisterKeysRequest) error
	CallRegisterKeysOnBehalf(ctx context.Context, opts *bind.CallOptions, req *RegisterKeysOnBehalfRequest) error
	CallIncrementNonce(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) error
}

// ERC6538RegistryReader implements IERC6538RegistryReader over a Client.
type ERC6538RegistryReader struct {
	c rpc.Client
}

// NewERC6538RegistryReader returns an ERC6538RegistryReader calling contracts via c.
func NewERC6538RegistryReader(c rpc.Client) *ERC6538RegistryReader {
	return &ERC6538RegistryReader{
		c: c,
	}
}

// StealthMetaAddressOf returns what req.Registrant registered under req.SchemeID, empty if nothing.
func (r *ERC6538RegistryReader) StealthMetaAddressOf(ctx context.Context, opts *bind.CallOptions, req *StealthMetaAddressOfRequest) ([]byte, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc6538: stealthMetaAddressOf: %w", err)
	}

	calldata, err := EncodeStealthMetaAddressOf(req.Registrant, req.SchemeID)
	if err != nil {
		return nil, fmt.Errorf("erc6538: stealthMetaAddressOf: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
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
func (r *ERC6538RegistryReader) NonceOf(ctx context.Context, opts *bind.CallOptions, req *NonceOfRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc6538: nonceOf: %w", err)
	}

	calldata, err := EncodeNonceOf(req.Registrant)
	if err != nil {
		return nil, fmt.Errorf("erc6538: nonceOf: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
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
func (r *ERC6538RegistryReader) DomainSeparator(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc6538: domainSeparator: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeDomainSeparator())
	if err != nil {
		return nil, fmt.Errorf("erc6538: domainSeparator: %w", MapRevertError(err))
	}

	h, err := DecodeBytes32(data)
	if err != nil {
		return nil, fmt.Errorf("erc6538: domainSeparator: %w", err)
	}
	return h, nil
}

// EntryTypeHash returns ERC6538REGISTRY_ENTRY_TYPE_HASH, which equals RegistryEntryTypehash on a conforming registry.
func (r *ERC6538RegistryReader) EntryTypeHash(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc6538: entryTypeHash: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeEntryTypeHash())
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
func (r *ERC6538RegistryReader) CallRegisterKeys(ctx context.Context, opts *bind.CallOptions, req *RegisterKeysRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("erc6538: callRegisterKeys: %w", err)
	}

	calldata, err := EncodeRegisterKeys(req.SchemeID, req.StealthMetaAddress)
	if err != nil {
		return fmt.Errorf("erc6538: callRegisterKeys: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("erc6538: callRegisterKeys: %w", MapRevertError(err))
	}
	return nil
}

// CallRegisterKeysOnBehalf simulates registerKeysOnBehalf.
func (r *ERC6538RegistryReader) CallRegisterKeysOnBehalf(ctx context.Context, opts *bind.CallOptions, req *RegisterKeysOnBehalfRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("erc6538: callRegisterKeysOnBehalf: %w", err)
	}

	calldata, err := EncodeRegisterKeysOnBehalf(req.Registrant, req.SchemeID, req.Signature, req.StealthMetaAddress)
	if err != nil {
		return fmt.Errorf("erc6538: callRegisterKeysOnBehalf: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("erc6538: callRegisterKeysOnBehalf: %w", MapRevertError(err))
	}
	return nil
}

// CallIncrementNonce simulates incrementNonce.
func (r *ERC6538RegistryReader) CallIncrementNonce(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("erc6538: callIncrementNonce: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeIncrementNonce()); err != nil {
		return fmt.Errorf("erc6538: callIncrementNonce: %w", MapRevertError(err))
	}
	return nil
}
