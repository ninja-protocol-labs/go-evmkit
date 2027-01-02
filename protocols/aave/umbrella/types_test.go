package umbrella

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip712"
)

func TestRequestsValidate(t *testing.T) {
	addr := types.MustNewAddressFromHex("0xfD055B11563b80648091d0F69704dD647714e134")
	zero := types.ZeroAddress()
	one := big.NewInt(1)
	tooBig := new(big.Int).Lsh(big.NewInt(1), 256)
	r, _ := new(big.Int).SetString("1111111111111111111111111111111111111111111111111111111111111111", 16)
	s, _ := new(big.Int).SetString("2222222222222222222222222222222222222222222222222222222222222222", 16)
	sig, err := types.NewSignatureFromRSV(r, s, 0)
	require.NoError(t, err)

	for _, tc := range []struct {
		req  interface{ Validate() error }
		want string
	}{
		{(*StakeTokenRequest)(nil), "invalid request: request is nil"},
		{&StakeTokenRequest{}, "invalid request: contract is nil"},
		{(*StakerRequest)(nil), "invalid request: request is nil"},
		{&StakerRequest{}, "invalid request: contract is nil"},
		{&StakerRequest{Contract: addr}, "invalid request: user is nil"},
		{(*IsCooldownOperatorRequest)(nil), "invalid request: request is nil"},
		{&IsCooldownOperatorRequest{}, "invalid request: contract is nil"},
		{&IsCooldownOperatorRequest{Contract: addr}, "invalid request: user is nil"},
		{&IsCooldownOperatorRequest{Contract: addr, User: addr}, "invalid request: operator is nil"},
		{(*CooldownRequest)(nil), "invalid request: request is nil"},
		{&CooldownRequest{}, "invalid request: contract is nil"},
		{&CooldownRequest{Contract: zero}, "invalid request: contract is the zero address"},
		{(*CooldownOnBehalfOfRequest)(nil), "invalid request: request is nil"},
		{&CooldownOnBehalfOfRequest{}, "invalid request: contract is nil"},
		{&CooldownOnBehalfOfRequest{Contract: zero}, "invalid request: contract is the zero address"},
		{&CooldownOnBehalfOfRequest{Contract: addr}, "invalid request: owner is nil"},
		{&CooldownOnBehalfOfRequest{Contract: addr, Owner: zero}, "invalid request: owner is the zero address"},
		{(*CooldownWithPermitRequest)(nil), "invalid request: request is nil"},
		{&CooldownWithPermitRequest{}, "invalid request: contract is nil"},
		{&CooldownWithPermitRequest{Contract: zero}, "invalid request: contract is the zero address"},
		{&CooldownWithPermitRequest{Contract: addr}, "invalid request: user is nil"},
		{&CooldownWithPermitRequest{Contract: addr, User: zero}, "invalid request: user is the zero address"},
		{&CooldownWithPermitRequest{Contract: addr, User: addr}, "invalid request: deadline is nil"},
		{&CooldownWithPermitRequest{Contract: addr, User: addr, Deadline: tooBig}, "invalid request: deadline is out of uint256 range"},
		{&CooldownWithPermitRequest{Contract: addr, User: addr, Deadline: big.NewInt(-1)}, "invalid request: deadline is out of uint256 range"},
		{&CooldownWithPermitRequest{Contract: addr, User: addr, Deadline: one}, "invalid request: signature is nil or empty"},
		{(*SetCooldownOperatorRequest)(nil), "invalid request: request is nil"},
		{&SetCooldownOperatorRequest{}, "invalid request: contract is nil"},
		{&SetCooldownOperatorRequest{Contract: zero}, "invalid request: contract is the zero address"},
		{&SetCooldownOperatorRequest{Contract: addr}, "invalid request: operator is nil"},
		{(*DepositWithPermitRequest)(nil), "invalid request: request is nil"},
		{&DepositWithPermitRequest{}, "invalid request: contract is nil"},
		{&DepositWithPermitRequest{Contract: zero}, "invalid request: contract is the zero address"},
		{&DepositWithPermitRequest{Contract: addr}, "invalid request: assets is nil"},
		{&DepositWithPermitRequest{Contract: addr, Assets: tooBig}, "invalid request: assets is out of uint256 range"},
		{&DepositWithPermitRequest{Contract: addr, Assets: big.NewInt(-1)}, "invalid request: assets is out of uint256 range"},
		{&DepositWithPermitRequest{Contract: addr, Assets: one}, "invalid request: receiver is nil"},
		{&DepositWithPermitRequest{Contract: addr, Assets: one, Receiver: zero}, "invalid request: receiver is the zero address"},
		{&DepositWithPermitRequest{Contract: addr, Assets: one, Receiver: addr}, "invalid request: deadline is nil"},
		{&DepositWithPermitRequest{Contract: addr, Assets: one, Receiver: addr, Deadline: tooBig}, "invalid request: deadline is out of uint256 range"},
		{&DepositWithPermitRequest{Contract: addr, Assets: one, Receiver: addr, Deadline: big.NewInt(-1)}, "invalid request: deadline is out of uint256 range"},
		{&DepositWithPermitRequest{Contract: addr, Assets: one, Receiver: addr, Deadline: one}, "invalid request: signature is nil or empty"},
		{(*RewardsControllerRequest)(nil), "invalid request: request is nil"},
		{&RewardsControllerRequest{}, "invalid request: contract is nil"},
		{(*RewardsAssetRequest)(nil), "invalid request: request is nil"},
		{&RewardsAssetRequest{}, "invalid request: contract is nil"},
		{&RewardsAssetRequest{Contract: addr}, "invalid request: asset is nil"},
		{(*AssetRewardRequest)(nil), "invalid request: request is nil"},
		{&AssetRewardRequest{}, "invalid request: contract is nil"},
		{&AssetRewardRequest{Contract: addr}, "invalid request: asset is nil"},
		{&AssetRewardRequest{Contract: addr, Asset: addr}, "invalid request: reward is nil"},
		{(*UserAssetRequest)(nil), "invalid request: request is nil"},
		{&UserAssetRequest{}, "invalid request: contract is nil"},
		{&UserAssetRequest{Contract: addr}, "invalid request: asset is nil"},
		{&UserAssetRequest{Contract: addr, Asset: addr}, "invalid request: user is nil"},
		{(*UserRewardRequest)(nil), "invalid request: request is nil"},
		{&UserRewardRequest{}, "invalid request: contract is nil"},
		{&UserRewardRequest{Contract: addr}, "invalid request: asset is nil"},
		{&UserRewardRequest{Contract: addr, Asset: addr}, "invalid request: reward is nil"},
		{&UserRewardRequest{Contract: addr, Asset: addr, Reward: addr}, "invalid request: user is nil"},
		{(*IsClaimerAuthorizedRequest)(nil), "invalid request: request is nil"},
		{&IsClaimerAuthorizedRequest{}, "invalid request: contract is nil"},
		{&IsClaimerAuthorizedRequest{Contract: addr}, "invalid request: user is nil"},
		{&IsClaimerAuthorizedRequest{Contract: addr, User: addr}, "invalid request: claimer is nil"},
		{(*RewardsNoncesRequest)(nil), "invalid request: request is nil"},
		{&RewardsNoncesRequest{}, "invalid request: contract is nil"},
		{&RewardsNoncesRequest{Contract: addr}, "invalid request: owner is nil"},
		{(*SetClaimerRequest)(nil), "invalid request: request is nil"},
		{&SetClaimerRequest{}, "invalid request: contract is nil"},
		{&SetClaimerRequest{Contract: zero}, "invalid request: contract is the zero address"},
		{&SetClaimerRequest{Contract: addr}, "invalid request: claimer is nil"},
		{&SetClaimerRequest{Contract: addr, Claimer: zero}, "invalid request: claimer is the zero address"},
		{(*ClaimAllRewardsRequest)(nil), "invalid request: request is nil"},
		{&ClaimAllRewardsRequest{}, "invalid request: contract is nil"},
		{&ClaimAllRewardsRequest{Contract: zero}, "invalid request: contract is the zero address"},
		{&ClaimAllRewardsRequest{Contract: addr}, "invalid request: asset is nil"},
		{&ClaimAllRewardsRequest{Contract: addr, Asset: zero}, "invalid request: asset is the zero address"},
		{&ClaimAllRewardsRequest{Contract: addr, Asset: addr}, "invalid request: receiver is nil"},
		{&ClaimAllRewardsRequest{Contract: addr, Asset: addr, Receiver: zero}, "invalid request: receiver is the zero address"},
		{(*ClaimAllRewardsOnBehalfRequest)(nil), "invalid request: request is nil"},
		{&ClaimAllRewardsOnBehalfRequest{}, "invalid request: contract is nil"},
		{&ClaimAllRewardsOnBehalfRequest{Contract: zero}, "invalid request: contract is the zero address"},
		{&ClaimAllRewardsOnBehalfRequest{Contract: addr}, "invalid request: asset is nil"},
		{&ClaimAllRewardsOnBehalfRequest{Contract: addr, Asset: zero}, "invalid request: asset is the zero address"},
		{&ClaimAllRewardsOnBehalfRequest{Contract: addr, Asset: addr}, "invalid request: user is nil"},
		{&ClaimAllRewardsOnBehalfRequest{Contract: addr, Asset: addr, User: zero}, "invalid request: user is the zero address"},
		{&ClaimAllRewardsOnBehalfRequest{Contract: addr, Asset: addr, User: addr}, "invalid request: receiver is nil"},
		{&ClaimAllRewardsOnBehalfRequest{Contract: addr, Asset: addr, User: addr, Receiver: zero}, "invalid request: receiver is the zero address"},
		{(*ClaimAllRewardsPermitRequest)(nil), "invalid request: request is nil"},
		{&ClaimAllRewardsPermitRequest{}, "invalid request: contract is nil"},
		{&ClaimAllRewardsPermitRequest{Contract: zero}, "invalid request: contract is the zero address"},
		{&ClaimAllRewardsPermitRequest{Contract: addr}, "invalid request: asset is nil"},
		{&ClaimAllRewardsPermitRequest{Contract: addr, Asset: zero}, "invalid request: asset is the zero address"},
		{&ClaimAllRewardsPermitRequest{Contract: addr, Asset: addr}, "invalid request: user is nil"},
		{&ClaimAllRewardsPermitRequest{Contract: addr, Asset: addr, User: zero}, "invalid request: user is the zero address"},
		{&ClaimAllRewardsPermitRequest{Contract: addr, Asset: addr, User: addr}, "invalid request: receiver is nil"},
		{&ClaimAllRewardsPermitRequest{Contract: addr, Asset: addr, User: addr, Receiver: zero}, "invalid request: receiver is the zero address"},
		{&ClaimAllRewardsPermitRequest{Contract: addr, Asset: addr, User: addr, Receiver: addr}, "invalid request: deadline is nil"},
		{&ClaimAllRewardsPermitRequest{Contract: addr, Asset: addr, User: addr, Receiver: addr, Deadline: tooBig}, "invalid request: deadline is out of uint256 range"},
		{&ClaimAllRewardsPermitRequest{Contract: addr, Asset: addr, User: addr, Receiver: addr, Deadline: big.NewInt(-1)}, "invalid request: deadline is out of uint256 range"},
		{&ClaimAllRewardsPermitRequest{Contract: addr, Asset: addr, User: addr, Receiver: addr, Deadline: one}, "invalid request: signature is nil or empty"},
		{(*ClaimSelectedRewardsRequest)(nil), "invalid request: request is nil"},
		{&ClaimSelectedRewardsRequest{}, "invalid request: contract is nil"},
		{&ClaimSelectedRewardsRequest{Contract: zero}, "invalid request: contract is the zero address"},
		{&ClaimSelectedRewardsRequest{Contract: addr}, "invalid request: asset is nil"},
		{&ClaimSelectedRewardsRequest{Contract: addr, Asset: zero}, "invalid request: asset is the zero address"},
		{&ClaimSelectedRewardsRequest{Contract: addr, Asset: addr}, "invalid request: rewards is empty"},
		{&ClaimSelectedRewardsRequest{Contract: addr, Asset: addr, Rewards: []types.Address{*addr}}, "invalid request: receiver is nil"},
		{&ClaimSelectedRewardsRequest{Contract: addr, Asset: addr, Rewards: []types.Address{*addr}, Receiver: zero}, "invalid request: receiver is the zero address"},
		{(*ClaimSelectedRewardsOnBehalfRequest)(nil), "invalid request: request is nil"},
		{&ClaimSelectedRewardsOnBehalfRequest{}, "invalid request: contract is nil"},
		{&ClaimSelectedRewardsOnBehalfRequest{Contract: zero}, "invalid request: contract is the zero address"},
		{&ClaimSelectedRewardsOnBehalfRequest{Contract: addr}, "invalid request: asset is nil"},
		{&ClaimSelectedRewardsOnBehalfRequest{Contract: addr, Asset: zero}, "invalid request: asset is the zero address"},
		{&ClaimSelectedRewardsOnBehalfRequest{Contract: addr, Asset: addr}, "invalid request: rewards is empty"},
		{&ClaimSelectedRewardsOnBehalfRequest{Contract: addr, Asset: addr, Rewards: []types.Address{*addr}}, "invalid request: user is nil"},
		{&ClaimSelectedRewardsOnBehalfRequest{Contract: addr, Asset: addr, Rewards: []types.Address{*addr}, User: zero}, "invalid request: user is the zero address"},
		{&ClaimSelectedRewardsOnBehalfRequest{Contract: addr, Asset: addr, Rewards: []types.Address{*addr}, User: addr}, "invalid request: receiver is nil"},
		{&ClaimSelectedRewardsOnBehalfRequest{Contract: addr, Asset: addr, Rewards: []types.Address{*addr}, User: addr, Receiver: zero}, "invalid request: receiver is the zero address"},
		{(*ClaimSelectedRewardsPermitRequest)(nil), "invalid request: request is nil"},
		{&ClaimSelectedRewardsPermitRequest{}, "invalid request: contract is nil"},
		{&ClaimSelectedRewardsPermitRequest{Contract: zero}, "invalid request: contract is the zero address"},
		{&ClaimSelectedRewardsPermitRequest{Contract: addr}, "invalid request: asset is nil"},
		{&ClaimSelectedRewardsPermitRequest{Contract: addr, Asset: zero}, "invalid request: asset is the zero address"},
		{&ClaimSelectedRewardsPermitRequest{Contract: addr, Asset: addr}, "invalid request: rewards is empty"},
		{&ClaimSelectedRewardsPermitRequest{Contract: addr, Asset: addr, Rewards: []types.Address{*addr}}, "invalid request: user is nil"},
		{&ClaimSelectedRewardsPermitRequest{Contract: addr, Asset: addr, Rewards: []types.Address{*addr}, User: zero}, "invalid request: user is the zero address"},
		{&ClaimSelectedRewardsPermitRequest{Contract: addr, Asset: addr, Rewards: []types.Address{*addr}, User: addr}, "invalid request: receiver is nil"},
		{&ClaimSelectedRewardsPermitRequest{Contract: addr, Asset: addr, Rewards: []types.Address{*addr}, User: addr, Receiver: zero}, "invalid request: receiver is the zero address"},
		{&ClaimSelectedRewardsPermitRequest{Contract: addr, Asset: addr, Rewards: []types.Address{*addr}, User: addr, Receiver: addr}, "invalid request: deadline is nil"},
		{&ClaimSelectedRewardsPermitRequest{Contract: addr, Asset: addr, Rewards: []types.Address{*addr}, User: addr, Receiver: addr, Deadline: tooBig}, "invalid request: deadline is out of uint256 range"},
		{&ClaimSelectedRewardsPermitRequest{Contract: addr, Asset: addr, Rewards: []types.Address{*addr}, User: addr, Receiver: addr, Deadline: big.NewInt(-1)}, "invalid request: deadline is out of uint256 range"},
		{&ClaimSelectedRewardsPermitRequest{Contract: addr, Asset: addr, Rewards: []types.Address{*addr}, User: addr, Receiver: addr, Deadline: one}, "invalid request: signature is nil or empty"},
		{(*ClaimAllRewardsForAssetsRequest)(nil), "invalid request: request is nil"},
		{&ClaimAllRewardsForAssetsRequest{}, "invalid request: contract is nil"},
		{&ClaimAllRewardsForAssetsRequest{Contract: zero}, "invalid request: contract is the zero address"},
		{&ClaimAllRewardsForAssetsRequest{Contract: addr}, "invalid request: assets is empty"},
		{&ClaimAllRewardsForAssetsRequest{Contract: addr, Assets: []types.Address{*addr}}, "invalid request: receiver is nil"},
		{&ClaimAllRewardsForAssetsRequest{Contract: addr, Assets: []types.Address{*addr}, Receiver: zero}, "invalid request: receiver is the zero address"},
		{(*ClaimAllRewardsForAssetsOnBehalfRequest)(nil), "invalid request: request is nil"},
		{&ClaimAllRewardsForAssetsOnBehalfRequest{}, "invalid request: contract is nil"},
		{&ClaimAllRewardsForAssetsOnBehalfRequest{Contract: zero}, "invalid request: contract is the zero address"},
		{&ClaimAllRewardsForAssetsOnBehalfRequest{Contract: addr}, "invalid request: assets is empty"},
		{&ClaimAllRewardsForAssetsOnBehalfRequest{Contract: addr, Assets: []types.Address{*addr}}, "invalid request: user is nil"},
		{&ClaimAllRewardsForAssetsOnBehalfRequest{Contract: addr, Assets: []types.Address{*addr}, User: zero}, "invalid request: user is the zero address"},
		{&ClaimAllRewardsForAssetsOnBehalfRequest{Contract: addr, Assets: []types.Address{*addr}, User: addr}, "invalid request: receiver is nil"},
		{&ClaimAllRewardsForAssetsOnBehalfRequest{Contract: addr, Assets: []types.Address{*addr}, User: addr, Receiver: zero}, "invalid request: receiver is the zero address"},
		{(*ClaimSelectedRewardsForAssetsRequest)(nil), "invalid request: request is nil"},
		{&ClaimSelectedRewardsForAssetsRequest{}, "invalid request: contract is nil"},
		{&ClaimSelectedRewardsForAssetsRequest{Contract: zero}, "invalid request: contract is the zero address"},
		{&ClaimSelectedRewardsForAssetsRequest{Contract: addr}, "invalid request: assets is empty"},
		{&ClaimSelectedRewardsForAssetsRequest{Contract: addr, Assets: []types.Address{*addr}}, "invalid request: 0 rewards lists for 1 assets"},
		{&ClaimSelectedRewardsForAssetsRequest{Contract: addr, Assets: []types.Address{*addr}, Rewards: [][]types.Address{{*addr}}}, "invalid request: receiver is nil"},
		{&ClaimSelectedRewardsForAssetsRequest{Contract: addr, Assets: []types.Address{*addr}, Rewards: [][]types.Address{{*addr}}, Receiver: zero}, "invalid request: receiver is the zero address"},
		{(*ClaimSelectedRewardsForAssetsOnBehalfRequest)(nil), "invalid request: request is nil"},
		{&ClaimSelectedRewardsForAssetsOnBehalfRequest{}, "invalid request: contract is nil"},
		{&ClaimSelectedRewardsForAssetsOnBehalfRequest{Contract: zero}, "invalid request: contract is the zero address"},
		{&ClaimSelectedRewardsForAssetsOnBehalfRequest{Contract: addr}, "invalid request: assets is empty"},
		{&ClaimSelectedRewardsForAssetsOnBehalfRequest{Contract: addr, Assets: []types.Address{*addr}}, "invalid request: 0 rewards lists for 1 assets"},
		{&ClaimSelectedRewardsForAssetsOnBehalfRequest{Contract: addr, Assets: []types.Address{*addr}, Rewards: [][]types.Address{{*addr}}}, "invalid request: user is nil"},
		{&ClaimSelectedRewardsForAssetsOnBehalfRequest{Contract: addr, Assets: []types.Address{*addr}, Rewards: [][]types.Address{{*addr}}, User: zero}, "invalid request: user is the zero address"},
		{&ClaimSelectedRewardsForAssetsOnBehalfRequest{Contract: addr, Assets: []types.Address{*addr}, Rewards: [][]types.Address{{*addr}}, User: addr}, "invalid request: receiver is nil"},
		{&ClaimSelectedRewardsForAssetsOnBehalfRequest{Contract: addr, Assets: []types.Address{*addr}, Rewards: [][]types.Address{{*addr}}, User: addr, Receiver: zero}, "invalid request: receiver is the zero address"},
		{(*BatchHelperRequest)(nil), "invalid request: request is nil"},
		{&BatchHelperRequest{}, "invalid request: contract is nil"},
		{(*InitializePathRequest)(nil), "invalid request: request is nil"},
		{&InitializePathRequest{}, "invalid request: contract is nil"},
		{&InitializePathRequest{Contract: zero}, "invalid request: contract is the zero address"},
		{&InitializePathRequest{Contract: addr}, "invalid request: stakeTokens is empty"},
		{(*CooldownPermitRequest)(nil), "invalid request: request is nil"},
		{&CooldownPermitRequest{}, "invalid request: contract is nil"},
		{&CooldownPermitRequest{Contract: zero}, "invalid request: contract is the zero address"},
		{&CooldownPermitRequest{Contract: addr}, "invalid request: stakeToken is nil"},
		{&CooldownPermitRequest{Contract: addr, StakeToken: zero}, "invalid request: stakeToken is the zero address"},
		{&CooldownPermitRequest{Contract: addr, StakeToken: addr}, "invalid request: deadline is nil"},
		{&CooldownPermitRequest{Contract: addr, StakeToken: addr, Deadline: tooBig}, "invalid request: deadline is out of uint256 range"},
		{&CooldownPermitRequest{Contract: addr, StakeToken: addr, Deadline: big.NewInt(-1)}, "invalid request: deadline is out of uint256 range"},
		{&CooldownPermitRequest{Contract: addr, StakeToken: addr, Deadline: one}, "invalid request: signature is nil or empty"},
		{(*ClaimRewardsPermitRequest)(nil), "invalid request: request is nil"},
		{&ClaimRewardsPermitRequest{}, "invalid request: contract is nil"},
		{&ClaimRewardsPermitRequest{Contract: zero}, "invalid request: contract is the zero address"},
		{&ClaimRewardsPermitRequest{Contract: addr}, "invalid request: stakeToken is nil"},
		{&ClaimRewardsPermitRequest{Contract: addr, StakeToken: zero}, "invalid request: stakeToken is the zero address"},
		{&ClaimRewardsPermitRequest{Contract: addr, StakeToken: addr}, "invalid request: rewards is empty"},
		{&ClaimRewardsPermitRequest{Contract: addr, StakeToken: addr, Rewards: []types.Address{*addr}}, "invalid request: deadline is nil"},
		{&ClaimRewardsPermitRequest{Contract: addr, StakeToken: addr, Rewards: []types.Address{*addr}, Deadline: tooBig}, "invalid request: deadline is out of uint256 range"},
		{&ClaimRewardsPermitRequest{Contract: addr, StakeToken: addr, Rewards: []types.Address{*addr}, Deadline: big.NewInt(-1)}, "invalid request: deadline is out of uint256 range"},
		{&ClaimRewardsPermitRequest{Contract: addr, StakeToken: addr, Rewards: []types.Address{*addr}, Deadline: one}, "invalid request: signature is nil or empty"},
		{(*BatchPermitRequest)(nil), "invalid request: request is nil"},
		{&BatchPermitRequest{}, "invalid request: contract is nil"},
		{&BatchPermitRequest{Contract: zero}, "invalid request: contract is the zero address"},
		{&BatchPermitRequest{Contract: addr}, "invalid request: token is nil"},
		{&BatchPermitRequest{Contract: addr, Token: zero}, "invalid request: token is the zero address"},
		{&BatchPermitRequest{Contract: addr, Token: addr}, "invalid request: value is nil"},
		{&BatchPermitRequest{Contract: addr, Token: addr, Value: tooBig}, "invalid request: value is out of uint256 range"},
		{&BatchPermitRequest{Contract: addr, Token: addr, Value: big.NewInt(-1)}, "invalid request: value is out of uint256 range"},
		{&BatchPermitRequest{Contract: addr, Token: addr, Value: one}, "invalid request: deadline is nil"},
		{&BatchPermitRequest{Contract: addr, Token: addr, Value: one, Deadline: tooBig}, "invalid request: deadline is out of uint256 range"},
		{&BatchPermitRequest{Contract: addr, Token: addr, Value: one, Deadline: big.NewInt(-1)}, "invalid request: deadline is out of uint256 range"},
		{&BatchPermitRequest{Contract: addr, Token: addr, Value: one, Deadline: one}, "invalid request: signature is nil or empty"},
		{(*BatchDepositRequest)(nil), "invalid request: request is nil"},
		{&BatchDepositRequest{}, "invalid request: contract is nil"},
		{&BatchDepositRequest{Contract: zero}, "invalid request: contract is the zero address"},
		{&BatchDepositRequest{Contract: addr}, "invalid request: stakeToken is nil"},
		{&BatchDepositRequest{Contract: addr, StakeToken: zero}, "invalid request: stakeToken is the zero address"},
		{&BatchDepositRequest{Contract: addr, StakeToken: addr}, "invalid request: edgeToken is nil"},
		{&BatchDepositRequest{Contract: addr, StakeToken: addr, EdgeToken: zero}, "invalid request: edgeToken is the zero address"},
		{&BatchDepositRequest{Contract: addr, StakeToken: addr, EdgeToken: addr}, "invalid request: value is nil"},
		{&BatchDepositRequest{Contract: addr, StakeToken: addr, EdgeToken: addr, Value: tooBig}, "invalid request: value is out of uint256 range"},
		{&BatchDepositRequest{Contract: addr, StakeToken: addr, EdgeToken: addr, Value: big.NewInt(-1)}, "invalid request: value is out of uint256 range"},
		{(*BatchRedeemRequest)(nil), "invalid request: request is nil"},
		{&BatchRedeemRequest{}, "invalid request: contract is nil"},
		{&BatchRedeemRequest{Contract: zero}, "invalid request: contract is the zero address"},
		{&BatchRedeemRequest{Contract: addr}, "invalid request: stakeToken is nil"},
		{&BatchRedeemRequest{Contract: addr, StakeToken: zero}, "invalid request: stakeToken is the zero address"},
		{&BatchRedeemRequest{Contract: addr, StakeToken: addr}, "invalid request: edgeToken is nil"},
		{&BatchRedeemRequest{Contract: addr, StakeToken: addr, EdgeToken: zero}, "invalid request: edgeToken is the zero address"},
		{&BatchRedeemRequest{Contract: addr, StakeToken: addr, EdgeToken: addr}, "invalid request: value is nil"},
		{&BatchRedeemRequest{Contract: addr, StakeToken: addr, EdgeToken: addr, Value: tooBig}, "invalid request: value is out of uint256 range"},
		{&BatchRedeemRequest{Contract: addr, StakeToken: addr, EdgeToken: addr, Value: big.NewInt(-1)}, "invalid request: value is out of uint256 range"},
		{(*MulticallRequest)(nil), "invalid request: request is nil"},
		{&MulticallRequest{}, "invalid request: contract is nil"},
		{&MulticallRequest{Contract: zero}, "invalid request: contract is the zero address"},
		{&MulticallRequest{Contract: addr}, "invalid request: calls is empty"},
		{(*UmbrellaRequest)(nil), "invalid request: request is nil"},
		{&UmbrellaRequest{}, "invalid request: contract is nil"},
		{(*UmbrellaStakeTokenRequest)(nil), "invalid request: request is nil"},
		{&UmbrellaStakeTokenRequest{}, "invalid request: contract is nil"},
		{&UmbrellaStakeTokenRequest{Contract: addr}, "invalid request: stakeToken is nil"},
		{(*ReserveRequest)(nil), "invalid request: request is nil"},
		{&ReserveRequest{}, "invalid request: contract is nil"},
		{&ReserveRequest{Contract: addr}, "invalid request: reserve is nil"},
		{(*ReserveSlashingConfigRequest)(nil), "invalid request: request is nil"},
		{&ReserveSlashingConfigRequest{}, "invalid request: contract is nil"},
		{&ReserveSlashingConfigRequest{Contract: addr}, "invalid request: reserve is nil"},
		{&ReserveSlashingConfigRequest{Contract: addr, Reserve: addr}, "invalid request: stakeToken is nil"},
	} {
		err := tc.req.Validate()
		require.ErrorIs(t, err, bind.ErrInvalidRequest, tc.want)
		require.EqualError(t, err, tc.want)
	}

	for _, req := range []interface{ Validate() error }{
		&StakeTokenRequest{Contract: addr},
		&StakerRequest{Contract: addr, User: addr},
		&IsCooldownOperatorRequest{Contract: addr, User: addr, Operator: addr},
		&CooldownRequest{Contract: addr},
		&CooldownOnBehalfOfRequest{Contract: addr, Owner: addr},
		&CooldownWithPermitRequest{Contract: addr, User: addr, Deadline: one, Signature: sig},
		&SetCooldownOperatorRequest{Contract: addr, Operator: addr, Flag: true},
		&DepositWithPermitRequest{Contract: addr, Assets: one, Receiver: addr, Deadline: one, Signature: sig},
		&RewardsControllerRequest{Contract: addr},
		&RewardsAssetRequest{Contract: addr, Asset: addr},
		&AssetRewardRequest{Contract: addr, Asset: addr, Reward: addr},
		&UserAssetRequest{Contract: addr, Asset: addr, User: addr},
		&UserRewardRequest{Contract: addr, Asset: addr, Reward: addr, User: addr},
		&IsClaimerAuthorizedRequest{Contract: addr, User: addr, Claimer: addr},
		&RewardsNoncesRequest{Contract: addr, Owner: addr},
		&SetClaimerRequest{Contract: addr, Claimer: addr, Flag: true},
		&ClaimAllRewardsRequest{Contract: addr, Asset: addr, Receiver: addr},
		&ClaimAllRewardsOnBehalfRequest{Contract: addr, Asset: addr, User: addr, Receiver: addr},
		&ClaimAllRewardsPermitRequest{Contract: addr, Asset: addr, User: addr, Receiver: addr, Deadline: one, Signature: sig},
		&ClaimSelectedRewardsRequest{Contract: addr, Asset: addr, Rewards: []types.Address{*addr}, Receiver: addr},
		&ClaimSelectedRewardsOnBehalfRequest{Contract: addr, Asset: addr, Rewards: []types.Address{*addr}, User: addr, Receiver: addr},
		&ClaimSelectedRewardsPermitRequest{Contract: addr, Asset: addr, Rewards: []types.Address{*addr}, User: addr, Receiver: addr, Deadline: one, Signature: sig},
		&ClaimAllRewardsForAssetsRequest{Contract: addr, Assets: []types.Address{*addr}, Receiver: addr},
		&ClaimAllRewardsForAssetsOnBehalfRequest{Contract: addr, Assets: []types.Address{*addr}, User: addr, Receiver: addr},
		&ClaimSelectedRewardsForAssetsRequest{Contract: addr, Assets: []types.Address{*addr}, Rewards: [][]types.Address{{*addr}}, Receiver: addr},
		&ClaimSelectedRewardsForAssetsOnBehalfRequest{Contract: addr, Assets: []types.Address{*addr}, Rewards: [][]types.Address{{*addr}}, User: addr, Receiver: addr},
		&BatchHelperRequest{Contract: addr},
		&InitializePathRequest{Contract: addr, StakeTokens: []types.Address{*addr}},
		&CooldownPermitRequest{Contract: addr, StakeToken: addr, Deadline: one, Signature: sig},
		&ClaimRewardsPermitRequest{Contract: addr, StakeToken: addr, Rewards: []types.Address{*addr}, Deadline: one, Signature: sig, Restake: true},
		&BatchPermitRequest{Contract: addr, Token: addr, Value: one, Deadline: one, Signature: sig},
		&BatchDepositRequest{Contract: addr, StakeToken: addr, EdgeToken: addr, Value: one},
		&BatchRedeemRequest{Contract: addr, StakeToken: addr, EdgeToken: addr, Value: one},
		&MulticallRequest{Contract: addr, Calls: [][]byte{{0x01}}},
		&UmbrellaRequest{Contract: addr},
		&UmbrellaStakeTokenRequest{Contract: addr, StakeToken: addr},
		&ReserveRequest{Contract: addr, Reserve: addr},
		&ReserveSlashingConfigRequest{Contract: addr, Reserve: addr, StakeToken: addr},
	} {
		require.NoError(t, req.Validate())
	}

	require.NoError(t, NewStakerRequest(addr, zero).Validate())
	require.NoError(t, NewSetCooldownOperatorRequest(addr, zero, false).Validate())
	require.NoError(t, NewBatchDepositRequest(addr, addr, addr, new(big.Int).Sub(tooBig, one)).Validate())
	require.EqualError(t, NewClaimSelectedRewardsForAssetsRequest(addr, []types.Address{*addr, *addr}, [][]types.Address{{*addr}}, addr).Validate(), "invalid request: 1 rewards lists for 2 assets")
}

