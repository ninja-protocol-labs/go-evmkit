package erc5564

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestScopeLiftGoldens(t *testing.T) {
	spending, err := types.NewPrivateKeyFromHex("0x0363721eb9e981558c748b824cb32a840da2b3e8957c2fc3bcb8d9c86cb87456")
	require.NoError(t, err)
	viewing, err := types.NewPrivateKeyFromHex("0xb52a0555f6a8663d89f00365893b1ef9e38eaf2e8bc48a63319c9ea5cb4a27c5")
	require.NoError(t, err)
	ephemeral, err := types.NewPrivateKeyFromHex("0x6c1b3e3bd3a6f1b2c8f3a5d4e7c9b1a2d3e4f5a6b7c8d9e0f1a2b3c4d5e6f708")
	require.NoError(t, err)

	tests := []struct {
		name       string
		uri        string
		viewing    *types.PrivateKey
		address    string
		ephemeral  string
		viewTag    byte
		stealthKey string
	}{
		{
			name:       "spending and viewing keys",
			uri:        "st:eth:0x033404e82cd2a92321d51e13064ec13a0fb0192a9fdaaca1cfb47b37bd27ec13970390ad5eca026c05ab5cf4d620a2ac65241b11df004ddca360e954db1b26e3846e",
			viewing:    viewing,
			address:    "0x72D36c03d29929f81853e273670f82C40576A102",
			ephemeral:  "02933d18d41b548ffce97a275c9fc8f4d9eb4deddec9f3286c39f1545e3c04c497",
			viewTag:    0xbc,
			stealthKey: "0xc017b0ce85fcb291720062f4a05786b6f5ec09b679b868369afe19560da03a11",
		},
		{
			name:       "single key",
			uri:        "st:eth:0x033404e82cd2a92321d51e13064ec13a0fb0192a9fdaaca1cfb47b37bd27ec1397",
			viewing:    spending,
			address:    "0x0aBb64E56B06Cca403AB37E9D89196b190087bDf",
			ephemeral:  "02933d18d41b548ffce97a275c9fc8f4d9eb4deddec9f3286c39f1545e3c04c497",
			viewTag:    0x97,
			stealthKey: "0x9af55b62a67d918e8ba7ca823d85e6a797950885f739427576af5bb163f47e2a",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			meta, err := ParseMetaAddress(tc.uri)
			require.NoError(t, err)
			require.Equal(t, tc.uri, meta.URI("eth"))
			require.True(t, meta.Spending.Equal(spending.PublicKey()))
			require.True(t, meta.Viewing.Equal(tc.viewing.PublicKey()))

			sa, err := DeriveStealthAddress(meta, ephemeral)
			require.NoError(t, err)
			require.True(t, sa.Address.Equal(types.MustNewAddressFromHex(tc.address)))
			require.Equal(t, tc.ephemeral, sa.EphemeralPublicKey.String())
			require.Equal(t, tc.viewTag, sa.ViewTag)

			ok, err := CheckStealthAddress(sa.Address, sa.EphemeralPublicKey, tc.viewing, meta.Spending)
			require.NoError(t, err)
			require.True(t, ok)

			key, err := ComputeStealthKey(sa.Address, sa.EphemeralPublicKey, tc.viewing, spending)
			require.NoError(t, err)
			want, err := types.NewPrivateKeyFromHex(tc.stealthKey)
			require.NoError(t, err)
			require.True(t, key.Equal(want))
			require.True(t, core.PubkeyToAddress(key.PublicKey()).Equal(sa.Address))

			metadata, err := EncodeMetadata(NewNativeMetadata(sa.ViewTag, big.NewInt(1)))
			require.NoError(t, err)
			ev := NewAnnouncementEvent(types.MustNewAddressFromHex("0x55649E01B5Df198D18D95b5cc5051630cfD45564"), big.NewInt(SchemeIDSECP256k1), sa.Address, types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111"), sa.EphemeralPublicKey.Bytes(), metadata)
			ok, err = CheckAnnouncement(ev, tc.viewing, meta.Spending)
			require.NoError(t, err)
			require.True(t, ok)
		})
	}
}

