package v4

import (
	"fmt"
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestHubFunctionSelectors(t *testing.T) {
	for _, tc := range []struct {
		name string
		fn   *abi.Function
		want string
	}{
		{"maxAllowedSpokeCapFn", maxAllowedSpokeCapFn, "0xa0b3d9d8"},
		{"maxAllowedUnderlyingDecimalsFn", maxAllowedUnderlyingDecimalsFn, "0xf8998605"},
		{"maxRiskPremiumThresholdFn", maxRiskPremiumThresholdFn, "0x33697066"},
		{"minAllowedUnderlyingDecimalsFn", minAllowedUnderlyingDecimalsFn, "0xf91ebd52"},
		{"authorityFn", authorityFn, "0xbf7e214f"},
		{"getAssetCountFn", getAssetCountFn, "0xa0aead4d"},
		{"getAssetFn", getAssetFn, "0xeac8f5b8"},
		{"getAssetConfigFn", getAssetConfigFn, "0xde31ea9f"},
		{"getAssetIDFn", getAssetIDFn, "0xd6abe642"},
		{"isUnderlyingListedFn", isUnderlyingListedFn, "0x0c90e7fe"},
		{"getAssetUnderlyingAndDecimalsFn", getAssetUnderlyingAndDecimalsFn, "0xde079b57"},
		{"getAddedAssetsFn", getAddedAssetsFn, "0x24ba667f"},
		{"getAddedSharesFn", getAddedSharesFn, "0xb0745f2b"},
		{"getAssetAccruedFeesFn", getAssetAccruedFeesFn, "0xf51f1a35"},
		{"getAssetDeficitRayFn", getAssetDeficitRayFn, "0xd5d15a11"},
		{"getAssetDrawnIndexFn", getAssetDrawnIndexFn, "0xb5f460c8"},
		{"getAssetDrawnRateFn", getAssetDrawnRateFn, "0x8accc4a3"},
		{"getAssetDrawnSharesFn", getAssetDrawnSharesFn, "0x7658c644"},
		{"getAssetLiquidityFn", getAssetLiquidityFn, "0x9f9b1990"},
		{"getAssetOwedFn", getAssetOwedFn, "0x152ee0d3"},
		{"getAssetPremiumDataFn", getAssetPremiumDataFn, "0x39921637"},
		{"getAssetPremiumRayFn", getAssetPremiumRayFn, "0x403d7778"},
		{"getAssetSweptFn", getAssetSweptFn, "0x41a009eb"},
		{"getAssetTotalOwedFn", getAssetTotalOwedFn, "0x0752c44c"},
		{"getSpokeCountFn", getSpokeCountFn, "0x58a54078"},
		{"getSpokeAddressFn", getSpokeAddressFn, "0x132a8bea"},
		{"isSpokeListedFn", isSpokeListedFn, "0x1901057d"},
		{"getSpokeFn", getSpokeFn, "0xfce56a0b"},
		{"getSpokeConfigFn", getSpokeConfigFn, "0xf701f06e"},
		{"getSpokeAddedAssetsFn", getSpokeAddedAssetsFn, "0x9c7ee64f"},
		{"getSpokeAddedSharesFn", getSpokeAddedSharesFn, "0xe5c92745"},
		{"getSpokeDeficitRayFn", getSpokeDeficitRayFn, "0x21a3bebc"},
		{"getSpokeDrawnSharesFn", getSpokeDrawnSharesFn, "0x5ff1c482"},
		{"getSpokeOwedFn", getSpokeOwedFn, "0x3c9a9ee5"},
		{"getSpokePremiumDataFn", getSpokePremiumDataFn, "0xc435e928"},
		{"getSpokePremiumRayFn", getSpokePremiumRayFn, "0xd3c6a11d"},
		{"getSpokeTotalOwedFn", getSpokeTotalOwedFn, "0xefdba7c0"},
		{"previewAddByAssetsFn", previewAddByAssetsFn, "0xceb233b3"},
		{"previewAddBySharesFn", previewAddBySharesFn, "0x80c099f4"},
		{"previewRemoveByAssetsFn", previewRemoveByAssetsFn, "0xf8447aaf"},
		{"previewRemoveBySharesFn", previewRemoveBySharesFn, "0xc04d164e"},
		{"previewDrawByAssetsFn", previewDrawByAssetsFn, "0x228e731f"},
		{"previewDrawBySharesFn", previewDrawBySharesFn, "0x3a445c4e"},
		{"previewRestoreByAssetsFn", previewRestoreByAssetsFn, "0xaab9eb07"},
		{"previewRestoreBySharesFn", previewRestoreBySharesFn, "0x5e39616d"},
	} {
		sel := tc.fn.Selector()
		require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(sel[:]), tc.name)
	}
}

