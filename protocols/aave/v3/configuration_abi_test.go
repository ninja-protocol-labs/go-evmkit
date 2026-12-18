package v3

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestConfigurationFunctionSelectors(t *testing.T) {
	for _, tc := range []struct {
		name string
		fn   *abi.Function
		want string
	}{
		{"getConfigurationFn", getConfigurationFn, "0xc44b11f7"},
		{"getUserConfigurationFn", getUserConfigurationFn, "0x4417a583"},
		{"getUserEModeFn", getUserEModeFn, "0xeddf1b79"},
	} {
		sel := tc.fn.Selector()
		require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(sel[:]), tc.name)
	}
}

func TestConfigurationCalldata(t *testing.T) {
	weth := types.MustNewAddressFromHex("0x4200000000000000000000000000000000000006")
	word := "0000000000000000000000004200000000000000000000000000000000000006"

	data, err := EncodeGetConfiguration(weth)
	require.NoError(t, err)
	require.Equal(t, "0xc44b11f7"+word, encoding.Hex.EncodePrefixed(data))
	data, err = EncodeGetUserConfiguration(weth)
	require.NoError(t, err)
	require.Equal(t, "0x4417a583"+word, encoding.Hex.EncodePrefixed(data))
	data, err = EncodeGetUserEMode(weth)
	require.NoError(t, err)
	require.Equal(t, "0xeddf1b79"+word, encoding.Hex.EncodePrefixed(data))

	for name, encode := range map[string]func(*types.Address) ([]byte, error){
		"encodeGetConfiguration":     EncodeGetConfiguration,
		"encodeGetUserConfiguration": EncodeGetUserConfiguration,
		"encodeGetUserEMode":         EncodeGetUserEMode,
	} {
		data, err := encode(nil)
		require.Nil(t, data, name)
		require.ErrorContains(t, err, "aavev3: "+name+": ", name)
	}
}

func TestDecodeConfigurationWords(t *testing.T) {
	high := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))
	full, err := abi.Pack(abi.NewTypes(abi.Uint256), high)
	require.NoError(t, err)

	conf, err := DecodeGetConfiguration(full)
	require.NoError(t, err)
	require.Zero(t, conf.Data.Cmp(high))
	require.Equal(t, "65535", conf.LTV().String())
	user, err := DecodeGetUserConfiguration(full)
	require.NoError(t, err)
	require.Len(t, user.BorrowedReserveIDs(), MaxReservesCount)
	require.Len(t, user.CollateralReserveIDs(), MaxReservesCount)

	for _, category := range []int64{0, 1, 255} {
		data, err := abi.Pack(abi.NewTypes(abi.Uint256), big.NewInt(category))
		require.NoError(t, err)
		got, err := DecodeGetUserEMode(data)
		require.NoError(t, err)
		require.Equal(t, category, got.Int64())
	}
	wide, err := abi.Pack(abi.NewTypes(abi.Uint256), big.NewInt(256))
	require.NoError(t, err)
	category, err := DecodeGetUserEMode(wide)
	require.Nil(t, category)
	require.EqualError(t, err, "aavev3: decodeGetUserEMode: category 256 does not fit uint8")

	for _, data := range [][]byte{nil, full[:31]} {
		conf, err := DecodeGetConfiguration(data)
		require.Nil(t, conf)
		require.ErrorContains(t, err, "aavev3: decodeGetConfiguration: ")
		user, err := DecodeGetUserConfiguration(data)
		require.Nil(t, user)
		require.ErrorContains(t, err, "aavev3: decodeGetUserConfiguration: ")
		category, err := DecodeGetUserEMode(data)
		require.Nil(t, category)
		require.ErrorContains(t, err, "aavev3: decodeGetUserEMode: ")
	}
}
