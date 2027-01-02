package safetymodule

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IStakedAaveReader = (*StakedAaveReader)(nil)

// IStakedAaveReader is the stkAAVE-only read surface of IStakedAaveV3.
type IStakedAaveReader interface {
	CallClaimRewardsAndStake(ctx context.Context, opts *bind.CallOptions, req *ClaimRewardsRequest) (*big.Int, error)
}

// StakedAaveReader implements IStakedAaveReader over a Client.
type StakedAaveReader struct {
	c rpc.Client
}

// NewStakedAaveReader returns a StakedAaveReader calling contracts via c.
func NewStakedAaveReader(c rpc.Client) *StakedAaveReader {
	return &StakedAaveReader{
		c: c,
	}
}

// CallClaimRewardsAndStake simulates ClaimRewardsAndStake and returns the rewards it would restake, zero when none are owed.
func (r *StakedAaveReader) CallClaimRewardsAndStake(ctx context.Context, opts *bind.CallOptions, req *ClaimRewardsRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("safetymodule: callClaimRewardsAndStake: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return nil, fmt.Errorf("safetymodule: callClaimRewardsAndStake: %w: opts.From is unset, and the zero address holds no rewards to restake", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("safetymodule: callClaimRewardsAndStake: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeClaimRewardsAndStake(req.To, req.Amount)
	if err != nil {
		return nil, fmt.Errorf("safetymodule: callClaimRewardsAndStake: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("safetymodule: callClaimRewardsAndStake: %w", MapRevertError(err))
	}

	out, err := DecodeClaimRewardsAndStake(data)
	if err != nil {
		return nil, fmt.Errorf("safetymodule: callClaimRewardsAndStake: %w", err)
	}

	return out, nil
}
