package ethena

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc4626"
)

var _ IStakedVaultWriter = (*StakedVaultWriter)(nil)

// IStakedVaultWriter sends the sUSDe and sENA deposits, withdrawals and cooldowns with Ethena error mapping; rewarder and admin calls are left out.
type IStakedVaultWriter interface {
	Deposit(ctx context.Context, opts *bind.TransactOptions, req *erc4626.DepositRequest) (core.Transaction, error)
	Mint(ctx context.Context, opts *bind.TransactOptions, req *erc4626.MintRequest) (core.Transaction, error)
	Withdraw(ctx context.Context, opts *bind.TransactOptions, req *erc4626.WithdrawRequest) (core.Transaction, error)
	Redeem(ctx context.Context, opts *bind.TransactOptions, req *erc4626.RedeemRequest) (core.Transaction, error)
	CooldownAssets(ctx context.Context, opts *bind.TransactOptions, req *CooldownAssetsRequest) (core.Transaction, error)
	CooldownShares(ctx context.Context, opts *bind.TransactOptions, req *CooldownSharesRequest) (core.Transaction, error)
	Unstake(ctx context.Context, opts *bind.TransactOptions, req *UnstakeRequest) (core.Transaction, error)
}

// StakedVaultWriter signs and sends sUSDe and sENA transactions over a Client.
type StakedVaultWriter struct {
	c rpc.Client
}

// NewStakedVaultWriter returns a StakedVaultWriter sending transactions via c.
func NewStakedVaultWriter(c rpc.Client) *StakedVaultWriter {
	return &StakedVaultWriter{
		c: c,
	}
}

// Deposit sends deposit(assets, receiver) on req.Contract, pulling req.Assets of the asset from the signer, which must have approved req.Contract.
func (w *StakedVaultWriter) Deposit(ctx context.Context, opts *bind.TransactOptions, req *erc4626.DepositRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("ethena: deposit: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("ethena: deposit: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := erc4626.EncodeDeposit(req.Assets, req.Receiver)
	if err != nil {
		return nil, fmt.Errorf("ethena: deposit: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("ethena: deposit: %w", MapRevertError(err))
	}

	return signed, nil
}

// Mint sends mint(shares, receiver) on req.Contract, pulling the asset cost from the signer, which must have approved req.Contract.
func (w *StakedVaultWriter) Mint(ctx context.Context, opts *bind.TransactOptions, req *erc4626.MintRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("ethena: mint: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("ethena: mint: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := erc4626.EncodeMint(req.Shares, req.Receiver)
	if err != nil {
		return nil, fmt.Errorf("ethena: mint: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("ethena: mint: %w", MapRevertError(err))
	}

	return signed, nil
}

// Withdraw sends withdraw(assets, receiver, owner) on req.Contract, which only works while the cooldown duration is zero.
func (w *StakedVaultWriter) Withdraw(ctx context.Context, opts *bind.TransactOptions, req *erc4626.WithdrawRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("ethena: withdraw: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("ethena: withdraw: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := erc4626.EncodeWithdraw(req.Assets, req.Receiver, req.Owner)
	if err != nil {
		return nil, fmt.Errorf("ethena: withdraw: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("ethena: withdraw: %w", MapRevertError(err))
	}

	return signed, nil
}

// Redeem sends redeem(shares, receiver, owner) on req.Contract, which only works while the cooldown duration is zero.
func (w *StakedVaultWriter) Redeem(ctx context.Context, opts *bind.TransactOptions, req *erc4626.RedeemRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("ethena: redeem: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("ethena: redeem: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := erc4626.EncodeRedeem(req.Shares, req.Receiver, req.Owner)
	if err != nil {
		return nil, fmt.Errorf("ethena: redeem: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("ethena: redeem: %w", MapRevertError(err))
	}

	return signed, nil
}

// CooldownAssets sends cooldownAssets(assets) on req.Contract, burning the signer's shares worth req.Assets into its cooldown and restarting the cooldown end for the whole amount.
func (w *StakedVaultWriter) CooldownAssets(ctx context.Context, opts *bind.TransactOptions, req *CooldownAssetsRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("ethena: cooldownAssets: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("ethena: cooldownAssets: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeCooldownAssets(req.Assets)
	if err != nil {
		return nil, fmt.Errorf("ethena: cooldownAssets: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("ethena: cooldownAssets: %w", MapRevertError(err))
	}

	return signed, nil
}

// CooldownShares sends cooldownShares(shares) on req.Contract, burning req.Shares of the signer's vault shares into its cooldown and restarting the cooldown end for the whole amount.
func (w *StakedVaultWriter) CooldownShares(ctx context.Context, opts *bind.TransactOptions, req *CooldownSharesRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("ethena: cooldownShares: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("ethena: cooldownShares: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeCooldownShares(req.Shares)
	if err != nil {
		return nil, fmt.Errorf("ethena: cooldownShares: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("ethena: cooldownShares: %w", MapRevertError(err))
	}

	return signed, nil
}

// Unstake sends unstake(receiver) on req.Contract, paying the signer's whole cooldown to req.Receiver once it has ended or the cooldown duration is zero.
func (w *StakedVaultWriter) Unstake(ctx context.Context, opts *bind.TransactOptions, req *UnstakeRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("ethena: unstake: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("ethena: unstake: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeUnstake(req.Receiver)
	if err != nil {
		return nil, fmt.Errorf("ethena: unstake: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("ethena: unstake: %w", MapRevertError(err))
	}

	return signed, nil
}
