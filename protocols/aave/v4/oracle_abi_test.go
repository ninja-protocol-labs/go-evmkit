package v4

import (
	"encoding/json/jsontext"
	"fmt"
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestOracleFunctionSelectors(t *testing.T) {
	for _, tc := range []struct {
		name string
		fn   *abi.Function
		want string
	}{
		{"oracleDecimalsFn", oracleDecimalsFn, "0x313ce567"},
		{"oracleSpokeFn", oracleSpokeFn, "0x47bfbcc6"},
		{"getReservePriceFn", getReservePriceFn, "0xd45c35ff"},
		{"getReserveSourceFn", getReserveSourceFn, "0xe4337e38"},
		{"getReservesPricesFn", getReservesPricesFn, "0x7b5b8e9f"},
	} {
		sel := tc.fn.Selector()
		require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(sel[:]), tc.name)
	}
}

func TestOracleCalldata(t *testing.T) {
	seven := big.NewInt(7)

	require.Equal(t, "0x313ce567", encoding.Hex.EncodePrefixed(EncodeOracleDecimals()))
	require.Equal(t, "0x47bfbcc6", encoding.Hex.EncodePrefixed(EncodeOracleSpoke()))

	for _, tc := range []struct {
		name   string
		encode func() ([]byte, error)
		want   string
	}{
		{"getReservePrice", func() ([]byte, error) { return EncodeGetReservePrice(seven) }, "0xd45c35ff0000000000000000000000000000000000000000000000000000000000000007"},
		{"getReserveSource", func() ([]byte, error) { return EncodeGetReserveSource(seven) }, "0xe4337e380000000000000000000000000000000000000000000000000000000000000007"},
		{"getReservesPrices", func() ([]byte, error) {
			return EncodeGetReservesPrices([]*big.Int{big.NewInt(1), big.NewInt(2), big.NewInt(3)})
		}, "0x7b5b8e9f00000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000003000000000000000000000000000000000000000000000000000000000000000100000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000003"},
		{"getReservesPrices empty", func() ([]byte, error) { return EncodeGetReservesPrices(nil) }, "0x7b5b8e9f00000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000000"},
	} {
		data, err := tc.encode()
		require.NoError(t, err, tc.name)
		require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(data), tc.name)
	}

	_, err := EncodeGetReservePrice(big.NewInt(-1))
	require.ErrorIs(t, err, abi.ErrIntegerOutOfRange)
	require.ErrorContains(t, err, "aavev4: encodeGetReservePrice: ")
	_, err = EncodeGetReservesPrices([]*big.Int{big.NewInt(1), new(big.Int).Lsh(big.NewInt(1), 256)})
	require.ErrorIs(t, err, abi.ErrIntegerOutOfRange)
	require.ErrorContains(t, err, "aavev4: encodeGetReservesPrices: ")
}

func TestOracleDecodeResults(t *testing.T) {
	data, err := encoding.Hex.Decode("0x0000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000045d964b8000000000000000000000000000000000000000000000000000000000005f5e100")
	require.NoError(t, err)

	prices, err := DecodeGetReservesPrices(data)
	require.NoError(t, err)
	require.Equal(t, "[300000000000 100000000]", fmt.Sprint(prices))
	_, err = DecodeGetReservesPrices(data[:len(data)-1])
	require.ErrorContains(t, err, "aavev4: decodeGetReservesPrices: ")

	empty, err := abi.Pack(getReservesPricesFn.Outputs(), []*big.Int{})
	require.NoError(t, err)
	none, err := DecodeGetReservesPrices(empty)
	require.NoError(t, err)
	require.Empty(t, none)

	decimals, err := abi.Pack(oracleDecimalsFn.Outputs(), uint8(8))
	require.NoError(t, err)
	d, err := DecodeOracleDecimals(decimals)
	require.NoError(t, err)
	require.Equal(t, uint8(8), d)
	decimals[30] = 0x01
	_, err = DecodeOracleDecimals(decimals)
	require.ErrorIs(t, err, abi.ErrIntegerOutOfRange)

	spoke := types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")
	word, err := abi.Pack(oracleSpokeFn.Outputs(), spoke)
	require.NoError(t, err)
	s, err := DecodeOracleSpoke(word)
	require.NoError(t, err)
	require.True(t, spoke.Equal(s))
	src, err := DecodeGetReserveSource(word)
	require.NoError(t, err)
	require.True(t, spoke.Equal(src))

	for name, decode := range map[string]func([]byte) (any, error){
		"decodeOracleDecimals":    func(b []byte) (any, error) { return DecodeOracleDecimals(b) },
		"decodeOracleSpoke":       func(b []byte) (any, error) { return DecodeOracleSpoke(b) },
		"decodeGetReservePrice":   func(b []byte) (any, error) { return DecodeGetReservePrice(b) },
		"decodeGetReserveSource":  func(b []byte) (any, error) { return DecodeGetReserveSource(b) },
		"decodeGetReservesPrices": func(b []byte) (any, error) { return DecodeGetReservesPrices(b) },
	} {
		_, err := decode([]byte{0x01})
		require.ErrorContains(t, err, "aavev4: "+name+": ", name)
	}
}

func TestOracleErrorSelectors(t *testing.T) {
	for _, tc := range []struct {
		name     string
		abiErr   *abi.Error
		sentinel error
		want     string
	}{
		{"InvalidPrice", errInvalidPrice, ErrInvalidPrice, "0xf9632e86"},
		{"InvalidSource", errInvalidSource, ErrInvalidSource, "0x0246b0be"},
		{"InvalidSourceDecimals", errInvalidSourceDecimals, ErrInvalidSourceDecimals, "0xbbff7655"},
		{"OnlyDeployer", errOnlyDeployer, ErrOnlyDeployer, "0x618bbdd5"},
		{"OnlySpoke", errOnlySpoke, ErrOnlySpoke, "0x564cbba0"},
		{"OracleMismatch", errOracleMismatch, ErrOracleMismatch, "0x80e24704"},
		{"SpokeAlreadySet", errSpokeAlreadySet, ErrSpokeAlreadySet, "0x307ef04a"},
	} {
		sel := tc.abiErr.Selector()
		require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(sel[:]), tc.name)
		require.ErrorIs(t, DecodeError(sel[:]), tc.sentinel, tc.name)
	}

	invalidSource := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x0246b0be0000000000000000000000000000000000000000000000000000000000000007"`)}
	err := MapRevertError(fmt.Errorf("rpc: eth_call: %w", invalidSource))
	require.ErrorIs(t, err, ErrInvalidSource)
	var rpcErr *rpc.ResponseError
	require.ErrorAs(t, err, &rpcErr)
}
