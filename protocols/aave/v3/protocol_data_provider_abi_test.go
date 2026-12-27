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

func TestProtocolDataProviderFunctionSelectors(t *testing.T) {
	for _, tc := range []struct {
		name string
		fn   *abi.Function
		want string
	}{
		{"dpPoolFn", dpPoolFn, "0x7535d246"},
		{"dpGetAllReservesTokensFn", dpGetAllReservesTokensFn, "0xb316ff89"},
		{"dpGetAllATokensFn", dpGetAllATokensFn, "0xf561ae41"},
		{"dpGetReserveConfigurationDataFn", dpGetReserveConfigurationDataFn, "0x3e150141"},
		{"dpGetReserveCapsFn", dpGetReserveCapsFn, "0x46fbe558"},
		{"dpGetPausedFn", dpGetPausedFn, "0xb55d9904"},
		{"dpGetSiloedBorrowingFn", dpGetSiloedBorrowingFn, "0xfcf40a62"},
		{"dpGetLiquidationProtocolFeeFn", dpGetLiquidationProtocolFeeFn, "0x3cb8a622"},
		{"dpGetUnbackedMintCapFn", dpGetUnbackedMintCapFn, "0x7ba1ae36"},
		{"dpGetDebtCeilingFn", dpGetDebtCeilingFn, "0x3c798109"},
		{"dpGetDebtCeilingDecimalsFn", dpGetDebtCeilingDecimalsFn, "0x69b169e1"},
		{"dpGetReserveDataFn", dpGetReserveDataFn, "0x35ea6a75"},
		{"dpGetATokenTotalSupplyFn", dpGetATokenTotalSupplyFn, "0x51460e25"},
		{"dpGetTotalDebtFn", dpGetTotalDebtFn, "0x4d44ac4f"},
		{"dpGetUserReserveDataFn", dpGetUserReserveDataFn, "0x28dd2d01"},
		{"dpGetReserveTokensAddressesFn", dpGetReserveTokensAddressesFn, "0xd2493b6c"},
		{"dpGetInterestRateStrategyAddressFn", dpGetInterestRateStrategyAddressFn, "0x6744362a"},
		{"dpGetFlashLoanEnabledFn", dpGetFlashLoanEnabledFn, "0xd7ed3ef4"},
		{"dpGetIsVirtualAccActiveFn", dpGetIsVirtualAccActiveFn, "0xf7e14307"},
		{"dpGetVirtualUnderlyingBalanceFn", dpGetVirtualUnderlyingBalanceFn, "0x6fb07f96"},
		{"dpGetReserveDeficitFn", dpGetReserveDeficitFn, "0xc952485d"},
	} {
		sel := tc.fn.Selector()
		require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(sel[:]), tc.name)
	}
}

