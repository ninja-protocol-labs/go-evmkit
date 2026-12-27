package v4

import (
	"context"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"math/big"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/rpc/mocks"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestHubReadsSendCallAndDecode(t *testing.T) {
	hub := types.MustNewAddressFromHex("0xCca852Bc40e560adC3b1Cc58CA5b55638ce826c9")
	spoke := types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")
	weth := types.MustNewAddressFromHex("0xC02aaA39b223FE8D0A0e5C4F27eAD9083C756Cc2")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	opts := bind.NewCallOptions().WithFrom(user).WithBlock("0x1b4")
	id := big.NewInt(7)
	amount := big.NewInt(1_000_000)
	ray := new(big.Int).Exp(big.NewInt(10), big.NewInt(27), nil)
	asset := &HubAsset{
		Liquidity:              big.NewInt(1_000),
		RealizedFees:           big.NewInt(2),
		Decimals:               18,
		AddedShares:            big.NewInt(900),
		Swept:                  big.NewInt(3),
		PremiumOffsetRay:       big.NewInt(-5),
		DrawnShares:            big.NewInt(400),
		PremiumShares:          big.NewInt(50),
		LiquidityFee:           1_000,
		DrawnIndex:             ray,
		DrawnRate:              big.NewInt(5),
		LastUpdateTimestamp:    big.NewInt(1_766_000_000),
		Underlying:             weth,
		IRStrategy:             spoke,
		ReinvestmentController: weth,
		FeeReceiver:            spoke,
		DeficitRay:             big.NewInt(0),
	}

	addrWord, err := abi.Pack(abi.NewTypes(abi.Address), weth)
	require.NoError(t, err)
	intWord, err := abi.Pack(abi.NewTypes(abi.Uint256), big.NewInt(16))
	require.NoError(t, err)
	u8Word, err := abi.Pack(abi.NewTypes(abi.Uint8), uint8(18))
	require.NoError(t, err)
	trueWord, err := abi.Pack(abi.NewTypes(abi.Bool), true)
	require.NoError(t, err)
	pairWord, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint256), big.NewInt(11), big.NewInt(12))
	require.NoError(t, err)
	premiumWord, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Int256), big.NewInt(50), big.NewInt(-5))
	require.NoError(t, err)
	uadWord, err := abi.Pack(abi.NewTypes(abi.Address, abi.Uint8), weth, uint8(18))
	require.NoError(t, err)
	assetWord, err := abi.Pack(getAssetFn.Outputs(), []any{big.NewInt(1_000), big.NewInt(2), uint8(18), big.NewInt(900), big.NewInt(3), big.NewInt(-5), big.NewInt(400), big.NewInt(50), uint16(1_000), ray, big.NewInt(5), big.NewInt(1_766_000_000), weth, spoke, weth, spoke, big.NewInt(0)})
	require.NoError(t, err)
	assetConfigWord, err := abi.Pack(getAssetConfigFn.Outputs(), []any{weth, uint16(1_000), spoke, weth})
	require.NoError(t, err)
	spokeWord, err := abi.Pack(getSpokeFn.Outputs(), []any{big.NewInt(400), big.NewInt(50), big.NewInt(-5), big.NewInt(900), big.NewInt(1_000_000), big.NewInt(500_000), big.NewInt(1_500), true, false, big.NewInt(7)})
	require.NoError(t, err)
	spokeConfigWord, err := abi.Pack(getSpokeConfigFn.Outputs(), []any{big.NewInt(1_000_000), big.NewInt(500_000), big.NewInt(1_500), true, false})
	require.NoError(t, err)

	r := NewHubRequest(hub)
	ar := NewHubAssetRequest(hub, id)
	sr := NewHubAssetSpokeRequest(hub, id, spoke)
	ur := NewHubUnderlyingRequest(hub, weth)
	ir := NewGetSpokeAddressRequest(hub, id, big.NewInt(2))
	pr := NewHubPreviewRequest(hub, id, amount)
	for _, tc := range []struct {
		name   string
		encode func() ([]byte, error)
		result []byte
		call   func(x *Hub) (any, error)
		want   string
	}{
		{"maxAllowedSpokeCap", func() ([]byte, error) { return EncodeMaxAllowedSpokeCap(), nil }, intWord, func(x *Hub) (any, error) { return x.GetMaxAllowedSpokeCap(t.Context(), opts, r) }, "16"},
		{"maxAllowedUnderlyingDecimals", func() ([]byte, error) { return EncodeMaxAllowedUnderlyingDecimals(), nil }, u8Word, func(x *Hub) (any, error) { return x.GetMaxAllowedUnderlyingDecimals(t.Context(), opts, r) }, "18"},
		{"maxRiskPremiumThreshold", func() ([]byte, error) { return EncodeMaxRiskPremiumThreshold(), nil }, intWord, func(x *Hub) (any, error) { return x.GetMaxRiskPremiumThreshold(t.Context(), opts, r) }, "16"},
		{"minAllowedUnderlyingDecimals", func() ([]byte, error) { return EncodeMinAllowedUnderlyingDecimals(), nil }, u8Word, func(x *Hub) (any, error) { return x.GetMinAllowedUnderlyingDecimals(t.Context(), opts, r) }, "18"},
		{"authority", func() ([]byte, error) { return EncodeAuthority(), nil }, addrWord, func(x *Hub) (any, error) { return x.GetAuthority(t.Context(), opts, r) }, weth.String()},
		{"getAssetCount", func() ([]byte, error) { return EncodeGetAssetCount(), nil }, intWord, func(x *Hub) (any, error) { return x.GetAssetCount(t.Context(), opts, r) }, "16"},
		{"getAsset", func() ([]byte, error) { return EncodeGetAsset(id) }, assetWord, func(x *Hub) (any, error) { return x.GetAsset(t.Context(), opts, ar) }, fmt.Sprint(asset)},
		{"getAssetConfig", func() ([]byte, error) { return EncodeGetAssetConfig(id) }, assetConfigWord, func(x *Hub) (any, error) { return x.GetAssetConfig(t.Context(), opts, ar) }, fmt.Sprint(&HubAssetConfig{FeeReceiver: weth, LiquidityFee: 1_000, IRStrategy: spoke, ReinvestmentController: weth})},
		{"getAssetId", func() ([]byte, error) { return EncodeGetAssetID(weth) }, intWord, func(x *Hub) (any, error) { return x.GetAssetID(t.Context(), opts, ur) }, "16"},
		{"isUnderlyingListed", func() ([]byte, error) { return EncodeIsUnderlyingListed(weth) }, trueWord, func(x *Hub) (any, error) { return x.IsUnderlyingListed(t.Context(), opts, ur) }, "true"},
		{"getAssetUnderlyingAndDecimals", func() ([]byte, error) { return EncodeGetAssetUnderlyingAndDecimals(id) }, uadWord, func(x *Hub) (any, error) { return x.GetAssetUnderlyingAndDecimals(t.Context(), opts, ar) }, fmt.Sprint(NewUnderlyingAndDecimals(weth, 18))},
		{"getAddedAssets", func() ([]byte, error) { return EncodeGetAddedAssets(id) }, intWord, func(x *Hub) (any, error) { return x.GetAddedAssets(t.Context(), opts, ar) }, "16"},
		{"getAddedShares", func() ([]byte, error) { return EncodeGetAddedShares(id) }, intWord, func(x *Hub) (any, error) { return x.GetAddedShares(t.Context(), opts, ar) }, "16"},
		{"getAssetAccruedFees", func() ([]byte, error) { return EncodeGetAssetAccruedFees(id) }, intWord, func(x *Hub) (any, error) { return x.GetAssetAccruedFees(t.Context(), opts, ar) }, "16"},
		{"getAssetDeficitRay", func() ([]byte, error) { return EncodeGetAssetDeficitRay(id) }, intWord, func(x *Hub) (any, error) { return x.GetAssetDeficitRay(t.Context(), opts, ar) }, "16"},
		{"getAssetDrawnIndex", func() ([]byte, error) { return EncodeGetAssetDrawnIndex(id) }, intWord, func(x *Hub) (any, error) { return x.GetAssetDrawnIndex(t.Context(), opts, ar) }, "16"},
		{"getAssetDrawnRate", func() ([]byte, error) { return EncodeGetAssetDrawnRate(id) }, intWord, func(x *Hub) (any, error) { return x.GetAssetDrawnRate(t.Context(), opts, ar) }, "16"},
		{"getAssetDrawnShares", func() ([]byte, error) { return EncodeGetAssetDrawnShares(id) }, intWord, func(x *Hub) (any, error) { return x.GetAssetDrawnShares(t.Context(), opts, ar) }, "16"},
		{"getAssetLiquidity", func() ([]byte, error) { return EncodeGetAssetLiquidity(id) }, intWord, func(x *Hub) (any, error) { return x.GetAssetLiquidity(t.Context(), opts, ar) }, "16"},
		{"getAssetOwed", func() ([]byte, error) { return EncodeGetAssetOwed(id) }, pairWord, func(x *Hub) (any, error) { return x.GetAssetOwed(t.Context(), opts, ar) }, "&{11 12}"},
		{"getAssetPremiumData", func() ([]byte, error) { return EncodeGetAssetPremiumData(id) }, premiumWord, func(x *Hub) (any, error) { return x.GetAssetPremiumData(t.Context(), opts, ar) }, "&{50 -5}"},
		{"getAssetPremiumRay", func() ([]byte, error) { return EncodeGetAssetPremiumRay(id) }, intWord, func(x *Hub) (any, error) { return x.GetAssetPremiumRay(t.Context(), opts, ar) }, "16"},
		{"getAssetSwept", func() ([]byte, error) { return EncodeGetAssetSwept(id) }, intWord, func(x *Hub) (any, error) { return x.GetAssetSwept(t.Context(), opts, ar) }, "16"},
		{"getAssetTotalOwed", func() ([]byte, error) { return EncodeGetAssetTotalOwed(id) }, intWord, func(x *Hub) (any, error) { return x.GetAssetTotalOwed(t.Context(), opts, ar) }, "16"},
		{"getSpokeCount", func() ([]byte, error) { return EncodeGetSpokeCount(id) }, intWord, func(x *Hub) (any, error) { return x.GetSpokeCount(t.Context(), opts, ar) }, "16"},
		{"getSpokeAddress", func() ([]byte, error) { return EncodeGetSpokeAddress(id, big.NewInt(2)) }, addrWord, func(x *Hub) (any, error) { return x.GetSpokeAddress(t.Context(), opts, ir) }, weth.String()},
		{"isSpokeListed", func() ([]byte, error) { return EncodeIsSpokeListed(id, spoke) }, trueWord, func(x *Hub) (any, error) { return x.IsSpokeListed(t.Context(), opts, sr) }, "true"},
		{"getSpoke", func() ([]byte, error) { return EncodeGetSpoke(id, spoke) }, spokeWord, func(x *Hub) (any, error) { return x.GetSpoke(t.Context(), opts, sr) }, "&{400 50 -5 900 1000000 500000 1500 true false 7}"},
		{"getSpokeConfig", func() ([]byte, error) { return EncodeGetSpokeConfig(id, spoke) }, spokeConfigWord, func(x *Hub) (any, error) { return x.GetSpokeConfig(t.Context(), opts, sr) }, "&{1000000 500000 1500 true false}"},
		{"getSpokeAddedAssets", func() ([]byte, error) { return EncodeGetSpokeAddedAssets(id, spoke) }, intWord, func(x *Hub) (any, error) { return x.GetSpokeAddedAssets(t.Context(), opts, sr) }, "16"},
		{"getSpokeAddedShares", func() ([]byte, error) { return EncodeGetSpokeAddedShares(id, spoke) }, intWord, func(x *Hub) (any, error) { return x.GetSpokeAddedShares(t.Context(), opts, sr) }, "16"},
		{"getSpokeDeficitRay", func() ([]byte, error) { return EncodeGetSpokeDeficitRay(id, spoke) }, intWord, func(x *Hub) (any, error) { return x.GetSpokeDeficitRay(t.Context(), opts, sr) }, "16"},
		{"getSpokeDrawnShares", func() ([]byte, error) { return EncodeGetSpokeDrawnShares(id, spoke) }, intWord, func(x *Hub) (any, error) { return x.GetSpokeDrawnShares(t.Context(), opts, sr) }, "16"},
		{"getSpokeOwed", func() ([]byte, error) { return EncodeGetSpokeOwed(id, spoke) }, pairWord, func(x *Hub) (any, error) { return x.GetSpokeOwed(t.Context(), opts, sr) }, "&{11 12}"},
		{"getSpokePremiumData", func() ([]byte, error) { return EncodeGetSpokePremiumData(id, spoke) }, premiumWord, func(x *Hub) (any, error) { return x.GetSpokePremiumData(t.Context(), opts, sr) }, "&{50 -5}"},
		{"getSpokePremiumRay", func() ([]byte, error) { return EncodeGetSpokePremiumRay(id, spoke) }, intWord, func(x *Hub) (any, error) { return x.GetSpokePremiumRay(t.Context(), opts, sr) }, "16"},
		{"getSpokeTotalOwed", func() ([]byte, error) { return EncodeGetSpokeTotalOwed(id, spoke) }, intWord, func(x *Hub) (any, error) { return x.GetSpokeTotalOwed(t.Context(), opts, sr) }, "16"},
		{"previewAddByAssets", func() ([]byte, error) { return EncodePreviewAddByAssets(id, amount) }, intWord, func(x *Hub) (any, error) { return x.PreviewAddByAssets(t.Context(), opts, pr) }, "16"},
		{"previewAddByShares", func() ([]byte, error) { return EncodePreviewAddByShares(id, amount) }, intWord, func(x *Hub) (any, error) { return x.PreviewAddByShares(t.Context(), opts, pr) }, "16"},
		{"previewRemoveByAssets", func() ([]byte, error) { return EncodePreviewRemoveByAssets(id, amount) }, intWord, func(x *Hub) (any, error) { return x.PreviewRemoveByAssets(t.Context(), opts, pr) }, "16"},
		{"previewRemoveByShares", func() ([]byte, error) { return EncodePreviewRemoveByShares(id, amount) }, intWord, func(x *Hub) (any, error) { return x.PreviewRemoveByShares(t.Context(), opts, pr) }, "16"},
		{"previewDrawByAssets", func() ([]byte, error) { return EncodePreviewDrawByAssets(id, amount) }, intWord, func(x *Hub) (any, error) { return x.PreviewDrawByAssets(t.Context(), opts, pr) }, "16"},
		{"previewDrawByShares", func() ([]byte, error) { return EncodePreviewDrawByShares(id, amount) }, intWord, func(x *Hub) (any, error) { return x.PreviewDrawByShares(t.Context(), opts, pr) }, "16"},
		{"previewRestoreByAssets", func() ([]byte, error) { return EncodePreviewRestoreByAssets(id, amount) }, intWord, func(x *Hub) (any, error) { return x.PreviewRestoreByAssets(t.Context(), opts, pr) }, "16"},
		{"previewRestoreByShares", func() ([]byte, error) { return EncodePreviewRestoreByShares(id, amount) }, intWord, func(x *Hub) (any, error) { return x.PreviewRestoreByShares(t.Context(), opts, pr) }, "16"},
	} {
		calldata, err := tc.encode()
		require.NoError(t, err, tc.name)
		t.Run(tc.name, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				require.Equal(t, rpc.MethodETHCall, e.Method)
				params, ok := e.Params.([]any)
				require.True(t, ok)
				require.Len(t, params, 2)
				call, ok := params[0].(*rpc.CallArgs)
				require.True(t, ok)
				require.Equal(t, hub.String(), call.To)
				require.Equal(t, user.String(), call.From)
				require.Equal(t, encoding.Hex.EncodePrefixed(calldata), call.Data)
				require.Empty(t, call.Value)
				require.Equal(t, "0x1b4", params[1])
				*e.Result.(*string) = encoding.Hex.EncodePrefixed(tc.result)
				return nil
			}).Once()

			got, err := tc.call(NewHub(c))
			require.NoError(t, err)
			require.Equal(t, tc.want, fmt.Sprint(got))
		})
	}
}

