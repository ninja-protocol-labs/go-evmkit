// Package erc7674 is a client for ERC-7674 temporary ERC-20 approvals that last one transaction; the ERC-20 surface is promoted from an embedded *erc20.ERC20.
package erc7674

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
)

// IERC7674 mirrors IERC7674, embedding erc20 since ERC-7674 requires ERC-20; Allowance includes the temporary allowance, saturating at the uint256 max.
type IERC7674 interface {
	erc20.IERC20

	CallTemporaryApprove(ctx context.Context, opts *bind.CallOptions, req *TemporaryApproveRequest) (bool, error)

	TemporaryApprove(ctx context.Context, opts *bind.TransactOptions, req *TemporaryApproveRequest) (core.Transaction, *types.Hash, error)
}

var _ IERC7674 = (*ERC7674)(nil)

// ERC7674 calls any ERC-7674 token over a Client; it holds no address.
type ERC7674 struct {
	*erc20.ERC20
	c rpc.Client
}

// New returns an ERC7674 calling tokens via cli.
func New(cli rpc.Client) *ERC7674 {
	return &ERC7674{
		ERC20: erc20.New(cli),
		c:     cli,
	}
}

// CallTemporaryApprove simulates temporaryApprove; the allowance it sets is gone when the simulated call ends.
func (e *ERC7674) CallTemporaryApprove(ctx context.Context, opts *bind.CallOptions, req *TemporaryApproveRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("erc7674: callTemporaryApprove: %w", err)
	}

	calldata, err := EncodeTemporaryApprove(req.Spender, req.Amount)
	if err != nil {
		return false, fmt.Errorf("erc7674: callTemporaryApprove: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("erc7674: callTemporaryApprove: %w", erc20.MapRevertError(err))
	}

	ok, err := DecodeTemporaryApprove(data)
	if err != nil {
		return false, fmt.Errorf("erc7674: callTemporaryApprove: %w", err)
	}
	return ok, nil
}

// TemporaryApprove sends temporaryApprove on its own; only a contract or EIP-7702 batch that spends in the same transaction makes it useful.
func (e *ERC7674) TemporaryApprove(ctx context.Context, opts *bind.TransactOptions, req *TemporaryApproveRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("erc7674: temporaryApprove: %w", err)
	}

	calldata, err := EncodeTemporaryApprove(req.Spender, req.Amount)
	if err != nil {
		return nil, nil, fmt.Errorf("erc7674: temporaryApprove: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("erc7674: temporaryApprove: %w", erc20.MapRevertError(err))
	}
	return signed, hash, nil
}
