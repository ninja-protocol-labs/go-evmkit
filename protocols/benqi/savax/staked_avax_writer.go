package savax

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IStakedAvaxWriter = (*StakedAvaxWriter)(nil)

// IStakedAvaxWriter is the sAVAX staker write surface: submit, unlock and redeem.
type IStakedAvaxWriter interface {
	Submit(ctx context.Context, opts *bind.TransactOptions, req *SubmitRequest) (core.Transaction, error)
	RequestUnlock(ctx context.Context, opts *bind.TransactOptions, req *SharesRequest) (core.Transaction, error)
	RedeemAll(ctx context.Context, opts *bind.TransactOptions, req *StakedAvaxRequest) (core.Transaction, error)
	Redeem(ctx context.Context, opts *bind.TransactOptions, req *RedeemRequest) (core.Transaction, error)
	RedeemAllOverdueShares(ctx context.Context, opts *bind.TransactOptions, req *StakedAvaxRequest) (core.Transaction, error)
	RedeemOverdueShares(ctx context.Context, opts *bind.TransactOptions, req *RedeemRequest) (core.Transaction, error)
}

// StakedAvaxWriter implements IStakedAvaxWriter over a Client.
type StakedAvaxWriter struct {
	c rpc.Client
}

// NewStakedAvaxWriter returns a StakedAvaxWriter sending transactions via c.
func NewStakedAvaxWriter(c rpc.Client) *StakedAvaxWriter {
	return &StakedAvaxWriter{
		c: c,
	}
}

// Submit stakes req.Amount AVAX for sAVAX at the current rate.
func (w *StakedAvaxWriter) Submit(ctx context.Context, opts *bind.TransactOptions, req *SubmitRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("savax: submit: %w", err)
	}

	if opts == nil {
		return nil, fmt.Errorf("savax: submit: %w: options are nil", bind.ErrInvalidOptions)
	}
	if opts.Value != nil {
		return nil, fmt.Errorf("savax: submit: %w: value must be nil, the request amount is sent", bind.ErrInvalidOptions)
	}

	o := *opts
	o.Value = req.Amount
	signed, err := bind.Transact(ctx, w.c, &o, req.Contract, EncodeSubmit())
	if err != nil {
		return signed, fmt.Errorf("savax: submit: %w", MapRevertError(err))
	}

	return signed, nil
}

// RequestUnlock burns req.Shares into a withdrawal priced now, redeemable after cooldownPeriod once funded.
func (w *StakedAvaxWriter) RequestUnlock(ctx context.Context, opts *bind.TransactOptions, req *SharesRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("savax: requestUnlock: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("savax: requestUnlock: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeRequestUnlock(req.Shares)
	if err != nil {
		return nil, fmt.Errorf("savax: requestUnlock: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("savax: requestUnlock: %w", MapRevertError(err))
	}

	return signed, nil
}

// RedeemAll pays out every unlock request of the sender that is past cooldown and funded, and does nothing if none is.
func (w *StakedAvaxWriter) RedeemAll(ctx context.Context, opts *bind.TransactOptions, req *StakedAvaxRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("savax: redeemAll: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("savax: redeemAll: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, EncodeRedeemAll())
	if err != nil {
		return signed, fmt.Errorf("savax: redeemAll: %w", MapRevertError(err))
	}

	return signed, nil
}

// Redeem pays out the unlock request at req.UnlockIndex, reverting unless it is past cooldown and funded.
func (w *StakedAvaxWriter) Redeem(ctx context.Context, opts *bind.TransactOptions, req *RedeemRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("savax: redeem: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("savax: redeem: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeRedeem(req.UnlockIndex)
	if err != nil {
		return nil, fmt.Errorf("savax: redeem: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("savax: redeem: %w", MapRevertError(err))
	}

	return signed, nil
}

// RedeemAllOverdueShares returns the shares of every expired legacy unlock request of the sender.
func (w *StakedAvaxWriter) RedeemAllOverdueShares(ctx context.Context, opts *bind.TransactOptions, req *StakedAvaxRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("savax: redeemAllOverdueShares: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("savax: redeemAllOverdueShares: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, EncodeRedeemAllOverdueShares())
	if err != nil {
		return signed, fmt.Errorf("savax: redeemAllOverdueShares: %w", MapRevertError(err))
	}

	return signed, nil
}

// RedeemOverdueShares returns the shares of the expired legacy unlock request at req.UnlockIndex.
func (w *StakedAvaxWriter) RedeemOverdueShares(ctx context.Context, opts *bind.TransactOptions, req *RedeemRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("savax: redeemOverdueShares: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("savax: redeemOverdueShares: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeRedeemOverdueShares(req.UnlockIndex)
	if err != nil {
		return nil, fmt.Errorf("savax: redeemOverdueShares: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("savax: redeemOverdueShares: %w", MapRevertError(err))
	}

	return signed, nil
}
