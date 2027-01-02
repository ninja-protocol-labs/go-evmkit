package staking

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestExtractStakingEvents(t *testing.T) {
	staking := types.MustNewAddressFromHex("0x0000000000000000000000000000000000001000")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	validatorTopic := *types.MustNewHashFromHex("0x0000000000000000000000000000000000000000000000000000000000000009")
	userTopic := *types.MustNewHashFromHex("0x000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d52")
	amountEpoch, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint64), big.NewInt(1_000), uint64(2725))
	require.NoError(t, err)
	idAmountEpoch, err := abi.Pack(abi.NewTypes(abi.Uint8, abi.Uint256, abi.Uint64), uint8(2), big.NewInt(1_000), uint64(2726))
	require.NoError(t, err)
	commission, err := abi.Pack(abi.NewTypes(abi.Uint256), big.NewInt(50_000_000_000_000_000))
	require.NoError(t, err)
	flags, err := abi.Pack(abi.NewTypes(abi.Uint64), uint64(1))
	require.NoError(t, err)
	twoCommissions, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint256), big.NewInt(1), big.NewInt(2))
	require.NoError(t, err)
	epochs, err := abi.Pack(abi.NewTypes(abi.Uint64, abi.Uint64), uint64(2724), uint64(2725))
	require.NoError(t, err)

	logs := []core.Log{
		{Address: staking},
		{Address: staking, Topics: []types.Hash{*types.MustNewHashFromHex("0xe4d4df1e1827dd28252fd5c3cd7ebccd3da6e0aa31f74c828f3c8542af49d840"), validatorTopic, userTopic}, Data: amountEpoch},
		{Address: staking, Topics: []types.Hash{*types.MustNewHashFromHex("0x3e53c8b91747e1b72a44894db10f2a45fa632b161fdcdd3a17bd6be5482bac62"), validatorTopic, userTopic}, Data: idAmountEpoch},
		{Address: staking, Topics: []types.Hash{*types.MustNewHashFromHex("0x63030e4238e1146c63f38f4ac81b2b23c8be28882e68b03f0887e50d0e9bb18f"), validatorTopic, userTopic}, Data: idAmountEpoch},
		{Address: staking, Topics: []types.Hash{*types.MustNewHashFromHex("0xcb607e6b63c89c95f6ae24ece9fe0e38a7971aa5ed956254f1df47490921727b"), validatorTopic, userTopic}, Data: amountEpoch},
		{Address: staking, Topics: []types.Hash{*types.MustNewHashFromHex("0x3a420a01486b6b28d6ae89c51f5c3bde3e0e74eecbb646a0c481ccba3aae3754"), validatorTopic, userTopic}, Data: amountEpoch},
		{Address: staking, Topics: []types.Hash{*types.MustNewHashFromHex("0x6f8045cd38e512b8f12f6f02947c632e5f25af03aad132890ecf50015d97c1b2"), validatorTopic, userTopic}, Data: commission},
		{Address: staking, Topics: []types.Hash{*types.MustNewHashFromHex("0xc95966754e882e03faffaf164883d98986dda088d09471a35f9e55363daf0c53"), validatorTopic}, Data: flags},
		{Address: staking, Topics: []types.Hash{*types.MustNewHashFromHex("0xd1698d3454c5b5384b70aaae33f1704af7c7e055f0c75503ba3146dc28995920"), validatorTopic}, Data: twoCommissions},
		{Address: staking, Topics: []types.Hash{*types.MustNewHashFromHex("0x4fae4dbe0ed659e8ce6637e3c273cd8e4d3bf029b9379a9e8b3f3f27dbef809b")}, Data: epochs},
		{Address: staking, Topics: []types.Hash{*types.MustNewHashFromHex("0xe4d4df1e1827dd28252fd5c3cd7ebccd3da6e0aa31f74c828f3c8542af49d840"), validatorTopic}, Data: amountEpoch},
	}

	delegates, err := ExtractDelegate(logs)
	require.NoError(t, err)
	require.Equal(t, []DelegateEvent{*NewDelegateEvent(staking, 9, user, big.NewInt(1_000), 2725)}, delegates)
	undelegates, err := ExtractUndelegate(logs)
	require.NoError(t, err)
	require.Equal(t, []UndelegateEvent{*NewUndelegateEvent(staking, 9, user, 2, big.NewInt(1_000), 2726)}, undelegates)
	withdraws, err := ExtractWithdraw(logs)
	require.NoError(t, err)
	require.Equal(t, []WithdrawEvent{*NewWithdrawEvent(staking, 9, user, 2, big.NewInt(1_000), 2726)}, withdraws)
	claims, err := ExtractClaimRewards(logs)
	require.NoError(t, err)
	require.Equal(t, []ClaimRewardsEvent{*NewClaimRewardsEvent(staking, 9, user, big.NewInt(1_000), 2725)}, claims)
	rewarded, err := ExtractValidatorRewarded(logs)
	require.NoError(t, err)
	require.Equal(t, []ValidatorRewardedEvent{*NewValidatorRewardedEvent(staking, 9, user, big.NewInt(1_000), 2725)}, rewarded)
	created, err := ExtractValidatorCreated(logs)
	require.NoError(t, err)
	require.Equal(t, []ValidatorCreatedEvent{*NewValidatorCreatedEvent(staking, 9, user, big.NewInt(50_000_000_000_000_000))}, created)
	status, err := ExtractValidatorStatusChanged(logs)
	require.NoError(t, err)
	require.Equal(t, []ValidatorStatusChangedEvent{*NewValidatorStatusChangedEvent(staking, 9, 1)}, status)
	changed, err := ExtractCommissionChanged(logs)
	require.NoError(t, err)
	require.Equal(t, []CommissionChangedEvent{*NewCommissionChangedEvent(staking, 9, big.NewInt(1), big.NewInt(2))}, changed)
	epochChanges, err := ExtractEpochChanged(logs)
	require.NoError(t, err)
	require.Equal(t, []EpochChangedEvent{*NewEpochChangedEvent(staking, 2724, 2725)}, epochChanges)

	_, err = ExtractDelegate([]core.Log{{Address: staking, Topics: logs[1].Topics, Data: []byte{0x01}}})
	require.ErrorContains(t, err, "staking: extractDelegate: logs[0]: ")
	_, err = ExtractUndelegate([]core.Log{{Address: staking, Topics: logs[2].Topics, Data: amountEpoch}})
	require.ErrorContains(t, err, "staking: extractUndelegate: logs[0]: ")
}
