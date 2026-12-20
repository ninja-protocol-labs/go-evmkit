package eip137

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
		{ownerFn, "owner(bytes32)", "0x02571be3"},
		{resolverFn, "resolver(bytes32)", "0x0178b8bf"},
		{ttlFn, "ttl(bytes32)", "0x16a25cbd"},
		{setOwnerFn, "setOwner(bytes32,address)", "0x5b0fc9c3"},
		{setSubnodeOwnerFn, "setSubnodeOwner(bytes32,bytes32,address)", "0x06ab5923"},
		{setResolverFn, "setResolver(bytes32,address)", "0x1896f70a"},
		{setTTLFn, "setTTL(bytes32,uint64)", "0x14ab9038"},
		{addrFn, "addr(bytes32)", "0x3b3b57de"},
	} {
		require.Equal(t, tc.signature, tc.fn.Signature())
		require.Equal(t, tc.selector, tc.fn.Selector().String(), tc.signature)
	}
	require.Equal(t, "0x3b3b57de", AddrInterfaceID.String())
	require.Equal(t, erc165.NewInterfaceID(addrFn.Selector()), AddrInterfaceID)
}

func TestEventSignaturesAndTopics(t *testing.T) {
	for _, tc := range []struct {
		event     *abi.Event
		signature string
		topic0    string
		topics    int
	}{
		{newOwnerEvent, "NewOwner(bytes32,bytes32,address)", "0xce0457fe73731f824cc272376169235128c118b49d344817417c6d108d155e82", 3},
		{transferEvent, "Transfer(bytes32,address)", "0xd4735d920b0f87494915f556dd9b54c8f309026070caea5c737245152564d266", 2},
		{newResolverEvent, "NewResolver(bytes32,address)", "0x335721b01866dc23fbee8b6b2c7b1e14d6f05c28cd35a2c934239f94095602a0", 2},
		{newTTLEvent, "NewTTL(bytes32,uint64)", "0x1d4f9bbfc9cab89d66e1a1562f2233ccbf1308cb4f63de2ead5787adddb8fa68", 2},
		{addrChangedEvent, "AddrChanged(bytes32,address)", "0x52d7d861f09ab3d26239d492e8968629f95e9e318cf0b73bfddc441522a15fd2", 2},
	} {
		require.Equal(t, tc.signature, tc.event.Signature())
		topic0, ok := tc.event.Topic0()
		require.True(t, ok)
		require.Equal(t, tc.topic0, encoding.Hex.EncodePrefixed(topic0[:]), tc.signature)
		require.Equal(t, tc.topics, tc.event.TopicCount(), tc.signature)
	}
}

