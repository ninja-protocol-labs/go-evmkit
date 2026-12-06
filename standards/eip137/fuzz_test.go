package eip137

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
)

// go test -run '^$' -fuzz '^FuzzNamehashFollowsThePseudocode$' -fuzztime=10s ./standards/eip137
func FuzzNamehashFollowsThePseudocode(f *testing.F) {
	for _, seed := range []string{"", "eth", "foo.eth", "eth.", ".", "..", ".eth", "a..b", "ξ.eth", "\xff.eth", "vitalik.eth."} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, name string) {
		var labels []string
		for rest := name; rest != ""; {
			label, remainder, _ := strings.Cut(rest, ".")
			labels = append(labels, label)
			rest = remainder
		}
		node := make([]byte, 32)
		for i := len(labels) - 1; i >= 0; i-- {
			node = core.Keccak256(append(node, core.Keccak256([]byte(labels[i])).Bytes()...)).Bytes()
		}
		require.Equal(t, types.NewHashFromBytes(node), Namehash(name))

		if name == "" {
			require.True(t, Namehash(name).IsZero())
			return
		}
		first, rest, _ := strings.Cut(name, ".")
		require.Equal(t, Subnode(Namehash(rest), Labelhash(first)), Namehash(name))
	})
}

// go test -run '^$' -fuzz '^FuzzExtractRegistryEvents$' -fuzztime=10s ./standards/eip137
func FuzzExtractRegistryEvents(f *testing.F) {
	f.Add(make([]byte, 32), make([]byte, 32), make([]byte, 32))
	f.Add([]byte{0x01}, []byte{}, []byte{0xff})
	f.Add(append([]byte{0x01}, make([]byte, 31)...), make([]byte, 20), make([]byte, 64))

	f.Fuzz(func(t *testing.T, nodeWord, labelWord, data []byte) {
		contract := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
		node := types.NewHashFromBytes(nodeWord)
		label := types.NewHashFromBytes(labelWord)
		newOwner, ok := newOwnerEvent.Topic0()
		require.True(t, ok)
		newTTL, ok := newTTLEvent.Topic0()
		require.True(t, ok)

		owners, err := ExtractNewOwners([]tx.Log{{Address: contract, Topics: []*types.Hash{types.NewHashFromBytes(newOwner[:]), node, label}, Data: data}})
		if err != nil {
			require.Nil(t, owners)
		} else {
			require.Len(t, owners, 1)
			require.True(t, owners[0].Node.Equal(node))
			require.True(t, owners[0].Label.Equal(label))
			require.Equal(t, data[12:32], owners[0].Owner.Bytes())
			require.Equal(t, Subnode(node, label), owners[0].Subnode())
		}

		ttls, err := ExtractNewTTLs([]tx.Log{{Address: contract, Topics: []*types.Hash{types.NewHashFromBytes(newTTL[:]), node}, Data: data}})
		if err != nil {
			require.Nil(t, ttls)
		} else {
			require.Len(t, ttls, 1)
			require.True(t, ttls[0].Node.Equal(node))
			require.Equal(t, types.NewHashFromBytes(data[:32]).Big().Uint64(), ttls[0].TTL)
			require.True(t, types.NewHashFromBytes(data[:32]).Big().IsUint64())
		}

		skipped, err := ExtractTransfers([]tx.Log{{Address: contract, Topics: []*types.Hash{types.NewHashFromBytes(newOwner[:]), node, label}, Data: data}})
		require.NoError(t, err)
		require.Empty(t, skipped)
	})
}
