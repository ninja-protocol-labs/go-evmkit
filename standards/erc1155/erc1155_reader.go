package erc1155

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IERC1155Reader = (*ERC1155Reader)(nil)

// IERC1155Reader is the read surface of IERC1155.
type IERC1155Reader interface {
	BalanceOf(ctx context.Context, opts *bind.CallOptions, req *BalanceOfRequest) (*big.Int, error)
	BalanceOfBatch(ctx context.Context, opts *bind.CallOptions, req *BalanceOfBatchRequest) ([]*big.Int, error)
	IsApprovedForAll(ctx context.Context, opts *bind.CallOptions, req *IsApprovedForAllRequest) (bool, error)
}

// ERC1155Reader implements IERC1155Reader over a Client.
type ERC1155Reader struct {
	c rpc.Client
}

// NewERC1155Reader returns an ERC1155Reader calling contracts via c.
func NewERC1155Reader(c rpc.Client) *ERC1155Reader {
	return &ERC1155Reader{
		c: c,
	}
}

// BalanceOf returns req.Account's balance of req.ID on req.Contract.
func (r *ERC1155Reader) BalanceOf(ctx context.Context, opts *bind.CallOptions, req *BalanceOfRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc1155: balanceOf: %w", err)
	}

	calldata, err := EncodeBalanceOf(req.Account, req.ID)
	if err != nil {
		return nil, fmt.Errorf("erc1155: balanceOf: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc1155: balanceOf: %w", MapRevertError(err))
	}

	out, err := DecodeBalanceOf(data)
	if err != nil {
		return nil, fmt.Errorf("erc1155: balanceOf: %w", err)
	}

	return out, nil
}

// BalanceOfBatch returns each req.Accounts[i]'s balance of req.IDs[i] in order, and rpc.ErrInvalidResponse when a reply lacks one balance per pair.
func (r *ERC1155Reader) BalanceOfBatch(ctx context.Context, opts *bind.CallOptions, req *BalanceOfBatchRequest) ([]*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc1155: balanceOfBatch: %w", err)
	}

	calldata, err := EncodeBalanceOfBatch(req.Accounts, req.IDs)
	if err != nil {
		return nil, fmt.Errorf("erc1155: balanceOfBatch: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc1155: balanceOfBatch: %w", MapRevertError(err))
	}

	out, err := DecodeBalanceOfBatch(data)
	if err != nil {
		return nil, fmt.Errorf("erc1155: balanceOfBatch: %w", err)
	}

	if len(out) != len(req.Accounts) {
		return nil, fmt.Errorf("erc1155: balanceOfBatch: %w: %d balances for %d account/id pairs", rpc.ErrInvalidResponse, len(out), len(req.Accounts))
	}

	return out, nil
}

// IsApprovedForAll reports whether req.Operator may manage all of req.Account's tokens.
func (r *ERC1155Reader) IsApprovedForAll(ctx context.Context, opts *bind.CallOptions, req *IsApprovedForAllRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("erc1155: isApprovedForAll: %w", err)
	}

	calldata, err := EncodeIsApprovedForAll(req.Account, req.Operator)
	if err != nil {
		return false, fmt.Errorf("erc1155: isApprovedForAll: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("erc1155: isApprovedForAll: %w", MapRevertError(err))
	}

	out, err := DecodeIsApprovedForAll(data)
	if err != nil {
		return false, fmt.Errorf("erc1155: isApprovedForAll: %w", err)
	}

	return out, nil
}
