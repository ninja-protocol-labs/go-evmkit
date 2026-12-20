package erc7598

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc3009"
)

var _ IERC7598Writer = (*ERC7598Writer)(nil)

// IERC7598Writer is the write surface of IERC7598.
type IERC7598Writer interface {
	TransferWithSignature(ctx context.Context, opts *bind.TransactOptions, req *TransferWithSignatureRequest) (core.Transaction, error)
	ReceiveWithSignature(ctx context.Context, opts *bind.TransactOptions, req *ReceiveWithSignatureRequest) (core.Transaction, error)
	CancelWithSignature(ctx context.Context, opts *bind.TransactOptions, req *CancelWithSignatureRequest) (core.Transaction, error)
	TransferWithAuthorization(ctx context.Context, opts *bind.TransactOptions, req *erc3009.TransferWithAuthorizationRequest) (core.Transaction, error)
	ReceiveWithAuthorization(ctx context.Context, opts *bind.TransactOptions, req *erc3009.ReceiveWithAuthorizationRequest) (core.Transaction, error)
	CancelAuthorization(ctx context.Context, opts *bind.TransactOptions, req *erc3009.CancelAuthorizationRequest) (core.Transaction, error)
}

// ERC7598Writer implements IERC7598Writer over a Client.
type ERC7598Writer struct {
	c rpc.Client
}

// NewERC7598Writer returns an ERC7598Writer calling contracts via c.
func NewERC7598Writer(c rpc.Client) *ERC7598Writer {
	return &ERC7598Writer{
		c: c,
	}
}

// TransferWithSignature relays transferWithAuthorization(..., bytes signature) on req.Contract, sent and paid for by opts.Signer.
func (w *ERC7598Writer) TransferWithSignature(ctx context.Context, opts *bind.TransactOptions, req *TransferWithSignatureRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc7598: transferWithSignature: %w", err)
	}

	calldata, err := EncodeTransferWithSignature(req.Authorization, req.Signature)
	if err != nil {
		return nil, fmt.Errorf("erc7598: transferWithSignature: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("erc7598: transferWithSignature: %w", MapRevertError(err))
	}

	return signed, nil
}

// ReceiveWithSignature submits receiveWithAuthorization(..., bytes signature) on req.Contract, where opts.Signer must be req.Authorization.To.
func (w *ERC7598Writer) ReceiveWithSignature(ctx context.Context, opts *bind.TransactOptions, req *ReceiveWithSignatureRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc7598: receiveWithSignature: %w", err)
	}

	calldata, err := EncodeReceiveWithSignature(req.Authorization, req.Signature)
	if err != nil {
		return nil, fmt.Errorf("erc7598: receiveWithSignature: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("erc7598: receiveWithSignature: %w", MapRevertError(err))
	}

	return signed, nil
}

// CancelWithSignature relays cancelAuthorization(authorizer, nonce, bytes signature) on req.Contract, sent and paid for by opts.Signer.
func (w *ERC7598Writer) CancelWithSignature(ctx context.Context, opts *bind.TransactOptions, req *CancelWithSignatureRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc7598: cancelWithSignature: %w", err)
	}

	calldata, err := EncodeCancelWithSignature(req.Authorization, req.Signature)
	if err != nil {
		return nil, fmt.Errorf("erc7598: cancelWithSignature: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("erc7598: cancelWithSignature: %w", MapRevertError(err))
	}

	return signed, nil
}

// TransferWithAuthorization relays the ERC-3009 (v, r, s) transferWithAuthorization on req.Contract, mapping FiatTokenV2_2 reverts.
func (w *ERC7598Writer) TransferWithAuthorization(ctx context.Context, opts *bind.TransactOptions, req *erc3009.TransferWithAuthorizationRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc7598: transferWithAuthorization: %w", err)
	}

	calldata, err := erc3009.EncodeTransferWithAuthorization(req.Authorization, req.Signature)
	if err != nil {
		return nil, fmt.Errorf("erc7598: transferWithAuthorization: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("erc7598: transferWithAuthorization: %w", MapRevertError(err))
	}

	return signed, nil
}

// ReceiveWithAuthorization submits the ERC-3009 (v, r, s) receiveWithAuthorization on req.Contract, mapping FiatTokenV2_2 reverts.
func (w *ERC7598Writer) ReceiveWithAuthorization(ctx context.Context, opts *bind.TransactOptions, req *erc3009.ReceiveWithAuthorizationRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc7598: receiveWithAuthorization: %w", err)
	}

	calldata, err := erc3009.EncodeReceiveWithAuthorization(req.Authorization, req.Signature)
	if err != nil {
		return nil, fmt.Errorf("erc7598: receiveWithAuthorization: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("erc7598: receiveWithAuthorization: %w", MapRevertError(err))
	}

	return signed, nil
}

// CancelAuthorization relays the ERC-3009 (v, r, s) cancelAuthorization on req.Contract, mapping FiatTokenV2_2 reverts.
func (w *ERC7598Writer) CancelAuthorization(ctx context.Context, opts *bind.TransactOptions, req *erc3009.CancelAuthorizationRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc7598: cancelAuthorization: %w", err)
	}

	calldata, err := erc3009.EncodeCancelAuthorization(req.Authorization, req.Signature)
	if err != nil {
		return nil, fmt.Errorf("erc7598: cancelAuthorization: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("erc7598: cancelAuthorization: %w", MapRevertError(err))
	}

	return signed, nil
}