func TestProtocolDataProviderAssetCalldata(t *testing.T) {
	weth := types.MustNewAddressFromHex("0x4200000000000000000000000000000000000006")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	wethWord := "0000000000000000000000004200000000000000000000000000000000000006"

	for _, tc := range []struct {
		name   string
		encode func(*types.Address) ([]byte, error)
		want   string
	}{
		{"getReserveConfigurationData", EncodeGetReserveConfigurationData, "0x3e150141"},
		{"getReserveCaps", EncodeGetReserveCaps, "0x46fbe558"},
		{"getPaused", EncodeGetPaused, "0xb55d9904"},
		{"getSiloedBorrowing", EncodeGetSiloedBorrowing, "0xfcf40a62"},
		{"getLiquidationProtocolFee", EncodeGetLiquidationProtocolFee, "0x3cb8a622"},
		{"getUnbackedMintCap", EncodeGetUnbackedMintCap, "0x7ba1ae36"},
		{"getDebtCeiling", EncodeGetDebtCeiling, "0x3c798109"},
		{"getReserveData", EncodeProtocolGetReserveData, "0x35ea6a75"},
		{"getATokenTotalSupply", EncodeGetATokenTotalSupply, "0x51460e25"},
		{"getTotalDebt", EncodeGetTotalDebt, "0x4d44ac4f"},
		{"getReserveTokensAddresses", EncodeGetReserveTokensAddresses, "0xd2493b6c"},
		{"getInterestRateStrategyAddress", EncodeGetInterestRateStrategyAddress, "0x6744362a"},
		{"getFlashLoanEnabled", EncodeGetFlashLoanEnabled, "0xd7ed3ef4"},
		{"getIsVirtualAccActive", EncodeGetIsVirtualAccActive, "0xf7e14307"},
		{"getVirtualUnderlyingBalance", EncodeGetVirtualUnderlyingBalance, "0x6fb07f96"},
		{"getReserveDeficit", EncodeGetReserveDeficit, "0xc952485d"},
	} {
		data, err := tc.encode(weth)
		require.NoError(t, err, tc.name)
		require.Equal(t, tc.want+wethWord, encoding.Hex.EncodePrefixed(data), tc.name)

		data, err = tc.encode(nil)
		require.Nil(t, data, tc.name)
		require.ErrorContains(t, err, "aavev3: encode", tc.name)
	}

	data, err := EncodeGetUserReserveData(weth, user)
	require.NoError(t, err)
	require.Equal(t, "0x28dd2d01"+wethWord+"000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d52", encoding.Hex.EncodePrefixed(data))
	data, err = EncodeGetUserReserveData(weth, nil)
	require.Nil(t, data)
	require.ErrorContains(t, err, "aavev3: encodeGetUserReserveData: ")

	for _, tc := range []struct {
		name string
		data []byte
		want string
	}{
		{"ADDRESSES_PROVIDER", EncodeAddressesProvider(), "0x0542975c"},
		{"POOL", EncodeProtocolPool(), "0x7535d246"},
		{"getAllReservesTokens", EncodeGetAllReservesTokens(), "0xb316ff89"},
		{"getAllATokens", EncodeGetAllATokens(), "0xf561ae41"},
		{"getDebtCeilingDecimals", EncodeGetDebtCeilingDecimals(), "0x69b169e1"},
	} {
		require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(tc.data), tc.name)
	}
}

