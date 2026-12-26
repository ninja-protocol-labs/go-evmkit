package v4

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ ITokenizationSpokeWriter = (*TokenizationSpokeWriter)(nil)

// ITokenizationSpokeWriter sends the TokenizationSpoke writes beyond ERC-4626 and ERC-2612: signed intents, permit deposits, nonce burns and allowance renouncing.
type ITokenizationSpokeWriter interface {
	DepositWithSig(ctx context.Context, opts *bind.TransactOptions, req *TokenizedDepositWithSigRequest) (core.Transaction, error)
	MintWithSig(ctx context.Context, opts *bind.TransactOptions, req *TokenizedMintWithSigRequest) (core.Transaction, error)
	WithdrawWithSig(ctx context.Context, opts *bind.TransactOptions, req *TokenizedWithdrawWithSigRequest) (core.Transaction, error)
	RedeemWithSig(ctx context.Context, opts *bind.TransactOptions, req *TokenizedRedeemWithSigRequest) (core.Transaction, error)
	DepositWithPermit(ctx context.Context, opts *bind.TransactOptions, req *DepositWithPermitRequest) (core.Transaction, error)
	UseNonce(ctx context.Context, opts *bind.TransactOptions, req *UseNonceRequest) (core.Transaction, error)
	UsePermitNonce(ctx context.Context, opts *bind.TransactOptions, req *TokenizationSpokeRequest) (core.Transaction, error)
	RenounceAllowance(ctx context.Context, opts *bind.TransactOptions, req *RenounceAllowanceRequest) (core.Transaction, error)
}

// TokenizationSpokeWriter signs and sends TokenizationSpoke transactions over a Client.
type TokenizationSpokeWriter struct {
	c rpc.Client
}

func NewTokenizationSpokeWriter(c rpc.Client) *TokenizationSpokeWriter {
	return &TokenizationSpokeWriter{
		c: c,
	}
}

// DepositWithSig sends depositWithSig on req.Contract, pulling the asset from req.Params.Depositor, which must have approved req.Contract.
func (w *TokenizationSpokeWriter) DepositWithSig(ctx context.Context, opts *bind.TransactOptions, req *TokenizedDepositWithSigRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: depositWithSig: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("aavev4: depositWithSig: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeTokenizedDepositWithSig(req.Params, req.Signature)
	if err != nil {
		return nil, fmt.Errorf("aavev4: depositWithSig: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev4: depositWithSig: %w", mapTokenizationRevertError(err))
	}

	return signed, nil
}

// MintWithSig sends mintWithSig on req.Contract, pulling the asset cost from req.Params.Depositor, which must have approved req.Contract.
func (w *TokenizationSpokeWriter) MintWithSig(ctx context.Context, opts *bind.TransactOptions, req *TokenizedMintWithSigRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: mintWithSig: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("aavev4: mintWithSig: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeTokenizedMintWithSig(req.Params, req.Signature)
	if err != nil {
		return nil, fmt.Errorf("aavev4: mintWithSig: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev4: mintWithSig: %w", mapTokenizationRevertError(err))
	}

	return signed, nil
}

// WithdrawWithSig sends withdrawWithSig on req.Contract, burning req.Params.Owner's shares without a share allowance.
func (w *TokenizationSpokeWriter) WithdrawWithSig(ctx context.Context, opts *bind.TransactOptions, req *TokenizedWithdrawWithSigRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: withdrawWithSig: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("aavev4: withdrawWithSig: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeTokenizedWithdrawWithSig(req.Params, req.Signature)
	if err != nil {
		return nil, fmt.Errorf("aavev4: withdrawWithSig: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev4: withdrawWithSig: %w", mapTokenizationRevertError(err))
	}

	return signed, nil
}

// RedeemWithSig sends redeemWithSig on req.Contract, burning req.Params.Owner's shares without a share allowance.
func (w *TokenizationSpokeWriter) RedeemWithSig(ctx context.Context, opts *bind.TransactOptions, req *TokenizedRedeemWithSigRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: redeemWithSig: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("aavev4: redeemWithSig: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeTokenizedRedeemWithSig(req.Params, req.Signature)
	if err != nil {
		return nil, fmt.Errorf("aavev4: redeemWithSig: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev4: redeemWithSig: %w", mapTokenizationRevertError(err))
	}

	return signed, nil
}

// DepositWithPermit sends depositWithPermit on req.Contract, which ignores a failing permit and then needs an existing asset allowance.
func (w *TokenizationSpokeWriter) DepositWithPermit(ctx context.Context, opts *bind.TransactOptions, req *DepositWithPermitRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: depositWithPermit: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("aavev4: depositWithPermit: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeDepositWithPermit(req.Assets, req.Receiver, req.Deadline, req.Signature)
	if err != nil {
		return nil, fmt.Errorf("aavev4: depositWithPermit: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev4: depositWithPermit: %w", mapTokenizationRevertError(err))
	}

	return signed, nil
}

// UseNonce burns the caller's next nonce under req.Key, cancelling intents signed with it.
func (w *TokenizationSpokeWriter) UseNonce(ctx context.Context, opts *bind.TransactOptions, req *UseNonceRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: useNonce: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("aavev4: useNonce: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeUseNonce(req.Key)
	if err != nil {
		return nil, fmt.Errorf("aavev4: useNonce: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev4: useNonce: %w", mapTokenizationRevertError(err))
	}

	return signed, nil
}

// UsePermitNonce burns the caller's next share permit nonce, cancelling permits signed with it.
func (w *TokenizationSpokeWriter) UsePermitNonce(ctx context.Context, opts *bind.TransactOptions, req *TokenizationSpokeRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: usePermitNonce: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("aavev4: usePermitNonce: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, EncodeUsePermitNonce())
	if err != nil {
		return signed, fmt.Errorf("aavev4: usePermitNonce: %w", mapTokenizationRevertError(err))
	}

	return signed, nil
}

// RenounceAllowance zeroes the share allowance req.Owner gave the caller, doing nothing when it is already zero.
func (w *TokenizationSpokeWriter) RenounceAllowance(ctx context.Context, opts *bind.TransactOptions, req *RenounceAllowanceRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: renounceAllowance: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("aavev4: renounceAllowance: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeRenounceAllowance(req.Owner)
	if err != nil {
		return nil, fmt.Errorf("aavev4: renounceAllowance: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev4: renounceAllowance: %w", mapTokenizationRevertError(err))
	}

	return signed, nil
}
