package v4

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IGiverPositionManagerReader = (*GiverPositionManagerReader)(nil)

// IGiverPositionManagerReader is the read surface of IGiverPositionManager plus eth_call simulations of its actions.
type IGiverPositionManagerReader interface {
	IsSpokeRegistered(ctx context.Context, opts *bind.CallOptions, req *IsSpokeRegisteredRequest) (bool, error)
	GetRescueGuardian(ctx context.Context, opts *bind.CallOptions, req *PositionManagerRequest) (*types.Address, error)
	CallSupplyOnBehalfOf(ctx context.Context, opts *bind.CallOptions, req *SupplyOnBehalfOfRequest) (*ActionResult, error)
	CallRepayOnBehalfOf(ctx context.Context, opts *bind.CallOptions, req *RepayOnBehalfOfRequest) (*ActionResult, error)
}

// GiverPositionManagerReader reads an Aave V4 GiverPositionManager over a Client.
type GiverPositionManagerReader struct {
	c rpc.Client
}

func NewGiverPositionManagerReader(c rpc.Client) *GiverPositionManagerReader {
	return &GiverPositionManagerReader{
		c: c,
	}
}

// IsSpokeRegistered reports whether req.Contract accepts actions on req.Spoke.
func (r *GiverPositionManagerReader) IsSpokeRegistered(ctx context.Context, opts *bind.CallOptions, req *IsSpokeRegisteredRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("aavev4: isSpokeRegistered: %w", err)
	}

	calldata, err := EncodeIsSpokeRegistered(req.Spoke)
	if err != nil {
		return false, fmt.Errorf("aavev4: isSpokeRegistered: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("aavev4: isSpokeRegistered: %w", MapRevertError(err))
	}

	out, err := DecodeIsSpokeRegistered(data)
	if err != nil {
		return false, fmt.Errorf("aavev4: isSpokeRegistered: %w", err)
	}

	return out, nil
}

// GetRescueGuardian returns the account allowed to rescue tokens stuck in req.Contract.
func (r *GiverPositionManagerReader) GetRescueGuardian(ctx context.Context, opts *bind.CallOptions, req *PositionManagerRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: rescueGuardian: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeRescueGuardian())
	if err != nil {
		return nil, fmt.Errorf("aavev4: rescueGuardian: %w", MapRevertError(err))
	}

	out, err := DecodeRescueGuardian(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: rescueGuardian: %w", err)
	}

	return out, nil
}

// CallSupplyOnBehalfOf simulates supplyOnBehalfOf on req.Contract from opts.From, which is required, returning the shares and amount it would supply.
func (r *GiverPositionManagerReader) CallSupplyOnBehalfOf(ctx context.Context, opts *bind.CallOptions, req *SupplyOnBehalfOfRequest) (*ActionResult, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: callSupplyOnBehalfOf: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return nil, fmt.Errorf("aavev4: callSupplyOnBehalfOf: %w: opts.From is unset, and the position manager would act for the zero address", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("aavev4: callSupplyOnBehalfOf: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeSupplyOnBehalfOf(req.Spoke, req.ReserveID, req.Amount, req.OnBehalfOf)
	if err != nil {
		return nil, fmt.Errorf("aavev4: callSupplyOnBehalfOf: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev4: callSupplyOnBehalfOf: %w", MapRevertError(err))
	}

	out, err := DecodeSupplyOnBehalfOf(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: callSupplyOnBehalfOf: %w", err)
	}

	return out, nil
}

// CallRepayOnBehalfOf simulates repayOnBehalfOf on req.Contract from opts.From, which is required, returning the shares and amount it would repay.
func (r *GiverPositionManagerReader) CallRepayOnBehalfOf(ctx context.Context, opts *bind.CallOptions, req *RepayOnBehalfOfRequest) (*ActionResult, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: callRepayOnBehalfOf: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return nil, fmt.Errorf("aavev4: callRepayOnBehalfOf: %w: opts.From is unset, and the position manager would act for the zero address", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("aavev4: callRepayOnBehalfOf: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeRepayOnBehalfOf(req.Spoke, req.ReserveID, req.Amount, req.OnBehalfOf)
	if err != nil {
		return nil, fmt.Errorf("aavev4: callRepayOnBehalfOf: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev4: callRepayOnBehalfOf: %w", MapRevertError(err))
	}

	out, err := DecodeRepayOnBehalfOf(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: callRepayOnBehalfOf: %w", err)
	}

	return out, nil
}
