package erc5564

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestExtractSepoliaAnnouncement(t *testing.T) {
	announcer := types.MustNewAddressFromHex("0x55649E01B5Df198D18D95b5cc5051630cfD45564")
	data, err := encoding.Hex.Decode("0x000000000000000000000000000000000000000000000000000000000000004000000000000000000000000000000000000000000000000000000000000000a0000000000000000000000000000000000000000000000000000000000000002103dd86d7ce109c24ca42830ead95d5a3e991fbfd3b3e62a05b0475e18429b8cc75000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000039d9eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee000000000000000000000000000000000000000000000000000009184e72a00000000000000000")
	require.NoError(t, err)
	ephemeral, err := encoding.Hex.Decode("0x03dd86d7ce109c24ca42830ead95d5a3e991fbfd3b3e62a05b0475e18429b8cc75")
	require.NoError(t, err)

	events, err := ExtractAnnouncements([]core.Log{
		{Address: types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111"), Topics: []types.Hash{*types.MustNewHashFromHex("0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef")}, Data: make([]byte, 32)},
		{Address: announcer, Topics: []types.Hash{
			*types.MustNewHashFromHex("0x5f0eab8057630ba7676c49b4f21a0231414e79474595be8e4c432fbf6bf0f4e7"),
			*types.MustNewHashFromHex("0x0000000000000000000000000000000000000000000000000000000000000001"),
			*types.MustNewHashFromHex("0x000000000000000000000000e3328202c4d69efe7847cb1d9a3ad669ab8b2796"),
			*types.MustNewHashFromHex("0x000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d52"),
		}, Data: data},
	})
	require.NoError(t, err)
	require.Len(t, events, 1)
	require.True(t, events[0].Contract.Equal(announcer))
	require.Zero(t, events[0].SchemeID.Cmp(big.NewInt(SchemeIDSECP256k1)))
	require.True(t, events[0].StealthAddress.Equal(types.MustNewAddressFromHex("0xE3328202C4d69EfE7847CB1D9A3aD669ab8B2796")))
	require.True(t, events[0].Caller.Equal(types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")))
	require.Equal(t, ephemeral, events[0].EphemeralPubKey)

	m, err := DecodeMetadata(events[0].Metadata)
	require.NoError(t, err)
	require.Equal(t, byte(0xd9), m.ViewTag)
	require.Equal(t, NativeSelector(), m.Selector)
	require.True(t, m.Token.Equal(NativeToken()))
	require.Zero(t, m.Amount.Cmp(big.NewInt(10_000_000_000_000)))
}

func TestExtractAnnouncementsSkipsOrRejects(t *testing.T) {
	announcer := types.MustNewAddressFromHex("0x55649E01B5Df198D18D95b5cc5051630cfD45564")
	topic := types.MustNewHashFromHex("0x5f0eab8057630ba7676c49b4f21a0231414e79474595be8e4c432fbf6bf0f4e7")
	word := types.MustNewHashFromHex("0x0000000000000000000000000000000000000000000000000000000000000001")
	dirty := types.MustNewHashFromHex("0xff00000000000000000000000000000000000000000000000000000000000001")

	events, err := ExtractAnnouncements(nil)
	require.NoError(t, err)
	require.Empty(t, events)
	events, err = ExtractAnnouncements([]core.Log{{Address: announcer}, {Address: announcer, Topics: []types.Hash{{}}}, {Address: announcer, Topics: []types.Hash{*topic, *word, *word}, Data: make([]byte, 128)}})
	require.NoError(t, err)
	require.Empty(t, events)

	_, err = ExtractAnnouncements([]core.Log{{Address: announcer, Topics: []types.Hash{*topic, *word, *word, *word}, Data: make([]byte, 63)}})
	require.ErrorContains(t, err, "erc5564: extractAnnouncements: logs[0]")
	_, err = ExtractAnnouncements([]core.Log{{Address: announcer, Topics: []types.Hash{*topic, *word, *dirty, *word}, Data: make([]byte, 128)}})
	require.ErrorContains(t, err, "erc5564: extractAnnouncements: logs[0]")
}
