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

func TestExtractSuppliesOnBehalfOf(t *testing.T) {
	giver := types.MustNewAddressFromHex("0x17A54b8d6D9C68e7fa1C7112AC998EA1BA51d11e")
	spoke := types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")
	caller := types.MustNewAddressFromHex("0xe68ab4F90Fe026B9873F5F276eD2d7efBbbE42Be")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	topic0, ok := supplyOnBehalfOfEvent.Topic0()
	require.True(t, ok)
	data, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint256, abi.Uint256), big.NewInt(7), big.NewInt(999), big.NewInt(1_000))
	require.NoError(t, err)

	logs := []core.Log{
		{Address: giver, Topics: []types.Hash{*types.NewHashFromBytes([]byte(strings.Repeat("\x11", 32)))}, Data: data},
		{
			Address: giver,
			Topics: []types.Hash{
				*types.NewHashFromBytes(topic0[:]),
				*types.NewHashFromBytes(spoke.Bytes()),
				*types.NewHashFromBytes(caller.Bytes()),
				*types.NewHashFromBytes(user.Bytes()),
			},
			Data: data,
		},
		{Address: giver, Topics: []types.Hash{*types.NewHashFromBytes(topic0[:]), *types.NewHashFromBytes(user.Bytes())}, Data: data},
		{Address: giver},
	}

	got, err := ExtractSuppliesOnBehalfOf(logs)
	require.NoError(t, err)
	require.Len(t, got, 1)
	require.True(t, got[0].Contract.Equal(giver))
	require.True(t, got[0].Spoke.Equal(spoke))
	require.True(t, got[0].Caller.Equal(caller))
	require.True(t, got[0].OnBehalfOf.Equal(user))
	require.Equal(t, "7", got[0].ReserveID.String())
	require.Equal(t, "999", got[0].SuppliedShares.String())
	require.Equal(t, "1000", got[0].SuppliedAmount.String())

	logs[1].Data = data[:95]
	_, err = ExtractSuppliesOnBehalfOf(logs)
	require.ErrorContains(t, err, "aavev4: extractSuppliesOnBehalfOf: logs[1]: ")
}

func TestExtractRepaysOnBehalfOf(t *testing.T) {
	giver := types.MustNewAddressFromHex("0x17A54b8d6D9C68e7fa1C7112AC998EA1BA51d11e")
	spoke := types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")
	caller := types.MustNewAddressFromHex("0xe68ab4F90Fe026B9873F5F276eD2d7efBbbE42Be")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	topic0, ok := repayOnBehalfOfEvent.Topic0()
	require.True(t, ok)
	data, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint256, abi.Uint256), big.NewInt(2), big.NewInt(950), big.NewInt(1_001))
	require.NoError(t, err)

	logs := []core.Log{
		{
			Address: giver,
			Topics: []types.Hash{
				*types.NewHashFromBytes(topic0[:]),
				*types.NewHashFromBytes(spoke.Bytes()),
				*types.NewHashFromBytes(caller.Bytes()),
				*types.NewHashFromBytes(user.Bytes()),
			},
			Data: data,
		},
		{Address: giver, Topics: []types.Hash{*types.NewHashFromBytes([]byte(strings.Repeat("\x22", 32)))}, Data: data},
	}

	got, err := ExtractRepaysOnBehalfOf(logs)
	require.NoError(t, err)
	require.Len(t, got, 1)
	require.True(t, got[0].Contract.Equal(giver))
	require.True(t, got[0].Spoke.Equal(spoke))
	require.True(t, got[0].Caller.Equal(caller))
	require.True(t, got[0].OnBehalfOf.Equal(user))
	require.Equal(t, "2", got[0].ReserveID.String())
	require.Equal(t, "950", got[0].RepaidShares.String())
	require.Equal(t, "1001", got[0].RepaidAmount.String())

	supplies, err := ExtractSuppliesOnBehalfOf(logs)
	require.NoError(t, err)
	require.Empty(t, supplies)

	logs[0].Data = nil
	_, err = ExtractRepaysOnBehalfOf(logs)
	require.ErrorContains(t, err, "aavev4: extractRepaysOnBehalfOf: logs[0]: ")
}
