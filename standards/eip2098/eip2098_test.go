package eip2098

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip191"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
	"github.com/ninja-protocol-labs/go-lib-cryptography/secp256k1"
)

func TestReferenceVectors(t *testing.T) {
	key, err := types.NewPrivateKeyFromHex("0x1234567890123456789012345678901234567890123456789012345678901234")
	require.NoError(t, err)
	signer := types.MustNewAddressFromHex("0x2e988A386a799F506693793c6A5AF6B54dfAaBfB")
	require.True(t, core.PubkeyToAddress(key.PublicKey()).Equal(signer))

	for _, tc := range []struct {
		name    string
		message string
		r       string
		s       string
		v       byte
		compact string
	}{
		{
			"yParity 0",
			"Hello World",
			"0x68a020a209d3d56c46f38cc50a33f704f4a9a10a59377f8dd762ac66910e9b90",
			"0x7e865ad05c4035ab5792787d4a0297a43617ae897930a6fe4d822b8faea52064",
			27,
			"0x68a020a209d3d56c46f38cc50a33f704f4a9a10a59377f8dd762ac66910e9b907e865ad05c4035ab5792787d4a0297a43617ae897930a6fe4d822b8faea52064",
		},
		{
			"yParity 1",
			"It's a small(er) world",
			"0x9328da16089fcba9bececa81663203989f2df5fe1faa6291a45381c81bd17f76",
			"0x139c6d6b623b42da56557e5e734a43dc83345ddfadec52cbe24d0cc64f550793",
			28,
			"0x9328da16089fcba9bececa81663203989f2df5fe1faa6291a45381c81bd17f76939c6d6b623b42da56557e5e734a43dc83345ddfadec52cbe24d0cc64f550793",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			hash := eip191.Hash([]byte(tc.message))
			sig, err := key.Sign(hash)
			require.NoError(t, err)
			require.Equal(t, tc.r, encoding.Hex.EncodePrefixed(sig.Bytes()[:32]))
			require.Equal(t, tc.s, encoding.Hex.EncodePrefixed(sig.Bytes()[32:64]))
			require.Equal(t, tc.v, sig.LegacyBytes()[64])

			compact, err := Compact(sig)
			require.NoError(t, err)
			require.Equal(t, tc.compact, encoding.Hex.EncodePrefixed(compact))

			legacy, err := encoding.Hex.Decode(tc.r + tc.s[2:] + encoding.Hex.Encode([]byte{tc.v}))
			require.NoError(t, err)
			fromLegacy, err := ToCompact(legacy)
			require.NoError(t, err)
			require.Equal(t, compact, fromLegacy)

			expanded, err := Expand(compact)
			require.NoError(t, err)
			require.True(t, expanded.Equal(sig))
			pub, err := expanded.ECRecover(hash)
			require.NoError(t, err)
			require.True(t, core.PubkeyToAddress(pub).Equal(signer))

			back, err := FromCompact(compact)
			require.NoError(t, err)
			require.Equal(t, legacy, back)
		})
	}
}

func TestToCompactAcceptsBothRecoveryIDForms(t *testing.T) {
	key, err := types.NewPrivateKeyFromHex("0x1234567890123456789012345678901234567890123456789012345678901234")
	require.NoError(t, err)
	sig, err := key.Sign(eip191.Hash([]byte("It's a small(er) world")))
	require.NoError(t, err)

	fromRaw, err := ToCompact(sig.Bytes())
	require.NoError(t, err)
	fromLegacy, err := ToCompact(sig.LegacyBytes())
	require.NoError(t, err)
	require.Equal(t, fromRaw, fromLegacy)
}

func TestToCompactDoesNotModifyInput(t *testing.T) {
	key, err := types.NewPrivateKeyFromHex("0x1234567890123456789012345678901234567890123456789012345678901234")
	require.NoError(t, err)
	sig, err := key.Sign(eip191.Hash([]byte("Hello World")))
	require.NoError(t, err)
	legacy := sig.LegacyBytes()
	before := append([]byte{}, legacy...)

	_, err = ToCompact(legacy)
	require.NoError(t, err)
	require.Equal(t, before, legacy)
}

func TestRejectsWrongLength(t *testing.T) {
	for _, n := range []int{0, 63, 65} {
		_, err := Expand(make([]byte, n))
		require.ErrorIs(t, err, ErrInvalidLength)
		_, err = FromCompact(make([]byte, n))
		require.ErrorIs(t, err, ErrInvalidLength)
	}
	for _, n := range []int{0, 64, 66} {
		_, err := ToCompact(make([]byte, n))
		require.ErrorIs(t, err, ErrInvalidLength)
	}
}

func TestToCompactRejectsUnknownRecoveryID(t *testing.T) {
	key, err := types.NewPrivateKeyFromHex("0x1234567890123456789012345678901234567890123456789012345678901234")
	require.NoError(t, err)
	sig, err := key.Sign(eip191.Hash([]byte("Hello World")))
	require.NoError(t, err)

	for _, v := range []byte{2, 3, 26, 29, 35} {
		raw := sig.Bytes()
		raw[64] = v
		_, err := ToCompact(raw)
		require.ErrorIs(t, err, ErrInvalidRecoveryID, "v %d", v)
	}
}

func TestCompactRejectsHighS(t *testing.T) {
	key, err := types.NewPrivateKeyFromHex("0x1234567890123456789012345678901234567890123456789012345678901234")
	require.NoError(t, err)
	sig, err := key.Sign(eip191.Hash([]byte("Hello World")))
	require.NoError(t, err)
	order := secp256k1.Order()
	n := new(big.Int).SetBytes(order[:])
	half := secp256k1.HalfOrder()

	for _, tc := range []struct {
		name string
		s    *big.Int
	}{
		{"malleated n-s, top bit set", new(big.Int).Sub(n, sig.S())},
		{"just above n/2, top bit clear", new(big.Int).Add(new(big.Int).SetBytes(half[:]), big.NewInt(1))},
	} {
		t.Run(tc.name, func(t *testing.T) {
			raw := sig.Bytes()
			tc.s.FillBytes(raw[32:64])
			high, err := types.NewSignatureFromBytes(raw)
			require.NoError(t, err)

			_, err = Compact(high)
			require.ErrorIs(t, err, ErrHighS)
			_, err = ToCompact(raw)
			require.ErrorIs(t, err, ErrHighS)
		})
	}
}

func TestCompactAcceptsSAtHalfOrder(t *testing.T) {
	key, err := types.NewPrivateKeyFromHex("0x1234567890123456789012345678901234567890123456789012345678901234")
	require.NoError(t, err)
	sig, err := key.Sign(eip191.Hash([]byte("Hello World")))
	require.NoError(t, err)
	raw := sig.Bytes()
	half := secp256k1.HalfOrder()
	copy(raw[32:64], half[:])
	edge, err := types.NewSignatureFromBytes(raw)
	require.NoError(t, err)

	compact, err := Compact(edge)
	require.NoError(t, err)
	require.Zero(t, compact[32]&0x80)
}

func TestCompactRejectsNil(t *testing.T) {
	for _, empty := range []*types.Signature{nil, {}} {
		_, err := Compact(empty)
		require.EqualError(t, err, "eip2098: compact: signature is nil or empty")
	}
}

func TestIsCompact(t *testing.T) {
	require.True(t, IsCompact(make([]byte, 64)))
	require.False(t, IsCompact(make([]byte, 65)))
	require.False(t, IsCompact(nil))
}
