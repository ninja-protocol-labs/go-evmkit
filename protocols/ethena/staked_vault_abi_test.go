package ethena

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
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc4626"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestStakedVaultEncodersMatchCast(t *testing.T) {
	user := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	cooldownAssets, err := EncodeCooldownAssets(big.NewInt(1000))
	require.NoError(t, err)
	cooldownShares, err := EncodeCooldownShares(big.NewInt(1000))
	require.NoError(t, err)
	unstake, err := EncodeUnstake(user)
	require.NoError(t, err)
	cooldowns, err := EncodeCooldowns(user)
	require.NoError(t, err)

	for _, tc := range []struct {
		got  []byte
		want string
	}{
		{cooldownAssets, "0xcdac52ed00000000000000000000000000000000000000000000000000000000000003e8"},
		{cooldownShares, "0x9343d9e100000000000000000000000000000000000000000000000000000000000003e8"},
		{unstake, "0xf2888dbb000000000000000000000000000000000000000000000000000000000000dead"},
		{cooldowns, "0x01320fe2000000000000000000000000000000000000000000000000000000000000dead"},
		{EncodeCooldownDuration(), "0x35269315"},
		{EncodeMaxCooldownDuration(), "0x1e9049cf"},
		{EncodeSilo(), "0xeb3beb29"},
		{EncodeGetUnvestedAmount(), "0xe7c2a608"},
		{EncodeVestingAmount(), "0x00728f76"},
		{EncodeLastDistributionTimestamp(), "0x20950933"},
	} {
		require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(tc.got))
	}
}

func TestStakedVaultEncodersRejectBadInput(t *testing.T) {
	tooBig := new(big.Int).Lsh(big.NewInt(1), 256)

	_, err := EncodeCooldownAssets(tooBig)
	require.ErrorContains(t, err, "ethena: encodeCooldownAssets: ")
	_, err = EncodeCooldownShares(big.NewInt(-1))
	require.ErrorContains(t, err, "ethena: encodeCooldownShares: ")
	_, err = EncodeUnstake(nil)
	require.ErrorContains(t, err, "ethena: encodeUnstake: ")
	_, err = EncodeCooldowns(nil)
	require.ErrorContains(t, err, "ethena: encodeCooldowns: ")
}

func TestStakedVaultUintDecoders(t *testing.T) {
	word, err := abi.Pack(abi.NewTypes(abi.Uint256), big.NewInt(604800))
	require.NoError(t, err)

	for name, decode := range map[string]func([]byte) (*big.Int, error){
		"decodeCooldownAssets":            DecodeCooldownAssets,
		"decodeCooldownShares":            DecodeCooldownShares,
		"decodeCooldownDuration":          DecodeCooldownDuration,
		"decodeMaxCooldownDuration":       DecodeMaxCooldownDuration,
		"decodeGetUnvestedAmount":         DecodeGetUnvestedAmount,
		"decodeVestingAmount":             DecodeVestingAmount,
		"decodeLastDistributionTimestamp": DecodeLastDistributionTimestamp,
	} {
		got, err := decode(word)
		require.NoError(t, err, name)
		require.Equal(t, "604800", got.String(), name)

		_, err = decode(word[:31])
		require.ErrorContains(t, err, "ethena: "+name+": ", name)
	}
}

func TestDecodeSiloAndCooldowns(t *testing.T) {
	silo := types.MustNewAddressFromHex("0x7FC7c91D556B400AFa565013E3F32055a0713425")
	word, err := abi.Pack(abi.NewTypes(abi.Address), silo)
	require.NoError(t, err)

	got, err := DecodeSilo(word)
	require.NoError(t, err)
	require.Equal(t, silo, got)
	_, err = DecodeSilo(word[:31])
	require.ErrorContains(t, err, "ethena: decodeSilo: ")

	pair, err := encoding.Hex.Decode("0x000000000000000000000000000000000000000000000000000000006953ce6000000000000000000000000000000000000000000000000d8d726b7177a80000")
	require.NoError(t, err)
	cooldown, err := DecodeCooldowns(pair)
	require.NoError(t, err)
	require.Equal(t, NewUserCooldown(big.NewInt(1767100000), new(big.Int).Mul(big.NewInt(250), big.NewInt(1e18))), cooldown)

	_, err = DecodeCooldowns(pair[:32])
	require.ErrorContains(t, err, "ethena: decodeCooldowns: ")

	overflow := make([]byte, 64)
	overflow[18] = 1
	_, err = DecodeCooldowns(overflow)
	require.ErrorContains(t, err, "ethena: decodeCooldowns: ")
}

