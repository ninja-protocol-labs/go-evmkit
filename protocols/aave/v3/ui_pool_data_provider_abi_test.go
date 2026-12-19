package v3

import (
	"fmt"
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestUiPoolDataProviderFunctionSelectors(t *testing.T) {
	for _, tc := range []struct {
		name string
		fn   *abi.Function
		want string
	}{
		{"uiGetReservesListFn", uiGetReservesListFn, "0x586c1442"},
		{"uiGetReservesDataFn", uiGetReservesDataFn, "0xec489c21"},
		{"uiGetUserReservesDataFn", uiGetUserReservesDataFn, "0x51974cc0"},
		{"uiGetEModesFn", uiGetEModesFn, "0x6f90b9d1"},
		{"uiNetworkBaseTokenPriceInUsdProxyAggregatorFn", uiNetworkBaseTokenPriceInUsdProxyAggregatorFn, "0x3c1740ed"},
		{"uiMarketReferenceCurrencyPriceInUsdProxyAggregatorFn", uiMarketReferenceCurrencyPriceInUsdProxyAggregatorFn, "0xd22cf68a"},
	} {
		sel := tc.fn.Selector()
		require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(sel[:]), tc.name)
	}
}

func TestEncodeUiPoolDataProviderCalls(t *testing.T) {
	provider := types.MustNewAddressFromHex("0xE4C23309117Aa30342BFaae6c95c6478e0A4Ad00")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")

	data, err := EncodeUiGetReservesData(provider)
	require.NoError(t, err)
	require.Equal(t, "0xec489c21000000000000000000000000e4c23309117aa30342bfaae6c95c6478e0a4ad00", encoding.Hex.EncodePrefixed(data))

	data, err = EncodeUiGetUserReservesData(provider, user)
	require.NoError(t, err)
	require.Equal(t, "0x51974cc0000000000000000000000000e4c23309117aa30342bfaae6c95c6478e0a4ad00000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d52", encoding.Hex.EncodePrefixed(data))

	data, err = EncodeUiGetReservesList(provider)
	require.NoError(t, err)
	require.Equal(t, "0x586c1442000000000000000000000000e4c23309117aa30342bfaae6c95c6478e0a4ad00", encoding.Hex.EncodePrefixed(data))

	data, err = EncodeUiGetEModes(provider)
	require.NoError(t, err)
	require.Equal(t, "0x6f90b9d1000000000000000000000000e4c23309117aa30342bfaae6c95c6478e0a4ad00", encoding.Hex.EncodePrefixed(data))

	require.Equal(t, "0x3c1740ed", encoding.Hex.EncodePrefixed(EncodeUiNetworkBaseTokenPriceInUsdProxyAggregator()))
	require.Equal(t, "0xd22cf68a", encoding.Hex.EncodePrefixed(EncodeUiMarketReferenceCurrencyPriceInUsdProxyAggregator()))

	_, err = EncodeUiGetReservesData(nil)
	require.ErrorContains(t, err, "aavev3: encodeUiGetReservesData: ")
	_, err = EncodeUiGetUserReservesData(provider, nil)
	require.ErrorContains(t, err, "aavev3: encodeUiGetUserReservesData: ")
	_, err = EncodeUiGetReservesList(nil)
	require.ErrorContains(t, err, "aavev3: encodeUiGetReservesList: ")
	_, err = EncodeUiGetEModes(nil)
	require.ErrorContains(t, err, "aavev3: encodeUiGetEModes: ")
}

