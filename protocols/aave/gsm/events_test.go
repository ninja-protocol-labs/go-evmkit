package gsm

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestExtractTradeEvents(t *testing.T) {
	gsm := types.MustNewAddressFromHex("0x1aEe7A618B0CC687cCED9aB796e464062f1508CA")
	actor := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	receiver := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	actorTopic := *types.MustNewHashFromHex("0x000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d52")
	receiverTopic := *types.MustNewHashFromHex("0x000000000000000000000000000000000000000000000000000000000000dead")
	sold, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint256, abi.Uint256), big.NewInt(300_000), big.NewInt(300_000_000_000_000_000), big.NewInt(0))
	require.NoError(t, err)
	bought, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint256, abi.Uint256), big.NewInt(200_000), big.NewInt(200_300_000_000_000_000), big.NewInt(300_000_000_000_000))
	require.NoError(t, err)
	buyTopic := *types.MustNewHashFromHex("0x35b18eb91d0f8ce2968fdf81c1ed9ac429776c7260cdb8bf35c314564e714f66")
	sellTopic := *types.MustNewHashFromHex("0xefd9053c6d75eeb7635ae405072e58d5d1588e1ee0db5d212e6afcb529b975e3")

	logs := []core.Log{
		{Address: gsm},
		{Address: gsm, Topics: []types.Hash{sellTopic, actorTopic, actorTopic}, Data: sold},
		{Address: gsm, Topics: []types.Hash{buyTopic, actorTopic, receiverTopic}, Data: bought},
		{Address: gsm, Topics: []types.Hash{buyTopic, actorTopic}, Data: bought},
	}

	sells, err := ExtractSellAsset(logs)
	require.NoError(t, err)
	require.Len(t, sells, 1)
	require.True(t, sells[0].Contract.Equal(gsm))
	require.True(t, sells[0].Originator.Equal(actor))
	require.True(t, sells[0].Receiver.Equal(actor))
	require.Equal(t, "300000", sells[0].UnderlyingAmount.String())
	require.Equal(t, "300000000000000000", sells[0].GhoAmount.String())
	require.Zero(t, sells[0].Fee.Sign())
	buys, err := ExtractBuyAsset(logs)
	require.NoError(t, err)
	require.Equal(t, []BuyAssetEvent{*NewBuyAssetEvent(gsm, actor, receiver, big.NewInt(200_000), big.NewInt(200_300_000_000_000_000), big.NewInt(300_000_000_000_000))}, buys)

	_, err = ExtractBuyAsset([]core.Log{{Address: gsm, Topics: []types.Hash{buyTopic, actorTopic, receiverTopic}, Data: []byte{0x01}}})
	require.ErrorContains(t, err, "gsm: extractBuyAsset: logs[0]: ")
	_, err = ExtractSellAsset([]core.Log{{Address: gsm, Topics: []types.Hash{sellTopic, actorTopic, actorTopic}}})
	require.ErrorContains(t, err, "gsm: extractSellAsset: logs[0]: ")
}

func TestExtractFreezeAndRegistryEvents(t *testing.T) {
	gsm := types.MustNewAddressFromHex("0x3A3868898305f04beC7FEa77BecFf04C13444112")
	registry := types.MustNewAddressFromHex("0x167527DB01325408696326e3580cd8e55D99Dc1A")
	freezer := types.MustNewAddressFromHex("0x6e51936e0ED4256f9dA4794B536B619c88Ff0047")
	enabled, err := abi.Pack(abi.NewTypes(abi.Bool), true)
	require.NoError(t, err)
	gsmTopic := *types.MustNewHashFromHex("0x0000000000000000000000003a3868898305f04bec7fea77becff04c13444112")

	logs := []core.Log{
		{Address: gsm, Topics: []types.Hash{*types.MustNewHashFromHex("0x2aa23821d2fd7524b53239d5f8398ea59652bbfea171645c0da0dbe82afb5d43"), *types.MustNewHashFromHex("0x0000000000000000000000006e51936e0ed4256f9da4794b536b619c88ff0047")}, Data: enabled},
		{Address: registry, Topics: []types.Hash{*types.MustNewHashFromHex("0x3e31b6b8ee570a8eb3c0cc0c240d76bec5d2e818759346c808aad7f9c6cc67d0"), gsmTopic}},
		{Address: registry, Topics: []types.Hash{*types.MustNewHashFromHex("0x207b84f0ba899b8b86ef361e6fdf03b90b8cf5be9c31b28a605080ac2ddba3cd"), gsmTopic}},
	}

	freezes, err := ExtractSwapFreeze(logs)
	require.NoError(t, err)
	require.Equal(t, []SwapFreezeEvent{*NewSwapFreezeEvent(gsm, freezer, true)}, freezes)
	added, err := ExtractGsmAdded(logs)
	require.NoError(t, err)
	require.Equal(t, []GsmAddedEvent{*NewGsmAddedEvent(registry, gsm)}, added)
	removed, err := ExtractGsmRemoved(logs)
	require.NoError(t, err)
	require.Equal(t, []GsmRemovedEvent{*NewGsmRemovedEvent(registry, gsm)}, removed)

	_, err = ExtractSwapFreeze([]core.Log{{Address: gsm, Topics: logs[0].Topics}})
	require.ErrorContains(t, err, "gsm: extractSwapFreeze: logs[0]: ")
}
