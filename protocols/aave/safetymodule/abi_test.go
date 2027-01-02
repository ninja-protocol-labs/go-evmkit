package safetymodule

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

func TestSafetyModuleEncodersMatchCast(t *testing.T) {
	user := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	stkaave := types.MustNewAddressFromHex("0x4da27a545c0c5B758a6BA100e3a049001de870f5")
	r, _ := new(big.Int).SetString("1111111111111111111111111111111111111111111111111111111111111111", 16)
	s, _ := new(big.Int).SetString("2222222222222222222222222222222222222222222222222222222222222222", 16)
	sig, err := types.NewSignatureFromRSV(r, s, 0)
	require.NoError(t, err)

	previewStake, err := EncodePreviewStake(big.NewInt(1000))
	require.NoError(t, err)
	previewRedeem, err := EncodePreviewRedeem(big.NewInt(1000))
	require.NoError(t, err)
	totalRewards, err := EncodeGetTotalRewardsBalance(user)
	require.NoError(t, err)
	toClaim, err := EncodeStakerRewardsToClaim(user)
	require.NoError(t, err)
	cooldowns, err := EncodeStakersCooldowns(user)
	require.NoError(t, err)
	assets, err := EncodeAssets(user)
	require.NoError(t, err)
	userAssetData, err := EncodeGetUserAssetData(user, stkaave)
	require.NoError(t, err)
	nonces, err := EncodeNonces(user)
	require.NoError(t, err)
	stake, err := EncodeStake(user, big.NewInt(1000))
	require.NoError(t, err)
	stakeWithPermit, err := EncodeStakeWithPermit(big.NewInt(1000), big.NewInt(1800000000), sig)
	require.NoError(t, err)
	redeem, err := EncodeRedeem(user, big.NewInt(1000))
	require.NoError(t, err)
	claim, err := EncodeClaimRewards(user, big.NewInt(1000))
	require.NoError(t, err)
	claimAndRedeem, err := EncodeClaimRewardsAndRedeem(user, big.NewInt(1000), big.NewInt(2000))
	require.NoError(t, err)
	claimAndStake, err := EncodeClaimRewardsAndStake(user, big.NewInt(1000))
	require.NoError(t, err)

	for _, tc := range []struct {
		got  []byte
		want string
	}{
		{EncodeStakedToken(), "0x312f6b83"},
		{EncodeRewardToken(), "0x99248ea7"},
		{EncodeRewardsVault(), "0x946776cd"},
		{EncodeUnstakeWindow(), "0x359c4a96"},
		{EncodeDistributionEnd(), "0x919cd40f"},
		{EncodeLowerBound(), "0x6198e135"},
		{EncodeGetCooldownSeconds(), "0x616e0bf9"},
		{EncodeGetExchangeRate(), "0xe6aa216c"},
		{EncodeGetMaxSlashablePercentage(), "0xf34d96da"},
		{EncodeInPostSlashingPeriod(), "0xf036bc68"},
		{EncodeCooldown(), "0x787a08a6"},
		{previewStake, "0x727a5d5700000000000000000000000000000000000000000000000000000000000003e8"},
		{previewRedeem, "0x4cdad50600000000000000000000000000000000000000000000000000000000000003e8"},
		{totalRewards, "0x8dbefee2000000000000000000000000000000000000000000000000000000000000dead"},
		{toClaim, "0x7e90d7ef000000000000000000000000000000000000000000000000000000000000dead"},
		{cooldowns, "0x091030c3000000000000000000000000000000000000000000000000000000000000dead"},
		{assets, "0xf11b8188000000000000000000000000000000000000000000000000000000000000dead"},
		{userAssetData, "0x3373ee4c000000000000000000000000000000000000000000000000000000000000dead0000000000000000000000004da27a545c0c5b758a6ba100e3a049001de870f5"},
		{nonces, "0xb9844d8d000000000000000000000000000000000000000000000000000000000000dead"},
		{stake, "0xadc9772e000000000000000000000000000000000000000000000000000000000000dead00000000000000000000000000000000000000000000000000000000000003e8"},
		{stakeWithPermit, "0xecd9ba8200000000000000000000000000000000000000000000000000000000000003e8000000000000000000000000000000000000000000000000000000006b49d200000000000000000000000000000000000000000000000000000000000000001b11111111111111111111111111111111111111111111111111111111111111112222222222222222222222222222222222222222222222222222222222222222"},
		{redeem, "0x1e9a6950000000000000000000000000000000000000000000000000000000000000dead00000000000000000000000000000000000000000000000000000000000003e8"},
		{claim, "0x9a99b4f0000000000000000000000000000000000000000000000000000000000000dead00000000000000000000000000000000000000000000000000000000000003e8"},
		{claimAndRedeem, "0xeab52318000000000000000000000000000000000000000000000000000000000000dead00000000000000000000000000000000000000000000000000000000000003e800000000000000000000000000000000000000000000000000000000000007d0"},
		{claimAndStake, "0x955e18af000000000000000000000000000000000000000000000000000000000000dead00000000000000000000000000000000000000000000000000000000000003e8"},
	} {
		require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(tc.got))
	}
}

