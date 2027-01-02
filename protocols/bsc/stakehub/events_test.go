package stakehub

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestExtractDelegationEvents(t *testing.T) {
	hub := types.MustNewAddressFromHex("0x0000000000000000000000000000000000002002")
	a := types.MustNewAddressFromHex("0x773760b0708a5Cc369c346993a0c225D8e4043B1")
	b := types.MustNewAddressFromHex("0x696606f04f7597F444265657C8c13039Fd759b14")
	delegator := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	aTopic := *types.MustNewHashFromHex("0x000000000000000000000000773760b0708a5cc369c346993a0c225d8e4043b1")
	bTopic := *types.MustNewHashFromHex("0x000000000000000000000000696606f04f7597f444265657c8c13039fd759b14")
	dTopic := *types.MustNewHashFromHex("0x000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d52")
	two, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint256), big.NewInt(990), big.NewInt(1_000))
	require.NoError(t, err)
	three, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint256, abi.Uint256), big.NewInt(500), big.NewInt(480), big.NewInt(499))
	require.NoError(t, err)
	one, err := abi.Pack(abi.NewTypes(abi.Uint256), big.NewInt(1_000))
	require.NoError(t, err)

	logs := []core.Log{
		{Address: hub},
		{Address: hub, Topics: []types.Hash{*types.MustNewHashFromHex("0x24d7bda8602b916d64417f0dbfe2e2e88ec9b1157bd9f596dfdb91ba26624e04"), aTopic, dTopic}, Data: two},
		{Address: hub, Topics: []types.Hash{*types.MustNewHashFromHex("0x3aace7340547de7b9156593a7652dc07ee900cea3fd8f82cb6c9d38b40829802"), aTopic, dTopic}, Data: two},
		{Address: hub, Topics: []types.Hash{*types.MustNewHashFromHex("0xfdac6e81913996d95abcc289e90f2d8bd235487ce6fe6f821e7d21002a1915b4"), aTopic, bTopic, dTopic}, Data: three},
		{Address: hub, Topics: []types.Hash{*types.MustNewHashFromHex("0xf7a40077ff7a04c7e61f6f26fb13774259ddf1b6bce9ecf26a8276cdd3992683"), aTopic, dTopic}, Data: one},
		{Address: hub, Topics: []types.Hash{*types.MustNewHashFromHex("0x24d7bda8602b916d64417f0dbfe2e2e88ec9b1157bd9f596dfdb91ba26624e04"), aTopic}, Data: two},
	}

	delegated, err := ExtractDelegated(logs)
	require.NoError(t, err)
	require.Equal(t, []DelegatedEvent{*NewDelegatedEvent(hub, a, delegator, big.NewInt(990), big.NewInt(1_000))}, delegated)
	undelegated, err := ExtractUndelegated(logs)
	require.NoError(t, err)
	require.Equal(t, []UndelegatedEvent{*NewUndelegatedEvent(hub, a, delegator, big.NewInt(990), big.NewInt(1_000))}, undelegated)
	redelegated, err := ExtractRedelegated(logs)
	require.NoError(t, err)
	require.Equal(t, []RedelegatedEvent{*NewRedelegatedEvent(hub, a, b, delegator, big.NewInt(500), big.NewInt(480), big.NewInt(499))}, redelegated)
	claimed, err := ExtractClaimed(logs)
	require.NoError(t, err)
	require.Equal(t, []ClaimedEvent{*NewClaimedEvent(hub, a, delegator, big.NewInt(1_000))}, claimed)

	_, err = ExtractDelegated([]core.Log{{Address: hub, Topics: logs[1].Topics, Data: []byte{0x01}}})
	require.ErrorContains(t, err, "stakehub: extractDelegated: logs[0]: ")
	_, err = ExtractClaimed([]core.Log{{Address: hub, Topics: logs[4].Topics}})
	require.ErrorContains(t, err, "stakehub: extractClaimed: logs[0]: ")
}

func TestExtractValidatorAndRewardEvents(t *testing.T) {
	hub := types.MustNewAddressFromHex("0x0000000000000000000000000000000000002002")
	credit := types.MustNewAddressFromHex("0x4AFc633E7B6bEB8e552ccddbE06Cca3754991E9A")
	a := types.MustNewAddressFromHex("0x773760b0708a5Cc369c346993a0c225D8e4043B1")
	aTopic := *types.MustNewHashFromHex("0x000000000000000000000000773760b0708a5cc369c346993a0c225d8e4043b1")
	reward, err := abi.Pack(abi.NewTypes(abi.Uint256), big.NewInt(77))
	require.NoError(t, err)
	slashed, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint256, abi.Uint8), big.NewInt(1800000000), big.NewInt(10), uint8(1))
	require.NoError(t, err)
	received, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint256), big.NewInt(70), big.NewInt(7))
	require.NoError(t, err)

	logs := []core.Log{
		{Address: hub, Topics: []types.Hash{*types.MustNewHashFromHex("0xe34918ff1c7084970068b53fd71ad6d8b04e9f15d3886cbf006443e6cdc52ea6"), aTopic}, Data: reward},
		{Address: hub, Topics: []types.Hash{*types.MustNewHashFromHex("0x6e9a2ee7aee95665e3a774a212eb11441b217e3e4656ab9563793094689aabb2"), aTopic}, Data: slashed},
		{Address: hub, Topics: []types.Hash{*types.MustNewHashFromHex("0x4905ac32602da3fb8b4b7b00c285e5fc4c6c2308cc908b4a1e4e9625a29c90a3"), aTopic}},
		{Address: hub, Topics: []types.Hash{*types.MustNewHashFromHex("0x9390b453426557da5ebdc31f19a37753ca04addf656d32f35232211bb2af3f19"), aTopic}},
		{Address: credit, Topics: []types.Hash{*types.MustNewHashFromHex("0xfb0e1482d62102ab9594f69d4c6d693749e3e2bf1c21af272f5456b2d5a4f6b5")}, Data: received},
	}

	distributed, err := ExtractRewardDistributed(logs)
	require.NoError(t, err)
	require.Equal(t, []RewardDistributedEvent{*NewRewardDistributedEvent(hub, a, big.NewInt(77))}, distributed)
	slashes, err := ExtractValidatorSlashed(logs)
	require.NoError(t, err)
	require.Equal(t, []ValidatorSlashedEvent{*NewValidatorSlashedEvent(hub, a, big.NewInt(1800000000), big.NewInt(10), 1)}, slashes)
	jailed, err := ExtractValidatorJailed(logs)
	require.NoError(t, err)
	require.Equal(t, []ValidatorJailedEvent{*NewValidatorJailedEvent(hub, a)}, jailed)
	unjailed, err := ExtractValidatorUnjailed(logs)
	require.NoError(t, err)
	require.Equal(t, []ValidatorUnjailedEvent{*NewValidatorUnjailedEvent(hub, a)}, unjailed)
	rewards, err := ExtractRewardReceived(logs)
	require.NoError(t, err)
	require.Equal(t, []RewardReceivedEvent{*NewRewardReceivedEvent(credit, big.NewInt(70), big.NewInt(7))}, rewards)

	_, err = ExtractValidatorSlashed([]core.Log{{Address: hub, Topics: logs[1].Topics, Data: reward}})
	require.ErrorContains(t, err, "stakehub: extractValidatorSlashed: logs[0]: ")
}