func TestEncodeCalldata(t *testing.T) {
	node := types.MustNewHashFromHex("0xde9b09fd7c5f901e23a3f19fecc54828e9c848539801e86591bd9801b019f84f")
	eth := types.MustNewHashFromHex("0x93cdeb708b7545dc668eb9280176169d1c33cfd8ed6f04690a0bcc88a93fc4ae")
	label := types.MustNewHashFromHex("0x41b1a0649752af1b28b3dc29a1556eee781e4a4c3a1f7f53f90fa834de098c4d")
	beef := types.MustNewAddressFromHex("0x000000000000000000000000000000000000beef")

	owner, err := EncodeOwner(node)
	require.NoError(t, err)
	require.Equal(t, "0x02571be3de9b09fd7c5f901e23a3f19fecc54828e9c848539801e86591bd9801b019f84f", encoding.Hex.EncodePrefixed(owner))
	resolver, err := EncodeResolver(node)
	require.NoError(t, err)
	require.Equal(t, "0x0178b8bfde9b09fd7c5f901e23a3f19fecc54828e9c848539801e86591bd9801b019f84f", encoding.Hex.EncodePrefixed(resolver))
	ttl, err := EncodeTTL(node)
	require.NoError(t, err)
	require.Equal(t, "0x16a25cbdde9b09fd7c5f901e23a3f19fecc54828e9c848539801e86591bd9801b019f84f", encoding.Hex.EncodePrefixed(ttl))
	addr, err := EncodeAddr(node)
	require.NoError(t, err)
	require.Equal(t, "0x3b3b57dede9b09fd7c5f901e23a3f19fecc54828e9c848539801e86591bd9801b019f84f", encoding.Hex.EncodePrefixed(addr))
	setOwner, err := EncodeSetOwner(node, beef)
	require.NoError(t, err)
	require.Equal(t, "0x5b0fc9c3de9b09fd7c5f901e23a3f19fecc54828e9c848539801e86591bd9801b019f84f000000000000000000000000000000000000000000000000000000000000beef", encoding.Hex.EncodePrefixed(setOwner))
	setSubnodeOwner, err := EncodeSetSubnodeOwner(eth, label, beef)
	require.NoError(t, err)
	require.Equal(t, "0x06ab592393cdeb708b7545dc668eb9280176169d1c33cfd8ed6f04690a0bcc88a93fc4ae41b1a0649752af1b28b3dc29a1556eee781e4a4c3a1f7f53f90fa834de098c4d000000000000000000000000000000000000000000000000000000000000beef", encoding.Hex.EncodePrefixed(setSubnodeOwner))
	setResolver, err := EncodeSetResolver(node, beef)
	require.NoError(t, err)
	require.Equal(t, "0x1896f70ade9b09fd7c5f901e23a3f19fecc54828e9c848539801e86591bd9801b019f84f000000000000000000000000000000000000000000000000000000000000beef", encoding.Hex.EncodePrefixed(setResolver))
	setTTL, err := EncodeSetTTL(node, ^uint64(0))
	require.NoError(t, err)
	require.Equal(t, "0x14ab9038de9b09fd7c5f901e23a3f19fecc54828e9c848539801e86591bd9801b019f84f000000000000000000000000000000000000000000000000ffffffffffffffff", encoding.Hex.EncodePrefixed(setTTL))
	zeroTTL, err := EncodeSetTTL(node, 0)
	require.NoError(t, err)
	require.Equal(t, "0x14ab9038de9b09fd7c5f901e23a3f19fecc54828e9c848539801e86591bd9801b019f84f0000000000000000000000000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(zeroTTL))

	_, err = EncodeOwner(nil)
	require.EqualError(t, err, "eip137: encodeOwner: node is nil")
	_, err = EncodeResolver(nil)
	require.EqualError(t, err, "eip137: encodeResolver: node is nil")
	_, err = EncodeTTL(nil)
	require.EqualError(t, err, "eip137: encodeTTL: node is nil")
	_, err = EncodeAddr(nil)
	require.EqualError(t, err, "eip137: encodeAddr: node is nil")
	_, err = EncodeSetTTL(nil, 1)
	require.EqualError(t, err, "eip137: encodeSetTTL: node is nil")
	_, err = EncodeSetOwner(nil, beef)
	require.EqualError(t, err, "eip137: encodeSetOwner: node and owner must not be nil")
	_, err = EncodeSetOwner(node, nil)
	require.EqualError(t, err, "eip137: encodeSetOwner: node and owner must not be nil")
	_, err = EncodeSetSubnodeOwner(nil, label, beef)
	require.EqualError(t, err, "eip137: encodeSetSubnodeOwner: node, label and owner must not be nil")
	_, err = EncodeSetSubnodeOwner(eth, nil, beef)
	require.EqualError(t, err, "eip137: encodeSetSubnodeOwner: node, label and owner must not be nil")
	_, err = EncodeSetSubnodeOwner(eth, label, nil)
	require.EqualError(t, err, "eip137: encodeSetSubnodeOwner: node, label and owner must not be nil")
	_, err = EncodeSetResolver(nil, beef)
	require.EqualError(t, err, "eip137: encodeSetResolver: node and resolver must not be nil")
	_, err = EncodeSetResolver(node, nil)
	require.EqualError(t, err, "eip137: encodeSetResolver: node and resolver must not be nil")
}

func TestDecodeReturns(t *testing.T) {
	word, err := encoding.Hex.Decode("0x000000000000000000000000d8da6bf26964af9d7eed9e03e53415d37aa96045")
	require.NoError(t, err)
	for _, decode := range []func([]byte) (*types.Address, error){DecodeOwner, DecodeResolver, DecodeAddr} {
		out, err := decode(word)
		require.NoError(t, err)
		require.Equal(t, "0xd8dA6BF26964aF9D7eEd9e03E53415D37aA96045", out.String())
	}

	maxTTL, err := encoding.Hex.Decode("0x000000000000000000000000000000000000000000000000ffffffffffffffff")
	require.NoError(t, err)
	ttl, err := DecodeTTL(maxTTL)
	require.NoError(t, err)
	require.Equal(t, ^uint64(0), ttl)

	overflow, err := encoding.Hex.Decode("0x0000000000000000000000000000000000000000000000010000000000000000")
	require.NoError(t, err)
	_, err = DecodeTTL(overflow)
	require.ErrorIs(t, err, abi.ErrIntegerOutOfRange)
	require.ErrorContains(t, err, "eip137: decodeTTL: ")

	dirty, err := encoding.Hex.Decode("0x000000000000000000000001d8da6bf26964af9d7eed9e03e53415d37aa96045")
	require.NoError(t, err)
	_, err = DecodeOwner(dirty)
	require.ErrorIs(t, err, abi.ErrDirtyPadding)
	require.ErrorContains(t, err, "eip137: decodeOwner: ")
	_, err = DecodeResolver(dirty)
	require.ErrorContains(t, err, "eip137: decodeResolver: ")
	_, err = DecodeAddr(dirty)
	require.ErrorContains(t, err, "eip137: decodeAddr: ")

	for _, data := range [][]byte{nil, {}, word[:31]} {
		_, err = DecodeOwner(data)
		require.Error(t, err)
		_, err = DecodeTTL(data)
		require.Error(t, err)
		_, err = DecodeAddr(data)
		require.Error(t, err)
	}
}