func TestSafetyModuleEncodersRejectBadInput(t *testing.T) {
	user := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	tooBig := new(big.Int).Lsh(big.NewInt(1), 256)

	_, err := EncodePreviewStake(tooBig)
	require.ErrorContains(t, err, "safetymodule: encodePreviewStake: ")
	_, err = EncodePreviewRedeem(big.NewInt(-1))
	require.ErrorContains(t, err, "safetymodule: encodePreviewRedeem: ")
	_, err = EncodeStake(user, nil)
	require.ErrorContains(t, err, "safetymodule: encodeStake: ")
	_, err = EncodeRedeem(user, tooBig)
	require.ErrorContains(t, err, "safetymodule: encodeRedeem: ")
	_, err = EncodeClaimRewards(user, tooBig)
	require.ErrorContains(t, err, "safetymodule: encodeClaimRewards: ")
	_, err = EncodeClaimRewardsAndRedeem(user, big.NewInt(1), tooBig)
	require.ErrorContains(t, err, "safetymodule: encodeClaimRewardsAndRedeem: ")
	_, err = EncodeClaimRewardsAndStake(user, tooBig)
	require.ErrorContains(t, err, "safetymodule: encodeClaimRewardsAndStake: ")
	_, err = EncodeStakeWithPermit(big.NewInt(1), big.NewInt(1), nil)
	require.EqualError(t, err, "safetymodule: encodeStakeWithPermit: signature is nil or empty")
	_, err = EncodeStakeWithPermit(big.NewInt(1), big.NewInt(1), &types.Signature{})
	require.EqualError(t, err, "safetymodule: encodeStakeWithPermit: signature is nil or empty")
}

func TestSafetyModuleUintDecoders(t *testing.T) {
	word, err := abi.Pack(abi.NewTypes(abi.Uint256), big.NewInt(172800))
	require.NoError(t, err)

	for name, decode := range map[string]func([]byte) (*big.Int, error){
		"decodeUnstakeWindow":             DecodeUnstakeWindow,
		"decodeDistributionEnd":           DecodeDistributionEnd,
		"decodeLowerBound":                DecodeLowerBound,
		"decodeGetCooldownSeconds":        DecodeGetCooldownSeconds,
		"decodeGetExchangeRate":           DecodeGetExchangeRate,
		"decodeGetMaxSlashablePercentage": DecodeGetMaxSlashablePercentage,
		"decodePreviewStake":              DecodePreviewStake,
		"decodePreviewRedeem":             DecodePreviewRedeem,
		"decodeGetTotalRewardsBalance":    DecodeGetTotalRewardsBalance,
		"decodeStakerRewardsToClaim":      DecodeStakerRewardsToClaim,
		"decodeGetUserAssetData":          DecodeGetUserAssetData,
		"decodeNonces":                    DecodeNonces,
		"decodeClaimRewardsAndStake":      DecodeClaimRewardsAndStake,
	} {
		got, err := decode(word)
		require.NoError(t, err, name)
		require.Equal(t, "172800", got.String(), name)

		_, err = decode(word[:31])
		require.ErrorContains(t, err, "safetymodule: "+name+": ", name)
	}

	rate := make([]byte, 32)
	rate[4] = 1
	_, err = DecodeGetExchangeRate(rate)
	require.ErrorContains(t, err, "safetymodule: decodeGetExchangeRate: ")
}

func TestSafetyModuleAddressAndBoolDecoders(t *testing.T) {
	aave := types.MustNewAddressFromHex("0x7Fc66500c84A76Ad7e9c93437bFc5Ac33E2DDaE9")
	word, err := abi.Pack(abi.NewTypes(abi.Address), aave)
	require.NoError(t, err)

	for name, decode := range map[string]func([]byte) (*types.Address, error){
		"decodeStakedToken":  DecodeStakedToken,
		"decodeRewardToken":  DecodeRewardToken,
		"decodeRewardsVault": DecodeRewardsVault,
	} {
		got, err := decode(word)
		require.NoError(t, err, name)
		require.True(t, got.Equal(aave), name)

		dirty := append([]byte{}, word...)
		dirty[0] = 1
		_, err = decode(dirty)
		require.ErrorContains(t, err, "safetymodule: "+name+": ", name)
	}

	yes, err := DecodeInPostSlashingPeriod(append(make([]byte, 31), 1))
	require.NoError(t, err)
	require.True(t, yes)
	no, err := DecodeInPostSlashingPeriod(make([]byte, 32))
	require.NoError(t, err)
	require.False(t, no)
	_, err = DecodeInPostSlashingPeriod(append(make([]byte, 31), 2))
	require.ErrorContains(t, err, "safetymodule: decodeInPostSlashingPeriod: ")
}