func TestDecodeProtocolDataProviderStructs(t *testing.T) {
	a := types.MustNewAddressFromHex("0x73a5bB60b0B0fc35710DDc0ea9c407031E31Bdbb")
	v := types.MustNewAddressFromHex("0x562abf6562d6A2b165aDa02b5946bc3E7b4dD653")

	conf, err := abi.Pack(dpGetReserveConfigurationDataFn.Outputs(), big.NewInt(18), big.NewInt(8000), big.NewInt(8250), big.NewInt(10500), big.NewInt(1500), true, true, false, true, false)
	require.NoError(t, err)
	gotConf, err := DecodeGetReserveConfigurationData(conf)
	require.NoError(t, err)
	require.Equal(t, fmt.Sprint(NewReserveConfigurationData(big.NewInt(18), big.NewInt(8000), big.NewInt(8250), big.NewInt(10500), big.NewInt(1500), true, true, false, true, false)), fmt.Sprint(gotConf))

	caps, err := abi.Pack(dpGetReserveCapsFn.Outputs(), big.NewInt(0), big.NewInt(5000))
	require.NoError(t, err)
	gotCaps, err := DecodeGetReserveCaps(caps)
	require.NoError(t, err)
	require.Equal(t, fmt.Sprint(NewReserveCaps(big.NewInt(0), big.NewInt(5000))), fmt.Sprint(gotCaps))

	reserve, err := abi.Pack(dpGetReserveDataFn.Outputs(), big.NewInt(0), big.NewInt(1), big.NewInt(2), big.NewInt(0), big.NewInt(3), big.NewInt(4), big.NewInt(5), big.NewInt(0), big.NewInt(0), big.NewInt(6), big.NewInt(7), big.NewInt(1_700_000_000))
	require.NoError(t, err)
	gotReserve, err := DecodeProtocolGetReserveData(reserve)
	require.NoError(t, err)
	require.Equal(t, fmt.Sprint(NewProtocolReserveData(big.NewInt(0), big.NewInt(1), big.NewInt(2), big.NewInt(0), big.NewInt(3), big.NewInt(4), big.NewInt(5), big.NewInt(0), big.NewInt(0), big.NewInt(6), big.NewInt(7), 1_700_000_000)), fmt.Sprint(gotReserve))

	user, err := abi.Pack(dpGetUserReserveDataFn.Outputs(), big.NewInt(10), big.NewInt(0), big.NewInt(20), big.NewInt(0), big.NewInt(19), big.NewInt(0), big.NewInt(4), big.NewInt(0), true)
	require.NoError(t, err)
	gotUser, err := DecodeGetUserReserveData(user)
	require.NoError(t, err)
	require.Equal(t, fmt.Sprint(NewUserReserveData(big.NewInt(10), big.NewInt(0), big.NewInt(20), big.NewInt(0), big.NewInt(19), big.NewInt(0), big.NewInt(4), 0, true)), fmt.Sprint(gotUser))

	tokens, err := abi.Pack(dpGetReserveTokensAddressesFn.Outputs(), a, types.ZeroAddress(), v)
	require.NoError(t, err)
	gotTokens, err := DecodeGetReserveTokensAddresses(tokens)
	require.NoError(t, err)
	require.Equal(t, fmt.Sprint(NewReserveTokensAddresses(a, types.ZeroAddress(), v)), fmt.Sprint(gotTokens))

	for _, tc := range []struct {
		name   string
		data   []byte
		decode func([]byte) (any, error)
	}{
		{"decodeGetReserveConfigurationData", conf, func(d []byte) (any, error) { return DecodeGetReserveConfigurationData(d) }},
		{"decodeGetReserveCaps", caps, func(d []byte) (any, error) { return DecodeGetReserveCaps(d) }},
		{"decodeProtocolGetReserveData", reserve, func(d []byte) (any, error) { return DecodeProtocolGetReserveData(d) }},
		{"decodeGetUserReserveData", user, func(d []byte) (any, error) { return DecodeGetUserReserveData(d) }},
		{"decodeGetReserveTokensAddresses", tokens, func(d []byte) (any, error) { return DecodeGetReserveTokensAddresses(d) }},
	} {
		_, err := tc.decode(tc.data[:len(tc.data)-1])
		require.ErrorContains(t, err, "aavev3: "+tc.name+": ", tc.name)
		_, err = tc.decode(nil)
		require.ErrorContains(t, err, "aavev3: "+tc.name+": ", tc.name)
	}

	badBool := append([]byte{}, conf...)
	badBool[32*5+31] = 2
	_, err = DecodeGetReserveConfigurationData(badBool)
	require.ErrorContains(t, err, "aavev3: decodeGetReserveConfigurationData: ")

	badTimestamp := append([]byte{}, reserve...)
	badTimestamp[32*11] = 1
	_, err = DecodeProtocolGetReserveData(badTimestamp)
	require.ErrorContains(t, err, "aavev3: decodeProtocolGetReserveData: ")
}

func TestDecodeTokenDataLists(t *testing.T) {
	weth := types.MustNewAddressFromHex("0x4200000000000000000000000000000000000006")
	usdc := types.MustNewAddressFromHex("0x036CbD53842c5426634e7929541eC2318f3dCF7e")
	list, err := abi.Pack(dpGetAllReservesTokensFn.Outputs(), []any{[]any{"WETH", weth}, []any{"USDC", usdc}})
	require.NoError(t, err)
	empty, err := abi.Pack(dpGetAllReservesTokensFn.Outputs(), []any{})
	require.NoError(t, err)

	for _, tc := range []struct {
		name   string
		decode func([]byte) ([]TokenData, error)
	}{
		{"decodeGetAllReservesTokens", DecodeGetAllReservesTokens},
		{"decodeGetAllATokens", DecodeGetAllATokens},
	} {
		got, err := tc.decode(list)
		require.NoError(t, err, tc.name)
		require.Equal(t, []TokenData{*NewTokenData("WETH", weth), *NewTokenData("USDC", usdc)}, got, tc.name)

		got, err = tc.decode(empty)
		require.NoError(t, err, tc.name)
		require.Empty(t, got, tc.name)

		offset64 := append(append(new(big.Int).SetInt64(64).FillBytes(make([]byte, 32)), make([]byte, 32)...), list[32:]...)
		aliased := append([]byte{}, list...)
		copy(aliased[96:128], aliased[64:96])
		dirtyPadding := append([]byte{}, list...)
		dirtyPadding[len(dirtyPadding)-1] = 1
		count129 := append([]byte{}, list...)
		copy(count129[32:64], new(big.Int).SetInt64(129).FillBytes(make([]byte, 32)))
		zeroThenWord := append(append(new(big.Int).SetInt64(32).FillBytes(make([]byte, 32)), make([]byte, 32)...), new(big.Int).SetInt64(1).FillBytes(make([]byte, 32))...)
		for _, bad := range []struct {
			data []byte
			want string
		}{
			{nil, "0 bytes, want at least 64"},
			{make([]byte, 32), "32 bytes, want at least 64"},
			{make([]byte, 64), "array offset 0, want 32"},
			{offset64, "array offset 64, want 32"},
			{list[:len(list)-32], "abi: "},
			{aliased, fmt.Sprintf("reply of %d bytes is not the canonical encoding of its 2 entries", len(list))},
			{append(append([]byte{}, list...), make([]byte, 32)...), fmt.Sprintf("reply of %d bytes is not the canonical encoding of its 2 entries", len(list)+32)},
			{dirtyPadding, fmt.Sprintf("reply of %d bytes is not the canonical encoding of its 2 entries", len(list))},
			{count129, "129 entries, more than the 128 reserves a market can list"},
			{zeroThenWord, "reply of 96 bytes is not the canonical encoding of its 0 entries"},
		} {
			got, err := tc.decode(bad.data)
			require.Nil(t, got, tc.name)
			require.ErrorContains(t, err, "aavev3: "+tc.name+": "+bad.want, tc.name)
		}
	}
}

