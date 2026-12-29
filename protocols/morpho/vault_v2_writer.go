package morpho

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc4626"
)

var _ IVaultV2Writer = (*VaultV2Writer)(nil)

// IVaultV2Writer sends the Vault V2 deposits and withdrawals with Vault V2 error mapping, plus forceDeallocate, accrueInterest and multicall; curator and allocator calls are left out.
type IVaultV2Writer interface {
	Deposit(ctx context.Context, opts *bind.TransactOptions, req *erc4626.DepositRequest) (core.Transaction, error)
	Mint(ctx context.Context, opts *bind.TransactOptions, req *erc4626.MintRequest) (core.Transaction, error)
	Withdraw(ctx context.Context, opts *bind.TransactOptions, req *erc4626.WithdrawRequest) (core.Transaction, error)
	Redeem(ctx context.Context, opts *bind.TransactOptions, req *erc4626.RedeemRequest) (core.Transaction, error)
	ForceDeallocate(ctx context.Context, opts *bind.TransactOptions, req *ForceDeallocateRequest) (core.Transaction, error)
	AccrueInterest(ctx context.Context, opts *bind.TransactOptions, req *VaultV2Request) (core.Transaction, error)
	Multicall(ctx context.Context, opts *bind.TransactOptions, req *VaultV2MulticallRequest) (core.Transaction, error)
}

// VaultV2Writer signs and sends Vault V2 transactions over a Client.
type VaultV2Writer struct {
	c rpc.Client
}

func NewVaultV2Writer(c rpc.Client) *VaultV2Writer {
	return &VaultV2Writer{
		c: c,
	}
}

// Deposit sends deposit(assets, receiver) on req.Contract, pulling req.Assets from the signer, which must have approved req.Contract and pass the send-assets gate.
func (w *VaultV2Writer) Deposit(ctx context.Context, opts *bind.TransactOptions, req *erc4626.DepositRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: deposit: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("morpho: deposit: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := erc4626.EncodeDeposit(req.Assets, req.Receiver)
	if err != nil {
		return nil, fmt.Errorf("morpho: deposit: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("morpho: deposit: %w", mapVaultV2RevertError(err))
	}

	return signed, nil
}

// Mint sends mint(shares, receiver) on req.Contract, pulling the asset cost from the signer, which must have approved req.Contract and pass the send-assets gate.
func (w *VaultV2Writer) Mint(ctx context.Context, opts *bind.TransactOptions, req *erc4626.MintRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: mint: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("morpho: mint: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := erc4626.EncodeMint(req.Shares, req.Receiver)
	if err != nil {
		return nil, fmt.Errorf("morpho: mint: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("morpho: mint: %w", mapVaultV2RevertError(err))
	}

	return signed, nil
}

// Withdraw sends withdraw(assets, receiver, owner) on req.Contract, paying from idle assets and then the liquidity adapter only.
func (w *VaultV2Writer) Withdraw(ctx context.Context, opts *bind.TransactOptions, req *erc4626.WithdrawRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: withdraw: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("morpho: withdraw: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := erc4626.EncodeWithdraw(req.Assets, req.Receiver, req.Owner)
	if err != nil {
		return nil, fmt.Errorf("morpho: withdraw: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("morpho: withdraw: %w", mapVaultV2RevertError(err))
	}

	return signed, nil
}

// Redeem sends redeem(shares, receiver, owner) on req.Contract, paying from idle assets and then the liquidity adapter only.
func (w *VaultV2Writer) Redeem(ctx context.Context, opts *bind.TransactOptions, req *erc4626.RedeemRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: redeem: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("morpho: redeem: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := erc4626.EncodeRedeem(req.Shares, req.Receiver, req.Owner)
	if err != nil {
		return nil, fmt.Errorf("morpho: redeem: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("morpho: redeem: %w", mapVaultV2RevertError(err))
	}

	return signed, nil
}

// ForceDeallocate sends forceDeallocate on req.Contract, moving req.Assets to idle and burning the penalty from req.OnBehalf; anyone may withdraw that idle balance next, so prefer Multicall with the withdrawal.
func (w *VaultV2Writer) ForceDeallocate(ctx context.Context, opts *bind.TransactOptions, req *ForceDeallocateRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: forceDeallocate: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("morpho: forceDeallocate: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeVaultV2ForceDeallocate(req.Adapter, req.Data, req.Assets, req.OnBehalf)
	if err != nil {
		return nil, fmt.Errorf("morpho: forceDeallocate: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("morpho: forceDeallocate: %w", mapVaultV2RevertError(err))
	}

	return signed, nil
}

// AccrueInterest sends accrueInterest() on req.Contract, which anyone may call.
func (w *VaultV2Writer) AccrueInterest(ctx context.Context, opts *bind.TransactOptions, req *VaultV2Request) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: accrueInterest: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("morpho: accrueInterest: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata := EncodeVaultV2AccrueInterest()

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("morpho: accrueInterest: %w", mapVaultV2RevertError(err))
	}

	return signed, nil
}

// Multicall sends multicall(calls) on req.Contract, running each vault call as the signer and reverting all on the first failure.
func (w *VaultV2Writer) Multicall(ctx context.Context, opts *bind.TransactOptions, req *VaultV2MulticallRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: multicall: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("morpho: multicall: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeVaultV2Multicall(req.Calls)
	if err != nil {
		return nil, fmt.Errorf("morpho: multicall: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("morpho: multicall: %w", mapVaultV2RevertError(err))
	}

	return signed, nil
}
