package erc3009

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IERC3009Writer = (*ERC3009Writer)(nil)

// IERC3009Writer is the write surface of IERC3009.
type IERC3009Writer interface {
	TransferWithAuthorization(ctx context.Context, opts *bind.TransactOptions, req *TransferWithAuthorizationRequest) (core.Transaction, error)
	ReceiveWithAuthorization(ctx context.Context, opts *bind.TransactOptions, req *ReceiveWithAuthorizationRequest) (core.Transaction, error)
	CancelAuthorization(ctx context.Context, opts *bind.TransactOptions, req *CancelAuthorizationRequest) (core.Transaction, error)
}

// ERC3009Writer implements IERC3009Writer over a Client.
type ERC3009Writer struct {
	c rpc.Client
}

// NewERC3009Writer returns an ERC3009Writer calling contracts via c.
func NewERC3009Writer(c rpc.Client) *ERC3009Writer {
	return &ERC3009Writer{
		c: c,
	}
}

// TransferWithAuthorization relays transferWithAuthorization on req.Contract, sent and paid for by opts.Signer.
func (w *ERC3009Writer) TransferWithAuthorization(ctx context.Context, opts *bind.TransactOptions, req *TransferWithAuthorizationRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc3009: transferWithAuthorization: %w", err)
	}

	calldata, err := EncodeTransferWithAuthorization(req.Authorization, req.Signature)
	if err != nil {
		return nil, fmt.Errorf("erc3009: transferWithAuthorization: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("erc3009: transferWithAuthorization: %w", MapRevertError(err))
	}

	return signed, nil
}

// ReceiveWithAuthorization submits receiveWithAuthorization on req.Contract, where opts.Signer must be req.Authorization.To.
func (w *ERC3009Writer) ReceiveWithAuthorization(ctx context.Context, opts *bind.TransactOptions, req *ReceiveWithAuthorizationRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc3009: receiveWithAuthorization: %w", err)
	}

	calldata, err := EncodeReceiveWithAuthorization(req.Authorization, req.Signature)
	if err != nil {
		return nil, fmt.Errorf("erc3009: receiveWithAuthorization: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("erc3009: receiveWithAuthorization: %w", MapRevertError(err))
	}

	return signed, nil
}

// CancelAuthorization relays cancelAuthorization on req.Contract, sent and paid for by opts.Signer.
func (w *ERC3009Writer) CancelAuthorization(ctx context.Context, opts *bind.TransactOptions, req *CancelAuthorizationRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc3009: cancelAuthorization: %w", err)
	}

	calldata, err := EncodeCancelAuthorization(req.Authorization, req.Signature)
	if err != nil {
		return nil, fmt.Errorf("erc3009: cancelAuthorization: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("erc3009: cancelAuthorization: %w", MapRevertError(err))
	}

	return signed, nil
}
