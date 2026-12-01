// Package erc3009 is a client for ERC-3009 transfer with authorization, mirroring solidity/ERC3009.sol (OpenZeppelin v5.7.0).
package erc3009

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc5267"
)

// IERC3009 mirrors OpenZeppelin's ERC3009, embedding erc20 (ERC-3009 requires ERC-20) and erc5267 for the token's signing domain.
type IERC3009 interface {
	erc20.IERC20Metadata
	erc5267.IERC5267

	AuthorizationState(ctx context.Context, opts *bind.CallOptions, req *AuthorizationStateRequest) (bool, error)

	TransferWithAuthorization(ctx context.Context, opts *bind.TransactOptions, req *TransferWithAuthorizationRequest) (core.Transaction, *types.Hash, error)
	ReceiveWithAuthorization(ctx context.Context, opts *bind.TransactOptions, req *ReceiveWithAuthorizationRequest) (core.Transaction, *types.Hash, error)
	CancelAuthorization(ctx context.Context, opts *bind.TransactOptions, req *CancelAuthorizationRequest) (core.Transaction, *types.Hash, error)
}

var _ IERC3009 = (*ERC3009)(nil)

// ERC3009 calls any ERC-3009 token over a Client; it holds no contract address.
type ERC3009 struct {
	*erc20.ERC20
	*erc5267.ERC5267

	c rpc.Client
}

// New returns an ERC3009 calling tokens via cli.
func New(cli rpc.Client) *ERC3009 {
	return &ERC3009{
		ERC20:   erc20.New(cli),
		ERC5267: erc5267.New(cli),
		c:       cli,
	}
}

// AuthorizationState reports whether req.Authorizer's req.Nonce is used or canceled on req.Contract.
func (e *ERC3009) AuthorizationState(ctx context.Context, opts *bind.CallOptions, req *AuthorizationStateRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("erc3009: authorizationState: %w", err)
	}

	calldata, err := EncodeAuthorizationState(req.Authorizer, req.Nonce)
	if err != nil {
		return false, fmt.Errorf("erc3009: authorizationState: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("erc3009: authorizationState: %w", MapRevertError(err))
	}

	used, err := DecodeAuthorizationState(data)
	if err != nil {
		return false, fmt.Errorf("erc3009: authorizationState: %w", err)
	}

	return used, nil
}

// TransferWithAuthorization relays transferWithAuthorization on req.Contract, sent and paid for by opts.Signer.
func (e *ERC3009) TransferWithAuthorization(ctx context.Context, opts *bind.TransactOptions, req *TransferWithAuthorizationRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("erc3009: transferWithAuthorization: %w", err)
	}

	calldata, err := EncodeTransferWithAuthorization(req.Authorization, req.Signature)
	if err != nil {
		return nil, nil, fmt.Errorf("erc3009: transferWithAuthorization: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("erc3009: transferWithAuthorization: %w", MapRevertError(err))
	}

	return signed, hash, nil
}

// ReceiveWithAuthorization submits receiveWithAuthorization on req.Contract; opts.Signer must be req.Authorization.To.
func (e *ERC3009) ReceiveWithAuthorization(ctx context.Context, opts *bind.TransactOptions, req *ReceiveWithAuthorizationRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("erc3009: receiveWithAuthorization: %w", err)
	}

	calldata, err := EncodeReceiveWithAuthorization(req.Authorization, req.Signature)
	if err != nil {
		return nil, nil, fmt.Errorf("erc3009: receiveWithAuthorization: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("erc3009: receiveWithAuthorization: %w", MapRevertError(err))
	}

	return signed, hash, nil
}

// CancelAuthorization relays cancelAuthorization on req.Contract, sent and paid for by opts.Signer.
func (e *ERC3009) CancelAuthorization(ctx context.Context, opts *bind.TransactOptions, req *CancelAuthorizationRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("erc3009: cancelAuthorization: %w", err)
	}

	calldata, err := EncodeCancelAuthorization(req.Authorization, req.Signature)
	if err != nil {
		return nil, nil, fmt.Errorf("erc3009: cancelAuthorization: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("erc3009: cancelAuthorization: %w", MapRevertError(err))
	}

	return signed, hash, nil
}
