package ccip

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestExtractMessageExecutions(t *testing.T) {
	router := types.MustNewAddressFromHex("0xD3b06cEbF099CE7DA4AcCf578aaebFDBd6e88a93")
	offRamp := types.MustNewAddressFromHex("0xa137536A3BFd81aD6f090981268b8C2818451d41")
	id := types.MustNewHashFromHex("0x6bcaeeed69846ce4df17f60a10f72e950696d630902d5499fabc8e58caaa808e")
	topic0, ok := routerMessageExecutedEvt.Topic0()
	require.True(t, ok)
	require.Equal(t, "0x9b877de93ea9895756e337442c657f95a34fc68e7eb988bdfa693d5be83016b6", types.NewHashFromBytes(topic0[:]).String())
	data, err := abi.Pack(abi.NewTypes(abi.Bytes32, abi.Uint64, abi.Address, abi.Bytes32), id.Bytes(), uint64(16015286601757825753), offRamp, id.Bytes())
	require.NoError(t, err)

	events, err := ExtractMessageExecutions([]core.Log{{Address: router}, {Address: router, Topics: []types.Hash{*types.NewHashFromBytes(topic0[:])}, Data: data}})
	require.NoError(t, err)
	require.Len(t, events, 1)
	require.True(t, events[0].Contract.Equal(router))
	require.Equal(t, id.String(), events[0].MessageID.String())
	require.Equal(t, uint64(16015286601757825753), events[0].SourceChainSelector)
	require.True(t, events[0].OffRamp.Equal(offRamp))
	require.Equal(t, id.String(), events[0].CalldataHash.String())

	_, err = ExtractMessageExecutions([]core.Log{{Address: router, Topics: []types.Hash{*types.NewHashFromBytes(topic0[:])}, Data: data[:64]}})
	require.ErrorContains(t, err, "ccip: extractMessageExecutions: logs[0]: ")
}
