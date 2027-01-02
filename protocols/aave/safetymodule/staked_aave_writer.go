package safetymodule

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IStakedAaveWriter = (*StakedAaveWriter)(nil)

// IStakedAaveWriter is the stkAAVE-only write surface of IStakedAaveV3.
type IStakedAaveWriter interface {
	ClaimRewardsAndStake(ctx context.Context, opts *bind.TransactOptions, req *ClaimRewardsRequest) (core.Transaction, error)
}

// StakedAaveWriter implements IStakedAaveWriter over a Client.
type StakedAaveWriter struct {
	c rpc.Client
}

// NewStakedAaveWriter returns a StakedAaveWriter calling contracts via c.
func NewStakedAaveWriter(c rpc.Client) *StakedAaveWriter {
	return &StakedAaveWriter{
		c: c,
	}
}

// ClaimRewardsAndStake claims up to req.Amount of opts.Signer's AAVE rewards and stakes them for req.To, a no-op when none are owed.
func (w *StakedAaveWriter) ClaimRewardsAndStake(ctx context.Context, opts *bind.TransactOptions, req *ClaimRewardsRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("safetymodule: claimRewardsAndStake: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("safetymodule: claimRewardsAndStake: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeClaimRewardsAndStake(req.To, req.Amount)
	if err != nil {
		return nil, fmt.Errorf("safetymodule: claimRewardsAndStake: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("safetymodule: claimRewardsAndStake: %w", MapRevertError(err))
	}

	return signed, nil
}