func TestSafetyModuleTupleDecoders(t *testing.T) {
	cooldownData, err := abi.Pack(abi.NewTypes(abi.Uint40, abi.Uint216), big.NewInt(1798870000), new(big.Int).SetUint64(11062248111022012546))
	require.NoError(t, err)
	cooldown, err := DecodeStakersCooldowns(cooldownData)
	require.NoError(t, err)
	require.Equal(t, "1798870000", cooldown.Timestamp.String())
	require.Equal(t, "11062248111022012546", cooldown.Amount.String())

	wide := append([]byte{}, cooldownData...)
	wide[26] = 1
	_, err = DecodeStakersCooldowns(wide)
	require.ErrorContains(t, err, "safetymodule: decodeStakersCooldowns: ")
	_, err = DecodeStakersCooldowns(cooldownData[:63])
	require.ErrorContains(t, err, "safetymodule: decodeStakersCooldowns: ")

	index, _ := new(big.Int).SetString("26188194493197561654", 10)
	assetData, err := abi.Pack(abi.NewTypes(abi.Uint128, abi.Uint128, abi.Uint256), big.NewInt(1736111111111111), big.NewInt(1798874363), index)
	require.NoError(t, err)
	asset, err := DecodeAssets(assetData)
	require.NoError(t, err)
	require.Equal(t, *NewAssetData(big.NewInt(1736111111111111), big.NewInt(1798874363), index), *asset)

	wide = append([]byte{}, assetData...)
	wide[15] = 1
	_, err = DecodeAssets(wide)
	require.ErrorContains(t, err, "safetymodule: decodeAssets: ")
	_, err = DecodeAssets(assetData[:95])
	require.ErrorContains(t, err, "safetymodule: decodeAssets: ")
}

func TestDecodeErrorMapsRevertReasons(t *testing.T) {
	for _, tc := range []struct {
		reason string
		want   error
	}{
		{"INVALID_ZERO_AMOUNT", ErrInvalidZeroAmount},
		{"INSUFFICIENT_COOLDOWN", ErrInsufficientCooldown},
		{"UNSTAKE_WINDOW_FINISHED", ErrUnstakeWindowFinished},
		{"INVALID_BALANCE_ON_COOLDOWN", ErrInvalidBalanceOnCooldown},
		{"INVALID_ZERO_MAX_REDEEMABLE", ErrInvalidZeroMaxRedeemable},
		{"SLASHING_ONGOING", ErrSlashingOngoing},
		{"REWARD_TOKEN_IS_NOT_STAKED_TOKEN", ErrRewardTokenIsNotStakedToken},
		{"INVALID_OWNER", ErrInvalidOwner},
		{"INVALID_EXPIRATION", erc2612.ErrExpiredSignature},
		{"INVALID_SIGNATURE", erc2612.ErrInvalidSigner},
		{"SafeCast: value doesn't fit in 104 bits", ErrValueOutOfRange},
		{"SafeCast: value doesn't fit in 184 bits", ErrValueOutOfRange},
		{"SafeCast: value doesn't fit in 216 bits", ErrValueOutOfRange},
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
	} {
		packed, err := abi.Pack(abi.NewTypes(abi.String), tc.reason)
		require.NoError(t, err)
		require.ErrorIs(t, DecodeError(append([]byte{0x08, 0xc3, 0x79, 0xa0}, packed...)), tc.want, tc.reason)
	}
}

func TestDecodeErrorFallsBackToUnknown(t *testing.T) {
	packed, err := abi.Pack(abi.NewTypes(abi.String), "CALLER_NOT_CLAIM_HELPER")
	require.NoError(t, err)
	err = DecodeError(append([]byte{0x08, 0xc3, 0x79, 0xa0}, packed...))
	require.ErrorIs(t, err, ErrUnknown)
	require.EqualError(t, err, "unknown revert: CALLER_NOT_CLAIM_HELPER")

	err = DecodeError([]byte{0xde, 0xad, 0xbe, 0xef})
	require.ErrorIs(t, err, ErrUnknown)
	require.EqualError(t, err, "unknown revert: 0xdeadbeef")
}

func TestMapRevertError(t *testing.T) {
	packed, err := abi.Pack(abi.NewTypes(abi.String), "INSUFFICIENT_COOLDOWN")
	require.NoError(t, err)
	revert := &rpc.ResponseError{Code: 3, Message: "execution reverted: INSUFFICIENT_COOLDOWN", Data: jsontext.Value(`"` + encoding.Hex.EncodePrefixed(append([]byte{0x08, 0xc3, 0x79, 0xa0}, packed...)) + `"`)}
	mapped := MapRevertError(fmt.Errorf("bind: call: %w", revert))
	require.ErrorIs(t, mapped, ErrInsufficientCooldown)
	require.ErrorIs(t, mapped, revert)

	dial := errors.New("dial tcp: connection refused")
	require.Equal(t, dial, MapRevertError(dial))
	require.NoError(t, MapRevertError(nil))
	noData := &rpc.ResponseError{Code: -32000, Message: "header not found"}
	require.Equal(t, error(noData), MapRevertError(noData))
	var nilRPC *rpc.ResponseError
	require.NoError(t, MapRevertError(nilRPC))
}