func TestStealthRoundTripWithFreshKeys(t *testing.T) {
	for range 20 {
		spending, err := types.GeneratePrivateKey()
		require.NoError(t, err)
		viewing, err := types.GeneratePrivateKey()
		require.NoError(t, err)
		stranger, err := types.GeneratePrivateKey()
		require.NoError(t, err)
		meta := NewMetaAddress(spending.PublicKey(), viewing.PublicKey())

		sa, err := GenerateStealthAddress(meta)
		require.NoError(t, err)

		ok, err := CheckStealthAddress(sa.Address, sa.EphemeralPublicKey, viewing, spending.PublicKey())
		require.NoError(t, err)
		require.True(t, ok)
		ok, err = CheckStealthAddress(sa.Address, sa.EphemeralPublicKey, stranger, spending.PublicKey())
		require.NoError(t, err)
		require.False(t, ok)
		ok, err = CheckStealthAddress(sa.Address, sa.EphemeralPublicKey, viewing, stranger.PublicKey())
		require.NoError(t, err)
		require.False(t, ok)

		key, err := ComputeStealthKey(sa.Address, sa.EphemeralPublicKey, viewing, spending)
		require.NoError(t, err)
		require.True(t, core.PubkeyToAddress(key.PublicKey()).Equal(sa.Address))

		_, err = ComputeStealthKey(sa.Address, sa.EphemeralPublicKey, viewing, stranger)
		require.ErrorIs(t, err, ErrStealthAddressMismatch)
	}
}

func TestCheckAnnouncementRejects(t *testing.T) {
	spending, err := types.NewPrivateKeyFromHex("0x0363721eb9e981558c748b824cb32a840da2b3e8957c2fc3bcb8d9c86cb87456")
	require.NoError(t, err)
	viewing, err := types.NewPrivateKeyFromHex("0xb52a0555f6a8663d89f00365893b1ef9e38eaf2e8bc48a63319c9ea5cb4a27c5")
	require.NoError(t, err)
	ephemeral, err := types.NewPrivateKeyFromHex("0x6c1b3e3bd3a6f1b2c8f3a5d4e7c9b1a2d3e4f5a6b7c8d9e0f1a2b3c4d5e6f708")
	require.NoError(t, err)
	sa, err := DeriveStealthAddress(NewMetaAddress(spending.PublicKey(), viewing.PublicKey()), ephemeral)
	require.NoError(t, err)
	announcer := types.MustNewAddressFromHex("0x55649E01B5Df198D18D95b5cc5051630cfD45564")
	caller := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	other := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")

	tests := []struct {
		name string
		ev   *AnnouncementEvent
	}{
		{"nil event", nil},
		{"nil scheme", NewAnnouncementEvent(announcer, nil, sa.Address, caller, sa.EphemeralPublicKey.Bytes(), []byte{sa.ViewTag})},
		{"scheme 2", NewAnnouncementEvent(announcer, big.NewInt(2), sa.Address, caller, sa.EphemeralPublicKey.Bytes(), []byte{sa.ViewTag})},
		{"huge scheme", NewAnnouncementEvent(announcer, new(big.Int).Lsh(big.NewInt(1), 200), sa.Address, caller, sa.EphemeralPublicKey.Bytes(), []byte{sa.ViewTag})},
		{"nil stealth address", NewAnnouncementEvent(announcer, big.NewInt(1), nil, caller, sa.EphemeralPublicKey.Bytes(), []byte{sa.ViewTag})},
		{"empty metadata", NewAnnouncementEvent(announcer, big.NewInt(1), sa.Address, caller, sa.EphemeralPublicKey.Bytes(), nil)},
		{"wrong view tag", NewAnnouncementEvent(announcer, big.NewInt(1), sa.Address, caller, sa.EphemeralPublicKey.Bytes(), []byte{sa.ViewTag ^ 0xff})},
		{"other stealth address", NewAnnouncementEvent(announcer, big.NewInt(1), other, caller, sa.EphemeralPublicKey.Bytes(), []byte{sa.ViewTag})},
		{"malformed ephemeral key", NewAnnouncementEvent(announcer, big.NewInt(1), sa.Address, caller, []byte{0x02, 0x01}, []byte{sa.ViewTag})},
		{"uncompressed off-curve key", NewAnnouncementEvent(announcer, big.NewInt(1), sa.Address, caller, make([]byte, 65), []byte{sa.ViewTag})},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ok, err := CheckAnnouncement(tc.ev, viewing, spending.PublicKey())
			require.NoError(t, err)
			require.False(t, ok)
		})
	}

	ok, err := CheckAnnouncement(NewAnnouncementEvent(announcer, big.NewInt(1), sa.Address, caller, sa.EphemeralPublicKey.BytesUncompressed(), []byte{sa.ViewTag}), viewing, spending.PublicKey())
	require.NoError(t, err)
	require.True(t, ok)

	genuine := NewAnnouncementEvent(announcer, big.NewInt(1), sa.Address, caller, sa.EphemeralPublicKey.Bytes(), []byte{sa.ViewTag})
	_, err = CheckAnnouncement(genuine, new(types.PrivateKey), spending.PublicKey())
	require.Error(t, err)
	_, err = CheckAnnouncement(genuine, viewing, new(types.PublicKey))
	require.Error(t, err)
}

