package erc4906

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// go test -run '^$' -fuzz '^FuzzExtractorsDoNotPanic$' -fuzztime=10s ./standards/erc4906
func FuzzExtractorsDoNotPanic(f *testing.F) {
	f.Add([]byte{}, []byte{})
	f.Add(make([]byte, 32), make([]byte, 32))
	f.Add(make([]byte, 64), []byte{0x01})

	metadataTopic, ok := metadataUpdateEvent.Topic0()
	if !ok {
		f.Fatal("MetadataUpdate has no topic0")
	}
	batchTopic, ok := batchMetadataUpdateEvent.Topic0()
	if !ok {
		f.Fatal("BatchMetadataUpdate has no topic0")
	}
	contract := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")

	f.Fuzz(func(t *testing.T, data, extraTopic []byte) {
		updates, err := ExtractMetadataUpdates([]core.Log{{Address: contract, Topics: []types.Hash{*types.NewHashFromBytes(metadataTopic[:])}, Data: data}})
		if err != nil {
			require.Nil(t, updates)
		} else {
			require.Len(t, updates, 1)
			require.Zero(t, new(big.Int).SetBytes(data[:32]).Cmp(updates[0].TokenID))
		}

		batches, err := ExtractBatchMetadataUpdates([]core.Log{{Address: contract, Topics: []types.Hash{*types.NewHashFromBytes(batchTopic[:])}, Data: data}})
		if err != nil {
			require.Nil(t, batches)
		} else {
			require.Len(t, batches, 1)
			require.Zero(t, new(big.Int).SetBytes(data[:32]).Cmp(batches[0].FromTokenID))
			require.Zero(t, new(big.Int).SetBytes(data[32:64]).Cmp(batches[0].ToTokenID))
		}

		skipped, err := ExtractMetadataUpdates([]core.Log{{Address: contract, Topics: []types.Hash{*types.NewHashFromBytes(metadataTopic[:]), *types.NewHashFromBytes(extraTopic)}, Data: data}})
		require.NoError(t, err)
		require.Empty(t, skipped)
	})
}

// go test -run '^$' -fuzz '^FuzzContainsMatchesRangeBounds$' -fuzztime=10s ./standards/erc4906
func FuzzContainsMatchesRangeBounds(f *testing.F) {
	f.Add([]byte{0x0a}, []byte{0x14}, []byte{0x0f})
	f.Add([]byte{}, []byte{0xff}, []byte{})
	f.Add([]byte{0x14}, []byte{0x0a}, []byte{0x0f})

	contract := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")

	f.Fuzz(func(t *testing.T, fromBytes, toBytes, idBytes []byte) {
		from := new(big.Int).SetBytes(fromBytes)
		to := new(big.Int).SetBytes(toBytes)
		id := new(big.Int).SetBytes(idBytes)
		event := NewBatchMetadataUpdateEvent(contract, from, to)

		require.Equal(t, from.Cmp(id) <= 0 && id.Cmp(to) <= 0, event.Contains(id))
		if from.Cmp(to) <= 0 {
			require.True(t, event.Contains(from))
			require.True(t, event.Contains(to))
		} else {
			require.False(t, event.Contains(from))
			require.False(t, event.Contains(to))
		}
	})
}
