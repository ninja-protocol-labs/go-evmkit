package ccip

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestExtractExecutionStateChanges(t *testing.T) {
	offRamp := types.MustNewAddressFromHex("0xa137536A3BFd81aD6f090981268b8C2818451d41")
	id := types.MustNewHashFromHex("0x6bcaeeed69846ce4df17f60a10f72e950696d630902d5499fabc8e58caaa808e")
	topic0, ok := executionStateChangedEvnt.Topic0()
	require.True(t, ok)
	require.Equal(t, "0x8c324ce1367b83031769f6a813e3bb4c117aba2185789d66b98b791405be6df2", types.NewHashFromBytes(topic0[:]).String())
	data, err := abi.Pack(abi.NewTypes(abi.Uint8, abi.Bytes), uint8(2), []byte{})
	require.NoError(t, err)
	log := core.Log{Address: offRamp, Topics: []types.Hash{*types.NewHashFromBytes(topic0[:]), *types.NewHashFromBytes(new(big.Int).SetUint64(16015286601757825753).FillBytes(make([]byte, 32))), *types.NewHashFromBytes(big.NewInt(42).FillBytes(make([]byte, 32))), *id}, Data: data}

	events, err := ExtractExecutionStateChanges([]core.Log{{Address: offRamp, Topics: []types.Hash{*id}}, log})
	require.NoError(t, err)
	require.Len(t, events, 1)
	require.True(t, events[0].Contract.Equal(offRamp))
	require.Equal(t, uint64(16015286601757825753), events[0].SourceChainSelector)
	require.Equal(t, uint64(42), events[0].MessageNumber)
	require.Equal(t, id.String(), events[0].MessageID.String())
	require.Equal(t, ExecutionStateSuccess, events[0].State)
	require.Empty(t, events[0].ReturnData)

	bad, err := abi.Pack(abi.NewTypes(abi.Uint8, abi.Bytes), uint8(4), []byte{})
	require.NoError(t, err)
	log.Data = bad
	_, err = ExtractExecutionStateChanges([]core.Log{log})
	require.ErrorContains(t, err, "state 4, not at most 3")
	log.Data = data[:10]
	_, err = ExtractExecutionStateChanges([]core.Log{log})
	require.ErrorContains(t, err, "ccip: extractExecutionStateChanges: logs[0]: ")
}

func TestSuccessfulExecuteReceiptCanCarryAFailedMessage(t *testing.T) {
	offRamp := types.MustNewAddressFromHex("0xa137536A3BFd81aD6f090981268b8C2818451d41")
	id := types.MustNewHashFromHex("0x6bcaeeed69846ce4df17f60a10f72e950696d630902d5499fabc8e58caaa808e")
	topic0, ok := executionStateChangedEvnt.Topic0()
	require.True(t, ok)
	reason := []byte{0x08, 0xc3, 0x79, 0xa0}
	data, err := abi.Pack(abi.NewTypes(abi.Uint8, abi.Bytes), uint8(ExecutionStateFailure), reason)
	require.NoError(t, err)
	receipt := core.Receipt{TxHash: types.MustNewHashFromHex("0x00000000000000000000000000000000000000000000000000000000000000bb"), Status: true, Logs: []core.Log{{Address: offRamp, Topics: []types.Hash{*types.NewHashFromBytes(topic0[:]), *types.NewHashFromBytes(new(big.Int).SetUint64(16015286601757825753).FillBytes(make([]byte, 32))), *types.NewHashFromBytes(big.NewInt(42).FillBytes(make([]byte, 32))), *id}, Data: data}}}

	require.True(t, receipt.Success())
	events, err := ExtractExecutionStateChanges(receipt.Logs)
	require.NoError(t, err)
	require.Len(t, events, 1)
	require.True(t, events[0].Contract.Equal(offRamp))
	require.Equal(t, *id, events[0].MessageID)
	require.Equal(t, ExecutionStateFailure, events[0].State)
	require.Equal(t, reason, events[0].ReturnData)
}
