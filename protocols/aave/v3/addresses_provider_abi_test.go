package v3

import (
	"math/big"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestAddressesProviderFunctionSelectors(t *testing.T) {
	for _, tc := range []struct {
		name string
		fn   *abi.Function
		want string
	}{
		{"getMarketIDFn", getMarketIDFn, "0x568ef470"},
		{"getAddressFn", getAddressFn, "0x21f8a721"},
		{"getPoolFn", getPoolFn, "0x026b1d5f"},
		{"getPoolConfiguratorFn", getPoolConfiguratorFn, "0x631adfca"},
		{"getPriceOracleFn", getPriceOracleFn, "0xfca513a8"},
		{"getACLManagerFn", getACLManagerFn, "0x707cd716"},
		{"getACLAdminFn", getACLAdminFn, "0x0e67178c"},
		{"getPriceOracleSentinelFn", getPriceOracleSentinelFn, "0x5eb88d3d"},
		{"getPoolDataProviderFn", getPoolDataProviderFn, "0xe860accb"},
	} {
		sel := tc.fn.Selector()
		require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(sel[:]), tc.name)
	}
}

func TestAddressID(t *testing.T) {
	for _, tc := range []struct {
		name string
		want string
	}{
		{"POOL", "0x504f4f4c00000000000000000000000000000000000000000000000000000000"},
		{"DATA_PROVIDER", "0x444154415f50524f564944455200000000000000000000000000000000000000"},
		{"", "0x0000000000000000000000000000000000000000000000000000000000000000"},
		{strings.Repeat("A", 32), "0x4141414141414141414141414141414141414141414141414141414141414141"},
	} {
		id, err := AddressID(tc.name)
		require.NoError(t, err, tc.name)
		require.Equal(t, tc.want, id.String(), tc.name)
	}

	id, err := AddressID(strings.Repeat("A", 33))
	require.Nil(t, id)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.ErrorContains(t, err, "is longer than 32 bytes")
}

func TestEncodeGetAddress(t *testing.T) {
	id, err := AddressID("POOL")
	require.NoError(t, err)

	data, err := EncodeGetAddress(id)
	require.NoError(t, err)
	require.Equal(t, "0x21f8a721504f4f4c00000000000000000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(data))

	data, err = EncodeGetAddress(nil)
	require.Nil(t, data)
	require.EqualError(t, err, "aavev3: encodeGetAddress: id is nil")
}

func TestAddressesProviderParameterlessCalldataIsTheSelector(t *testing.T) {
	for _, tc := range []struct {
		name string
		data []byte
		fn   *abi.Function
	}{
		{"getMarketId", EncodeGetMarketID(), getMarketIDFn},
		{"getPool", EncodeGetPool(), getPoolFn},
		{"getPoolConfigurator", EncodeGetPoolConfigurator(), getPoolConfiguratorFn},
		{"getPriceOracle", EncodeGetPriceOracle(), getPriceOracleFn},
		{"getACLManager", EncodeGetACLManager(), getACLManagerFn},
		{"getACLAdmin", EncodeGetACLAdmin(), getACLAdminFn},
		{"getPriceOracleSentinel", EncodeGetPriceOracleSentinel(), getPriceOracleSentinelFn},
		{"getPoolDataProvider", EncodeGetPoolDataProvider(), getPoolDataProviderFn},
	} {
		sel := tc.fn.Selector()
		require.Equal(t, sel[:], tc.data, tc.name)
	}
}

func TestAddressesProviderDecodeAddresses(t *testing.T) {
	pool := types.MustNewAddressFromHex("0x8bAB6d1b75f19e9eD9fCe8b9BD338844fF79aE27")
	word, err := abi.Pack(abi.NewTypes(abi.Address), pool)
	require.NoError(t, err)

	for _, tc := range []struct {
		name   string
		decode func([]byte) (*types.Address, error)
	}{
		{"decodeGetAddress", DecodeGetAddress},
		{"decodeGetPool", DecodeGetPool},
		{"decodeGetPoolConfigurator", DecodeGetPoolConfigurator},
		{"decodeGetPriceOracle", DecodeGetPriceOracle},
		{"decodeGetACLManager", DecodeGetACLManager},
		{"decodeGetACLAdmin", DecodeGetACLAdmin},
		{"decodeGetPriceOracleSentinel", DecodeGetPriceOracleSentinel},
		{"decodeGetPoolDataProvider", DecodeGetPoolDataProvider},
		{"decodeAddressesProvider", DecodeAddressesProvider},
	} {
		got, err := tc.decode(word)
		require.NoError(t, err, tc.name)
		require.True(t, got.Equal(pool), tc.name)

		got, err = tc.decode(word[:31])
		require.Nil(t, got, tc.name)
		require.ErrorContains(t, err, "aavev3: "+tc.name+": ", tc.name)

		dirty := append([]byte{0x01}, word[1:]...)
		got, err = tc.decode(dirty)
		require.Nil(t, got, tc.name)
		require.Error(t, err, tc.name)
	}
}

func TestDecodeGetMarketID(t *testing.T) {
	word, err := abi.Pack(abi.NewTypes(abi.String), "Aave V3 Base Sepolia Market")
	require.NoError(t, err)

	got, err := DecodeGetMarketID(word)
	require.NoError(t, err)
	require.Equal(t, "Aave V3 Base Sepolia Market", got)

	empty, err := abi.Pack(abi.NewTypes(abi.String), "")
	require.NoError(t, err)
	got, err = DecodeGetMarketID(empty)
	require.NoError(t, err)
	require.Empty(t, got)

	offset64 := append(append(new(big.Int).SetInt64(64).FillBytes(make([]byte, 32)), make([]byte, 32)...), word[32:]...)
	for _, tc := range []struct {
		name string
		data []byte
		want string
	}{
		{"nil", nil, "aavev3: decodeGetMarketID: 0 bytes, want at least 64"},
		{"one zero word", make([]byte, 32), "aavev3: decodeGetMarketID: 32 bytes, want at least 64"},
		{"self offset", make([]byte, 64), "aavev3: decodeGetMarketID: string offset 0, want 32"},
		{"offset 64", offset64, "aavev3: decodeGetMarketID: string offset 64, want 32"},
		{"truncated content", word[:64], "aavev3: decodeGetMarketID: abi: decode return from getMarketId: abi: byte length mismatch: dynamic length 27 exceeds available data"},
		{"zero length then a word", append(append(new(big.Int).SetInt64(32).FillBytes(make([]byte, 32)), make([]byte, 32)...), new(big.Int).SetInt64(1).FillBytes(make([]byte, 32))...), "aavev3: decodeGetMarketID: reply of 96 bytes is not the canonical encoding of a 0-byte string"},
		{"trailing word", append(append([]byte{}, word...), make([]byte, 32)...), "aavev3: decodeGetMarketID: reply of 128 bytes is not the canonical encoding of a 27-byte string"},
		{"dirty padding", append(append([]byte{}, word[:len(word)-1]...), 1), "aavev3: decodeGetMarketID: reply of 96 bytes is not the canonical encoding of a 27-byte string"},
	} {
		got, err := DecodeGetMarketID(tc.data)
		require.Empty(t, got, tc.name)
		require.EqualError(t, err, tc.want, tc.name)
	}
}
