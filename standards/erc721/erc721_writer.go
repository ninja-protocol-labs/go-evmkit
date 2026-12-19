package erc721

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IERC721Writer = (*ERC721Writer)(nil)

// IERC721Writer is the write surface of IERC721.
type IERC721Writer interface {
	Approve(ctx context.Context, opts *bind.TransactOptions, req *ApproveRequest) (core.Transaction, error)
	SetApprovalForAll(ctx context.Context, opts *bind.TransactOptions, req *SetApprovalForAllRequest) (core.Transaction, error)
	TransferFrom(ctx context.Context, opts *bind.TransactOptions, req *TransferFromRequest) (core.Transaction, error)
	SafeTransferFrom(ctx context.Context, opts *bind.TransactOptions, req *SafeTransferFromRequest) (core.Transaction, error)
	SafeTransferFromWithData(ctx context.Context, opts *bind.TransactOptions, req *SafeTransferFromWithDataRequest) (core.Transaction, error)
}

// ERC721Writer implements IERC721Writer over a Client.
type ERC721Writer struct {
	c rpc.Client
}

// NewERC721Writer returns an ERC721Writer calling contracts via c.
func NewERC721Writer(c rpc.Client) *ERC721Writer {
	return &ERC721Writer{
		c: c,
	}
}

// Approve sends approve(to, tokenId) on req.Contract, signed by opts.Signer.
func (w *ERC721Writer) Approve(ctx context.Context, opts *bind.TransactOptions, req *ApproveRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc721: approve: %w", err)
	}

	calldata, err := EncodeApprove(req.To, req.TokenID)
	if err != nil {
		return nil, fmt.Errorf("erc721: approve: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("erc721: approve: %w", MapRevertError(err))
	}

	return signed, nil
}

// SetApprovalForAll sends setApprovalForAll(operator, approved) on req.Contract, signed by opts.Signer.
func (w *ERC721Writer) SetApprovalForAll(ctx context.Context, opts *bind.TransactOptions, req *SetApprovalForAllRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc721: setApprovalForAll: %w", err)
	}

	calldata, err := EncodeSetApprovalForAll(req.Operator, req.Approved)
	if err != nil {
		return nil, fmt.Errorf("erc721: setApprovalForAll: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("erc721: setApprovalForAll: %w", MapRevertError(err))
	}

	return signed, nil
}

// TransferFrom sends transferFrom(from, to, tokenId) on req.Contract, signed by opts.Signer.
func (w *ERC721Writer) TransferFrom(ctx context.Context, opts *bind.TransactOptions, req *TransferFromRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc721: transferFrom: %w", err)
	}

	calldata, err := EncodeTransferFrom(req.From, req.To, req.TokenID)
	if err != nil {
		return nil, fmt.Errorf("erc721: transferFrom: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("erc721: transferFrom: %w", MapRevertError(err))
	}

	return signed, nil
}

// SafeTransferFrom sends safeTransferFrom(from, to, tokenId) on req.Contract, signed by opts.Signer.
func (w *ERC721Writer) SafeTransferFrom(ctx context.Context, opts *bind.TransactOptions, req *SafeTransferFromRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc721: safeTransferFrom: %w", err)
	}

	calldata, err := EncodeSafeTransferFrom(req.From, req.To, req.TokenID)
	if err != nil {
		return nil, fmt.Errorf("erc721: safeTransferFrom: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("erc721: safeTransferFrom: %w", MapRevertError(err))
	}

	return signed, nil
}

// SafeTransferFromWithData sends safeTransferFrom(from, to, tokenId, data) on req.Contract, signed by opts.Signer.
func (w *ERC721Writer) SafeTransferFromWithData(ctx context.Context, opts *bind.TransactOptions, req *SafeTransferFromWithDataRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc721: safeTransferFromWithData: %w", err)
	}

	calldata, err := EncodeSafeTransferFromWithData(req.From, req.To, req.TokenID, req.Data)
	if err != nil {
		return nil, fmt.Errorf("erc721: safeTransferFromWithData: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("erc721: safeTransferFromWithData: %w", MapRevertError(err))
	}

	return signed, nil
}
