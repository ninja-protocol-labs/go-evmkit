package v4

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IGiverPositionManagerWriter = (*GiverPositionManagerWriter)(nil)

// IGiverPositionManagerWriter sends IGiverPositionManager's actions, which need the Giver approved as onBehalfOf's position manager on the Spoke.
type IGiverPositionManagerWriter interface {
	SupplyOnBehalfOf(ctx context.Context, opts *bind.TransactOptions, req *SupplyOnBehalfOfRequest) (core.Transaction, error)
	RepayOnBehalfOf(ctx context.Context, opts *bind.TransactOptions, req *RepayOnBehalfOfRequest) (core.Transaction, error)
	SetSelfAsUserPositionManagerWithSig(ctx context.Context, opts *bind.TransactOptions, req *SetSelfAsUserPositionManagerWithSigRequest) (core.Transaction, error)
}

// GiverPositionManagerWriter signs and sends GiverPositionManager transactions over a Client.
type GiverPositionManagerWriter struct {
	c rpc.Client
}

func NewGiverPositionManagerWriter(c rpc.Client) *GiverPositionManagerWriter {
	return &GiverPositionManagerWriter{
		c: c,
	}
}

// SupplyOnBehalfOf pulls req.Amount of the reserve underlying from opts.Signer, which must have approved req.Contract, into req.OnBehalfOf's supply on req.Spoke.
func (w *GiverPositionManagerWriter) SupplyOnBehalfOf(ctx context.Context, opts *bind.TransactOptions, req *SupplyOnBehalfOfRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: supplyOnBehalfOf: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("aavev4: supplyOnBehalfOf: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeSupplyOnBehalfOf(req.Spoke, req.ReserveID, req.Amount, req.OnBehalfOf)
	if err != nil {
		return nil, fmt.Errorf("aavev4: supplyOnBehalfOf: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev4: supplyOnBehalfOf: %w", MapRevertError(err))
	}

	return signed, nil
}

// RepayOnBehalfOf repays up to req.Amount of req.OnBehalfOf's debt on req.Spoke from opts.Signer, which must have approved req.Contract, capped at the open debt.
func (w *GiverPositionManagerWriter) RepayOnBehalfOf(ctx context.Context, opts *bind.TransactOptions, req *RepayOnBehalfOfRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: repayOnBehalfOf: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("aavev4: repayOnBehalfOf: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeRepayOnBehalfOf(req.Spoke, req.ReserveID, req.Amount, req.OnBehalfOf)
	if err != nil {
		return nil, fmt.Errorf("aavev4: repayOnBehalfOf: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev4: repayOnBehalfOf: %w", MapRevertError(err))
	}

	return signed, nil
}

// SetSelfAsUserPositionManagerWithSig sends setSelfAsUserPositionManagerWithSig on req.Contract, which swallows a failing Spoke call, so read IsPositionManager afterwards.
func (w *GiverPositionManagerWriter) SetSelfAsUserPositionManagerWithSig(ctx context.Context, opts *bind.TransactOptions, req *SetSelfAsUserPositionManagerWithSigRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: setSelfAsUserPositionManagerWithSig: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("aavev4: setSelfAsUserPositionManagerWithSig: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeSetSelfAsUserPositionManagerWithSig(req.Spoke, req.OnBehalfOf, req.Approve, req.Nonce, req.Deadline, req.Signature)
	if err != nil {
		return nil, fmt.Errorf("aavev4: setSelfAsUserPositionManagerWithSig: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev4: setSelfAsUserPositionManagerWithSig: %w", MapRevertError(err))
	}

	return signed, nil
}
