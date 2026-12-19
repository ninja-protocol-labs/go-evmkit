package v3

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IRouterSelfPermitWriter = (*RouterSelfPermitWriter)(nil)

// IRouterSelfPermitWriter is the write surface of IRouterSelfPermit.
type IRouterSelfPermitWriter interface {
	SelfPermit(ctx context.Context, opts *bind.TransactOptions, req *SelfPermitRequest) (core.Transaction, error)
	SelfPermitIfNecessary(ctx context.Context, opts *bind.TransactOptions, req *SelfPermitIfNecessaryRequest) (core.Transaction, error)
	SelfPermitAllowed(ctx context.Context, opts *bind.TransactOptions, req *SelfPermitAllowedRequest) (core.Transaction, error)
	SelfPermitAllowedIfNecessary(ctx context.Context, opts *bind.TransactOptions, req *SelfPermitAllowedIfNecessaryRequest) (core.Transaction, error)
}

// RouterSelfPermitWriter implements IRouterSelfPermitWriter over a Client.
type RouterSelfPermitWriter struct {
	c rpc.Client
}

// NewRouterSelfPermitWriter returns a RouterSelfPermitWriter calling contracts via c.
func NewRouterSelfPermitWriter(c rpc.Client) *RouterSelfPermitWriter {
	return &RouterSelfPermitWriter{
		c: c,
	}
}

// SelfPermit approves req.Contract for req.Amount of req.Token with an EIP-2612 signature, signed by opts.Signer.
func (w *RouterSelfPermitWriter) SelfPermit(ctx context.Context, opts *bind.TransactOptions, req *SelfPermitRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv3: selfPermit: %w", err)
	}

	if opts != nil && opts.Value != nil {
		return nil, fmt.Errorf("uniswapv3: selfPermit: %w: value must be nil", bind.ErrInvalidOptions)
	}

	calldata, err := EncodeSelfPermit(req.Token, req.Amount, req.Deadline, req.Sig)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: selfPermit: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("uniswapv3: selfPermit: %w", mapRouterRevertError(err))
	}

	return signed, nil
}

// SelfPermitIfNecessary is SelfPermit, skipped when the allowance already covers req.Amount, signed by opts.Signer.
func (w *RouterSelfPermitWriter) SelfPermitIfNecessary(ctx context.Context, opts *bind.TransactOptions, req *SelfPermitIfNecessaryRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv3: selfPermitIfNecessary: %w", err)
	}

	if opts != nil && opts.Value != nil {
		return nil, fmt.Errorf("uniswapv3: selfPermitIfNecessary: %w: value must be nil", bind.ErrInvalidOptions)
	}

	calldata, err := EncodeSelfPermitIfNecessary(req.Token, req.Amount, req.Deadline, req.Sig)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: selfPermitIfNecessary: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("uniswapv3: selfPermitIfNecessary: %w", mapRouterRevertError(err))
	}

	return signed, nil
}

// SelfPermitAllowed approves req.Contract for all of req.Token with a DAI-style permit signature, signed by opts.Signer.
func (w *RouterSelfPermitWriter) SelfPermitAllowed(ctx context.Context, opts *bind.TransactOptions, req *SelfPermitAllowedRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv3: selfPermitAllowed: %w", err)
	}

	if opts != nil && opts.Value != nil {
		return nil, fmt.Errorf("uniswapv3: selfPermitAllowed: %w: value must be nil", bind.ErrInvalidOptions)
	}

	calldata, err := EncodeSelfPermitAllowed(req.Token, req.Nonce, req.Expiry, req.Sig)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: selfPermitAllowed: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("uniswapv3: selfPermitAllowed: %w", mapRouterRevertError(err))
	}

	return signed, nil
}

// SelfPermitAllowedIfNecessary is SelfPermitAllowed, skipped when the allowance is already unlimited, signed by opts.Signer.
func (w *RouterSelfPermitWriter) SelfPermitAllowedIfNecessary(ctx context.Context, opts *bind.TransactOptions, req *SelfPermitAllowedIfNecessaryRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv3: selfPermitAllowedIfNecessary: %w", err)
	}

	if opts != nil && opts.Value != nil {
		return nil, fmt.Errorf("uniswapv3: selfPermitAllowedIfNecessary: %w: value must be nil", bind.ErrInvalidOptions)
	}

	calldata, err := EncodeSelfPermitAllowedIfNecessary(req.Token, req.Nonce, req.Expiry, req.Sig)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: selfPermitAllowedIfNecessary: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("uniswapv3: selfPermitAllowedIfNecessary: %w", mapRouterRevertError(err))
	}

	return signed, nil
}
