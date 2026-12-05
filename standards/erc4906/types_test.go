package erc4906

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestEventConstructors(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	require.Equal(t, &MetadataUpdateEvent{Contract: contract, TokenID: big.NewInt(7)}, NewMetadataUpdateEvent(contract, big.NewInt(7)))
	require.Equal(t, &BatchMetadataUpdateEvent{Contract: contract, FromTokenID: big.NewInt(1), ToTokenID: big.NewInt(9)}, NewBatchMetadataUpdateEvent(contract, big.NewInt(1), big.NewInt(9)))
}

func TestBatchMetadataUpdateContains(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	maxUint := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))
	ranged := NewBatchMetadataUpdateEvent(contract, big.NewInt(10), big.NewInt(20))

	require.False(t, ranged.Contains(big.NewInt(9)))
	require.True(t, ranged.Contains(big.NewInt(10)), "from is inclusive")
	require.True(t, ranged.Contains(big.NewInt(15)))
	require.True(t, ranged.Contains(big.NewInt(20)), "to is inclusive")
	require.False(t, ranged.Contains(big.NewInt(21)))

	single := NewBatchMetadataUpdateEvent(contract, big.NewInt(5), big.NewInt(5))
	require.True(t, single.Contains(big.NewInt(5)))
	require.False(t, single.Contains(big.NewInt(4)))

	all := NewBatchMetadataUpdateEvent(contract, big.NewInt(0), maxUint)
	require.True(t, all.Contains(big.NewInt(0)))
	require.True(t, all.Contains(maxUint))

	inverted := NewBatchMetadataUpdateEvent(contract, big.NewInt(20), big.NewInt(10))
	require.False(t, inverted.Contains(big.NewInt(15)))
	require.False(t, inverted.Contains(big.NewInt(10)))
	require.False(t, inverted.Contains(big.NewInt(20)))

	require.False(t, ranged.Contains(new(big.Int)))
	require.False(t, (*BatchMetadataUpdateEvent)(nil).Contains(big.NewInt(15)))
	require.False(t, (&BatchMetadataUpdateEvent{Contract: contract, ToTokenID: big.NewInt(20)}).Contains(big.NewInt(15)))
	require.False(t, (&BatchMetadataUpdateEvent{Contract: contract, FromTokenID: big.NewInt(10)}).Contains(big.NewInt(15)))
	var missing *big.Int
	require.False(t, ranged.Contains(missing))
}
