package v4

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IProtocolFeesReader = (*ProtocolFeesReader)(nil)

// IProtocolFeesReader is the read surface of IProtocolFees.
type IProtocolFeesReader interface {
	ProtocolFeesAccrued(ctx context.Context, opts *bind.CallOptions, req *ProtocolFeesAccruedRequest) (*big.Int, error)
	ProtocolFeeController(ctx context.Context, opts *bind.CallOptions, req *ProtocolFeeControllerRequest) (*types.Address, error)
	CallCollectProtocolFees(ctx context.Context, opts *bind.CallOptions, req *CollectProtocolFeesRequest) (*big.Int, error)
}

// ProtocolFeesReader implements IProtocolFeesReader over a Client.
type ProtocolFeesReader struct {
	c rpc.Client
}

// NewProtocolFeesReader returns a ProtocolFeesReader calling contracts via c.
func NewProtocolFeesReader(c rpc.Client) *ProtocolFeesReader {
	return &ProtocolFeesReader{
		c: c,
	}
}

// ProtocolFeesAccrued returns the protocol fees req.Contract has accrued in req.Currency.
func (r *ProtocolFeesReader) ProtocolFeesAccrued(ctx context.Context, opts *bind.CallOptions, req *ProtocolFeesAccruedRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv4: protocolFeesAccrued: %w", err)
	}

	calldata, err := EncodeProtocolFeesAccrued(req.Currency)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: protocolFeesAccrued: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: protocolFeesAccrued: %w", mapPoolManagerRevertError(err))
	}

	out, err := DecodeProtocolFeesAccrued(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: protocolFeesAccrued: %w", err)
	}

	return out, nil
}

// ProtocolFeeController returns req.Contract's protocol fee controller, the only account allowed to SetProtocolFee/CollectProtocolFees.
func (r *ProtocolFeesReader) ProtocolFeeController(ctx context.Context, opts *bind.CallOptions, req *ProtocolFeeControllerRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv4: protocolFeeController: %w", err)
	}

	calldata, err := EncodeProtocolFeeController()
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: protocolFeeController: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: protocolFeeController: %w", mapPoolManagerRevertError(err))
	}

	out, err := DecodeProtocolFeeController(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: protocolFeeController: %w", err)
	}

	return out, nil
}

// CallCollectProtocolFees runs collectProtocolFees via eth_call as opts.From, returning the amount it would collect or the revert.
func (r *ProtocolFeesReader) CallCollectProtocolFees(ctx context.Context, opts *bind.CallOptions, req *CollectProtocolFeesRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv4: callCollectProtocolFees: %w", err)
	}

	calldata, err := EncodeCollectProtocolFees(req.Recipient, req.Currency, req.Amount)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: callCollectProtocolFees: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: callCollectProtocolFees: %w", mapPoolManagerRevertError(err))
	}

	out, err := DecodeCollectProtocolFees(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: callCollectProtocolFees: %w", err)
	}

	return out, nil
}
