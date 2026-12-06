// Package erc173 is a client for ERC-173 contract ownership, mirroring IERC173.sol; owner() is promoted from an embedded *erc5313.ERC5313
// and supportsInterface from *erc165.ERC165.
package erc173

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc5313"
)

// IERC173 mirrors IERC173.sol: ERC-5313's owner() plus transferOwnership, and ERC-165 which the spec recommends.
type IERC173 interface {
	erc5313.IERC5313
	erc165.IERC165

	TransferOwnership(ctx context.Context, opts *bind.TransactOptions, req *TransferOwnershipRequest) (core.Transaction, *types.Hash, error)
}

var _ IERC173 = (*ERC173)(nil)

// ERC173 calls any ERC-173 contract over a Client; it holds no contract address.
type ERC173 struct {
	*erc5313.ERC5313
	*erc165.ERC165

	c rpc.Client
}

// New returns an ERC173 calling contracts via cli.
func New(cli rpc.Client) *ERC173 {
	return &ERC173{
		ERC5313: erc5313.New(cli),
		ERC165:  erc165.New(cli),
		c:       cli,
	}
}

// TransferOwnership sends transferOwnership(newOwner); the zero address renounces per ERC-173, though OpenZeppelin Ownable rejects it with ErrInvalidOwner.
func (e *ERC173) TransferOwnership(ctx context.Context, opts *bind.TransactOptions, req *TransferOwnershipRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("erc173: transferOwnership: %w", err)
	}

	calldata, err := EncodeTransferOwnership(req.NewOwner)
	if err != nil {
		return nil, nil, fmt.Errorf("erc173: transferOwnership: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("erc173: transferOwnership: %w", MapRevertError(err))
	}

	return signed, hash, nil
}
