package stakemanager

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// ValidatorShareRequest targets a ValidatorShare call that takes no arguments.
type ValidatorShareRequest struct {
	Contract *types.Address
}

func NewValidatorShareRequest(contract *types.Address) *ValidatorShareRequest {
	return &ValidatorShareRequest{
		Contract: contract,
	}
}

func (r *ValidatorShareRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	return nil
}

// DelegatorRequest targets a ValidatorShare view keyed by a delegator.
type DelegatorRequest struct {
	Contract  *types.Address
	Delegator *types.Address
}

func NewDelegatorRequest(contract, delegator *types.Address) *DelegatorRequest {
	return &DelegatorRequest{
		Contract:  contract,
		Delegator: delegator,
	}
}

func (r *DelegatorRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Delegator == nil {
		return fmt.Errorf("%w: delegator is nil", bind.ErrInvalidRequest)
	}

	if r.Delegator.IsZero() {
		return fmt.Errorf("%w: delegator is the zero address", bind.ErrInvalidRequest)
	}

	return nil
}

// UnbondRequest reads the Delegator's unbond at Nonce, one of 1 through unbondNonces(delegator).
type UnbondRequest struct {
	Contract  *types.Address
	Delegator *types.Address
	Nonce     *big.Int
}

func NewUnbondRequest(contract, delegator *types.Address, nonce *big.Int) *UnbondRequest {
	return &UnbondRequest{
		Contract:  contract,
		Delegator: delegator,
		Nonce:     nonce,
	}
}

