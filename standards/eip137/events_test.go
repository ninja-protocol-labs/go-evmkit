package eip137

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestExtractNewOwnersFromMainnetLog(t *testing.T) {
	registry := types.MustNewAddressFromHex("0x00000000000c2e074ec69a0dfb2997ba6c7d2e1e")
	data, err := encoding.Hex.Decode("0x000000000000000000000000db760099f0f3359131e08716848f23c014d35b9e")
	require.NoError(t, err)
	logs := []core.Log{{Address: registry, Topics: []types.Hash{
		*types.MustNewHashFromHex("0xce0457fe73731f824cc272376169235128c118b49d344817417c6d108d155e82"),
		*types.MustNewHashFromHex("0x0058500cd570bacbce7dbb11497c280dea3f623a7479be7d8b01c2ae07b623fc"),
		*types.MustNewHashFromHex("0xe1298be8b711fd21c1408feb5ebaf38cbf9536b0be4669c7e591ff3db8da7e50"),
	}, Data: data}}

	events, err := ExtractNewOwners(logs)
	require.NoError(t, err)
	require.Len(t, events, 1)
	require.True(t, events[0].Contract.Equal(registry))
	require.Equal(t, "0x0058500cd570bacbce7dbb11497c280dea3f623a7479be7d8b01c2ae07b623fc", events[0].Node.String())
	require.Equal(t, "0xe1298be8b711fd21c1408feb5ebaf38cbf9536b0be4669c7e591ff3db8da7e50", events[0].Label.String())
	require.Equal(t, "0xDB760099F0F3359131e08716848f23c014D35b9e", events[0].Owner.String())
	require.Equal(t, Subnode(events[0].Node, events[0].Label), events[0].Subnode())

	transfers, err := ExtractTransfers(logs)
	require.NoError(t, err)
	require.Empty(t, transfers)
	resolvers, err := ExtractNewResolvers(logs)
	require.NoError(t, err)
	require.Empty(t, resolvers)
	ttls, err := ExtractNewTTLs(logs)
	require.NoError(t, err)
	require.Empty(t, ttls)
	addrs, err := ExtractAddrChanges(logs)
	require.NoError(t, err)
	require.Empty(t, addrs)
}

func TestExtractTransferAndNewResolverFromOneMainnetTx(t *testing.T) {
	registry := types.MustNewAddressFromHex("0x00000000000c2e074ec69a0dfb2997ba6c7d2e1e")
	node := types.MustNewHashFromHex("0x65ed79cc8ec045db65b26cd222d5930271edbbc0f1757f328c3183645107b7bd")
	ownerData, err := encoding.Hex.Decode("0x000000000000000000000000da021a2c1c2f99574d861ef8c6fa745851beb7f6")
	require.NoError(t, err)
	resolverData, err := encoding.Hex.Decode("0x0000000000000000000000000000000000000000000000000000000000000000")
	require.NoError(t, err)
	logs := []core.Log{
		{Address: registry, Topics: []types.Hash{*types.MustNewHashFromHex("0xd4735d920b0f87494915f556dd9b54c8f309026070caea5c737245152564d266"), *node}, Data: ownerData},
		{Address: registry, Topics: []types.Hash{*types.MustNewHashFromHex("0x335721b01866dc23fbee8b6b2c7b1e14d6f05c28cd35a2c934239f94095602a0"), *node}, Data: resolverData},
	}

	transfers, err := ExtractTransfers(logs)
	require.NoError(t, err)
	require.Equal(t, []TransferEvent{*NewTransferEvent(registry, node, types.MustNewAddressFromHex("0xda021a2c1c2f99574d861ef8c6fa745851beb7f6"))}, transfers)
	resolvers, err := ExtractNewResolvers(logs)
	require.NoError(t, err)
	require.Len(t, resolvers, 1)
	require.True(t, resolvers[0].Node.Equal(node))
	require.True(t, resolvers[0].Resolver.IsZero())
	owners, err := ExtractNewOwners(logs)
	require.NoError(t, err)
	require.Empty(t, owners)
}