func TestDecodeErrorMapsCustomErrors(t *testing.T) {
	for _, tc := range []struct {
		selector string
		want     error
	}{
		{"0x2c5211c6", ErrInvalidAmount},
		{"0xc1ab6dc1", ErrInvalidToken},
		{"0xb4b836aa", ErrMinSharesViolation},
		{"0xf50a3b52", ErrOperationNotAllowed},
		{"0x010133de", ErrStillVesting},
		{"0xfe7c5740", ErrCantBlacklistOwner},
		{"0xf6b2911f", ErrInvalidZeroAddress},
		{"0x63345388", ErrExcessiveRedeemAmount},
		{"0xdf53dde2", ErrExcessiveWithdrawAmount},
		{"0xe8ebb09a", ErrInvalidCooldown},
	} {
		data, err := encoding.Hex.Decode(tc.selector)
		require.NoError(t, err)
		err = DecodeError(data)
		require.ErrorIs(t, err, tc.want, tc.selector)
		require.EqualError(t, err, tc.want.Error()+": "+tc.selector)
	}
}

func TestDecodeErrorMapsRevertReasons(t *testing.T) {
	for _, tc := range []struct {
		reason string
		want   error
	}{
		{"ERC4626: deposit more than max", erc4626.ErrExceededMaxDeposit},
		{"ERC4626: mint more than max", erc4626.ErrExceededMaxMint},
		{"ERC4626: withdraw more than max", erc4626.ErrExceededMaxWithdraw},
		{"ERC4626: redeem more than max", erc4626.ErrExceededMaxRedeem},
		{"SafeERC20: ERC20 operation did not succeed", erc4626.ErrAssetTransferFailed},
		{"ERC20: transfer amount exceeds balance", erc20.ErrInsufficientBalance},
		{"ERC20: burn amount exceeds balance", erc20.ErrInsufficientBalance},
		{"ERC20: insufficient allowance", erc20.ErrInsufficientAllowance},
		{"ERC20: decreased allowance below zero", erc20.ErrInsufficientAllowance},
		{"ERC20: transfer from the zero address", erc20.ErrInvalidSender},
		{"ERC20: burn from the zero address", erc20.ErrInvalidSender},
		{"ERC20: transfer to the zero address", erc20.ErrInvalidReceiver},
		{"ERC20: mint to the zero address", erc20.ErrInvalidReceiver},
		{"ERC20: approve from the zero address", erc20.ErrInvalidApprover},
		{"ERC20: approve to the zero address", erc20.ErrInvalidSpender},
		{"ERC20Permit: expired deadline", erc2612.ErrExpiredSignature},
		{"ERC20Permit: invalid signature", erc2612.ErrInvalidSigner},
	} {
		packed, err := abi.Pack(abi.NewTypes(abi.String), tc.reason)
		require.NoError(t, err)
		require.ErrorIs(t, DecodeError(append([]byte{0x08, 0xc3, 0x79, 0xa0}, packed...)), tc.want, tc.reason)
	}
}

func TestDecodeErrorFallsBackToUnknown(t *testing.T) {
	packed, err := abi.Pack(abi.NewTypes(abi.String), "AccessControl: account is missing role")
	require.NoError(t, err)

	err = DecodeError(append([]byte{0x08, 0xc3, 0x79, 0xa0}, packed...))
	require.ErrorIs(t, err, ErrUnknown)
	require.EqualError(t, err, "unknown revert: AccessControl: account is missing role")

	err = DecodeError([]byte{0xde, 0xad, 0xbe, 0xef})
	require.ErrorIs(t, err, ErrUnknown)
	require.EqualError(t, err, "unknown revert: 0xdeadbeef")

	err = DecodeError(nil)
	require.ErrorIs(t, err, ErrUnknown)
}

func TestMapRevertError(t *testing.T) {
	revert := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0xf50a3b52"`)}
	mapped := MapRevertError(fmt.Errorf("rpc: eth_call: %w", revert))
	require.ErrorIs(t, mapped, ErrOperationNotAllowed)
	require.ErrorIs(t, mapped, revert)

	packed, err := abi.Pack(abi.NewTypes(abi.String), "ERC20: insufficient allowance")
	require.NoError(t, err)
	reason := &rpc.ResponseError{Code: 3, Message: "execution reverted: ERC20: insufficient allowance", Data: jsontext.Value(`"` + encoding.Hex.EncodePrefixed(append([]byte{0x08, 0xc3, 0x79, 0xa0}, packed...)) + `"`)}
	mapped = MapRevertError(reason)
	require.ErrorIs(t, mapped, erc20.ErrInsufficientAllowance)
	require.ErrorIs(t, mapped, reason)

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
