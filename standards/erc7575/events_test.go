package erc7575

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestExtractVaultUpdates(t *testing.T) {
	data, err := encoding.Hex.Decode("0x0000000000000000000000003333333333333333333333333333333333333333")
	require.NoError(t, err)
	logs := []core.Log{{
		Address: types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111"),
		Topics: []types.Hash{
			*types.MustNewHashFromHex("0xd8c6b8f6ca4977137bd0c05f8e49099e0bbbefe5ed3010bf828a76dbab958313"),
			*types.MustNewHashFromHex("0x0000000000000000000000002222222222222222222222222222222222222222"),
		},
		Data: data,
	}}

	updates, err := ExtractVaultUpdates(logs)
	require.NoError(t, err)
	require.Len(t, updates, 1)
	require.True(t, updates[0].Contract.Equal(types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")))
	require.True(t, updates[0].Asset.Equal(types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")))
	require.True(t, updates[0].Vault.Equal(types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")))
}

func TestExtractVaultUpdatesSkipsUnrelatedAndMisshapenLogs(t *testing.T) {
	data, err := encoding.Hex.Decode("0x0000000000000000000000003333333333333333333333333333333333333333")
	require.NoError(t, err)
	topic0 := types.MustNewHashFromHex("0xd8c6b8f6ca4977137bd0c05f8e49099e0bbbefe5ed3010bf828a76dbab958313")
	asset := types.MustNewHashFromHex("0x0000000000000000000000002222222222222222222222222222222222222222")

	updates, err := ExtractVaultUpdates([]core.Log{
		{Topics: nil},
		{Topics: []types.Hash{{}}},
		{Topics: []types.Hash{*types.MustNewHashFromHex("0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef"), *asset}, Data: data},
		{Topics: []types.Hash{*topic0}, Data: data},
		{Topics: []types.Hash{*topic0, *asset, *asset}, Data: data},
	})
	require.NoError(t, err)
	require.Empty(t, updates)
}

func TestExtractVaultUpdatesRejectsMalformedData(t *testing.T) {
	updates, err := ExtractVaultUpdates([]core.Log{{
		Topics: []types.Hash{
			*types.MustNewHashFromHex("0xd8c6b8f6ca4977137bd0c05f8e49099e0bbbefe5ed3010bf828a76dbab958313"),
			*types.MustNewHashFromHex("0x0000000000000000000000002222222222222222222222222222222222222222"),
		},
		Data: []byte{0x01},
	}})
	require.ErrorContains(t, err, "erc7575: extractVaultUpdates: logs[0]: ")
	require.Nil(t, updates)
}
