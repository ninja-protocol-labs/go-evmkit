package ethena

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc4626"
)

var _ IStakedVaultReader = (*StakedVaultReader)(nil)

// IStakedVaultReader is the read surface StakedUSDeV2 and StakedENA share beyond ERC-4626, plus simulations of their deposits, withdrawals and cooldowns with Ethena error mapping.
type IStakedVaultReader interface {
	Silo(ctx context.Context, opts *bind.CallOptions, req *StakedVaultRequest) (*types.Address, error)
	CooldownDuration(ctx context.Context, opts *bind.CallOptions, req *StakedVaultRequest) (*big.Int, error)
	MaxCooldownDuration(ctx context.Context, opts *bind.CallOptions, req *StakedVaultRequest) (*big.Int, error)
	Cooldowns(ctx context.Context, opts *bind.CallOptions, req *CooldownsRequest) (*UserCooldown, error)
	GetUnvestedAmount(ctx context.Context, opts *bind.CallOptions, req *StakedVaultRequest) (*big.Int, error)
	VestingAmount(ctx context.Context, opts *bind.CallOptions, req *StakedVaultRequest) (*big.Int, error)
	LastDistributionTimestamp(ctx context.Context, opts *bind.CallOptions, req *StakedVaultRequest) (*big.Int, error)
	CallDeposit(ctx context.Context, opts *bind.CallOptions, req *erc4626.DepositRequest) (*big.Int, error)
	CallMint(ctx context.Context, opts *bind.CallOptions, req *erc4626.MintRequest) (*big.Int, error)
	CallWithdraw(ctx context.Context, opts *bind.CallOptions, req *erc4626.WithdrawRequest) (*big.Int, error)
	CallRedeem(ctx context.Context, opts *bind.CallOptions, req *erc4626.RedeemRequest) (*big.Int, error)
	CallCooldownAssets(ctx context.Context, opts *bind.CallOptions, req *CooldownAssetsRequest) (*big.Int, error)
	CallCooldownShares(ctx context.Context, opts *bind.CallOptions, req *CooldownSharesRequest) (*big.Int, error)
	CallUnstake(ctx context.Context, opts *bind.CallOptions, req *UnstakeRequest) error
}

// StakedVaultReader implements IStakedVaultReader over a Client for sUSDe and sENA.
type StakedVaultReader struct {
	c rpc.Client
}

// NewStakedVaultReader returns a StakedVaultReader calling contracts via c.
func NewStakedVaultReader(c rpc.Client) *StakedVaultReader {
	return &StakedVaultReader{
		c: c,
	}
}