func TestHubReadsRejectMalformedResult(t *testing.T) {
	hub := types.MustNewAddressFromHex("0xCca852Bc40e560adC3b1Cc58CA5b55638ce826c9")
	spoke := types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")
	weth := types.MustNewAddressFromHex("0xC02aaA39b223FE8D0A0e5C4F27eAD9083C756Cc2")
	id := big.NewInt(7)

	for _, result := range []string{"0x", "0xzz", "0x01", "not hex"} {
		t.Run(result, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				*e.Result.(*string) = result
				return nil
			}).Times(45)
			x := NewHubReader(c)
			ctx := t.Context()
			r := NewHubRequest(hub)
			ar := NewHubAssetRequest(hub, id)
			sr := NewHubAssetSpokeRequest(hub, id, spoke)
			ur := NewHubUnderlyingRequest(hub, weth)
			ir := NewGetSpokeAddressRequest(hub, id, id)
			pr := NewHubPreviewRequest(hub, id, id)

			for name, call := range map[string]func() (any, error){
				"maxAllowedSpokeCap":            func() (any, error) { return x.GetMaxAllowedSpokeCap(ctx, nil, r) },
				"maxAllowedUnderlyingDecimals":  func() (any, error) { return x.GetMaxAllowedUnderlyingDecimals(ctx, nil, r) },
				"maxRiskPremiumThreshold":       func() (any, error) { return x.GetMaxRiskPremiumThreshold(ctx, nil, r) },
				"minAllowedUnderlyingDecimals":  func() (any, error) { return x.GetMinAllowedUnderlyingDecimals(ctx, nil, r) },
				"authority":                     func() (any, error) { return x.GetAuthority(ctx, nil, r) },
				"getAssetCount":                 func() (any, error) { return x.GetAssetCount(ctx, nil, r) },
				"getAsset":                      func() (any, error) { return x.GetAsset(ctx, nil, ar) },
				"getAssetConfig":                func() (any, error) { return x.GetAssetConfig(ctx, nil, ar) },
				"getAssetId":                    func() (any, error) { return x.GetAssetID(ctx, nil, ur) },
				"isUnderlyingListed":            func() (any, error) { return x.IsUnderlyingListed(ctx, nil, ur) },
				"getAssetUnderlyingAndDecimals": func() (any, error) { return x.GetAssetUnderlyingAndDecimals(ctx, nil, ar) },
				"getAddedAssets":                func() (any, error) { return x.GetAddedAssets(ctx, nil, ar) },
				"getAddedShares":                func() (any, error) { return x.GetAddedShares(ctx, nil, ar) },
				"getAssetAccruedFees":           func() (any, error) { return x.GetAssetAccruedFees(ctx, nil, ar) },
				"getAssetDeficitRay":            func() (any, error) { return x.GetAssetDeficitRay(ctx, nil, ar) },
				"getAssetDrawnIndex":            func() (any, error) { return x.GetAssetDrawnIndex(ctx, nil, ar) },
				"getAssetDrawnRate":             func() (any, error) { return x.GetAssetDrawnRate(ctx, nil, ar) },
				"getAssetDrawnShares":           func() (any, error) { return x.GetAssetDrawnShares(ctx, nil, ar) },
				"getAssetLiquidity":             func() (any, error) { return x.GetAssetLiquidity(ctx, nil, ar) },
				"getAssetOwed":                  func() (any, error) { return x.GetAssetOwed(ctx, nil, ar) },
				"getAssetPremiumData":           func() (any, error) { return x.GetAssetPremiumData(ctx, nil, ar) },
				"getAssetPremiumRay":            func() (any, error) { return x.GetAssetPremiumRay(ctx, nil, ar) },
				"getAssetSwept":                 func() (any, error) { return x.GetAssetSwept(ctx, nil, ar) },
				"getAssetTotalOwed":             func() (any, error) { return x.GetAssetTotalOwed(ctx, nil, ar) },
				"getSpokeCount":                 func() (any, error) { return x.GetSpokeCount(ctx, nil, ar) },
				"getSpokeAddress":               func() (any, error) { return x.GetSpokeAddress(ctx, nil, ir) },
				"isSpokeListed":                 func() (any, error) { return x.IsSpokeListed(ctx, nil, sr) },
				"getSpoke":                      func() (any, error) { return x.GetSpoke(ctx, nil, sr) },
				"getSpokeConfig":                func() (any, error) { return x.GetSpokeConfig(ctx, nil, sr) },
				"getSpokeAddedAssets":           func() (any, error) { return x.GetSpokeAddedAssets(ctx, nil, sr) },
				"getSpokeAddedShares":           func() (any, error) { return x.GetSpokeAddedShares(ctx, nil, sr) },
				"getSpokeDeficitRay":            func() (any, error) { return x.GetSpokeDeficitRay(ctx, nil, sr) },
				"getSpokeDrawnShares":           func() (any, error) { return x.GetSpokeDrawnShares(ctx, nil, sr) },
				"getSpokeOwed":                  func() (any, error) { return x.GetSpokeOwed(ctx, nil, sr) },
				"getSpokePremiumData":           func() (any, error) { return x.GetSpokePremiumData(ctx, nil, sr) },
				"getSpokePremiumRay":            func() (any, error) { return x.GetSpokePremiumRay(ctx, nil, sr) },
				"getSpokeTotalOwed":             func() (any, error) { return x.GetSpokeTotalOwed(ctx, nil, sr) },
				"previewAddByAssets":            func() (any, error) { return x.PreviewAddByAssets(ctx, nil, pr) },
				"previewAddByShares":            func() (any, error) { return x.PreviewAddByShares(ctx, nil, pr) },
				"previewRemoveByAssets":         func() (any, error) { return x.PreviewRemoveByAssets(ctx, nil, pr) },
				"previewRemoveByShares":         func() (any, error) { return x.PreviewRemoveByShares(ctx, nil, pr) },
				"previewDrawByAssets":           func() (any, error) { return x.PreviewDrawByAssets(ctx, nil, pr) },
				"previewDrawByShares":           func() (any, error) { return x.PreviewDrawByShares(ctx, nil, pr) },
				"previewRestoreByAssets":        func() (any, error) { return x.PreviewRestoreByAssets(ctx, nil, pr) },
				"previewRestoreByShares":        func() (any, error) { return x.PreviewRestoreByShares(ctx, nil, pr) },
			} {
				_, err := call()
				require.ErrorContains(t, err, "aavev4: "+name+": ", name)
			}
		})
	}
}

