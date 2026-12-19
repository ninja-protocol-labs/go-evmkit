package erc20

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IERC20Reader = (*ERC20Reader)(nil)

// IERC20Reader is the IERC20 read surface plus eth_call previews of its writes.
type IERC20Reader interface {
	TotalSupply(ctx context.Context, opts *bind.CallOptions, req *TotalSupplyRequest) (*big.Int, error)
	BalanceOf(ctx context.Context, opts *bind.CallOptions, req *BalanceOfRequest) (*big.Int, error)
	Allowance(ctx context.Context, opts *bind.CallOptions, req *AllowanceRequest) (*big.Int, error)
	CallTransfer(ctx context.Context, opts *bind.CallOptions, req *TransferRequest) (bool, error)
	CallApprove(ctx context.Context, opts *bind.CallOptions, req *ApproveRequest) (bool, error)
	CallTransferFrom(ctx context.Context, opts *bind.CallOptions, req *TransferFromRequest) (bool, error)
}

// ERC20Reader reads any ERC-20 token and previews its writes over a Client.
type ERC20Reader struct {
	c rpc.Client
}

// NewERC20Reader returns an ERC20Reader calling tokens via c.
func NewERC20Reader(c rpc.Client) *ERC20Reader {
	return &ERC20Reader{
		c: c,
	}
}

// TotalSupply returns req.Contract's total supply.
func (r *ERC20Reader) TotalSupply(ctx context.Context, opts *bind.CallOptions, req *TotalSupplyRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc20: totalSupply: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeTotalSupply())
	if err != nil {
		return nil, fmt.Errorf("erc20: totalSupply: %w", MapRevertError(err))
	}

	n, err := DecodeTotalSupply(data)
	if err != nil {
		return nil, fmt.Errorf("erc20: totalSupply: %w", err)
	}

	return n, nil
}

// BalanceOf returns req.Account's balance of req.Contract.
func (r *ERC20Reader) BalanceOf(ctx context.Context, opts *bind.CallOptions, req *BalanceOfRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc20: balanceOf: %w", err)
	}

	calldata, err := EncodeBalanceOf(req.Account)
	if err != nil {
		return nil, fmt.Errorf("erc20: balanceOf: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc20: balanceOf: %w", MapRevertError(err))
	}

	n, err := DecodeBalanceOf(data)
	if err != nil {
		return nil, fmt.Errorf("erc20: balanceOf: %w", err)
	}

	return n, nil
}

// Allowance returns how much req.Spender may still spend of req.Owner's req.Contract.
func (r *ERC20Reader) Allowance(ctx context.Context, opts *bind.CallOptions, req *AllowanceRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc20: allowance: %w", err)
	}

	calldata, err := EncodeAllowance(req.Owner, req.Spender)
	if err != nil {
		return nil, fmt.Errorf("erc20: allowance: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc20: allowance: %w", MapRevertError(err))
	}

	n, err := DecodeAllowance(data)
	if err != nil {
		return nil, fmt.Errorf("erc20: allowance: %w", err)
	}

	return n, nil
}

// CallTransfer previews transfer(to, value) via eth_call as opts.From, returning its result or the revert a real transfer would hit.
// An empty return counts as true because tokens like USDT return nothing, so the caller must check that req.Contract is a token.
func (r *ERC20Reader) CallTransfer(ctx context.Context, opts *bind.CallOptions, req *TransferRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("erc20: callTransfer: %w", err)
	}

	calldata, err := EncodeTransfer(req.To, req.Amount)
	if err != nil {
		return false, fmt.Errorf("erc20: callTransfer: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("erc20: callTransfer: %w", MapRevertError(err))
	}

	if len(data) == 0 {
		return true, nil
	}

	out, err := DecodeTransfer(data)
	if err != nil {
		return false, fmt.Errorf("erc20: callTransfer: %w", err)
	}

	return out, nil
}

// CallApprove previews approve(spender, value) via eth_call as opts.From, returning its result or the revert a real approve would hit.
// An empty return counts as true because tokens like USDT return nothing, so the caller must check that req.Contract is a token.
func (r *ERC20Reader) CallApprove(ctx context.Context, opts *bind.CallOptions, req *ApproveRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("erc20: callApprove: %w", err)
	}

	calldata, err := EncodeApprove(req.Spender, req.Amount)
	if err != nil {
		return false, fmt.Errorf("erc20: callApprove: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("erc20: callApprove: %w", MapRevertError(err))
	}

	if len(data) == 0 {
		return true, nil
	}

	out, err := DecodeApprove(data)
	if err != nil {
		return false, fmt.Errorf("erc20: callApprove: %w", err)
	}

	return out, nil
}

// CallTransferFrom previews transferFrom(from, to, value) via eth_call as the spender opts.From, returning its result or the revert a real call would hit.
// An empty return counts as true because tokens like USDT return nothing, so the caller must check that req.Contract is a token.
func (r *ERC20Reader) CallTransferFrom(ctx context.Context, opts *bind.CallOptions, req *TransferFromRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("erc20: callTransferFrom: %w", err)
	}

	calldata, err := EncodeTransferFrom(req.From, req.To, req.Amount)
	if err != nil {
		return false, fmt.Errorf("erc20: callTransferFrom: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("erc20: callTransferFrom: %w", MapRevertError(err))
	}

	if len(data) == 0 {
		return true, nil
	}

	out, err := DecodeTransferFrom(data)
	if err != nil {
		return false, fmt.Errorf("erc20: callTransferFrom: %w", err)
	}

	return out, nil
}
