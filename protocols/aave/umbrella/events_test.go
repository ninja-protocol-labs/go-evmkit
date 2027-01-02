package umbrella

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestExtractStakeTokenEventsFromBaseSepoliaLogs(t *testing.T) {
	stk := types.MustNewAddressFromHex("0xfD055B11563b80648091d0F69704dD647714e134")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	operator := types.MustNewAddressFromHex("0xeec09a7886a7e8Fb3be6775045177F6a3B09792E")
	cooldownData, err := encoding.Hex.Decode("0x00000000000000000000000000000000000000000000000000071afd498d0000000000000000000000000000000000000000000000000000000000006b38dfe50000000000000000000000000000000000000000000000000000000000000e10")
	require.NoError(t, err)
	flagData, err := encoding.Hex.Decode("0x0000000000000000000000000000000000000000000000000000000000000001")
	require.NoError(t, err)

	logs := []core.Log{
		{Address: stk},
		{Address: stk, Topics: []types.Hash{
			*types.MustNewHashFromHex("0xddc8760931d97309f92a4266c6046f83387e6407bcd727e7dd2130bfc430c419"),
			*types.MustNewHashFromHex("0x000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d52"),
		}, Data: cooldownData},
		{Address: stk, Topics: []types.Hash{
			*types.MustNewHashFromHex("0xa38c17a90fc13db5a035877139d3649d9c7f05910b0a71aedd38e8fc97e8ec0b"),
			*types.MustNewHashFromHex("0x000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d52"),
			*types.MustNewHashFromHex("0x000000000000000000000000eec09a7886a7e8fb3be6775045177f6a3b09792e"),
		}, Data: flagData},
		{Address: stk, Topics: []types.Hash{*types.MustNewHashFromHex("0xddc8760931d97309f92a4266c6046f83387e6407bcd727e7dd2130bfc430c419")}, Data: cooldownData},
	}

	cooldowns, err := ExtractStakerCooldownUpdated(logs)
	require.NoError(t, err)
	require.Equal(t, []StakerCooldownUpdatedEvent{*NewStakerCooldownUpdatedEvent(stk, user, big.NewInt(2_000_000_000_000_000), big.NewInt(1798889445), big.NewInt(3600))}, cooldowns)
	operators, err := ExtractCooldownOperatorSet(logs)
	require.NoError(t, err)
	require.Equal(t, []CooldownOperatorSetEvent{*NewCooldownOperatorSetEvent(stk, user, operator, true)}, operators)

	none, err := ExtractStakerCooldownUpdated(nil)
	require.NoError(t, err)
	require.Empty(t, none)

	_, err = ExtractStakerCooldownUpdated([]core.Log{{Address: stk, Topics: logs[1].Topics, Data: []byte{0x01}}})
	require.ErrorContains(t, err, "umbrella: extractStakerCooldownUpdated: logs[0]: ")
	_, err = ExtractCooldownOperatorSet([]core.Log{{Address: stk, Topics: logs[2].Topics}})
	require.ErrorContains(t, err, "umbrella: extractCooldownOperatorSet: logs[0]: ")
}

