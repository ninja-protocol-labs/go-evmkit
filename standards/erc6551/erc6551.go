// Package erc6551 is a client for ERC-6551 token bound accounts: the singleton registry, IERC6551Account and IERC6551Executable.
package erc6551

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc1271"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
)

// RegistryAddress is the singleton registry every chain shares, deployed through Nick's factory.
var RegistryAddress = types.MustNewAddressFromHex("0x000000006551c19487814612e58FE06813775758")

// IERC6551Registry is implemented by *ERC6551.
type IERC6551Registry interface {
	Account(ctx context.Context, opts *bind.CallOptions, req *AccountRequest) (*types.Address, error)
	CallCreateAccount(ctx context.Context, opts *bind.CallOptions, req *AccountRequest) (*types.Address, error)

	CreateAccount(ctx context.Context, opts *bind.TransactOptions, req *AccountRequest) (core.Transaction, *types.Hash, error)
}

// IERC6551Account is implemented by *ERC6551; accounts must also answer ERC-165 and ERC-1271.
type IERC6551Account interface {
	erc165.IERC165
	erc1271.IERC1271

	Token(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*Token, error)
	State(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*big.Int, error)
	IsValidSigner(ctx context.Context, opts *bind.CallOptions, req *IsValidSignerRequest) (bool, error)
}

// IERC6551Executable is implemented by *ERC6551.
type IERC6551Executable interface {
	CallExecute(ctx context.Context, opts *bind.CallOptions, req *ExecuteRequest) ([]byte, error)

	Execute(ctx context.Context, opts *bind.TransactOptions, req *ExecuteRequest) (core.Transaction, *types.Hash, error)
}

var (
	_ IERC6551Registry   = (*ERC6551)(nil)
	_ IERC6551Account    = (*ERC6551)(nil)
	_ IERC6551Executable = (*ERC6551)(nil)
)

// ERC6551 calls any ERC-6551 registry or account over a Client; it holds no address.
type ERC6551 struct {
	*erc165.ERC165
	*erc1271.ERC1271
	c rpc.Client
}

// New returns an ERC6551 calling registries and accounts via cli.
func New(cli rpc.Client) *ERC6551 {
	return &ERC6551{
		ERC165:  erc165.New(cli),
		ERC1271: erc1271.New(cli),
		c:       cli,
	}
}

// Account returns the address the registry computes for req.Binding, deployed or not.
func (e *ERC6551) Account(ctx context.Context, opts *bind.CallOptions, req *AccountRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc6551: account: %w", err)
	}

	calldata, err := EncodeAccount(req.Binding)
	if err != nil {
		return nil, fmt.Errorf("erc6551: account: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc6551: account: %w", MapRevertError(err))
	}

	a, err := DecodeAddress(data)
	if err != nil {
		return nil, fmt.Errorf("erc6551: account: %w", err)
	}
	return a, nil
}

// CallCreateAccount simulates createAccount and returns the account it would return; an existing account is returned without deploying.
func (e *ERC6551) CallCreateAccount(ctx context.Context, opts *bind.CallOptions, req *AccountRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc6551: callCreateAccount: %w", err)
	}

	calldata, err := EncodeCreateAccount(req.Binding)
	if err != nil {
		return nil, fmt.Errorf("erc6551: callCreateAccount: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc6551: callCreateAccount: %w", MapRevertError(err))
	}

	a, err := DecodeAddress(data)
	if err != nil {
		return nil, fmt.Errorf("erc6551: callCreateAccount: %w", err)
	}
	return a, nil
}

// CreateAccount sends createAccount; it emits ERC6551AccountCreated only when it deploys.
func (e *ERC6551) CreateAccount(ctx context.Context, opts *bind.TransactOptions, req *AccountRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("erc6551: createAccount: %w", err)
	}

	calldata, err := EncodeCreateAccount(req.Binding)
	if err != nil {
		return nil, nil, fmt.Errorf("erc6551: createAccount: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("erc6551: createAccount: %w", MapRevertError(err))
	}
	return signed, hash, nil
}

// Token returns the token that owns the account req.Contract.
func (e *ERC6551) Token(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*Token, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc6551: token: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, EncodeToken())
	if err != nil {
		return nil, fmt.Errorf("erc6551: token: %w", MapRevertError(err))
	}

	t, err := DecodeToken(data)
	if err != nil {
		return nil, fmt.Errorf("erc6551: token: %w", err)
	}
	return t, nil
}

// State returns the account's state, which should change whenever the account does.
func (e *ERC6551) State(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc6551: state: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, EncodeState())
	if err != nil {
		return nil, fmt.Errorf("erc6551: state: %w", MapRevertError(err))
	}

	n, err := DecodeState(data)
	if err != nil {
		return nil, fmt.Errorf("erc6551: state: %w", err)
	}
	return n, nil
}

// IsValidSigner reports whether the account returns ValidSignerMagic for req.Signer; any other bytes4 is false.
func (e *ERC6551) IsValidSigner(ctx context.Context, opts *bind.CallOptions, req *IsValidSignerRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("erc6551: isValidSigner: %w", err)
	}

	calldata, err := EncodeIsValidSigner(req.Signer, req.Context)
	if err != nil {
		return false, fmt.Errorf("erc6551: isValidSigner: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("erc6551: isValidSigner: %w", MapRevertError(err))
	}

	magic, err := DecodeIsValidSigner(data)
	if err != nil {
		return false, fmt.Errorf("erc6551: isValidSigner: %w", err)
	}
	return magic == ValidSignerMagic, nil
}

// CallExecute simulates execute and returns what the operation returned; a failed operation's revert bubbles up unchanged.
func (e *ERC6551) CallExecute(ctx context.Context, opts *bind.CallOptions, req *ExecuteRequest) ([]byte, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc6551: callExecute: %w", err)
	}

	calldata, err := EncodeExecute(req.To, req.Value, req.Data, req.Operation)
	if err != nil {
		return nil, fmt.Errorf("erc6551: callExecute: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc6551: callExecute: %w", MapRevertError(err))
	}

	b, err := DecodeExecute(data)
	if err != nil {
		return nil, fmt.Errorf("erc6551: callExecute: %w", err)
	}
	return b, nil
}

// Execute sends execute from a valid signer; opts' value is the call's msg.value, separate from req.Value.
func (e *ERC6551) Execute(ctx context.Context, opts *bind.TransactOptions, req *ExecuteRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("erc6551: execute: %w", err)
	}

	calldata, err := EncodeExecute(req.To, req.Value, req.Data, req.Operation)
	if err != nil {
		return nil, nil, fmt.Errorf("erc6551: execute: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("erc6551: execute: %w", MapRevertError(err))
	}
	return signed, hash, nil
}
