package v3

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IRouterPaymentsWriter = (*RouterPaymentsWriter)(nil)

// IRouterPaymentsWriter is the write surface of IRouterPayments.
type IRouterPaymentsWriter interface {
	UnwrapWETH9(ctx context.Context, opts *bind.TransactOptions, req *RouterUnwrapWETH9Request) (core.Transaction, error)
	UnwrapWETH9WithFee(ctx context.Context, opts *bind.TransactOptions, req *RouterUnwrapWETH9WithFeeRequest) (core.Transaction, error)
	SweepToken(ctx context.Context, opts *bind.TransactOptions, req *RouterSweepTokenRequest) (core.Transaction, error)
	SweepTokenWithFee(ctx context.Context, opts *bind.TransactOptions, req *RouterSweepTokenWithFeeRequest) (core.Transaction, error)
	RefundETH(ctx context.Context, opts *bind.TransactOptions, req *RouterRefundETHRequest) (core.Transaction, error)
}

// RouterPaymentsWriter implements IRouterPaymentsWriter over a Client.
type RouterPaymentsWriter struct {
	c rpc.Client
}

// NewRouterPaymentsWriter returns a RouterPaymentsWriter calling contracts via c.
func NewRouterPaymentsWriter(c rpc.Client) *RouterPaymentsWriter {
	return &RouterPaymentsWriter{
		c: c,
	}
}

// UnwrapWETH9 unwraps req.Contract's whole WETH9 balance to req.Recipient as native currency, signed by opts.Signer.
func (w *RouterPaymentsWriter) UnwrapWETH9(ctx context.Context, opts *bind.TransactOptions, req *RouterUnwrapWETH9Request) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv3: unwrapWETH9: %w", err)
	}

	if opts != nil && opts.Value != nil {
		return nil, fmt.Errorf("uniswapv3: unwrapWETH9: %w: value must be nil", bind.ErrInvalidOptions)
	}

	calldata, err := EncodeRouterUnwrapWETH9(req.AmountMinimum, req.Recipient)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: unwrapWETH9: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("uniswapv3: unwrapWETH9: %w", mapRouterRevertError(err))
	}

	return signed, nil
}

// UnwrapWETH9WithFee is UnwrapWETH9 with req.FeeBips of the amount sent to req.FeeRecipient, signed by opts.Signer.
func (w *RouterPaymentsWriter) UnwrapWETH9WithFee(ctx context.Context, opts *bind.TransactOptions, req *RouterUnwrapWETH9WithFeeRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv3: unwrapWETH9WithFee: %w", err)
	}

	if opts != nil && opts.Value != nil {
		return nil, fmt.Errorf("uniswapv3: unwrapWETH9WithFee: %w: value must be nil", bind.ErrInvalidOptions)
	}

	calldata, err := EncodeUnwrapWETH9WithFee(req.AmountMinimum, req.Recipient, req.FeeBips, req.FeeRecipient)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: unwrapWETH9WithFee: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("uniswapv3: unwrapWETH9WithFee: %w", mapRouterRevertError(err))
	}

	return signed, nil
}

// SweepToken sends req.Contract's whole req.Token balance to req.Recipient, signed by opts.Signer.
func (w *RouterPaymentsWriter) SweepToken(ctx context.Context, opts *bind.TransactOptions, req *RouterSweepTokenRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv3: sweepToken: %w", err)
	}

	if opts != nil && opts.Value != nil {
		return nil, fmt.Errorf("uniswapv3: sweepToken: %w: value must be nil", bind.ErrInvalidOptions)
	}

	calldata, err := EncodeRouterSweepToken(req.Token, req.AmountMinimum, req.Recipient)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: sweepToken: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("uniswapv3: sweepToken: %w", mapRouterRevertError(err))
	}

	return signed, nil
}

// SweepTokenWithFee is SweepToken with req.FeeBips of the amount sent to req.FeeRecipient, signed by opts.Signer.
func (w *RouterPaymentsWriter) SweepTokenWithFee(ctx context.Context, opts *bind.TransactOptions, req *RouterSweepTokenWithFeeRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv3: sweepTokenWithFee: %w", err)
	}

	if opts != nil && opts.Value != nil {
		return nil, fmt.Errorf("uniswapv3: sweepTokenWithFee: %w: value must be nil", bind.ErrInvalidOptions)
	}

	calldata, err := EncodeSweepTokenWithFee(req.Token, req.AmountMinimum, req.Recipient, req.FeeBips, req.FeeRecipient)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: sweepTokenWithFee: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("uniswapv3: sweepTokenWithFee: %w", mapRouterRevertError(err))
	}

	return signed, nil
}

// RefundETH returns req.Contract's native balance to the sender, signed by opts.Signer.
func (w *RouterPaymentsWriter) RefundETH(ctx context.Context, opts *bind.TransactOptions, req *RouterRefundETHRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv3: refundETH: %w", err)
	}

	if opts != nil && opts.Value != nil {
		return nil, fmt.Errorf("uniswapv3: refundETH: %w: value must be nil", bind.ErrInvalidOptions)
	}

	calldata := EncodeRouterRefundETH()

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("uniswapv3: refundETH: %w", mapRouterRevertError(err))
	}

	return signed, nil
}
