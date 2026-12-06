// Package eip1577 is a client for the EIP-1577 ENS contenthash profile and its multicodec/CID value format.
package eip1577

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
)

// IEIP1577 is the contenthash resolver profile plus the ERC-165 it must answer.
type IEIP1577 interface {
	erc165.IERC165

	Contenthash(ctx context.Context, opts *bind.CallOptions, req *ContenthashRequest) ([]byte, error)
}

var _ IEIP1577 = (*EIP1577)(nil)

// EIP1577 calls any EIP-1577 resolver over a Client; it holds no contract address.
type EIP1577 struct {
	*erc165.ERC165

	c rpc.Client
}

// New returns an EIP1577 calling resolvers via cli.
func New(cli rpc.Client) *EIP1577 {
	return &EIP1577{
		ERC165: erc165.New(cli),
		c:      cli,
	}
}

// Contenthash calls contenthash(req.Node) on the resolver req.Contract; empty means none, see SplitContenthash and FormatContenthash.
func (e *EIP1577) Contenthash(ctx context.Context, opts *bind.CallOptions, req *ContenthashRequest) ([]byte, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("eip1577: contenthash: %w", err)
	}

	calldata, err := EncodeContenthash(req.Node)
	if err != nil {
		return nil, fmt.Errorf("eip1577: contenthash: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("eip1577: contenthash: %w", err)
	}

	contenthash, err := DecodeContenthash(data)
	if err != nil {
		return nil, fmt.Errorf("eip1577: contenthash: %w", err)
	}
	return contenthash, nil
}
