package erc1155

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IERC1155Writer = (*ERC1155Writer)(nil)

// IERC1155Writer is the write surface of IERC1155.
type IERC1155Writer interface {
	SetApprovalForAll(ctx context.Context, opts *bind.TransactOptions, req *SetApprovalForAllRequest) (core.Transaction, error)
	SafeTransferFrom(ctx context.Context, opts *bind.TransactOptions, req *SafeTransferFromRequest) (core.Transaction, error)
	SafeBatchTransferFrom(ctx context.Context, opts *bind.TransactOptions, req *SafeBatchTransferFromRequest) (core.Transaction, error)
}

// ERC1155Writer implements IERC1155Writer over a Client.
type ERC1155Writer struct {
	c rpc.Client
}

// NewERC1155Writer returns an ERC1155Writer calling contracts via c.
func NewERC1155Writer(c rpc.Client) *ERC1155Writer {
	return &ERC1155Writer{
		c: c,
	}
}

// SetApprovalForAll sends setApprovalForAll(operator, approved) on req.Contract, signed by opts.Signer.
func (w *ERC1155Writer) SetApprovalForAll(ctx context.Context, opts *bind.TransactOptions, req *SetApprovalForAllRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc1155: setApprovalForAll: %w", err)
	}

	calldata, err := EncodeSetApprovalForAll(req.Operator, req.Approved)
	if err != nil {
		return nil, fmt.Errorf("erc1155: setApprovalForAll: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("erc1155: setApprovalForAll: %w", MapRevertError(err))
	}

	return signed, nil
}

// SafeTransferFrom sends safeTransferFrom(from, to, id, value, data) on req.Contract, signed by opts.Signer.
func (w *ERC1155Writer) SafeTransferFrom(ctx context.Context, opts *bind.TransactOptions, req *SafeTransferFromRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc1155: safeTransferFrom: %w", err)
	}

	calldata, err := EncodeSafeTransferFrom(req.From, req.To, req.ID, req.Amount, req.Data)
	if err != nil {
		return nil, fmt.Errorf("erc1155: safeTransferFrom: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("erc1155: safeTransferFrom: %w", MapRevertError(err))
	}

	return signed, nil
}

// SafeBatchTransferFrom sends safeBatchTransferFrom(from, to, ids, values, data) on req.Contract, signed by opts.Signer.
func (w *ERC1155Writer) SafeBatchTransferFrom(ctx context.Context, opts *bind.TransactOptions, req *SafeBatchTransferFromRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc1155: safeBatchTransferFrom: %w", err)
	}

	calldata, err := EncodeSafeBatchTransferFrom(req.From, req.To, req.IDs, req.Amounts, req.Data)
	if err != nil {
		return nil, fmt.Errorf("erc1155: safeBatchTransferFrom: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("erc1155: safeBatchTransferFrom: %w", MapRevertError(err))
	}

	return signed, nil
}
