package v4

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestHubRequests(t *testing.T) {
	hub := types.MustNewAddressFromHex("0xCca852Bc40e560adC3b1Cc58CA5b55638ce826c9")
	spoke := types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")
	weth := types.MustNewAddressFromHex("0xC02aaA39b223FE8D0A0e5C4F27eAD9083C756Cc2")
	id := big.NewInt(7)
	amount := big.NewInt(1_000_000)

	r := NewHubRequest(hub)
	require.Equal(t, hub, r.Contract)
	require.NoError(t, r.Validate())
	ar := NewHubAssetRequest(hub, id)
	require.Equal(t, id, ar.AssetID)
	require.NoError(t, ar.Validate())
	sr := NewHubAssetSpokeRequest(hub, id, spoke)
	require.Equal(t, id, sr.AssetID)
	require.Equal(t, spoke, sr.Spoke)
	require.NoError(t, sr.Validate())
	ur := NewHubUnderlyingRequest(hub, weth)
	require.Equal(t, weth, ur.Underlying)
	require.NoError(t, ur.Validate())
	ir := NewGetSpokeAddressRequest(hub, id, big.NewInt(2))
	require.Equal(t, big.NewInt(2), ir.Index)
	require.NoError(t, ir.Validate())
	pr := NewHubPreviewRequest(hub, id, amount)
	require.Equal(t, amount, pr.Amount)
	require.NoError(t, pr.Validate())
	require.NoError(t, NewHubAssetRequest(hub, new(big.Int)).Validate())
	require.NoError(t, NewHubPreviewRequest(hub, id, new(big.Int)).Validate())

	wide := new(big.Int).Lsh(big.NewInt(1), 256)
	negative := big.NewInt(-1)
	var nilReq *HubRequest
	var nilAsset *HubAssetRequest
	var nilSpoke *HubAssetSpokeRequest
	var nilUnderlying *HubUnderlyingRequest
	var nilIndex *GetSpokeAddressRequest
	var nilPreview *HubPreviewRequest
	for _, tc := range []struct {
		name string
		err  error
		want string
	}{
		{"nil request", nilReq.Validate(), "invalid request: request is nil"},
		{"nil contract", NewHubRequest(nil).Validate(), "invalid request: contract is nil"},
		{"asset nil request", nilAsset.Validate(), "invalid request: request is nil"},
		{"asset nil contract", NewHubAssetRequest(nil, id).Validate(), "invalid request: contract is nil"},
		{"asset nil id", NewHubAssetRequest(hub, nil).Validate(), "invalid request: assetId is nil"},
		{"asset negative id", NewHubAssetRequest(hub, negative).Validate(), "invalid request: assetId is out of uint256 range"},
		{"asset wide id", NewHubAssetRequest(hub, wide).Validate(), "invalid request: assetId is out of uint256 range"},
		{"spoke nil request", nilSpoke.Validate(), "invalid request: request is nil"},
		{"spoke nil contract", NewHubAssetSpokeRequest(nil, id, spoke).Validate(), "invalid request: contract is nil"},
		{"spoke nil id", NewHubAssetSpokeRequest(hub, nil, spoke).Validate(), "invalid request: assetId is nil"},
		{"spoke wide id", NewHubAssetSpokeRequest(hub, wide, spoke).Validate(), "invalid request: assetId is out of uint256 range"},
		{"spoke nil spoke", NewHubAssetSpokeRequest(hub, id, nil).Validate(), "invalid request: spoke is nil"},
		{"underlying nil request", nilUnderlying.Validate(), "invalid request: request is nil"},
		{"underlying nil contract", NewHubUnderlyingRequest(nil, weth).Validate(), "invalid request: contract is nil"},
		{"underlying nil underlying", NewHubUnderlyingRequest(hub, nil).Validate(), "invalid request: underlying is nil"},
		{"index nil request", nilIndex.Validate(), "invalid request: request is nil"},
		{"index nil contract", NewGetSpokeAddressRequest(nil, id, id).Validate(), "invalid request: contract is nil"},
		{"index nil id", NewGetSpokeAddressRequest(hub, nil, id).Validate(), "invalid request: assetId is nil"},
		{"index negative id", NewGetSpokeAddressRequest(hub, negative, id).Validate(), "invalid request: assetId is out of uint256 range"},
		{"index nil index", NewGetSpokeAddressRequest(hub, id, nil).Validate(), "invalid request: index is nil"},
		{"index negative index", NewGetSpokeAddressRequest(hub, id, negative).Validate(), "invalid request: index is out of uint256 range"},
		{"index wide index", NewGetSpokeAddressRequest(hub, id, wide).Validate(), "invalid request: index is out of uint256 range"},
		{"preview nil request", nilPreview.Validate(), "invalid request: request is nil"},
		{"preview nil contract", NewHubPreviewRequest(nil, id, amount).Validate(), "invalid request: contract is nil"},
		{"preview nil id", NewHubPreviewRequest(hub, nil, amount).Validate(), "invalid request: assetId is nil"},
		{"preview wide id", NewHubPreviewRequest(hub, wide, amount).Validate(), "invalid request: assetId is out of uint256 range"},
		{"preview nil amount", NewHubPreviewRequest(hub, id, nil).Validate(), "invalid request: amount is nil"},
		{"preview negative amount", NewHubPreviewRequest(hub, id, negative).Validate(), "invalid request: amount is out of uint256 range"},
		{"preview wide amount", NewHubPreviewRequest(hub, id, wide).Validate(), "invalid request: amount is out of uint256 range"},
	} {
		require.EqualError(t, tc.err, tc.want, tc.name)
	}
}

