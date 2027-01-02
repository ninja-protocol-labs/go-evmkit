package stakehub

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IStakeHubWriter = (*StakeHubWriter)(nil)

// IStakeHubWriter is the StakeHub delegator write surface.
type IStakeHubWriter interface {
	Delegate(ctx context.Context, opts *bind.TransactOptions, req *DelegateRequest) (core.Transaction, error)
	Undelegate(ctx context.Context, opts *bind.TransactOptions, req *UndelegateRequest) (core.Transaction, error)
	Redelegate(ctx context.Context, opts *bind.TransactOptions, req *RedelegateRequest) (core.Transaction, error)
	Claim(ctx context.Context, opts *bind.TransactOptions, req *ClaimRequest) (core.Transaction, error)
	ClaimBatch(ctx context.Context, opts *bind.TransactOptions, req *ClaimBatchRequest) (core.Transaction, error)
}

// StakeHubWriter implements IStakeHubWriter over a Client.
type StakeHubWriter struct {
	c rpc.Client
}

// NewStakeHubWriter returns a StakeHubWriter sending transactions via c.
func NewStakeHubWriter(c rpc.Client) *StakeHubWriter {
	return &StakeHubWriter{
		c: c,
	}
}

// Delegate delegates req.Amount BNB to req.Operator, minting StakeCredit shares and govBNB to the sender, so opts.Value must be nil.
func (w *StakeHubWriter) Delegate(ctx context.Context, opts *bind.TransactOptions, req *DelegateRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakehub: delegate: %w", err)
	}

	if opts == nil {
		return nil, fmt.Errorf("stakehub: delegate: %w: options are nil", bind.ErrInvalidOptions)
	}
	if opts.Value != nil {
		return nil, fmt.Errorf("stakehub: delegate: %w: value must be nil, the request amount is sent", bind.ErrInvalidOptions)
	}

	calldata, err := EncodeDelegate(req.Operator, req.DelegateVotePower)
	if err != nil {
		return nil, fmt.Errorf("stakehub: delegate: %w", err)
	}

	o := *opts
	o.Value = req.Amount
	signed, err := bind.Transact(ctx, w.c, &o, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("stakehub: delegate: %w", MapRevertError(err))
	}

	return signed, nil
}

// Undelegate burns req.Shares and queues their BNB, claimable after unbondPeriod.
func (w *StakeHubWriter) Undelegate(ctx context.Context, opts *bind.TransactOptions, req *UndelegateRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakehub: undelegate: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("stakehub: undelegate: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeUndelegate(req.Operator, req.Shares)
	if err != nil {
		return nil, fmt.Errorf("stakehub: undelegate: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("stakehub: undelegate: %w", MapRevertError(err))
	}

	return signed, nil
}

// Redelegate moves req.Shares from req.Source to req.Destination at once, minus the redelegate fee.
func (w *StakeHubWriter) Redelegate(ctx context.Context, opts *bind.TransactOptions, req *RedelegateRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakehub: redelegate: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("stakehub: redelegate: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeRedelegate(req.Source, req.Destination, req.Shares, req.DelegateVotePower)
	if err != nil {
		return nil, fmt.Errorf("stakehub: redelegate: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("stakehub: redelegate: %w", MapRevertError(err))
	}

	return signed, nil
}

// Claim pays out the sender's unlocked unbond requests at req.Operator, oldest first.
func (w *StakeHubWriter) Claim(ctx context.Context, opts *bind.TransactOptions, req *ClaimRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakehub: claim: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("stakehub: claim: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeClaim(req.Operator, req.RequestNumber)
	if err != nil {
		return nil, fmt.Errorf("stakehub: claim: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("stakehub: claim: %w", MapRevertError(err))
	}

	return signed, nil
}

// ClaimBatch claims at several operators in one call, each as Claim does.
func (w *StakeHubWriter) ClaimBatch(ctx context.Context, opts *bind.TransactOptions, req *ClaimBatchRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakehub: claimBatch: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("stakehub: claimBatch: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeClaimBatch(req.Operators, req.RequestNumbers)
	if err != nil {
		return nil, fmt.Errorf("stakehub: claimBatch: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("stakehub: claimBatch: %w", MapRevertError(err))
	}

	return signed, nil
}
