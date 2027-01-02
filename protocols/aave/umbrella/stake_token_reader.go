package umbrella

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IStakeTokenReader = (*StakeTokenReader)(nil)

// IStakeTokenReader is the UmbrellaStakeToken read surface beyond ERC-4626 and ERC-2612, with Call* simulations of every write.
type IStakeTokenReader interface {
	GetCooldown(ctx context.Context, opts *bind.CallOptions, req *StakeTokenRequest) (*big.Int, error)
	GetUnstakeWindow(ctx context.Context, opts *bind.CallOptions, req *StakeTokenRequest) (*big.Int, error)
	MinAssetsRemaining(ctx context.Context, opts *bind.CallOptions, req *StakeTokenRequest) (*big.Int, error)
	GetMaxSlashableAssets(ctx context.Context, opts *bind.CallOptions, req *StakeTokenRequest) (*big.Int, error)
	LatestAnswer(ctx context.Context, opts *bind.CallOptions, req *StakeTokenRequest) (*big.Int, error)
	RewardsController(ctx context.Context, opts *bind.CallOptions, req *StakeTokenRequest) (*types.Address, error)
	Paused(ctx context.Context, opts *bind.CallOptions, req *StakeTokenRequest) (bool, error)
	GetStakerCooldown(ctx context.Context, opts *bind.CallOptions, req *StakerRequest) (*StakerCooldown, error)
	CooldownNonces(ctx context.Context, opts *bind.CallOptions, req *StakerRequest) (*big.Int, error)
	IsCooldownOperator(ctx context.Context, opts *bind.CallOptions, req *IsCooldownOperatorRequest) (bool, error)
	CallCooldown(ctx context.Context, opts *bind.CallOptions, req *CooldownRequest) error
	CallCooldownOnBehalfOf(ctx context.Context, opts *bind.CallOptions, req *CooldownOnBehalfOfRequest) error
	CallCooldownWithPermit(ctx context.Context, opts *bind.CallOptions, req *CooldownWithPermitRequest) error
	CallSetCooldownOperator(ctx context.Context, opts *bind.CallOptions, req *SetCooldownOperatorRequest) error
	CallDepositWithPermit(ctx context.Context, opts *bind.CallOptions, req *DepositWithPermitRequest) (*big.Int, error)
}

// StakeTokenReader implements IStakeTokenReader over a Client.
type StakeTokenReader struct {
	c rpc.Client
}

// NewStakeTokenReader returns a StakeTokenReader calling contracts via c.
func NewStakeTokenReader(c rpc.Client) *StakeTokenReader {
	return &StakeTokenReader{
		c: c,
	}
}