// Silo returns the silo that holds the cooled-down asset until unstake.
func (r *StakedVaultReader) Silo(ctx context.Context, opts *bind.CallOptions, req *StakedVaultRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("ethena: silo: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeSilo())
	if err != nil {
		return nil, fmt.Errorf("ethena: silo: %w", MapRevertError(err))
	}

	out, err := DecodeSilo(data)
	if err != nil {
		return nil, fmt.Errorf("ethena: silo: %w", err)
	}

	return out, nil
}

// CooldownDuration returns the cooldown in seconds: zero opens withdraw and redeem and closes the cooldowns, nonzero the reverse; read it at the block you send.
func (r *StakedVaultReader) CooldownDuration(ctx context.Context, opts *bind.CallOptions, req *StakedVaultRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("ethena: cooldownDuration: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeCooldownDuration())
	if err != nil {
		return nil, fmt.Errorf("ethena: cooldownDuration: %w", MapRevertError(err))
	}

	out, err := DecodeCooldownDuration(data)
	if err != nil {
		return nil, fmt.Errorf("ethena: cooldownDuration: %w", err)
	}

	return out, nil
}

// MaxCooldownDuration returns the longest cooldown in seconds the admin can set.
func (r *StakedVaultReader) MaxCooldownDuration(ctx context.Context, opts *bind.CallOptions, req *StakedVaultRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("ethena: maxCooldownDuration: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeMaxCooldownDuration())
	if err != nil {
		return nil, fmt.Errorf("ethena: maxCooldownDuration: %w", MapRevertError(err))
	}

	out, err := DecodeMaxCooldownDuration(data)
	if err != nil {
		return nil, fmt.Errorf("ethena: maxCooldownDuration: %w", err)
	}

	return out, nil
}

// Cooldowns returns req.User's pending cooldown, which unstake pays once the block time reaches CooldownEnd or the cooldown duration is zero.
func (r *StakedVaultReader) Cooldowns(ctx context.Context, opts *bind.CallOptions, req *CooldownsRequest) (*UserCooldown, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("ethena: cooldowns: %w", err)
	}

	calldata, err := EncodeCooldowns(req.User)
	if err != nil {
		return nil, fmt.Errorf("ethena: cooldowns: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("ethena: cooldowns: %w", MapRevertError(err))
	}

	out, err := DecodeCooldowns(data)
	if err != nil {
		return nil, fmt.Errorf("ethena: cooldowns: %w", err)
	}

	return out, nil
}

// GetUnvestedAmount returns the reward asset the vault holds but has not vested into totalAssets yet.
func (r *StakedVaultReader) GetUnvestedAmount(ctx context.Context, opts *bind.CallOptions, req *StakedVaultRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("ethena: getUnvestedAmount: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeGetUnvestedAmount())
	if err != nil {
		return nil, fmt.Errorf("ethena: getUnvestedAmount: %w", MapRevertError(err))
	}

	out, err := DecodeGetUnvestedAmount(data)
	if err != nil {
		return nil, fmt.Errorf("ethena: getUnvestedAmount: %w", err)
	}

	return out, nil
}

// VestingAmount returns the asset amount the last reward started vesting, including what was still unvested then.
func (r *StakedVaultReader) VestingAmount(ctx context.Context, opts *bind.CallOptions, req *StakedVaultRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("ethena: vestingAmount: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeVestingAmount())
	if err != nil {
		return nil, fmt.Errorf("ethena: vestingAmount: %w", MapRevertError(err))
	}

	out, err := DecodeVestingAmount(data)
	if err != nil {
		return nil, fmt.Errorf("ethena: vestingAmount: %w", err)
	}

	return out, nil
}

// LastDistributionTimestamp returns the Unix second the last reward started its 8-hour vesting.
func (r *StakedVaultReader) LastDistributionTimestamp(ctx context.Context, opts *bind.CallOptions, req *StakedVaultRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("ethena: lastDistributionTimestamp: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeLastDistributionTimestamp())
	if err != nil {
		return nil, fmt.Errorf("ethena: lastDistributionTimestamp: %w", MapRevertError(err))
	}

	out, err := DecodeLastDistributionTimestamp(data)
	if err != nil {
		return nil, fmt.Errorf("ethena: lastDistributionTimestamp: %w", err)
	}

	return out, nil
}

// CallDeposit simulates deposit on req.Contract from opts.From, which is required and pays the asset, returning the shares it would mint.
func (r *StakedVaultReader) CallDeposit(ctx context.Context, opts *bind.CallOptions, req *erc4626.DepositRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("ethena: callDeposit: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return nil, fmt.Errorf("ethena: callDeposit: %w: opts.From is unset, and the vault would pull the asset from the zero address", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("ethena: callDeposit: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := erc4626.EncodeDeposit(req.Assets, req.Receiver)
	if err != nil {
		return nil, fmt.Errorf("ethena: callDeposit: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("ethena: callDeposit: %w", MapRevertError(err))
	}

	out, err := erc4626.DecodeDeposit(data)
	if err != nil {
		return nil, fmt.Errorf("ethena: callDeposit: %w", err)
	}

	return out, nil
}

// CallMint simulates mint on req.Contract from opts.From, which is required and pays the asset, returning the assets it would pull.
func (r *StakedVaultReader) CallMint(ctx context.Context, opts *bind.CallOptions, req *erc4626.MintRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("ethena: callMint: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return nil, fmt.Errorf("ethena: callMint: %w: opts.From is unset, and the vault would pull the asset from the zero address", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("ethena: callMint: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := erc4626.EncodeMint(req.Shares, req.Receiver)
	if err != nil {
		return nil, fmt.Errorf("ethena: callMint: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("ethena: callMint: %w", MapRevertError(err))
	}

	out, err := erc4626.DecodeMint(data)
	if err != nil {
		return nil, fmt.Errorf("ethena: callMint: %w", err)
	}

	return out, nil
}

// CallWithdraw simulates withdraw on req.Contract from opts.From, which is required and must be req.Owner or hold its allowance, returning the shares it would burn; it reverts with ErrOperationNotAllowed while a cooldown duration is set.
func (r *StakedVaultReader) CallWithdraw(ctx context.Context, opts *bind.CallOptions, req *erc4626.WithdrawRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("ethena: callWithdraw: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return nil, fmt.Errorf("ethena: callWithdraw: %w: opts.From is unset, and the vault would spend the shares as the zero address", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("ethena: callWithdraw: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := erc4626.EncodeWithdraw(req.Assets, req.Receiver, req.Owner)
	if err != nil {
		return nil, fmt.Errorf("ethena: callWithdraw: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("ethena: callWithdraw: %w", MapRevertError(err))
	}

	out, err := erc4626.DecodeWithdraw(data)
	if err != nil {
		return nil, fmt.Errorf("ethena: callWithdraw: %w", err)
	}

	return out, nil
}

// CallRedeem simulates redeem on req.Contract from opts.From, which is required and must be req.Owner or hold its allowance, returning the assets it would pay; it reverts with ErrOperationNotAllowed while a cooldown duration is set.
func (r *StakedVaultReader) CallRedeem(ctx context.Context, opts *bind.CallOptions, req *erc4626.RedeemRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("ethena: callRedeem: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return nil, fmt.Errorf("ethena: callRedeem: %w: opts.From is unset, and the vault would spend the shares as the zero address", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("ethena: callRedeem: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := erc4626.EncodeRedeem(req.Shares, req.Receiver, req.Owner)
	if err != nil {
		return nil, fmt.Errorf("ethena: callRedeem: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("ethena: callRedeem: %w", MapRevertError(err))
	}

	out, err := erc4626.DecodeRedeem(data)
	if err != nil {
		return nil, fmt.Errorf("ethena: callRedeem: %w", err)
	}

	return out, nil
}

// CallCooldownAssets simulates cooldownAssets on req.Contract from opts.From, which is required and owns the shares, returning the shares it would burn; it reverts with ErrOperationNotAllowed while the cooldown duration is zero.
func (r *StakedVaultReader) CallCooldownAssets(ctx context.Context, opts *bind.CallOptions, req *CooldownAssetsRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("ethena: callCooldownAssets: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return nil, fmt.Errorf("ethena: callCooldownAssets: %w: opts.From is unset, and the vault would burn the zero address's shares", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("ethena: callCooldownAssets: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeCooldownAssets(req.Assets)
	if err != nil {
		return nil, fmt.Errorf("ethena: callCooldownAssets: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("ethena: callCooldownAssets: %w", MapRevertError(err))
	}

	out, err := DecodeCooldownAssets(data)
	if err != nil {
		return nil, fmt.Errorf("ethena: callCooldownAssets: %w", err)
	}

	return out, nil
}

// CallCooldownShares simulates cooldownShares on req.Contract from opts.From, which is required and owns the shares, returning the assets it would move into the cooldown; it reverts with ErrOperationNotAllowed while the cooldown duration is zero.
func (r *StakedVaultReader) CallCooldownShares(ctx context.Context, opts *bind.CallOptions, req *CooldownSharesRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("ethena: callCooldownShares: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return nil, fmt.Errorf("ethena: callCooldownShares: %w: opts.From is unset, and the vault would burn the zero address's shares", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("ethena: callCooldownShares: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeCooldownShares(req.Shares)
	if err != nil {
		return nil, fmt.Errorf("ethena: callCooldownShares: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("ethena: callCooldownShares: %w", MapRevertError(err))
	}

	out, err := DecodeCooldownShares(data)
	if err != nil {
		return nil, fmt.Errorf("ethena: callCooldownShares: %w", err)
	}

	return out, nil
}

// CallUnstake simulates unstake on req.Contract from opts.From, which is required and owns the cooldown, returning nil when it would pay out; read Cooldowns for the amount.
func (r *StakedVaultReader) CallUnstake(ctx context.Context, opts *bind.CallOptions, req *UnstakeRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("ethena: callUnstake: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return fmt.Errorf("ethena: callUnstake: %w: opts.From is unset, and the vault would pay out the zero address's empty cooldown", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return fmt.Errorf("ethena: callUnstake: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeUnstake(req.Receiver)
	if err != nil {
		return fmt.Errorf("ethena: callUnstake: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("ethena: callUnstake: %w", MapRevertError(err))
	}

	return nil
}
