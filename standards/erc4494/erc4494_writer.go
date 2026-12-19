package erc4494

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IERC4494Writer = (*ERC4494Writer)(nil)

// IERC4494Writer is the write surface of IERC4494.
type IERC4494Writer interface {
	Permit(ctx context.Context, opts *bind.TransactOptions, req *PermitRequest) (core.Transaction, error)
}

// ERC4494Writer implements IERC4494Writer over a Client.
type ERC4494Writer struct {
	c rpc.Client
}

// NewERC4494Writer returns an ERC4494Writer calling contracts via c.
func NewERC4494Writer(c rpc.Client) *ERC4494Writer {
	return &ERC4494Writer{
		c: c,
	}
}

// Permit relays permit(spender, tokenId, deadline, sig) sent by opts.Signer, and anyone may relay the owner's signature.
func (w *ERC4494Writer) Permit(ctx context.Context, opts *bind.TransactOptions, req *PermitRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc4494: permit: %w", err)
	}

	calldata, err := EncodePermit(req.Spender, req.TokenID, req.Deadline, req.Signature)
	if err != nil {
		return nil, fmt.Errorf("erc4494: permit: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("erc4494: permit: %w", MapRevertError(err))
	}

	return signed, nil
}
