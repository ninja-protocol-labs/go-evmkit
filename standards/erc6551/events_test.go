package erc6551

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestExtractSepoliaAccountCreated(t *testing.T) {
	data, err := encoding.Hex.Decode("0x00000000000000000000000004acc82eb50e4687149f3a275dffa1bf9dea15a0302e01fb62bab37a7e416d084c420d02da6c113a588a285789f7873adb1c1c250000000000000000000000000000000000000000000000000000000000aa36a7")
	require.NoError(t, err)
	logs := []core.Log{{Address: RegistryAddress(), Topics: []types.Hash{
		*types.MustNewHashFromHex("0x79f19b3655ee38b1ce526556b7731a20c8f218fbda4a3990b6cc4172fdf88722"),
		*types.MustNewHashFromHex("0x000000000000000000000000519a1ddd1054505ae7023545e0c8188cd28a7f24"),
		*types.MustNewHashFromHex("0x00000000000000000000000011a3e61b41191b928271c69a5d837adbc53cd5a8"),
		*types.MustNewHashFromHex("0x0000000000000000000000000000000000000000000000000000000000001997"),
	}, Data: data}}

	events, err := ExtractAccountsCreated(logs)
	require.NoError(t, err)
	require.Len(t, events, 1)
	require.True(t, events[0].Contract.Equal(RegistryAddress()))
	require.True(t, events[0].Account.Equal(types.MustNewAddressFromHex("0x04ACC82eB50E4687149f3a275DFfa1BF9deA15a0")))
	require.True(t, events[0].Binding.Implementation.Equal(types.MustNewAddressFromHex("0x519A1ddD1054505ae7023545E0C8188cd28A7f24")))
	require.Equal(t, "0x302e01fb62bab37a7e416d084c420d02da6c113a588a285789f7873adb1c1c25", encoding.Hex.EncodePrefixed(events[0].Binding.Salt[:]))
	require.Zero(t, events[0].Binding.ChainID.Cmp(big.NewInt(11155111)))
	require.True(t, events[0].Binding.TokenContract.Equal(types.MustNewAddressFromHex("0x11A3E61B41191b928271C69a5d837aDBC53Cd5A8")))
	require.Zero(t, events[0].Binding.TokenID.Cmp(big.NewInt(6551)))

	a, err := events[0].Binding.Address(RegistryAddress())
	require.NoError(t, err)
	require.True(t, a.Equal(events[0].Account))
}

func TestExtractSkipsOrRejectsMalformedLogs(t *testing.T) {
	topic := types.MustNewHashFromHex("0x79f19b3655ee38b1ce526556b7731a20c8f218fbda4a3990b6cc4172fdf88722")
	word := types.MustNewHashFromHex("0x0000000000000000000000000000000000000000000000000000000000000001")
	dirty := types.MustNewHashFromHex("0xff00000000000000000000000000000000000000000000000000000000000001")

	events, err := ExtractAccountsCreated([]core.Log{{Address: RegistryAddress()}, {Address: RegistryAddress(), Topics: []types.Hash{{}}}, {Address: RegistryAddress(), Topics: []types.Hash{*topic, *word, *word}, Data: make([]byte, 96)}, {Address: RegistryAddress(), Topics: []types.Hash{*word, *word, *word, *word}, Data: make([]byte, 96)}})
	require.NoError(t, err)
	require.Empty(t, events)

	_, err = ExtractAccountsCreated([]core.Log{{Address: RegistryAddress(), Topics: []types.Hash{*topic, *word, *word, *word}, Data: make([]byte, 95)}})
	require.ErrorContains(t, err, "erc6551: extractAccountsCreated: logs[0]")
	_, err = ExtractAccountsCreated([]core.Log{{Address: RegistryAddress(), Topics: []types.Hash{*topic, *dirty, *word, *word}, Data: make([]byte, 96)}})
	require.ErrorContains(t, err, "erc6551: extractAccountsCreated: logs[0]")
}
