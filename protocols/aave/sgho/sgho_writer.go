package sgho

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ ISGhoWriter = (*SGhoWriter)(nil)

// ISGhoWriter is the sGho write surface beyond ERC-4626 and ERC-2612.
type ISGhoWriter interface {
	DepositWithPermit(ctx context.Context, opts *bind.TransactOptions, req *DepositWithPermitRequest) (core.Transaction, error)
}

// SGhoWriter implements ISGhoWriter over a Client.
type SGhoWriter struct {
	c rpc.Client
}

// NewSGhoWriter returns an SGhoWriter calling contracts via c.
func NewSGhoWriter(c rpc.Client) *SGhoWriter {
	return &SGhoWriter{
		c: c,
	}
}

// DepositWithPermit deposits req.Assets of GHO for req.Receiver with a permit instead of an approve, ignoring a failed permit so it then reverts on the allowance.
func (w *SGhoWriter) DepositWithPermit(ctx context.Context, opts *bind.TransactOptions, req *DepositWithPermitRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("sgho: depositWithPermit: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("sgho: depositWithPermit: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeDepositWithPermit(req.Assets, req.Receiver, req.Deadline, req.Signature)
	if err != nil {
		return nil, fmt.Errorf("sgho: depositWithPermit: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("sgho: depositWithPermit: %w", MapRevertError(err))
	}

	return signed, nil
}
