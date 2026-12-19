package erc6551

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IERC6551ExecutableReader = (*ERC6551ExecutableReader)(nil)

// IERC6551ExecutableReader is the read surface of IERC6551Executable.
type IERC6551ExecutableReader interface {
	CallExecute(ctx context.Context, opts *bind.CallOptions, req *ExecuteRequest) ([]byte, error)
}

// ERC6551ExecutableReader implements IERC6551ExecutableReader over a Client.
type ERC6551ExecutableReader struct {
	c rpc.Client
}

// NewERC6551ExecutableReader returns an ERC6551ExecutableReader calling contracts via c.
func NewERC6551ExecutableReader(c rpc.Client) *ERC6551ExecutableReader {
	return &ERC6551ExecutableReader{
		c: c,
	}
}

// CallExecute simulates execute and returns what the operation returned, bubbling up a failed operation's revert unchanged.
func (r *ERC6551ExecutableReader) CallExecute(ctx context.Context, opts *bind.CallOptions, req *ExecuteRequest) ([]byte, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc6551: callExecute: %w", err)
	}

	calldata, err := EncodeExecute(req.To, req.Value, req.Data, req.Operation)
	if err != nil {
		return nil, fmt.Errorf("erc6551: callExecute: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc6551: callExecute: %w", MapRevertError(err))
	}

	b, err := DecodeExecute(data)
	if err != nil {
		return nil, fmt.Errorf("erc6551: callExecute: %w", err)
	}
	return b, nil
}
