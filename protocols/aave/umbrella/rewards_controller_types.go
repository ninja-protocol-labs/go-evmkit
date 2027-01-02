package umbrella

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip712"
)

// Domain name and version the rewards controller signs claim permits under.
const (
	RewardsDomainName    = "RewardsDistributor"
	RewardsDomainVersion = "1"
)

// claimAllRewardsTypes and claimSelectedRewardsTypes are the EIP-712 schemas the claim permits check.
var (
	claimAllRewardsTypes = eip712.NewTypes("ClaimAllRewards",
		eip712.NewField("asset", abi.Address.String()),
		eip712.NewField("user", abi.Address.String()),
		eip712.NewField("receiver", abi.Address.String()),
		eip712.NewField("caller", abi.Address.String()),
		eip712.NewField("nonce", abi.Uint256.String()),
		eip712.NewField("deadline", abi.Uint256.String()),
	)
	claimSelectedRewardsTypes = eip712.NewTypes("ClaimSelectedRewards",
		eip712.NewField("asset", abi.Address.String()),
		eip712.NewField("rewards", abi.Slice(abi.Address).String()),
		eip712.NewField("user", abi.Address.String()),
		eip712.NewField("receiver", abi.Address.String()),
		eip712.NewField("caller", abi.Address.String()),
		eip712.NewField("nonce", abi.Uint256.String()),
		eip712.NewField("deadline", abi.Uint256.String()),
	)
)

// NewRewardsDomain returns the EIP-712 domain of the rewards controller at controller on chainID.
func NewRewardsDomain(chainID *big.Int, controller *types.Address) *eip712.Domain {
	return eip712.NewDomain(RewardsDomainName, RewardsDomainVersion, chainID, controller, nil)
}

// RewardsControllerRequest is a no-argument read on Contract, such as getAllAssets() or MAX_REWARDS_LENGTH().
type RewardsControllerRequest struct {
	Contract *types.Address
}

func NewRewardsControllerRequest(contract *types.Address) *RewardsControllerRequest {
	return &RewardsControllerRequest{
		Contract: contract,
	}
}