func TestStealthRejectsUnsetInputs(t *testing.T) {
	spending, err := types.GeneratePrivateKey()
	require.NoError(t, err)
	viewing, err := types.GeneratePrivateKey()
	require.NoError(t, err)
	meta := NewMetaAddress(spending.PublicKey(), viewing.PublicKey())
	sa, err := GenerateStealthAddress(meta)
	require.NoError(t, err)

	_, err = GenerateStealthAddress(nil)
	require.ErrorIs(t, err, ErrInvalidMetaAddress)
	_, err = GenerateStealthAddress(NewMetaAddress(new(types.PublicKey), viewing.PublicKey()))
	require.ErrorIs(t, err, ErrInvalidMetaAddress)
	_, err = GenerateStealthAddress(NewMetaAddress(spending.PublicKey(), new(types.PublicKey)))
	require.ErrorIs(t, err, ErrInvalidMetaAddress)
	_, err = DeriveStealthAddress(meta, new(types.PrivateKey))
	require.Error(t, err)

	_, err = CheckStealthAddress(nil, sa.EphemeralPublicKey, viewing, spending.PublicKey())
	require.Error(t, err)
	_, err = CheckStealthAddress(sa.Address, new(types.PublicKey), viewing, spending.PublicKey())
	require.Error(t, err)
	_, err = CheckStealthAddress(sa.Address, sa.EphemeralPublicKey, new(types.PrivateKey), spending.PublicKey())
	require.Error(t, err)
	_, err = CheckStealthAddress(sa.Address, sa.EphemeralPublicKey, viewing, new(types.PublicKey))
	require.Error(t, err)

	_, err = ComputeStealthKey(nil, sa.EphemeralPublicKey, viewing, spending)
	require.Error(t, err)
	_, err = ComputeStealthKey(sa.Address, new(types.PublicKey), viewing, spending)
	require.Error(t, err)
	_, err = ComputeStealthKey(sa.Address, sa.EphemeralPublicKey, new(types.PrivateKey), spending)
	require.Error(t, err)
	_, err = ComputeStealthKey(sa.Address, sa.EphemeralPublicKey, viewing, new(types.PrivateKey))
	require.Error(t, err)
}
