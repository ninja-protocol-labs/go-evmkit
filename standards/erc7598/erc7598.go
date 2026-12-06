// Package erc7598 is a client for ERC-7598 contract signatures on ERC-3009 transfers, mirroring solidity/FiatTokenV2_2.sol (Circle stablecoin-evm fc85788).
package erc7598

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc3009"
)

// IERC7598 adds the bytes-signature overloads and typehash getters to erc3009.IERC3009, which ERC-7598 requires.
type IERC7598 interface {
	erc3009.IERC3009

	TransferWithAuthorizationTypehash(ctx context.Context, opts *bind.CallOptions, req *TransferWithAuthorizationTypehashRequest) (*types.Hash, error)
	ReceiveWithAuthorizationTypehash(ctx context.Context, opts *bind.CallOptions, req *ReceiveWithAuthorizationTypehashRequest) (*types.Hash, error)
	CancelAuthorizationTypehash(ctx context.Context, opts *bind.CallOptions, req *CancelAuthorizationTypehashRequest) (*types.Hash, error)

	TransferWithSignature(ctx context.Context, opts *bind.TransactOptions, req *TransferWithSignatureRequest) (core.Transaction, *types.Hash, error)
	ReceiveWithSignature(ctx context.Context, opts *bind.TransactOptions, req *ReceiveWithSignatureRequest) (core.Transaction, *types.Hash, error)
	CancelWithSignature(ctx context.Context, opts *bind.TransactOptions, req *CancelWithSignatureRequest) (core.Transaction, *types.Hash, error)
}

var _ IERC7598 = (*ERC7598)(nil)

// ERC7598 calls any ERC-7598 token over a Client; the ERC-3009 writes are redefined to map FiatTokenV2_2 reverts, the rest is promoted from *erc3009.ERC3009.
type ERC7598 struct {
	*erc3009.ERC3009

	c rpc.Client
}

// New returns an ERC7598 calling tokens via cli.
func New(cli rpc.Client) *ERC7598 {
	return &ERC7598{
		ERC3009: erc3009.New(cli),
		c:       cli,
	}
}

// TransferWithAuthorizationTypehash returns req.Contract's TRANSFER_WITH_AUTHORIZATION_TYPEHASH.
func (e *ERC7598) TransferWithAuthorizationTypehash(ctx context.Context, opts *bind.CallOptions, req *TransferWithAuthorizationTypehashRequest) (*types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc7598: transferWithAuthorizationTypehash: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, EncodeTransferWithAuthorizationTypehash())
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
func (e *ERC7598) ReceiveWithAuthorizationTypehash(ctx context.Context, opts *bind.CallOptions, req *ReceiveWithAuthorizationTypehashRequest) (*types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc7598: receiveWithAuthorizationTypehash: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, EncodeReceiveWithAuthorizationTypehash())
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
func (e *ERC7598) CancelAuthorizationTypehash(ctx context.Context, opts *bind.CallOptions, req *CancelAuthorizationTypehashRequest) (*types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc7598: cancelAuthorizationTypehash: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, EncodeCancelAuthorizationTypehash())
	if err != nil {
		return nil, fmt.Errorf("erc7598: cancelAuthorizationTypehash: %w", MapRevertError(err))
	}

	b, err := DecodeCancelAuthorizationTypehash(data)
	if err != nil {
		return nil, fmt.Errorf("erc7598: cancelAuthorizationTypehash: %w", err)
	}

	return types.NewHashFromBytes(b), nil
}

// TransferWithSignature relays transferWithAuthorization(..., bytes signature) on req.Contract, sent and paid for by opts.Signer.
func (e *ERC7598) TransferWithSignature(ctx context.Context, opts *bind.TransactOptions, req *TransferWithSignatureRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("erc7598: transferWithSignature: %w", err)
	}

	calldata, err := EncodeTransferWithSignature(req.Authorization, req.Signature)
	if err != nil {
		return nil, nil, fmt.Errorf("erc7598: transferWithSignature: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("erc7598: transferWithSignature: %w", MapRevertError(err))
	}

	return signed, hash, nil
}

// ReceiveWithSignature submits receiveWithAuthorization(..., bytes signature) on req.Contract; opts.Signer must be req.Authorization.To.
func (e *ERC7598) ReceiveWithSignature(ctx context.Context, opts *bind.TransactOptions, req *ReceiveWithSignatureRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("erc7598: receiveWithSignature: %w", err)
	}

	calldata, err := EncodeReceiveWithSignature(req.Authorization, req.Signature)
	if err != nil {
		return nil, nil, fmt.Errorf("erc7598: receiveWithSignature: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("erc7598: receiveWithSignature: %w", MapRevertError(err))
	}

	return signed, hash, nil
}

// CancelWithSignature relays cancelAuthorization(authorizer, nonce, bytes signature) on req.Contract, sent and paid for by opts.Signer.
func (e *ERC7598) CancelWithSignature(ctx context.Context, opts *bind.TransactOptions, req *CancelWithSignatureRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("erc7598: cancelWithSignature: %w", err)
	}

	calldata, err := EncodeCancelWithSignature(req.Authorization, req.Signature)
	if err != nil {
		return nil, nil, fmt.Errorf("erc7598: cancelWithSignature: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("erc7598: cancelWithSignature: %w", MapRevertError(err))
	}

	return signed, hash, nil
}

// TransferWithAuthorization relays the ERC-3009 (v, r, s) transferWithAuthorization on req.Contract, mapping FiatTokenV2_2 reverts.
func (e *ERC7598) TransferWithAuthorization(ctx context.Context, opts *bind.TransactOptions, req *erc3009.TransferWithAuthorizationRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("erc7598: transferWithAuthorization: %w", err)
	}

	calldata, err := erc3009.EncodeTransferWithAuthorization(req.Authorization, req.Signature)
	if err != nil {
		return nil, nil, fmt.Errorf("erc7598: transferWithAuthorization: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("erc7598: transferWithAuthorization: %w", MapRevertError(err))
	}

	return signed, hash, nil
}

// ReceiveWithAuthorization submits the ERC-3009 (v, r, s) receiveWithAuthorization on req.Contract, mapping FiatTokenV2_2 reverts.
func (e *ERC7598) ReceiveWithAuthorization(ctx context.Context, opts *bind.TransactOptions, req *erc3009.ReceiveWithAuthorizationRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("erc7598: receiveWithAuthorization: %w", err)
	}

	calldata, err := erc3009.EncodeReceiveWithAuthorization(req.Authorization, req.Signature)
	if err != nil {
		return nil, nil, fmt.Errorf("erc7598: receiveWithAuthorization: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("erc7598: receiveWithAuthorization: %w", MapRevertError(err))
	}

	return signed, hash, nil
}

// CancelAuthorization relays the ERC-3009 (v, r, s) cancelAuthorization on req.Contract, mapping FiatTokenV2_2 reverts.
func (e *ERC7598) CancelAuthorization(ctx context.Context, opts *bind.TransactOptions, req *erc3009.CancelAuthorizationRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("erc7598: cancelAuthorization: %w", err)
	}

	calldata, err := erc3009.EncodeCancelAuthorization(req.Authorization, req.Signature)
	if err != nil {
		return nil, nil, fmt.Errorf("erc7598: cancelAuthorization: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("erc7598: cancelAuthorization: %w", MapRevertError(err))
	}

	return signed, hash, nil
}
