package erc7575

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IERC7575Reader = (*ERC7575Reader)(nil)

// IERC7575Reader is the read surface of IERC7575.
type IERC7575Reader interface {
	Share(ctx context.Context, opts *bind.CallOptions, req *ShareRequest) (*types.Address, error)
	Vault(ctx context.Context, opts *bind.CallOptions, req *VaultRequest) (*types.Address, error)
}

// ERC7575Reader implements IERC7575Reader over a Client.
type ERC7575Reader struct {
	c rpc.Client
}

// NewERC7575Reader returns an ERC7575Reader calling contracts via c.
func NewERC7575Reader(c rpc.Client) *ERC7575Reader {
	return &ERC7575Reader{
		c: c,
	}
}

// Share returns the ERC-20 share token req.Contract mints, which may be the vault itself.
func (r *ERC7575Reader) Share(ctx context.Context, opts *bind.CallOptions, req *ShareRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc7575: share: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeShare())
	if err != nil {
		return nil, fmt.Errorf("erc7575: share: %w", MapRevertError(err))
	}

	out, err := DecodeShare(data)
	if err != nil {
		return nil, fmt.Errorf("erc7575: share: %w", err)
	}

	return out, nil
}

// Vault returns the vault the share token at req.Contract links to req.Asset, where the zero address means none.
func (r *ERC7575Reader) Vault(ctx context.Context, opts *bind.CallOptions, req *VaultRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc7575: vault: %w", err)
	}

	calldata, err := EncodeVault(req.Asset)
	if err != nil {
		return nil, fmt.Errorf("erc7575: vault: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc7575: vault: %w", MapRevertError(err))
	}

	out, err := DecodeVault(data)
	if err != nil {
		return nil, fmt.Errorf("erc7575: vault: %w", err)
	}

	return out, nil
}