func TestHubCalldata(t *testing.T) {
	spoke := types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")
	weth := types.MustNewAddressFromHex("0xC02aaA39b223FE8D0A0e5C4F27eAD9083C756Cc2")
	seven := big.NewInt(7)
	amount := big.NewInt(1_000_000)

	require.Equal(t, "0xa0b3d9d8", encoding.Hex.EncodePrefixed(EncodeMaxAllowedSpokeCap()))
	require.Equal(t, "0xf8998605", encoding.Hex.EncodePrefixed(EncodeMaxAllowedUnderlyingDecimals()))
	require.Equal(t, "0x33697066", encoding.Hex.EncodePrefixed(EncodeMaxRiskPremiumThreshold()))
	require.Equal(t, "0xf91ebd52", encoding.Hex.EncodePrefixed(EncodeMinAllowedUnderlyingDecimals()))
	require.Equal(t, "0xbf7e214f", encoding.Hex.EncodePrefixed(EncodeAuthority()))
	require.Equal(t, "0xa0aead4d", encoding.Hex.EncodePrefixed(EncodeGetAssetCount()))

	for _, tc := range []struct {
		name   string
		encode func() ([]byte, error)
		want   string
	}{
		{"getAsset", func() ([]byte, error) { return EncodeGetAsset(seven) }, "0xeac8f5b80000000000000000000000000000000000000000000000000000000000000007"},
		{"getAssetConfig", func() ([]byte, error) { return EncodeGetAssetConfig(seven) }, "0xde31ea9f0000000000000000000000000000000000000000000000000000000000000007"},
		{"getAssetId", func() ([]byte, error) { return EncodeGetAssetID(weth) }, "0xd6abe642000000000000000000000000c02aaa39b223fe8d0a0e5c4f27ead9083c756cc2"},
		{"isUnderlyingListed", func() ([]byte, error) { return EncodeIsUnderlyingListed(weth) }, "0x0c90e7fe000000000000000000000000c02aaa39b223fe8d0a0e5c4f27ead9083c756cc2"},
		{"getAssetUnderlyingAndDecimals", func() ([]byte, error) { return EncodeGetAssetUnderlyingAndDecimals(seven) }, "0xde079b570000000000000000000000000000000000000000000000000000000000000007"},
		{"getAddedAssets", func() ([]byte, error) { return EncodeGetAddedAssets(seven) }, "0x24ba667f0000000000000000000000000000000000000000000000000000000000000007"},
		{"getAddedShares", func() ([]byte, error) { return EncodeGetAddedShares(seven) }, "0xb0745f2b0000000000000000000000000000000000000000000000000000000000000007"},
		{"getAssetAccruedFees", func() ([]byte, error) { return EncodeGetAssetAccruedFees(seven) }, "0xf51f1a350000000000000000000000000000000000000000000000000000000000000007"},
		{"getAssetDeficitRay", func() ([]byte, error) { return EncodeGetAssetDeficitRay(seven) }, "0xd5d15a110000000000000000000000000000000000000000000000000000000000000007"},
		{"getAssetDrawnIndex", func() ([]byte, error) { return EncodeGetAssetDrawnIndex(seven) }, "0xb5f460c80000000000000000000000000000000000000000000000000000000000000007"},
		{"getAssetDrawnRate", func() ([]byte, error) { return EncodeGetAssetDrawnRate(seven) }, "0x8accc4a30000000000000000000000000000000000000000000000000000000000000007"},
		{"getAssetDrawnShares", func() ([]byte, error) { return EncodeGetAssetDrawnShares(seven) }, "0x7658c6440000000000000000000000000000000000000000000000000000000000000007"},
		{"getAssetLiquidity", func() ([]byte, error) { return EncodeGetAssetLiquidity(seven) }, "0x9f9b19900000000000000000000000000000000000000000000000000000000000000007"},
		{"getAssetOwed", func() ([]byte, error) { return EncodeGetAssetOwed(seven) }, "0x152ee0d30000000000000000000000000000000000000000000000000000000000000007"},
		{"getAssetPremiumData", func() ([]byte, error) { return EncodeGetAssetPremiumData(seven) }, "0x399216370000000000000000000000000000000000000000000000000000000000000007"},
		{"getAssetPremiumRay", func() ([]byte, error) { return EncodeGetAssetPremiumRay(seven) }, "0x403d77780000000000000000000000000000000000000000000000000000000000000007"},
		{"getAssetSwept", func() ([]byte, error) { return EncodeGetAssetSwept(seven) }, "0x41a009eb0000000000000000000000000000000000000000000000000000000000000007"},
		{"getAssetTotalOwed", func() ([]byte, error) { return EncodeGetAssetTotalOwed(seven) }, "0x0752c44c0000000000000000000000000000000000000000000000000000000000000007"},
		{"getSpokeCount", func() ([]byte, error) { return EncodeGetSpokeCount(seven) }, "0x58a540780000000000000000000000000000000000000000000000000000000000000007"},
		{"getSpokeAddress", func() ([]byte, error) { return EncodeGetSpokeAddress(seven, big.NewInt(2)) }, "0x132a8bea00000000000000000000000000000000000000000000000000000000000000070000000000000000000000000000000000000000000000000000000000000002"},
		{"isSpokeListed", func() ([]byte, error) { return EncodeIsSpokeListed(seven, spoke) }, "0x1901057d000000000000000000000000000000000000000000000000000000000000000700000000000000000000000094e7a5dcbe816e498b89ab752661904e2f56c485"},
		{"getSpoke", func() ([]byte, error) { return EncodeGetSpoke(seven, spoke) }, "0xfce56a0b000000000000000000000000000000000000000000000000000000000000000700000000000000000000000094e7a5dcbe816e498b89ab752661904e2f56c485"},
		{"getSpokeConfig", func() ([]byte, error) { return EncodeGetSpokeConfig(seven, spoke) }, "0xf701f06e000000000000000000000000000000000000000000000000000000000000000700000000000000000000000094e7a5dcbe816e498b89ab752661904e2f56c485"},
		{"getSpokeAddedAssets", func() ([]byte, error) { return EncodeGetSpokeAddedAssets(seven, spoke) }, "0x9c7ee64f000000000000000000000000000000000000000000000000000000000000000700000000000000000000000094e7a5dcbe816e498b89ab752661904e2f56c485"},
		{"getSpokeAddedShares", func() ([]byte, error) { return EncodeGetSpokeAddedShares(seven, spoke) }, "0xe5c92745000000000000000000000000000000000000000000000000000000000000000700000000000000000000000094e7a5dcbe816e498b89ab752661904e2f56c485"},
		{"getSpokeDeficitRay", func() ([]byte, error) { return EncodeGetSpokeDeficitRay(seven, spoke) }, "0x21a3bebc000000000000000000000000000000000000000000000000000000000000000700000000000000000000000094e7a5dcbe816e498b89ab752661904e2f56c485"},
		{"getSpokeDrawnShares", func() ([]byte, error) { return EncodeGetSpokeDrawnShares(seven, spoke) }, "0x5ff1c482000000000000000000000000000000000000000000000000000000000000000700000000000000000000000094e7a5dcbe816e498b89ab752661904e2f56c485"},
		{"getSpokeOwed", func() ([]byte, error) { return EncodeGetSpokeOwed(seven, spoke) }, "0x3c9a9ee5000000000000000000000000000000000000000000000000000000000000000700000000000000000000000094e7a5dcbe816e498b89ab752661904e2f56c485"},
		{"getSpokePremiumData", func() ([]byte, error) { return EncodeGetSpokePremiumData(seven, spoke) }, "0xc435e928000000000000000000000000000000000000000000000000000000000000000700000000000000000000000094e7a5dcbe816e498b89ab752661904e2f56c485"},
		{"getSpokePremiumRay", func() ([]byte, error) { return EncodeGetSpokePremiumRay(seven, spoke) }, "0xd3c6a11d000000000000000000000000000000000000000000000000000000000000000700000000000000000000000094e7a5dcbe816e498b89ab752661904e2f56c485"},
		{"getSpokeTotalOwed", func() ([]byte, error) { return EncodeGetSpokeTotalOwed(seven, spoke) }, "0xefdba7c0000000000000000000000000000000000000000000000000000000000000000700000000000000000000000094e7a5dcbe816e498b89ab752661904e2f56c485"},
		{"previewAddByAssets", func() ([]byte, error) { return EncodePreviewAddByAssets(seven, amount) }, "0xceb233b3000000000000000000000000000000000000000000000000000000000000000700000000000000000000000000000000000000000000000000000000000f4240"},
		{"previewAddByShares", func() ([]byte, error) { return EncodePreviewAddByShares(seven, amount) }, "0x80c099f4000000000000000000000000000000000000000000000000000000000000000700000000000000000000000000000000000000000000000000000000000f4240"},
		{"previewRemoveByAssets", func() ([]byte, error) { return EncodePreviewRemoveByAssets(seven, amount) }, "0xf8447aaf000000000000000000000000000000000000000000000000000000000000000700000000000000000000000000000000000000000000000000000000000f4240"},
		{"previewRemoveByShares", func() ([]byte, error) { return EncodePreviewRemoveByShares(seven, amount) }, "0xc04d164e000000000000000000000000000000000000000000000000000000000000000700000000000000000000000000000000000000000000000000000000000f4240"},
		{"previewDrawByAssets", func() ([]byte, error) { return EncodePreviewDrawByAssets(seven, amount) }, "0x228e731f000000000000000000000000000000000000000000000000000000000000000700000000000000000000000000000000000000000000000000000000000f4240"},
		{"previewDrawByShares", func() ([]byte, error) { return EncodePreviewDrawByShares(seven, amount) }, "0x3a445c4e000000000000000000000000000000000000000000000000000000000000000700000000000000000000000000000000000000000000000000000000000f4240"},
		{"previewRestoreByAssets", func() ([]byte, error) { return EncodePreviewRestoreByAssets(seven, amount) }, "0xaab9eb07000000000000000000000000000000000000000000000000000000000000000700000000000000000000000000000000000000000000000000000000000f4240"},
		{"previewRestoreByShares", func() ([]byte, error) { return EncodePreviewRestoreByShares(seven, amount) }, "0x5e39616d000000000000000000000000000000000000000000000000000000000000000700000000000000000000000000000000000000000000000000000000000f4240"},
	} {
		data, err := tc.encode()
		require.NoError(t, err, tc.name)
		require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(data), tc.name)
	}
}