func TestDecodeUiGetReservesData(t *testing.T) {
	data, err := encoding.Hex.Decode("0x00000000000000000000000000000000000000000000000000000000000000a00000000000000000000000000000000000000000000000000000000005f5e1000000000000000000000000000000000000000000000000000000000005f5e100fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffb0000000000000000000000000000000000000000000000000000000000000008000000000000000000000000000000000000000000000000000000000000000100000000000000000000000000000000000000000000000000000000000000200000000000000000000000004200000000000000000000000000000000000006000000000000000000000000000000000000000000000000000000000000050000000000000000000000000000000000000000000000000000000000000005400000000000000000000000000000000000000000000000000000000000000012000000000000000000000000000000000000000000000000000000000000209e0000000000000000000000000000000000000000000000000000000000002134000000000000000000000000000000000000000000000000000000000000290400000000000000000000000000000000000000000000000000000000000005dc00000000000000000000000000000000000000000000000000000000000000010000000000000000000000000000000000000000000000000000000000000001000000000000000000000000000000000000000000000000000000000000000100000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000033b2e3c9fd0803ce80000010000000000000000000000000000000000000000033b2e3c9fd0803ce800000200000000000000000000000000000000000000000000000000000000000000030000000000000000000000000000000000000000000000000000000000000004000000000000000000000000000000000000000000000000000000006955b90000000000000000000000000073a5bb60b0b0fc35710ddc0ea9c407031e31bdbb000000000000000000000000562abf6562d6a2b165ada02b5946bc3e7b4dd6530000000000000000000000007bb2e86d4cb8eda5d3ff7b83c1d3a1e3b0e9a1f2000000000000000000000000000000000000000000000000000000000000000500000000000000000000000000000000000000000000000000000000000000060000000000000000000000000000000000000000000000000000003a352944000000000000000000000000004adc67696ba383f43dd60a9e78f2c97fbbfc7cb100000000000000000000000000000000000000000000000000000000000000070000000000000000000000000000000000000000000000000000000000000008000000000000000000000000000000000000000000000000000000000000000900000000000000000000000000000000000000000295be96e64066972000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000a000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000010000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000004b000000000000000000000000000000000000000000000000000000000000007d00000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000b000000000000000000000000000000000000000000000000000000000000000c000000000000000000000000000000000000000000000000000000000000000d577261707065642045746865720000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000045745544800000000000000000000000000000000000000000000000000000000")
	require.NoError(t, err)

	got, err := DecodeUiGetReservesData(data)
	require.NoError(t, err)
	require.Len(t, got.Reserves, 1)
	require.Equal(t, "{0x4200000000000000000000000000000000000006 Wrapped Ether WETH 18 8350 8500 10500 1500 true true true false 1000000000000000000000000001 1000000000000000000000000002 3 4 1767225600 0x73a5bB60b0B0fc35710DDc0ea9c407031E31Bdbb 0x562abf6562d6A2b165aDa02b5946bc3E7b4dD653 0x7bB2E86D4cb8EDa5D3FF7b83c1d3A1e3B0e9A1f2 5 6 250000000000 0x4aDC67696bA383F43DD60A9e78F2C97Fbbfc7cb1 7 8 9 800000000000000000000000000 false false 10 0 true 0 0 1200 2000 false 11 12}", fmt.Sprint(got.Reserves[0]))
	require.Equal(t, "{100000000 100000000 -5 8}", fmt.Sprint(got.BaseCurrency))

	for _, tc := range []struct {
		name string
		data []byte
	}{
		{"empty", nil},
		{"short head", data[:191]},
		{"truncated tail", data[:len(data)-32]},
		{"trailing word", append(append([]byte(nil), data...), make([]byte, 32)...)},
	} {
		_, err := DecodeUiGetReservesData(tc.data)
		require.ErrorContains(t, err, "aavev3: decodeUiGetReservesData: ", tc.name)
	}

	offset := append([]byte(nil), data...)
	offset[31] = 0xc0
	_, err = DecodeUiGetReservesData(offset)
	require.EqualError(t, err, "aavev3: decodeUiGetReservesData: array offset 192, want 160")

	many := append([]byte(nil), data...)
	many[191] = 129
	_, err = DecodeUiGetReservesData(many)
	require.EqualError(t, err, "aavev3: decodeUiGetReservesData: 129 entries, more than the 128 reserves a market can list")

	dirty := append([]byte(nil), data...)
	dirty[192+32+8*32+31] = 2
	_, err = DecodeUiGetReservesData(dirty)
	require.ErrorContains(t, err, "aavev3: decodeUiGetReservesData: ")

	empty, err := abi.Pack(abi.NewTypes(abi.Slice(uiAggregatedReserveDataTuple), uiBaseCurrencyInfoTuple), []any{}, []any{big.NewInt(1), big.NewInt(2), big.NewInt(3), uint8(18)})
	require.NoError(t, err)
	none, err := DecodeUiGetReservesData(empty)
	require.NoError(t, err)
	require.Empty(t, none.Reserves)
	require.Equal(t, "{1 2 3 18}", fmt.Sprint(none.BaseCurrency))
}

