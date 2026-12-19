package erc6551

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IERC6551ExecutableWriter = (*ERC6551ExecutableWriter)(nil)

// IERC6551ExecutableWriter is the write surface of IERC6551Executable.
type IERC6551ExecutableWriter interface {
	Execute(ctx context.Context, opts *bind.TransactOptions, req *ExecuteRequest) (core.Transaction, error)
}

// ERC6551ExecutableWriter implements IERC6551ExecutableWriter over a Client.
type ERC6551ExecutableWriter struct {
	c rpc.Client
}

// NewERC6551ExecutableWriter returns an ERC6551ExecutableWriter calling contracts via c.
func NewERC6551ExecutableWriter(c rpc.Client) *ERC6551ExecutableWriter {
	return &ERC6551ExecutableWriter{
		c: c,
	}
}

// Execute sends execute from a valid signer, where opts' value is the call's msg.value, separate from req.Value.
func (w *ERC6551ExecutableWriter) Execute(ctx context.Context, opts *bind.TransactOptions, req *ExecuteRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc6551: execute: %w", err)
	}

	calldata, err := EncodeExecute(req.To, req.Value, req.Data, req.Operation)
	if err != nil {
		return nil, fmt.Errorf("erc6551: execute: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("erc6551: execute: %w", MapRevertError(err))
	}
	return signed, nil
}
