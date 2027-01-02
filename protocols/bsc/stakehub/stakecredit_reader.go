package stakehub

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IStakeCreditReader = (*StakeCreditReader)(nil)

// IStakeCreditReader is the StakeCredit read surface beyond ERC-20: pooled BNB, share conversions and the unbond queue.
type IStakeCreditReader interface {
	ClaimableUnbondRequest(ctx context.Context, opts *bind.CallOptions, req *DelegatorRequest) (*big.Int, error)
	PooledBNB(ctx context.Context, opts *bind.CallOptions, req *DelegatorRequest) (*big.Int, error)
	PooledBNBByShares(ctx context.Context, opts *bind.CallOptions, req *SharesRequest) (*big.Int, error)
	SharesByPooledBNB(ctx context.Context, opts *bind.CallOptions, req *PooledBNBRequest) (*big.Int, error)
	LockedBNBs(ctx context.Context, opts *bind.CallOptions, req *LockedBNBsRequest) (*big.Int, error)
	PendingUnbondRequest(ctx context.Context, opts *bind.CallOptions, req *DelegatorRequest) (*big.Int, error)
	RewardRecord(ctx context.Context, opts *bind.CallOptions, req *RecordRequest) (*big.Int, error)
	TotalPooledBNB(ctx context.Context, opts *bind.CallOptions, req *StakeCreditRequest) (*big.Int, error)
	TotalPooledBNBRecord(ctx context.Context, opts *bind.CallOptions, req *RecordRequest) (*big.Int, error)
	UnbondRequest(ctx context.Context, opts *bind.CallOptions, req *UnbondRequestAtRequest) (*UnbondRequest, error)
	UnbondSequence(ctx context.Context, opts *bind.CallOptions, req *DelegatorRequest) (*big.Int, error)
	Validator(ctx context.Context, opts *bind.CallOptions, req *StakeCreditRequest) (*types.Address, error)
}

// StakeCreditReader implements IStakeCreditReader over a Client.
type StakeCreditReader struct {
	c rpc.Client
}

// NewStakeCreditReader returns a StakeCreditReader calling contracts via c.
func NewStakeCreditReader(c rpc.Client) *StakeCreditReader {
	return &StakeCreditReader{
		c: c,
	}
}

// ClaimableUnbondRequest returns the number of the delegator's unbond requests already unlocked, counted from the oldest.
func (r *StakeCreditReader) ClaimableUnbondRequest(ctx context.Context, opts *bind.CallOptions, req *DelegatorRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakehub: claimableUnbondRequest: %w", err)
	}

	calldata, err := EncodeClaimableUnbondRequest(req.Delegator)
	if err != nil {
		return nil, fmt.Errorf("stakehub: claimableUnbondRequest: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("stakehub: claimableUnbondRequest: %w", MapRevertError(err))
	}

	out, err := DecodeClaimableUnbondRequest(data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: claimableUnbondRequest: %w", err)
	}

	return out, nil
}

// PooledBNB returns the BNB the delegator's shares are worth now.
func (r *StakeCreditReader) PooledBNB(ctx context.Context, opts *bind.CallOptions, req *DelegatorRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakehub: pooledBNB: %w", err)
	}

	calldata, err := EncodePooledBNB(req.Delegator)
	if err != nil {
		return nil, fmt.Errorf("stakehub: pooledBNB: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("stakehub: pooledBNB: %w", MapRevertError(err))
	}

	out, err := DecodePooledBNB(data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: pooledBNB: %w", err)
	}

	return out, nil
}

// PooledBNBByShares returns the BNB the shares are worth now, rounded down.
func (r *StakeCreditReader) PooledBNBByShares(ctx context.Context, opts *bind.CallOptions, req *SharesRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakehub: pooledBNBByShares: %w", err)
	}

	calldata, err := EncodePooledBNBByShares(req.Shares)
	if err != nil {
		return nil, fmt.Errorf("stakehub: pooledBNBByShares: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("stakehub: pooledBNBByShares: %w", MapRevertError(err))
	}

	out, err := DecodePooledBNBByShares(data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: pooledBNBByShares: %w", err)
	}

	return out, nil
}

// SharesByPooledBNB returns the shares the BNB amount buys now, rounded down.
func (r *StakeCreditReader) SharesByPooledBNB(ctx context.Context, opts *bind.CallOptions, req *PooledBNBRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakehub: sharesByPooledBNB: %w", err)
	}

	calldata, err := EncodeSharesByPooledBNB(req.Amount)
	if err != nil {
		return nil, fmt.Errorf("stakehub: sharesByPooledBNB: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("stakehub: sharesByPooledBNB: %w", MapRevertError(err))
	}

	out, err := DecodeSharesByPooledBNB(data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: sharesByPooledBNB: %w", err)
	}

	return out, nil
}

