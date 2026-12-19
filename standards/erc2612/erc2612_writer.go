package erc2612

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IERC2612Writer = (*ERC2612Writer)(nil)

// IERC2612Writer is the write surface of IERC2612.
type IERC2612Writer interface {
	Permit(ctx context.Context, opts *bind.TransactOptions, req *PermitRequest) (core.Transaction, error)
}

// ERC2612Writer implements IERC2612Writer over a Client.
type ERC2612Writer struct {
	c rpc.Client
}

// NewERC2612Writer returns an ERC2612Writer calling contracts via c.
func NewERC2612Writer(c rpc.Client) *ERC2612Writer {
	return &ERC2612Writer{
		c: c,
	}
}

// Permit relays permit(owner, spender, value, deadline, v, r, s) on req.Contract, sent by opts.Signer, where req.Signature must come from req.Owner.
func (w *ERC2612Writer) Permit(ctx context.Context, opts *bind.TransactOptions, req *PermitRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc2612: permit: %w", err)
	}

	calldata, err := EncodePermit(req.Owner, req.Spender, req.Amount, req.Deadline, req.Signature)
	if err != nil {
		return nil, fmt.Errorf("erc2612: permit: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("erc2612: permit: %w", MapRevertError(err))
	}

	return signed, nil
}
