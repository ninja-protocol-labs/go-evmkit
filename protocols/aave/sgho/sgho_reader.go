package sgho

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ ISGhoReader = (*SGhoReader)(nil)

// ISGhoReader is the sGho read surface beyond ERC-4626 and ERC-2612, with a Call* simulation of DepositWithPermit.
type ISGhoReader interface {
	GHO(ctx context.Context, opts *bind.CallOptions, req *SGhoRequest) (*types.Address, error)
	MaxSafeRate(ctx context.Context, opts *bind.CallOptions, req *SGhoRequest) (*big.Int, error)
	Revision(ctx context.Context, opts *bind.CallOptions, req *SGhoRequest) (uint64, error)
	TargetRate(ctx context.Context, opts *bind.CallOptions, req *SGhoRequest) (*big.Int, error)
	PendingTargetRate(ctx context.Context, opts *bind.CallOptions, req *SGhoRequest) (*PendingTargetRate, error)
	SupplyCap(ctx context.Context, opts *bind.CallOptions, req *SGhoRequest) (*big.Int, error)
	YieldIndex(ctx context.Context, opts *bind.CallOptions, req *SGhoRequest) (*big.Int, error)
	LastUpdate(ctx context.Context, opts *bind.CallOptions, req *SGhoRequest) (*big.Int, error)
	Paused(ctx context.Context, opts *bind.CallOptions, req *SGhoRequest) (bool, error)
	CallDepositWithPermit(ctx context.Context, opts *bind.CallOptions, req *DepositWithPermitRequest) (*big.Int, error)
}

// SGhoReader implements ISGhoReader over a Client.
type SGhoReader struct {
	c rpc.Client
}

// NewSGhoReader returns an SGhoReader calling contracts via c.
func NewSGhoReader(c rpc.Client) *SGhoReader {
	return &SGhoReader{
		c: c,
	}
}

// GHO returns the vault's asset, the GHO token.
func (r *SGhoReader) GHO(ctx context.Context, opts *bind.CallOptions, req *SGhoRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("sgho: gho: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeGHO())
	if err != nil {
		return nil, fmt.Errorf("sgho: gho: %w", MapRevertError(err))
	}

	out, err := DecodeGHO(data)
	if err != nil {
		return nil, fmt.Errorf("sgho: gho: %w", err)
	}

	return out, nil
}

// MaxSafeRate returns the highest target rate governance can set, in basis points.
func (r *SGhoReader) MaxSafeRate(ctx context.Context, opts *bind.CallOptions, req *SGhoRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("sgho: maxSafeRate: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeMaxSafeRate())
	if err != nil {
		return nil, fmt.Errorf("sgho: maxSafeRate: %w", MapRevertError(err))
	}

	out, err := DecodeMaxSafeRate(data)
	if err != nil {
		return nil, fmt.Errorf("sgho: maxSafeRate: %w", err)
	}

	return out, nil
}

// Revision returns the implementation's initializer revision.
func (r *SGhoReader) Revision(ctx context.Context, opts *bind.CallOptions, req *SGhoRequest) (uint64, error) {
	if err := req.Validate(); err != nil {
		return 0, fmt.Errorf("sgho: revision: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeRevision())
	if err != nil {
		return 0, fmt.Errorf("sgho: revision: %w", MapRevertError(err))
	}

	out, err := DecodeRevision(data)
	if err != nil {
		return 0, fmt.Errorf("sgho: revision: %w", err)
	}

	return out, nil
}

// TargetRate returns the annual rate in basis points the yield index compounds at every second, counting a scheduled rate already due.
func (r *SGhoReader) TargetRate(ctx context.Context, opts *bind.CallOptions, req *SGhoRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("sgho: targetRate: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeTargetRate())
	if err != nil {
		return nil, fmt.Errorf("sgho: targetRate: %w", MapRevertError(err))
	}

	out, err := DecodeTargetRate(data)
	if err != nil {
		return nil, fmt.Errorf("sgho: targetRate: %w", err)
	}

	return out, nil
}

// PendingTargetRate returns the scheduled rate change that is not yet effective, zero when there is none.
func (r *SGhoReader) PendingTargetRate(ctx context.Context, opts *bind.CallOptions, req *SGhoRequest) (*PendingTargetRate, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("sgho: pendingTargetRate: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodePendingTargetRate())
	if err != nil {
		return nil, fmt.Errorf("sgho: pendingTargetRate: %w", MapRevertError(err))
	}

	out, err := DecodePendingTargetRate(data)
	if err != nil {
		return nil, fmt.Errorf("sgho: pendingTargetRate: %w", err)
	}

	return out, nil
}

// SupplyCap returns the cap on total assets in whole GHO, not wei, which MaxDeposit already applies.
func (r *SGhoReader) SupplyCap(ctx context.Context, opts *bind.CallOptions, req *SGhoRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("sgho: supplyCap: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeSupplyCap())
	if err != nil {
		return nil, fmt.Errorf("sgho: supplyCap: %w", MapRevertError(err))
	}

	out, err := DecodeSupplyCap(data)
	if err != nil {
		return nil, fmt.Errorf("sgho: supplyCap: %w", err)
	}

	return out, nil
}

// YieldIndex returns the ray yield index at the last checkpoint, which YieldCheckpoint.IndexAt carries forward.
func (r *SGhoReader) YieldIndex(ctx context.Context, opts *bind.CallOptions, req *SGhoRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("sgho: yieldIndex: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeYieldIndex())
	if err != nil {
		return nil, fmt.Errorf("sgho: yieldIndex: %w", MapRevertError(err))
	}

	out, err := DecodeYieldIndex(data)
	if err != nil {
		return nil, fmt.Errorf("sgho: yieldIndex: %w", err)
	}

	return out, nil
}

// LastUpdate returns the timestamp of the last yield checkpoint.
func (r *SGhoReader) LastUpdate(ctx context.Context, opts *bind.CallOptions, req *SGhoRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("sgho: lastUpdate: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeLastUpdate())
	if err != nil {
		return nil, fmt.Errorf("sgho: lastUpdate: %w", MapRevertError(err))
	}

	out, err := DecodeLastUpdate(data)
	if err != nil {
		return nil, fmt.Errorf("sgho: lastUpdate: %w", err)
	}

	return out, nil
}

// Paused reports whether the vault is paused, which stops transfers, deposits and redeems.
func (r *SGhoReader) Paused(ctx context.Context, opts *bind.CallOptions, req *SGhoRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("sgho: paused: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodePaused())
	if err != nil {
		return false, fmt.Errorf("sgho: paused: %w", MapRevertError(err))
	}

	out, err := DecodePaused(data)
	if err != nil {
		return false, fmt.Errorf("sgho: paused: %w", err)
	}

	return out, nil
}

// CallDepositWithPermit simulates DepositWithPermit and returns the shares it would mint.
func (r *SGhoReader) CallDepositWithPermit(ctx context.Context, opts *bind.CallOptions, req *DepositWithPermitRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("sgho: callDepositWithPermit: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return nil, fmt.Errorf("sgho: callDepositWithPermit: %w: opts.From is unset, and the permit signer and payer must be the sender", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("sgho: callDepositWithPermit: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeDepositWithPermit(req.Assets, req.Receiver, req.Deadline, req.Signature)
	if err != nil {
		return nil, fmt.Errorf("sgho: callDepositWithPermit: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("sgho: callDepositWithPermit: %w", MapRevertError(err))
	}

	out, err := DecodeDepositWithPermit(data)
	if err != nil {
		return nil, fmt.Errorf("sgho: callDepositWithPermit: %w", err)
	}

	return out, nil
}
