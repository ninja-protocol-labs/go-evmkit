package v4

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IPositionManagerPermitReader = (*PositionManagerPermitReader)(nil)

// IPositionManagerPermitReader is the read surface of IPositionManagerPermit.
type IPositionManagerPermitReader interface {
	CallPermit2Permit(ctx context.Context, opts *bind.CallOptions, req *Permit2PermitRequest) ([]byte, error)
	CallPermit2PermitBatch(ctx context.Context, opts *bind.CallOptions, req *Permit2PermitBatchRequest) ([]byte, error)
}

// PositionManagerPermitReader implements IPositionManagerPermitReader over a Client.
type PositionManagerPermitReader struct {
	c rpc.Client
}

// NewPositionManagerPermitReader returns a PositionManagerPermitReader calling contracts via c.
func NewPositionManagerPermitReader(c rpc.Client) *PositionManagerPermitReader {
	return &PositionManagerPermitReader{
		c: c,
	}
}

// CallPermit2Permit runs Permit2Forwarder.permit via eth_call as opts.From, returning the inner permit2 revert data (empty on success) or the revert.
func (r *PositionManagerPermitReader) CallPermit2Permit(ctx context.Context, opts *bind.CallOptions, req *Permit2PermitRequest) ([]byte, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv4: callPermit2Permit: %w", err)
	}

	calldata, err := EncodePermit2Permit(req.Owner, req.PermitSingle, req.Signature)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: callPermit2Permit: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: callPermit2Permit: %w", mapPositionManagerRevertError(err))
	}

	out, err := DecodePermit2Permit(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: callPermit2Permit: %w", err)
	}

	return out, nil
}

// CallPermit2PermitBatch runs Permit2Forwarder.permitBatch via eth_call as opts.From, returning the inner permit2 revert data (empty on success) or the revert.
func (r *PositionManagerPermitReader) CallPermit2PermitBatch(ctx context.Context, opts *bind.CallOptions, req *Permit2PermitBatchRequest) ([]byte, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv4: callPermit2PermitBatch: %w", err)
	}

	calldata, err := EncodePermit2PermitBatch(req.Owner, req.PermitBatch, req.Signature)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: callPermit2PermitBatch: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: callPermit2PermitBatch: %w", mapPositionManagerRevertError(err))
	}

	out, err := DecodePermit2PermitBatch(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: callPermit2PermitBatch: %w", err)
	}

	return out, nil
}
