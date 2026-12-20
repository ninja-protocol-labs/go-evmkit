package eip181

import (
	"testing"

	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestSelectorsAndInterfaceID(t *testing.T) {
	for _, tc := range []struct {
		fn        *abi.Function
		signature string
		selector  string
	}{
		{claimFn, "claim(address)", "0x1e83409a"},
		{claimWithResolverFn, "claimWithResolver(address,address)", "0x0f5a5466"},
		{setNameFn, "setName(string)", "0xc47f0027"},
		{nodeFn, "node(address)", "0xbffbe61c"},
		{nameFn, "name(bytes32)", "0x691f3431"},
	} {
		require.Equal(t, tc.signature, tc.fn.Signature())
		require.Equal(t, tc.selector, tc.fn.Selector().String(), tc.signature)
	}
	require.Equal(t, "0x691f3431", NameInterfaceID.String())
	require.Equal(t, erc165.NewInterfaceID(nameFn.Selector()), NameInterfaceID)
}

func TestEncodeCalldata(t *testing.T) {
	beef := types.MustNewAddressFromHex("0x000000000000000000000000000000000000beef")
	zero := types.MustNewAddressFromHex("0x0000000000000000000000000000000000000000")

	claim, err := EncodeClaim(beef)
	require.NoError(t, err)
	require.Equal(t, "0x1e83409a000000000000000000000000000000000000000000000000000000000000beef", encoding.Hex.EncodePrefixed(claim))
	claimWithResolver, err := EncodeClaimWithResolver(beef, zero)
	require.NoError(t, err)
	require.Equal(t, "0x0f5a5466000000000000000000000000000000000000000000000000000000000000beef0000000000000000000000000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(claimWithResolver))
	setName, err := EncodeSetName("vitalik.eth")
	require.NoError(t, err)
	require.Equal(t, "0xc47f00270000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000000b766974616c696b2e657468000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(setName))
	cleared, err := EncodeSetName("")
	require.NoError(t, err)
	require.Equal(t, "0xc47f002700000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(cleared))
	node, err := EncodeNode(beef)
	require.NoError(t, err)
	require.Equal(t, "0xbffbe61c000000000000000000000000000000000000000000000000000000000000beef", encoding.Hex.EncodePrefixed(node))
	name, err := EncodeName(types.MustNewHashFromHex("0x7aef81fbd30c83431369026d62ee533af8b69f246b63d75b40fe223346e6fa9a"))
	require.NoError(t, err)
	require.Equal(t, "0x691f34317aef81fbd30c83431369026d62ee533af8b69f246b63d75b40fe223346e6fa9a", encoding.Hex.EncodePrefixed(name))

	_, err = EncodeClaim(nil)
	require.EqualError(t, err, "eip181: encodeClaim: owner is nil")
	_, err = EncodeClaimWithResolver(nil, zero)
	require.EqualError(t, err, "eip181: encodeClaimWithResolver: owner and resolver must not be nil")
	_, err = EncodeClaimWithResolver(beef, nil)
	require.EqualError(t, err, "eip181: encodeClaimWithResolver: owner and resolver must not be nil")
	_, err = EncodeNode(nil)
	require.EqualError(t, err, "eip181: encodeNode: addr is nil")
	_, err = EncodeName(nil)
	require.EqualError(t, err, "eip181: encodeName: node is nil")
}

func TestDecodeReturns(t *testing.T) {
	word, err := encoding.Hex.Decode("0x7aef81fbd30c83431369026d62ee533af8b69f246b63d75b40fe223346e6fa9a")
	require.NoError(t, err)
	node, err := DecodeNode(word)
	require.NoError(t, err)
	require.Equal(t, "0x7aef81fbd30c83431369026d62ee533af8b69f246b63d75b40fe223346e6fa9a", node.String())
	claimed, err := DecodeClaimedNode(word)
	require.NoError(t, err)
	require.Equal(t, node, claimed)

	vitalik, err := encoding.Hex.Decode("0x0000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000000b766974616c696b2e657468000000000000000000000000000000000000000000")
	require.NoError(t, err)
	name, err := DecodeName(vitalik)
	require.NoError(t, err)
	require.Equal(t, "vitalik.eth", name)
	empty, err := encoding.Hex.Decode("0x00000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000000")
	require.NoError(t, err)
	name, err = DecodeName(empty)
	require.NoError(t, err)
	require.Empty(t, name)

	for _, data := range [][]byte{nil, {}, word[:31]} {
		_, err = DecodeNode(data)
		require.ErrorContains(t, err, "eip181: decodeNode: ")
		_, err = DecodeClaimedNode(data)
		require.ErrorContains(t, err, "eip181: decodeClaimedNode: ")
		_, err = DecodeName(data)
		require.ErrorContains(t, err, "eip181: decodeName: ")
	}
	_, err = DecodeName(word)
	require.ErrorContains(t, err, "eip181: decodeName: ")
	truncated := append([]byte{}, vitalik[:64]...)
	_, err = DecodeName(truncated)
	require.ErrorContains(t, err, "eip181: decodeName: ")
}