func TestHubAssetValidate(t *testing.T) {
	var nilAsset *HubAsset
	require.ErrorIs(t, nilAsset.Validate(), bind.ErrInvalidRequest)

	a := &HubAsset{
		Liquidity:           big.NewInt(990),
		RealizedFees:        big.NewInt(0),
		AddedShares:         big.NewInt(1000),
		Swept:               big.NewInt(0),
		PremiumOffsetRay:    big.NewInt(-5),
		DrawnShares:         big.NewInt(100),
		PremiumShares:       big.NewInt(0),
		DrawnIndex:          new(big.Int).Exp(big.NewInt(10), big.NewInt(27), nil),
		DrawnRate:           new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 96), big.NewInt(1)),
		LastUpdateTimestamp: new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 40), big.NewInt(1)),
		DeficitRay:          big.NewInt(0),
	}
	require.NoError(t, a.Validate())

	b := *a
	b.Liquidity = nil
	require.ErrorIs(t, b.Validate(), bind.ErrInvalidRequest)

	b = *a
	b.DeficitRay = big.NewInt(-1)
	require.ErrorIs(t, b.Validate(), bind.ErrInvalidRequest)

	b = *a
	b.DrawnIndex = new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 120), big.NewInt(1))
	require.NoError(t, b.Validate())
	b.DrawnIndex = new(big.Int).Lsh(big.NewInt(1), 120)
	require.ErrorIs(t, b.Validate(), bind.ErrInvalidRequest)

	for _, set := range []func(b *HubAsset, v *big.Int){
		func(b *HubAsset, v *big.Int) { b.Liquidity = v },
		func(b *HubAsset, v *big.Int) { b.RealizedFees = v },
		func(b *HubAsset, v *big.Int) { b.AddedShares = v },
		func(b *HubAsset, v *big.Int) { b.Swept = v },
		func(b *HubAsset, v *big.Int) { b.DrawnShares = v },
		func(b *HubAsset, v *big.Int) { b.PremiumShares = v },
	} {
		b = *a
		set(&b, new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 120), big.NewInt(1)))
		require.NoError(t, b.Validate())
		set(&b, new(big.Int).Lsh(big.NewInt(1), 120))
		require.ErrorIs(t, b.Validate(), bind.ErrInvalidRequest)
	}

	b = *a
	b.DeficitRay = new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 200), big.NewInt(1))
	require.NoError(t, b.Validate())
	b.DeficitRay = new(big.Int).Lsh(big.NewInt(1), 200)
	require.ErrorIs(t, b.Validate(), bind.ErrInvalidRequest)

	b = *a
	b.PremiumOffsetRay = new(big.Int).Neg(new(big.Int).Lsh(big.NewInt(1), 199))
	require.NoError(t, b.Validate())
	b.PremiumOffsetRay = new(big.Int).Sub(b.PremiumOffsetRay, big.NewInt(1))
	require.ErrorIs(t, b.Validate(), bind.ErrInvalidRequest)
	b.PremiumOffsetRay = new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 199), big.NewInt(1))
	require.NoError(t, b.Validate())
	b.PremiumOffsetRay = new(big.Int).Lsh(big.NewInt(1), 199)
	require.ErrorIs(t, b.Validate(), bind.ErrInvalidRequest)
	b.PremiumOffsetRay = nil
	require.ErrorIs(t, b.Validate(), bind.ErrInvalidRequest)

	b = *a
	b.DrawnRate = new(big.Int).Lsh(big.NewInt(1), 96)
	require.ErrorIs(t, b.Validate(), bind.ErrInvalidRequest)

	b = *a
	b.LastUpdateTimestamp = new(big.Int).Lsh(big.NewInt(1), 40)
	require.ErrorIs(t, b.Validate(), bind.ErrInvalidRequest)
}
