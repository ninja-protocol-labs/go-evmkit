package stakemanager

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IValidatorShareWriter = (*ValidatorShareWriter)(nil)

// IValidatorShareWriter is the ValidatorShare delegator write surface, POL entry points only.
type IValidatorShareWriter interface {
	BuyVoucherPOL(ctx context.Context, opts *bind.TransactOptions, req *BuyVoucherRequest) (core.Transaction, error)
	BuyVoucherWithPermit(ctx context.Context, opts *bind.TransactOptions, req *BuyVoucherWithPermitRequest) (core.Transaction, error)
	SellVoucherNewPOL(ctx context.Context, opts *bind.TransactOptions, req *SellVoucherRequest) (core.Transaction, error)
	UnstakeClaimTokensNewPOL(ctx context.Context, opts *bind.TransactOptions, req *UnstakeClaimRequest) (core.Transaction, error)
	UnstakeClaimTokensPOL(ctx context.Context, opts *bind.TransactOptions, req *ValidatorShareRequest) (core.Transaction, error)
	WithdrawRewardsPOL(ctx context.Context, opts *bind.TransactOptions, req *ValidatorShareRequest) (core.Transaction, error)
	RestakePOL(ctx context.Context, opts *bind.TransactOptions, req *ValidatorShareRequest) (core.Transaction, error)
	RestakeAndStakePOL(ctx context.Context, opts *bind.TransactOptions, req *RestakeAndStakeRequest) (core.Transaction, error)
	RestakeAndUnstakePOL(ctx context.Context, opts *bind.TransactOptions, req *RestakeAndUnstakeRequest) (core.Transaction, error)
	TransferPOL(ctx context.Context, opts *bind.TransactOptions, req *TransferSharesRequest) (core.Transaction, error)
}

// ValidatorShareWriter implements IValidatorShareWriter over a Client.
type ValidatorShareWriter struct {
	c rpc.Client
}

// NewValidatorShareWriter returns a ValidatorShareWriter sending transactions via c.
func NewValidatorShareWriter(c rpc.Client) *ValidatorShareWriter {
	return &ValidatorShareWriter{
		c: c,
	}
}

// BuyVoucherPOL delegates req.Amount POL, paying the sender's pending reward first.
func (w *ValidatorShareWriter) BuyVoucherPOL(ctx context.Context, opts *bind.TransactOptions, req *BuyVoucherRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakemanager: buyVoucherPOL: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("stakemanager: buyVoucherPOL: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeBuyVoucherPOL(req.Amount, req.MinSharesToMint)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: buyVoucherPOL: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("stakemanager: buyVoucherPOL: %w", MapRevertError(err))
	}

	return signed, nil
}

// BuyVoucherWithPermit delegates req.Amount POL after applying the POL permit.
func (w *ValidatorShareWriter) BuyVoucherWithPermit(ctx context.Context, opts *bind.TransactOptions, req *BuyVoucherWithPermitRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakemanager: buyVoucherWithPermit: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("stakemanager: buyVoucherWithPermit: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeBuyVoucherWithPermit(req.Amount, req.MinSharesToMint, req.Deadline, req.Signature)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: buyVoucherWithPermit: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("stakemanager: buyVoucherWithPermit: %w", MapRevertError(err))
	}

	return signed, nil
}

// SellVoucherNewPOL burns the shares worth req.ClaimAmount POL and opens an unbond under the next nonce, paying the pending reward first.
func (w *ValidatorShareWriter) SellVoucherNewPOL(ctx context.Context, opts *bind.TransactOptions, req *SellVoucherRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakemanager: sellVoucherNewPOL: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("stakemanager: sellVoucherNewPOL: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeSellVoucherNewPOL(req.ClaimAmount, req.MaximumSharesToBurn)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: sellVoucherNewPOL: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("stakemanager: sellVoucherNewPOL: %w", MapRevertError(err))
	}

	return signed, nil
}

