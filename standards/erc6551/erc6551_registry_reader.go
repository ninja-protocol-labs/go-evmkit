package erc6551

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IERC6551RegistryReader = (*ERC6551RegistryReader)(nil)

// IERC6551RegistryReader is the read surface of IERC6551Registry.
type IERC6551RegistryReader interface {
	Account(ctx context.Context, opts *bind.CallOptions, req *AccountRequest) (*types.Address, error)
	CallCreateAccount(ctx context.Context, opts *bind.CallOptions, req *AccountRequest) (*types.Address, error)
}

// ERC6551RegistryReader implements IERC6551RegistryReader over a Client.
type ERC6551RegistryReader struct {
	c rpc.Client
}

// NewERC6551RegistryReader returns an ERC6551RegistryReader calling contracts via c.
func NewERC6551RegistryReader(c rpc.Client) *ERC6551RegistryReader {
	return &ERC6551RegistryReader{
		c: c,
	}
}

// Account returns the address the registry computes for req.Binding, deployed or not.
func (r *ERC6551RegistryReader) Account(ctx context.Context, opts *bind.CallOptions, req *AccountRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc6551: account: %w", err)
	}

	calldata, err := EncodeAccount(req.Binding)
	if err != nil {
		return nil, fmt.Errorf("erc6551: account: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc6551: account: %w", MapRevertError(err))
	}

	a, err := DecodeAddress(data)
	if err != nil {
		return nil, fmt.Errorf("erc6551: account: %w", err)
	}
	return a, nil
}

// CallCreateAccount simulates createAccount and returns the account it would return, returning an existing account without deploying.
func (r *ERC6551RegistryReader) CallCreateAccount(ctx context.Context, opts *bind.CallOptions, req *AccountRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc6551: callCreateAccount: %w", err)
	}

	calldata, err := EncodeCreateAccount(req.Binding)
	if err != nil {
		return nil, fmt.Errorf("erc6551: callCreateAccount: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc6551: callCreateAccount: %w", MapRevertError(err))
	}

	a, err := DecodeAddress(data)
	if err != nil {
		return nil, fmt.Errorf("erc6551: callCreateAccount: %w", err)
	}
	return a, nil
}
