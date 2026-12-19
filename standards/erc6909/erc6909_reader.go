package erc6909

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IERC6909Reader = (*ERC6909Reader)(nil)

// IERC6909Reader is the read surface of IERC6909.
type IERC6909Reader interface {
	BalanceOf(ctx context.Context, opts *bind.CallOptions, req *BalanceOfRequest) (*big.Int, error)
	Allowance(ctx context.Context, opts *bind.CallOptions, req *AllowanceRequest) (*big.Int, error)
	IsOperator(ctx context.Context, opts *bind.CallOptions, req *IsOperatorRequest) (bool, error)
	CallApprove(ctx context.Context, opts *bind.CallOptions, req *ApproveRequest) (bool, error)
	CallSetOperator(ctx context.Context, opts *bind.CallOptions, req *SetOperatorRequest) (bool, error)
	CallTransfer(ctx context.Context, opts *bind.CallOptions, req *TransferRequest) (bool, error)
	CallTransferFrom(ctx context.Context, opts *bind.CallOptions, req *TransferFromRequest) (bool, error)
}

// ERC6909Reader implements IERC6909Reader over a Client.
type ERC6909Reader struct {
	c rpc.Client
}

// NewERC6909Reader returns an ERC6909Reader calling contracts via c.
func NewERC6909Reader(c rpc.Client) *ERC6909Reader {
	return &ERC6909Reader{
		c: c,
	}
}

// BalanceOf returns req.Owner's balance of req.ID on req.Contract.
func (r *ERC6909Reader) BalanceOf(ctx context.Context, opts *bind.CallOptions, req *BalanceOfRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc6909: balanceOf: %w", err)
	}

	calldata, err := EncodeBalanceOf(req.Owner, req.ID)
	if err != nil {
		return nil, fmt.Errorf("erc6909: balanceOf: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc6909: balanceOf: %w", MapRevertError(err))
	}

	out, err := DecodeBalanceOf(data)
	if err != nil {
		return nil, fmt.Errorf("erc6909: balanceOf: %w", err)
	}

	return out, nil
}

// Allowance returns how much of req.ID req.Spender may still spend of req.Owner's balance.
func (r *ERC6909Reader) Allowance(ctx context.Context, opts *bind.CallOptions, req *AllowanceRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc6909: allowance: %w", err)
	}

	calldata, err := EncodeAllowance(req.Owner, req.Spender, req.ID)
	if err != nil {
		return nil, fmt.Errorf("erc6909: allowance: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc6909: allowance: %w", MapRevertError(err))
	}

	out, err := DecodeAllowance(data)
	if err != nil {
		return nil, fmt.Errorf("erc6909: allowance: %w", err)
	}

	return out, nil
}

// IsOperator reports whether req.Spender is an operator for all of req.Owner's ids.
func (r *ERC6909Reader) IsOperator(ctx context.Context, opts *bind.CallOptions, req *IsOperatorRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("erc6909: isOperator: %w", err)
	}

	calldata, err := EncodeIsOperator(req.Owner, req.Spender)
	if err != nil {
		return false, fmt.Errorf("erc6909: isOperator: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("erc6909: isOperator: %w", MapRevertError(err))
	}

	out, err := DecodeIsOperator(data)
	if err != nil {
		return false, fmt.Errorf("erc6909: isOperator: %w", err)
	}

	return out, nil
}

// CallApprove runs approve(spender, id, amount) via eth_call as opts.From, returning its result or the revert.
func (r *ERC6909Reader) CallApprove(ctx context.Context, opts *bind.CallOptions, req *ApproveRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("erc6909: callApprove: %w", err)
	}

	calldata, err := EncodeApprove(req.Spender, req.ID, req.Amount)
	if err != nil {
		return false, fmt.Errorf("erc6909: callApprove: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("erc6909: callApprove: %w", MapRevertError(err))
	}

	out, err := DecodeApprove(data)
	if err != nil {
		return false, fmt.Errorf("erc6909: callApprove: %w", err)
	}

	return out, nil
}

// CallSetOperator runs setOperator(spender, approved) via eth_call as opts.From, returning its result or the revert.
func (r *ERC6909Reader) CallSetOperator(ctx context.Context, opts *bind.CallOptions, req *SetOperatorRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("erc6909: callSetOperator: %w", err)
	}

	calldata, err := EncodeSetOperator(req.Spender, req.Approved)
	if err != nil {
		return false, fmt.Errorf("erc6909: callSetOperator: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("erc6909: callSetOperator: %w", MapRevertError(err))
	}

	out, err := DecodeSetOperator(data)
	if err != nil {
		return false, fmt.Errorf("erc6909: callSetOperator: %w", err)
	}

	return out, nil
}

// CallTransfer runs transfer(receiver, id, amount) via eth_call as opts.From, returning its result or the revert.
func (r *ERC6909Reader) CallTransfer(ctx context.Context, opts *bind.CallOptions, req *TransferRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("erc6909: callTransfer: %w", err)
	}

	calldata, err := EncodeTransfer(req.Receiver, req.ID, req.Amount)
	if err != nil {
		return false, fmt.Errorf("erc6909: callTransfer: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("erc6909: callTransfer: %w", MapRevertError(err))
	}

	out, err := DecodeTransfer(data)
	if err != nil {
		return false, fmt.Errorf("erc6909: callTransfer: %w", err)
	}

	return out, nil
}

// CallTransferFrom runs transferFrom(sender, receiver, id, amount) via eth_call as opts.From, returning its result or the revert.
func (r *ERC6909Reader) CallTransferFrom(ctx context.Context, opts *bind.CallOptions, req *TransferFromRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("erc6909: callTransferFrom: %w", err)
	}

	calldata, err := EncodeTransferFrom(req.Sender, req.Receiver, req.ID, req.Amount)
	if err != nil {
		return false, fmt.Errorf("erc6909: callTransferFrom: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("erc6909: callTransferFrom: %w", MapRevertError(err))
	}

	out, err := DecodeTransferFrom(data)
	if err != nil {
		return false, fmt.Errorf("erc6909: callTransferFrom: %w", err)
	}

	return out, nil
}
