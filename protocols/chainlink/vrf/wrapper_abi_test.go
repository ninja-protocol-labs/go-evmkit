package vrf

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestWrapperFunctionSelectors(t *testing.T) {
	for _, tc := range []struct {
		name string
		fn   *abi.Function
		want string
	}{
		{"lastRequestId", lastRequestIdFn, "0xfc2a88c3"},
		{"calculateRequestPrice", calculateRequestPriceFn, "0x27e5c50a"},
		{"calculateRequestPriceNative", calculateRequestPriceNativeFn, "0x13c34b7f"},
		{"estimateRequestPrice", estimateRequestPriceFn, "0x0026501b"},
		{"estimateRequestPriceNative", estimateRequestPriceNativeFn, "0xe1cab745"},
		{"requestRandomWordsInNative", requestRandomWordsInNativeFn, "0x9cfc058e"},
		{"link", wrapperLinkFn, "0x1c4695f4"},
		{"linkNativeFeed", wrapperLinkNativeFeedFn, "0x2808e6c8"},
		{"SUBSCRIPTION_ID", subscriptionIdFn, "0x030932bb"},
		{"s_vrfCoordinator", sVrfCoordinatorFn, "0x9eccacf6"},
		{"getConfig", wrapperGetConfigFn, "0xc3f909d4"},
		{"s_callbacks", sCallbacksFn, "0x48baa1c5"},
		{"s_configured", sConfiguredFn, "0x57a8070a"},
		{"s_disabled", sDisabledFn, "0xa608a1e1"},
		{"s_fulfillmentTxSizeBytes", sFulfillmentTxSizeBytesFn, "0xcdd8d885"},
		{"typeAndVersion", typeAndVersionFn, "0x181f5a77"},
		{"checkPaymentMode", checkPaymentModeFn, "0x18b6f4c8"},
	} {
		sel := tc.fn.Selector()
		require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(sel[:]), tc.name)
	}
}

