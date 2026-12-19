package defaultreverseregistraradapter

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IDefaultReverseRegistrarAdapterReader = (*DefaultReverseRegistrarAdapterReader)(nil)

// IDefaultReverseRegistrarAdapterReader is the read surface of IDefaultReverseRegistrarAdapter.
type IDefaultReverseRegistrarAdapterReader interface {
	DefaultReverseRegistrar(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Address, error)
	StandaloneHCAFactory(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Address, error)
	ContractNamer(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Address, error)
	IsContractNamer(ctx context.Context, opts *bind.CallOptions, req *NamerRequest) (bool, error)
	CallSetName(ctx context.Context, opts *bind.CallOptions, req *SetNameRequest) error
	CallSetNameWithHCA(ctx context.Context, opts *bind.CallOptions, req *SetNameRequest) error
}

// DefaultReverseRegistrarAdapterReader implements IDefaultReverseRegistrarAdapterReader over a Client.
type DefaultReverseRegistrarAdapterReader struct {
	c rpc.Client
}

// NewDefaultReverseRegistrarAdapterReader returns a DefaultReverseRegistrarAdapterReader calling contracts via c.
func NewDefaultReverseRegistrarAdapterReader(c rpc.Client) *DefaultReverseRegistrarAdapterReader {
	return &DefaultReverseRegistrarAdapterReader{
		c: c,
	}
}

// DefaultReverseRegistrar returns the DefaultReverseRegistrar the adapter forwards to as a controller.
func (r *DefaultReverseRegistrarAdapterReader) DefaultReverseRegistrar(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("defaultreverseregistraradapter: defaultReverseRegistrar: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeDefaultReverseRegistrar())
	if err != nil {
		return nil, fmt.Errorf("defaultreverseregistraradapter: defaultReverseRegistrar: %w", MapRevertError(err))
	}

	return DecodeAddress(raw)
}

// StandaloneHCAFactory returns the factory whose certified HCA owners setNameWithHCA trusts.
func (r *DefaultReverseRegistrarAdapterReader) StandaloneHCAFactory(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("defaultreverseregistraradapter: standaloneHCAFactory: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeStandaloneHCAFactory())
	if err != nil {
		return nil, fmt.Errorf("defaultreverseregistraradapter: standaloneHCAFactory: %w", MapRevertError(err))
	}

	return DecodeAddress(raw)
}

// ContractNamer returns the namer isContractNamer delegates to.
func (r *DefaultReverseRegistrarAdapterReader) ContractNamer(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("defaultreverseregistraradapter: contractNamer: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeContractNamer())
	if err != nil {
		return nil, fmt.Errorf("defaultreverseregistraradapter: contractNamer: %w", MapRevertError(err))
	}

	return DecodeAddress(raw)
}

// IsContractNamer reports whether req.Namer may name the adapter itself, as decided by its ContractNamer.
func (r *DefaultReverseRegistrarAdapterReader) IsContractNamer(ctx context.Context, opts *bind.CallOptions, req *NamerRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("defaultreverseregistraradapter: isContractNamer: %w", err)
	}

	calldata, err := EncodeIsContractNamer(req.Namer)
	if err != nil {
		return false, fmt.Errorf("defaultreverseregistraradapter: isContractNamer: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("defaultreverseregistraradapter: isContractNamer: %w", MapRevertError(err))
	}

	return DecodeIsContractNamer(raw)
}

// CallSetName simulates SetName with eth_call from opts.From, which should be the namer.
func (r *DefaultReverseRegistrarAdapterReader) CallSetName(ctx context.Context, opts *bind.CallOptions, req *SetNameRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("defaultreverseregistraradapter: callSetName: %w", err)
	}

	calldata, err := EncodeSetName(req.Account, req.Name)
	if err != nil {
		return fmt.Errorf("defaultreverseregistraradapter: callSetName: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("defaultreverseregistraradapter: callSetName: %w", MapRevertError(err))
	}
	return nil
}

// CallSetNameWithHCA simulates SetNameWithHCA with eth_call from opts.From, which must be the HCA.
func (r *DefaultReverseRegistrarAdapterReader) CallSetNameWithHCA(ctx context.Context, opts *bind.CallOptions, req *SetNameRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("defaultreverseregistraradapter: callSetNameWithHCA: %w", err)
	}

	calldata, err := EncodeSetNameWithHCA(req.Account, req.Name)
	if err != nil {
		return fmt.Errorf("defaultreverseregistraradapter: callSetNameWithHCA: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("defaultreverseregistraradapter: callSetNameWithHCA: %w", MapRevertError(err))
	}
	return nil
}