func TestHubReadsMapRevertAndTransportErrors(t *testing.T) {
	hub := types.MustNewAddressFromHex("0xCca852Bc40e560adC3b1Cc58CA5b55638ce826c9")
	weth := types.MustNewAddressFromHex("0xC02aaA39b223FE8D0A0e5C4F27eAD9083C756Cc2")

	revert := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0xb77e1e0f"`)}
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(fmt.Errorf("rpc: eth_call: %w", revert)).Once()
	id, err := NewHubReader(c).GetAssetID(t.Context(), nil, NewHubUnderlyingRequest(hub, weth))
	require.Nil(t, id)
	require.ErrorIs(t, err, ErrAssetNotListed)
	var rpcErr *rpc.ResponseError
	require.ErrorAs(t, err, &rpcErr)
	require.ErrorContains(t, err, "aavev4: getAssetId: ")

	dial := errors.New("dial tcp: connection refused")
	c = mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(dial).Once()
	asset, err := NewHubReader(c).GetAsset(t.Context(), nil, NewHubAssetRequest(hub, big.NewInt(0)))
	require.Nil(t, asset)
	require.ErrorIs(t, err, dial)
	require.False(t, errors.Is(err, ErrUnknown))
}

func TestHubMethodsRejectInvalidRequestWithoutRPC(t *testing.T) {
	x := NewHub(mocks.NewClient(t))
	ctx := t.Context()

	for name, call := range map[string]func() (any, error){
		"maxAllowedSpokeCap":            func() (any, error) { return x.GetMaxAllowedSpokeCap(ctx, nil, nil) },
		"maxAllowedUnderlyingDecimals":  func() (any, error) { return x.GetMaxAllowedUnderlyingDecimals(ctx, nil, nil) },
		"maxRiskPremiumThreshold":       func() (any, error) { return x.GetMaxRiskPremiumThreshold(ctx, nil, nil) },
		"minAllowedUnderlyingDecimals":  func() (any, error) { return x.GetMinAllowedUnderlyingDecimals(ctx, nil, nil) },
		"authority":                     func() (any, error) { return x.GetAuthority(ctx, nil, nil) },
		"getAssetCount":                 func() (any, error) { return x.GetAssetCount(ctx, nil, nil) },
		"getAsset":                      func() (any, error) { return x.GetAsset(ctx, nil, nil) },
		"getAssetConfig":                func() (any, error) { return x.GetAssetConfig(ctx, nil, nil) },
		"getAssetId":                    func() (any, error) { return x.GetAssetID(ctx, nil, nil) },
		"isUnderlyingListed":            func() (any, error) { return x.IsUnderlyingListed(ctx, nil, nil) },
		"getAssetUnderlyingAndDecimals": func() (any, error) { return x.GetAssetUnderlyingAndDecimals(ctx, nil, nil) },
		"getAddedAssets":                func() (any, error) { return x.GetAddedAssets(ctx, nil, nil) },
		"getAddedShares":                func() (any, error) { return x.GetAddedShares(ctx, nil, nil) },
		"getAssetAccruedFees":           func() (any, error) { return x.GetAssetAccruedFees(ctx, nil, nil) },
		"getAssetDeficitRay":            func() (any, error) { return x.GetAssetDeficitRay(ctx, nil, nil) },
		"getAssetDrawnIndex":            func() (any, error) { return x.GetAssetDrawnIndex(ctx, nil, nil) },
		"getAssetDrawnRate":             func() (any, error) { return x.GetAssetDrawnRate(ctx, nil, nil) },
		"getAssetDrawnShares":           func() (any, error) { return x.GetAssetDrawnShares(ctx, nil, nil) },
		"getAssetLiquidity":             func() (any, error) { return x.GetAssetLiquidity(ctx, nil, nil) },
		"getAssetOwed":                  func() (any, error) { return x.GetAssetOwed(ctx, nil, nil) },
		"getAssetPremiumData":           func() (any, error) { return x.GetAssetPremiumData(ctx, nil, nil) },
		"getAssetPremiumRay":            func() (any, error) { return x.GetAssetPremiumRay(ctx, nil, nil) },
		"getAssetSwept":                 func() (any, error) { return x.GetAssetSwept(ctx, nil, nil) },
		"getAssetTotalOwed":             func() (any, error) { return x.GetAssetTotalOwed(ctx, nil, nil) },
		"getSpokeCount":                 func() (any, error) { return x.GetSpokeCount(ctx, nil, nil) },
		"getSpokeAddress":               func() (any, error) { return x.GetSpokeAddress(ctx, nil, nil) },
		"isSpokeListed":                 func() (any, error) { return x.IsSpokeListed(ctx, nil, nil) },
		"getSpoke":                      func() (any, error) { return x.GetSpoke(ctx, nil, nil) },
		"getSpokeConfig":                func() (any, error) { return x.GetSpokeConfig(ctx, nil, nil) },
		"getSpokeAddedAssets":           func() (any, error) { return x.GetSpokeAddedAssets(ctx, nil, nil) },
		"getSpokeAddedShares":           func() (any, error) { return x.GetSpokeAddedShares(ctx, nil, nil) },
		"getSpokeDeficitRay":            func() (any, error) { return x.GetSpokeDeficitRay(ctx, nil, nil) },
		"getSpokeDrawnShares":           func() (any, error) { return x.GetSpokeDrawnShares(ctx, nil, nil) },
		"getSpokeOwed":                  func() (any, error) { return x.GetSpokeOwed(ctx, nil, nil) },
		"getSpokePremiumData":           func() (any, error) { return x.GetSpokePremiumData(ctx, nil, nil) },
		"getSpokePremiumRay":            func() (any, error) { return x.GetSpokePremiumRay(ctx, nil, nil) },
		"getSpokeTotalOwed":             func() (any, error) { return x.GetSpokeTotalOwed(ctx, nil, nil) },
		"previewAddByAssets":            func() (any, error) { return x.PreviewAddByAssets(ctx, nil, nil) },
		"previewAddByShares":            func() (any, error) { return x.PreviewAddByShares(ctx, nil, nil) },
		"previewRemoveByAssets":         func() (any, error) { return x.PreviewRemoveByAssets(ctx, nil, nil) },
		"previewRemoveByShares":         func() (any, error) { return x.PreviewRemoveByShares(ctx, nil, nil) },
		"previewDrawByAssets":           func() (any, error) { return x.PreviewDrawByAssets(ctx, nil, nil) },
		"previewDrawByShares":           func() (any, error) { return x.PreviewDrawByShares(ctx, nil, nil) },
		"previewRestoreByAssets":        func() (any, error) { return x.PreviewRestoreByAssets(ctx, nil, nil) },
		"previewRestoreByShares":        func() (any, error) { return x.PreviewRestoreByShares(ctx, nil, nil) },
	} {
		_, err := call()
		require.ErrorIs(t, err, bind.ErrInvalidRequest, name)
		require.ErrorContains(t, err, "aavev4: "+name+": ", name)
	}
}
