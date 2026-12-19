package reverseregistraradapter

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IReverseRegistrarAdapterReader = (*ReverseRegistrarAdapterReader)(nil)

// IReverseRegistrarAdapterReader is the read surface of IReverseRegistrarAdapter.
type IReverseRegistrarAdapterReader interface {
	ReverseRegistrar(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Address, error)
	StandaloneHCAFactory(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Address, error)
	ContractNamer(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Address, error)
	IsContractNamer(ctx context.Context, opts *bind.CallOptions, req *NamerRequest) (bool, error)
	CallClaim(ctx context.Context, opts *bind.CallOptions, req *ClaimRequest) (*types.Hash, error)
	CallClaimWithHCA(ctx context.Context, opts *bind.CallOptions, req *ClaimRequest) (*types.Hash, error)
}

// ReverseRegistrarAdapterReader implements IReverseRegistrarAdapterReader over a Client.
type ReverseRegistrarAdapterReader struct {
	c rpc.Client
}

// NewReverseRegistrarAdapterReader returns a ReverseRegistrarAdapterReader calling contracts via c.
func NewReverseRegistrarAdapterReader(c rpc.Client) *ReverseRegistrarAdapterReader {
	return &ReverseRegistrarAdapterReader{
		c: c,
	}
}

// ReverseRegistrar returns the L1 ReverseRegistrar the adapter forwards to as a controller.
func (r *ReverseRegistrarAdapterReader) ReverseRegistrar(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("reverseregistraradapter: reverseRegistrar: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeReverseRegistrar())
	if err != nil {
		return nil, fmt.Errorf("reverseregistraradapter: reverseRegistrar: %w", MapRevertError(err))
	}

	return DecodeAddress(raw)
}

// StandaloneHCAFactory returns the factory whose certified HCA owners claimWithHCA trusts.
func (r *ReverseRegistrarAdapterReader) StandaloneHCAFactory(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("reverseregistraradapter: standaloneHCAFactory: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeStandaloneHCAFactory())
	if err != nil {
		return nil, fmt.Errorf("reverseregistraradapter: standaloneHCAFactory: %w", MapRevertError(err))
	}

	return DecodeAddress(raw)
}

// ContractNamer returns the namer isContractNamer delegates to.
func (r *ReverseRegistrarAdapterReader) ContractNamer(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("reverseregistraradapter: contractNamer: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeContractNamer())
	if err != nil {
		return nil, fmt.Errorf("reverseregistraradapter: contractNamer: %w", MapRevertError(err))
	}

	return DecodeAddress(raw)
}

// IsContractNamer reports whether req.Namer may name the adapter itself, as decided by its ContractNamer.
func (r *ReverseRegistrarAdapterReader) IsContractNamer(ctx context.Context, opts *bind.CallOptions, req *NamerRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("reverseregistraradapter: isContractNamer: %w", err)
	}

	calldata, err := EncodeIsContractNamer(req.Namer)
	if err != nil {
		return false, fmt.Errorf("reverseregistraradapter: isContractNamer: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("reverseregistraradapter: isContractNamer: %w", MapRevertError(err))
	}

	return DecodeIsContractNamer(raw)
}

// CallClaim simulates Claim with eth_call from opts.From, which should be the namer, and returns the reverse node.
func (r *ReverseRegistrarAdapterReader) CallClaim(ctx context.Context, opts *bind.CallOptions, req *ClaimRequest) (*types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("reverseregistraradapter: callClaim: %w", err)
	}

	calldata, err := EncodeClaim(req.Account, req.Resolver)
	if err != nil {
		return nil, fmt.Errorf("reverseregistraradapter: callClaim: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("reverseregistraradapter: callClaim: %w", MapRevertError(err))
	}

	return DecodeNode(raw)
}

// CallClaimWithHCA simulates ClaimWithHCA with eth_call from opts.From, which must be the HCA, and returns the reverse node.
func (r *ReverseRegistrarAdapterReader) CallClaimWithHCA(ctx context.Context, opts *bind.CallOptions, req *ClaimRequest) (*types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("reverseregistraradapter: callClaimWithHCA: %w", err)
	}

	calldata, err := EncodeClaimWithHCA(req.Account, req.Resolver)
	if err != nil {
		return nil, fmt.Errorf("reverseregistraradapter: callClaimWithHCA: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("reverseregistraradapter: callClaimWithHCA: %w", MapRevertError(err))
	}

	return DecodeNode(raw)
}
