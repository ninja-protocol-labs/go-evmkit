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

func TestOracleFunctionSelectors(t *testing.T) {
	for _, tc := range []struct {
		name string
		fn   *abi.Function
		want string
	}{
		{"baseCurrencyFn", baseCurrencyFn, "0xe19f4700"},
		{"baseCurrencyUnitFn", baseCurrencyUnitFn, "0x8c89b64f"},
		{"getAssetPriceFn", getAssetPriceFn, "0xb3596f07"},
		{"getAssetsPricesFn", getAssetsPricesFn, "0x9d23d9f2"},
		{"getSourceOfAssetFn", getSourceOfAssetFn, "0x92bf2be0"},
		{"getFallbackOracleFn", getFallbackOracleFn, "0x6210308c"},
	} {
		sel := tc.fn.Selector()
		require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(sel[:]), tc.name)
	}
}

func TestOracleCalldata(t *testing.T) {
	weth := types.MustNewAddressFromHex("0x4200000000000000000000000000000000000006")
	usdc := types.MustNewAddressFromHex("0x036CbD53842c5426634e7929541eC2318f3dCF7e")
	wethWord := "0000000000000000000000004200000000000000000000000000000000000006"

	require.Equal(t, "0xe19f4700", encoding.Hex.EncodePrefixed(EncodeBaseCurrency()))
	require.Equal(t, "0x8c89b64f", encoding.Hex.EncodePrefixed(EncodeBaseCurrencyUnit()))
	require.Equal(t, "0x6210308c", encoding.Hex.EncodePrefixed(EncodeGetFallbackOracle()))

	data, err := EncodeGetAssetPrice(weth)
	require.NoError(t, err)
	require.Equal(t, "0xb3596f07"+wethWord, encoding.Hex.EncodePrefixed(data))
	data, err = EncodeGetSourceOfAsset(weth)
	require.NoError(t, err)
	require.Equal(t, "0x92bf2be0"+wethWord, encoding.Hex.EncodePrefixed(data))

	data, err = EncodeGetAssetsPrices([]*types.Address{weth, usdc})
	require.NoError(t, err)
	require.Equal(t, "0x9d23d9f2"+
		"0000000000000000000000000000000000000000000000000000000000000020"+
		"0000000000000000000000000000000000000000000000000000000000000002"+
		wethWord+
		"000000000000000000000000036cbd53842c5426634e7929541ec2318f3dcf7e", encoding.Hex.EncodePrefixed(data))
	data, err = EncodeGetAssetsPrices(nil)
	require.NoError(t, err)
	require.Equal(t, "0x9d23d9f2"+
		"0000000000000000000000000000000000000000000000000000000000000020"+
		"0000000000000000000000000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(data))

	data, err = EncodeGetAssetsPrices([]*types.Address{weth, nil})
	require.Nil(t, data)
	require.EqualError(t, err, "aavev3: encodeGetAssetsPrices: assets[1] is nil")
	data, err = EncodeGetAssetPrice(nil)
	require.Nil(t, data)
	require.ErrorContains(t, err, "aavev3: encodeGetAssetPrice: ")
	data, err = EncodeGetSourceOfAsset(nil)
	require.Nil(t, data)
	require.ErrorContains(t, err, "aavev3: encodeGetSourceOfAsset: ")
}

func TestDecodeOracleSingles(t *testing.T) {
	weth := types.MustNewAddressFromHex("0x4200000000000000000000000000000000000006")
	addrWord, err := abi.Pack(abi.NewTypes(abi.Address), weth)
	require.NoError(t, err)
	intWord, err := abi.Pack(abi.NewTypes(abi.Uint256), big.NewInt(100_000_000))
	require.NoError(t, err)

	for name, decode := range map[string]func([]byte) (*types.Address, error){
		"decodeBaseCurrency":      DecodeBaseCurrency,
		"decodeGetSourceOfAsset":  DecodeGetSourceOfAsset,
		"decodeGetFallbackOracle": DecodeGetFallbackOracle,
	} {
		got, err := decode(addrWord)
		require.NoError(t, err, name)
		require.True(t, got.Equal(weth), name)
		got, err = decode(addrWord[:31])
		require.Nil(t, got, name)
		require.ErrorContains(t, err, "aavev3: "+name+": ", name)
		got, err = decode(append([]byte{0x01}, addrWord[1:]...))
		require.Nil(t, got, name)
		require.ErrorContains(t, err, "aavev3: "+name+": ", name)
	}
	for name, decode := range map[string]func([]byte) (*big.Int, error){
		"decodeBaseCurrencyUnit": DecodeBaseCurrencyUnit,
		"decodeGetAssetPrice":    DecodeGetAssetPrice,
	} {
		got, err := decode(intWord)
		require.NoError(t, err, name)
		require.Equal(t, "100000000", got.String(), name)
		got, err = decode(intWord[:31])
		require.Nil(t, got, name)
		require.ErrorContains(t, err, "aavev3: "+name+": ", name)
	}
}

func TestDecodeGetAssetsPrices(t *testing.T) {
	list, err := abi.Pack(getAssetsPricesFn.Outputs, []*big.Int{big.NewInt(1), new(big.Int).Lsh(big.NewInt(1), 255)})
	require.NoError(t, err)
	got, err := DecodeGetAssetsPrices(list)
	require.NoError(t, err)
	require.Equal(t, "[1 57896044618658097711785492504343953926634992332820282019728792003956564819968]", fmt.Sprint(got))

	empty, err := abi.Pack(getAssetsPricesFn.Outputs, []*big.Int{})
	require.NoError(t, err)
	got, err = DecodeGetAssetsPrices(empty)
	require.NoError(t, err)
	require.Empty(t, got)

	offset64 := append(append(new(big.Int).SetInt64(64).FillBytes(make([]byte, 32)), make([]byte, 32)...), list[32:]...)
	for _, tc := range []struct {
		name string
		data []byte
		want string
	}{
		{"nil", nil, "aavev3: decodeGetAssetsPrices: 0 bytes, want at least 64"},
		{"one word", make([]byte, 32), "aavev3: decodeGetAssetsPrices: 32 bytes, want at least 64"},
		{"self offset", make([]byte, 64), "aavev3: decodeGetAssetsPrices: array offset 0, want 32"},
		{"offset 64", offset64, "aavev3: decodeGetAssetsPrices: array offset 64, want 32"},
		{"truncated", list[:len(list)-32], "aavev3: decodeGetAssetsPrices: abi: "},
		{"zero length then a word", append(append(new(big.Int).SetInt64(32).FillBytes(make([]byte, 32)), make([]byte, 32)...), new(big.Int).SetInt64(1).FillBytes(make([]byte, 32))...), "aavev3: decodeGetAssetsPrices: reply of 96 bytes is not the canonical encoding of its 0 entries"},
		{"trailing word", append(append([]byte{}, list...), make([]byte, 32)...), "aavev3: decodeGetAssetsPrices: reply of 160 bytes is not the canonical encoding of its 2 entries"},
	} {
		got, err := DecodeGetAssetsPrices(tc.data)
		require.Nil(t, got, tc.name)
		require.ErrorContains(t, err, tc.want, tc.name)
	}
}
