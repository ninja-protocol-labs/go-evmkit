package erc5313

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IERC5313Reader = (*ERC5313Reader)(nil)

// IERC5313Reader is the read surface of IERC5313.
type IERC5313Reader interface {
	Owner(ctx context.Context, opts *bind.CallOptions, req *OwnerRequest) (*types.Address, error)
}

// ERC5313Reader implements IERC5313Reader over a Client.
type ERC5313Reader struct {
	c rpc.Client
}

// NewERC5313Reader returns an ERC5313Reader calling contracts via c.
func NewERC5313Reader(c rpc.Client) *ERC5313Reader {
	return &ERC5313Reader{
		c: c,
	}
}

// Owner returns req.Contract's owner, the zero address once ownership is renounced, though without ERC-165 a same-selector owner() cannot be told apart.
func (r *ERC5313Reader) Owner(ctx context.Context, opts *bind.CallOptions, req *OwnerRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc5313: owner: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeOwner())
	if err != nil {
		return nil, fmt.Errorf("erc5313: owner: %w", MapRevertError(err))
	}

	owner, err := DecodeOwner(data)
	if err != nil {
		return nil, fmt.Errorf("erc5313: owner: %w: %w", ErrNotImplementedERC5313, err)
	}
	return owner, nil
}
