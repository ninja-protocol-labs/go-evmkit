package ccip

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestExtractCCIPMessagesSent(t *testing.T) {
	onRamp := types.MustNewAddressFromHex("0x8dcf17f298c881A547D91ca4aA3C2AD7568C6777")
	sender := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	feeToken := types.MustNewAddressFromHex("0x097D90c9d3E0B50Ca60e1ae45F6A81010f9FB534")
	encoded := make([]byte, MessageV1BaseSize)
	encoded[0] = 1
	id := MessageID(encoded)

	topic0, ok := ccipMessageSentEvent.Topic0()
	require.True(t, ok)
	require.Equal(t, "0x371bc2ff0a006f4ef863b1d27a065d4e9f938b6d883eb154572b4aea593b32cc", types.NewHashFromBytes(topic0[:]).String())
	data, err := abi.Pack(abi.NewTypes(abi.Address, abi.Uint256, abi.Bytes, abi.Slice(receiptTuple), abi.Slice(abi.Bytes)), feeToken, big.NewInt(5), encoded, []any{[]any{sender, uint32(200000), uint32(32), big.NewInt(77), []byte{0xaa}}}, []any{[]byte{0x01}, []byte{}})
	require.NoError(t, err)
	log := core.Log{Address: onRamp, Topics: []types.Hash{*types.NewHashFromBytes(topic0[:]), *types.NewHashFromBytes(new(big.Int).SetUint64(10344971235874465080).FillBytes(make([]byte, 32))), *types.NewHashFromBytes(sender.Bytes()), *id}, Data: data}
	other := core.Log{Address: onRamp, Topics: []types.Hash{*id}}

	events, err := ExtractCCIPMessagesSent([]core.Log{other, {Address: onRamp}, log})
	require.NoError(t, err)
	require.Len(t, events, 1)
	e := events[0]
	require.True(t, e.Contract.Equal(onRamp))
	require.Equal(t, uint64(10344971235874465080), e.DestChainSelector)
	require.True(t, e.Sender.Equal(sender))
	require.Equal(t, id.String(), e.MessageID.String())
	require.True(t, e.FeeToken.Equal(feeToken))
	require.Equal(t, "5", e.TokenAmountBeforeTokenPoolFees.String())
	require.Equal(t, encoded, e.EncodedMessage)
	require.Len(t, e.Receipts, 1)
	require.True(t, e.Receipts[0].Issuer.Equal(sender))
	require.Equal(t, uint32(200000), e.Receipts[0].DestGasLimit)
	require.Equal(t, uint32(32), e.Receipts[0].DestBytesOverhead)
	require.Equal(t, "77", e.Receipts[0].FeeTokenAmount.String())
	require.Equal(t, []byte{0xaa}, e.Receipts[0].ExtraArgs)
	require.Equal(t, [][]byte{{0x01}, {}}, e.VerifierBlobs)

	log.Data = data[:40]
	_, err = ExtractCCIPMessagesSent([]core.Log{log})
	require.ErrorContains(t, err, "ccip: extractCCIPMessagesSent: logs[0]: ")
}