func TestHubEncodeRejectsOutOfRangeIDs(t *testing.T) {
	spoke := types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")
	wide := new(big.Int).Lsh(big.NewInt(1), 256)

	_, err := EncodeGetAsset(big.NewInt(-1))
	require.ErrorIs(t, err, abi.ErrIntegerOutOfRange)
	require.ErrorContains(t, err, "aavev4: encodeGetAsset: ")
	_, err = EncodeGetSpokeOwed(wide, spoke)
	require.ErrorIs(t, err, abi.ErrIntegerOutOfRange)
	require.ErrorContains(t, err, "aavev4: encodeGetSpokeOwed: ")
	_, err = EncodeGetSpokeAddress(big.NewInt(1), wide)
	require.ErrorIs(t, err, abi.ErrIntegerOutOfRange)
	require.ErrorContains(t, err, "aavev4: encodeGetSpokeAddress: ")
	_, err = EncodePreviewAddByAssets(big.NewInt(1), wide)
	require.ErrorIs(t, err, abi.ErrIntegerOutOfRange)
	require.ErrorContains(t, err, "aavev4: encodePreviewAddByAssets: ")
}

func TestHubDecodeAsset(t *testing.T) {
	data, err := encoding.Hex.Decode("0x00000000000000000000000000000000000000000000000000000000000003e80000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000600000000000000000000000000000000000000000000000000000000000003840000000000000000000000000000000000000000000000000000000000000003fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffb0000000000000000000000000000000000000000000000000000000000000190000000000000000000000000000000000000000000000000000000000000003200000000000000000000000000000000000000000000000000000000000003e80000000000000000000000000000000000000000033b2e3c9fd0803ce8000000000000000000000000000000000000000000000000295be96e640669720000000000000000000000000000000000000000000000000000000000000069430580000000000000000000000000c02aaa39b223fe8d0a0e5c4f27ead9083c756cc200000000000000000000000094e7a5dcbe816e498b89ab752661904e2f56c4850000000000000000000000000000000000000000000000000000000000000000000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d520000000000000000000000000000000000000000000000000000000000000000")
	require.NoError(t, err)

	a, err := DecodeGetAsset(data)
	require.NoError(t, err)
	require.Equal(t, "1000 2 6 900 3 -5 400 50 1000", fmt.Sprint(a.Liquidity, a.RealizedFees, a.Decimals, a.AddedShares, a.Swept, a.PremiumOffsetRay, a.DrawnShares, a.PremiumShares, a.LiquidityFee))
	require.Equal(t, "1000000000000000000000000000 50000000000000000000000000 1766000000 0", fmt.Sprint(a.DrawnIndex, a.DrawnRate, a.LastUpdateTimestamp, a.DeficitRay))
	require.True(t, a.Underlying.Equal(types.MustNewAddressFromHex("0xC02aaA39b223FE8D0A0e5C4F27eAD9083C756Cc2")))
	require.True(t, a.IRStrategy.Equal(types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")))
	require.True(t, a.ReinvestmentController.Equal(types.MustNewAddressFromHex("0x0000000000000000000000000000000000000000")))
	require.True(t, a.FeeReceiver.Equal(types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")))

	_, err = DecodeGetAsset(data[:len(data)-1])
	require.ErrorContains(t, err, "aavev4: decodeGetAsset: ")
	wide := append([]byte{}, data...)
	wide[2*32+30] = 0x01
	_, err = DecodeGetAsset(wide)
	require.ErrorIs(t, err, abi.ErrIntegerOutOfRange)
	unsigned := append([]byte{}, data...)
	unsigned[16] = 0x01
	_, err = DecodeGetAsset(unsigned)
	require.ErrorIs(t, err, abi.ErrIntegerOutOfRange)
}

func TestHubDecodeSpoke(t *testing.T) {
	data, err := encoding.Hex.Decode("0x00000000000000000000000000000000000000000000000000000000000001900000000000000000000000000000000000000000000000000000000000000032fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffb000000000000000000000000000000000000000000000000000000000000038400000000000000000000000000000000000000000000000000000000000f4240000000000000000000000000000000000000000000000000000000000007a12000000000000000000000000000000000000000000000000000000000000005dc000000000000000000000000000000000000000000000000000000000000000100000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000007")
	require.NoError(t, err)

	s, err := DecodeGetSpoke(data)
	require.NoError(t, err)
	require.Equal(t, "400 50 -5 900 1000000 500000 1500 true false 7", fmt.Sprint(s.DrawnShares, s.PremiumShares, s.PremiumOffsetRay, s.AddedShares, s.AddCap, s.DrawCap, s.RiskPremiumThreshold, s.Active, s.Halted, s.DeficitRay))

	_, err = DecodeGetSpoke(data[:len(data)-1])
	require.ErrorContains(t, err, "aavev4: decodeGetSpoke: ")
	flag := append([]byte{}, data...)
	flag[7*32+31] = 0x02
	_, err = DecodeGetSpoke(flag)
	require.Error(t, err)
	wide := append([]byte{}, data...)
	wide[4*32+26] = 0x01
	_, err = DecodeGetSpoke(wide)
	require.ErrorIs(t, err, abi.ErrIntegerOutOfRange)
}

func TestHubDecodeTuples(t *testing.T) {
	weth := types.MustNewAddressFromHex("0xC02aaA39b223FE8D0A0e5C4F27eAD9083C756Cc2")
	spoke := types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")

	config, err := abi.Pack(getAssetConfigFn.Outputs(), []any{weth, uint16(1_000), spoke, weth})
	require.NoError(t, err)
	c, err := DecodeGetAssetConfig(config)
	require.NoError(t, err)
	require.Equal(t, fmt.Sprint(weth, 1000, spoke, weth), fmt.Sprint(c.FeeReceiver, c.LiquidityFee, c.IRStrategy, c.ReinvestmentController))

	spokeConfig, err := abi.Pack(getSpokeConfigFn.Outputs(), []any{big.NewInt(1_000_000), big.NewInt(500_000), big.NewInt(1_500), true, false})
	require.NoError(t, err)
	sc, err := DecodeGetSpokeConfig(spokeConfig)
	require.NoError(t, err)
	require.Equal(t, "1000000 500000 1500 true false", fmt.Sprint(sc.AddCap, sc.DrawCap, sc.RiskPremiumThreshold, sc.Active, sc.Halted))

	owed, err := abi.Pack(getAssetOwedFn.Outputs(), big.NewInt(11), big.NewInt(12))
	require.NoError(t, err)
	ao, err := DecodeGetAssetOwed(owed)
	require.NoError(t, err)
	require.Equal(t, NewDebt(big.NewInt(11), big.NewInt(12)), ao)
	so, err := DecodeGetSpokeOwed(owed)
	require.NoError(t, err)
	require.Equal(t, NewDebt(big.NewInt(11), big.NewInt(12)), so)

	premium, err := abi.Pack(getAssetPremiumDataFn.Outputs(), big.NewInt(50), big.NewInt(-5))
	require.NoError(t, err)
	ap, err := DecodeGetAssetPremiumData(premium)
	require.NoError(t, err)
	require.Equal(t, NewPremiumData(big.NewInt(50), big.NewInt(-5)), ap)
	sp, err := DecodeGetSpokePremiumData(premium)
	require.NoError(t, err)
	require.Equal(t, NewPremiumData(big.NewInt(50), big.NewInt(-5)), sp)

	uad, err := abi.Pack(getAssetUnderlyingAndDecimalsFn.Outputs(), weth, uint8(18))
	require.NoError(t, err)
	u, err := DecodeGetAssetUnderlyingAndDecimals(uad)
	require.NoError(t, err)
	require.Equal(t, NewUnderlyingAndDecimals(weth, 18), u)

	for name, decode := range map[string]func([]byte) (any, error){
		"decodeGetAsset":                      func(b []byte) (any, error) { return DecodeGetAsset(b) },
		"decodeGetAssetConfig":                func(b []byte) (any, error) { return DecodeGetAssetConfig(b) },
		"decodeGetSpoke":                      func(b []byte) (any, error) { return DecodeGetSpoke(b) },
		"decodeGetSpokeConfig":                func(b []byte) (any, error) { return DecodeGetSpokeConfig(b) },
		"decodeGetAssetOwed":                  func(b []byte) (any, error) { return DecodeGetAssetOwed(b) },
		"decodeGetSpokeOwed":                  func(b []byte) (any, error) { return DecodeGetSpokeOwed(b) },
		"decodeGetAssetPremiumData":           func(b []byte) (any, error) { return DecodeGetAssetPremiumData(b) },
		"decodeGetSpokePremiumData":           func(b []byte) (any, error) { return DecodeGetSpokePremiumData(b) },
		"decodeGetAssetUnderlyingAndDecimals": func(b []byte) (any, error) { return DecodeGetAssetUnderlyingAndDecimals(b) },
		"decodeMaxAllowedSpokeCap":            func(b []byte) (any, error) { return DecodeMaxAllowedSpokeCap(b) },
		"decodeMaxAllowedUnderlyingDecimals":  func(b []byte) (any, error) { return DecodeMaxAllowedUnderlyingDecimals(b) },
		"decodeAuthority":                     func(b []byte) (any, error) { return DecodeAuthority(b) },
		"decodeGetAssetCount":                 func(b []byte) (any, error) { return DecodeGetAssetCount(b) },
		"decodeIsSpokeListed":                 func(b []byte) (any, error) { return DecodeIsSpokeListed(b) },
		"decodePreviewAddByAssets":            func(b []byte) (any, error) { return DecodePreviewAddByAssets(b) },
	} {
		_, err := decode([]byte{0x01})
		require.ErrorContains(t, err, "aavev4: "+name+": ", name)
	}

	narrow := append([]byte{}, uad...)
	narrow[62] = 0x01
	_, err = DecodeGetAssetUnderlyingAndDecimals(narrow)
	require.ErrorIs(t, err, abi.ErrIntegerOutOfRange)
	capWord, err := abi.Pack(maxAllowedSpokeCapFn.Outputs(), big.NewInt(1))
	require.NoError(t, err)
	capWord[26] = 0x01
	_, err = DecodeMaxAllowedSpokeCap(capWord)
	require.ErrorIs(t, err, abi.ErrIntegerOutOfRange)
}