// UnstakeClaimTokensNewPOL pays out the unbond at req.UnbondNonce once withdrawalDelay epochs passed its withdrawEpoch.
func (w *ValidatorShareWriter) UnstakeClaimTokensNewPOL(ctx context.Context, opts *bind.TransactOptions, req *UnstakeClaimRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakemanager: unstakeClaimTokensNewPOL: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("stakemanager: unstakeClaimTokensNewPOL: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeUnstakeClaimTokensNewPOL(req.UnbondNonce)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: unstakeClaimTokensNewPOL: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("stakemanager: unstakeClaimTokensNewPOL: %w", MapRevertError(err))
	}

	return signed, nil
}

// UnstakeClaimTokensPOL pays out the sender's legacy pre-nonce unbond, which clears the Ongoing exit block on buying.
func (w *ValidatorShareWriter) UnstakeClaimTokensPOL(ctx context.Context, opts *bind.TransactOptions, req *ValidatorShareRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakemanager: unstakeClaimTokensPOL: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("stakemanager: unstakeClaimTokensPOL: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, EncodeUnstakeClaimTokensPOL())
	if err != nil {
		return signed, fmt.Errorf("stakemanager: unstakeClaimTokensPOL: %w", MapRevertError(err))
	}

	return signed, nil
}

// WithdrawRewardsPOL pays the sender's pending POL reward.
func (w *ValidatorShareWriter) WithdrawRewardsPOL(ctx context.Context, opts *bind.TransactOptions, req *ValidatorShareRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakemanager: withdrawRewardsPOL: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("stakemanager: withdrawRewardsPOL: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, EncodeWithdrawRewardsPOL())
	if err != nil {
		return signed, fmt.Errorf("stakemanager: withdrawRewardsPOL: %w", MapRevertError(err))
	}

	return signed, nil
}

// RestakePOL turns the sender's pending reward into shares, paying out the rounding change.
func (w *ValidatorShareWriter) RestakePOL(ctx context.Context, opts *bind.TransactOptions, req *ValidatorShareRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakemanager: restakePOL: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("stakemanager: restakePOL: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, EncodeRestakePOL())
	if err != nil {
		return signed, fmt.Errorf("stakemanager: restakePOL: %w", MapRevertError(err))
	}

	return signed, nil
}

// RestakeAndStakePOL delegates req.Amount POL plus the pending reward, reverting unless the exchange rate is exactly one.
func (w *ValidatorShareWriter) RestakeAndStakePOL(ctx context.Context, opts *bind.TransactOptions, req *RestakeAndStakeRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakemanager: restakeAndStakePOL: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("stakemanager: restakeAndStakePOL: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeRestakeAndStakePOL(req.Amount)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: restakeAndStakePOL: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("stakemanager: restakeAndStakePOL: %w", MapRevertError(err))
	}

	return signed, nil
}

// RestakeAndUnstakePOL restakes the pending reward and then unbonds req.Amount POL.
func (w *ValidatorShareWriter) RestakeAndUnstakePOL(ctx context.Context, opts *bind.TransactOptions, req *RestakeAndUnstakeRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakemanager: restakeAndUnstakePOL: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("stakemanager: restakeAndUnstakePOL: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeRestakeAndUnstakePOL(req.Amount)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: restakeAndUnstakePOL: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("stakemanager: restakeAndUnstakePOL: %w", MapRevertError(err))
	}

	return signed, nil
}

// TransferPOL moves req.Value shares to req.To after paying both sides their POL reward.
func (w *ValidatorShareWriter) TransferPOL(ctx context.Context, opts *bind.TransactOptions, req *TransferSharesRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakemanager: transferPOL: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("stakemanager: transferPOL: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeTransferPOL(req.To, req.Value)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: transferPOL: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("stakemanager: transferPOL: %w", MapRevertError(err))
	}

	return signed, nil
}
