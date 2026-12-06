// Package erc5313 is a client for ERC-5313 light contract ownership, mirroring IERC5313.sol: a single owner() read with no ERC-165 id.
package erc5313

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

// IERC5313 mirrors IERC5313.sol.
type IERC5313 interface {
	Owner(ctx context.Context, opts *bind.CallOptions, req *OwnerRequest) (*types.Address, error)
}

var _ IERC5313 = (*ERC5313)(nil)

// ERC5313 calls any ERC-5313 contract over a Client; it holds no contract address.
type ERC5313 struct {
	c rpc.Client
}

// New returns an ERC5313 calling contracts via cli.
func New(cli rpc.Client) *ERC5313 {
	return &ERC5313{
		c: cli,
	}
}

// Owner returns req.Contract's owner, the zero address once ownership is renounced; without ERC-165 a same-selector owner() cannot be told apart.
func (e *ERC5313) Owner(ctx context.Context, opts *bind.CallOptions, req *OwnerRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc5313: owner: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, EncodeOwner())
	if err != nil {
		return nil, fmt.Errorf("erc5313: owner: %w", MapRevertError(err))
	}

	owner, err := DecodeOwner(data)
	if err != nil {
		return nil, fmt.Errorf("erc5313: owner: %w: %w", ErrNotImplementedERC5313, err)
	}
	return owner, nil
}
