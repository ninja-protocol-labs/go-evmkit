package lido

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
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc2612"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestLidoEncodersMatchCast(t *testing.T) {
	dead := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	beef := types.MustNewAddressFromHex("0x000000000000000000000000000000000000bEEF")

	submit, err := EncodeSubmit(beef)
	require.NoError(t, err)
	sharesOf, err := EncodeSharesOf(dead)
	require.NoError(t, err)
	byEth, err := EncodeGetSharesByPooledEth(big.NewInt(1_000_000_000_000_000))
	require.NoError(t, err)
	byShares, err := EncodeGetPooledEthByShares(big.NewInt(7))
	require.NoError(t, err)
	bySharesUp, err := EncodeGetPooledEthBySharesRoundUp(big.NewInt(7))
	require.NoError(t, err)
	transfer, err := EncodeTransferShares(beef, big.NewInt(5))
	require.NoError(t, err)
	transferFrom, err := EncodeTransferSharesFrom(dead, beef, big.NewInt(5))
	require.NoError(t, err)

	for _, tc := range []struct {
		got  []byte
		want string
	}{
		{submit, "0xa1903eab000000000000000000000000000000000000000000000000000000000000beef"},
		{sharesOf, "0xf5eb42dc000000000000000000000000000000000000000000000000000000000000dead"},
		{byEth, "0x1920845100000000000000000000000000000000000000000000000000038d7ea4c68000"},
		{byShares, "0x7a28fb880000000000000000000000000000000000000000000000000000000000000007"},
		{bySharesUp, "0x0103349c0000000000000000000000000000000000000000000000000000000000000007"},
		{transfer, "0x8fcb4e5b000000000000000000000000000000000000000000000000000000000000beef0000000000000000000000000000000000000000000000000000000000000005"},
		{transferFrom, "0x6d780459000000000000000000000000000000000000000000000000000000000000dead000000000000000000000000000000000000000000000000000000000000beef0000000000000000000000000000000000000000000000000000000000000005"},
		{EncodeGetTotalPooledEther(), "0x37cfdaca"},
		{EncodeGetTotalShares(), "0xd5002f2e"},
		{EncodeGetBufferedEther(), "0x47b714e0"},
		{EncodeGetCurrentStakeLimit(), "0x609c4c6c"},
		{EncodeGetStakeLimitFullInfo(), "0x665b4b0b"},
		{EncodeIsStakingPaused(), "0x1ea7ca89"},
		{EncodeGetContractVersion(), "0x8aa10435"},
		{EncodeGetLidoLocator(), "0xe654ff17"},
		{EncodeEIP712Domain(), "0x84b0196e"},
	} {
		require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(tc.got))
	}
}

func TestLidoEncodersRejectOutOfRangeAmounts(t *testing.T) {
	beef := types.MustNewAddressFromHex("0x000000000000000000000000000000000000bEEF")
	tooBig := new(big.Int).Lsh(big.NewInt(1), 256)

	_, err := EncodeGetSharesByPooledEth(tooBig)
	require.ErrorContains(t, err, "lido: encodeGetSharesByPooledEth: ")
	_, err = EncodeGetPooledEthByShares(big.NewInt(-1))
	require.ErrorContains(t, err, "lido: encodeGetPooledEthByShares: ")
	_, err = EncodeGetPooledEthBySharesRoundUp(tooBig)
	require.ErrorContains(t, err, "lido: encodeGetPooledEthBySharesRoundUp: ")
	_, err = EncodeTransferShares(beef, tooBig)
	require.ErrorContains(t, err, "lido: encodeTransferShares: ")
	_, err = EncodeTransferSharesFrom(beef, beef, tooBig)
	require.ErrorContains(t, err, "lido: encodeTransferSharesFrom: ")
}

