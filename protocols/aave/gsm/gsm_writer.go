package gsm

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IGSMWriter = (*GSMWriter)(nil)

// IGSMWriter is the GSM trade surface.
type IGSMWriter interface {
	BuyAsset(ctx context.Context, opts *bind.TransactOptions, req *SwapRequest) (core.Transaction, error)
	SellAsset(ctx context.Context, opts *bind.TransactOptions, req *SwapRequest) (core.Transaction, error)
	BuyAssetWithSig(ctx context.Context, opts *bind.TransactOptions, req *SwapWithSigRequest) (core.Transaction, error)
	SellAssetWithSig(ctx context.Context, opts *bind.TransactOptions, req *SwapWithSigRequest) (core.Transaction, error)
}

// GSMWriter implements IGSMWriter over a Client.
type GSMWriter struct {
	c rpc.Client
}

// NewGSMWriter returns a GSMWriter calling contracts via c.
func NewGSMWriter(c rpc.Client) *GSMWriter {
	return &GSMWriter{
		c: c,
	}
}

// BuyAsset buys at least req.Amount underlying for req.Receiver, paying GHO the sender approved to the GSM.
func (w *GSMWriter) BuyAsset(ctx context.Context, opts *bind.TransactOptions, req *SwapRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("gsm: buyAsset: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("gsm: buyAsset: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeBuyAsset(req.Amount, req.Receiver)
	if err != nil {
		return nil, fmt.Errorf("gsm: buyAsset: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("gsm: buyAsset: %w", MapRevertError(err))
	}

	return signed, nil
}

// SellAsset sells up to req.Amount underlying the sender approved to the GSM, sending the GHO to req.Receiver.
func (w *GSMWriter) SellAsset(ctx context.Context, opts *bind.TransactOptions, req *SwapRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("gsm: sellAsset: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("gsm: sellAsset: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeSellAsset(req.Amount, req.Receiver)
	if err != nil {
		return nil, fmt.Errorf("gsm: sellAsset: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("gsm: sellAsset: %w", MapRevertError(err))
	}

	return signed, nil
}

// BuyAssetWithSig sends req.Originator's signed buy, paid from the originator's GHO allowance to the GSM.
func (w *GSMWriter) BuyAssetWithSig(ctx context.Context, opts *bind.TransactOptions, req *SwapWithSigRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("gsm: buyAssetWithSig: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("gsm: buyAssetWithSig: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeBuyAssetWithSig(req.Originator, req.Amount, req.Receiver, req.Deadline, req.Signature)
	if err != nil {
		return nil, fmt.Errorf("gsm: buyAssetWithSig: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("gsm: buyAssetWithSig: %w", MapRevertError(err))
	}

	return signed, nil
}

// SellAssetWithSig sends req.Originator's signed sell, paid from the originator's underlying allowance to the GSM.
func (w *GSMWriter) SellAssetWithSig(ctx context.Context, opts *bind.TransactOptions, req *SwapWithSigRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("gsm: sellAssetWithSig: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("gsm: sellAssetWithSig: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeSellAssetWithSig(req.Originator, req.Amount, req.Receiver, req.Deadline, req.Signature)
	if err != nil {
		return nil, fmt.Errorf("gsm: sellAssetWithSig: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("gsm: sellAssetWithSig: %w", MapRevertError(err))
	}

	return signed, nil
}
