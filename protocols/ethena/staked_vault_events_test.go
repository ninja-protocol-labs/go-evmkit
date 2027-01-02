package ethena

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestExtractRewardsReceived(t *testing.T) {
	susde := types.MustNewAddressFromHex("0x9D39A5DE30e57443BfF2A8307A4256c8797A3497")
	topic0 := types.MustNewHashFromHex("0xbb28dd7cd6be6f61828ea9158a04c5182c716a946a6d2f31f4864edb87471aa6")
	amount := new(big.Int).Mul(big.NewInt(800), big.NewInt(1e18))
	data, err := abi.Pack(abi.NewTypes(abi.Uint256), amount)
	require.NoError(t, err)

	logs := []core.Log{
		{Address: susde},
		{Address: susde, Topics: []types.Hash{*topic0}, Data: data},
		{Address: susde, Topics: []types.Hash{*topic0, {}}, Data: data},
		{Address: susde, Topics: []types.Hash{*types.MustNewHashFromHex("0x180eacdf7dbaeecaa983d93173b4285db2f2c0de0044697e1f932bbbb73dcaa6")}, Data: data},
	}

	events, err := ExtractRewardsReceived(logs)
	require.NoError(t, err)
	require.Len(t, events, 1)
	require.Equal(t, *NewRewardsReceivedEvent(susde, amount), events[0])

	none, err := ExtractRewardsReceived(nil)
	require.NoError(t, err)
	require.Empty(t, none)

	_, err = ExtractRewardsReceived([]core.Log{{Address: susde, Topics: []types.Hash{*topic0}, Data: []byte{0x01}}})
	require.ErrorContains(t, err, "ethena: extractRewardsReceived: logs[0]: ")
}

func TestExtractCooldownDurationUpdated(t *testing.T) {
	susde := types.MustNewAddressFromHex("0x9D39A5DE30e57443BfF2A8307A4256c8797A3497")
	topic0 := types.MustNewHashFromHex("0x180eacdf7dbaeecaa983d93173b4285db2f2c0de0044697e1f932bbbb73dcaa6")
	data, err := abi.Pack(abi.NewTypes(abi.Uint24, abi.Uint24), big.NewInt(86400), big.NewInt(604800))
	require.NoError(t, err)

	logs := []core.Log{
		{Address: susde, Topics: []types.Hash{*topic0}, Data: data},
		{Address: susde, Topics: []types.Hash{*types.MustNewHashFromHex("0xbb28dd7cd6be6f61828ea9158a04c5182c716a946a6d2f31f4864edb87471aa6")}, Data: data},
	}

	events, err := ExtractCooldownDurationUpdated(logs)
	require.NoError(t, err)
	require.Len(t, events, 1)
	require.Equal(t, *NewCooldownDurationUpdatedEvent(susde, big.NewInt(86400), big.NewInt(604800)), events[0])

	overflow := make([]byte, 64)
	overflow[28] = 1
	_, err = ExtractCooldownDurationUpdated([]core.Log{{Address: susde, Topics: []types.Hash{*topic0}, Data: overflow}})
	require.ErrorContains(t, err, "ethena: extractCooldownDurationUpdated: logs[0]: ")
}