func TestStakerCooldownStatus(t *testing.T) {
	c := NewStakerCooldown(big.NewInt(1e18), big.NewInt(1_800_000_000), big.NewInt(3600))

	for _, tc := range []struct {
		now  int64
		want CooldownStatus
	}{
		{1_799_999_999, CooldownPending},
		{1_800_000_000, CooldownRedeemable},
		{1_800_003_600, CooldownRedeemable},
		{1_800_003_601, CooldownExpired},
	} {
		require.Equal(t, tc.want, c.Status(big.NewInt(tc.now)), tc.now)
	}

	require.Equal(t, CooldownNone, (*StakerCooldown)(nil).Status(big.NewInt(1)))
	require.Equal(t, CooldownNone, NewStakerCooldown(big.NewInt(0), big.NewInt(1_800_000_000), big.NewInt(3600)).Status(big.NewInt(1_800_000_000)))
	require.Equal(t, CooldownNone, NewStakerCooldown(nil, nil, nil).Status(big.NewInt(1)))
	require.Equal(t, CooldownPending, c.Status(nil))
	require.Equal(t, CooldownRedeemable, NewStakerCooldown(big.NewInt(1), nil, nil).Status(big.NewInt(0)))
	require.Equal(t, CooldownExpired, NewStakerCooldown(big.NewInt(1), big.NewInt(5), nil).Status(big.NewInt(6)))

	require.Equal(t, "none", CooldownNone.String())
	require.Equal(t, "pending", CooldownPending.String())
	require.Equal(t, "redeemable", CooldownRedeemable.String())
	require.Equal(t, "expired", CooldownExpired.String())
	require.Equal(t, "CooldownStatus(9)", CooldownStatus(9).String())
}

