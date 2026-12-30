package lido

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// LidoRequest is the input of the Lido getters without arguments on Contract.
type LidoRequest struct {
	Contract *types.Address
}

func NewLidoRequest(contract *types.Address) *LidoRequest {
	return &LidoRequest{
		Contract: contract,
	}
}

func (r *LidoRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// SharesOfRequest is sharesOf(account)'s input on Contract.
type SharesOfRequest struct {
	Contract *types.Address
	Account  *types.Address
}

func NewSharesOfRequest(contract, account *types.Address) *SharesOfRequest {
	return &SharesOfRequest{
		Contract: contract,
		Account:  account,
	}
}

func (r *SharesOfRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Account == nil {
		return fmt.Errorf("%w: account is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// PooledEthRequest is getSharesByPooledEth(ethAmount)'s input on Contract, which reverts with ErrAmountTooLarge from 2^128 - 1.
type PooledEthRequest struct {
	Contract  *types.Address
	EthAmount *big.Int
}

func NewPooledEthRequest(contract *types.Address, ethAmount *big.Int) *PooledEthRequest {
	return &PooledEthRequest{
		Contract:  contract,
		EthAmount: ethAmount,
	}
}

func (r *PooledEthRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.EthAmount == nil {
		return fmt.Errorf("%w: ethAmount is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.EthAmount, 256) {
		return fmt.Errorf("%w: ethAmount is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// SharesRequest is the input of getPooledEthByShares and getPooledEthBySharesRoundUp on Contract, which revert with ErrAmountTooLarge from 2^128 - 1.
type SharesRequest struct {
	Contract     *types.Address
	SharesAmount *big.Int
}

func NewSharesRequest(contract *types.Address, sharesAmount *big.Int) *SharesRequest {
	return &SharesRequest{
		Contract:     contract,
		SharesAmount: sharesAmount,
	}
}

func (r *SharesRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.SharesAmount == nil {
		return fmt.Errorf("%w: sharesAmount is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.SharesAmount, 256) {
		return fmt.Errorf("%w: sharesAmount is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// SubmitRequest is submit(referral)'s input on Contract, sending Amount as msg.value, where a zero Referral means none and a zero Amount reverts with ErrZeroDeposit.
type SubmitRequest struct {
	Contract *types.Address
	Referral *types.Address
	Amount   *big.Int
}

func NewSubmitRequest(contract, referral *types.Address, amount *big.Int) *SubmitRequest {
	return &SubmitRequest{
		Contract: contract,
		Referral: referral,
		Amount:   amount,
	}
}

func (r *SubmitRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Referral == nil {
		return fmt.Errorf("%w: referral is nil", bind.ErrInvalidRequest)
	}

	if r.Amount == nil {
		return fmt.Errorf("%w: amount is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Amount, 256) {
		return fmt.Errorf("%w: amount is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// TransferSharesRequest is transferShares(recipient, sharesAmount)'s input on Contract, shared by CallTransferShares and TransferShares.
type TransferSharesRequest struct {
	Contract     *types.Address
	Recipient    *types.Address
	SharesAmount *big.Int
}

func NewTransferSharesRequest(contract, recipient *types.Address, sharesAmount *big.Int) *TransferSharesRequest {
	return &TransferSharesRequest{
		Contract:     contract,
		Recipient:    recipient,
		SharesAmount: sharesAmount,
	}
}

func (r *TransferSharesRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Recipient == nil {
		return fmt.Errorf("%w: recipient is nil", bind.ErrInvalidRequest)
	}

	if r.SharesAmount == nil {
		return fmt.Errorf("%w: sharesAmount is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.SharesAmount, 256) {
		return fmt.Errorf("%w: sharesAmount is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// TransferSharesFromRequest is transferSharesFrom(sender, recipient, sharesAmount)'s input on Contract, spending the stETH allowance worth SharesAmount.
type TransferSharesFromRequest struct {
	Contract     *types.Address
	Sender       *types.Address
	Recipient    *types.Address
	SharesAmount *big.Int
}

func NewTransferSharesFromRequest(contract, sender, recipient *types.Address, sharesAmount *big.Int) *TransferSharesFromRequest {
	return &TransferSharesFromRequest{
		Contract:     contract,
		Sender:       sender,
		Recipient:    recipient,
		SharesAmount: sharesAmount,
	}
}

func (r *TransferSharesFromRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Sender == nil {
		return fmt.Errorf("%w: sender is nil", bind.ErrInvalidRequest)
	}

	if r.Recipient == nil {
		return fmt.Errorf("%w: recipient is nil", bind.ErrInvalidRequest)
	}

	if r.SharesAmount == nil {
		return fmt.Errorf("%w: sharesAmount is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.SharesAmount, 256) {
		return fmt.Errorf("%w: sharesAmount is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// StakeLimitInfo mirrors getStakeLimitFullInfo's returns, where CurrentStakeLimit is 2^256 - 1 when staking is unlimited.
type StakeLimitInfo struct {
	IsStakingPaused           bool
	IsStakingLimitSet         bool
	CurrentStakeLimit         *big.Int
	MaxStakeLimit             *big.Int
	MaxStakeLimitGrowthBlocks *big.Int
	PrevStakeLimit            *big.Int
	PrevStakeBlockNumber      *big.Int
}

func NewStakeLimitInfo(isStakingPaused, isStakingLimitSet bool, currentStakeLimit, maxStakeLimit, maxStakeLimitGrowthBlocks, prevStakeLimit, prevStakeBlockNumber *big.Int) *StakeLimitInfo {
	return &StakeLimitInfo{
		IsStakingPaused:           isStakingPaused,
		IsStakingLimitSet:         isStakingLimitSet,
		CurrentStakeLimit:         currentStakeLimit,
		MaxStakeLimit:             maxStakeLimit,
		MaxStakeLimitGrowthBlocks: maxStakeLimitGrowthBlocks,
		PrevStakeLimit:            prevStakeLimit,
		PrevStakeBlockNumber:      prevStakeBlockNumber,
	}
}

// SubmittedEvent mirrors Lido's Submitted(sender, amount, referral), where Amount is the ETH staked.
type SubmittedEvent struct {
	Contract *types.Address
	Sender   *types.Address
	Amount   *big.Int
	Referral *types.Address
}

func NewSubmittedEvent(contract, sender *types.Address, amount *big.Int, referral *types.Address) *SubmittedEvent {
	return &SubmittedEvent{
		Contract: contract,
		Sender:   sender,
		Amount:   amount,
		Referral: referral,
	}
}

// TransferSharesEvent mirrors StETH's TransferShares(from, to, sharesValue), emitted next to every stETH Transfer, with a zero From on mint.
type TransferSharesEvent struct {
	Contract    *types.Address
	From        *types.Address
	To          *types.Address
	SharesValue *big.Int
}

func NewTransferSharesEvent(contract, from, to *types.Address, sharesValue *big.Int) *TransferSharesEvent {
	return &TransferSharesEvent{
		Contract:    contract,
		From:        from,
		To:          to,
		SharesValue: sharesValue,
	}
}

// TokenRebasedEvent mirrors Lido's TokenRebased, emitted once per oracle report with the pool totals before and after it.
type TokenRebasedEvent struct {
	Contract           *types.Address
	ReportTimestamp    *big.Int
	TimeElapsed        *big.Int
	PreTotalShares     *big.Int
	PreTotalEther      *big.Int
	PostTotalShares    *big.Int
	PostTotalEther     *big.Int
	SharesMintedAsFees *big.Int
}

func NewTokenRebasedEvent(contract *types.Address, reportTimestamp, timeElapsed, preTotalShares, preTotalEther, postTotalShares, postTotalEther, sharesMintedAsFees *big.Int) *TokenRebasedEvent {
	return &TokenRebasedEvent{
		Contract:           contract,
		ReportTimestamp:    reportTimestamp,
		TimeElapsed:        timeElapsed,
		PreTotalShares:     preTotalShares,
		PreTotalEther:      preTotalEther,
		PostTotalShares:    postTotalShares,
		PostTotalEther:     postTotalEther,
		SharesMintedAsFees: sharesMintedAsFees,
	}
}
