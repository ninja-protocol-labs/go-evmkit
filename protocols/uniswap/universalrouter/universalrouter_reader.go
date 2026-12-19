package universalrouter

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IUniversalRouterReader = (*UniversalRouterReader)(nil)

// IUniversalRouterReader is the read surface of IUniversalRouter.
type IUniversalRouterReader interface {
	CallExecute(ctx context.Context, opts *bind.CallOptions, req *ExecuteRequest) error
	CallExecuteSigned(ctx context.Context, opts *bind.CallOptions, req *ExecuteSignedRequest) error
	NoncesUsed(ctx context.Context, opts *bind.CallOptions, req *NoncesUsedRequest) (bool, error)
	SignedRouteContext(ctx context.Context, opts *bind.CallOptions, req *SignedRouteContextRequest) (*RouteContext, error)
}

// UniversalRouterReader implements IUniversalRouterReader over a Client.
type UniversalRouterReader struct {
	c rpc.Client
}

// NewUniversalRouterReader returns an UniversalRouterReader calling contracts via c.
func NewUniversalRouterReader(c rpc.Client) *UniversalRouterReader {
	return &UniversalRouterReader{
		c: c,
	}
}

// CallExecute runs req.Plan via eth_call as opts.From with req.NativeAmount as msg.value, returning nil or the revert, and opts.Value must be nil.
func (r *UniversalRouterReader) CallExecute(ctx context.Context, opts *bind.CallOptions, req *ExecuteRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("universalrouter: callExecute: %w", err)
	}

	if opts != nil && opts.Value != nil {
		return fmt.Errorf("universalrouter: callExecute: %w: value must be nil", bind.ErrInvalidOptions)
	}

	commands, inputs, err := req.Plan.Encode()
	if err != nil {
		return fmt.Errorf("universalrouter: callExecute: %w", err)
	}

	var calldata []byte
	if req.Deadline == nil {
		calldata, err = EncodeExecute(commands, inputs)
	} else {
		calldata, err = EncodeExecuteWithDeadline(commands, inputs, req.Deadline)
	}
	if err != nil {
		return fmt.Errorf("universalrouter: callExecute: %w", err)
	}

	callOpts := bind.NewCallOptions()
	if opts != nil {
		*callOpts = *opts
	}
	callOpts.Value = req.NativeAmount

	if _, err := bind.Call(ctx, r.c, callOpts, req.Contract, calldata); err != nil {
		return fmt.Errorf("universalrouter: callExecute: %w", MapRevertError(err))
	}

	return nil
}

// CallExecuteSigned runs executeSigned via eth_call as opts.From with req.NativeAmount as msg.value, returning nil or the revert, and opts.Value must be nil.
func (r *UniversalRouterReader) CallExecuteSigned(ctx context.Context, opts *bind.CallOptions, req *ExecuteSignedRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("universalrouter: callExecuteSigned: %w", err)
	}

	if opts != nil && opts.Value != nil {
		return fmt.Errorf("universalrouter: callExecuteSigned: %w: value must be nil", bind.ErrInvalidOptions)
	}

	commands, inputs, err := req.Plan.Encode()
	if err != nil {
		return fmt.Errorf("universalrouter: callExecuteSigned: %w", err)
	}

	calldata, err := EncodeExecuteSigned(commands, inputs, req.Intent, req.Data, req.VerifySender, req.Nonce, req.Signature, req.Deadline)
	if err != nil {
		return fmt.Errorf("universalrouter: callExecuteSigned: %w", err)
	}

	callOpts := bind.NewCallOptions()
	if opts != nil {
		*callOpts = *opts
	}
	callOpts.Value = req.NativeAmount

	if _, err := bind.Call(ctx, r.c, callOpts, req.Contract, calldata); err != nil {
		return fmt.Errorf("universalrouter: callExecuteSigned: %w", MapRevertError(err))
	}

	return nil
}

// NoncesUsed reports whether req.User's executeSigned nonce req.Nonce has been consumed on req.Contract.
func (r *UniversalRouterReader) NoncesUsed(ctx context.Context, opts *bind.CallOptions, req *NoncesUsedRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("universalrouter: noncesUsed: %w", err)
	}

	calldata, err := EncodeNoncesUsed(req.User, req.Nonce)
	if err != nil {
		return false, fmt.Errorf("universalrouter: noncesUsed: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("universalrouter: noncesUsed: %w", MapRevertError(err))
	}

	used, err := DecodeNoncesUsed(data)
	if err != nil {
		return false, fmt.Errorf("universalrouter: noncesUsed: %w", err)
	}

	return used, nil
}

// SignedRouteContext returns req.Contract's signed route context, all zero outside an executeSigned call.
func (r *UniversalRouterReader) SignedRouteContext(ctx context.Context, opts *bind.CallOptions, req *SignedRouteContextRequest) (*RouteContext, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("universalrouter: signedRouteContext: %w", err)
	}

	calldata, err := EncodeSignedRouteContext()
	if err != nil {
		return nil, fmt.Errorf("universalrouter: signedRouteContext: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("universalrouter: signedRouteContext: %w", MapRevertError(err))
	}

	out, err := DecodeSignedRouteContext(data)
	if err != nil {
		return nil, fmt.Errorf("universalrouter: signedRouteContext: %w", err)
	}

	return out, nil
}
