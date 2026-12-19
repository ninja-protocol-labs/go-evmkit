package erc3009

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IERC3009Reader = (*ERC3009Reader)(nil)

// IERC3009Reader is the read surface of IERC3009.
type IERC3009Reader interface {
	AuthorizationState(ctx context.Context, opts *bind.CallOptions, req *AuthorizationStateRequest) (bool, error)
}

// ERC3009Reader implements IERC3009Reader over a Client.
type ERC3009Reader struct {
	c rpc.Client
}

// NewERC3009Reader returns an ERC3009Reader calling contracts via c.
func NewERC3009Reader(c rpc.Client) *ERC3009Reader {
	return &ERC3009Reader{
		c: c,
	}
}

// AuthorizationState reports whether req.Authorizer's req.Nonce is used or canceled on req.Contract.
func (r *ERC3009Reader) AuthorizationState(ctx context.Context, opts *bind.CallOptions, req *AuthorizationStateRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("erc3009: authorizationState: %w", err)
	}

	calldata, err := EncodeAuthorizationState(req.Authorizer, req.Nonce)
	if err != nil {
		return false, fmt.Errorf("erc3009: authorizationState: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("erc3009: authorizationState: %w", MapRevertError(err))
	}

	used, err := DecodeAuthorizationState(data)
	if err != nil {
		return false, fmt.Errorf("erc3009: authorizationState: %w", err)
	}

	return used, nil
}
