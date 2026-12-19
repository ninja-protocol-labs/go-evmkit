package erc7821

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IERC7821Reader = (*ERC7821Reader)(nil)

// IERC7821Reader is the read surface of IERC7821.
type IERC7821Reader interface {
	SupportsExecutionMode(ctx context.Context, opts *bind.CallOptions, req *SupportsExecutionModeRequest) (bool, error)
	CallExecute(ctx context.Context, opts *bind.CallOptions, req *ExecuteRequest) error
}

// ERC7821Reader implements IERC7821Reader over a Client.
type ERC7821Reader struct {
	c rpc.Client
}

// NewERC7821Reader returns an ERC7821Reader calling contracts via c.
func NewERC7821Reader(c rpc.Client) *ERC7821Reader {
	return &ERC7821Reader{
		c: c,
	}
}

// SupportsExecutionMode reports whether req.Contract accepts req.Mode.
func (r *ERC7821Reader) SupportsExecutionMode(ctx context.Context, opts *bind.CallOptions, req *SupportsExecutionModeRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("erc7821: supportsExecutionMode: %w", err)
	}

	calldata, err := EncodeSupportsExecutionMode(req.Mode)
	if err != nil {
		return false, fmt.Errorf("erc7821: supportsExecutionMode: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("erc7821: supportsExecutionMode: %w", MapRevertError(err))
	}

	ok, err := DecodeSupportsExecutionMode(data)
	if err != nil {
		return false, fmt.Errorf("erc7821: supportsExecutionMode: %w", err)
	}
	return ok, nil
}

// CallExecute runs execute(mode, executionData) via eth_call, where a self-call batch needs opts.From equal to req.Contract.
func (r *ERC7821Reader) CallExecute(ctx context.Context, opts *bind.CallOptions, req *ExecuteRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("erc7821: callExecute: %w", err)
	}

	calldata, err := EncodeExecute(req.Mode, req.ExecutionData)
	if err != nil {
		return fmt.Errorf("erc7821: callExecute: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("erc7821: callExecute: %w", MapRevertError(err))
	}
	return nil
}