func TestExtractRewardsEventsFromLogs(t *testing.T) {
	sepoliaRC := types.MustNewAddressFromHex("0x412f8957f9A42FFe47B634AB73f89Ff4E0a29026")
	sepoliaStk := types.MustNewAddressFromHex("0xfD055B11563b80648091d0F69704dD647714e134")
	sepoliaReward := types.MustNewAddressFromHex("0x9Fd6d1DBAd7c052e0c43f46df36eEc6a68814B63")
	actor := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	claimer := types.MustNewAddressFromHex("0xeec09a7886a7e8Fb3be6775045177F6a3B09792E")
	mainnetRC := types.MustNewAddressFromHex("0x4655Ce3D625a63d30bA704087E52B4C31E38188B")
	mainnetStk := types.MustNewAddressFromHex("0xaAFD07D53A7365D3e9fb6F3a3B09EC19676B73Ce")
	aEthWETH := types.MustNewAddressFromHex("0x4d5F47FA6A74757f35C14fD3a6Ef8E3C9BC514E8")
	holder := types.MustNewAddressFromHex("0xf60E69eD3B8cbd43330E31893E28925c8880B2BF")
	flagData, err := encoding.Hex.Decode("0x0000000000000000000000000000000000000000000000000000000000000001")
	require.NoError(t, err)
	userData, err := encoding.Hex.Decode("0x000000000000000000000000000000000000000000000000001ca05156042a860000000000000000000000000000000000000000000000000000000000000000")
	require.NoError(t, err)
	claimData, err := encoding.Hex.Decode("0x000000000000000000000000f60e69ed3b8cbd43330e31893e28925c8880b2bf0000000000000000000000000000000000000000000000000379e9e900432852")
	require.NoError(t, err)
	indexData, err := encoding.Hex.Decode("0x0000000000000000000000000000000000000000000000000094473d5cff3cb8")
	require.NoError(t, err)

	logs := []core.Log{
		{Address: sepoliaRC, Topics: []types.Hash{
			*types.MustNewHashFromHex("0x4e952ce5ab26190947a162c369473efd9c64cf5b966b1bda4d1dc06b0aaef6ad"),
			*types.MustNewHashFromHex("0x000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d52"),
			*types.MustNewHashFromHex("0x000000000000000000000000eec09a7886a7e8fb3be6775045177f6a3b09792e"),
			*types.MustNewHashFromHex("0x000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d52"),
		}, Data: flagData},
		{Address: sepoliaRC, Topics: []types.Hash{
			*types.MustNewHashFromHex("0x1da43ec52e32b2d37b10bc2ec2411baa93ca806d79c15fc1b5551beb602f46df"),
			*types.MustNewHashFromHex("0x000000000000000000000000fd055b11563b80648091d0f69704dd647714e134"),
			*types.MustNewHashFromHex("0x0000000000000000000000009fd6d1dbad7c052e0c43f46df36eec6a68814b63"),
			*types.MustNewHashFromHex("0x000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d52"),
		}, Data: userData},
		{Address: mainnetRC, Topics: []types.Hash{
			*types.MustNewHashFromHex("0x3c7cf01a909d99baa17e8a20a6b1313defa27faddbf794dd957e2e3945429131"),
			*types.MustNewHashFromHex("0x000000000000000000000000aafd07d53a7365d3e9fb6f3a3b09ec19676b73ce"),
			*types.MustNewHashFromHex("0x0000000000000000000000004d5f47fa6a74757f35c14fd3a6ef8e3c9bc514e8"),
			*types.MustNewHashFromHex("0x000000000000000000000000f60e69ed3b8cbd43330e31893e28925c8880b2bf"),
		}, Data: claimData},
		{Address: mainnetRC, Topics: []types.Hash{
			*types.MustNewHashFromHex("0xb9b4376208ba50d03eb0e1384be3c0148d978849d88a6e6981311141430fee38"),
			*types.MustNewHashFromHex("0x000000000000000000000000aafd07d53a7365d3e9fb6f3a3b09ec19676b73ce"),
			*types.MustNewHashFromHex("0x0000000000000000000000004d5f47fa6a74757f35c14fd3a6ef8e3c9bc514e8"),
		}, Data: indexData},
	}

	claimers, err := ExtractClaimerSet(logs)
	require.NoError(t, err)
	require.Equal(t, []ClaimerSetEvent{*NewClaimerSetEvent(sepoliaRC, actor, claimer, actor, true)}, claimers)
	updates, err := ExtractUserDataUpdated(logs)
	require.NoError(t, err)
	require.Len(t, updates, 1)
	require.True(t, updates[0].Contract.Equal(sepoliaRC))
	require.True(t, updates[0].Asset.Equal(sepoliaStk))
	require.True(t, updates[0].Reward.Equal(sepoliaReward))
	require.True(t, updates[0].User.Equal(actor))
	require.Zero(t, updates[0].NewIndex.Cmp(big.NewInt(8057570543807110)))
	require.Zero(t, updates[0].AccruedFromLastUpdate.Sign())
	claimed, err := ExtractRewardClaimed(logs)
	require.NoError(t, err)
	require.Equal(t, []RewardClaimedEvent{*NewRewardClaimedEvent(mainnetRC, mainnetStk, aEthWETH, holder, holder, big.NewInt(250488441236826194))}, claimed)
	indexes, err := ExtractRewardIndexUpdated(logs)
	require.NoError(t, err)
	require.Equal(t, []RewardIndexUpdatedEvent{*NewRewardIndexUpdatedEvent(mainnetRC, mainnetStk, aEthWETH, big.NewInt(41736625431985336))}, indexes)

	_, err = ExtractClaimerSet([]core.Log{{Address: sepoliaRC, Topics: logs[0].Topics, Data: []byte{0x01}}})
	require.ErrorContains(t, err, "umbrella: extractClaimerSet: logs[0]: ")
	_, err = ExtractUserDataUpdated([]core.Log{{Address: sepoliaRC, Topics: logs[1].Topics, Data: flagData}})
	require.ErrorContains(t, err, "umbrella: extractUserDataUpdated: logs[0]: ")
	_, err = ExtractRewardClaimed([]core.Log{{Address: mainnetRC, Topics: logs[2].Topics, Data: indexData}})
	require.ErrorContains(t, err, "umbrella: extractRewardClaimed: logs[0]: ")
	_, err = ExtractRewardIndexUpdated([]core.Log{{Address: mainnetRC, Topics: logs[3].Topics}})
	require.ErrorContains(t, err, "umbrella: extractRewardIndexUpdated: logs[0]: ")
}

func TestExtractSlashedAndAssetPathInitialized(t *testing.T) {
	stk := types.MustNewAddressFromHex("0xfD055B11563b80648091d0F69704dD647714e134")
	helper := types.MustNewAddressFromHex("0xcDfb3f2d924b02A78a51F43BC34610dC62ADCEC3")
	dest := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	amount, err := abi.Pack(abi.NewTypes(abi.Uint256), big.NewInt(5e17))
	require.NoError(t, err)

	logs := []core.Log{
		{Address: stk, Topics: []types.Hash{
			*types.MustNewHashFromHex("0x4ed05e9673c26d2ed44f7ef6a7f2942df0ee3b5e1e17db4b99f9dcd261a339cd"),
			*types.NewHashFromBytes(dest.Bytes()),
		}, Data: amount},
		{Address: helper, Topics: []types.Hash{
			*types.MustNewHashFromHex("0xa51d0c2ac6e3d6ddd29a3a38436525dd8e7a10da347d2d4a9f2148d9e3bfbe1c"),
			*types.NewHashFromBytes(stk.Bytes()),
		}},
	}

	slashed, err := ExtractSlashed(logs)
	require.NoError(t, err)
	require.Equal(t, []SlashedEvent{*NewSlashedEvent(stk, dest, big.NewInt(5e17))}, slashed)
	paths, err := ExtractAssetPathInitialized(logs)
	require.NoError(t, err)
	require.Equal(t, []AssetPathInitializedEvent{*NewAssetPathInitializedEvent(helper, stk)}, paths)

	_, err = ExtractSlashed([]core.Log{{Address: stk, Topics: logs[0].Topics}})
	require.ErrorContains(t, err, "umbrella: extractSlashed: logs[0]: ")
}
