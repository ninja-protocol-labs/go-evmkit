package v3

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ INFPMMulticallReader = (*NFPMMulticallReader)(nil)

// INFPMMulticallReader is the read surface of INFPMMulticall.
type INFPMMulticallReader interface {
	CallMulticall(ctx context.Context, opts *bind.CallOptions, req *NFPMMulticallRequest) ([][]byte, error)
}

// NFPMMulticallReader implements INFPMMulticallReader over a Client.
type NFPMMulticallReader struct {
	c rpc.Client
}

// NewNFPMMulticallReader returns a NFPMMulticallReader calling contracts via c.
func NewNFPMMulticallReader(c rpc.Client) *NFPMMulticallReader {
	return &NFPMMulticallReader{
		c: c,
	}
}

// CallMulticall runs multicall via eth_call as opts.From with req.NativeAmount as msg.value, returning its result or the revert.
func (r *NFPMMulticallReader) CallMulticall(ctx context.Context, opts *bind.CallOptions, req *NFPMMulticallRequest) ([][]byte, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv3: callMulticall: %w", err)
	}

	if opts != nil && opts.Value != nil {
		return nil, fmt.Errorf("uniswapv3: callMulticall: %w: value must be nil", bind.ErrInvalidOptions)
	}

	calldata, err := EncodeMulticall(req.Data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: callMulticall: %w", err)
	}

	callOpts := bind.NewCallOptions()
	if opts != nil {
		*callOpts = *opts
	}
	callOpts.Value = req.NativeAmount

	data, err := bind.Call(ctx, r.c, callOpts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: callMulticall: %w", mapNFPMRevertError(err))
	}

	results, err := DecodeMulticall(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: callMulticall: %w", err)
	}

	return results, nil
}
