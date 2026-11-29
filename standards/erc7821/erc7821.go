// Package erc7821 is a client for ERC-7821 minimal batch executors, mirroring solidity/ERC7821.sol (Solady v0.1.26).
package erc7821

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

// IERC7821 is implemented by *ERC7821.
type IERC7821 interface {
	SupportsExecutionMode(ctx context.Context, opts *bind.CallOptions, req *SupportsExecutionModeRequest) (bool, error)
	CallExecute(ctx context.Context, opts *bind.CallOptions, req *ExecuteRequest) error
	Execute(ctx context.Context, opts *bind.TransactOptions, req *ExecuteRequest) (core.Transaction, *types.Hash, error)
}

var _ IERC7821 = (*ERC7821)(nil)

// ERC7821 calls any ERC-7821 executor over a Client, typically an EIP-7702 delegated EOA; it holds no address.
type ERC7821 struct {
	c rpc.Client
}

// New returns an ERC7821 calling executors via cli.
func New(cli rpc.Client) *ERC7821 {
	return &ERC7821{
		c: cli,
	}
}

// SupportsExecutionMode reports whether req.Contract accepts req.Mode.
func (e *ERC7821) SupportsExecutionMode(ctx context.Context, opts *bind.CallOptions, req *SupportsExecutionModeRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("erc7821: supportsExecutionMode: %w", err)
	}

	calldata, err := EncodeSupportsExecutionMode(req.Mode)
	if err != nil {
		return false, fmt.Errorf("erc7821: supportsExecutionMode: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("erc7821: supportsExecutionMode: %w", MapRevertError(err))
	}

	ok, err := DecodeSupportsExecutionMode(data)
	if err != nil {
		return false, fmt.Errorf("erc7821: supportsExecutionMode: %w", err)
	}
	return ok, nil
}

// CallExecute runs execute(mode, executionData) via eth_call; a self-call batch needs opts.From equal to req.Contract.
func (e *ERC7821) CallExecute(ctx context.Context, opts *bind.CallOptions, req *ExecuteRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("erc7821: callExecute: %w", err)
	}

	calldata, err := EncodeExecute(req.Mode, req.ExecutionData)
	if err != nil {
		return fmt.Errorf("erc7821: callExecute: %w", err)
	}

	if _, err := bind.Call(ctx, e.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("erc7821: callExecute: %w", MapRevertError(err))
	}
	return nil
}

// Execute sends execute(mode, executionData) to req.Contract; opts.Value is forwarded as msg.value.
func (e *ERC7821) Execute(ctx context.Context, opts *bind.TransactOptions, req *ExecuteRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("erc7821: execute: %w", err)
	}

	calldata, err := EncodeExecute(req.Mode, req.ExecutionData)
	if err != nil {
		return nil, nil, fmt.Errorf("erc7821: execute: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("erc7821: execute: %w", MapRevertError(err))
	}
	return signed, hash, nil
}
