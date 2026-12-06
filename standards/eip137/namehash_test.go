package eip137

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestNamehashSpecVectors(t *testing.T) {
	require.Equal(t, "0x0000000000000000000000000000000000000000000000000000000000000000", Namehash("").String())
	require.Equal(t, "0x93cdeb708b7545dc668eb9280176169d1c33cfd8ed6f04690a0bcc88a93fc4ae", Namehash("eth").String())
	require.Equal(t, "0xde9b09fd7c5f901e23a3f19fecc54828e9c848539801e86591bd9801b019f84f", Namehash("foo.eth").String())
}

func TestNamehashGoldens(t *testing.T) {
	require.Equal(t, "0xee6c4522aab0003e8d14cd40a6af439055fd2577951148c14b6cea9a53475835", Namehash("vitalik.eth").String())
	require.Equal(t, "0x53892521b56ca084b9bc61aea18be2b4686b1a54312c6fc204866cbe4f73c1a1", Namehash("ξ.eth").String())
}

func TestNamehashFollowsThePseudocodeOnEdgeInputs(t *testing.T) {
	require.Equal(t, Namehash("eth"), Namehash("eth."))
	require.Equal(t, Namehash("foo.eth"), Namehash("foo.eth."))
	require.Equal(t, "0x88d4843af302c2093286898cd34cba7a471c3cdce4c78514fc971c3c6a53891e", Namehash(".").String())
	require.Equal(t, "0x8cc9f31a5e7af6381efc751d98d289e3f3589f1b6f19b9b989ace1788b939cf7", Namehash(".eth").String())
	require.Equal(t, "0xb80d4b864be023e45d8251fec7a9ef634c7f57759854947cebd921296a84a1a0", Namehash("a..b").String())
	require.NotEqual(t, Namehash("eth"), Namehash("eth.."))
	require.Equal(t, "0x84c6eb508be5f9e4b9631ab4401b171a40063fc1d55326081c273c1283747975", Namehash("ETH").String())
	require.NotEqual(t, Namehash("eth"), Namehash("ETH"))
}

func TestLabelhashAndSubnodeBuildNamehash(t *testing.T) {
	require.Equal(t, "0x4f5b812789fc606be1b3b16908db13fc7a9adf7ca72641f84d75b47069d3d7f0", Labelhash("eth").String())
	require.Equal(t, "0x41b1a0649752af1b28b3dc29a1556eee781e4a4c3a1f7f53f90fa834de098c4d", Labelhash("foo").String())
	require.Equal(t, "0xc5d2460186f7233c927e7db2dcc703c0e500b653ca82273b7bfad8045d85a470", Labelhash("").String())

	require.Equal(t, Namehash("eth"), Subnode(Namehash(""), Labelhash("eth")))
	require.Equal(t, Namehash("foo.eth"), Subnode(Namehash("eth"), Labelhash("foo")))
	require.Equal(t, Namehash("vitalik.eth"), Subnode(Subnode(nil, Labelhash("eth")), Labelhash("vitalik")))
	require.Equal(t, Subnode(types.NewHashFromBytes(make([]byte, 32)), types.NewHashFromBytes(make([]byte, 32))), Subnode(nil, nil))
	require.Equal(t, "0xad3228b676f7d3cd4284a5443f17f1962b36e491b30a40b2405849e597ba5fb5", Subnode(nil, nil).String())
}
