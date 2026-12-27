package vrf

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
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