func TestExtractAddrChangesFromMainnetLog(t *testing.T) {
	resolver := types.MustNewAddressFromHex("0x231b0ee14048e9dccd1d247744d114a4eb5e8e63")
	data, err := encoding.Hex.Decode("0x000000000000000000000000fde7a80be4c0ea59a921d330874d3437cf73c507")
	require.NoError(t, err)

	changes, err := ExtractAddrChanges([]core.Log{{Address: resolver, Topics: []types.Hash{
		*types.MustNewHashFromHex("0x52d7d861f09ab3d26239d492e8968629f95e9e318cf0b73bfddc441522a15fd2"),
		*types.MustNewHashFromHex("0x34e0bdb24a309e3f0cc46735f949ddc44efe5b91689867915f9e8447c225e6c1"),
	}, Data: data}})
	require.NoError(t, err)
	require.Equal(t, []AddrChangedEvent{*NewAddrChangedEvent(resolver, types.MustNewHashFromHex("0x34e0bdb24a309e3f0cc46735f949ddc44efe5b91689867915f9e8447c225e6c1"), types.MustNewAddressFromHex("0xfde7a80be4c0ea59a921d330874d3437cf73c507"))}, changes)
}

func TestExtractNewTTLs(t *testing.T) {
	registry := types.MustNewAddressFromHex("0x5fbdb2315678afecb367f032d93f642f64180aa3")
	topic0 := types.MustNewHashFromHex("0x1d4f9bbfc9cab89d66e1a1562f2233ccbf1308cb4f63de2ead5787adddb8fa68")
	node := types.MustNewHashFromHex("0xde9b09fd7c5f901e23a3f19fecc54828e9c848539801e86591bd9801b019f84f")
	maxTTL, err := encoding.Hex.Decode("0x000000000000000000000000000000000000000000000000ffffffffffffffff")
	require.NoError(t, err)
	zeroTTL := make([]byte, 32)

	ttls, err := ExtractNewTTLs([]core.Log{
		{Address: registry, Topics: []types.Hash{*topic0, *node}, Data: maxTTL},
		{Address: registry, Topics: []types.Hash{*topic0, *node}, Data: zeroTTL},
	})
	require.NoError(t, err)
	require.Equal(t, []NewTTLEvent{*NewNewTTLEvent(registry, node, ^uint64(0)), *NewNewTTLEvent(registry, node, 0)}, ttls)
}

func TestExtractorsSkipLookalikes(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	node := types.MustNewHashFromHex("0xde9b09fd7c5f901e23a3f19fecc54828e9c848539801e86591bd9801b019f84f")
	newOwner := types.MustNewHashFromHex("0xce0457fe73731f824cc272376169235128c118b49d344817417c6d108d155e82")
	transfer := types.MustNewHashFromHex("0xd4735d920b0f87494915f556dd9b54c8f309026070caea5c737245152564d266")
	newResolver := types.MustNewHashFromHex("0x335721b01866dc23fbee8b6b2c7b1e14d6f05c28cd35a2c934239f94095602a0")
	newTTL := types.MustNewHashFromHex("0x1d4f9bbfc9cab89d66e1a1562f2233ccbf1308cb4f63de2ead5787adddb8fa68")
	addrChanged := types.MustNewHashFromHex("0x52d7d861f09ab3d26239d492e8968629f95e9e318cf0b73bfddc441522a15fd2")
	erc20Transfer := types.MustNewHashFromHex("0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef")
	word := make([]byte, 32)

	logs := []core.Log{
		{Address: contract},
		{Address: contract, Topics: []types.Hash{{}}},
		{Address: contract, Topics: []types.Hash{*erc20Transfer, *node, *node}, Data: word},
		{Address: contract, Topics: []types.Hash{*newOwner, *node}, Data: word},
		{Address: contract, Topics: []types.Hash{*newOwner, *node, *node, *node}, Data: word},
		{Address: contract, Topics: []types.Hash{*transfer}, Data: word},
		{Address: contract, Topics: []types.Hash{*transfer, *node, *node}, Data: word},
		{Address: contract, Topics: []types.Hash{*newResolver, *node, *node}, Data: word},
		{Address: contract, Topics: []types.Hash{*newTTL}, Data: word},
		{Address: contract, Topics: []types.Hash{*addrChanged, *node, *node}, Data: word},
	}

	owners, err := ExtractNewOwners(logs)
	require.NoError(t, err)
	require.Empty(t, owners)
	transfers, err := ExtractTransfers(logs)
	require.NoError(t, err)
	require.Empty(t, transfers)
	resolvers, err := ExtractNewResolvers(logs)
	require.NoError(t, err)
	require.Empty(t, resolvers)
	ttls, err := ExtractNewTTLs(logs)
	require.NoError(t, err)
	require.Empty(t, ttls)
	addrs, err := ExtractAddrChanges(logs)
	require.NoError(t, err)
	require.Empty(t, addrs)

	none, err := ExtractNewOwners(nil)
	require.NoError(t, err)
	require.Empty(t, none)
}

