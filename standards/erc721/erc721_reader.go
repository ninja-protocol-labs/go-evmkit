package erc721

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IERC721Reader = (*ERC721Reader)(nil)

// IERC721Reader is the read surface of IERC721.
type IERC721Reader interface {
	BalanceOf(ctx context.Context, opts *bind.CallOptions, req *BalanceOfRequest) (*big.Int, error)
	OwnerOf(ctx context.Context, opts *bind.CallOptions, req *OwnerOfRequest) (*types.Address, error)
	GetApproved(ctx context.Context, opts *bind.CallOptions, req *GetApprovedRequest) (*types.Address, error)
	IsApprovedForAll(ctx context.Context, opts *bind.CallOptions, req *IsApprovedForAllRequest) (bool, error)
}

// ERC721Reader implements IERC721Reader over a Client.
type ERC721Reader struct {
	c rpc.Client
}

// NewERC721Reader returns an ERC721Reader calling contracts via c.
func NewERC721Reader(c rpc.Client) *ERC721Reader {
	return &ERC721Reader{
		c: c,
	}
}

// BalanceOf returns req.Owner's balance on req.Contract.
func (r *ERC721Reader) BalanceOf(ctx context.Context, opts *bind.CallOptions, req *BalanceOfRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc721: balanceOf: %w", err)
	}

	calldata, err := EncodeBalanceOf(req.Owner)
	if err != nil {
		return nil, fmt.Errorf("erc721: balanceOf: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc721: balanceOf: %w", MapRevertError(err))
	}

	out, err := DecodeBalanceOf(data)
	if err != nil {
		return nil, fmt.Errorf("erc721: balanceOf: %w", err)
	}

	return out, nil
}

// OwnerOf returns req.TokenID's owner on req.Contract.
func (r *ERC721Reader) OwnerOf(ctx context.Context, opts *bind.CallOptions, req *OwnerOfRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc721: ownerOf: %w", err)
	}

	calldata, err := EncodeOwnerOf(req.TokenID)
	if err != nil {
		return nil, fmt.Errorf("erc721: ownerOf: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc721: ownerOf: %w", MapRevertError(err))
	}

	out, err := DecodeOwnerOf(data)
	if err != nil {
		return nil, fmt.Errorf("erc721: ownerOf: %w", err)
	}

	return out, nil
}

// GetApproved returns req.TokenID's approved address on req.Contract.
func (r *ERC721Reader) GetApproved(ctx context.Context, opts *bind.CallOptions, req *GetApprovedRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc721: getApproved: %w", err)
	}

	calldata, err := EncodeGetApproved(req.TokenID)
	if err != nil {
		return nil, fmt.Errorf("erc721: getApproved: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc721: getApproved: %w", MapRevertError(err))
	}

	out, err := DecodeGetApproved(data)
	if err != nil {
		return nil, fmt.Errorf("erc721: getApproved: %w", err)
	}

	return out, nil
}

// IsApprovedForAll reports whether req.Operator may manage all of req.Owner's tokens.
func (r *ERC721Reader) IsApprovedForAll(ctx context.Context, opts *bind.CallOptions, req *IsApprovedForAllRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("erc721: isApprovedForAll: %w", err)
	}

	calldata, err := EncodeIsApprovedForAll(req.Owner, req.Operator)
	if err != nil {
		return false, fmt.Errorf("erc721: isApprovedForAll: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("erc721: isApprovedForAll: %w", MapRevertError(err))
	}

	out, err := DecodeIsApprovedForAll(data)
	if err != nil {
		return false, fmt.Errorf("erc721: isApprovedForAll: %w", err)
	}

	return out, nil
}
