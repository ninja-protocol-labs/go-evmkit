package rocketpool

import (
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestContractAddressKeyMatchesCast(t *testing.T) {
	key := ContractAddressKey(ContractDepositPool)
	require.Equal(t, "0x65dd923ddfc8d8ae6088f80077201d2403cbd565f0ba25e09841e2799ec90bb2", encoding.Hex.EncodePrefixed(key[:]))
}

func TestRocketPoolEncodersMatchCast(t *testing.T) {
	getAddress, err := EncodeGetAddress(ContractAddressKey(ContractDepositPool))
	require.NoError(t, err)
	burn, err := EncodeBurn(big.NewInt(1000))
	require.NoError(t, err)
	getEthValue, err := EncodeGetEthValue(big.NewInt(1000))
	require.NoError(t, err)
	getRethValue, err := EncodeGetRethValue(big.NewInt(1000))
	require.NoError(t, err)

	for _, tc := range []struct {
		got  []byte
		want string
	}{
		{getAddress, "0x21f8a72165dd923ddfc8d8ae6088f80077201d2403cbd565f0ba25e09841e2799ec90bb2"},
		{burn, "0x42966c6800000000000000000000000000000000000000000000000000000000000003e8"},
		{getEthValue, "0x8b32fa2300000000000000000000000000000000000000000000000000000000000003e8"},
		{getRethValue, "0x4346f03e00000000000000000000000000000000000000000000000000000000000003e8"},
		{EncodeDeposit(), "0xd0e30db0"},
		{EncodeGetBalance(), "0x12065fe0"},
		{EncodeGetExcessBalance(), "0x888b042f"},
		{EncodeGetMaximumDepositAmount(), "0x1eddb626"},
		{EncodeGetExchangeRate(), "0xe6aa216c"},
		{EncodeGetTotalCollateral(), "0xd6eb5910"},
		{EncodeGetCollateralRate(), "0x852185fc"},
		{EncodeGetDepositEnabled(), "0x6ada7847"},
		{EncodeGetAssignDepositsEnabled(), "0x47fa434a"},
		{EncodeGetMinimumDeposit(), "0x035cf142"},
		{EncodeGetMaximumDepositPoolSize(), "0xfd6ce89e"},
		{EncodeGetDepositFee(), "0x0de705b5"},
	} {
		require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(tc.got))
	}
}

func TestRocketPoolEncodersRejectBadInput(t *testing.T) {
	tooBig := new(big.Int).Lsh(big.NewInt(1), 256)

	_, err := EncodeBurn(tooBig)
	require.ErrorContains(t, err, "rocketpool: encodeBurn: ")
	_, err = EncodeGetEthValue(big.NewInt(-1))
	require.ErrorContains(t, err, "rocketpool: encodeGetEthValue: ")
	_, err = EncodeGetRethValue(nil)
	require.ErrorContains(t, err, "rocketpool: encodeGetRethValue: ")
}

func TestRocketPoolUintDecoders(t *testing.T) {
	word, err := abi.Pack(abi.NewTypes(abi.Uint256), big.NewInt(1178915968907380902))
	require.NoError(t, err)

	for name, decode := range map[string]func([]byte) (*big.Int, error){
		"decodeGetBalance":                DecodeGetBalance,
		"decodeGetExcessBalance":          DecodeGetExcessBalance,
		"decodeGetMaximumDepositAmount":   DecodeGetMaximumDepositAmount,
		"decodeGetEthValue":               DecodeGetEthValue,
		"decodeGetRethValue":              DecodeGetRethValue,
		"decodeGetExchangeRate":           DecodeGetExchangeRate,
		"decodeGetTotalCollateral":        DecodeGetTotalCollateral,
		"decodeGetCollateralRate":         DecodeGetCollateralRate,
		"decodeGetMinimumDeposit":         DecodeGetMinimumDeposit,
		"decodeGetMaximumDepositPoolSize": DecodeGetMaximumDepositPoolSize,
		"decodeGetDepositFee":             DecodeGetDepositFee,
	} {
		got, err := decode(word)
		require.NoError(t, err, name)
		require.Equal(t, "1178915968907380902", got.String(), name)

		_, err = decode(word[:31])
		require.ErrorContains(t, err, "rocketpool: "+name+": ", name)
	}
}