// GetCooldown returns the seconds between Cooldown and the opening of the withdrawal window.
func (r *StakeTokenReader) GetCooldown(ctx context.Context, opts *bind.CallOptions, req *StakeTokenRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("umbrella: getCooldown: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeGetCooldown())
	if err != nil {
		return nil, fmt.Errorf("umbrella: getCooldown: %w", MapRevertError(err))
	}

	out, err := DecodeGetCooldown(data)
	if err != nil {
		return nil, fmt.Errorf("umbrella: getCooldown: %w", err)
	}

	return out, nil
}

// GetUnstakeWindow returns the seconds the withdrawal window of a cooldown started now stays open.
func (r *StakeTokenReader) GetUnstakeWindow(ctx context.Context, opts *bind.CallOptions, req *StakeTokenRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("umbrella: getUnstakeWindow: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeGetUnstakeWindow())
	if err != nil {
		return nil, fmt.Errorf("umbrella: getUnstakeWindow: %w", MapRevertError(err))
	}

	out, err := DecodeGetUnstakeWindow(data)
	if err != nil {
		return nil, fmt.Errorf("umbrella: getUnstakeWindow: %w", err)
	}

	return out, nil
}

// MinAssetsRemaining returns the assets a slash always leaves in the vault.
func (r *StakeTokenReader) MinAssetsRemaining(ctx context.Context, opts *bind.CallOptions, req *StakeTokenRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("umbrella: minAssetsRemaining: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeMinAssetsRemaining())
	if err != nil {
		return nil, fmt.Errorf("umbrella: minAssetsRemaining: %w", MapRevertError(err))
	}

	out, err := DecodeMinAssetsRemaining(data)
	if err != nil {
		return nil, fmt.Errorf("umbrella: minAssetsRemaining: %w", err)
	}

	return out, nil
}

// GetMaxSlashableAssets returns the assets a slash could take now, zero while paused.
func (r *StakeTokenReader) GetMaxSlashableAssets(ctx context.Context, opts *bind.CallOptions, req *StakeTokenRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("umbrella: getMaxSlashableAssets: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeGetMaxSlashableAssets())
	if err != nil {
		return nil, fmt.Errorf("umbrella: getMaxSlashableAssets: %w", MapRevertError(err))
	}

	out, err := DecodeGetMaxSlashableAssets(data)
	if err != nil {
		return nil, fmt.Errorf("umbrella: getMaxSlashableAssets: %w", err)
	}

	return out, nil
}

// LatestAnswer returns the share price in USD with 8 decimals, from the asset's oracle and the exchange rate.
func (r *StakeTokenReader) LatestAnswer(ctx context.Context, opts *bind.CallOptions, req *StakeTokenRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("umbrella: latestAnswer: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeLatestAnswer())
	if err != nil {
		return nil, fmt.Errorf("umbrella: latestAnswer: %w", MapRevertError(err))
	}

	out, err := DecodeLatestAnswer(data)
	if err != nil {
		return nil, fmt.Errorf("umbrella: latestAnswer: %w", err)
	}

	return out, nil
}

// RewardsController returns the controller that tracks and pays this token's rewards.
func (r *StakeTokenReader) RewardsController(ctx context.Context, opts *bind.CallOptions, req *StakeTokenRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("umbrella: rewardsController: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeRewardsController())
	if err != nil {
		return nil, fmt.Errorf("umbrella: rewardsController: %w", MapRevertError(err))
	}

	out, err := DecodeRewardsController(data)
	if err != nil {
		return nil, fmt.Errorf("umbrella: rewardsController: %w", err)
	}

	return out, nil
}

// Paused reports whether transfers, deposits, redeems and cooldowns are paused.
func (r *StakeTokenReader) Paused(ctx context.Context, opts *bind.CallOptions, req *StakeTokenRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("umbrella: paused: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodePaused())
	if err != nil {
		return false, fmt.Errorf("umbrella: paused: %w", MapRevertError(err))
	}

	out, err := DecodePaused(data)
	if err != nil {
		return false, fmt.Errorf("umbrella: paused: %w", err)
	}

	return out, nil
}

// GetStakerCooldown returns req.User's cooldown, zero when none ran.
func (r *StakeTokenReader) GetStakerCooldown(ctx context.Context, opts *bind.CallOptions, req *StakerRequest) (*StakerCooldown, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("umbrella: getStakerCooldown: %w", err)
	}

	calldata, err := EncodeGetStakerCooldown(req.User)
	if err != nil {
		return nil, fmt.Errorf("umbrella: getStakerCooldown: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("umbrella: getStakerCooldown: %w", MapRevertError(err))
	}

	out, err := DecodeGetStakerCooldown(data)
	if err != nil {
		return nil, fmt.Errorf("umbrella: getStakerCooldown: %w", err)
	}

	return out, nil
}

// CooldownNonces returns the nonce req.User's next CooldownWithPermit signature must carry.
func (r *StakeTokenReader) CooldownNonces(ctx context.Context, opts *bind.CallOptions, req *StakerRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("umbrella: cooldownNonces: %w", err)
	}

	calldata, err := EncodeCooldownNonces(req.User)
	if err != nil {
		return nil, fmt.Errorf("umbrella: cooldownNonces: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("umbrella: cooldownNonces: %w", MapRevertError(err))
	}

	out, err := DecodeCooldownNonces(data)
	if err != nil {
		return nil, fmt.Errorf("umbrella: cooldownNonces: %w", err)
	}

	return out, nil
}

// IsCooldownOperator reports whether req.Operator may start req.User's cooldowns.
func (r *StakeTokenReader) IsCooldownOperator(ctx context.Context, opts *bind.CallOptions, req *IsCooldownOperatorRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("umbrella: isCooldownOperator: %w", err)
	}

	calldata, err := EncodeIsCooldownOperator(req.User, req.Operator)
	if err != nil {
		return false, fmt.Errorf("umbrella: isCooldownOperator: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("umbrella: isCooldownOperator: %w", MapRevertError(err))
	}

	out, err := DecodeIsCooldownOperator(data)
	if err != nil {
		return false, fmt.Errorf("umbrella: isCooldownOperator: %w", err)
	}

	return out, nil
}

// CallCooldown simulates Cooldown, which returns nothing, so a nil error means it would succeed.
func (r *StakeTokenReader) CallCooldown(ctx context.Context, opts *bind.CallOptions, req *CooldownRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("umbrella: callCooldown: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return fmt.Errorf("umbrella: callCooldown: %w: opts.From is unset, and the cooldown would cover the zero address's balance", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return fmt.Errorf("umbrella: callCooldown: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata := EncodeCooldown()

	if _, err := bind.Call(ctx, r.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("umbrella: callCooldown: %w", MapRevertError(err))
	}

	return nil
}

// CallCooldownOnBehalfOf simulates CooldownOnBehalfOf, which returns nothing, so a nil error means it would succeed.
func (r *StakeTokenReader) CallCooldownOnBehalfOf(ctx context.Context, opts *bind.CallOptions, req *CooldownOnBehalfOfRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("umbrella: callCooldownOnBehalfOf: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return fmt.Errorf("umbrella: callCooldownOnBehalfOf: %w: opts.From is unset, and the operator check would run against the zero address", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return fmt.Errorf("umbrella: callCooldownOnBehalfOf: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeCooldownOnBehalfOf(req.Owner)
	if err != nil {
		return fmt.Errorf("umbrella: callCooldownOnBehalfOf: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("umbrella: callCooldownOnBehalfOf: %w", MapRevertError(err))
	}

	return nil
}

// CallCooldownWithPermit simulates CooldownWithPermit, which returns nothing, so a nil error means it would succeed.
func (r *StakeTokenReader) CallCooldownWithPermit(ctx context.Context, opts *bind.CallOptions, req *CooldownWithPermitRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("umbrella: callCooldownWithPermit: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return fmt.Errorf("umbrella: callCooldownWithPermit: %w: opts.From is unset, and the signature names the sender as caller", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return fmt.Errorf("umbrella: callCooldownWithPermit: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeCooldownWithPermit(req.User, req.Deadline, req.Signature)
	if err != nil {
		return fmt.Errorf("umbrella: callCooldownWithPermit: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("umbrella: callCooldownWithPermit: %w", MapRevertError(err))
	}

	return nil
}

// CallSetCooldownOperator simulates SetCooldownOperator, which returns nothing, so a nil error means it would succeed.
func (r *StakeTokenReader) CallSetCooldownOperator(ctx context.Context, opts *bind.CallOptions, req *SetCooldownOperatorRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("umbrella: callSetCooldownOperator: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return fmt.Errorf("umbrella: callSetCooldownOperator: %w: opts.From is unset, and the flag would be set for the zero address", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return fmt.Errorf("umbrella: callSetCooldownOperator: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeSetCooldownOperator(req.Operator, req.Flag)
	if err != nil {
		return fmt.Errorf("umbrella: callSetCooldownOperator: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("umbrella: callSetCooldownOperator: %w", MapRevertError(err))
	}

	return nil
}

// CallDepositWithPermit simulates DepositWithPermit and returns the shares it would mint.
func (r *StakeTokenReader) CallDepositWithPermit(ctx context.Context, opts *bind.CallOptions, req *DepositWithPermitRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("umbrella: callDepositWithPermit: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return nil, fmt.Errorf("umbrella: callDepositWithPermit: %w: opts.From is unset, and the permit signer and payer must be the sender", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("umbrella: callDepositWithPermit: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeDepositWithPermit(req.Assets, req.Receiver, req.Deadline, req.Signature)
	if err != nil {
		return nil, fmt.Errorf("umbrella: callDepositWithPermit: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("umbrella: callDepositWithPermit: %w", MapRevertError(err))
	}

	out, err := DecodeDepositWithPermit(data)
	if err != nil {
		return nil, fmt.Errorf("umbrella: callDepositWithPermit: %w", err)
	}

	return out, nil
}
