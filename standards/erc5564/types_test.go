package erc5564

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestParseMetaAddressForms(t *testing.T) {
	both := "0x033404e82cd2a92321d51e13064ec13a0fb0192a9fdaaca1cfb47b37bd27ec13970390ad5eca026c05ab5cf4d620a2ac65241b11df004ddca360e954db1b26e3846e"

	tests := []struct {
		name string
		in   string
	}{
		{"eth uri", "st:eth:" + both},
		{"base uri", "st:base:" + both},
		{"bare hex", both},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			m, err := ParseMetaAddress(tc.in)
			require.NoError(t, err)
			require.Equal(t, "033404e82cd2a92321d51e13064ec13a0fb0192a9fdaaca1cfb47b37bd27ec1397", m.Spending.String())
			require.Equal(t, "0390ad5eca026c05ab5cf4d620a2ac65241b11df004ddca360e954db1b26e3846e", m.Viewing.String())
			require.Equal(t, both, encoding.Hex.EncodePrefixed(m.Bytes()))
			require.Equal(t, "st:oeth:"+both, m.URI("oeth"))
		})
	}
}

func TestMetaAddressSingleKey(t *testing.T) {
	m, err := ParseMetaAddress("st:eth:0x033404e82cd2a92321d51e13064ec13a0fb0192a9fdaaca1cfb47b37bd27ec1397")
	require.NoError(t, err)
	require.True(t, m.Spending.Equal(m.Viewing))
	require.Len(t, m.Bytes(), types.PublicKeyCompressedLength)

	same, err := NewMetaAddressFromBytes(append(m.Spending.Bytes(), m.Spending.Bytes()...))
	require.NoError(t, err)
	require.Len(t, same.Bytes(), types.PublicKeyCompressedLength)
}

func TestParseMetaAddressRejects(t *testing.T) {
	key := "033404e82cd2a92321d51e13064ec13a0fb0192a9fdaaca1cfb47b37bd27ec1397"
	uncompressed := "0479be667ef9dcbbac55a06295ce870b07029bfcdb2dce28d959f2815b16f81798483ada7726a3c4655da4fbfc0e1108a8fd17b448a68554199c47d08ffb10d4b8"

	tests := []struct {
		name string
		in   string
	}{
		{"empty", ""},
		{"no 0x", key},
		{"st without chain", "st::0x" + key},
		{"st with two parts", "st:0x" + key},
		{"st with four parts", "st:eth:x:0x" + key},
		{"bad hex", "st:eth:0xzz"},
		{"empty keys", "st:eth:0x"},
		{"34 bytes", "st:eth:0x" + key + "00"},
		{"uncompressed key", "st:eth:0x" + uncompressed},
		{"two uncompressed keys", "st:eth:0x" + uncompressed + uncompressed},
		{"spending off curve", "st:eth:0x02" + "0000000000000000000000000000000000000000000000000000000000000000" + key},
		{"viewing bad prefix", "st:eth:0x" + key + "05" + key[2:]},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := ParseMetaAddress(tc.in)
			require.ErrorIs(t, err, ErrInvalidMetaAddress)
		})
	}
}

func TestAnnounceRequestValidate(t *testing.T) {
	announcer := types.MustNewAddressFromHex("0x55649E01B5Df198D18D95b5cc5051630cfD45564")
	stealth := types.MustNewAddressFromHex("0x72D36c03d29929f81853e273670f82C40576A102")

	tests := []struct {
		name string
		req  *AnnounceRequest
	}{
		{"nil", nil},
		{"nil contract", NewAnnounceRequest(nil, big.NewInt(1), stealth, nil, []byte{1})},
		{"nil scheme", NewAnnounceRequest(announcer, nil, stealth, nil, []byte{1})},
		{"negative scheme", NewAnnounceRequest(announcer, big.NewInt(-1), stealth, nil, []byte{1})},
		{"scheme above uint256", NewAnnounceRequest(announcer, new(big.Int).Lsh(big.NewInt(1), 256), stealth, nil, []byte{1})},
		{"nil stealth address", NewAnnounceRequest(announcer, big.NewInt(1), nil, nil, []byte{1})},
		{"no view tag", NewAnnounceRequest(announcer, big.NewInt(1), stealth, nil, nil)},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.req.Validate(), bind.ErrInvalidRequest)
		})
	}

	require.NoError(t, NewAnnounceRequest(announcer, big.NewInt(0), stealth, nil, []byte{1}).Validate())
}

func TestConstantsReturnCopies(t *testing.T) {
	nativeSelectorCopy := NativeSelector()
	nativeSelectorCopy[0] ^= 0xff
	require.NotEqual(t, nativeSelectorCopy, NativeSelector())
	nativeTokenCopy := NativeToken()
	*nativeTokenCopy = types.Address{}
	require.NotEqual(t, nativeTokenCopy.String(), NativeToken().String())
}
