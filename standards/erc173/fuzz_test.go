package erc173

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// go test -run '^$' -fuzz '^FuzzExtractOwnershipTransfers$' -fuzztime=10s ./standards/erc173
func FuzzExtractOwnershipTransfers(f *testing.F) {
	f.Add(make([]byte, 32), make([]byte, 32), []byte{}, []byte{})
	f.Add([]byte{0xb0, 0xb0}, []byte{}, []byte{0x01}, []byte{0xff})
	f.Add(append([]byte{0x01}, make([]byte, 31)...), make([]byte, 20), make([]byte, 64), make([]byte, 32))

	f.Fuzz(func(t *testing.T, previousWord, newWord, data, extraTopic []byte) {
		topic0, ok := ownershipTransferredEvent.Topic0()
		require.True(t, ok)
		contract := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
		topics := []types.Hash{*types.NewHashFromBytes(topic0[:]), *types.NewHashFromBytes(previousWord), *types.NewHashFromBytes(newWord)}

		transfers, err := ExtractOwnershipTransfers([]core.Log{{Address: contract, Topics: topics, Data: data}})
		if err != nil {
			require.Nil(t, transfers)
		} else {
			require.Len(t, transfers, 1)
			require.Equal(t, topics[1].Bytes()[12:], transfers[0].PreviousOwner.Bytes())
			require.Equal(t, topics[2].Bytes()[12:], transfers[0].NewOwner.Bytes())
			require.Equal(t, transfers[0].PreviousOwner.IsZero(), transfers[0].IsInitial())
			require.Equal(t, transfers[0].NewOwner.IsZero(), transfers[0].IsRenounce())
		}

		skipped, err := ExtractOwnershipTransfers([]core.Log{{Address: contract, Topics: append(append([]types.Hash{}, topics...), *types.NewHashFromBytes(extraTopic)), Data: data}})
		require.NoError(t, err)
		require.Empty(t, skipped)
	})
}

// go test -run '^$' -fuzz '^FuzzEncodeTransferOwnershipRoundTrip$' -fuzztime=10s ./standards/erc173
func FuzzEncodeTransferOwnershipRoundTrip(f *testing.F) {
	f.Add(make([]byte, 20))
	f.Add([]byte{0xbe, 0xef})
	f.Add([]byte{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff})

	f.Fuzz(func(t *testing.T, raw []byte) {
		if len(raw) > 20 {
			raw = raw[len(raw)-20:]
		}
		owner := types.NewAddressFromBytes(append(make([]byte, 20-len(raw)), raw...))

		data, err := EncodeTransferOwnership(owner)
		require.NoError(t, err)
		require.Len(t, data, 36)
		vals, err := transferOwnershipFn.DecodeCall(data)
		require.NoError(t, err)
		require.True(t, vals[0].(*types.Address).Equal(owner))
	})
}