func TestLidoUintDecoders(t *testing.T) {
	word, err := abi.Pack(abi.NewTypes(abi.Uint256), big.NewInt(797949761936416))
	require.NoError(t, err)

	for name, decode := range map[string]func([]byte) (*big.Int, error){
		"decodeSubmit":                      DecodeSubmit,
		"decodeSharesOf":                    DecodeSharesOf,
		"decodeGetSharesByPooledEth":        DecodeGetSharesByPooledEth,
		"decodeGetPooledEthByShares":        DecodeGetPooledEthByShares,
		"decodeGetPooledEthBySharesRoundUp": DecodeGetPooledEthBySharesRoundUp,
		"decodeTransferShares":              DecodeTransferShares,
		"decodeTransferSharesFrom":          DecodeTransferSharesFrom,
		"decodeGetTotalPooledEther":         DecodeGetTotalPooledEther,
		"decodeGetTotalShares":              DecodeGetTotalShares,
		"decodeGetBufferedEther":            DecodeGetBufferedEther,
		"decodeGetCurrentStakeLimit":        DecodeGetCurrentStakeLimit,
		"decodeGetContractVersion":          DecodeGetContractVersion,
	} {
		got, err := decode(word)
		require.NoError(t, err, name)
		require.Equal(t, "797949761936416", got.String(), name)

		for _, bad := range [][]byte{nil, {0x01}, word[:31]} {
			got, err = decode(bad)
			require.Nil(t, got, name)
			require.ErrorContains(t, err, "lido: "+name+": ", name)
		}
	}
}

func TestLidoBoolAndAddressDecoders(t *testing.T) {
	locator := types.MustNewAddressFromHex("0xC1d0b3DE6792Bf6b4b37EccdcC24e45978Cfd2Eb")
	trueWord, err := abi.Pack(abi.NewTypes(abi.Bool), true)
	require.NoError(t, err)
	locatorWord, err := abi.Pack(abi.NewTypes(abi.Address), locator)
	require.NoError(t, err)

	paused, err := DecodeIsStakingPaused(trueWord)
	require.NoError(t, err)
	require.True(t, paused)
	paused, err = DecodeIsStakingPaused([]byte{0x01})
	require.False(t, paused)
	require.ErrorContains(t, err, "lido: decodeIsStakingPaused: ")
	paused, err = DecodeIsStakingPaused(append(make([]byte, 31), 0x02))
	require.False(t, paused)
	require.ErrorContains(t, err, "lido: decodeIsStakingPaused: ")

	got, err := DecodeGetLidoLocator(locatorWord)
	require.NoError(t, err)
	require.True(t, got.Equal(locator))
	got, err = DecodeGetLidoLocator(append([]byte{0x01}, locatorWord[1:]...))
	require.Nil(t, got)
	require.ErrorContains(t, err, "lido: decodeGetLidoLocator: ")
}

func TestDecodeGetStakeLimitFullInfo(t *testing.T) {
	data, err := abi.Pack(abi.NewTypes(abi.Bool, abi.Bool, abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256), false, true, big.NewInt(150_000), big.NewInt(150_000), big.NewInt(6400), big.NewInt(149_984), big.NewInt(26728989))
	require.NoError(t, err)

	info, err := DecodeGetStakeLimitFullInfo(data)
	require.NoError(t, err)
	require.Equal(t, NewStakeLimitInfo(false, true, big.NewInt(150_000), big.NewInt(150_000), big.NewInt(6400), big.NewInt(149_984), big.NewInt(26728989)), info)

	for _, bad := range [][]byte{nil, data[:32*6], append(make([]byte, 31), append([]byte{0x02}, data[32:]...)...)} {
		info, err = DecodeGetStakeLimitFullInfo(bad)
		require.Nil(t, info)
		require.ErrorContains(t, err, "lido: decodeGetStakeLimitFullInfo: ")
	}
}

func TestDecodeEIP712Domain(t *testing.T) {
	steth := types.MustNewAddressFromHex("0xae7ab96520DE3A18E5e111B5EaAb095312D7fE84")
	data, err := abi.Pack(abi.NewTypes(abi.String, abi.String, abi.Uint256, abi.Address), "Liquid staked Ether 2.0", "2", big.NewInt(1), steth)
	require.NoError(t, err)

	domain, err := DecodeEIP712Domain(data)
	require.NoError(t, err)
	require.Equal(t, "Liquid staked Ether 2.0", domain.Name)
	require.Equal(t, "2", domain.Version)
	require.Equal(t, "1", domain.ChainID.String())
	require.True(t, domain.VerifyingContract.Equal(steth))
	require.Nil(t, domain.Salt)

	for _, bad := range [][]byte{nil, data[:64], {0x01}} {
		domain, err = DecodeEIP712Domain(bad)
		require.Nil(t, domain)
		require.ErrorContains(t, err, "lido: decodeEIP712Domain: ")
	}
}

