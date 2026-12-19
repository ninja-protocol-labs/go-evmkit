package v3

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IWrappedTokenGatewayReader = (*WrappedTokenGatewayReader)(nil)

// IWrappedTokenGatewayReader is the read surface of IWrappedTokenGateway.
type IWrappedTokenGatewayReader interface {
	WETH(ctx context.Context, opts *bind.CallOptions, req *GatewayRequest) (*types.Address, error)
	Pool(ctx context.Context, opts *bind.CallOptions, req *GatewayRequest) (*types.Address, error)
	GetWETHAddress(ctx context.Context, opts *bind.CallOptions, req *GatewayRequest) (*types.Address, error)
}

// WrappedTokenGatewayReader implements IWrappedTokenGatewayReader over a Client.
type WrappedTokenGatewayReader struct {
	c rpc.Client
}

// NewWrappedTokenGatewayReader returns a WrappedTokenGatewayReader calling contracts via c.
func NewWrappedTokenGatewayReader(c rpc.Client) *WrappedTokenGatewayReader {
	return &WrappedTokenGatewayReader{
		c: c,
	}
}

// WETH returns the wrapped native token of the gateway at req.Contract, which gateways before v3.2 lack, so use GetWETHAddress there.
func (r *WrappedTokenGatewayReader) WETH(ctx context.Context, opts *bind.CallOptions, req *GatewayRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: weth: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeGatewayWETH())
	if err != nil {
		return nil, fmt.Errorf("aavev3: weth: %w", MapRevertError(err))
	}

	out, err := DecodeGatewayWETH(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: weth: %w", err)
	}

	return out, nil
}

// Pool returns the Pool the gateway at req.Contract is bound to, which gateways that take the pool per call lack.
func (r *WrappedTokenGatewayReader) Pool(ctx context.Context, opts *bind.CallOptions, req *GatewayRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: pool: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeProtocolPool())
	if err != nil {
		return nil, fmt.Errorf("aavev3: pool: %w", MapRevertError(err))
	}

	out, err := DecodeProtocolPool(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: pool: %w", err)
	}

	return out, nil
}

// GetWETHAddress returns the wrapped native token of the gateway at req.Contract, which every gateway version has.
func (r *WrappedTokenGatewayReader) GetWETHAddress(ctx context.Context, opts *bind.CallOptions, req *GatewayRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: getWETHAddress: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeGetWETHAddress())
	if err != nil {
		return nil, fmt.Errorf("aavev3: getWETHAddress: %w", MapRevertError(err))
	}

	out, err := DecodeGetWETHAddress(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getWETHAddress: %w", err)
	}

	return out, nil
}