func TestDecodeUiGetUserReservesData(t *testing.T) {
	data, err := encoding.Hex.Decode("0x000000000000000000000000000000000000000000000000000000000000004000000000000000000000000000000000000000000000000000000000000000010000000000000000000000000000000000000000000000000000000000000002000000000000000000000000420000000000000000000000000000000000000600000000000000000000000000000000000000000000000000000000000003e800000000000000000000000000000000000000000000000000000000000000010000000000000000000000000000000000000000000000000000000000000000000000000000000000000000ba50cd2a20f6da35d788639e581bca8d0b5d4d5f00000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000004d")
	require.NoError(t, err)

	got, err := DecodeUiGetUserReservesData(data)
	require.NoError(t, err)
	require.Equal(t, uint8(1), got.EModeCategory)
	require.Equal(t, "[{0x4200000000000000000000000000000000000006 1000 true 0} {0xba50Cd2A20f6DA35D788639E581bca8d0B5d4D5f 0 false 77}]", fmt.Sprint(got.Reserves))

	legacy, err := abi.Pack(abi.NewTypes(abi.Slice(abi.Tuple(abi.Address, abi.Uint256, abi.Bool, abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256)), abi.Uint8), []any{
		[]any{types.MustNewAddressFromHex("0x4200000000000000000000000000000000000006"), big.NewInt(1000), true, big.NewInt(0), big.NewInt(0), big.NewInt(0), big.NewInt(0)},
		[]any{types.MustNewAddressFromHex("0xba50Cd2A20f6DA35D788639E581bca8d0B5d4D5f"), big.NewInt(0), false, big.NewInt(0), big.NewInt(0), big.NewInt(0), big.NewInt(0)},
	}, uint8(0))
	require.NoError(t, err)
	_, err = DecodeUiGetUserReservesData(legacy)
	require.EqualError(t, err, fmt.Sprintf("aavev3: decodeUiGetUserReservesData: reply of %d bytes is not the canonical V3.8 encoding", len(legacy)))

	for _, tc := range []struct {
		name string
		data []byte
		want string
	}{
		{"empty", nil, "aavev3: decodeUiGetUserReservesData: 0 bytes, want at least 96"},
		{"offset", append(append(make([]byte, 31), 0x20), data[32:]...), "aavev3: decodeUiGetUserReservesData: array offset 32, want 64"},
		{"too many", append(append(append([]byte(nil), data[:64]...), append(make([]byte, 31), 0x81)...), data[96:]...), "aavev3: decodeUiGetUserReservesData: 129 entries, more than the 128 reserves a market can list"},
	} {
		_, err := DecodeUiGetUserReservesData(tc.data)
		require.EqualError(t, err, tc.want, tc.name)
	}

	_, err = DecodeUiGetUserReservesData(data[:len(data)-32])
	require.ErrorContains(t, err, "aavev3: decodeUiGetUserReservesData: ")
	category := append([]byte(nil), data...)
	category[62] = 1
	_, err = DecodeUiGetUserReservesData(category)
	require.ErrorContains(t, err, "aavev3: decodeUiGetUserReservesData: ")
	flag := append([]byte(nil), data...)
	flag[96+64+31] = 2
	_, err = DecodeUiGetUserReservesData(flag)
	require.ErrorContains(t, err, "aavev3: decodeUiGetUserReservesData: ")

	zero, err := abi.Pack(abi.NewTypes(abi.Slice(uiUserReserveDataTuple), abi.Uint8), []any{}, uint8(0))
	require.NoError(t, err)
	none, err := DecodeUiGetUserReservesData(zero)
	require.NoError(t, err)
	require.Empty(t, none.Reserves)
	require.Zero(t, none.EModeCategory)
}