func TestDecodeErrorMapsRevertReasons(t *testing.T) {
	for _, tc := range []struct {
		reason string
		want   error
	}{
		{"STAKING_PAUSED", ErrStakingPaused},
		{"STAKE_LIMIT", ErrStakeLimit},
		{"ZERO_DEPOSIT", ErrZeroDeposit},
		{"CONTRACT_IS_STOPPED", ErrContractStopped},
		{"ETH_TOO_LARGE", ErrAmountTooLarge},
		{"SHARES_TOO_LARGE", ErrAmountTooLarge},
		{"BALANCE_EXCEEDED", erc20.ErrInsufficientBalance},
		{"ALLOWANCE_EXCEEDED", erc20.ErrInsufficientAllowance},
		{"ALLOWANCE_BELOW_ZERO", erc20.ErrInsufficientAllowance},
		{"TRANSFER_FROM_ZERO_ADDR", erc20.ErrInvalidSender},
		{"TRANSFER_TO_ZERO_ADDR", erc20.ErrInvalidReceiver},
		{"TRANSFER_TO_STETH_CONTRACT", erc20.ErrInvalidReceiver},
		{"MINT_TO_ZERO_ADDR", erc20.ErrInvalidReceiver},
		{"APPROVE_FROM_ZERO_ADDR", erc20.ErrInvalidApprover},
		{"APPROVE_TO_ZERO_ADDR", erc20.ErrInvalidSpender},
		{"DEADLINE_EXPIRED", erc2612.ErrExpiredSignature},
		{"INVALID_SIGNATURE", erc2612.ErrInvalidSigner},
		{"wstETH: can't wrap zero stETH", ErrZeroAmount},
		{"wstETH: zero amount unwrap not allowed", ErrZeroAmount},
		{"ERC20: transfer amount exceeds balance", erc20.ErrInsufficientBalance},
		{"ERC20: burn amount exceeds balance", erc20.ErrInsufficientBalance},
		{"ERC20: transfer amount exceeds allowance", erc20.ErrInsufficientAllowance},
		{"ERC20: decreased allowance below zero", erc20.ErrInsufficientAllowance},
		{"ERC20: transfer from the zero address", erc20.ErrInvalidSender},
		{"ERC20: transfer to the zero address", erc20.ErrInvalidReceiver},
		{"ERC20: mint to the zero address", erc20.ErrInvalidReceiver},
		{"ERC20: burn from the zero address", erc20.ErrInvalidSender},
		{"ERC20: approve from the zero address", erc20.ErrInvalidApprover},
		{"ERC20: approve to the zero address", erc20.ErrInvalidSpender},
		{"ERC20Permit: expired deadline", erc2612.ErrExpiredSignature},
		{"ERC20Permit: invalid signature", erc2612.ErrInvalidSigner},
	} {
		packed, err := abi.Pack(abi.NewTypes(abi.String), tc.reason)
		require.NoError(t, err)
		require.ErrorIs(t, DecodeError(append([]byte{0x08, 0xc3, 0x79, 0xa0}, packed...)), tc.want, tc.reason)
	}
	require.Len(t, revertReasons, 31)
}

func TestDecodeErrorFallsBackToUnknown(t *testing.T) {
	packed, err := abi.Pack(abi.NewTypes(abi.String), "APP_AUTH_FAILED")
	require.NoError(t, err)

	err = DecodeError(append([]byte{0x08, 0xc3, 0x79, 0xa0}, packed...))
	require.ErrorIs(t, err, ErrUnknown)
	require.EqualError(t, err, "unknown revert: APP_AUTH_FAILED")

	err = DecodeError([]byte{0xde, 0xad, 0xbe, 0xef})
	require.ErrorIs(t, err, ErrUnknown)
	require.EqualError(t, err, "unknown revert: 0xdeadbeef")

	err = DecodeError(nil)
	require.ErrorIs(t, err, ErrUnknown)
}

func TestMapRevertError(t *testing.T) {
	packed, err := abi.Pack(abi.NewTypes(abi.String), "STAKE_LIMIT")
	require.NoError(t, err)
	data := encoding.Hex.EncodePrefixed(append([]byte{0x08, 0xc3, 0x79, 0xa0}, packed...))

	revert := &rpc.ResponseError{Code: 3, Message: "execution reverted: STAKE_LIMIT", Data: jsontext.Value(`"` + data + `"`)}
	mapped := MapRevertError(fmt.Errorf("rpc: eth_call: %w", revert))
	require.ErrorIs(t, mapped, ErrStakeLimit)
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
