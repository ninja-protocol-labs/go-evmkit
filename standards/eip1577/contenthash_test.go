package eip1577

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestSpecExamples(t *testing.T) {
	ipfs, err := encoding.Hex.Decode("0xe3010170122029f2d17be6139079dc48696d1f582a8530eb9805b561eda517e22a892c7e3f1f")
	require.NoError(t, err)
	split, err := SplitContenthash(ipfs)
	require.NoError(t, err)
	require.Equal(t, CodecIPFS, split.Codec)
	require.Equal(t, &CID{Version: 1, ContentType: ContentTypeDagPB, HashFunction: HashSHA2256, Digest: ipfs[6:]}, split.CID)
	require.Equal(t, "29f2d17be6139079dc48696d1f582a8530eb9805b561eda517e22a892c7e3f1f", encoding.Hex.Encode(split.CID.Digest))
	require.Equal(t, ipfs, split.Bytes())
	text, err := FormatContenthash(ipfs)
	require.NoError(t, err)
	require.Equal(t, "ipfs://QmRAQB6YaCyidP37UdDnjFY5vQuiBrcqdyoW1CuDgwxkD4", text)
	parsed, err := ParseContenthash(text)
	require.NoError(t, err)
	require.Equal(t, ipfs, parsed)

	swarm, err := encoding.Hex.Decode("0xe40101fa011b20d1de9994b4d039f6548d191eb26786769f580809256b4685ef316805265ea162")
	require.NoError(t, err)
	split, err = SplitContenthash(swarm)
	require.NoError(t, err)
	require.Equal(t, CodecSwarm, split.Codec)
	require.Equal(t, &CID{Version: 1, ContentType: ContentTypeSwarmManifest, HashFunction: HashKeccak256, Digest: swarm[7:]}, split.CID)
	require.Equal(t, swarm, split.Bytes())
	text, err = FormatContenthash(swarm)
	require.NoError(t, err)
	require.Equal(t, "bzz://d1de9994b4d039f6548d191eb26786769f580809256b4685ef316805265ea162", text)
	parsed, err = ParseContenthash(text)
	require.NoError(t, err)
	require.Equal(t, swarm, parsed)
}

func TestMainnetContenthashes(t *testing.T) {
	vitalik, err := encoding.Hex.Decode("0xe301017012207fabe64745b67ef4ac6c186489bbece85baa91c991ec2bb4ebf41b8adaafcdd2")
	require.NoError(t, err)
	text, err := FormatContenthash(vitalik)
	require.NoError(t, err)
	require.Equal(t, "ipfs://QmWw2WsxasK1C5bBfzoAscCBgsoDWAhy5BHp7AwtCZ7PhT", text)

	ens, err := encoding.Hex.Decode("0xe40101fa011b209f8606d0ed1fe88ff9747c4524a7d79f75f430a0ca11947174f342b09fbb9e2b")
	require.NoError(t, err)
	text, err = FormatContenthash(ens)
	require.NoError(t, err)
	require.Equal(t, "bzz://9f8606d0ed1fe88ff9747c4524a7d79f75f430a0ca11947174f342b09fbb9e2b", text)

	uniswap, err := encoding.Hex.Decode("0xe5010170000f6170702e756e69737761702e6f7267")
	require.NoError(t, err)
	split, err := SplitContenthash(uniswap)
	require.NoError(t, err)
	require.Equal(t, uint64(0xe5), split.Codec)
	require.Nil(t, split.CID)
	require.Equal(t, "app.uniswap.org", string(split.Value[4:]))
	require.Equal(t, uniswap, split.Bytes())
	text, err = FormatContenthash(uniswap)
	require.ErrorIs(t, err, ErrUnsupportedCodec)
	require.Empty(t, text)
}

func TestIPFSCIDv1Forms(t *testing.T) {
	dagPB, err := encoding.Hex.Decode("0xe3010170122029f2d17be6139079dc48696d1f582a8530eb9805b561eda517e22a892c7e3f1f")
	require.NoError(t, err)
	base32, err := ParseContenthash("ipfs://bafybeibj6lixxzqtsb45ysdjnupvqkufgdvzqbnvmhw2kf7cfkesy7r7d4")
	require.NoError(t, err)
	require.Equal(t, dagPB, base32)
	base58, err := ParseContenthash("ipfs://zdj7WYFeYXcRgTKW6M3DNBQbdNeYd79uQ2yWJD2g1HtWPXeNz")
	require.NoError(t, err)
	require.Equal(t, dagPB, base58)

	raw, err := encoding.Hex.Decode("0xe3010155122029f2d17be6139079dc48696d1f582a8530eb9805b561eda517e22a892c7e3f1f")
	require.NoError(t, err)
	text, err := FormatContenthash(raw)
	require.NoError(t, err)
	require.Equal(t, "ipfs://bafkreibj6lixxzqtsb45ysdjnupvqkufgdvzqbnvmhw2kf7cfkesy7r7d4", text)
	parsed, err := ParseContenthash(text)
	require.NoError(t, err)
	require.Equal(t, raw, parsed)
}

