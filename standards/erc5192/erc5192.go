// Package erc5192 is a client for ERC-5192 minimal soulbound NFTs, mirroring IERC5192.sol; the ERC-721 and ERC-165 surfaces are promoted
// from an embedded *erc721.ERC721. While Locked is true every ERC-721 transfer of the token reverts.
package erc5192

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc721"
)

// IERC5192 mirrors IERC5192.sol, embedding erc721 since ERC-5192 requires ERC-721 and ERC-165.
type IERC5192 interface {
	erc721.IERC721Metadata

	Locked(ctx context.Context, opts *bind.CallOptions, req *LockedRequest) (bool, error)
}

var _ IERC5192 = (*ERC5192)(nil)

// ERC5192 calls any ERC-5192 token over a Client; it holds no contract address.
type ERC5192 struct {
	*erc721.ERC721

	c rpc.Client
}

// New returns an ERC5192 calling tokens via cli.
func New(cli rpc.Client) *ERC5192 {
	return &ERC5192{
		ERC721: erc721.New(cli),
		c:      cli,
	}
}

// Locked returns whether req.TokenID is soulbound; it reverts, mapped to erc721.ErrNonexistentToken on OpenZeppelin bases, for an unowned token.
func (e *ERC5192) Locked(ctx context.Context, opts *bind.CallOptions, req *LockedRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("erc5192: locked: %w", err)
	}

	calldata, err := EncodeLocked(req.TokenID)
	if err != nil {
		return false, fmt.Errorf("erc5192: locked: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("erc5192: locked: %w", MapRevertError(err))
	}

	out, err := DecodeLocked(data)
	if err != nil {
		return false, fmt.Errorf("erc5192: locked: %w", err)
	}

	return out, nil
}
