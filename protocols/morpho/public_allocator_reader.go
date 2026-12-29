package morpho

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IPublicAllocatorReader = (*PublicAllocatorReader)(nil)

// IPublicAllocatorReader reads the Blue public allocator settings a reallocation must satisfy and simulates one.
type IPublicAllocatorReader interface {
	GetAbsoluteCap(ctx context.Context, opts *bind.CallOptions, req *PublicAllocatorMarketRequest) (*big.Int, error)
	CanPullFromMarket(ctx context.Context, opts *bind.CallOptions, req *PublicAllocatorMarketRequest) (bool, error)
	IsActiveAdapter(ctx context.Context, opts *bind.CallOptions, req *PublicAllocatorAdapterRequest) (bool, error)
	GetVaultData(ctx context.Context, opts *bind.CallOptions, req *PublicAllocatorVaultRequest) (*AllocatorVaultData, error)
	CallReallocate(ctx context.Context, opts *bind.CallOptions, req *PublicAllocationRequest) error
}

// PublicAllocatorReader reads a BluePublicAllocator over a Client.
type PublicAllocatorReader struct {
	c rpc.Client
}

func NewPublicAllocatorReader(c rpc.Client) *PublicAllocatorReader {
	return &PublicAllocatorReader{
		c: c,
	}
}

// GetAbsoluteCap returns absoluteCap(vault, id), the most the public allocator lets Vault hold in market ID; zero blocks allocations there.
func (r *PublicAllocatorReader) GetAbsoluteCap(ctx context.Context, opts *bind.CallOptions, req *PublicAllocatorMarketRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: absoluteCap: %w", err)
	}

	calldata, err := EncodePublicAllocatorAbsoluteCap(req.Vault, req.ID)
	if err != nil {
		return nil, fmt.Errorf("morpho: absoluteCap: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("morpho: absoluteCap: %w", MapRevertError(err))
	}

	out, err := DecodePublicAllocatorAbsoluteCap(data)
	if err != nil {
		return nil, fmt.Errorf("morpho: absoluteCap: %w", err)
	}

	return out, nil
}

// CanPullFromMarket returns canPullFromMarket(vault, id), whether a reallocation may deallocate Vault from market ID.
func (r *PublicAllocatorReader) CanPullFromMarket(ctx context.Context, opts *bind.CallOptions, req *PublicAllocatorMarketRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("morpho: canPullFromMarket: %w", err)
	}

	calldata, err := EncodePublicAllocatorCanPullFromMarket(req.Vault, req.ID)
	if err != nil {
		return false, fmt.Errorf("morpho: canPullFromMarket: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("morpho: canPullFromMarket: %w", MapRevertError(err))
	}

	out, err := DecodePublicAllocatorCanPullFromMarket(data)
	if err != nil {
		return false, fmt.Errorf("morpho: canPullFromMarket: %w", err)
	}

	return out, nil
}

// IsActiveAdapter returns isActiveAdapter(vault, adapter), whether reallocations may go through Adapter of Vault.
func (r *PublicAllocatorReader) IsActiveAdapter(ctx context.Context, opts *bind.CallOptions, req *PublicAllocatorAdapterRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("morpho: isActiveAdapter: %w", err)
	}

	calldata, err := EncodePublicAllocatorIsActiveAdapter(req.Vault, req.Adapter)
	if err != nil {
		return false, fmt.Errorf("morpho: isActiveAdapter: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("morpho: isActiveAdapter: %w", MapRevertError(err))
	}

	out, err := DecodePublicAllocatorIsActiveAdapter(data)
	if err != nil {
		return false, fmt.Errorf("morpho: isActiveAdapter: %w", err)
	}

	return out, nil
}

// GetVaultData returns vaultData(vault): whether idle assets can be allocated and the penalty every allocation must pass.
func (r *PublicAllocatorReader) GetVaultData(ctx context.Context, opts *bind.CallOptions, req *PublicAllocatorVaultRequest) (*AllocatorVaultData, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: vaultData: %w", err)
	}

	calldata, err := EncodePublicAllocatorVaultData(req.Vault)
	if err != nil {
		return nil, fmt.Errorf("morpho: vaultData: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("morpho: vaultData: %w", MapRevertError(err))
	}

	out, err := DecodePublicAllocatorVaultData(data)
	if err != nil {
		return nil, fmt.Errorf("morpho: vaultData: %w", err)
	}

	return out, nil
}

// CallReallocate simulates reallocate, or allocateFromIdle when req.Allocation.FromIdle, as opts.From, which pays the penalty in the loan token.
func (r *PublicAllocatorReader) CallReallocate(ctx context.Context, opts *bind.CallOptions, req *PublicAllocationRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("morpho: callReallocate: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return fmt.Errorf("morpho: callReallocate: %w: opts.From is unset, and the public allocator pulls the penalty from msg.sender", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return fmt.Errorf("morpho: callReallocate: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodePublicAllocatorReallocate(req.Allocation)
	if err != nil {
		return fmt.Errorf("morpho: callReallocate: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("morpho: callReallocate: %w", mapVaultV2RevertError(err))
	}

	return nil
}