func TestExtractorsRejectMalformedData(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	node := types.MustNewHashFromHex("0xde9b09fd7c5f901e23a3f19fecc54828e9c848539801e86591bd9801b019f84f")
	dirtyAddress, err := encoding.Hex.Decode("0x000000000000000000000001000000000000000000000000000000000000beef")
	require.NoError(t, err)
	overflowTTL, err := encoding.Hex.Decode("0x0000000000000000000000000000000000000000000000010000000000000000")
	require.NoError(t, err)
	clean := make([]byte, 32)

	_, err = ExtractNewOwners([]core.Log{{Address: contract, Topics: []types.Hash{*types.MustNewHashFromHex("0xce0457fe73731f824cc272376169235128c118b49d344817417c6d108d155e82"), *node, *node}, Data: dirtyAddress}})
	require.ErrorIs(t, err, abi.ErrDirtyPadding)
	require.ErrorContains(t, err, "eip137: extractNewOwners: logs[0]: ")
	_, err = ExtractTransfers([]core.Log{{Address: contract, Topics: []types.Hash{*types.MustNewHashFromHex("0xd4735d920b0f87494915f556dd9b54c8f309026070caea5c737245152564d266"), *node}, Data: dirtyAddress}})
	require.ErrorIs(t, err, abi.ErrDirtyPadding)
	require.ErrorContains(t, err, "eip137: extractTransfers: logs[0]: ")
	_, err = ExtractNewResolvers([]core.Log{{Address: contract}, {Address: contract, Topics: []types.Hash{*types.MustNewHashFromHex("0x335721b01866dc23fbee8b6b2c7b1e14d6f05c28cd35a2c934239f94095602a0"), *node}, Data: dirtyAddress}})
	require.ErrorIs(t, err, abi.ErrDirtyPadding)
	require.ErrorContains(t, err, "eip137: extractNewResolvers: logs[1]: ")
	_, err = ExtractNewTTLs([]core.Log{{Address: contract, Topics: []types.Hash{*types.MustNewHashFromHex("0x1d4f9bbfc9cab89d66e1a1562f2233ccbf1308cb4f63de2ead5787adddb8fa68"), *node}, Data: overflowTTL}})
	require.ErrorIs(t, err, abi.ErrIntegerOutOfRange)
	require.ErrorContains(t, err, "eip137: extractNewTTLs: logs[0]: ")
	_, err = ExtractAddrChanges([]core.Log{{Address: contract, Topics: []types.Hash{*types.MustNewHashFromHex("0x52d7d861f09ab3d26239d492e8968629f95e9e318cf0b73bfddc441522a15fd2"), *node}, Data: clean[:31]}})
	require.ErrorContains(t, err, "eip137: extractAddrChanges: logs[0]: ")
	changes, err := ExtractAddrChanges([]core.Log{{Address: contract, Topics: []types.Hash{*types.MustNewHashFromHex("0x52d7d861f09ab3d26239d492e8968629f95e9e318cf0b73bfddc441522a15fd2"), *node}, Data: clean}})
	require.NoError(t, err)
	require.True(t, changes[0].Addr.IsZero())
}
