package link

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// go test -run '^$' -fuzz '^FuzzEncodeTransferAndCallRoundTrip$' -fuzztime=10s ./protocols/chainlink/link
func FuzzEncodeTransferAndCallRoundTrip(f *testing.F) {
	f.Add([]byte{0xbe, 0xef}, []byte{}, []byte{})
	f.Add([]byte{0xde, 0xad}, []byte{0x0d, 0xe0, 0xb6, 0xb3, 0xa7, 0x64, 0x00, 0x00}, []byte{0xca, 0xfe})
	f.Add(make([]byte, 20), make([]byte, 32), make([]byte, 100))

	f.Fuzz(func(t *testing.T, toRaw, amountRaw, data []byte) {
		if len(toRaw) > 20 {
			toRaw = toRaw[:20]
		}
		if len(amountRaw) > 32 {
			amountRaw = amountRaw[:32]
		}
		to := types.NewAddressFromBytes(toRaw)
		amount := new(big.Int).SetBytes(amountRaw)

		calldata, err := EncodeTransferAndCall(to, amount, data)
		require.NoError(t, err)

		vals, err := transferAndCallFn.DecodeCall(calldata)
		require.NoError(t, err)
		require.True(t, to.Equal(vals[0].(*types.Address)))
		require.Zero(t, amount.Cmp(vals[1].(*big.Int)))
		require.Equal(t, len(data), len(vals[2].([]byte)))
		require.Equal(t, string(data), string(vals[2].([]byte)))
	})
}

// go test -run '^$' -fuzz '^FuzzExtractTransfersDoNotPanic$' -fuzztime=10s ./protocols/chainlink/link
func FuzzExtractTransfersDoNotPanic(f *testing.F) {
	f.Add([]byte{}, []byte{})
	f.Add(make([]byte, 64), make([]byte, 96))

	f.Fuzz(func(t *testing.T, topicsRaw, data []byte) {
		topic0, ok := transferEvent.Topic0()
		require.True(t, ok)
		topics := []types.Hash{*types.NewHashFromBytes(topic0[:])}
		for len(topicsRaw) >= 32 && len(topics) < 4 {
			topics = append(topics, *types.NewHashFromBytes(topicsRaw[:32]))
			topicsRaw = topicsRaw[32:]
		}

		transfers, err := ExtractTransfers([]core.Log{{Topics: topics, Data: data}})
		if err != nil {
			require.Nil(t, transfers)
			return
		}
		require.LessOrEqual(t, len(transfers), 1)
	})
}
