package eip181

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip137"
)

func TestAddrReverseNodeIsTheNamehash(t *testing.T) {
	require.Equal(t, eip137.Namehash("addr.reverse"), AddrReverseNode())
	require.Equal(t, eip137.Subnode(eip137.Subnode(nil, eip137.Labelhash("reverse")), eip137.Labelhash("addr")), AddrReverseNode())
}

func TestReverseNameIsLowerCaseHex(t *testing.T) {
	vitalik := types.MustNewAddressFromHex("0xd8dA6BF26964aF9D7eEd9e03E53415D37aA96045")
	require.Equal(t, "d8da6bf26964af9d7eed9e03e53415d37aa96045.addr.reverse", ReverseName(vitalik))
	require.Equal(t, "0000000000000000000000000000000000000000.addr.reverse", ReverseName(nil))
	require.Equal(t, ReverseName(nil), ReverseName(types.MustNewAddressFromHex("0x0000000000000000000000000000000000000000")))
}

func TestReverseNodeGoldens(t *testing.T) {
	require.Equal(t, "0x7aef81fbd30c83431369026d62ee533af8b69f246b63d75b40fe223346e6fa9a", ReverseNode(types.MustNewAddressFromHex("0xd8dA6BF26964aF9D7eEd9e03E53415D37aA96045")).String())
	require.Equal(t, "0xf4843d9c05bd7abb6a1e82c8b55312ce19dd3720c0eaac900b2223b50f9238ed", ReverseNode(types.MustNewAddressFromHex("0x000000000000000000000000000000000000beef")).String())
	require.Equal(t, "0x743b97d939b5f080822276f0c1913eb58d49d464cde7b602c81c70fd6918b4b5", ReverseNode(nil).String())
	require.Equal(t, eip137.Subnode(AddrReverseNode(), eip137.Labelhash("d8da6bf26964af9d7eed9e03e53415d37aa96045")), ReverseNode(types.MustNewAddressFromHex("0xd8dA6BF26964aF9D7eEd9e03E53415D37aA96045")))
	require.NotEqual(t, eip137.Namehash("d8dA6BF26964aF9D7eEd9e03E53415D37aA96045.addr.reverse"), ReverseNode(types.MustNewAddressFromHex("0xd8dA6BF26964aF9D7eEd9e03E53415D37aA96045")))
}

func TestConstantsReturnCopies(t *testing.T) {
	addrReverseNodeCopy := AddrReverseNode()
	*addrReverseNodeCopy = types.Hash{}
	require.NotEqual(t, addrReverseNodeCopy.String(), AddrReverseNode().String())
}
