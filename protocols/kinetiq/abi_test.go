package kinetiq

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestSelectorsMatchCast(t *testing.T) {
	for _, tc := range []struct {
		name string
		data []byte
		want string
	}{
		{"minStakeAmount", EncodeMinStakeAmount(), "0xf1887684"},
		{"maxStakeAmount", EncodeMaxStakeAmount(), "0x5d80ca32"},
		{"minWithdrawalAmount", EncodeMinWithdrawalAmount(), "0x8312f149"},
		{"stakingLimit", EncodeStakingLimit(), "0x55ba2f4f"},
		{"withdrawalDelay", EncodeWithdrawalDelay(), "0xa7ab6961"},
		{"quickWithdrawalDelay", EncodeQuickWithdrawalDelay(), "0x941834e2"},
		{"unstakeFeeRate", EncodeUnstakeFeeRate(), "0x6ae28833"},
		{"totalStaked", EncodeTotalStaked(), "0x817b1cd2"},
		{"totalClaimed", EncodeTotalClaimed(), "0xd54ad2a1"},
		{"totalQueuedWithdrawals", EncodeTotalQueuedWithdrawals(), "0x481bf0b8"},
		{"hypeBuffer", EncodeHYPEBuffer(), "0xf732cf02"},
		{"targetBuffer", EncodeTargetBuffer(), "0xc4039f15"},
		{"stakingPaused", EncodeStakingPaused(), "0xbbb781cc"},
		{"withdrawalPaused", EncodeWithdrawalPaused(), "0xb5db7d41"},
		{"whitelistEnabled", EncodeWhitelistEnabled(), "0x51fb012d"},
		{"instantUnstakePool", EncodeInstantUnstakePool(), "0x866ca1c5"},
		{"stakingAccountant", EncodeStakingAccountant(), "0x80bde897"},
		{"tokenAddress", EncodeToken(), "0x9d76ea58"},
		{"stake", EncodeStake(), "0x3a4b66f1"},
		{"accountant totalStaked", EncodeAccountantTotalStaked(), "0x817b1cd2"},
		{"accountant totalClaimed", EncodeAccountantTotalClaimed(), "0xd54ad2a1"},
		{"totalRewards", EncodeTotalRewards(), "0x0e15561a"},
		{"totalSlashing", EncodeTotalSlashing(), "0xf30720d6"},
		{"instantUnstakeFeeRate", EncodeInstantUnstakeFeeRate(), "0x442f1871"},
		{"feeDistributionBurnBps", EncodeFeeDistributionBurnBps(), "0xb51d434d"},
		{"instantUnstakeBuffer", EncodeInstantUnstakeBuffer(), "0x3620f2c2"},
	} {
		require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(tc.data), tc.name)
	}
}

func TestEncodersMatchCast(t *testing.T) {
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	validator := types.MustNewAddressFromHex("0x4b797A93DfC3D18Cf98B7322a2b142FA8007508f")
	five := big.NewInt(5_000_000_000_000_000_000)

	for _, tc := range []struct {
		name   string
		encode func() ([]byte, error)
		want   string
	}{
		{"previewInstantUnstake", func() ([]byte, error) { return EncodePreviewInstantUnstake(five) }, "0xc12d8f680000000000000000000000000000000000000000000000004563918244f40000"},
		{"HYPEToKHYPE", func() ([]byte, error) { return EncodeHYPEToKHYPE(five) }, "0xbb7878440000000000000000000000000000000000000000000000004563918244f40000"},
		{"kHYPEToHYPE", func() ([]byte, error) { return EncodeKHYPEToHYPE(big.NewInt(7)) }, "0x759bc2fc0000000000000000000000000000000000000000000000000000000000000007"},
		{"isWhitelisted", func() ([]byte, error) { return EncodeIsWhitelisted(user) }, "0x3af32abf000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d52"},
		{"nextWithdrawalId", func() ([]byte, error) { return EncodeNextWithdrawalID(user) }, "0xe3dba480000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d52"},
		{"withdrawalRequests", func() ([]byte, error) { return EncodeWithdrawalRequest(user, big.NewInt(2)) }, "0x4e5a2328000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d520000000000000000000000000000000000000000000000000000000000000002"},
		{"stake(address)", func() ([]byte, error) { return EncodeStakeToValidator(validator) }, "0x264762040000000000000000000000004b797a93dfc3d18cf98b7322a2b142fa8007508f"},
		{"queueWithdrawal", func() ([]byte, error) { return EncodeQueueWithdrawal(big.NewInt(7)) }, "0x6b174f350000000000000000000000000000000000000000000000000000000000000007"},
		{"confirmWithdrawal", func() ([]byte, error) { return EncodeConfirmWithdrawal(big.NewInt(3)) }, "0xf3b386900000000000000000000000000000000000000000000000000000000000000003"},
		{"batchConfirmWithdrawals", func() ([]byte, error) { return EncodeBatchConfirmWithdrawals([]*big.Int{big.NewInt(1), big.NewInt(2)}) }, "0x0e6d45ce0000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000010000000000000000000000000000000000000000000000000000000000000002"},
		{"instantUnstake", func() ([]byte, error) { return EncodeInstantUnstake(big.NewInt(7), big.NewInt(6)) }, "0xbd0461aa00000000000000000000000000000000000000000000000000000000000000070000000000000000000000000000000000000000000000000000000000000006"},
	} {
		data, err := tc.encode()
		require.NoError(t, err, tc.name)
		require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(data), tc.name)
	}
}