func TestDecodeProtocolDataProviderSingles(t *testing.T) {
	weth := types.MustNewAddressFromHex("0x4200000000000000000000000000000000000006")
	addrWord, err := abi.Pack(abi.NewTypes(abi.Address), weth)
	require.NoError(t, err)
	trueWord, err := abi.Pack(abi.NewTypes(abi.Bool), true)
	require.NoError(t, err)
	intWord, err := abi.Pack(abi.NewTypes(abi.Uint256), big.NewInt(1234))
	require.NoError(t, err)

	for name, decode := range map[string]func([]byte) (*types.Address, error){
		"decodeProtocolPool":                   DecodeProtocolPool,
		"decodeGetInterestRateStrategyAddress": DecodeGetInterestRateStrategyAddress,
	} {
		got, err := decode(addrWord)
		require.NoError(t, err, name)
		require.True(t, got.Equal(weth), name)
		got, err = decode(addrWord[:31])
		require.Nil(t, got, name)
		require.ErrorContains(t, err, "aavev3: "+name+": ", name)
	}
	for name, decode := range map[string]func([]byte) (bool, error){
		"decodeGetPaused":             DecodeGetPaused,
		"decodeGetSiloedBorrowing":    DecodeGetSiloedBorrowing,
		"decodeGetFlashLoanEnabled":   DecodeGetFlashLoanEnabled,
		"decodeGetIsVirtualAccActive": DecodeGetIsVirtualAccActive,
	} {
		got, err := decode(trueWord)
		require.NoError(t, err, name)
		require.True(t, got, name)
		bad := append([]byte{}, trueWord...)
		bad[31] = 2
		got, err = decode(bad)
		require.False(t, got, name)
		require.ErrorContains(t, err, "aavev3: "+name+": ", name)
	}
	for name, decode := range map[string]func([]byte) (*big.Int, error){
		"decodeGetLiquidationProtocolFee":   DecodeGetLiquidationProtocolFee,
		"decodeGetUnbackedMintCap":          DecodeGetUnbackedMintCap,
		"decodeGetDebtCeiling":              DecodeGetDebtCeiling,
		"decodeGetDebtCeilingDecimals":      DecodeGetDebtCeilingDecimals,
		"decodeGetATokenTotalSupply":        DecodeGetATokenTotalSupply,
		"decodeGetTotalDebt":                DecodeGetTotalDebt,
		"decodeGetVirtualUnderlyingBalance": DecodeGetVirtualUnderlyingBalance,
		"decodeGetReserveDeficit":           DecodeGetReserveDeficit,
	} {
		got, err := decode(intWord)
		require.NoError(t, err, name)
		require.Equal(t, "1234", got.String(), name)
		got, err = decode(intWord[:31])
		require.Nil(t, got, name)
		require.ErrorContains(t, err, "aavev3: "+name+": ", name)
	}
}
