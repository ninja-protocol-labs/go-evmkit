package erc5564

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// go test -run '^$' -fuzz '^FuzzParseMetaAddress$' -fuzztime=10s ./standards/erc5564
func FuzzParseMetaAddress(f *testing.F) {
	f.Add("st:eth:0x033404e82cd2a92321d51e13064ec13a0fb0192a9fdaaca1cfb47b37bd27ec13970390ad5eca026c05ab5cf4d620a2ac65241b11df004ddca360e954db1b26e3846e")
	f.Add("st:eth:0x033404e82cd2a92321d51e13064ec13a0fb0192a9fdaaca1cfb47b37bd27ec1397")
	f.Add("0x033404e82cd2a92321d51e13064ec13a0fb0192a9fdaaca1cfb47b37bd27ec1397")
	f.Add("st::0x")
	f.Add("")
	f.Fuzz(func(t *testing.T, s string) {
		m, err := ParseMetaAddress(s)
		if err != nil {
			require.ErrorIs(t, err, ErrInvalidMetaAddress)
			return
		}
		require.NoError(t, m.Validate())
		again, err := ParseMetaAddress(m.URI("eth"))
		require.NoError(t, err)
		require.True(t, again.Spending.Equal(m.Spending))
		require.True(t, again.Viewing.Equal(m.Viewing))
		require.Equal(t, m.Bytes(), again.Bytes())
	})
}

// go test -run '^$' -fuzz '^FuzzMetadataRoundTrip$' -fuzztime=10s ./standards/erc5564
func FuzzMetadataRoundTrip(f *testing.F) {
	f.Add(byte(0xbc), []byte{0xee, 0xee, 0xee, 0xee}, []byte{0xee}, []byte{0x01})
	f.Add(byte(0x00), []byte{}, []byte{}, []byte{})
	f.Add(byte(0xff), []byte{0xa9, 0x05, 0x9c, 0xbb}, make([]byte, 20), make([]byte, 40))
	f.Fuzz(func(t *testing.T, viewTag byte, selector, token, amount []byte) {
		var sel [4]byte
		copy(sel[:], selector)
		var tok [types.AddressLength]byte
		copy(tok[:], token)

		m := NewMetadata(viewTag, sel, types.NewAddressFromBytes(tok[:]), new(big.Int).SetBytes(amount))
		b, err := EncodeMetadata(m)
		if m.Amount.BitLen() > 256 {
			require.ErrorIs(t, err, ErrInvalidMetadata)
			return
		}
		require.NoError(t, err)
		require.Len(t, b, MetadataLength)

		got, err := DecodeMetadata(append(b, amount...))
		require.NoError(t, err)
		require.Equal(t, viewTag, got.ViewTag)
		require.Equal(t, sel, got.Selector)
		require.True(t, got.Token.Equal(m.Token))
		require.Zero(t, got.Amount.Cmp(m.Amount))
	})
}

// go test -run '^$' -fuzz '^FuzzStealthRoundTrip$' -fuzztime=10s ./standards/erc5564
func FuzzStealthRoundTrip(f *testing.F) {
	f.Add(uint64(3), uint64(5), uint64(7), false)
	f.Add(uint64(1), uint64(1), uint64(1), true)
	f.Add(uint64(0x5564), uint64(0xdead), uint64(0xbeef), false)
	f.Fuzz(func(t *testing.T, spendingSeed, viewingSeed, ephemeralSeed uint64, single bool) {
		spending, err := types.NewPrivateKeyFromBig(new(big.Int).SetUint64(spendingSeed | 1))
		require.NoError(t, err)
		viewing, err := types.NewPrivateKeyFromBig(new(big.Int).SetUint64(viewingSeed | 1))
		require.NoError(t, err)
		ephemeral, err := types.NewPrivateKeyFromBig(new(big.Int).SetUint64(ephemeralSeed | 1))
		require.NoError(t, err)
		if single {
			viewing = spending
		}
		meta := NewMetaAddress(spending.PublicKey(), viewing.PublicKey())

		sa, err := DeriveStealthAddress(meta, ephemeral)
		require.NoError(t, err)
		ok, err := CheckStealthAddress(sa.Address, sa.EphemeralPublicKey, viewing, spending.PublicKey())
		require.NoError(t, err)
		require.True(t, ok)

		key, err := ComputeStealthKey(sa.Address, sa.EphemeralPublicKey, viewing, spending)
		require.NoError(t, err)
		require.True(t, core.PubkeyToAddress(key.PublicKey()).Equal(sa.Address))

		metadata, err := EncodeMetadata(NewNativeMetadata(sa.ViewTag, big.NewInt(1)))
		require.NoError(t, err)
		ok, err = CheckAnnouncement(NewAnnouncementEvent(nil, big.NewInt(SchemeIDSECP256k1), sa.Address, nil, sa.EphemeralPublicKey.Bytes(), metadata), viewing, spending.PublicKey())
		require.NoError(t, err)
		require.True(t, ok)
	})
}

// go test -run '^$' -fuzz '^FuzzCheckAnnouncementNeverFails$' -fuzztime=10s ./standards/erc5564
func FuzzCheckAnnouncementNeverFails(f *testing.F) {
	f.Add([]byte{0x01}, []byte{0x02, 0x79, 0xbe}, []byte{0xbc}, []byte{0x11})
	f.Add([]byte{}, []byte{}, []byte{}, []byte{})
	f.Add([]byte{0x02}, make([]byte, 33), make([]byte, 57), make([]byte, 20))
	f.Fuzz(func(t *testing.T, scheme, ephemeral, metadata, stealth []byte) {
		spending, err := types.NewPrivateKeyFromBig(big.NewInt(3))
		require.NoError(t, err)
		viewing, err := types.NewPrivateKeyFromBig(big.NewInt(5))
		require.NoError(t, err)
		var addr [types.AddressLength]byte
		copy(addr[:], stealth)

		ev := NewAnnouncementEvent(nil, new(big.Int).SetBytes(scheme), types.NewAddressFromBytes(addr[:]), nil, ephemeral, metadata)
		_, err = CheckAnnouncement(ev, viewing, spending.PublicKey())
		require.NoError(t, err)
	})
}

// go test -run '^$' -fuzz '^FuzzExtractNeverPanics$' -fuzztime=10s ./standards/erc5564
func FuzzExtractNeverPanics(f *testing.F) {
	f.Add(uint8(4), []byte{0x01}, make([]byte, 128))
	f.Add(uint8(3), []byte{}, []byte{})
	f.Add(uint8(5), []byte{0xff}, make([]byte, 200))
	f.Fuzz(func(t *testing.T, topicCount uint8, word, data []byte) {
		topics := []types.Hash{*types.MustNewHashFromHex("0x5f0eab8057630ba7676c49b4f21a0231414e79474595be8e4c432fbf6bf0f4e7")}
		var w [32]byte
		copy(w[:], word)
		for range topicCount % 6 {
			topics = append(topics, *types.NewHashFromBytes(w[:]))
		}

		events, err := ExtractAnnouncements([]core.Log{{Address: types.MustNewAddressFromHex("0x55649E01B5Df198D18D95b5cc5051630cfD45564"), Topics: topics, Data: data}})
		if err == nil {
			require.LessOrEqual(t, len(events), 1)
		}
	})
}
