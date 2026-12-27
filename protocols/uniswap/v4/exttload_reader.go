package v4

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IExttloadReader = (*ExttloadReader)(nil)

// IExttloadReader is the read surface of IExttload.
type IExttloadReader interface {
	Exttload(ctx context.Context, opts *bind.CallOptions, req *ExttloadRequest) ([32]byte, error)
	ExttloadSlots(ctx context.Context, opts *bind.CallOptions, req *ExttloadSlotsRequest) ([][32]byte, error)
}

// ExttloadReader implements IExttloadReader over a Client.
type ExttloadReader struct {
	c rpc.Client
}

// NewExttloadReader returns an ExttloadReader calling contracts via c.
func NewExttloadReader(c rpc.Client) *ExttloadReader {
	return &ExttloadReader{
		c: c,
	}
}

// Exttload returns the raw transient-storage word at req.Slot on req.Contract, which is always zero outside a transaction.
func (r *ExttloadReader) Exttload(ctx context.Context, opts *bind.CallOptions, req *ExttloadRequest) ([32]byte, error) {
	if err := req.Validate(); err != nil {
		return [32]byte{}, fmt.Errorf("uniswapv4: exttload: %w", err)
	}

	calldata, err := EncodeExttload(req.Slot)
	if err != nil {
		return [32]byte{}, fmt.Errorf("uniswapv4: exttload: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return [32]byte{}, fmt.Errorf("uniswapv4: exttload: %w", mapPoolManagerRevertError(err))
	}

	out, err := DecodeExttload(data)
	if err != nil {
		return [32]byte{}, fmt.Errorf("uniswapv4: exttload: %w", err)
	}

	return out, nil
}

// ExttloadSlots returns the raw transient-storage word at each of req.Slots on req.Contract.
func (r *ExttloadReader) ExttloadSlots(ctx context.Context, opts *bind.CallOptions, req *ExttloadSlotsRequest) ([][32]byte, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv4: exttloadSlots: %w", err)
	}

	calldata, err := EncodeExttloadSlots(req.Slots)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: exttloadSlots: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: exttloadSlots: %w", mapPoolManagerRevertError(err))
	}

	out, err := DecodeExttloadSlots(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: exttloadSlots: %w", err)
	}
	if len(out) != len(req.Slots) {
		return nil, fmt.Errorf("uniswapv4: exttloadSlots: %w: %d words for %d slots", rpc.ErrInvalidResponse, len(out), len(req.Slots))
	}

	return out, nil
}
