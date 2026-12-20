package erc2309

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// go test -run '^$' -fuzz '^FuzzExtractConsecutiveTransfersDoesNotPanic$' -fuzztime=10s ./standards/erc2309
func FuzzExtractConsecutiveTransfersDoesNotPanic(f *testing.F) {
	f.Add([]byte{0x64}, make([]byte, 32), []byte{}, []byte{0xb0, 0xb0}, []byte{})
	f.Add([]byte{}, []byte{0x01}, make([]byte, 32), make([]byte, 33), []byte{0xff})
	f.Add(make([]byte, 32), make([]byte, 64), make([]byte, 20), make([]byte, 20), make([]byte, 32))

	f.Fuzz(func(t *testing.T, fromID, data, fromWord, toWord, extraTopic []byte) {
		topic0, ok := consecutiveTransferEvent.Topic0()
		require.True(t, ok)
		contract := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
		topics := []types.Hash{*types.NewHashFromBytes(topic0[:]), *types.NewHashFromBytes(fromID), *types.NewHashFromBytes(fromWord), *types.NewHashFromBytes(toWord)}

		transfers, err := ExtractConsecutiveTransfers([]core.Log{{Address: contract, Topics: topics, Data: data}})
		if err != nil {
			require.Nil(t, transfers)
		} else {
			require.Len(t, transfers, 1)
			require.Zero(t, topics[1].Big().Cmp(transfers[0].FromTokenID))
			require.Zero(t, new(big.Int).SetBytes(data[:32]).Cmp(transfers[0].ToTokenID))
			require.Equal(t, topics[2].Bytes()[12:], transfers[0].From.Bytes())
			require.Equal(t, topics[3].Bytes()[12:], transfers[0].To.Bytes())
		}

		skipped, err := ExtractConsecutiveTransfers([]core.Log{{Address: contract, Topics: append(append([]types.Hash{}, topics...), *types.NewHashFromBytes(extraTopic)), Data: data}})
		require.NoError(t, err)
		require.Empty(t, skipped)
	})
}

// go test -run '^$' -fuzz '^FuzzRangeHelpersAgree$' -fuzztime=10s ./standards/erc2309
func FuzzRangeHelpersAgree(f *testing.F) {
	f.Add([]byte{0x0a}, []byte{0x14}, []byte{0x0f}, uint16(64))
	f.Add([]byte{}, []byte{}, []byte{}, uint16(1))
	f.Add([]byte{0x14}, []byte{0x0a}, []byte{0x0f}, uint16(0))
	f.Add(make([]byte, 32), []byte{0xff, 0xff}, []byte{0x01}, uint16(5000))

	f.Fuzz(func(t *testing.T, fromBytes, toBytes, idBytes []byte, limit uint16) {
		if len(fromBytes) > 32 {
			fromBytes = fromBytes[:32]
		}
		if len(toBytes) > 32 {
			toBytes = toBytes[:32]
		}
		contract := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
		holder := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
		from := new(big.Int).SetBytes(fromBytes)
		to := new(big.Int).SetBytes(toBytes)
		id := new(big.Int).SetBytes(idBytes)
		event := NewConsecutiveTransferEvent(contract, from, to, nil, holder)

		require.Equal(t, from.Cmp(id) <= 0 && id.Cmp(to) <= 0, event.Contains(id))
		count := event.Count()
		if from.Cmp(to) > 0 {
			require.Zero(t, count.Sign())
			_, err := event.Expand(uint64(limit))
			require.Error(t, err)
			return
		}
		require.Zero(t, new(big.Int).Add(new(big.Int).Sub(to, from), big.NewInt(1)).Cmp(count))

		transfers, err := event.Expand(uint64(limit))
		if count.Cmp(new(big.Int).SetUint64(uint64(limit))) > 0 {
			require.Error(t, err)
			require.Nil(t, transfers)
			return
		}
		require.NoError(t, err)
		require.Len(t, transfers, int(count.Int64()))
		for i, transfer := range transfers {
			require.Zero(t, new(big.Int).Add(from, big.NewInt(int64(i))).Cmp(transfer.TokenId))
			require.True(t, event.Contains(transfer.TokenId))
			require.True(t, transfer.To.Equal(holder))
		}
	})
}
