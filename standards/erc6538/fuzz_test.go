package erc6538

import (
	"errors"
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// go test -run '^$' -fuzz '^FuzzRegistryEntrySignRecovers$' -fuzztime=10s ./standards/erc6538
func FuzzRegistryEntrySignRecovers(f *testing.F) {
	f.Add(uint64(1), []byte{0x03, 0x34}, uint64(0), uint64(0x6538), uint64(11155111))
	f.Add(uint64(0), []byte{}, uint64(7), uint64(1), uint64(1))
	f.Add(uint64(2), make([]byte, 66), uint64(1<<40), uint64(0xdead), uint64(8453))
	f.Fuzz(func(t *testing.T, scheme uint64, meta []byte, nonce, keySeed, chainID uint64) {
		key, err := types.NewPrivateKeyFromBig(new(big.Int).SetUint64(keySeed | 1))
		require.NoError(t, err)
		domain := NewDomain(new(big.Int).SetUint64(chainID), types.MustNewAddressFromHex("0x6538E6bf4B0eBd30A8Ea093027Ac2422ce5d6538"))
		entry := NewRegistryEntry(new(big.Int).SetUint64(scheme), meta, new(big.Int).SetUint64(nonce))

		digest, err := entry.Hash(domain)
		require.NoError(t, err)
		sig, err := entry.Sign(domain, key)
		require.NoError(t, err)
		require.Len(t, sig.LegacyBytes(), 65)
		ok, err := core.VerifyAddress(digest, sig, core.PubkeyToAddress(key.PublicKey()))
		require.NoError(t, err)
		require.True(t, ok)

		other, err := NewRegistryEntry(new(big.Int).SetUint64(scheme), meta, new(big.Int).SetUint64(nonce+1)).Hash(domain)
		require.NoError(t, err)
		require.False(t, other.Equal(digest))
	})
}

// go test -run '^$' -fuzz '^FuzzCalldataRoundTrips$' -fuzztime=10s ./standards/erc6538
func FuzzCalldataRoundTrips(f *testing.F) {
	f.Add([]byte{0x11}, uint64(1), []byte{0x01}, []byte{0x02})
	f.Add([]byte{}, uint64(0), []byte{}, []byte{})
	f.Add(make([]byte, 20), uint64(1<<63), make([]byte, 65), make([]byte, 66))
	f.Fuzz(func(t *testing.T, registrant []byte, scheme uint64, sig, meta []byte) {
		var addr [types.AddressLength]byte
		copy(addr[:], registrant)
		a := types.NewAddressFromBytes(addr[:])

		data, err := EncodeRegisterKeys(new(big.Int).SetUint64(scheme), meta)
		require.NoError(t, err)
		vals, err := registerKeysFn.DecodeCall(data)
		require.NoError(t, err)
		require.Zero(t, vals[0].(*big.Int).Cmp(new(big.Int).SetUint64(scheme)))
		require.Equal(t, len(meta), len(vals[1].([]byte)))

		data, err = EncodeRegisterKeysOnBehalf(a, new(big.Int).SetUint64(scheme), sig, meta)
		require.NoError(t, err)
		vals, err = registerKeysOnBehalfFn.DecodeCall(data)
		require.NoError(t, err)
		require.True(t, vals[0].(*types.Address).Equal(a))
		require.Equal(t, len(sig), len(vals[2].([]byte)))
		require.Equal(t, len(meta), len(vals[3].([]byte)))
	})
}

// go test -run '^$' -fuzz '^FuzzDecodersNeverPanic$' -fuzztime=10s ./standards/erc6538
func FuzzDecodersNeverPanic(f *testing.F) {
	f.Add([]byte{})
	f.Add([]byte{0xc5, 0xc2, 0xe6, 0x61})
	f.Add(make([]byte, 96))
	f.Fuzz(func(t *testing.T, data []byte) {
		_, _ = DecodeStealthMetaAddressOf(data)
		_, _ = DecodeNonceOf(data)
		_, _ = DecodeBytes32(data)
		err := DecodeError(data)
		require.True(t, errors.Is(err, ErrInvalidSignature) != errors.Is(err, ErrUnknown))
	})
}

// go test -run '^$' -fuzz '^FuzzExtractNeverPanics$' -fuzztime=10s ./standards/erc6538
func FuzzExtractNeverPanics(f *testing.F) {
	f.Add(true, uint8(3), []byte{0x01}, make([]byte, 96))
	f.Add(false, uint8(2), []byte{}, make([]byte, 32))
	f.Add(true, uint8(4), []byte{0xff}, []byte{})
	f.Fuzz(func(t *testing.T, set bool, topicCount uint8, word, data []byte) {
		topic := types.MustNewHashFromHex("0xa82a649bbd060c9099cd7b7326e2b0dc9e9af0836480e0f849dc9eaa79710b3b")
		if set {
			topic = types.MustNewHashFromHex("0x4e739a47dfa4fd3cfa92f8fe760cebe125565927e5c422cb28e7aa388a067af9")
		}
		topics := []types.Hash{*topic}
		var w [32]byte
		copy(w[:], word)
		for range topicCount % 5 {
			topics = append(topics, *types.NewHashFromBytes(w[:]))
		}
		logs := []core.Log{{Address: types.MustNewAddressFromHex("0x6538E6bf4B0eBd30A8Ea093027Ac2422ce5d6538"), Topics: topics, Data: data}}

		sets, err := ExtractStealthMetaAddressSets(logs)
		if err == nil {
			require.LessOrEqual(t, len(sets), 1)
		}
		nonces, err := ExtractNoncesIncremented(logs)
		if err == nil {
			require.LessOrEqual(t, len(nonces), 1)
		}
	})
}
