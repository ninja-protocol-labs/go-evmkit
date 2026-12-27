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

func TestGiverFunctionSelectors(t *testing.T) {
	for _, tc := range []struct {
		name string
		fn   *abi.Function
		want string
	}{
		{"supplyOnBehalfOfFn", supplyOnBehalfOfFn, "0xfdf3ca71"},
		{"repayOnBehalfOfFn", repayOnBehalfOfFn, "0x115f67a9"},
	} {
		sel := tc.fn.Selector()
		require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(sel[:]), tc.name)
	}
}

func TestGiverCalldata(t *testing.T) {
	spoke := types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	id := big.NewInt(7)
	amount := big.NewInt(1_000_000)
	tail := "00000000000000000000000094e7a5dcbe816e498b89ab752661904e2f56c485000000000000000000000000000000000000000000000000000000000000000700000000000000000000000000000000000000000000000000000000000f4240000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d52"

	for _, tc := range []struct {
		name   string
		encode func(*types.Address, *big.Int, *big.Int, *types.Address) ([]byte, error)
		want   string
	}{
		{"supplyOnBehalfOf", EncodeSupplyOnBehalfOf, "0xfdf3ca71" + tail},
		{"repayOnBehalfOf", EncodeRepayOnBehalfOf, "0x115f67a9" + tail},
	} {
		data, err := tc.encode(spoke, id, amount, user)
		require.NoError(t, err, tc.name)
		require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(data), tc.name)

		_, err = tc.encode(spoke, id, big.NewInt(-1), user)
		require.ErrorIs(t, err, abi.ErrIntegerOutOfRange, tc.name)
		require.ErrorContains(t, err, "aavev4: encode", tc.name)
		_, err = tc.encode(spoke, new(big.Int).Lsh(big.NewInt(1), 256), amount, user)
		require.ErrorIs(t, err, abi.ErrIntegerOutOfRange, tc.name)
	}
}

func TestGiverDecodeResults(t *testing.T) {
	pair, err := abi.Pack(supplyOnBehalfOfFn.Outputs(), big.NewInt(974_471), big.NewInt(1_000_000))
	require.NoError(t, err)
	for name, decode := range map[string]func([]byte) (*ActionResult, error){
		"decodeSupplyOnBehalfOf": DecodeSupplyOnBehalfOf,
		"decodeRepayOnBehalfOf":  DecodeRepayOnBehalfOf,
	} {
		out, err := decode(pair)
		require.NoError(t, err, name)
		require.Equal(t, "974471", out.Shares.String(), name)
		require.Equal(t, "1000000", out.Amount.String(), name)
		_, err = decode(pair[:63])
		require.ErrorContains(t, err, "aavev4: "+name+": ", name)
		_, err = decode(nil)
		require.ErrorContains(t, err, "aavev4: "+name+": ", name)
	}
}

func TestPositionManagerErrorSelectors(t *testing.T) {
	for _, tc := range []struct {
		name     string
		abiErr   *abi.Error
		sentinel error
		want     string
	}{
		{"DelegateeNotAllowed", errDelegateeNotAllowed, ErrDelegateeNotAllowed, "0xfada00e8"},
		{"InsufficientBorrowAllowance", errInsufficientBorrowAllowance, ErrInsufficientBorrowAllowance, "0x31577909"},
		{"InsufficientWithdrawAllowance", errInsufficientWithdrawAllowance, ErrInsufficientWithdrawAllowance, "0xa0edc624"},
		{"RepayOnBehalfMaxUintNotAllowed", errRepayOnBehalfMaxUintNotAllowed, ErrRepayOnBehalfMaxUintNotAllowed, "0x61306f9d"},
	} {
		sel := tc.abiErr.Selector()
		require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(sel[:]), tc.name)
		require.ErrorIs(t, DecodeError(sel[:]), tc.sentinel, tc.name)
	}

	args, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint256), big.NewInt(5), big.NewInt(9))
	require.NoError(t, err)
	sel := errInsufficientBorrowAllowance.Selector()
	data := append(sel[:], args...)
	short := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"` + encoding.Hex.EncodePrefixed(data) + `"`)}
	err = MapRevertError(fmt.Errorf("rpc: eth_estimateGas: %w", short))
	require.ErrorIs(t, err, ErrInsufficientBorrowAllowance)
	var rpcErr *rpc.ResponseError
	require.ErrorAs(t, err, &rpcErr)
}

func TestGiverEventTopics(t *testing.T) {
	for _, tc := range []struct {
		name   string
		event  *abi.Event
		want   string
		topics int
	}{
		{"SupplyOnBehalfOf", supplyOnBehalfOfEvent, "0xbfc02064a33362b7e05e87e92e2b495d1c3305eff06b77eb6b7bbdbe7c871456", 4},
		{"RepayOnBehalfOf", repayOnBehalfOfEvent, "0x5583a9c669606ecca39b834015a4588f03b174f3e970cf7903f0d2c78f5e4e35", 4},
	} {
		topic, ok := tc.event.Topic0()
		require.True(t, ok, tc.name)
		require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(topic[:]), tc.name)
		require.Equal(t, tc.topics, tc.event.TopicCount(), tc.name)
	}
}
