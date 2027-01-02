package kinetiq

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IStakingAccountant = (*StakingAccountant)(nil)

// IStakingAccountant is the StakingAccountant read surface: the HYPE and kHYPE conversions and the totals behind the rate.
type IStakingAccountant interface {
	HYPEToKHYPE(ctx context.Context, opts *bind.CallOptions, req *AmountRequest) (*big.Int, error)
	KHYPEToHYPE(ctx context.Context, opts *bind.CallOptions, req *AmountRequest) (*big.Int, error)
	AccountantTotalStaked(ctx context.Context, opts *bind.CallOptions, req *StakingAccountantRequest) (*big.Int, error)
	AccountantTotalClaimed(ctx context.Context, opts *bind.CallOptions, req *StakingAccountantRequest) (*big.Int, error)
	TotalRewards(ctx context.Context, opts *bind.CallOptions, req *StakingAccountantRequest) (*big.Int, error)
	TotalSlashing(ctx context.Context, opts *bind.CallOptions, req *StakingAccountantRequest) (*big.Int, error)
}

// StakingAccountant implements IStakingAccountant over a Client.
type StakingAccountant struct {
	c rpc.Client
}

// NewStakingAccountant returns a StakingAccountant calling contracts via c.
func NewStakingAccountant(c rpc.Client) *StakingAccountant {
	return &StakingAccountant{
		c: c,
	}
}

// HYPEToKHYPE returns the kHYPE that Amount HYPE mints at the current rate.
func (r *StakingAccountant) HYPEToKHYPE(ctx context.Context, opts *bind.CallOptions, req *AmountRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("kinetiq: hYPEToKHYPE: %w", err)
	}

	calldata, err := EncodeHYPEToKHYPE(req.Amount)
	if err != nil {
		return nil, fmt.Errorf("kinetiq: hYPEToKHYPE: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("kinetiq: hYPEToKHYPE: %w", MapRevertError(err))
	}

	out, err := DecodeHYPEToKHYPE(data)
	if err != nil {
		return nil, fmt.Errorf("kinetiq: hYPEToKHYPE: %w", err)
	}

	return out, nil
}

// KHYPEToHYPE returns the HYPE that Amount kHYPE is worth at the current rate.
func (r *StakingAccountant) KHYPEToHYPE(ctx context.Context, opts *bind.CallOptions, req *AmountRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("kinetiq: kHYPEToHYPE: %w", err)
	}

	calldata, err := EncodeKHYPEToHYPE(req.Amount)
	if err != nil {
		return nil, fmt.Errorf("kinetiq: kHYPEToHYPE: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("kinetiq: kHYPEToHYPE: %w", MapRevertError(err))
	}

	out, err := DecodeKHYPEToHYPE(data)
	if err != nil {
		return nil, fmt.Errorf("kinetiq: kHYPEToHYPE: %w", err)
	}

	return out, nil
}

// AccountantTotalStaked returns the HYPE staked across the authorized managers.
func (r *StakingAccountant) AccountantTotalStaked(ctx context.Context, opts *bind.CallOptions, req *StakingAccountantRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("kinetiq: accountantTotalStaked: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeAccountantTotalStaked())
	if err != nil {
		return nil, fmt.Errorf("kinetiq: accountantTotalStaked: %w", MapRevertError(err))
	}

	out, err := DecodeAccountantTotalStaked(data)
	if err != nil {
		return nil, fmt.Errorf("kinetiq: accountantTotalStaked: %w", err)
	}

	return out, nil
}

// AccountantTotalClaimed returns the HYPE claimed across the authorized managers.
func (r *StakingAccountant) AccountantTotalClaimed(ctx context.Context, opts *bind.CallOptions, req *StakingAccountantRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("kinetiq: accountantTotalClaimed: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeAccountantTotalClaimed())
	if err != nil {
		return nil, fmt.Errorf("kinetiq: accountantTotalClaimed: %w", MapRevertError(err))
	}

	out, err := DecodeAccountantTotalClaimed(data)
	if err != nil {
		return nil, fmt.Errorf("kinetiq: accountantTotalClaimed: %w", err)
	}

	return out, nil
}

// TotalRewards returns the validator rewards credited to stakers.
func (r *StakingAccountant) TotalRewards(ctx context.Context, opts *bind.CallOptions, req *StakingAccountantRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("kinetiq: totalRewards: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeTotalRewards())
	if err != nil {
		return nil, fmt.Errorf("kinetiq: totalRewards: %w", MapRevertError(err))
	}

	out, err := DecodeTotalRewards(data)
	if err != nil {
		return nil, fmt.Errorf("kinetiq: totalRewards: %w", err)
	}

	return out, nil
}

// TotalSlashing returns the slashing debited from stakers.
func (r *StakingAccountant) TotalSlashing(ctx context.Context, opts *bind.CallOptions, req *StakingAccountantRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("kinetiq: totalSlashing: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeTotalSlashing())
	if err != nil {
		return nil, fmt.Errorf("kinetiq: totalSlashing: %w", MapRevertError(err))
	}

	out, err := DecodeTotalSlashing(data)
	if err != nil {
		return nil, fmt.Errorf("kinetiq: totalSlashing: %w", err)
	}

	return out, nil
}