// LockedBNBs returns the BNB locked in the delegator's first unbond requests, unlocked or not.
func (r *StakeCreditReader) LockedBNBs(ctx context.Context, opts *bind.CallOptions, req *LockedBNBsRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakehub: lockedBNBs: %w", err)
	}

	calldata, err := EncodeLockedBNBs(req.Delegator, req.Number)
	if err != nil {
		return nil, fmt.Errorf("stakehub: lockedBNBs: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("stakehub: lockedBNBs: %w", MapRevertError(err))
	}

	out, err := DecodeLockedBNBs(data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: lockedBNBs: %w", err)
	}

	return out, nil
}

// PendingUnbondRequest returns the number of unbond requests in the delegator's queue, unlocked or not.
func (r *StakeCreditReader) PendingUnbondRequest(ctx context.Context, opts *bind.CallOptions, req *DelegatorRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakehub: pendingUnbondRequest: %w", err)
	}

	calldata, err := EncodePendingUnbondRequest(req.Delegator)
	if err != nil {
		return nil, fmt.Errorf("stakehub: pendingUnbondRequest: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("stakehub: pendingUnbondRequest: %w", MapRevertError(err))
	}

	out, err := DecodePendingUnbondRequest(data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: pendingUnbondRequest: %w", err)
	}

	return out, nil
}

// RewardRecord returns the delegator reward received on the indexed day.
func (r *StakeCreditReader) RewardRecord(ctx context.Context, opts *bind.CallOptions, req *RecordRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakehub: rewardRecord: %w", err)
	}

	calldata, err := EncodeRewardRecord(req.Index)
	if err != nil {
		return nil, fmt.Errorf("stakehub: rewardRecord: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("stakehub: rewardRecord: %w", MapRevertError(err))
	}

	out, err := DecodeRewardRecord(data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: rewardRecord: %w", err)
	}

	return out, nil
}

// TotalPooledBNB returns the BNB backing all shares, rewards included.
func (r *StakeCreditReader) TotalPooledBNB(ctx context.Context, opts *bind.CallOptions, req *StakeCreditRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakehub: totalPooledBNB: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeTotalPooledBNB())
	if err != nil {
		return nil, fmt.Errorf("stakehub: totalPooledBNB: %w", MapRevertError(err))
	}

	out, err := DecodeTotalPooledBNB(data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: totalPooledBNB: %w", err)
	}

	return out, nil
}

// TotalPooledBNBRecord returns the pooled BNB before the indexed day's reward.
func (r *StakeCreditReader) TotalPooledBNBRecord(ctx context.Context, opts *bind.CallOptions, req *RecordRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakehub: totalPooledBNBRecord: %w", err)
	}

	calldata, err := EncodeTotalPooledBNBRecord(req.Index)
	if err != nil {
		return nil, fmt.Errorf("stakehub: totalPooledBNBRecord: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("stakehub: totalPooledBNBRecord: %w", MapRevertError(err))
	}

	out, err := DecodeTotalPooledBNBRecord(data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: totalPooledBNBRecord: %w", err)
	}

	return out, nil
}

// UnbondRequest returns the shares, BNB and unlock time of one queued unbond request.
func (r *StakeCreditReader) UnbondRequest(ctx context.Context, opts *bind.CallOptions, req *UnbondRequestAtRequest) (*UnbondRequest, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakehub: unbondRequest: %w", err)
	}

	calldata, err := EncodeUnbondRequest(req.Delegator, req.Index)
	if err != nil {
		return nil, fmt.Errorf("stakehub: unbondRequest: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("stakehub: unbondRequest: %w", MapRevertError(err))
	}

	out, err := DecodeUnbondRequest(data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: unbondRequest: %w", err)
	}

	return out, nil
}

// UnbondSequence returns the number of unbond requests the delegator ever made.
func (r *StakeCreditReader) UnbondSequence(ctx context.Context, opts *bind.CallOptions, req *DelegatorRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakehub: unbondSequence: %w", err)
	}

	calldata, err := EncodeUnbondSequence(req.Delegator)
	if err != nil {
		return nil, fmt.Errorf("stakehub: unbondSequence: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("stakehub: unbondSequence: %w", MapRevertError(err))
	}

	out, err := DecodeUnbondSequence(data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: unbondSequence: %w", err)
	}

	return out, nil
}

// Validator returns the operator address this StakeCredit belongs to.
func (r *StakeCreditReader) Validator(ctx context.Context, opts *bind.CallOptions, req *StakeCreditRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakehub: validator: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeValidator())
	if err != nil {
		return nil, fmt.Errorf("stakehub: validator: %w", MapRevertError(err))
	}

	out, err := DecodeValidator(data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: validator: %w", err)
	}

	return out, nil
}
