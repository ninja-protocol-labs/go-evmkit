package erc7674

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
)

var _ IERC7674Writer = (*ERC7674Writer)(nil)

// IERC7674Writer is the write surface of IERC7674.
type IERC7674Writer interface {
	TemporaryApprove(ctx context.Context, opts *bind.TransactOptions, req *TemporaryApproveRequest) (core.Transaction, error)
}

// ERC7674Writer implements IERC7674Writer over a Client.
type ERC7674Writer struct {
	c rpc.Client
}

// NewERC7674Writer returns an ERC7674Writer calling contracts via c.
func NewERC7674Writer(c rpc.Client) *ERC7674Writer {
	return &ERC7674Writer{
		c: c,
	}
}

// TemporaryApprove sends temporaryApprove on its own, so it only helps when a contract or EIP-7702 batch spends in the same transaction.
func (w *ERC7674Writer) TemporaryApprove(ctx context.Context, opts *bind.TransactOptions, req *TemporaryApproveRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc7674: temporaryApprove: %w", err)
	}

	calldata, err := EncodeTemporaryApprove(req.Spender, req.Amount)
	if err != nil {
		return nil, fmt.Errorf("erc7674: temporaryApprove: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("erc7674: temporaryApprove: %w", erc20.MapRevertError(err))
	}
	return signed, nil
}