func (r *RewardsControllerRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// RewardsAssetRequest is a per-asset read on Contract: getAllRewards, getAssetData or getAssetAndRewardsData.
type RewardsAssetRequest struct {
	Contract *types.Address
	Asset    *types.Address
}

func NewRewardsAssetRequest(contract, asset *types.Address) *RewardsAssetRequest {
	return &RewardsAssetRequest{
		Contract: contract,
		Asset:    asset,
	}
}

func (r *RewardsAssetRequest) Validate() error {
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

// AssetRewardRequest is a per-reward read on Contract: getRewardData, getEmissionData, calculateCurrentEmission, calculateCurrentEmissionScaled or calculateRewardIndex.
type AssetRewardRequest struct {
	Contract *types.Address
	Asset    *types.Address
	Reward   *types.Address
}

func NewAssetRewardRequest(contract, asset, reward *types.Address) *AssetRewardRequest {
	return &AssetRewardRequest{
		Contract: contract,
		Asset:    asset,
		Reward:   reward,
	}
}

func (r *AssetRewardRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Asset == nil {
		return fmt.Errorf("%w: asset is nil", bind.ErrInvalidRequest)
	}

	if r.Reward == nil {
		return fmt.Errorf("%w: reward is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// UserAssetRequest is a per-user read over one asset on Contract: getUserDataByAsset or calculateCurrentUserRewards.
type UserAssetRequest struct {
	Contract *types.Address
	Asset    *types.Address
	User     *types.Address
}

func NewUserAssetRequest(contract, asset, user *types.Address) *UserAssetRequest {
	return &UserAssetRequest{
		Contract: contract,
		Asset:    asset,
		User:     user,
	}
}

func (r *UserAssetRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Asset == nil {
		return fmt.Errorf("%w: asset is nil", bind.ErrInvalidRequest)
	}

	if r.User == nil {
		return fmt.Errorf("%w: user is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// UserRewardRequest is a per-user read over one reward on Contract: getUserDataByReward or calculateCurrentUserReward.
type UserRewardRequest struct {
	Contract *types.Address
	Asset    *types.Address
	Reward   *types.Address
	User     *types.Address
}

func NewUserRewardRequest(contract, asset, reward, user *types.Address) *UserRewardRequest {
	return &UserRewardRequest{
		Contract: contract,
		Asset:    asset,
		Reward:   reward,
		User:     user,
	}
}

func (r *UserRewardRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Asset == nil {
		return fmt.Errorf("%w: asset is nil", bind.ErrInvalidRequest)
	}

	if r.Reward == nil {
		return fmt.Errorf("%w: reward is nil", bind.ErrInvalidRequest)
	}

	if r.User == nil {
		return fmt.Errorf("%w: user is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// IsClaimerAuthorizedRequest is isClaimerAuthorized(user, claimer)'s input on Contract.
type IsClaimerAuthorizedRequest struct {
	Contract *types.Address
	User     *types.Address
	Claimer  *types.Address
}

func NewIsClaimerAuthorizedRequest(contract, user, claimer *types.Address) *IsClaimerAuthorizedRequest {
	return &IsClaimerAuthorizedRequest{
		Contract: contract,
		User:     user,
		Claimer:  claimer,
	}
}

func (r *IsClaimerAuthorizedRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.User == nil {
		return fmt.Errorf("%w: user is nil", bind.ErrInvalidRequest)
	}

	if r.Claimer == nil {
		return fmt.Errorf("%w: claimer is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// RewardsNoncesRequest is the controller's nonces(owner) input on Contract.
type RewardsNoncesRequest struct {
	Contract *types.Address
	Owner    *types.Address
}

func NewRewardsNoncesRequest(contract, owner *types.Address) *RewardsNoncesRequest {
	return &RewardsNoncesRequest{
		Contract: contract,
		Owner:    owner,
	}
}

func (r *RewardsNoncesRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Owner == nil {
		return fmt.Errorf("%w: owner is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// SetClaimerRequest is setClaimer(claimer, flag)'s input on Contract, letting Claimer claim the sender's rewards.
type SetClaimerRequest struct {
	Contract *types.Address
	Claimer  *types.Address
	Flag     bool
}

func NewSetClaimerRequest(contract, claimer *types.Address, flag bool) *SetClaimerRequest {
	return &SetClaimerRequest{
		Contract: contract,
		Claimer:  claimer,
		Flag:     flag,
	}
}

func (r *SetClaimerRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Claimer == nil {
		return fmt.Errorf("%w: claimer is nil", bind.ErrInvalidRequest)
	}

	if r.Claimer.IsZero() {
		return fmt.Errorf("%w: claimer is the zero address", bind.ErrInvalidRequest)
	}

	return nil
}

// ClaimAllRewardsRequest is claimAllRewards(asset, receiver)'s input on Contract: every reward of Asset the sender accrued goes to Receiver.
type ClaimAllRewardsRequest struct {
	Contract *types.Address
	Asset    *types.Address
	Receiver *types.Address
}

func NewClaimAllRewardsRequest(contract, asset, receiver *types.Address) *ClaimAllRewardsRequest {
	return &ClaimAllRewardsRequest{
		Contract: contract,
		Asset:    asset,
		Receiver: receiver,
	}
}

func (r *ClaimAllRewardsRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Asset == nil {
		return fmt.Errorf("%w: asset is nil", bind.ErrInvalidRequest)
	}

	if r.Asset.IsZero() {
		return fmt.Errorf("%w: asset is the zero address", bind.ErrInvalidRequest)
	}

	if r.Receiver == nil {
		return fmt.Errorf("%w: receiver is nil", bind.ErrInvalidRequest)
	}

	if r.Receiver.IsZero() {
		return fmt.Errorf("%w: receiver is the zero address", bind.ErrInvalidRequest)
	}

	return nil
}

// ClaimAllRewardsOnBehalfRequest is claimAllRewardsOnBehalf(asset, user, receiver)'s input on Contract, sent by a claimer User authorized.
type ClaimAllRewardsOnBehalfRequest struct {
	Contract *types.Address
	Asset    *types.Address
	User     *types.Address
	Receiver *types.Address
}

func NewClaimAllRewardsOnBehalfRequest(contract, asset, user, receiver *types.Address) *ClaimAllRewardsOnBehalfRequest {
	return &ClaimAllRewardsOnBehalfRequest{
		Contract: contract,
		Asset:    asset,
		User:     user,
		Receiver: receiver,
	}
}

func (r *ClaimAllRewardsOnBehalfRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Asset == nil {
		return fmt.Errorf("%w: asset is nil", bind.ErrInvalidRequest)
	}

	if r.Asset.IsZero() {
		return fmt.Errorf("%w: asset is the zero address", bind.ErrInvalidRequest)
	}

	if r.User == nil {
		return fmt.Errorf("%w: user is nil", bind.ErrInvalidRequest)
	}

	if r.User.IsZero() {
		return fmt.Errorf("%w: user is the zero address", bind.ErrInvalidRequest)
	}

	if r.Receiver == nil {
		return fmt.Errorf("%w: receiver is nil", bind.ErrInvalidRequest)
	}

	if r.Receiver.IsZero() {
		return fmt.Errorf("%w: receiver is the zero address", bind.ErrInvalidRequest)
	}

	return nil
}

// ClaimAllRewardsPermitRequest is claimAllRewardsPermit(asset, user, receiver, deadline, sig)'s input on Contract, where Signature is User's ClaimAllRewardsPermit naming the sender as caller.
type ClaimAllRewardsPermitRequest struct {
	Contract  *types.Address
	Asset     *types.Address
	User      *types.Address
	Receiver  *types.Address
	Deadline  *big.Int
	Signature *types.Signature
}

func NewClaimAllRewardsPermitRequest(contract, asset, user, receiver *types.Address, deadline *big.Int, signature *types.Signature) *ClaimAllRewardsPermitRequest {
	return &ClaimAllRewardsPermitRequest{
		Contract:  contract,
		Asset:     asset,
		User:      user,
		Receiver:  receiver,
		Deadline:  deadline,
		Signature: signature,
	}
}

func (r *ClaimAllRewardsPermitRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Asset == nil {
		return fmt.Errorf("%w: asset is nil", bind.ErrInvalidRequest)
	}

	if r.Asset.IsZero() {
		return fmt.Errorf("%w: asset is the zero address", bind.ErrInvalidRequest)
	}

	if r.User == nil {
		return fmt.Errorf("%w: user is nil", bind.ErrInvalidRequest)
	}

	if r.User.IsZero() {
		return fmt.Errorf("%w: user is the zero address", bind.ErrInvalidRequest)
	}

	if r.Receiver == nil {
		return fmt.Errorf("%w: receiver is nil", bind.ErrInvalidRequest)
	}

	if r.Receiver.IsZero() {
		return fmt.Errorf("%w: receiver is the zero address", bind.ErrInvalidRequest)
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

// ClaimSelectedRewardsRequest is claimSelectedRewards(asset, rewards, receiver)'s input on Contract: only Rewards of Asset are paid to Receiver.
type ClaimSelectedRewardsRequest struct {
	Contract *types.Address
	Asset    *types.Address
	Rewards  []types.Address
	Receiver *types.Address
}

func NewClaimSelectedRewardsRequest(contract, asset *types.Address, rewards []types.Address, receiver *types.Address) *ClaimSelectedRewardsRequest {
	return &ClaimSelectedRewardsRequest{
		Contract: contract,
		Asset:    asset,
		Rewards:  rewards,
		Receiver: receiver,
	}
}

func (r *ClaimSelectedRewardsRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Asset == nil {
		return fmt.Errorf("%w: asset is nil", bind.ErrInvalidRequest)
	}

	if r.Asset.IsZero() {
		return fmt.Errorf("%w: asset is the zero address", bind.ErrInvalidRequest)
	}

	if len(r.Rewards) == 0 {
		return fmt.Errorf("%w: rewards is empty", bind.ErrInvalidRequest)
	}

	if r.Receiver == nil {
		return fmt.Errorf("%w: receiver is nil", bind.ErrInvalidRequest)
	}

	if r.Receiver.IsZero() {
		return fmt.Errorf("%w: receiver is the zero address", bind.ErrInvalidRequest)
	}

	return nil
}

// ClaimSelectedRewardsOnBehalfRequest is claimSelectedRewardsOnBehalf(asset, rewards, user, receiver)'s input on Contract, sent by a claimer User authorized.
type ClaimSelectedRewardsOnBehalfRequest struct {
	Contract *types.Address
	Asset    *types.Address
	Rewards  []types.Address
	User     *types.Address
	Receiver *types.Address
}

func NewClaimSelectedRewardsOnBehalfRequest(contract, asset *types.Address, rewards []types.Address, user, receiver *types.Address) *ClaimSelectedRewardsOnBehalfRequest {
	return &ClaimSelectedRewardsOnBehalfRequest{
		Contract: contract,
		Asset:    asset,
		Rewards:  rewards,
		User:     user,
		Receiver: receiver,
	}
}

func (r *ClaimSelectedRewardsOnBehalfRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Asset == nil {
		return fmt.Errorf("%w: asset is nil", bind.ErrInvalidRequest)
	}

	if r.Asset.IsZero() {
		return fmt.Errorf("%w: asset is the zero address", bind.ErrInvalidRequest)
	}

	if len(r.Rewards) == 0 {
		return fmt.Errorf("%w: rewards is empty", bind.ErrInvalidRequest)
	}

	if r.User == nil {
		return fmt.Errorf("%w: user is nil", bind.ErrInvalidRequest)
	}

	if r.User.IsZero() {
		return fmt.Errorf("%w: user is the zero address", bind.ErrInvalidRequest)
	}

	if r.Receiver == nil {
		return fmt.Errorf("%w: receiver is nil", bind.ErrInvalidRequest)
	}

	if r.Receiver.IsZero() {
		return fmt.Errorf("%w: receiver is the zero address", bind.ErrInvalidRequest)
	}

	return nil
}

// ClaimSelectedRewardsPermitRequest is claimSelectedRewardsPermit(asset, rewards, user, receiver, deadline, sig)'s input on Contract, where Signature is User's ClaimSelectedRewardsPermit naming the sender as caller.
type ClaimSelectedRewardsPermitRequest struct {
	Contract  *types.Address
	Asset     *types.Address
	Rewards   []types.Address
	User      *types.Address
	Receiver  *types.Address
	Deadline  *big.Int
	Signature *types.Signature
}

func NewClaimSelectedRewardsPermitRequest(contract, asset *types.Address, rewards []types.Address, user, receiver *types.Address, deadline *big.Int, signature *types.Signature) *ClaimSelectedRewardsPermitRequest {
	return &ClaimSelectedRewardsPermitRequest{
		Contract:  contract,
		Asset:     asset,
		Rewards:   rewards,
		User:      user,
		Receiver:  receiver,
		Deadline:  deadline,
		Signature: signature,
	}
}

func (r *ClaimSelectedRewardsPermitRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Asset == nil {
		return fmt.Errorf("%w: asset is nil", bind.ErrInvalidRequest)
	}

	if r.Asset.IsZero() {
		return fmt.Errorf("%w: asset is the zero address", bind.ErrInvalidRequest)
	}

	if len(r.Rewards) == 0 {
		return fmt.Errorf("%w: rewards is empty", bind.ErrInvalidRequest)
	}

	if r.User == nil {
		return fmt.Errorf("%w: user is nil", bind.ErrInvalidRequest)
	}

	if r.User.IsZero() {
		return fmt.Errorf("%w: user is the zero address", bind.ErrInvalidRequest)
	}

	if r.Receiver == nil {
		return fmt.Errorf("%w: receiver is nil", bind.ErrInvalidRequest)
	}

	if r.Receiver.IsZero() {
		return fmt.Errorf("%w: receiver is the zero address", bind.ErrInvalidRequest)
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

// ClaimAllRewardsForAssetsRequest is claimAllRewards(assets, receiver)'s input on Contract: every reward of each of Assets goes to Receiver.
type ClaimAllRewardsForAssetsRequest struct {
	Contract *types.Address
	Assets   []types.Address
	Receiver *types.Address
}

func NewClaimAllRewardsForAssetsRequest(contract *types.Address, assets []types.Address, receiver *types.Address) *ClaimAllRewardsForAssetsRequest {
	return &ClaimAllRewardsForAssetsRequest{
		Contract: contract,
		Assets:   assets,
		Receiver: receiver,
	}
}

func (r *ClaimAllRewardsForAssetsRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if len(r.Assets) == 0 {
		return fmt.Errorf("%w: assets is empty", bind.ErrInvalidRequest)
	}

	if r.Receiver == nil {
		return fmt.Errorf("%w: receiver is nil", bind.ErrInvalidRequest)
	}

	if r.Receiver.IsZero() {
		return fmt.Errorf("%w: receiver is the zero address", bind.ErrInvalidRequest)
	}

	return nil
}

// ClaimAllRewardsForAssetsOnBehalfRequest is claimAllRewardsOnBehalf(assets, user, receiver)'s input on Contract, sent by a claimer User authorized.
type ClaimAllRewardsForAssetsOnBehalfRequest struct {
	Contract *types.Address
	Assets   []types.Address
	User     *types.Address
	Receiver *types.Address
}

func NewClaimAllRewardsForAssetsOnBehalfRequest(contract *types.Address, assets []types.Address, user, receiver *types.Address) *ClaimAllRewardsForAssetsOnBehalfRequest {
	return &ClaimAllRewardsForAssetsOnBehalfRequest{
		Contract: contract,
		Assets:   assets,
		User:     user,
		Receiver: receiver,
	}
}

func (r *ClaimAllRewardsForAssetsOnBehalfRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if len(r.Assets) == 0 {
		return fmt.Errorf("%w: assets is empty", bind.ErrInvalidRequest)
	}

	if r.User == nil {
		return fmt.Errorf("%w: user is nil", bind.ErrInvalidRequest)
	}

	if r.User.IsZero() {
		return fmt.Errorf("%w: user is the zero address", bind.ErrInvalidRequest)
	}

	if r.Receiver == nil {
		return fmt.Errorf("%w: receiver is nil", bind.ErrInvalidRequest)
	}

	if r.Receiver.IsZero() {
		return fmt.Errorf("%w: receiver is the zero address", bind.ErrInvalidRequest)
	}

	return nil
}

// ClaimSelectedRewardsForAssetsRequest is claimSelectedRewards(assets, rewards, receiver)'s input on Contract, Rewards[i] listing what to claim of Assets[i].
type ClaimSelectedRewardsForAssetsRequest struct {
	Contract *types.Address
	Assets   []types.Address
	Rewards  [][]types.Address
	Receiver *types.Address
}

func NewClaimSelectedRewardsForAssetsRequest(contract *types.Address, assets []types.Address, rewards [][]types.Address, receiver *types.Address) *ClaimSelectedRewardsForAssetsRequest {
	return &ClaimSelectedRewardsForAssetsRequest{
		Contract: contract,
		Assets:   assets,
		Rewards:  rewards,
		Receiver: receiver,
	}
}

func (r *ClaimSelectedRewardsForAssetsRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if len(r.Assets) == 0 {
		return fmt.Errorf("%w: assets is empty", bind.ErrInvalidRequest)
	}

	if len(r.Rewards) != len(r.Assets) {
		return fmt.Errorf("%w: %d rewards lists for %d assets", bind.ErrInvalidRequest, len(r.Rewards), len(r.Assets))
	}

	if r.Receiver == nil {
		return fmt.Errorf("%w: receiver is nil", bind.ErrInvalidRequest)
	}

	if r.Receiver.IsZero() {
		return fmt.Errorf("%w: receiver is the zero address", bind.ErrInvalidRequest)
	}

	return nil
}

// ClaimSelectedRewardsForAssetsOnBehalfRequest is claimSelectedRewardsOnBehalf(assets, rewards, user, receiver)'s input on Contract, sent by a claimer User authorized.
type ClaimSelectedRewardsForAssetsOnBehalfRequest struct {
	Contract *types.Address
	Assets   []types.Address
	Rewards  [][]types.Address
	User     *types.Address
	Receiver *types.Address
}

func NewClaimSelectedRewardsForAssetsOnBehalfRequest(contract *types.Address, assets []types.Address, rewards [][]types.Address, user, receiver *types.Address) *ClaimSelectedRewardsForAssetsOnBehalfRequest {
	return &ClaimSelectedRewardsForAssetsOnBehalfRequest{
		Contract: contract,
		Assets:   assets,
		Rewards:  rewards,
		User:     user,
		Receiver: receiver,
	}
}

func (r *ClaimSelectedRewardsForAssetsOnBehalfRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if len(r.Assets) == 0 {
		return fmt.Errorf("%w: assets is empty", bind.ErrInvalidRequest)
	}

	if len(r.Rewards) != len(r.Assets) {
		return fmt.Errorf("%w: %d rewards lists for %d assets", bind.ErrInvalidRequest, len(r.Rewards), len(r.Assets))
	}

	if r.User == nil {
		return fmt.Errorf("%w: user is nil", bind.ErrInvalidRequest)
	}

	if r.User.IsZero() {
		return fmt.Errorf("%w: user is the zero address", bind.ErrInvalidRequest)
	}

	if r.Receiver == nil {
		return fmt.Errorf("%w: receiver is nil", bind.ErrInvalidRequest)
	}

	if r.Receiver.IsZero() {
		return fmt.Errorf("%w: receiver is the zero address", bind.ErrInvalidRequest)
	}

	return nil
}

// ClaimAllRewardsPermit is the EIP-712 struct User signs so Caller can claim every reward of Asset to Receiver, Nonce being the controller's nonces(User).
type ClaimAllRewardsPermit struct {
	Asset    *types.Address
	User     *types.Address
	Receiver *types.Address
	Caller   *types.Address
	Nonce    *big.Int
	Deadline *big.Int
}

func NewClaimAllRewardsPermit(asset, user, receiver, caller *types.Address, nonce, deadline *big.Int) *ClaimAllRewardsPermit {
	return &ClaimAllRewardsPermit{
		Asset:    asset,
		User:     user,
		Receiver: receiver,
		Caller:   caller,
		Nonce:    nonce,
		Deadline: deadline,
	}
}

// Hash returns the signable EIP-712 digest for p under the rewards controller's domain.
func (p *ClaimAllRewardsPermit) Hash(domain *eip712.Domain) (*types.Hash, error) {
	if p == nil {
		return nil, fmt.Errorf("umbrella: hash: %w: permit is nil", bind.ErrInvalidRequest)
	}

	message := map[string]any{
		"asset":    p.Asset,
		"user":     p.User,
		"receiver": p.Receiver,
		"caller":   p.Caller,
		"nonce":    p.Nonce,
		"deadline": p.Deadline,
	}

	h, err := eip712.Hash(domain, "ClaimAllRewards", claimAllRewardsTypes, message)
	if err != nil {
		return nil, fmt.Errorf("umbrella: hash: %w", err)
	}
	return h, nil
}

// Sign returns signer's signature over p's digest under domain, for ClaimAllRewardsPermitRequest.Signature.
func (p *ClaimAllRewardsPermit) Sign(domain *eip712.Domain, signer core.Signer) (*types.Signature, error) {
	digest, err := p.Hash(domain)
	if err != nil {
		return nil, err
	}

	if signer == nil {
		return nil, fmt.Errorf("umbrella: sign: %w", core.ErrSignerUnset)
	}
	sig, err := signer.Sign(digest)
	if err != nil {
		return nil, fmt.Errorf("umbrella: sign: %w", err)
	}
	return sig, nil
}

// ClaimSelectedRewardsPermit is the EIP-712 struct User signs so Caller can claim Rewards of Asset to Receiver, Nonce being the controller's nonces(User).
type ClaimSelectedRewardsPermit struct {
	Asset    *types.Address
	Rewards  []types.Address
	User     *types.Address
	Receiver *types.Address
	Caller   *types.Address
	Nonce    *big.Int
	Deadline *big.Int
}

func NewClaimSelectedRewardsPermit(asset *types.Address, rewards []types.Address, user, receiver, caller *types.Address, nonce, deadline *big.Int) *ClaimSelectedRewardsPermit {
	return &ClaimSelectedRewardsPermit{
		Asset:    asset,
		Rewards:  rewards,
		User:     user,
		Receiver: receiver,
		Caller:   caller,
		Nonce:    nonce,
		Deadline: deadline,
	}
}

// Hash returns the signable EIP-712 digest for p under the rewards controller's domain.
func (p *ClaimSelectedRewardsPermit) Hash(domain *eip712.Domain) (*types.Hash, error) {
	if p == nil {
		return nil, fmt.Errorf("umbrella: hash: %w: permit is nil", bind.ErrInvalidRequest)
	}

	message := map[string]any{
		"asset":    p.Asset,
		"rewards":  p.Rewards,
		"user":     p.User,
		"receiver": p.Receiver,
		"caller":   p.Caller,
		"nonce":    p.Nonce,
		"deadline": p.Deadline,
	}

	h, err := eip712.Hash(domain, "ClaimSelectedRewards", claimSelectedRewardsTypes, message)
	if err != nil {
		return nil, fmt.Errorf("umbrella: hash: %w", err)
	}
	return h, nil
}

// Sign returns signer's signature over p's digest under domain, for ClaimSelectedRewardsPermitRequest.Signature.
func (p *ClaimSelectedRewardsPermit) Sign(domain *eip712.Domain, signer core.Signer) (*types.Signature, error) {
	digest, err := p.Hash(domain)
	if err != nil {
		return nil, err
	}

	if signer == nil {
		return nil, fmt.Errorf("umbrella: sign: %w", core.ErrSignerUnset)
	}
	sig, err := signer.Sign(digest)
	if err != nil {
		return nil, fmt.Errorf("umbrella: sign: %w", err)
	}
	return sig, nil
}

// AssetData mirrors IRewardsStructs.AssetDataExternal: the liquidity emissions target and when the asset's indexes last moved.
type AssetData struct {
	TargetLiquidity     *big.Int
	LastUpdateTimestamp *big.Int
}

func NewAssetData(targetLiquidity, lastUpdateTimestamp *big.Int) *AssetData {
	return &AssetData{
		TargetLiquidity:     targetLiquidity,
		LastUpdateTimestamp: lastUpdateTimestamp,
	}
}

// RewardData mirrors IRewardsStructs.RewardDataExternal: one reward's index, emission cap and distribution end.
type RewardData struct {
	Reward               *types.Address
	Index                *big.Int
	MaxEmissionPerSecond *big.Int
	DistributionEnd      *big.Int
}

func NewRewardData(reward *types.Address, index, maxEmissionPerSecond, distributionEnd *big.Int) *RewardData {
	return &RewardData{
		Reward:               reward,
		Index:                index,
		MaxEmissionPerSecond: maxEmissionPerSecond,
		DistributionEnd:      distributionEnd,
	}
}

// AssetAndRewardsData is getAssetAndRewardsData's reply: the asset's data and every reward it pays.
type AssetAndRewardsData struct {
	Asset   *AssetData
	Rewards []RewardData
}

func NewAssetAndRewardsData(asset *AssetData, rewards []RewardData) *AssetAndRewardsData {
	return &AssetAndRewardsData{
		Asset:   asset,
		Rewards: rewards,
	}
}

// EmissionData mirrors IRewardsStructs.EmissionData: the target liquidity curve one reward's emission follows.
type EmissionData struct {
	TargetLiquidity       *big.Int
	TargetLiquidityExcess *big.Int
	MaxEmission           *big.Int
	FlatEmission          *big.Int
}

func NewEmissionData(targetLiquidity, targetLiquidityExcess, maxEmission, flatEmission *big.Int) *EmissionData {
	return &EmissionData{
		TargetLiquidity:       targetLiquidity,
		TargetLiquidityExcess: targetLiquidityExcess,
		MaxEmission:           maxEmission,
		FlatEmission:          flatEmission,
	}
}

// UserData mirrors IRewardsStructs.UserDataExternal: the user's index and the reward accrued up to it.
type UserData struct {
	Index   *big.Int
	Accrued *big.Int
}

func NewUserData(index, accrued *big.Int) *UserData {
	return &UserData{
		Index:   index,
		Accrued: accrued,
	}
}

// UserRewardData is one entry of getUserDataByAsset: the reward with the user's index and accrued amount.
type UserRewardData struct {
	Reward  *types.Address
	Index   *big.Int
	Accrued *big.Int
}

func NewUserRewardData(reward *types.Address, index, accrued *big.Int) *UserRewardData {
	return &UserRewardData{
		Reward:  reward,
		Index:   index,
		Accrued: accrued,
	}
}

// RewardAmount pairs a reward token with an amount, from the parallel arrays claims and calculateCurrentUserRewards return.
type RewardAmount struct {
	Reward *types.Address
	Amount *big.Int
}

func NewRewardAmount(reward *types.Address, amount *big.Int) *RewardAmount {
	return &RewardAmount{
		Reward: reward,
		Amount: amount,
	}
}
