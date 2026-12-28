package vrf

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestExtractWrapperFulfillmentFailures(t *testing.T) {
	wrapper := types.MustNewAddressFromHex("0x7a1BaC17Ccc5b313516C5E16fb24f7659aA5ebed")
	consumer := types.MustNewAddressFromHex("0xe68ab4F90Fe026B9873F5F276eD2d7efBbbE42Be")
	req := big.NewInt(42)

	failed, ok := wrapperFulfillmentFailedEvent.Topic0()
	require.True(t, ok)
	got4, err := ExtractWrapperFulfillmentFailures([]core.Log{{Address: wrapper, Topics: []types.Hash{*types.NewHashFromBytes(failed[:]), *types.NewHashFromBytes(req.FillBytes(make([]byte, 32))), *types.NewHashFromBytes(consumer.Bytes())}}})
	require.NoError(t, err)
	require.Len(t, got4, 1)
	require.Zero(t, got4[0].RequestID.Cmp(req))
	require.True(t, got4[0].Consumer.Equal(consumer))
	dirty := make([]byte, 32)
	dirty[0] = 1
	_, err = ExtractWrapperFulfillmentFailures([]core.Log{{Address: wrapper, Topics: []types.Hash{*types.NewHashFromBytes(failed[:]), *types.NewHashFromBytes(req.FillBytes(make([]byte, 32))), *types.NewHashFromBytes(dirty)}}})
	require.ErrorContains(t, err, "vrf: extractWrapperFulfillmentFailures: logs[0]: ")
}

func TestCoordinatorSuccessWithWrapperCallbackFailure(t *testing.T) {
	coord := types.MustNewAddressFromHex("0x5C210eF41CD1a72de73bF76eC39637bB0d3d7BEE")
	wrapper := types.MustNewAddressFromHex("0x7a1BaC17Ccc5b313516C5E16fb24f7659aA5ebed")
	other := types.MustNewAddressFromHex("0x195f15F2d49d693cE265b4fB0fdDbE15b1850Cc1")
	consumer := types.MustNewAddressFromHex("0xe68ab4F90Fe026B9873F5F276eD2d7efBbbE42Be")
	sub := big.NewInt(0)
	req := big.NewInt(42)

	fulfilled, ok := randomWordsFulfilledEvent.Topic0()
	require.True(t, ok)
	failed, ok := wrapperFulfillmentFailedEvent.Topic0()
	require.True(t, ok)
	data, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint96, abi.Bool, abi.Bool, abi.Bool), big.NewInt(1234), big.NewInt(5_000), true, true, false)
	require.NoError(t, err)
	logs := []core.Log{
		{Address: wrapper, Topics: []types.Hash{*types.NewHashFromBytes(failed[:]), *types.NewHashFromBytes(req.FillBytes(make([]byte, 32))), *types.NewHashFromBytes(consumer.Bytes())}},
		{Address: other, Topics: []types.Hash{*types.NewHashFromBytes(failed[:]), *types.NewHashFromBytes(big.NewInt(43).FillBytes(make([]byte, 32))), *types.NewHashFromBytes(consumer.Bytes())}},
		{Address: coord, Topics: []types.Hash{*types.NewHashFromBytes(fulfilled[:]), *types.NewHashFromBytes(req.FillBytes(make([]byte, 32))), *types.NewHashFromBytes(sub.FillBytes(make([]byte, 32)))}, Data: data},
	}

	fulfillments, err := ExtractRandomWordsFulfillments(logs)
	require.NoError(t, err)
	require.Len(t, fulfillments, 1)
	require.True(t, fulfillments[0].Contract.Equal(coord))
	require.Zero(t, fulfillments[0].RequestID.Cmp(req))
	require.True(t, fulfillments[0].Success)

	failures, err := ExtractWrapperFulfillmentFailures(logs)
	require.NoError(t, err)
	require.Len(t, failures, 2)
	require.True(t, failures[0].Contract.Equal(wrapper))
	require.Zero(t, failures[0].RequestID.Cmp(fulfillments[0].RequestID))
	require.True(t, failures[0].Consumer.Equal(consumer))
	require.True(t, failures[1].Contract.Equal(other))
	require.NotZero(t, failures[1].RequestID.Cmp(fulfillments[0].RequestID))
}
