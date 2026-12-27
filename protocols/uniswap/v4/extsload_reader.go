package v4

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IExtsloadReader = (*ExtsloadReader)(nil)

// IExtsloadReader is the read surface of IExtsload.
type IExtsloadReader interface {
	Extsload(ctx context.Context, opts *bind.CallOptions, req *ExtsloadRequest) ([32]byte, error)
	ExtsloadRange(ctx context.Context, opts *bind.CallOptions, req *ExtsloadRangeRequest) ([][32]byte, error)
	ExtsloadSlots(ctx context.Context, opts *bind.CallOptions, req *ExtsloadSlotsRequest) ([][32]byte, error)
}

// ExtsloadReader implements IExtsloadReader over a Client.
type ExtsloadReader struct {
	c rpc.Client
}

// NewExtsloadReader returns an ExtsloadReader calling contracts via c.
func NewExtsloadReader(c rpc.Client) *ExtsloadReader {
	return &ExtsloadReader{
		c: c,
	}
}

// Extsload returns the raw storage word at req.Slot on req.Contract.
func (r *ExtsloadReader) Extsload(ctx context.Context, opts *bind.CallOptions, req *ExtsloadRequest) ([32]byte, error) {
	if err := req.Validate(); err != nil {
		return [32]byte{}, fmt.Errorf("uniswapv4: extsload: %w", err)
	}

	calldata, err := EncodeExtsload(req.Slot)
	if err != nil {
		return [32]byte{}, fmt.Errorf("uniswapv4: extsload: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return [32]byte{}, fmt.Errorf("uniswapv4: extsload: %w", mapPoolManagerRevertError(err))
	}

	out, err := DecodeExtsload(data)
	if err != nil {
		return [32]byte{}, fmt.Errorf("uniswapv4: extsload: %w", err)
	}

	return out, nil
}

// ExtsloadRange returns the req.NSlots raw storage words starting at req.StartSlot on req.Contract.
func (r *ExtsloadReader) ExtsloadRange(ctx context.Context, opts *bind.CallOptions, req *ExtsloadRangeRequest) ([][32]byte, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv4: extsloadRange: %w", err)
	}

	calldata, err := EncodeExtsloadRange(req.StartSlot, req.NSlots)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: extsloadRange: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: extsloadRange: %w", mapPoolManagerRevertError(err))
	}

	out, err := DecodeExtsloadRange(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: extsloadRange: %w", err)
	}
	if !ops.BigEqInt(req.NSlots, len(out)) {
		return nil, fmt.Errorf("uniswapv4: extsloadRange: %w: %d words for %s slots", rpc.ErrInvalidResponse, len(out), req.NSlots)
	}

	return out, nil
}

// ExtsloadSlots returns the raw storage word at each of req.Slots on req.Contract.
func (r *ExtsloadReader) ExtsloadSlots(ctx context.Context, opts *bind.CallOptions, req *ExtsloadSlotsRequest) ([][32]byte, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv4: extsloadSlots: %w", err)
	}

	calldata, err := EncodeExtsloadSlots(req.Slots)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: extsloadSlots: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: extsloadSlots: %w", mapPoolManagerRevertError(err))
	}

	out, err := DecodeExtsloadSlots(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: extsloadSlots: %w", err)
	}
	if len(out) != len(req.Slots) {
		return nil, fmt.Errorf("uniswapv4: extsloadSlots: %w: %d words for %d slots", rpc.ErrInvalidResponse, len(out), len(req.Slots))
	}

	return out, nil
}
