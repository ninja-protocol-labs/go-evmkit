package safetymodule

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// StakedTokenRequest is a no-argument read on Contract, such as getCooldownSeconds() or getExchangeRate().
type StakedTokenRequest struct {
	Contract *types.Address
}

func NewStakedTokenRequest(contract *types.Address) *StakedTokenRequest {
	return &StakedTokenRequest{
		Contract: contract,
	}
}

func (r *StakedTokenRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// PreviewStakeRequest is previewStake(assets)'s input on Contract.
type PreviewStakeRequest struct {
	Contract *types.Address
	Assets   *big.Int
}

func NewPreviewStakeRequest(contract *types.Address, assets *big.Int) *PreviewStakeRequest {
	return &PreviewStakeRequest{
		Contract: contract,
		Assets:   assets,
	}
}

func (r *PreviewStakeRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Assets == nil {
		return fmt.Errorf("%w: assets is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Assets, 256) {
		return fmt.Errorf("%w: assets is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// PreviewRedeemRequest is previewRedeem(shares)'s input on Contract.
type PreviewRedeemRequest struct {
	Contract *types.Address
	Shares   *big.Int
}

func NewPreviewRedeemRequest(contract *types.Address, shares *big.Int) *PreviewRedeemRequest {
	return &PreviewRedeemRequest{
		Contract: contract,
		Shares:   shares,
	}
}

func (r *PreviewRedeemRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Shares == nil {
		return fmt.Errorf("%w: shares is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Shares, 256) {
		return fmt.Errorf("%w: shares is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// AccountRequest is a per-account read on Contract: getTotalRewardsBalance, stakerRewardsToClaim, stakersCooldowns or _nonces.
type AccountRequest struct {
	Contract *types.Address
	Account  *types.Address
}

func NewAccountRequest(contract, account *types.Address) *AccountRequest {
	return &AccountRequest{
		Contract: contract,
		Account:  account,
	}
}

func (r *AccountRequest) Validate() error {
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

// AssetRequest is assets(asset)'s input on Contract, where the Safety Module's own address is the only configured asset.
type AssetRequest struct {
	Contract *types.Address
	Asset    *types.Address
}

func NewAssetRequest(contract, asset *types.Address) *AssetRequest {
	return &AssetRequest{
		Contract: contract,
		Asset:    asset,
	}
}

func (r *AssetRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Asset == nil {
		return fmt.Errorf("%w: asset is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// UserAssetDataRequest is getUserAssetData(user, asset)'s input on Contract.
type UserAssetDataRequest struct {
	Contract *types.Address
	User     *types.Address
	Asset    *types.Address
}

func NewUserAssetDataRequest(contract, user, asset *types.Address) *UserAssetDataRequest {
	return &UserAssetDataRequest{
		Contract: contract,
		User:     user,
		Asset:    asset,
	}
}

func (r *UserAssetDataRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.User == nil {
		return fmt.Errorf("%w: user is nil", bind.ErrInvalidRequest)
	}

	if r.Asset == nil {
		return fmt.Errorf("%w: asset is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// StakeRequest is stake(to, amount)'s input on Contract: amount of the staked token is pulled from the sender and To receives the shares.
type StakeRequest struct {
	Contract *types.Address
	To       *types.Address
	Amount   *big.Int
}

func NewStakeRequest(contract, to *types.Address, amount *big.Int) *StakeRequest {
	return &StakeRequest{
		Contract: contract,
		To:       to,
		Amount:   amount,
	}
}

func (r *StakeRequest) Validate() error {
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

	if r.Amount == nil {
		return fmt.Errorf("%w: amount is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Amount, 256) {
		return fmt.Errorf("%w: amount is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// StakeWithPermitRequest is stakeWithPermit(amount, deadline, v, r, s)'s input on Contract, where Signature is the sender's ERC-2612 permit of Amount to Contract on the staked token.
type StakeWithPermitRequest struct {
	Contract  *types.Address
	Amount    *big.Int
	Deadline  *big.Int
	Signature *types.Signature
}

func NewStakeWithPermitRequest(contract *types.Address, amount, deadline *big.Int, signature *types.Signature) *StakeWithPermitRequest {
	return &StakeWithPermitRequest{
		Contract:  contract,
		Amount:    amount,
		Deadline:  deadline,
		Signature: signature,
	}
}

func (r *StakeWithPermitRequest) Validate() error {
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

	if r.Deadline == nil {
		return fmt.Errorf("%w: deadline is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Deadline, 256) {
		return fmt.Errorf("%w: deadline is out of uint256 range", bind.ErrInvalidRequest)
	}

	if r.Signature.IsZero() {
		return fmt.Errorf("%w: signature is nil or empty", bind.ErrInvalidRequest)
	}

	return nil
}

// CooldownRequest is cooldown()'s input on Contract, which snapshots the sender's whole balance.
type CooldownRequest struct {
	Contract *types.Address
}

func NewCooldownRequest(contract *types.Address) *CooldownRequest {
	return &CooldownRequest{
		Contract: contract,
	}
}

func (r *CooldownRequest) Validate() error {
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

// RedeemRequest is redeem(to, amount)'s input on Contract: Amount is capped at the cooldown snapshot and must fit uint104.
type RedeemRequest struct {
	Contract *types.Address
	To       *types.Address
	Amount   *big.Int
}

func NewRedeemRequest(contract, to *types.Address, amount *big.Int) *RedeemRequest {
	return &RedeemRequest{
		Contract: contract,
		To:       to,
		Amount:   amount,
	}
}

func (r *RedeemRequest) Validate() error {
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

	if r.Amount == nil {
		return fmt.Errorf("%w: amount is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Amount, 104) {
		return fmt.Errorf("%w: amount is out of uint104 range", bind.ErrInvalidRequest)
	}

	return nil
}

// ClaimRewardsRequest is claimRewards(to, amount)'s input on Contract: Amount is capped at the rewards owed, so the uint256 max claims them all.
type ClaimRewardsRequest struct {
	Contract *types.Address
	To       *types.Address
	Amount   *big.Int
}

func NewClaimRewardsRequest(contract, to *types.Address, amount *big.Int) *ClaimRewardsRequest {
	return &ClaimRewardsRequest{
		Contract: contract,
		To:       to,
		Amount:   amount,
	}
}

func (r *ClaimRewardsRequest) Validate() error {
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

	if r.Amount == nil {
		return fmt.Errorf("%w: amount is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Amount, 256) {
		return fmt.Errorf("%w: amount is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// ClaimRewardsAndRedeemRequest is claimRewardsAndRedeem(to, claimAmount, redeemAmount)'s input on Contract, with ClaimRewardsRequest's and RedeemRequest's caps.
type ClaimRewardsAndRedeemRequest struct {
	Contract     *types.Address
	To           *types.Address
	ClaimAmount  *big.Int
	RedeemAmount *big.Int
}

func NewClaimRewardsAndRedeemRequest(contract, to *types.Address, claimAmount, redeemAmount *big.Int) *ClaimRewardsAndRedeemRequest {
	return &ClaimRewardsAndRedeemRequest{
		Contract:     contract,
		To:           to,
		ClaimAmount:  claimAmount,
		RedeemAmount: redeemAmount,
	}
}

func (r *ClaimRewardsAndRedeemRequest) Validate() error {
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

	if r.ClaimAmount == nil {
		return fmt.Errorf("%w: claimAmount is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.ClaimAmount, 256) {
		return fmt.Errorf("%w: claimAmount is out of uint256 range", bind.ErrInvalidRequest)
	}

	if r.RedeemAmount == nil {
		return fmt.Errorf("%w: redeemAmount is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.RedeemAmount, 104) {
		return fmt.Errorf("%w: redeemAmount is out of uint104 range", bind.ErrInvalidRequest)
	}

	return nil
}

// CooldownStatus is where a CooldownSnapshot stands against the cooldown and unstake window.
type CooldownStatus uint8

const (
	CooldownNone       CooldownStatus = iota // no cooldown, so Redeem reverts with ErrUnstakeWindowFinished
	CooldownPending                          // the cooldown is still running, so Redeem reverts with ErrInsufficientCooldown
	CooldownRedeemable                       // inside the unstake window, so Redeem pays up to Amount
	CooldownExpired                          // the window closed, so Cooldown must be called again
)

// String returns the status name.
func (s CooldownStatus) String() string {
	switch s {
	case CooldownNone:
		return "none"
	case CooldownPending:
		return "pending"
	case CooldownRedeemable:
		return "redeemable"
	case CooldownExpired:
		return "expired"
	default:
		return fmt.Sprintf("CooldownStatus(%d)", uint8(s))
	}
}

// CooldownSnapshot mirrors IStakedTokenV2.CooldownSnapshot: when Cooldown ran and the balance it covered.
type CooldownSnapshot struct {
	Timestamp *big.Int
	Amount    *big.Int
}

func NewCooldownSnapshot(timestamp, amount *big.Int) *CooldownSnapshot {
	return &CooldownSnapshot{
		Timestamp: timestamp,
		Amount:    amount,
	}
}

// Status places s at time now, given getCooldownSeconds and UNSTAKE_WINDOW, with the same bounds redeem checks; nil values count as zero.
func (s *CooldownSnapshot) Status(now, cooldownSeconds, unstakeWindow *big.Int) CooldownStatus {
	if s == nil || ops.BigIsZero(s.Timestamp) || ops.BigIsZero(s.Amount) {
		return CooldownNone
	}
	start := ops.BigAdd(ops.BigOrZero(s.Timestamp), ops.BigOrZero(cooldownSeconds))
	if ops.BigLt(ops.BigOrZero(now), start) {
		return CooldownPending
	}
	if ops.BigGt(ops.BigSub(ops.BigOrZero(now), start), ops.BigOrZero(unstakeWindow)) {
		return CooldownExpired
	}
	return CooldownRedeemable
}

// AssetData mirrors AaveDistributionManager.assets: the reward emission and the global index at its last update.
type AssetData struct {
	EmissionPerSecond   *big.Int
	LastUpdateTimestamp *big.Int
	Index               *big.Int
}

func NewAssetData(emissionPerSecond, lastUpdateTimestamp, index *big.Int) *AssetData {
	return &AssetData{
		EmissionPerSecond:   emissionPerSecond,
		LastUpdateTimestamp: lastUpdateTimestamp,
		Index:               index,
	}
}

// StakedEvent is a decoded Staked log: From paid Assets of the staked token and To received Shares.
type StakedEvent struct {
	Contract *types.Address
	From     *types.Address
	To       *types.Address
	Assets   *big.Int
	Shares   *big.Int
}

func NewStakedEvent(contract, from, to *types.Address, assets, shares *big.Int) *StakedEvent {
	return &StakedEvent{
		Contract: contract,
		From:     from,
		To:       to,
		Assets:   assets,
		Shares:   shares,
	}
}

// RedeemEvent is a decoded Redeem log: From burned Shares and To received Assets of the staked token.
type RedeemEvent struct {
	Contract *types.Address
	From     *types.Address
	To       *types.Address
	Assets   *big.Int
	Shares   *big.Int
}

func NewRedeemEvent(contract, from, to *types.Address, assets, shares *big.Int) *RedeemEvent {
	return &RedeemEvent{
		Contract: contract,
		From:     from,
		To:       to,
		Assets:   assets,
		Shares:   shares,
	}
}

// CooldownEvent is a decoded Cooldown log: User started a cooldown covering Amount shares.
type CooldownEvent struct {
	Contract *types.Address
	User     *types.Address
	Amount   *big.Int
}

func NewCooldownEvent(contract, user *types.Address, amount *big.Int) *CooldownEvent {
	return &CooldownEvent{
		Contract: contract,
		User:     user,
		Amount:   amount,
	}
}

// RewardsAccruedEvent is a decoded RewardsAccrued log: Amount of rewards moved into User's stored balance.
type RewardsAccruedEvent struct {
	Contract *types.Address
	User     *types.Address
	Amount   *big.Int
}

func NewRewardsAccruedEvent(contract, user *types.Address, amount *big.Int) *RewardsAccruedEvent {
	return &RewardsAccruedEvent{
		Contract: contract,
		User:     user,
		Amount:   amount,
	}
}

// RewardsClaimedEvent is a decoded RewardsClaimed log: From's rewards paid Amount to To.
type RewardsClaimedEvent struct {
	Contract *types.Address
	From     *types.Address
	To       *types.Address
	Amount   *big.Int
}

func NewRewardsClaimedEvent(contract, from, to *types.Address, amount *big.Int) *RewardsClaimedEvent {
	return &RewardsClaimedEvent{
		Contract: contract,
		From:     from,
		To:       to,
		Amount:   amount,
	}
}

// SlashedEvent is a decoded Slashed log: Amount of the staked token went to Destination.
type SlashedEvent struct {
	Contract    *types.Address
	Destination *types.Address
	Amount      *big.Int
}

func NewSlashedEvent(contract, destination *types.Address, amount *big.Int) *SlashedEvent {
	return &SlashedEvent{
		Contract:    contract,
		Destination: destination,
		Amount:      amount,
	}
}

// ExchangeRateChangedEvent is a decoded ExchangeRateChanged log after a slash or returnFunds.
type ExchangeRateChangedEvent struct {
	Contract     *types.Address
	ExchangeRate *big.Int
}

func NewExchangeRateChangedEvent(contract *types.Address, exchangeRate *big.Int) *ExchangeRateChangedEvent {
	return &ExchangeRateChangedEvent{
		Contract:     contract,
		ExchangeRate: exchangeRate,
	}
}

// CooldownSecondsChangedEvent is a decoded CooldownSecondsChanged log.
type CooldownSecondsChangedEvent struct {
	Contract        *types.Address
	CooldownSeconds *big.Int
}

func NewCooldownSecondsChangedEvent(contract *types.Address, cooldownSeconds *big.Int) *CooldownSecondsChangedEvent {
	return &CooldownSecondsChangedEvent{
		Contract:        contract,
		CooldownSeconds: cooldownSeconds,
	}
}
