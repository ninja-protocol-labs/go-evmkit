package ethena

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// StakedVaultRequest is the input of the StakedVaultReader getters without arguments on Contract.
type StakedVaultRequest struct {
	Contract *types.Address
}

func NewStakedVaultRequest(contract *types.Address) *StakedVaultRequest {
	return &StakedVaultRequest{
		Contract: contract,
	}
}

func (r *StakedVaultRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// CooldownsRequest is cooldowns(User)'s input on Contract.
type CooldownsRequest struct {
	Contract *types.Address
	User     *types.Address
}

func NewCooldownsRequest(contract, user *types.Address) *CooldownsRequest {
	return &CooldownsRequest{
		Contract: contract,
		User:     user,
	}
}

func (r *CooldownsRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.User == nil {
		return fmt.Errorf("%w: user is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// CooldownAssetsRequest is cooldownAssets(Assets)'s input on Contract, burning the caller's shares worth Assets into its cooldown.
type CooldownAssetsRequest struct {
	Contract *types.Address
	Assets   *big.Int
}

func NewCooldownAssetsRequest(contract *types.Address, assets *big.Int) *CooldownAssetsRequest {
	return &CooldownAssetsRequest{
		Contract: contract,
		Assets:   assets,
	}
}

func (r *CooldownAssetsRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Assets == nil {
		return fmt.Errorf("%w: assets is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Assets, 256) {
		return fmt.Errorf("%w: assets is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// CooldownSharesRequest is cooldownShares(Shares)'s input on Contract, burning Shares of the caller's vault shares into its cooldown.
type CooldownSharesRequest struct {
	Contract *types.Address
	Shares   *big.Int
}

func NewCooldownSharesRequest(contract *types.Address, shares *big.Int) *CooldownSharesRequest {
	return &CooldownSharesRequest{
		Contract: contract,
		Shares:   shares,
	}
}

func (r *CooldownSharesRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Shares == nil {
		return fmt.Errorf("%w: shares is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Shares, 256) {
		return fmt.Errorf("%w: shares is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// UnstakeRequest is unstake(Receiver)'s input on Contract, paying the caller's whole cooldown to Receiver.
type UnstakeRequest struct {
	Contract *types.Address
	Receiver *types.Address
}

func NewUnstakeRequest(contract, receiver *types.Address) *UnstakeRequest {
	return &UnstakeRequest{
		Contract: contract,
		Receiver: receiver,
	}
}

func (r *UnstakeRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Receiver == nil {
		return fmt.Errorf("%w: receiver is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// UserCooldown mirrors UserCooldown: the Unix second CooldownEnd after which unstake pays UnderlyingAmount of the asset, both zero without a cooldown.
type UserCooldown struct {
	CooldownEnd      *big.Int
	UnderlyingAmount *big.Int
}

func NewUserCooldown(cooldownEnd, underlyingAmount *big.Int) *UserCooldown {
	return &UserCooldown{
		CooldownEnd:      cooldownEnd,
		UnderlyingAmount: underlyingAmount,
	}
}

// RewardsReceivedEvent mirrors RewardsReceived(amount), emitted when the rewarder adds Amount of the asset that vests over the vault's vesting period.
type RewardsReceivedEvent struct {
	Contract *types.Address
	Amount   *big.Int
}

func NewRewardsReceivedEvent(contract *types.Address, amount *big.Int) *RewardsReceivedEvent {
	return &RewardsReceivedEvent{
		Contract: contract,
		Amount:   amount,
	}
}

// CooldownDurationUpdatedEvent mirrors CooldownDurationUpdated(previousDuration, newDuration), in seconds.
type CooldownDurationUpdatedEvent struct {
	Contract         *types.Address
	PreviousDuration *big.Int
	NewDuration      *big.Int
}

func NewCooldownDurationUpdatedEvent(contract *types.Address, previousDuration, newDuration *big.Int) *CooldownDurationUpdatedEvent {
	return &CooldownDurationUpdatedEvent{
		Contract:         contract,
		PreviousDuration: previousDuration,
		NewDuration:      newDuration,
	}
}
