package erc5192

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IERC5192Reader = (*ERC5192Reader)(nil)

// IERC5192Reader is the read surface of IERC5192.
type IERC5192Reader interface {
	Locked(ctx context.Context, opts *bind.CallOptions, req *LockedRequest) (bool, error)
}

// ERC5192Reader implements IERC5192Reader over a Client.
type ERC5192Reader struct {
	c rpc.Client
}

// NewERC5192Reader returns an ERC5192Reader calling contracts via c.
func NewERC5192Reader(c rpc.Client) *ERC5192Reader {
	return &ERC5192Reader{
		c: c,
	}
}

// Locked returns whether req.TokenID is soulbound and reverts for an unowned token, mapped to erc721.ErrNonexistentToken on OpenZeppelin bases.
func (r *ERC5192Reader) Locked(ctx context.Context, opts *bind.CallOptions, req *LockedRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("erc5192: locked: %w", err)
	}

	calldata, err := EncodeLocked(req.TokenID)
	if err != nil {
		return false, fmt.Errorf("erc5192: locked: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("erc5192: locked: %w", MapRevertError(err))
	}

	out, err := DecodeLocked(data)
	if err != nil {
		return false, fmt.Errorf("erc5192: locked: %w", err)
	}

	return out, nil
}
