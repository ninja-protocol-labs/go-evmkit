package erc173

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IERC173Writer = (*ERC173Writer)(nil)

// IERC173Writer is the write surface of IERC173.
type IERC173Writer interface {
	TransferOwnership(ctx context.Context, opts *bind.TransactOptions, req *TransferOwnershipRequest) (core.Transaction, error)
}

// ERC173Writer implements IERC173Writer over a Client.
type ERC173Writer struct {
	c rpc.Client
}

// NewERC173Writer returns an ERC173Writer calling contracts via c.
func NewERC173Writer(c rpc.Client) *ERC173Writer {
	return &ERC173Writer{
		c: c,
	}
}

// TransferOwnership sends transferOwnership(newOwner), where the zero address renounces per ERC-173 but OpenZeppelin Ownable rejects it with ErrInvalidOwner.
func (w *ERC173Writer) TransferOwnership(ctx context.Context, opts *bind.TransactOptions, req *TransferOwnershipRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc173: transferOwnership: %w", err)
	}

	calldata, err := EncodeTransferOwnership(req.NewOwner)
	if err != nil {
		return nil, fmt.Errorf("erc173: transferOwnership: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("erc173: transferOwnership: %w", MapRevertError(err))
	}

	return signed, nil
}
