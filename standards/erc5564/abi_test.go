package erc5564

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestSelectorAndTopic(t *testing.T) {
	sel := announceFn.Selector()
	require.Equal(t, "0x4d1f9583", encoding.Hex.EncodePrefixed(sel[:]))
	topic, ok := announcementEvent.Topic0()
	require.True(t, ok)
	require.Equal(t, "0x5f0eab8057630ba7676c49b4f21a0231414e79474595be8e4c432fbf6bf0f4e7", encoding.Hex.EncodePrefixed(topic[:]))
}

func TestEncodeAnnounceGolden(t *testing.T) {
	ephemeral, err := encoding.Hex.Decode("0x02933d18d41b548ffce97a275c9fc8f4d9eb4deddec9f3286c39f1545e3c04c497")
	require.NoError(t, err)
	metadata, err := EncodeMetadata(NewNativeMetadata(0xbc, big.NewInt(1_000_000_000_000_000)))
	require.NoError(t, err)
	require.Equal(t, "0xbceeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee00000000000000000000000000000000000000000000000000038d7ea4c68000", encoding.Hex.EncodePrefixed(metadata))

	data, err := EncodeAnnounce(big.NewInt(SchemeIDSECP256k1), types.MustNewAddressFromHex("0x72D36c03d29929f81853e273670f82C40576A102"), ephemeral, metadata)
	require.NoError(t, err)
	require.Equal(t, "0x4d1f9583000000000000000000000000000000000000000000000000000000000000000100000000000000000000000072d36c03d29929f81853e273670f82c40576a102000000000000000000000000000000000000000000000000000000000000008000000000000000000000000000000000000000000000000000000000000000e0000000000000000000000000000000000000000000000000000000000000002102933d18d41b548ffce97a275c9fc8f4d9eb4deddec9f3286c39f1545e3c04c497000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000039bceeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee00000000000000000000000000000000000000000000000000038d7ea4c6800000000000000000", encoding.Hex.EncodePrefixed(data))

	vals, err := announceFn.DecodeCall(data)
	require.NoError(t, err)
	require.Equal(t, ephemeral, vals[2])
	require.Equal(t, metadata, vals[3])

	empty, err := EncodeAnnounce(big.NewInt(1), types.MustNewAddressFromHex("0x72D36c03d29929f81853e273670f82C40576A102"), nil, nil)
	require.NoError(t, err)
	vals, err = announceFn.DecodeCall(empty)
	require.NoError(t, err)
	require.Empty(t, vals[2])
	require.Empty(t, vals[3])

	_, err = EncodeAnnounce(nil, types.MustNewAddressFromHex("0x72D36c03d29929f81853e273670f82C40576A102"), ephemeral, metadata)
	require.ErrorContains(t, err, "erc5564: encodeAnnounce")
}

func TestMetadataRoundTrip(t *testing.T) {
	token := types.MustNewAddressFromHex("0xA0b86991c6218b36c1d19D4a2e9Eb0cE3606eB48")
	maxUint256 := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))

	tests := []struct {
		name string
		m    *Metadata
		hex  string
	}{
		{
			name: "native",
			m:    NewNativeMetadata(0x01, big.NewInt(0)),
			hex:  "0x01eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee0000000000000000000000000000000000000000000000000000000000000000",
		},
		{
			name: "erc20 transfer",
			m:    NewMetadata(0xff, [4]byte{0xa9, 0x05, 0x9c, 0xbb}, token, big.NewInt(1_000_000)),
			hex:  "0xffa9059cbba0b86991c6218b36c1d19d4a2e9eb0ce3606eb4800000000000000000000000000000000000000000000000000000000000f4240",
		},
		{
			name: "max amount",
			m:    NewMetadata(0x00, [4]byte{0x23, 0xb8, 0x72, 0xdd}, token, maxUint256),
			hex:  "0x0023b872dda0b86991c6218b36c1d19d4a2e9eb0ce3606eb48ffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			b, err := EncodeMetadata(tc.m)
			require.NoError(t, err)
			require.Len(t, b, MetadataLength)
			require.Equal(t, tc.hex, encoding.Hex.EncodePrefixed(b))

			got, err := DecodeMetadata(append(b, 0xde, 0xad))
			require.NoError(t, err)
			require.Equal(t, tc.m.ViewTag, got.ViewTag)
			require.Equal(t, tc.m.Selector, got.Selector)
			require.True(t, got.Token.Equal(tc.m.Token))
			require.Zero(t, got.Amount.Cmp(tc.m.Amount))
		})
	}
}

func TestMetadataRejects(t *testing.T) {
	token := types.MustNewAddressFromHex("0xA0b86991c6218b36c1d19D4a2e9Eb0cE3606eB48")

	tests := []struct {
		name string
		m    *Metadata
	}{
		{"nil", nil},
		{"nil token", NewMetadata(1, NativeSelector(), nil, big.NewInt(1))},
		{"nil amount", NewMetadata(1, NativeSelector(), token, nil)},
		{"negative amount", NewMetadata(1, NativeSelector(), token, big.NewInt(-1))},
		{"amount above uint256", NewMetadata(1, NativeSelector(), token, new(big.Int).Lsh(big.NewInt(1), 256))},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := EncodeMetadata(tc.m)
			require.ErrorIs(t, err, ErrInvalidMetadata)
		})
	}

	_, err := DecodeMetadata(nil)
	require.ErrorIs(t, err, ErrInvalidMetadata)
	_, err = DecodeMetadata(make([]byte, MetadataLength-1))
	require.ErrorIs(t, err, ErrInvalidMetadata)
}
