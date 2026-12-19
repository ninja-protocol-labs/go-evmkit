package eip634

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IERC634Reader = (*ERC634Reader)(nil)

// IERC634Reader is the read surface of IERC634.
type IERC634Reader interface {
	Text(ctx context.Context, opts *bind.CallOptions, req *TextRequest) (string, error)
}

// ERC634Reader implements IERC634Reader over a Client.
type ERC634Reader struct {
	c rpc.Client
}

// NewERC634Reader returns an ERC634Reader calling contracts via c.
func NewERC634Reader(c rpc.Client) *ERC634Reader {
	return &ERC634Reader{
		c: c,
	}
}

// Text calls text(req.Node, req.Key) on the resolver req.Contract, where "" means the key is not set.
func (r *ERC634Reader) Text(ctx context.Context, opts *bind.CallOptions, req *TextRequest) (string, error) {
	if err := req.Validate(); err != nil {
		return "", fmt.Errorf("eip634: text: %w", err)
	}

	calldata, err := EncodeText(req.Node, req.Key)
	if err != nil {
		return "", fmt.Errorf("eip634: text: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return "", fmt.Errorf("eip634: text: %w", err)
	}

	text, err := DecodeText(data)
	if err != nil {
		return "", fmt.Errorf("eip634: text: %w", err)
	}
	return text, nil
}
