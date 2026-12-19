package erc7821

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IERC7821Writer = (*ERC7821Writer)(nil)

// IERC7821Writer is the write surface of IERC7821.
type IERC7821Writer interface {
	Execute(ctx context.Context, opts *bind.TransactOptions, req *ExecuteRequest) (core.Transaction, error)
}

// ERC7821Writer implements IERC7821Writer over a Client.
type ERC7821Writer struct {
	c rpc.Client
}

// NewERC7821Writer returns an ERC7821Writer calling contracts via c.
func NewERC7821Writer(c rpc.Client) *ERC7821Writer {
	return &ERC7821Writer{
		c: c,
	}
}

// Execute sends execute(mode, executionData) to req.Contract, forwarding opts.Value as msg.value.
func (w *ERC7821Writer) Execute(ctx context.Context, opts *bind.TransactOptions, req *ExecuteRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc7821: execute: %w", err)
	}

	calldata, err := EncodeExecute(req.Mode, req.ExecutionData)
	if err != nil {
		return nil, fmt.Errorf("erc7821: execute: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("erc7821: execute: %w", MapRevertError(err))
	}
	return signed, nil
}