func TestWrapperCalldata(t *testing.T) {
	data, err := EncodeRequestRandomWordsInNative(200_000, 3, 2, EncodeExtraArgsV1(true))
	require.NoError(t, err)
	require.Equal(t, "0x9cfc058e0000000000000000000000000000000000000000000000000000000000030d40000000000000000000000000000000000000000000000000000000000000000300000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000080000000000000000000000000000000000000000000000000000000000000002492fd1338000000000000000000000000000000000000000000000000000000000000000100000000000000000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(data))

	data, err = EncodeWrapperLinkRequest(200_000, 3, 2, EncodeExtraArgsV1(false))
	require.NoError(t, err)
	require.Equal(t, "0x0000000000000000000000000000000000000000000000000000000000030d40000000000000000000000000000000000000000000000000000000000000000300000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000080000000000000000000000000000000000000000000000000000000000000002492fd1338000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(data))

	data, err = EncodeEstimateRequestPriceNative(200_000, 2, big.NewInt(1_000_000))
	require.NoError(t, err)
	require.Equal(t, "0xe1cab7450000000000000000000000000000000000000000000000000000000000030d40000000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000f4240", encoding.Hex.EncodePrefixed(data))
	data, err = EncodeEstimateRequestPrice(200_000, 2, big.NewInt(1_000_000))
	require.NoError(t, err)
	require.Equal(t, "0x0026501b0000000000000000000000000000000000000000000000000000000000030d40000000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000f4240", encoding.Hex.EncodePrefixed(data))
	_, err = EncodeEstimateRequestPrice(1, 1, big.NewInt(-1))
	require.ErrorIs(t, err, abi.ErrIntegerOutOfRange)
	require.ErrorContains(t, err, "vrf: encodeEstimateRequestPrice: ")
	_, err = EncodeEstimateRequestPriceNative(1, 1, nil)
	require.ErrorContains(t, err, "vrf: encodeEstimateRequestPriceNative: ")

	data, err = EncodeCalculateRequestPrice(200_000, 2)
	require.NoError(t, err)
	require.Equal(t, "0x27e5c50a0000000000000000000000000000000000000000000000000000000000030d400000000000000000000000000000000000000000000000000000000000000002", encoding.Hex.EncodePrefixed(data))
	data, err = EncodeCalculateRequestPriceNative(200_000, 2)
	require.NoError(t, err)
	require.Equal(t, "0x13c34b7f0000000000000000000000000000000000000000000000000000000000030d400000000000000000000000000000000000000000000000000000000000000002", encoding.Hex.EncodePrefixed(data))

	data, err = EncodeCheckPaymentMode(nil, true)
	require.NoError(t, err)
	require.Equal(t, "0x18b6f4c8000000000000000000000000000000000000000000000000000000000000004000000000000000000000000000000000000000000000000000000000000000010000000000000000000000000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(data))

	data, err = EncodeGetCallback(big.NewInt(7))
	require.NoError(t, err)
	require.Equal(t, "0x48baa1c50000000000000000000000000000000000000000000000000000000000000007", encoding.Hex.EncodePrefixed(data))
	_, err = EncodeGetCallback(big.NewInt(-1))
	require.ErrorIs(t, err, abi.ErrIntegerOutOfRange)

	for _, tc := range []struct {
		name string
		data []byte
		want string
	}{
		{"lastRequestId", EncodeLastRequestID(), "0xfc2a88c3"},
		{"link", EncodeWrapperLink(), "0x1c4695f4"},
		{"linkNativeFeed", EncodeWrapperLinkNativeFeed(), "0x2808e6c8"},
		{"SUBSCRIPTION_ID", EncodeSubscriptionID(), "0x030932bb"},
		{"s_vrfCoordinator", EncodeWrapperCoordinator(), "0x9eccacf6"},
		{"getConfig", EncodeWrapperGetConfig(), "0xc3f909d4"},
		{"s_configured", EncodeIsConfigured(), "0x57a8070a"},
		{"s_disabled", EncodeIsDisabled(), "0xa608a1e1"},
		{"s_fulfillmentTxSizeBytes", EncodeGetFulfillmentTxSize(), "0xcdd8d885"},
		{"typeAndVersion", EncodeTypeAndVersion(), "0x181f5a77"},
	} {
		require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(tc.data), tc.name)
	}
}

func TestWrapperDecodeResults(t *testing.T) {
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	key := types.MustNewHashFromHex("0x9e1344a1247c8a1785d0a4681a27152bffdb43666ae5bf7d14d24a5efd44bf71")

	cfg, err := abi.Pack(wrapperGetConfigFn.Outputs(), big.NewInt(4_000_000_000_000_000), uint32(86_400), uint32(10), uint32(5), uint32(13_400), uint32(90_000), uint32(112_000), uint16(435), uint8(24), uint8(20), key.Bytes(), uint8(10))
	require.NoError(t, err)
	c, err := DecodeWrapperGetConfig(cfg)
	require.NoError(t, err)
	require.Equal(t, "4000000000000000", c.FallbackWeiPerUnitLink.String())
	require.Equal(t, uint32(86_400), c.StalenessSeconds)
	require.Equal(t, uint32(10), c.FulfillmentFlatFeeNativePPM)
	require.Equal(t, uint32(5), c.FulfillmentFlatFeeLinkDiscountPPM)
	require.Equal(t, uint32(13_400), c.WrapperGasOverhead)
	require.Equal(t, uint32(90_000), c.CoordinatorGasOverheadNative)
	require.Equal(t, uint32(112_000), c.CoordinatorGasOverheadLink)
	require.Equal(t, uint16(435), c.CoordinatorGasOverheadPerWord)
	require.Equal(t, uint8(24), c.WrapperNativePremiumPercentage)
	require.Equal(t, uint8(20), c.WrapperLinkPremiumPercentage)
	require.True(t, c.KeyHash.Equal(key))
	require.Equal(t, uint8(10), c.MaxNumWords)
	_, err = DecodeWrapperGetConfig(cfg[:352])
	require.ErrorContains(t, err, "vrf: decodeWrapperGetConfig: ")

	cb, err := abi.Pack(sCallbacksFn.Outputs(), user, uint32(200_000), uint64(1_000_000))
	require.NoError(t, err)
	got, err := DecodeGetCallback(cb)
	require.NoError(t, err)
	require.Equal(t, Callback{CallbackAddress: user, CallbackGasLimit: 200_000, RequestGasPrice: 1_000_000}, *got)
	cb[40] = 1
	_, err = DecodeGetCallback(cb)
	require.ErrorIs(t, err, abi.ErrIntegerOutOfRange)
	_, err = DecodeGetCallback(cb[:64])
	require.ErrorContains(t, err, "vrf: decodeGetCallback: ")

	tv, err := abi.Pack(typeAndVersionFn.Outputs(), "VRFV2PlusWrapper 1.0.0")
	require.NoError(t, err)
	s, err := DecodeTypeAndVersion(tv)
	require.NoError(t, err)
	require.Equal(t, "VRFV2PlusWrapper 1.0.0", s)
	_, err = DecodeTypeAndVersion(tv[:40])
	require.ErrorContains(t, err, "vrf: decodeTypeAndVersion: ")

	b, err := DecodeBool(append(make([]byte, 31), 1))
	require.NoError(t, err)
	require.True(t, b)
	_, err = DecodeBool(append(make([]byte, 31), 2))
	require.ErrorIs(t, err, abi.ErrDirtyPadding)
	size, err := DecodeGetFulfillmentTxSize(append(make([]byte, 30), 0x03, 0x04))
	require.NoError(t, err)
	require.Equal(t, uint32(772), size)
	_, err = DecodeGetFulfillmentTxSize(append([]byte{0x01}, make([]byte, 31)...))
	require.ErrorContains(t, err, "vrf: decodeGetFulfillmentTxSize: ")
}
