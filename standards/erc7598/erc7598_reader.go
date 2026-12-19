package erc7598

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IERC7598Reader = (*ERC7598Reader)(nil)

// IERC7598Reader is the read surface of IERC7598.
type IERC7598Reader interface {
	TransferWithAuthorizationTypehash(ctx context.Context, opts *bind.CallOptions, req *TransferWithAuthorizationTypehashRequest) (*types.Hash, error)
	ReceiveWithAuthorizationTypehash(ctx context.Context, opts *bind.CallOptions, req *ReceiveWithAuthorizationTypehashRequest) (*types.Hash, error)
	CancelAuthorizationTypehash(ctx context.Context, opts *bind.CallOptions, req *CancelAuthorizationTypehashRequest) (*types.Hash, error)
}

// ERC7598Reader implements IERC7598Reader over a Client.
type ERC7598Reader struct {
	c rpc.Client
}

// NewERC7598Reader returns an ERC7598Reader calling contracts via c.
func NewERC7598Reader(c rpc.Client) *ERC7598Reader {
	return &ERC7598Reader{
		c: c,
	}
}

// TransferWithAuthorizationTypehash returns req.Contract's TRANSFER_WITH_AUTHORIZATION_TYPEHASH.
func (r *ERC7598Reader) TransferWithAuthorizationTypehash(ctx context.Context, opts *bind.CallOptions, req *TransferWithAuthorizationTypehashRequest) (*types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc7598: transferWithAuthorizationTypehash: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeTransferWithAuthorizationTypehash())
	if err != nil {
		return nil, fmt.Errorf("erc7598: transferWithAuthorizationTypehash: %w", MapRevertError(err))
	}

	b, err := DecodeTransferWithAuthorizationTypehash(data)
	if err != nil {
		return nil, fmt.Errorf("erc7598: transferWithAuthorizationTypehash: %w", err)
	}

	return types.NewHashFromBytes(b), nil
}

// ReceiveWithAuthorizationTypehash returns req.Contract's RECEIVE_WITH_AUTHORIZATION_TYPEHASH.
func (r *ERC7598Reader) ReceiveWithAuthorizationTypehash(ctx context.Context, opts *bind.CallOptions, req *ReceiveWithAuthorizationTypehashRequest) (*types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc7598: receiveWithAuthorizationTypehash: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeReceiveWithAuthorizationTypehash())
	if err != nil {
		return nil, fmt.Errorf("erc7598: receiveWithAuthorizationTypehash: %w", MapRevertError(err))
	}

	b, err := DecodeReceiveWithAuthorizationTypehash(data)
	if err != nil {
		return nil, fmt.Errorf("erc7598: receiveWithAuthorizationTypehash: %w", err)
	}

	return types.NewHashFromBytes(b), nil
}

// CancelAuthorizationTypehash returns req.Contract's CANCEL_AUTHORIZATION_TYPEHASH.
func (r *ERC7598Reader) CancelAuthorizationTypehash(ctx context.Context, opts *bind.CallOptions, req *CancelAuthorizationTypehashRequest) (*types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc7598: cancelAuthorizationTypehash: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeCancelAuthorizationTypehash())
	if err != nil {
		return nil, fmt.Errorf("erc7598: cancelAuthorizationTypehash: %w", MapRevertError(err))
	}

	b, err := DecodeCancelAuthorizationTypehash(data)
	if err != nil {
		return nil, fmt.Errorf("erc7598: cancelAuthorizationTypehash: %w", err)
	}

	return types.NewHashFromBytes(b), nil
}
