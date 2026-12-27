package vrf

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/protocols/chainlink/link"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IWrapperWriter = (*WrapperWriter)(nil)

// IWrapperWriter sends direct funding requests, which the wrapper answers by calling the sender's rawFulfillRandomWords, so an account without code pays and gets nothing.
type IWrapperWriter interface {
	RequestRandomWordsInNative(ctx context.Context, opts *bind.TransactOptions, req *RequestRandomWordsInNativeRequest) (core.Transaction, error)
	RequestRandomWordsWithLink(ctx context.Context, opts *bind.TransactOptions, req *RequestRandomWordsWithLinkRequest) (core.Transaction, error)
}

// WrapperWriter signs and sends VRF v2.5 wrapper transactions over a Client.
type WrapperWriter struct {
	c    rpc.Client
	link *link.LinkTokenWriter
}

func NewWrapperWriter(c rpc.Client) *WrapperWriter {
	return &WrapperWriter{
		c:    c,
		link: link.NewLinkTokenWriter(c),
	}
}

// RequestRandomWordsInNative requests req.NumWords words for opts.Signer paying req.Amount of native sent as value, and opts.Value must be nil.
// The wrapper keeps any excess and calls opts.Signer back, so a signer without code pays for words it never receives.
func (w *WrapperWriter) RequestRandomWordsInNative(ctx context.Context, opts *bind.TransactOptions, req *RequestRandomWordsInNativeRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("vrf: requestRandomWordsInNative: %w", err)
	}

	if opts != nil && opts.Value != nil {
		return nil, fmt.Errorf("vrf: requestRandomWordsInNative: %w: value must be nil, the call sends req.Amount", bind.ErrInvalidOptions)
	}

	var txOpts *bind.TransactOptions
	if opts != nil {
		o := *opts
		o.Value = req.Amount
		txOpts = &o
	}

	calldata, err := EncodeRequestRandomWordsInNative(req.CallbackGasLimit, req.RequestConfirmations, req.NumWords, EncodeExtraArgsV1(true))
	if err != nil {
		return nil, fmt.Errorf("vrf: requestRandomWordsInNative: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, txOpts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("vrf: requestRandomWordsInNative: %w", MapRevertError(err))
	}

	return signed, nil
}

// RequestRandomWordsWithLink requests req.NumWords words for opts.Signer paying req.Amount LINK through req.Token's transferAndCall to the wrapper.
// The wrapper keeps any excess and calls opts.Signer back, so a signer without code pays for words it never receives.
func (w *WrapperWriter) RequestRandomWordsWithLink(ctx context.Context, opts *bind.TransactOptions, req *RequestRandomWordsWithLinkRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("vrf: requestRandomWordsWithLink: %w", err)
	}

	data, err := EncodeWrapperLinkRequest(req.CallbackGasLimit, req.RequestConfirmations, req.NumWords, EncodeExtraArgsV1(false))
	if err != nil {
		return nil, fmt.Errorf("vrf: requestRandomWordsWithLink: %w", err)
	}

	signed, err := w.link.TransferAndCall(ctx, opts, link.NewTransferAndCallRequest(req.Token, req.Contract, req.Amount, data))
	if err != nil {
		return signed, fmt.Errorf("vrf: requestRandomWordsWithLink: %w", MapRevertError(err))
	}

	return signed, nil
}
