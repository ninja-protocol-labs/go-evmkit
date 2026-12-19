package v3

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ INFPMPaymentsWriter = (*NFPMPaymentsWriter)(nil)

// INFPMPaymentsWriter is the write surface of INFPMPayments.
type INFPMPaymentsWriter interface {
	UnwrapWETH9(ctx context.Context, opts *bind.TransactOptions, req *NFPMUnwrapWETH9Request) (core.Transaction, error)
	SweepToken(ctx context.Context, opts *bind.TransactOptions, req *NFPMSweepTokenRequest) (core.Transaction, error)
	RefundETH(ctx context.Context, opts *bind.TransactOptions, req *NFPMRefundETHRequest) (core.Transaction, error)
}

// NFPMPaymentsWriter implements INFPMPaymentsWriter over a Client.
type NFPMPaymentsWriter struct {
	c rpc.Client
}

// NewNFPMPaymentsWriter returns a NFPMPaymentsWriter calling contracts via c.
func NewNFPMPaymentsWriter(c rpc.Client) *NFPMPaymentsWriter {
	return &NFPMPaymentsWriter{
		c: c,
	}
}

// UnwrapWETH9 unwraps req.Contract's whole WETH9 balance to req.Recipient as native currency, signed by opts.Signer.
func (w *NFPMPaymentsWriter) UnwrapWETH9(ctx context.Context, opts *bind.TransactOptions, req *NFPMUnwrapWETH9Request) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv3: unwrapWETH9: %w", err)
	}

	if opts != nil && opts.Value != nil {
		return nil, fmt.Errorf("uniswapv3: unwrapWETH9: %w: value must be nil", bind.ErrInvalidOptions)
	}

	calldata, err := EncodeUnwrapWETH9(req.AmountMinimum, req.Recipient)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: unwrapWETH9: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("uniswapv3: unwrapWETH9: %w", mapNFPMRevertError(err))
	}

	return signed, nil
}

// SweepToken sends req.Contract's whole req.Token balance to req.Recipient, signed by opts.Signer.
func (w *NFPMPaymentsWriter) SweepToken(ctx context.Context, opts *bind.TransactOptions, req *NFPMSweepTokenRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv3: sweepToken: %w", err)
	}

	if opts != nil && opts.Value != nil {
		return nil, fmt.Errorf("uniswapv3: sweepToken: %w: value must be nil", bind.ErrInvalidOptions)
	}

	calldata, err := EncodeSweepToken(req.Token, req.AmountMinimum, req.Recipient)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: sweepToken: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("uniswapv3: sweepToken: %w", mapNFPMRevertError(err))
	}

	return signed, nil
}

// RefundETH returns req.Contract's native balance to the sender, signed by opts.Signer.
func (w *NFPMPaymentsWriter) RefundETH(ctx context.Context, opts *bind.TransactOptions, req *NFPMRefundETHRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv3: refundETH: %w", err)
	}

	if opts != nil && opts.Value != nil {
		return nil, fmt.Errorf("uniswapv3: refundETH: %w: value must be nil", bind.ErrInvalidOptions)
	}

	calldata := EncodeRefundETH()

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("uniswapv3: refundETH: %w", mapNFPMRevertError(err))
	}

	return signed, nil
}
