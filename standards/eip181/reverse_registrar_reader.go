package eip181

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IReverseRegistrarReader = (*ReverseRegistrarReader)(nil)

// IReverseRegistrarReader is the read surface of IReverseRegistrar.
type IReverseRegistrarReader interface {
	Node(ctx context.Context, opts *bind.CallOptions, req *NodeRequest) (*types.Hash, error)
}

// ReverseRegistrarReader implements IReverseRegistrarReader over a Client.
type ReverseRegistrarReader struct {
	c rpc.Client
}

// NewReverseRegistrarReader returns a ReverseRegistrarReader calling contracts via c.
func NewReverseRegistrarReader(c rpc.Client) *ReverseRegistrarReader {
	return &ReverseRegistrarReader{
		c: c,
	}
}

// Node returns the registrar's node(addr), which must equal ReverseNode(addr).
func (r *ReverseRegistrarReader) Node(ctx context.Context, opts *bind.CallOptions, req *NodeRequest) (*types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("eip181: node: %w", err)
	}

	calldata, err := EncodeNode(req.Addr)
	if err != nil {
		return nil, fmt.Errorf("eip181: node: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("eip181: node: %w", err)
	}

	node, err := DecodeNode(data)
	if err != nil {
		return nil, fmt.Errorf("eip181: node: %w", err)
	}
	return node, nil
}