func TestDecodeUiGetEModes(t *testing.T) {
	data, err := encoding.Hex.Decode("0x000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000010000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000000100000000000000000000000000000000000000000000000000000000000000400000000000000000000000000000000000000000000000000000000000002454000000000000000000000000000000000000000000000000000000000000251c000000000000000000000000000000000000000000000000000000000000280a00000000000000000000000000000000000000000000000000000000000000180000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000010000000000000000000000000000000000000000000000000000000000000000180000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000e45544820636f7272656c61746564000000000000000000000000000000000000")
	require.NoError(t, err)

	got, err := DecodeUiGetEModes(data)
	require.NoError(t, err)
	require.Len(t, got, 1)
	require.Equal(t, uint8(1), got[0].ID)
	require.Equal(t, uint16(9300), got[0].EMode.LTV)
	require.Equal(t, uint16(9500), got[0].EMode.LiquidationThreshold)
	require.Equal(t, uint16(10250), got[0].EMode.LiquidationBonus)
	require.False(t, got[0].EMode.Isolated)
	require.Equal(t, "ETH correlated", got[0].EMode.Label)
	require.Equal(t, []uint16{3, 4}, got[0].EMode.CollateralBitmap.ReserveIDs())
	require.Equal(t, []uint16{3, 4}, got[0].EMode.BorrowableBitmap.ReserveIDs())
	require.Empty(t, got[0].EMode.LtvzeroBitmap.ReserveIDs())

	for _, tc := range []struct {
		name string
		data []byte
		want string
	}{
		{"empty", nil, "aavev3: decodeUiGetEModes: 0 bytes, want at least 64"},
		{"offset", append(append(make([]byte, 31), 0x40), data[32:]...), "aavev3: decodeUiGetEModes: array offset 64, want 32"},
		{"too many", append(append(append([]byte(nil), data[:32]...), append(make([]byte, 30), 0x01, 0x00)...), data[64:]...), "aavev3: decodeUiGetEModes: 256 entries, more than the 255 categories a market can define"},
	} {
		_, err := DecodeUiGetEModes(tc.data)
		require.EqualError(t, err, tc.want, tc.name)
	}

	_, err = DecodeUiGetEModes(data[:len(data)-32])
	require.ErrorContains(t, err, "aavev3: decodeUiGetEModes: ")
	bitmap := append([]byte(nil), data...)
	bitmap[256+15] = 1
	_, err = DecodeUiGetEModes(bitmap)
	require.ErrorContains(t, err, "aavev3: decodeUiGetEModes: ")

	empty, err := abi.Pack(abi.NewTypes(abi.Slice(uiEModeTuple)), []any{})
	require.NoError(t, err)
	none, err := DecodeUiGetEModes(empty)
	require.NoError(t, err)
	require.Empty(t, none)
}

func TestDecodeUiReservesListAndAggregators(t *testing.T) {
	weth := types.MustNewAddressFromHex("0x4200000000000000000000000000000000000006")
	usdc := types.MustNewAddressFromHex("0xba50Cd2A20f6DA35D788639E581bca8d0B5d4D5f")
	list, err := abi.Pack(abi.NewTypes(abi.Slice(abi.Address)), []*types.Address{weth, usdc})
	require.NoError(t, err)

	got, err := DecodeUiGetReservesList(list)
	require.NoError(t, err)
	require.Equal(t, fmt.Sprint([]*types.Address{weth, usdc}), fmt.Sprint(got))
	_, err = DecodeUiGetReservesList(list[:95])
	require.ErrorContains(t, err, "aavev3: decodeUiGetReservesList: ")
	_, err = DecodeUiGetReservesList(append(append([]byte(nil), list...), make([]byte, 32)...))
	require.ErrorContains(t, err, "aavev3: decodeUiGetReservesList: reply of 160 bytes is not the canonical encoding of its 2 entries")
	many := append([]byte(nil), list...)
	many[63] = 129
	_, err = DecodeUiGetReservesList(many)
	require.EqualError(t, err, "aavev3: decodeUiGetReservesList: 129 entries, more than the 128 reserves a market can list")

	word, err := abi.Pack(abi.NewTypes(abi.Address), weth)
	require.NoError(t, err)
	native, err := DecodeUiNetworkBaseTokenPriceInUsdProxyAggregator(word)
	require.NoError(t, err)
	require.True(t, native.Equal(weth))
	reference, err := DecodeUiMarketReferenceCurrencyPriceInUsdProxyAggregator(word)
	require.NoError(t, err)
	require.True(t, reference.Equal(weth))

	dirty := append([]byte(nil), word...)
	dirty[0] = 1
	_, err = DecodeUiNetworkBaseTokenPriceInUsdProxyAggregator(dirty)
	require.ErrorContains(t, err, "aavev3: decodeUiNetworkBaseTokenPriceInUsdProxyAggregator: ")
	_, err = DecodeUiMarketReferenceCurrencyPriceInUsdProxyAggregator(word[:31])
	require.ErrorContains(t, err, "aavev3: decodeUiMarketReferenceCurrencyPriceInUsdProxyAggregator: ")
}