func TestRocketPoolBoolAndAddressDecoders(t *testing.T) {
	yes, err := abi.Pack(abi.NewTypes(abi.Bool), true)
	require.NoError(t, err)
	dirty := make([]byte, 32)
	dirty[31] = 2

	for name, decode := range map[string]func([]byte) (bool, error){
		"decodeGetDepositEnabled":        DecodeGetDepositEnabled,
		"decodeGetAssignDepositsEnabled": DecodeGetAssignDepositsEnabled,
	} {
		got, err := decode(yes)
		require.NoError(t, err, name)
		require.True(t, got, name)

		_, err = decode(dirty)
		require.ErrorContains(t, err, "rocketpool: "+name+": ", name)
	}

	pool := types.MustNewAddressFromHex("0xCE15294273CFb9D9b628F4D61636623decDF4fdC")
	word, err := abi.Pack(abi.NewTypes(abi.Address), pool)
	require.NoError(t, err)
	got, err := DecodeGetAddress(word)
	require.NoError(t, err)
	require.Equal(t, pool, got)
	_, err = DecodeGetAddress(word[:31])
	require.ErrorContains(t, err, "rocketpool: decodeGetAddress: ")
}

func TestDecodeErrorMapsRevertReasons(t *testing.T) {
	for _, tc := range []struct {
		reason string
		want   error
	}{
		{"Deposits into Rocket Pool are currently disabled", ErrDepositsDisabled},
		{"The deposited amount is less than the minimum deposit size", ErrBelowMinimumDeposit},
		{"The deposit pool size after depositing exceeds the maximum size", ErrDepositPoolFull},
		{"Invalid or outdated contract", ErrOutdatedContract},
		{"Contract not found", ErrContractNotFound},
		{"Invalid token mint amount", ErrInvalidMintAmount},
		{"Invalid token burn amount", ErrInvalidBurnAmount},
		{"Insufficient ETH balance for exchange", ErrInsufficientCollateral},
		{"Insufficient excess balance for withdrawal", ErrInsufficientCollateral},
		{"Not enough time has passed since deposit", ErrDepositDelay},
		{"Cannot calculate rETH token amount while total network balance is zero", ErrZeroNetworkBalance},
		{"Insufficient rETH balance", erc20.ErrInsufficientBalance},
		{"ERC20: transfer amount exceeds balance", erc20.ErrInsufficientBalance},
		{"ERC20: burn amount exceeds balance", erc20.ErrInsufficientBalance},
		{"ERC20: transfer amount exceeds allowance", erc20.ErrInsufficientAllowance},
		{"ERC20: decreased allowance below zero", erc20.ErrInsufficientAllowance},
		{"ERC20: transfer from the zero address", erc20.ErrInvalidSender},
		{"ERC20: burn from the zero address", erc20.ErrInvalidSender},
		{"ERC20: transfer to the zero address", erc20.ErrInvalidReceiver},
		{"ERC20: mint to the zero address", erc20.ErrInvalidReceiver},
		{"ERC20: approve from the zero address", erc20.ErrInvalidApprover},
		{"ERC20: approve to the zero address", erc20.ErrInvalidSpender},
	} {
		packed, err := abi.Pack(abi.NewTypes(abi.String), tc.reason)
		require.NoError(t, err)
		err = DecodeError(append([]byte{0x08, 0xc3, 0x79, 0xa0}, packed...))
		require.ErrorIs(t, err, tc.want, tc.reason)
		require.Equal(t, tc.want, err, tc.reason)
	}
}

func TestDecodeErrorFallsBackToUnknown(t *testing.T) {
	packed, err := abi.Pack(abi.NewTypes(abi.String), "SafeMath: subtraction overflow")
	require.NoError(t, err)

	err = DecodeError(append([]byte{0x08, 0xc3, 0x79, 0xa0}, packed...))
	require.ErrorIs(t, err, ErrUnknown)
	require.EqualError(t, err, "unknown revert: SafeMath: subtraction overflow")

	err = DecodeError([]byte{0xde, 0xad, 0xbe, 0xef})
	require.ErrorIs(t, err, ErrUnknown)
	require.EqualError(t, err, "unknown revert: 0xdeadbeef")

	err = DecodeError(nil)
	require.ErrorIs(t, err, ErrUnknown)
}

func TestMapRevertError(t *testing.T) {
	packed, err := abi.Pack(abi.NewTypes(abi.String), "Insufficient ETH balance for exchange")
	require.NoError(t, err)
	revert := &rpc.ResponseError{Code: 3, Message: "execution reverted: Insufficient ETH balance for exchange", Data: jsontext.Value(`"` + encoding.Hex.EncodePrefixed(append([]byte{0x08, 0xc3, 0x79, 0xa0}, packed...)) + `"`)}
	mapped := MapRevertError(fmt.Errorf("rpc: eth_call: %w", revert))
	require.ErrorIs(t, mapped, ErrInsufficientCollateral)
	require.ErrorIs(t, mapped, revert)

	empty := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x"`)}
	mapped = MapRevertError(empty)
	require.ErrorIs(t, mapped, empty)
	require.NotErrorIs(t, mapped, ErrUnknown)

	dial := errors.New("dial tcp: connection refused")
	require.Equal(t, dial, MapRevertError(dial))

	require.NoError(t, MapRevertError(nil))
	var nilRPC *rpc.ResponseError
	require.NoError(t, MapRevertError(nilRPC))
}