func TestDecodersReadReturnData(t *testing.T) {
	word, err := abi.Pack(abi.NewTypes(abi.Uint256), big.NewInt(604_800))
	require.NoError(t, err)
	flag, err := abi.Pack(abi.NewTypes(abi.Bool), true)
	require.NoError(t, err)
	pool := types.MustNewAddressFromHex("0x665b67793594fc5C251a3C95cbEb4B6245Cd2123")
	addr, err := abi.Pack(abi.NewTypes(abi.Address), pool)
	require.NoError(t, err)
	request, err := abi.Pack(abi.NewTypes(abi.Tuple(abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256)), []any{big.NewInt(5), big.NewInt(4), big.NewInt(1), big.NewInt(2), big.NewInt(1_767_000_000)})
	require.NoError(t, err)
	preview, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint256, abi.Uint256, abi.Bool), big.NewInt(9), big.NewInt(3), big.NewInt(10), true)
	require.NoError(t, err)

	delay, err := DecodeWithdrawalDelay(word)
	require.NoError(t, err)
	require.Equal(t, "604800", delay.String())
	paused, err := DecodeStakingPaused(flag)
	require.NoError(t, err)
	require.True(t, paused)
	got, err := DecodeInstantUnstakePool(addr)
	require.NoError(t, err)
	require.True(t, got.Equal(pool))
	withdrawal, err := DecodeWithdrawalRequest(request)
	require.NoError(t, err)
	require.Equal(t, NewWithdrawalRequest(big.NewInt(5), big.NewInt(4), big.NewInt(1), big.NewInt(2), big.NewInt(1_767_000_000)), withdrawal)
	quote, err := DecodePreviewInstantUnstake(preview)
	require.NoError(t, err)
	require.Equal(t, NewInstantUnstakePreview(big.NewInt(9), big.NewInt(3), big.NewInt(10), true), quote)

	_, err = DecodeWithdrawalRequest(word)
	require.ErrorContains(t, err, "kinetiq: decodeWithdrawalRequest: ")
	_, err = DecodePreviewInstantUnstake([]byte{0x01})
	require.ErrorContains(t, err, "kinetiq: decodePreviewInstantUnstake: ")
	_, err = DecodeStakingPaused(word)
	require.ErrorContains(t, err, "kinetiq: decodeStakingPaused: ")
}

func TestDecodeErrorMapsCustomErrors(t *testing.T) {
	selector, err := abi.Pack(abi.NewTypes(abi.Bytes4), []byte{0xde, 0xad, 0xbe, 0xef})
	require.NoError(t, err)
	reason, err := abi.Pack(abi.NewTypes(abi.String), "boom")
	require.NoError(t, err)

	for _, tc := range []struct {
		name string
		data []byte
		want error
	}{
		{"ContractPaused", []byte{0xab, 0x35, 0x69, 0x6f}, ErrContractPaused},
		{"BelowMinimum", []byte{0x86, 0x0b, 0x82, 0xa9}, ErrBelowMinimum},
		{"InvalidWithdrawal", []byte{0xc9, 0x45, 0x24, 0x2d}, ErrInvalidWithdrawal},
		{"OutputBelowMinimum", []byte{0xe8, 0x3c, 0x3e, 0xf3}, ErrOutputBelowMinimum},
		{"SelectorNotFound", append([]byte{0x27, 0x60, 0x30, 0xb5}, selector...), ErrSelectorNotFound},
		{"Error(string)", append([]byte{0x08, 0xc3, 0x79, 0xa0}, reason...), ErrUnknown},
		{"short", []byte{0x01}, ErrUnknown},
	} {
		require.ErrorIs(t, DecodeError(tc.data), tc.want, tc.name)
	}
	require.ErrorContains(t, DecodeError(append([]byte{0x08, 0xc3, 0x79, 0xa0}, reason...)), `"boom"`)
}
