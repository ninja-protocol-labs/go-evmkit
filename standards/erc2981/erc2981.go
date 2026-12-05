// Package erc2981 is a client for ERC-2981 NFT royalties, mirroring IERC2981.sol; the ERC-165 surface is promoted from an embedded *erc165.ERC165.
package erc2981

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
)

// IERC2981 mirrors IERC2981.sol, embedding erc165 since ERC-2981 requires ERC-165.
type IERC2981 interface {
	erc165.IERC165

	RoyaltyInfo(ctx context.Context, opts *bind.CallOptions, req *RoyaltyInfoRequest) (*RoyaltyInfo, error)
}

var _ IERC2981 = (*ERC2981)(nil)

// ERC2981 calls any ERC-2981 contract over a Client; it holds no contract address.
type ERC2981 struct {
	*erc165.ERC165

	c rpc.Client
}

// New returns an ERC2981 calling contracts via cli.
func New(cli rpc.Client) *ERC2981 {
	return &ERC2981{
		ERC165: erc165.New(cli),
		c:      cli,
	}
}

// RoyaltyInfo returns who is owed how much royalty when req.TokenID sells for req.SalePrice, in the sale's unit.
func (e *ERC2981) RoyaltyInfo(ctx context.Context, opts *bind.CallOptions, req *RoyaltyInfoRequest) (*RoyaltyInfo, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc2981: royaltyInfo: %w", err)
	}

	calldata, err := EncodeRoyaltyInfo(req.TokenID, req.SalePrice)
	if err != nil {
		return nil, fmt.Errorf("erc2981: royaltyInfo: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc2981: royaltyInfo: %w", MapRevertError(err))
	}

	out, err := DecodeRoyaltyInfo(data)
	if err != nil {
		return nil, fmt.Errorf("erc2981: royaltyInfo: %w", err)
	}

	return out, nil
}
