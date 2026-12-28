package erc7739

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestConstants(t *testing.T) {
	require.Equal(t, "0x7739773977397739773977397739773977397739773977397739773977397739", encoding.Hex.EncodePrefixed(supportHash[:]))
	require.Equal(t, "0x77390001", encoding.Hex.EncodePrefixed(supportMagic[:]))
	require.Equal(t, "0x983e65e5148e570cd828ead231ee759a8d7958721a768f93bc4483ba005c32de", encoding.Hex.EncodePrefixed(personalSignTypehash[:]))
}

func TestConstantsReturnCopies(t *testing.T) {
	supportHashCopy := SupportHash()
	supportHashCopy[0] ^= 0xff
	require.NotEqual(t, supportHashCopy, SupportHash())
	supportMagicCopy := SupportMagic()
	supportMagicCopy[0] ^= 0xff
	require.NotEqual(t, supportMagicCopy, SupportMagic())
	personalSignTypehashCopy := PersonalSignTypehash()
	personalSignTypehashCopy[0] ^= 0xff
	require.NotEqual(t, personalSignTypehashCopy, PersonalSignTypehash())
}
