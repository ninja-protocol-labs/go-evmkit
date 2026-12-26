package v4

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestExtractSetTokenizationSpokeImmutables(t *testing.T) {
	spoke := types.MustNewAddressFromHex("0x531E90a2376902DE8915789Fcc1075e3B0c153E7")
	topic := types.MustNewHashFromHex("0x808040ca2aecea41673ac4029f18fd4d2279c5c841920cf62b5df586ffd1c122")
	hub := types.MustNewHashFromHex("0x000000000000000000000000cca852bc40e560adc3b1cc58ca5b55638ce826c9")
	assetID := types.MustNewHashFromHex("0x0000000000000000000000000000000000000000000000000000000000000005")
	other := types.MustNewHashFromHex("0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef")

	events, err := ExtractSetTokenizationSpokeImmutables([]core.Log{
		{Address: spoke, Topics: nil},
		{Address: spoke, Topics: []types.Hash{*other, *hub, *assetID}},
		{Address: spoke, Topics: []types.Hash{*topic, *hub}},
		{Address: spoke, Topics: []types.Hash{*topic, *hub, *assetID}},
	})
	require.NoError(t, err)
	require.Len(t, events, 1)
	require.Equal(t, *NewSetTokenizationSpokeImmutablesEvent(spoke, types.MustNewAddressFromHex("0xCca852Bc40e560adC3b1Cc58CA5b55638ce826c9"), big.NewInt(5)), events[0])

	events, err = ExtractSetTokenizationSpokeImmutables([]core.Log{{Address: spoke, Topics: []types.Hash{*topic, *types.MustNewHashFromHex("0xff0000000000000000000000cca852bc40e560adc3b1cc58ca5b55638ce826c9"), *assetID}}})
	require.Nil(t, events)
	require.ErrorContains(t, err, "aavev4: extractSetTokenizationSpokeImmutables: logs[0]: ")
}