func TestPermitDigestsMatchCast(t *testing.T) {
	user := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	stk := types.MustNewAddressFromHex("0xfD055B11563b80648091d0F69704dD647714e134")
	caller := types.MustNewAddressFromHex("0x4200000000000000000000000000000000000006")
	controller := types.MustNewAddressFromHex("0x412f8957f9A42FFe47B634AB73f89Ff4E0a29026")
	chainID := big.NewInt(84532)
	nonce := big.NewInt(7)
	deadline := big.NewInt(1800000000)
	stkDomain := eip712.NewDomain("Umbrella Stake Wrapped Ether V1", "1", chainID, stk, nil)

	cooldown, err := NewCooldownWithPermit(user, caller, nonce, deadline).Hash(stkDomain)
	require.NoError(t, err)
	require.Equal(t, "0xdbd9a7927945879a577a78f30f804c785a10032e3806aa347e4f5ee28e0c8005", cooldown.String())
	claimAll, err := NewClaimAllRewardsPermit(stk, user, user, caller, nonce, deadline).Hash(NewRewardsDomain(chainID, controller))
	require.NoError(t, err)
	require.Equal(t, "0x416a2c40fecda3396f089ee73f9f097048c5bf5c6ec17e00c501697b1e32eab2", claimAll.String())
	claimSelected, err := NewClaimSelectedRewardsPermit(stk, []types.Address{*caller, *stk}, user, user, caller, nonce, deadline).Hash(NewRewardsDomain(chainID, controller))
	require.NoError(t, err)
	require.Equal(t, "0x3d5395cf3cd6241761e2d80879abe6dc7f945856ea6802c22f57c184f6c4e052", claimSelected.String())

	mainnet, err := eip712.DomainSeparator(NewRewardsDomain(big.NewInt(1), types.MustNewAddressFromHex("0x4655Ce3D625a63d30bA704087E52B4C31E38188B")))
	require.NoError(t, err)
	require.Equal(t, "0xccb1254f14db27f279e3d4e234a79d463d68b6da3ebcf1f6c62216f573476218", mainnet.String())

	_, err = (*CooldownWithPermit)(nil).Hash(stkDomain)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	_, err = (*ClaimAllRewardsPermit)(nil).Hash(stkDomain)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	_, err = (*ClaimSelectedRewardsPermit)(nil).Hash(stkDomain)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	_, err = NewCooldownWithPermit(user, caller, nonce, deadline).Sign(stkDomain, nil)
	require.ErrorContains(t, err, "umbrella: sign: ")
	_, err = NewClaimAllRewardsPermit(stk, user, user, caller, nonce, deadline).Sign(stkDomain, nil)
	require.ErrorContains(t, err, "umbrella: sign: ")
	_, err = NewClaimSelectedRewardsPermit(stk, nil, user, user, caller, nonce, deadline).Sign(stkDomain, nil)
	require.ErrorContains(t, err, "umbrella: sign: ")
}

func TestPermitSignRecoversSigner(t *testing.T) {
	key, err := types.NewPrivateKeyFromHex("0x4c0883a69102937d6231471b5dbb6204fe5129617082792ae468d01a3f362318")
	require.NoError(t, err)
	owner := core.PubkeyToAddress(key.PublicKey())
	stk := types.MustNewAddressFromHex("0xfD055B11563b80648091d0F69704dD647714e134")
	domain := eip712.NewDomain("Umbrella Stake Wrapped Ether V1", "1", big.NewInt(84532), stk, nil)
	permit := NewCooldownWithPermit(owner, stk, big.NewInt(0), big.NewInt(1800000000))

	sig, err := permit.Sign(domain, key)
	require.NoError(t, err)
	digest, err := permit.Hash(domain)
	require.NoError(t, err)
	ok, err := core.VerifyAddress(digest, sig, owner)
	require.NoError(t, err)
	require.True(t, ok)
}
