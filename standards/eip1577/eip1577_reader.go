package eip1577

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IEIP1577Reader = (*EIP1577Reader)(nil)

// IEIP1577Reader is the read surface of IEIP1577.
type IEIP1577Reader interface {
	Contenthash(ctx context.Context, opts *bind.CallOptions, req *ContenthashRequest) ([]byte, error)
}

// EIP1577Reader implements IEIP1577Reader over a Client.
type EIP1577Reader struct {
	c rpc.Client
}

// NewEIP1577Reader returns an EIP1577Reader calling contracts via c.
func NewEIP1577Reader(c rpc.Client) *EIP1577Reader {
	return &EIP1577Reader{
		c: c,
	}
}

// Contenthash calls contenthash(req.Node) on the resolver req.Contract, where empty means none (see SplitContenthash and FormatContenthash).
func (r *EIP1577Reader) Contenthash(ctx context.Context, opts *bind.CallOptions, req *ContenthashRequest) ([]byte, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("eip1577: contenthash: %w", err)
	}

	calldata, err := EncodeContenthash(req.Node)
	if err != nil {
		return nil, fmt.Errorf("eip1577: contenthash: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("eip1577: contenthash: %w", err)
	}

	contenthash, err := DecodeContenthash(data)
	if err != nil {
		return nil, fmt.Errorf("eip1577: contenthash: %w", err)
	}
	return contenthash, nil
}
