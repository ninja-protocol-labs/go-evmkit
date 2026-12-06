// Package defaultreverseregistraradapter is a client for ENS v2's DefaultReverseRegistrarAdapter, which sets default.reverse names for contracts and HCAs through the DefaultReverseRegistrar.
package defaultreverseregistraradapter

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
)

// IDefaultReverseRegistrarAdapter mirrors IDefaultReverseRegistrarAdapter plus its IContractNamer, HCAAuthorizer and ERC-165 surface.
type IDefaultReverseRegistrarAdapter interface {
	erc165.IERC165

	DefaultReverseRegistrar(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Address, error)
	StandaloneHCAFactory(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Address, error)
	ContractNamer(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Address, error)
	IsContractNamer(ctx context.Context, opts *bind.CallOptions, req *NamerRequest) (bool, error)
	CallSetName(ctx context.Context, opts *bind.CallOptions, req *SetNameRequest) error
	CallSetNameWithHCA(ctx context.Context, opts *bind.CallOptions, req *SetNameRequest) error

	SetName(ctx context.Context, opts *bind.TransactOptions, req *SetNameRequest) (core.Transaction, *types.Hash, error)
	SetNameWithHCA(ctx context.Context, opts *bind.TransactOptions, req *SetNameRequest) (core.Transaction, *types.Hash, error)
}

var _ IDefaultReverseRegistrarAdapter = (*DefaultReverseRegistrarAdapter)(nil)

// DefaultReverseRegistrarAdapter calls any DefaultReverseRegistrarAdapter over a Client; it holds no contract address.
type DefaultReverseRegistrarAdapter struct {
	*erc165.ERC165

	c rpc.Client
}

// New returns a DefaultReverseRegistrarAdapter calling deployments via cli.
func New(cli rpc.Client) *DefaultReverseRegistrarAdapter {
	return &DefaultReverseRegistrarAdapter{
		ERC165: erc165.New(cli),
		c:      cli,
	}
}

// DefaultReverseRegistrar returns the DefaultReverseRegistrar the adapter forwards to as a controller.
func (a *DefaultReverseRegistrarAdapter) DefaultReverseRegistrar(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("defaultreverseregistraradapter: defaultReverseRegistrar: %w", err)
	}

	raw, err := bind.Call(ctx, a.c, opts, req.Contract, EncodeDefaultReverseRegistrar())
	if err != nil {
		return nil, fmt.Errorf("defaultreverseregistraradapter: defaultReverseRegistrar: %w", MapRevertError(err))
	}

	return DecodeAddress(raw)
}

// StandaloneHCAFactory returns the factory whose certified HCA owners setNameWithHCA trusts.
func (a *DefaultReverseRegistrarAdapter) StandaloneHCAFactory(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("defaultreverseregistraradapter: standaloneHCAFactory: %w", err)
	}

	raw, err := bind.Call(ctx, a.c, opts, req.Contract, EncodeStandaloneHCAFactory())
	if err != nil {
		return nil, fmt.Errorf("defaultreverseregistraradapter: standaloneHCAFactory: %w", MapRevertError(err))
	}

	return DecodeAddress(raw)
}

// ContractNamer returns the namer isContractNamer delegates to.
func (a *DefaultReverseRegistrarAdapter) ContractNamer(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("defaultreverseregistraradapter: contractNamer: %w", err)
	}

	raw, err := bind.Call(ctx, a.c, opts, req.Contract, EncodeContractNamer())
	if err != nil {
		return nil, fmt.Errorf("defaultreverseregistraradapter: contractNamer: %w", MapRevertError(err))
	}

	return DecodeAddress(raw)
}

// IsContractNamer reports whether req.Namer may name the adapter itself, as decided by its ContractNamer.
func (a *DefaultReverseRegistrarAdapter) IsContractNamer(ctx context.Context, opts *bind.CallOptions, req *NamerRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("defaultreverseregistraradapter: isContractNamer: %w", err)
	}

	calldata, err := EncodeIsContractNamer(req.Namer)
	if err != nil {
		return false, fmt.Errorf("defaultreverseregistraradapter: isContractNamer: %w", err)
	}

	raw, err := bind.Call(ctx, a.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("defaultreverseregistraradapter: isContractNamer: %w", MapRevertError(err))
	}

	return DecodeIsContractNamer(raw)
}

// CallSetName simulates SetName with eth_call; set opts.From to the namer.
func (a *DefaultReverseRegistrarAdapter) CallSetName(ctx context.Context, opts *bind.CallOptions, req *SetNameRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("defaultreverseregistraradapter: callSetName: %w", err)
	}

	calldata, err := EncodeSetName(req.Account, req.Name)
	if err != nil {
		return fmt.Errorf("defaultreverseregistraradapter: callSetName: %w", err)
	}

	if _, err := bind.Call(ctx, a.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("defaultreverseregistraradapter: callSetName: %w", MapRevertError(err))
	}
	return nil
}

// CallSetNameWithHCA simulates SetNameWithHCA with eth_call; opts.From must be the HCA.
func (a *DefaultReverseRegistrarAdapter) CallSetNameWithHCA(ctx context.Context, opts *bind.CallOptions, req *SetNameRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("defaultreverseregistraradapter: callSetNameWithHCA: %w", err)
	}

	calldata, err := EncodeSetNameWithHCA(req.Account, req.Name)
	if err != nil {
		return fmt.Errorf("defaultreverseregistraradapter: callSetNameWithHCA: %w", err)
	}

	if _, err := bind.Call(ctx, a.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("defaultreverseregistraradapter: callSetNameWithHCA: %w", MapRevertError(err))
	}
	return nil
}

// SetName sets req.Account's default.reverse name; the sender must be the account, its Ownable owner or an approved contract namer.
func (a *DefaultReverseRegistrarAdapter) SetName(ctx context.Context, opts *bind.TransactOptions, req *SetNameRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("defaultreverseregistraradapter: setName: %w", err)
	}

	calldata, err := EncodeSetName(req.Account, req.Name)
	if err != nil {
		return nil, nil, fmt.Errorf("defaultreverseregistraradapter: setName: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, a.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("defaultreverseregistraradapter: setName: %w", MapRevertError(err))
	}

	return signed, hash, nil
}

// SetNameWithHCA sets req.Account's default.reverse name; the sender must be an HCA the factory certified for req.Account.
func (a *DefaultReverseRegistrarAdapter) SetNameWithHCA(ctx context.Context, opts *bind.TransactOptions, req *SetNameRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("defaultreverseregistraradapter: setNameWithHCA: %w", err)
	}

	calldata, err := EncodeSetNameWithHCA(req.Account, req.Name)
	if err != nil {
		return nil, nil, fmt.Errorf("defaultreverseregistraradapter: setNameWithHCA: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, a.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("defaultreverseregistraradapter: setNameWithHCA: %w", MapRevertError(err))
	}

	return signed, hash, nil
}
