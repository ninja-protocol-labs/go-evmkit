package erc7674

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// go test -run '^$' -fuzz '^FuzzTemporaryApproveRoundTrips$' -fuzztime=10s ./standards/erc7674
func FuzzTemporaryApproveRoundTrips(f *testing.F) {
	f.Add([]byte{0x22}, []byte{0x05})
	f.Add([]byte{}, []byte{})
	f.Add(make([]byte, 20), make([]byte, 32))
	f.Fuzz(func(t *testing.T, spender, amount []byte) {
		var a [types.AddressLength]byte
		copy(a[:], spender)
		if len(amount) > 32 {
			amount = amount[:32]
		}
		v := new(big.Int).SetBytes(amount)
		data, err := EncodeTemporaryApprove(types.NewAddressFromBytes(a[:]), v)
		require.NoError(t, err)
		require.Len(t, data, 68)
		vals, err := temporaryApproveFn.DecodeCall(data)
		require.NoError(t, err)
		require.True(t, vals[0].(*types.Address).Equal(types.NewAddressFromBytes(a[:])))
		require.Zero(t, vals[1].(*big.Int).Cmp(v))
	})
}

// go test -run '^$' -fuzz '^FuzzDecodeTemporaryApproveNeverPanics$' -fuzztime=10s ./standards/erc7674
func FuzzDecodeTemporaryApproveNeverPanics(f *testing.F) {
	f.Add([]byte{})
	f.Add(make([]byte, 32))
	f.Add(append(make([]byte, 31), 0x02))
	f.Fuzz(func(t *testing.T, data []byte) {
		ok, err := DecodeTemporaryApprove(data)
		if err != nil {
			require.False(t, ok)
		}
	})
}

// go test -run '^$' -fuzz '^FuzzExtractNeverPanics$' -fuzztime=10s ./standards/erc7674
func FuzzExtractNeverPanics(f *testing.F) {
	f.Add(uint8(3), []byte{0x01}, make([]byte, 32))
	f.Add(uint8(2), []byte{}, []byte{})
	f.Add(uint8(3), []byte{0xff}, make([]byte, 31))
	f.Fuzz(func(t *testing.T, topicCount uint8, word, data []byte) {
		topics := []types.Hash{*types.MustNewHashFromHex("0xe1c4d911c5f72c572e62f830f8d7646dc1fab1c4247b46194e36072e7aff44be")}
		var w [32]byte
		copy(w[:], word)
		for range topicCount % 5 {
			topics = append(topics, *types.NewHashFromBytes(w[:]))
		}
		events, err := ExtractTransientApprovals([]core.Log{{Address: types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111"), Topics: topics, Data: data}})
		if err == nil {
			require.LessOrEqual(t, len(events), 1)
		}
	})
}
