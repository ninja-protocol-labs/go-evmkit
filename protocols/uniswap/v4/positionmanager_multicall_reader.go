package v4

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IPositionManagerMulticallReader = (*PositionManagerMulticallReader)(nil)

// IPositionManagerMulticallReader is the read surface of IPositionManagerMulticall.
type IPositionManagerMulticallReader interface {
	CallMulticall(ctx context.Context, opts *bind.CallOptions, req *MulticallRequest) ([][]byte, error)
}

// PositionManagerMulticallReader implements IPositionManagerMulticallReader over a Client.
type PositionManagerMulticallReader struct {
	c rpc.Client
}

// NewPositionManagerMulticallReader returns a PositionManagerMulticallReader calling contracts via c.
func NewPositionManagerMulticallReader(c rpc.Client) *PositionManagerMulticallReader {
	return &PositionManagerMulticallReader{
		c: c,
	}
}

// CallMulticall runs multicall via eth_call as opts.From with req.NativeAmount as msg.value (opts.Value must be nil), returning each sub-call's result or the revert.
func (r *PositionManagerMulticallReader) CallMulticall(ctx context.Context, opts *bind.CallOptions, req *MulticallRequest) ([][]byte, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv4: callMulticall: %w", err)
	}

	if opts != nil && opts.Value != nil {
		return nil, fmt.Errorf("uniswapv4: callMulticall: %w: value must be nil", bind.ErrInvalidOptions)
	}

	calldata, err := EncodeMulticall(req.Data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: callMulticall: %w", err)
	}

	callOpts := bind.NewCallOptions()
	if opts != nil {
		*callOpts = *opts
	}
	callOpts.Value = req.NativeAmount

	data, err := bind.Call(ctx, r.c, callOpts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: callMulticall: %w", mapPositionManagerRevertError(err))
	}

	results, err := DecodeMulticall(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: callMulticall: %w", err)
	}

	return results, nil
}