func TestSplitContenthashRejects(t *testing.T) {
	for _, hex := range []string{
		"",
		"e3",
		"80",
		"8000",
		"e381000170122029f2d17be6139079dc48696d1f582a8530eb9805b561eda517e22a892c7e3f1f",
		"ffffffffffffffffff01",
		"e301",
		"e30100",
		"e3010270122029f2d17be6139079dc48696d1f582a8530eb9805b561eda517e22a892c7e3f1f",
		"e3018100017012",
		"e301017012",
		"e3010170122029f2d17be6139079dc48696d1f582a8530eb9805b561eda517e22a892c7e3f1f00",
		"e3010170122029f2d17be6139079dc48696d1f582a8530eb9805b561eda517e22a892c7e3f",
		"e40101fa011b21d1de9994b4d039f6548d191eb26786769f580809256b4685ef316805265ea162",
	} {
		data, err := encoding.Hex.Decode(hex)
		require.NoError(t, err)
		split, err := SplitContenthash(data)
		require.ErrorIs(t, err, ErrInvalidContenthash, hex)
		require.Nil(t, split)
		text, err := FormatContenthash(data)
		require.ErrorIs(t, err, ErrInvalidContenthash, hex)
		require.Empty(t, text)
	}
}

func TestFormatContenthashRejectsSwarmWithoutAManifest(t *testing.T) {
	sha256Swarm, err := encoding.Hex.Decode("0xe40101fa01122029f2d17be6139079dc48696d1f582a8530eb9805b561eda517e22a892c7e3f1f")
	require.NoError(t, err)
	_, err = SplitContenthash(sha256Swarm)
	require.NoError(t, err)
	text, err := FormatContenthash(sha256Swarm)
	require.ErrorIs(t, err, ErrUnsupportedCodec)
	require.Empty(t, text)

	for _, hex := range []string{"0x01", "0x00", "0xbc03"} {
		data, err := encoding.Hex.Decode(hex)
		require.NoError(t, err)
		_, err = FormatContenthash(data)
		require.ErrorIs(t, err, ErrUnsupportedCodec, hex)
	}
}

func TestParseContenthashRejects(t *testing.T) {
	for _, uri := range []string{
		"ipfs://QmRAQB6YaCyidP37UdDnjFY5vQuiBrcqdyoW1CuDgwxk0",
		"ipfs://QmRAQB6YaCyidP37UdDnjFY5vQuiBrcqdyoW1CuDgwxkD",
		"ipfs://BAFYBEIBJ6LIXXZQTSB45YSDJNUPVQKUFGDVZQBNVMHW2KF7CFKESY7R7D4",
		"ipfs://bafybeibj6lixxzqtsb45ysdjnupvqkufgdvzqbnvmhw2kf7cfkes",
		"ipfs://bafybeibj6lixxzqtsb45ysdjnupvqkufgdvzqbnvmhw2kf7cfkesy7r7d41",
		"ipfs://b1",
		"ipfs://z0",
		"ipfs://f01701220",
		"ipfs://",
		"bzz://d1de9994b4d039f6548d191eb26786769f580809256b4685ef316805265ea1",
		"bzz://d1de9994b4d039f6548d191eb26786769f580809256b4685ef316805265ea16z",
		"bzz://",
	} {
		data, err := ParseContenthash(uri)
		require.ErrorIs(t, err, ErrInvalidContenthash, uri)
		require.Nil(t, data, uri)
	}

	for _, uri := range []string{"", "ipns://app.uniswap.org", "https://vitalik.ca", "IPFS://QmRAQB6YaCyidP37UdDnjFY5vQuiBrcqdyoW1CuDgwxkD4"} {
		data, err := ParseContenthash(uri)
		require.ErrorIs(t, err, ErrUnsupportedCodec, uri)
		require.Nil(t, data, uri)
	}
}
