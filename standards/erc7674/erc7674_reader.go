package erc7674

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
)

var _ IERC7674Reader = (*ERC7674Reader)(nil)

// IERC7674Reader is the read surface of IERC7674.
type IERC7674Reader interface {
	CallTemporaryApprove(ctx context.Context, opts *bind.CallOptions, req *TemporaryApproveRequest) (bool, error)
}

// ERC7674Reader implements IERC7674Reader over a Client.
type ERC7674Reader struct {
	c rpc.Client
}

// NewERC7674Reader returns an ERC7674Reader calling contracts via c.
func NewERC7674Reader(c rpc.Client) *ERC7674Reader {
	return &ERC7674Reader{
		c: c,
	}
}

// CallTemporaryApprove simulates temporaryApprove, and the allowance it sets is gone when the simulated call ends.
func (r *ERC7674Reader) CallTemporaryApprove(ctx context.Context, opts *bind.CallOptions, req *TemporaryApproveRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("erc7674: callTemporaryApprove: %w", err)
	}

	calldata, err := EncodeTemporaryApprove(req.Spender, req.Amount)
	if err != nil {
		return false, fmt.Errorf("erc7674: callTemporaryApprove: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("erc7674: callTemporaryApprove: %w", erc20.MapRevertError(err))
	}

	ok, err := DecodeTemporaryApprove(data)
	if err != nil {
		return false, fmt.Errorf("erc7674: callTemporaryApprove: %w", err)
	}
	return ok, nil
}
