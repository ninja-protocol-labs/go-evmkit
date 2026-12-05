// Package erc7575 is a client for ERC-7575 multi-asset vaults, mirroring IERC7575.sol; the ERC-4626 (with ERC-20) and ERC-165 surfaces are
// promoted from an embedded *erc4626.ERC4626 and *erc165.ERC165. Call ERC-20 methods on Share's address, which may differ from the vault.
package erc7575

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc4626"
)

// IERC7575 mirrors IERC7575.sol and IERC7575Share, embedding erc4626 and erc165 since ERC-7575 requires ERC-4626, ERC-20 and ERC-165.
type IERC7575 interface {
	erc4626.IERC4626
	erc165.IERC165

	Share(ctx context.Context, opts *bind.CallOptions, req *ShareRequest) (*types.Address, error)
	Vault(ctx context.Context, opts *bind.CallOptions, req *VaultRequest) (*types.Address, error)
}

var _ IERC7575 = (*ERC7575)(nil)

// ERC7575 calls any ERC-7575 vault or share token over a Client; it holds no address.
type ERC7575 struct {
	*erc4626.ERC4626
	*erc165.ERC165

	c rpc.Client
}

// New returns an ERC7575 calling vaults and share tokens via cli.
func New(cli rpc.Client) *ERC7575 {
	return &ERC7575{
		ERC4626: erc4626.New(cli),
		ERC165:  erc165.New(cli),
		c:       cli,
	}
}

// Share returns the ERC-20 share token req.Contract mints; it may be the vault itself.
func (e *ERC7575) Share(ctx context.Context, opts *bind.CallOptions, req *ShareRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc7575: share: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, EncodeShare())
	if err != nil {
		return nil, fmt.Errorf("erc7575: share: %w", MapRevertError(err))
	}

	out, err := DecodeShare(data)
	if err != nil {
		return nil, fmt.Errorf("erc7575: share: %w", err)
	}

	return out, nil
}

// Vault returns the vault the share token at req.Contract links to req.Asset; the zero address means none.
func (e *ERC7575) Vault(ctx context.Context, opts *bind.CallOptions, req *VaultRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc7575: vault: %w", err)
	}

	calldata, err := EncodeVault(req.Asset)
	if err != nil {
		return nil, fmt.Errorf("erc7575: vault: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc7575: vault: %w", MapRevertError(err))
	}

	out, err := DecodeVault(data)
	if err != nil {
		return nil, fmt.Errorf("erc7575: vault: %w", err)
	}

	return out, nil
}
