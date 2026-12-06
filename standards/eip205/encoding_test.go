package eip205

import (
	"bytes"
	"compress/zlib"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestABIToJSONDecodesEveryEncoding(t *testing.T) {
	abi := `[{"inputs":[{"internalType":"bytes4","name":"interfaceID","type":"bytes4"}],"name":"supportsInterface","outputs":[{"internalType":"bool","name":"","type":"bool"}],"stateMutability":"pure","type":"function"},{"inputs":[{"internalType":"bytes32","name":"node","type":"bytes32"},{"internalType":"uint256","name":"contentTypes","type":"uint256"}],"name":"ABI","outputs":[{"internalType":"uint256","name":"","type":"uint256"},{"internalType":"bytes","name":"","type":"bytes"}],"stateMutability":"view","type":"function"}]`

	plain, err := ABIToJSON(ContentTypeJSON, []byte(abi))
	require.NoError(t, err)
	require.Equal(t, abi, string(plain))

	for _, hex := range []string{
		"780185503d0f823010fd2f3733e1c7c0a671617073330c054bd204db865e35c4f0dfed15e12041ddda7befdebdf7ae2f50da7a74905de989b2d5a2b9745642066587d26d21012deef48f702d2a999fc21017a4be9868ce5b6b5a7439a9113d908dc7af578c69f8c64c98e624eb50a03c7b14a56a1476c188f52d897e1cd45e57a88c863ef99b6693f2296d6e33951836c083c8a2071f82a7bb3d6f562644d3483539f631d266551c8e79c07f841f77a6f256e462aa85a1e895edf0ce00ac97f650f2c94c2ead78031ca6acab",
		"789c85903f0f823010c5bf4b6726fc33b0695c18dcdc0c43c1236982770dbd6a88e1bbdb62b02055b75edfefdeddbdf34328d4968dc8cefec9d0a26c4e9d069189b263306b910894575f0f722d2bc80fee9367505fbc3163b5a6964d3ee20e26cb5fa7103561c6c4d8ff7b5bc392e1685996aa51dc3949db1602585bac58118a3ef97bcd2a0da3902ef07187935f26b34eebea74b30d9d153900d9cb26388cd8248add3eff7dfcc23a62b75c68d8359ad920c443bb29b8c7422b9e1ca6acab",
		"78da85903f0f823010c5bf4b6726fc33b0695c18dcdc0843c1236982d786de6988e1bbdb62b0a055b75edfefdee5bde22e141a262bb2c23f093a94eda937203251f504762d1281f2e2e7516e640df9c17dd2021aca1766d918dd91cd27dcc19ae9eb15addb706366ecffbdad2549706492956a15f54e32dc41001bc69a944631247fd3acd2700af519de7238f969b2d86437a79b6dd8acb50390bc6c83c384cdaad8edf3dfe13fac2376493c4ab4b35188977655708b95563e001ca6acab",
	} {
		compressed, err := encoding.Hex.Decode(hex)
		require.NoError(t, err)
		inflated, err := ABIToJSON(ContentTypeZlibJSON, compressed)
		require.NoError(t, err, hex[:4])
		require.Equal(t, abi, string(inflated))
	}

	for _, hex := range []string{
		"82a5646e616d6571737570706f727473496e7465726661636564747970656866756e6374696f6e66696e7075747381a3646e616d656b696e7465726661636549446474797065666279746573346c696e7465726e616c5479706566627974657334676f75747075747381a3646e616d6560647479706564626f6f6c6c696e7465726e616c5479706564626f6f6c6f73746174654d75746162696c6974796470757265a5646e616d656341424964747970656866756e6374696f6e66696e7075747382a3646e616d65646e6f6465647479706567627974657333326c696e7465726e616c547970656762797465733332a3646e616d656c636f6e74656e74547970657364747970656775696e743235366c696e7465726e616c547970656775696e74323536676f75747075747382a3646e616d656064747970656775696e743235366c696e7465726e616c547970656775696e74323536a3646e616d656064747970656562797465736c696e7465726e616c547970656562797465736f73746174654d75746162696c6974796476696577",
		"d9010082a5646e616d6571737570706f727473496e7465726661636564747970656866756e6374696f6e66696e7075747381a3d819006b696e746572666163654944d81902666279746573346c696e7465726e616c54797065d81906676f75747075747381a3d8190060d8190264626f6f6cd81907d819096f73746174654d75746162696c6974796470757265a5d8190063414249d81902d81903d8190482a3d81900646e6f6465d819026762797465733332d81907d8190ea3d819006c636f6e74656e745479706573d819026775696e74323536d81907d81910d8190882a3d8190060d81902d81910d81907d81910a3d8190060d81902656279746573d81907d81911d8190a6476696577",
	} {
		cbor, err := encoding.Hex.Decode(hex)
		require.NoError(t, err)
		decoded, err := ABIToJSON(ContentTypeCBOR, cbor)
		require.NoError(t, err, hex[:6])
		require.Equal(t, abi, string(decoded))
	}
}

func TestABIToJSONRejects(t *testing.T) {
	for _, tc := range []struct {
		contentType uint64
		hex         string
		want        error
	}{
		{ContentTypeJSON, "", ErrInvalidABI},
		{ContentTypeJSON, "5b", ErrInvalidABI},
		{ContentTypeJSON, "5b5d5d", ErrInvalidABI},
		{ContentTypeZlibJSON, "", ErrInvalidABI},
		{ContentTypeZlibJSON, "5b5d", ErrInvalidABI},
		{ContentTypeZlibJSON, "789d8b8e0500011500b9", ErrInvalidABI},
		{ContentTypeZlibJSON, "789c8b8e05000115", ErrInvalidABI},
		{ContentTypeZlibJSON, "789c8b8e0500011500ba", ErrInvalidABI},
		{ContentTypeZlibJSON, "789c8b8e0500011500b900", ErrInvalidABI},
		{ContentTypeZlibJSON, "789c8b0600005c005c", ErrInvalidABI},
		{ContentTypeCBOR, "", ErrInvalidABI},
		{ContentTypeCBOR, "a201020304", ErrInvalidABI},
		{ContentTypeCBOR, "d81900", ErrInvalidABI},
		{ContentTypeCBOR, "8000", ErrInvalidABI},
		{ContentTypeURI, "697066733a2f2f", ErrUnsupportedContentType},
		{0, "5b5d", ErrUnsupportedContentType},
		{3, "5b5d", ErrUnsupportedContentType},
		{16, "5b5d", ErrUnsupportedContentType},
	} {
		data, err := encoding.Hex.Decode(tc.hex)
		require.NoError(t, err)
		out, err := ABIToJSON(tc.contentType, data)
		require.ErrorIs(t, err, tc.want, "%d %s", tc.contentType, tc.hex)
		require.Nil(t, out)
	}
}

func TestABIToJSONBoundsInflation(t *testing.T) {
	empty, err := encoding.Hex.Decode("789c8b8e0500011500b9")
	require.NoError(t, err)
	out, err := ABIToJSON(ContentTypeZlibJSON, empty)
	require.NoError(t, err)
	require.Equal(t, "[]", string(out))

	atLimit, err := ABIFromJSON(ContentTypeZlibJSON, []byte("["+strings.Repeat(" ", maxABISize-2)+"]"))
	require.NoError(t, err)
	require.Less(t, len(atLimit), 1<<14)
	out, err = ABIToJSON(ContentTypeZlibJSON, atLimit)
	require.NoError(t, err)
	require.Len(t, out, maxABISize)

	tooLarge := []byte("[" + strings.Repeat(" ", maxABISize-1) + "]")
	refused, err := ABIFromJSON(ContentTypeZlibJSON, tooLarge)
	require.ErrorIs(t, err, ErrInvalidABI)
	require.EqualError(t, err, "eip205: invalid ABI: zlib: JSON is 4194305 bytes, past 4194304")
	require.Nil(t, refused)
	plain, err := ABIFromJSON(ContentTypeJSON, tooLarge)
	require.NoError(t, err)
	require.Len(t, plain, maxABISize+1)

	var bomb bytes.Buffer
	deflater := zlib.NewWriter(&bomb)
	_, err = deflater.Write(tooLarge)
	require.NoError(t, err)
	require.NoError(t, deflater.Close())
	out, err = ABIToJSON(ContentTypeZlibJSON, bomb.Bytes())
	require.ErrorIs(t, err, ErrInvalidABI)
	require.ErrorContains(t, err, "inflates past 4194304 bytes")
	require.Nil(t, out)
}

func TestABIFromJSON(t *testing.T) {
	abi := `[{"inputs":[{"internalType":"bytes4","name":"interfaceID","type":"bytes4"}],"name":"supportsInterface","outputs":[{"internalType":"bool","name":"","type":"bool"}],"stateMutability":"pure","type":"function"},{"inputs":[{"internalType":"bytes32","name":"node","type":"bytes32"},{"internalType":"uint256","name":"contentTypes","type":"uint256"}],"name":"ABI","outputs":[{"internalType":"uint256","name":"","type":"uint256"},{"internalType":"bytes","name":"","type":"bytes"}],"stateMutability":"view","type":"function"}]`

	plain, err := ABIFromJSON(ContentTypeJSON, []byte(abi))
	require.NoError(t, err)
	require.Equal(t, abi, string(plain))

	compressed, err := ABIFromJSON(ContentTypeZlibJSON, []byte(abi))
	require.NoError(t, err)
	require.Equal(t, "78da", encoding.Hex.Encode(compressed[:2]))
	require.Less(t, len(compressed), len(abi))
	inflated, err := ABIToJSON(ContentTypeZlibJSON, compressed)
	require.NoError(t, err)
	require.Equal(t, abi, string(inflated))

	cbor, err := ABIFromJSON(ContentTypeCBOR, []byte(abi))
	require.NoError(t, err)
	require.Equal(t, "82a5646e616d6571737570706f727473496e7465726661636564747970656866756e6374696f6e66696e7075747381a3646e616d656b696e7465726661636549446474797065666279746573346c696e7465726e616c5479706566627974657334676f75747075747381a3646e616d6560647479706564626f6f6c6c696e7465726e616c5479706564626f6f6c6f73746174654d75746162696c6974796470757265a5646e616d656341424964747970656866756e6374696f6e66696e7075747382a3646e616d65646e6f6465647479706567627974657333326c696e7465726e616c547970656762797465733332a3646e616d656c636f6e74656e74547970657364747970656775696e743235366c696e7465726e616c547970656775696e74323536676f75747075747382a3646e616d656064747970656775696e743235366c696e7465726e616c547970656775696e74323536a3646e616d656064747970656562797465736c696e7465726e616c547970656562797465736f73746174654d75746162696c6974796476696577", encoding.Hex.Encode(cbor))

	for _, tc := range []struct {
		json string
		hex  string
	}{
		{`-1`, "20"},
		{`18446744073709551615`, "1bffffffffffffffff"},
		{`18446744073709551616`, "c249010000000000000000"},
		{`-18446744073709551617`, "c349010000000000000000"},
		{`1.5`, "f93e00"},
		{`1e3`, "f963d0"},
		{`-0.0`, "f98000"},
		{`-0`, "f98000"},
		{`0`, "00"},
		{`[true,false,null]`, "83f5f4f6"},
		{`{"b":1,"a":"\u00fc","aa":[]}`, "a3616162c3bc61620162616180"},
		{` "x" `, "6178"},
	} {
		out, err := ABIFromJSON(ContentTypeCBOR, []byte(tc.json))
		require.NoError(t, err, tc.json)
		require.Equal(t, tc.hex, encoding.Hex.Encode(out), tc.json)
	}

	for _, tc := range []struct {
		contentType uint64
		json        string
		want        error
	}{
		{ContentTypeJSON, ``, ErrInvalidABI},
		{ContentTypeZlibJSON, `[`, ErrInvalidABI},
		{ContentTypeCBOR, `{"a":}`, ErrInvalidABI},
		{ContentTypeCBOR, `1e400`, ErrInvalidABI},
		{ContentTypeURI, `"ipfs://x"`, ErrUnsupportedContentType},
		{0, `[]`, ErrUnsupportedContentType},
		{5, `[]`, ErrUnsupportedContentType},
		{uint64(1) << 63, `[]`, ErrUnsupportedContentType},
	} {
		out, err := ABIFromJSON(tc.contentType, []byte(tc.json))
		require.ErrorIs(t, err, tc.want, "%d %s", tc.contentType, tc.json)
		require.Nil(t, out)
	}
}
