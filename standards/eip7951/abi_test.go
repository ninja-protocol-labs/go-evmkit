package eip7951

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
	"github.com/ninja-protocol-labs/go-lib-cryptography/secp256r1"
)

func TestConstants(t *testing.T) {
	require.Equal(t, "0x0000000000000000000000000000000000000100", Address().String())
	require.Equal(t, 6900, Gas)
	require.Equal(t, 3450, RIP7212Gas)
	require.Equal(t, 160, InputLength)
	require.Equal(t, "0xffffffff00000001000000000000000000000000ffffffffffffffffffffffff", encoding.Hex.EncodePrefixed(fieldModulus[:]))
	order := secp256r1.Order()
	require.Equal(t, "0xffffffff00000000ffffffffffffffffbce6faada7179e84f3b9cac2fc632551", encoding.Hex.EncodePrefixed(order[:]))
}

func TestSupportInputIsAValidVector(t *testing.T) {
	data, err := encoding.Hex.Decode(supportInput)
	require.NoError(t, err)
	require.Len(t, data, InputLength)
	in, err := DecodeInput(data)
	require.NoError(t, err)
	require.NoError(t, in.Validate())
	require.True(t, in.VerifyOffchain())
}

func TestDecodeVerify(t *testing.T) {
	valid, err := DecodeVerify(append(make([]byte, 31), 0x01))
	require.NoError(t, err)
	require.True(t, valid)

	valid, err = DecodeVerify(nil)
	require.NoError(t, err)
	require.False(t, valid)
	valid, err = DecodeVerify([]byte{})
	require.NoError(t, err)
	require.False(t, valid)

	for _, data := range [][]byte{
		make([]byte, 32),
		append(make([]byte, 31), 0x02),
		append([]byte{0x01}, make([]byte, 31)...),
		append(make([]byte, 30), 0x00, 0x01)[:31],
		append(make([]byte, 32), 0x01),
		{0x01},
	} {
		valid, err := DecodeVerify(data)
		require.ErrorIs(t, err, ErrUnexpectedOutput, "0x%x", data)
		require.ErrorContains(t, err, "eip7951: decodeVerify: ")
		require.False(t, valid)
	}
}

func TestConstantsReturnCopies(t *testing.T) {
	addressCopy := Address()
	*addressCopy = types.Address{}
	require.NotEqual(t, addressCopy.String(), Address().String())
	fieldModulusCopy := FieldModulus()
	fieldModulusCopy[0] ^= 0xff
	require.NotEqual(t, fieldModulusCopy, FieldModulus())
}
