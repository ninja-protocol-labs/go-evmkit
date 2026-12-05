package erc7739

import (
	"encoding/binary"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// go test -run '^$' -fuzz '^FuzzDecodeTypedDataSignatureNeverPanics$' -fuzztime=10s ./standards/erc7739
func FuzzDecodeTypedDataSignatureNeverPanics(f *testing.F) {
	f.Add([]byte{})
	f.Add(make([]byte, 66))
	f.Add(append(make([]byte, 68), 0x00, 0x02))

	f.Fuzz(func(t *testing.T, data []byte) {
		sig, err := DecodeTypedDataSignature(data)
		if err != nil {
			require.Nil(t, sig)
			return
		}
		require.GreaterOrEqual(t, len(data), 66)
		descrLen := int(binary.BigEndian.Uint16(data[len(data)-2:]))
		require.Len(t, sig.ContentsDescription, descrLen)
		require.Len(t, sig.Signature, len(data)-66-descrLen)
	})
}

// go test -run '^$' -fuzz '^FuzzTypedDataSignatureRoundTrips$' -fuzztime=10s ./standards/erc7739
func FuzzTypedDataSignatureRoundTrips(f *testing.F) {
	f.Add([]byte{0xaa}, []byte{0x01}, []byte{0x02}, "Mail(address to)")
	f.Add([]byte{}, []byte{}, []byte{}, "Asset(address a)Order(Asset a)Order")
	f.Add(make([]byte, 65), make([]byte, 32), make([]byte, 32), "X(bytes b)")

	f.Fuzz(func(t *testing.T, signature, separator, contents []byte, descr string) {
		sig := NewTypedDataSignature(signature, [32]byte(append(separator, make([]byte, 32)...)[:32]), [32]byte(append(contents, make([]byte, 32)...)[:32]), descr)
		encoded, err := sig.Encode()
		if err != nil {
			require.Nil(t, encoded)
			return
		}
		decoded, err := DecodeTypedDataSignature(encoded)
		require.NoError(t, err)
		require.Equal(t, sig.AppDomainSeparator, decoded.AppDomainSeparator)
		require.Equal(t, sig.Contents, decoded.Contents)
		require.Equal(t, sig.ContentsDescription, decoded.ContentsDescription)
		require.Equal(t, string(signature), string(decoded.Signature))
	})
}

// go test -run '^$' -fuzz '^FuzzParseContentsDescription$' -fuzztime=10s ./standards/erc7739
func FuzzParseContentsDescription(f *testing.F) {
	f.Add("Mail(address to,string contents)")
	f.Add("Asset(address token,uint256 id)Order(Asset asset,uint256 amount)Order")
	f.Add("mail(address to)")
	f.Add("A(uint256 a)B")

	f.Fuzz(func(t *testing.T, descr string) {
		desc, err := ParseContentsDescription(descr)
		if err != nil {
			require.Nil(t, desc)
			require.ErrorIs(t, err, ErrInvalidContentsDescription)
			return
		}
		require.NotEmpty(t, desc.Name)
		require.False(t, strings.ContainsAny(desc.Name, ", ()\x00"))
		require.False(t, desc.Name[0] >= 'a' && desc.Name[0] <= 'z')

		encoded, err := desc.Encode()
		require.NoError(t, err)
		again, err := ParseContentsDescription(encoded)
		require.NoError(t, err)
		require.Equal(t, desc, again)

		_, err = TypedDataSignTypehash(desc)
		require.NoError(t, err)
	})
}
