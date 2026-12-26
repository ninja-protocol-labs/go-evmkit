package v4

import (
	"math/big"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestExtractUpdateConfigPermissions(t *testing.T) {
	config := types.MustNewAddressFromHex("0x51305839CE822a7b4b12AA7D86eA7005052d575c")
	spoke := types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")
	delegator := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	delegatee := types.MustNewAddressFromHex("0xe68ab4F90Fe026B9873F5F276eD2d7efBbbE42Be")
	topic0, ok := updateConfigPermissionsEvent.Topic0()
	require.True(t, ok)
	data, err := abi.Pack(abi.NewTypes(abi.Uint8, abi.Uint8), uint8(1), uint8(7))
	require.NoError(t, err)

	logs := []core.Log{
		{Address: config, Topics: []types.Hash{*types.NewHashFromBytes([]byte(strings.Repeat("\x11", 32)))}, Data: data},
		{
			Address: config,
			Topics: []types.Hash{
				*types.NewHashFromBytes(topic0[:]),
				*types.NewHashFromBytes(spoke.Bytes()),
				*types.NewHashFromBytes(delegator.Bytes()),
				*types.NewHashFromBytes(delegatee.Bytes()),
			},
			Data: data,
		},
		{Address: config, Topics: []types.Hash{*types.NewHashFromBytes(topic0[:])}, Data: data},
		{Address: config},
	}

	got, err := ExtractUpdateConfigPermissions(logs)
	require.NoError(t, err)
	require.Len(t, got, 1)
	require.True(t, got[0].Contract.Equal(config))
	require.True(t, got[0].Spoke.Equal(spoke))
	require.True(t, got[0].Delegator.Equal(delegator))
	require.True(t, got[0].Delegatee.Equal(delegatee))
	require.True(t, NewConfigPermissions(true, false, false).Equal(got[0].OldPermissions))
	require.True(t, NewConfigPermissions(true, true, true).Equal(got[0].NewPermissions))

	high, err := abi.Pack(abi.NewTypes(abi.Uint8, abi.Uint8), uint8(0), uint8(8))
	require.NoError(t, err)
	logs[1].Data = high
	_, err = ExtractUpdateConfigPermissions(logs)
	require.EqualError(t, err, "aavev4: extractUpdateConfigPermissions: logs[1]: newPermissions 8 has bits above the three permission flags")
	logs[1].Data = data[:63]
	_, err = ExtractUpdateConfigPermissions(logs)
	require.ErrorContains(t, err, "aavev4: extractUpdateConfigPermissions: logs[1]: ")
}

func TestExtractConfigOnBehalfOf(t *testing.T) {
	config := types.MustNewAddressFromHex("0x51305839CE822a7b4b12AA7D86eA7005052d575c")
	spoke := types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")
	caller := types.MustNewAddressFromHex("0xe68ab4F90Fe026B9873F5F276eD2d7efBbbE42Be")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	collateralTopic, ok := setUsingAsCollateralOnBehalfOfEvent.Topic0()
	require.True(t, ok)
	riskTopic, ok := updateUserRiskPremiumOnBehalfOfEvent.Topic0()
	require.True(t, ok)
	dynamicTopic, ok := updateUserDynamicConfigOnBehalfOfEvent.Topic0()
	require.True(t, ok)
	data, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Bool), big.NewInt(3), true)
	require.NoError(t, err)

	indexed := []types.Hash{*types.NewHashFromBytes(spoke.Bytes()), *types.NewHashFromBytes(caller.Bytes()), *types.NewHashFromBytes(user.Bytes())}
	logs := []core.Log{
		{Address: config, Topics: append([]types.Hash{*types.NewHashFromBytes(collateralTopic[:])}, indexed...), Data: data},
		{Address: config, Topics: append([]types.Hash{*types.NewHashFromBytes(riskTopic[:])}, indexed...)},
		{Address: config, Topics: append([]types.Hash{*types.NewHashFromBytes(dynamicTopic[:])}, indexed...)},
		{Address: config, Topics: []types.Hash{*types.NewHashFromBytes(riskTopic[:])}},
	}

	collaterals, err := ExtractSetUsingAsCollateralsOnBehalfOf(logs)
	require.NoError(t, err)
	require.Len(t, collaterals, 1)
	require.True(t, collaterals[0].Contract.Equal(config))
	require.True(t, collaterals[0].Spoke.Equal(spoke))
	require.True(t, collaterals[0].Caller.Equal(caller))
	require.True(t, collaterals[0].OnBehalfOf.Equal(user))
	require.Equal(t, "3", collaterals[0].ReserveID.String())
	require.True(t, collaterals[0].UsingAsCollateral)

	risks, err := ExtractUpdateUserRiskPremiumsOnBehalfOf(logs)
	require.NoError(t, err)
	require.Len(t, risks, 1)
	require.True(t, risks[0].Spoke.Equal(spoke))
	require.True(t, risks[0].Caller.Equal(caller))
	require.True(t, risks[0].OnBehalfOf.Equal(user))

	dynamics, err := ExtractUpdateUserDynamicConfigsOnBehalfOf(logs)
	require.NoError(t, err)
	require.Len(t, dynamics, 1)
	require.True(t, dynamics[0].Contract.Equal(config))
	require.True(t, dynamics[0].OnBehalfOf.Equal(user))

	logs[0].Data = data[:63]
	_, err = ExtractSetUsingAsCollateralsOnBehalfOf(logs)
	require.ErrorContains(t, err, "aavev4: extractSetUsingAsCollateralsOnBehalfOf: logs[0]: ")
}