func (r *UnbondRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Delegator == nil {
		return fmt.Errorf("%w: delegator is nil", bind.ErrInvalidRequest)
	}

	if r.Delegator.IsZero() {
		return fmt.Errorf("%w: delegator is the zero address", bind.ErrInvalidRequest)
	}

	if r.Nonce == nil {
		return fmt.Errorf("%w: nonce is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Nonce, 256) {
		return fmt.Errorf("%w: nonce is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// BuyVoucherRequest is buyVoucherPOL(amount, minSharesToMint)'s input, delegating Amount POL the sender approved to the StakeManager.
type BuyVoucherRequest struct {
	Contract        *types.Address
	Amount          *big.Int
	MinSharesToMint *big.Int
}

func NewBuyVoucherRequest(contract *types.Address, amount, minSharesToMint *big.Int) *BuyVoucherRequest {
	return &BuyVoucherRequest{
		Contract:        contract,
		Amount:          amount,
		MinSharesToMint: minSharesToMint,
	}
}

func (r *BuyVoucherRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Amount == nil {
		return fmt.Errorf("%w: amount is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Amount, 256) {
		return fmt.Errorf("%w: amount is out of uint256 range", bind.ErrInvalidRequest)
	}

	if r.MinSharesToMint == nil {
		return fmt.Errorf("%w: minSharesToMint is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.MinSharesToMint, 256) {
		return fmt.Errorf("%w: minSharesToMint is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// BuyVoucherWithPermitRequest is buyVoucherWithPermit's input, where Signature is the sender's ERC-2612 permit of Amount POL to the StakeManager until Deadline.
type BuyVoucherWithPermitRequest struct {
	Contract        *types.Address
	Amount          *big.Int
	MinSharesToMint *big.Int
	Deadline        *big.Int
	Signature       *types.Signature
}

func NewBuyVoucherWithPermitRequest(contract *types.Address, amount, minSharesToMint, deadline *big.Int, signature *types.Signature) *BuyVoucherWithPermitRequest {
	return &BuyVoucherWithPermitRequest{
		Contract:        contract,
		Amount:          amount,
		MinSharesToMint: minSharesToMint,
		Deadline:        deadline,
		Signature:       signature,
	}
}

func (r *BuyVoucherWithPermitRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Amount == nil {
		return fmt.Errorf("%w: amount is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Amount, 256) {
		return fmt.Errorf("%w: amount is out of uint256 range", bind.ErrInvalidRequest)
	}

	if r.MinSharesToMint == nil {
		return fmt.Errorf("%w: minSharesToMint is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.MinSharesToMint, 256) {
		return fmt.Errorf("%w: minSharesToMint is out of uint256 range", bind.ErrInvalidRequest)
	}

	if r.Deadline == nil {
		return fmt.Errorf("%w: deadline is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Deadline, 256) {
		return fmt.Errorf("%w: deadline is out of uint256 range", bind.ErrInvalidRequest)
	}

	if r.Signature == nil || r.Signature.IsZero() {
		return fmt.Errorf("%w: signature is nil or empty", bind.ErrInvalidRequest)
	}

	return nil
}

// SellVoucherRequest is sellVoucher_newPOL(claimAmount, maximumSharesToBurn)'s input, unbonding ClaimAmount POL for at most MaximumSharesToBurn shares.
type SellVoucherRequest struct {
	Contract            *types.Address
	ClaimAmount         *big.Int
	MaximumSharesToBurn *big.Int
}

func NewSellVoucherRequest(contract *types.Address, claimAmount, maximumSharesToBurn *big.Int) *SellVoucherRequest {
	return &SellVoucherRequest{
		Contract:            contract,
		ClaimAmount:         claimAmount,
		MaximumSharesToBurn: maximumSharesToBurn,
	}
}

func (r *SellVoucherRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.ClaimAmount == nil {
		return fmt.Errorf("%w: claimAmount is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.ClaimAmount, 256) {
		return fmt.Errorf("%w: claimAmount is out of uint256 range", bind.ErrInvalidRequest)
	}

	if r.MaximumSharesToBurn == nil {
		return fmt.Errorf("%w: maximumSharesToBurn is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.MaximumSharesToBurn, 256) {
		return fmt.Errorf("%w: maximumSharesToBurn is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// UnstakeClaimRequest is unstakeClaimTokens_newPOL(unbondNonce)'s input, claiming the unbond at UnbondNonce.
type UnstakeClaimRequest struct {
	Contract    *types.Address
	UnbondNonce *big.Int
}

func NewUnstakeClaimRequest(contract *types.Address, unbondNonce *big.Int) *UnstakeClaimRequest {
	return &UnstakeClaimRequest{
		Contract:    contract,
		UnbondNonce: unbondNonce,
	}
}

func (r *UnstakeClaimRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.UnbondNonce == nil {
		return fmt.Errorf("%w: unbondNonce is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.UnbondNonce, 256) {
		return fmt.Errorf("%w: unbondNonce is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// RestakeAndStakeRequest is restakeAndStakePOL(amount)'s input, delegating Amount more POL together with the pending reward.
type RestakeAndStakeRequest struct {
	Contract *types.Address
	Amount   *big.Int
}

func NewRestakeAndStakeRequest(contract *types.Address, amount *big.Int) *RestakeAndStakeRequest {
	return &RestakeAndStakeRequest{
		Contract: contract,
		Amount:   amount,
	}
}

func (r *RestakeAndStakeRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Amount == nil {
		return fmt.Errorf("%w: amount is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Amount, 256) {
		return fmt.Errorf("%w: amount is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// RestakeAndUnstakeRequest is restakeAndUnstakePOL(amount)'s input, restaking the pending reward and then unbonding Amount POL.
type RestakeAndUnstakeRequest struct {
	Contract *types.Address
	Amount   *big.Int
}

func NewRestakeAndUnstakeRequest(contract *types.Address, amount *big.Int) *RestakeAndUnstakeRequest {
	return &RestakeAndUnstakeRequest{
		Contract: contract,
		Amount:   amount,
	}
}

func (r *RestakeAndUnstakeRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Amount == nil {
		return fmt.Errorf("%w: amount is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Amount, 256) {
		return fmt.Errorf("%w: amount is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// TransferSharesRequest is transferPOL(to, value)'s input, moving Value shares to To after paying both sides their POL reward.
type TransferSharesRequest struct {
	Contract *types.Address
	To       *types.Address
	Value    *big.Int
}

func NewTransferSharesRequest(contract, to *types.Address, value *big.Int) *TransferSharesRequest {
	return &TransferSharesRequest{
		Contract: contract,
		To:       to,
		Value:    value,
	}
}

func (r *TransferSharesRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.To == nil {
		return fmt.Errorf("%w: to is nil", bind.ErrInvalidRequest)
	}

	if r.To.IsZero() {
		return fmt.Errorf("%w: to is the zero address", bind.ErrInvalidRequest)
	}

	if r.Value == nil {
		return fmt.Errorf("%w: value is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Value, 256) {
		return fmt.Errorf("%w: value is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// ExchangeRatePrecision returns the scale of a validator's exchangeRate and withdrawExchangeRate, 100 below validator ID 8 and 1e29 from it.
func ExchangeRatePrecision(validatorID *big.Int) *big.Int {
	if validatorID != nil && validatorID.Cmp(big.NewInt(8)) < 0 {
		return big.NewInt(100)
	}
	return new(big.Int).Exp(big.NewInt(10), big.NewInt(29), nil)
}

// StakeAndRewards is getStakeAndRewards(user)'s result, the POL the shares are worth and the claimable reward.
type StakeAndRewards struct {
	Stake         *big.Int
	LiquidRewards *big.Int
}

func NewStakeAndRewards(stake, liquidRewards *big.Int) *StakeAndRewards {
	return &StakeAndRewards{
		Stake:         stake,
		LiquidRewards: liquidRewards,
	}
}

// TotalStake is getTotalStake(user)'s result, the POL the shares are worth at ExchangeRate.
type TotalStake struct {
	Amount       *big.Int
	ExchangeRate *big.Int
}

func NewTotalStake(amount, exchangeRate *big.Int) *TotalStake {
	return &TotalStake{
		Amount:       amount,
		ExchangeRate: exchangeRate,
	}
}

// Unbond is an unbond entry: Shares of the withdraw pool, claimable once withdrawalDelay epochs passed WithdrawEpoch.
type Unbond struct {
	Shares        *big.Int
	WithdrawEpoch *big.Int
}

func NewUnbond(shares, withdrawEpoch *big.Int) *Unbond {
	return &Unbond{
		Shares:        shares,
		WithdrawEpoch: withdrawEpoch,
	}
}

// Restake is the result of restakePOL and restakeAndStakePOL, the POL turned into shares and the reward it included.
type Restake struct {
	Amount *big.Int
	Reward *big.Int
}

func NewRestake(amount, reward *big.Int) *Restake {
	return &Restake{
		Amount: amount,
		Reward: reward,
	}
}
