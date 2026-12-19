package erc2981

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IERC2981Reader = (*ERC2981Reader)(nil)

// IERC2981Reader is the read surface of IERC2981.
type IERC2981Reader interface {
	RoyaltyInfo(ctx context.Context, opts *bind.CallOptions, req *RoyaltyInfoRequest) (*RoyaltyInfo, error)
}

// ERC2981Reader implements IERC2981Reader over a Client.
type ERC2981Reader struct {
	c rpc.Client
}

// NewERC2981Reader returns an ERC2981Reader calling contracts via c.
func NewERC2981Reader(c rpc.Client) *ERC2981Reader {
	return &ERC2981Reader{
		c: c,
	}
}

// RoyaltyInfo returns who is owed how much royalty when req.TokenID sells for req.SalePrice, in the sale's unit.
func (r *ERC2981Reader) RoyaltyInfo(ctx context.Context, opts *bind.CallOptions, req *RoyaltyInfoRequest) (*RoyaltyInfo, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc2981: royaltyInfo: %w", err)
	}

	calldata, err := EncodeRoyaltyInfo(req.TokenID, req.SalePrice)
	if err != nil {
		return nil, fmt.Errorf("erc2981: royaltyInfo: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc2981: royaltyInfo: %w", MapRevertError(err))
	}

	out, err := DecodeRoyaltyInfo(data)
	if err != nil {
		return nil, fmt.Errorf("erc2981: royaltyInfo: %w", err)
	}

	return out, nil
}
