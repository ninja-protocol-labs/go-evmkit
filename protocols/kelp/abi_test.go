package kelp

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestSelectorsMatchCast(t *testing.T) {
	for _, tc := range []struct {
		name string
		data []byte
		want string
	}{
		{"minAmountToDeposit", EncodeMinAmountToDeposit(), "0x778fbe60"},
		{"getETHDistributionData", EncodeETHDistributionData(), "0xfe6e13e6"},
		{"paused", EncodePaused(), "0x5c975abb"},
		{"withdrawalDelayBlocks", EncodeWithdrawalDelayBlocks(), "0x50f73e7c"},
		{"instantWithdrawalFee", EncodeInstantWithdrawalFee(), "0x6b34128c"},
		{"rsETHPrice", EncodeRSETHPrice(), "0xb4b46434"},
		{"highestRsethPrice", EncodeHighestRSETHPrice(), "0x5069d196"},
		{"pricePercentageLimit", EncodePricePercentageLimit(), "0xb06dded4"},
		{"rsETH", EncodeRSETH(), "0x00b83bce"},
		{"getSupportedAssetList", EncodeSupportedAssetList(), "0x770672a6"},
		{"protocolFeeInBPS", EncodeProtocolFeeInBPS(), "0x286893e7"},
		{"maxMintAmountPerDay", EncodeMaxMintAmountPerDay(), "0x8068f91a"},
		{"remainingDailyMintLimit", EncodeRemainingDailyMintLimit(), "0xdc5b954f"},
	} {
		require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(tc.data), tc.name)
	}
}

func TestEncodersMatchCast(t *testing.T) {
	eth := types.MustNewAddressFromHex("0xEeeeeEeeeEeEeeEeEeEeeEEEeeeeEeeeeeeeEEeE")
	steth := types.MustNewAddressFromHex("0xae7ab96520DE3A18E5e111B5EaAb095312D7fE84")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")

	for _, tc := range []struct {
		name   string
		encode func() ([]byte, error)
		want   string
	}{
		{"getRsETHAmountToMint", func() ([]byte, error) { return EncodeRSETHAmountToMint(eth, big.NewInt(1_500_000_000_000_000)) }, "0xba5bb442000000000000000000000000eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee0000000000000000000000000000000000000000000000000005543df729c000"},
		{"getAssetCurrentLimit", func() ([]byte, error) { return EncodeAssetCurrentLimit(steth) }, "0x884c1056000000000000000000000000ae7ab96520de3a18e5e111b5eaab095312d7fe84"},
		{"getTotalAssetDeposits", func() ([]byte, error) { return EncodeTotalAssetDeposits(eth) }, "0x52c4889f000000000000000000000000eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee"},
		{"getAssetDistributionData", func() ([]byte, error) { return EncodeAssetDistributionData(steth) }, "0xb2628fdf000000000000000000000000ae7ab96520de3a18e5e111b5eaab095312d7fe84"},
		{"minRsEthAmountToWithdraw", func() ([]byte, error) { return EncodeMinRSETHAmountToWithdraw(eth) }, "0xfe63f41b000000000000000000000000eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee"},
		{"nextUnusedNonce", func() ([]byte, error) { return EncodeNextUnusedNonce(eth) }, "0xc1af971a000000000000000000000000eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee"},
		{"nextLockedNonce", func() ([]byte, error) { return EncodeNextLockedNonce(eth) }, "0xfac48eea000000000000000000000000eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee"},
		{"getExpectedAssetAmount", func() ([]byte, error) { return EncodeExpectedAssetAmount(eth, big.NewInt(7)) }, "0x6359b872000000000000000000000000eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee0000000000000000000000000000000000000000000000000000000000000007"},
		{"userAssociatedNonces", func() ([]byte, error) { return EncodeUserAssociatedNonces(eth, user) }, "0x7cef12ae000000000000000000000000eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d52"},
		{"getUserWithdrawalRequest", func() ([]byte, error) { return EncodeUserWithdrawal(eth, user, big.NewInt(1)) }, "0x47204df1000000000000000000000000eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d520000000000000000000000000000000000000000000000000000000000000001"},
		{"withdrawalRequests", func() ([]byte, error) { return EncodeWithdrawal(types.NewHashFromBig(big.NewInt(5))) }, "0x124b82a50000000000000000000000000000000000000000000000000000000000000005"},
		{"getAssetPrice", func() ([]byte, error) { return EncodeAssetPrice(steth) }, "0xb3596f07000000000000000000000000ae7ab96520de3a18e5e111b5eaab095312d7fe84"},
		{"getContract", func() ([]byte, error) { return EncodeContract(core.Keccak256([]byte("LRT_ORACLE"))) }, "0xe16c7d980900d19e2faab4e79535bcc1cfdb63996d43c8e38d9a260cf2b01e820b5f84d4"},
		{"transfersBlockedUntil", func() ([]byte, error) { return EncodeTransfersBlockedUntil(user) }, "0x2ca91f8d000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d52"},
		{"depositETH", func() ([]byte, error) { return EncodeDepositETH(big.NewInt(7), "ninja") }, "0x72c51c0b0000000000000000000000000000000000000000000000000000000000000007000000000000000000000000000000000000000000000000000000000000004000000000000000000000000000000000000000000000000000000000000000056e696e6a61000000000000000000000000000000000000000000000000000000"},
		{"depositAsset", func() ([]byte, error) { return EncodeDepositAsset(steth, big.NewInt(9), big.NewInt(8), "") }, "0xc3ae1766000000000000000000000000ae7ab96520de3a18e5e111b5eaab095312d7fe840000000000000000000000000000000000000000000000000000000000000009000000000000000000000000000000000000000000000000000000000000000800000000000000000000000000000000000000000000000000000000000000800000000000000000000000000000000000000000000000000000000000000000"},
		{"initiateWithdrawal", func() ([]byte, error) { return EncodeInitiateWithdrawal(eth, big.NewInt(7), "ninja") }, "0xc5a67b01000000000000000000000000eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee0000000000000000000000000000000000000000000000000000000000000007000000000000000000000000000000000000000000000000000000000000006000000000000000000000000000000000000000000000000000000000000000056e696e6a61000000000000000000000000000000000000000000000000000000"},
		{"completeWithdrawal", func() ([]byte, error) { return EncodeCompleteWithdrawal(eth, "ninja") }, "0xd3a86833000000000000000000000000eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee000000000000000000000000000000000000000000000000000000000000004000000000000000000000000000000000000000000000000000000000000000056e696e6a61000000000000000000000000000000000000000000000000000000"},
		{"instantWithdrawal", func() ([]byte, error) { return EncodeInstantWithdrawal(steth, big.NewInt(7), "") }, "0x2a25f7a9000000000000000000000000ae7ab96520de3a18e5e111b5eaab095312d7fe84000000000000000000000000000000000000000000000000000000000000000700000000000000000000000000000000000000000000000000000000000000600000000000000000000000000000000000000000000000000000000000000000"},
	} {
		data, err := tc.encode()
		require.NoError(t, err, tc.name)
		require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(data), tc.name)
	}

	_, err := EncodeWithdrawal(nil)
	require.EqualError(t, err, "kelp: encodeWithdrawal: requestID is nil")
}

func TestRequestIDMatchesChain(t *testing.T) {
	eth := types.MustNewAddressFromHex("0xEeeeeEeeeEeEeeEeEeEeeEEEeeeeEeeeeeeeEEeE")

	id, err := RequestID(eth, big.NewInt(7240))
	require.NoError(t, err)
	require.Equal(t, "0xeb13347ff78811454f65a5cd9818331bfa8a04bcb2402747eb170962f1f87cef", id.String())
	_, err = RequestID(nil, big.NewInt(1))
	require.EqualError(t, err, "kelp: requestID: asset is nil")
	_, err = RequestID(eth, big.NewInt(-1))
	require.EqualError(t, err, "kelp: requestID: nonce is nil or out of uint256 range")
}

func TestDecodersReadReturnData(t *testing.T) {
	six, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256), big.NewInt(1), big.NewInt(2), big.NewInt(3), big.NewInt(4), big.NewInt(5), big.NewInt(6))
	require.NoError(t, err)
	pair, err := abi.Pack(abi.NewTypes(abi.Uint128, abi.Uint128), big.NewInt(3), big.NewInt(5))
	require.NoError(t, err)
	four, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256), big.NewInt(9), big.NewInt(10), big.NewInt(26_765_681), big.NewInt(7240))
	require.NoError(t, err)
	three, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint256, abi.Uint256), big.NewInt(9), big.NewInt(10), big.NewInt(26_765_681))
	require.NoError(t, err)
	steth := types.MustNewAddressFromHex("0xae7ab96520DE3A18E5e111B5EaAb095312D7fE84")
	eth := types.MustNewAddressFromHex("0xEeeeeEeeeEeEeeEeEeEeeEEEeeeeEeeeeeeeEEeE")
	list, err := abi.Pack(abi.NewTypes(abi.Slice(abi.Address)), []any{steth, eth})
	require.NoError(t, err)

	spread, err := DecodeAssetDistributionData(six)
	require.NoError(t, err)
	require.Equal(t, NewDistributionData(big.NewInt(1), big.NewInt(2), big.NewInt(3), big.NewInt(4), big.NewInt(5), big.NewInt(6)), spread)
	nonces, err := DecodeUserAssociatedNonces(pair)
	require.NoError(t, err)
	require.Equal(t, NewNonceRange(big.NewInt(3), big.NewInt(5)), nonces)
	user, err := DecodeUserWithdrawal(four)
	require.NoError(t, err)
	require.Equal(t, NewUserWithdrawal(big.NewInt(9), big.NewInt(10), big.NewInt(26_765_681), big.NewInt(7240)), user)
	stored, err := DecodeWithdrawal(three)
	require.NoError(t, err)
	require.Equal(t, NewWithdrawal(big.NewInt(9), big.NewInt(10), big.NewInt(26_765_681)), stored)
	assets, err := DecodeSupportedAssetList(list)
	require.NoError(t, err)
	require.Equal(t, []types.Address{*steth, *eth}, assets)

	_, err = DecodeUserWithdrawal(three)
	require.ErrorContains(t, err, "kelp: decodeUserWithdrawal: ")
	_, err = DecodeSupportedAssetList([]byte{0x01})
	require.ErrorContains(t, err, "kelp: decodeSupportedAssetList: ")
}

func TestDecodeErrorMapsReverts(t *testing.T) {
	two, err := abi.Pack(abi.NewTypes(abi.Address, abi.Address), types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52"), types.MustNewAddressFromHex("0xEeeeeEeeeEeEeeEeEeEeeEEEeeeeEeeeeeeeEEeE"))
	require.NoError(t, err)
	allowance, err := abi.Pack(abi.NewTypes(abi.String), "ERC20: insufficient allowance")
	require.NoError(t, err)
	paused, err := abi.Pack(abi.NewTypes(abi.String), "Pausable: paused")
	require.NoError(t, err)
	other, err := abi.Pack(abi.NewTypes(abi.String), "boom")
	require.NoError(t, err)

	for _, tc := range []struct {
		name string
		data []byte
		want error
	}{
		{"InvalidAmountToDeposit", []byte{0x91, 0xc6, 0xba, 0x02}, ErrInvalidAmountToDeposit},
		{"WithdrawalLocked", []byte{0x32, 0x11, 0x16, 0xdc}, ErrWithdrawalLocked},
		{"NoWithdrawalRequests", append([]byte{0x08, 0xdd, 0x21, 0x88}, two...), ErrNoWithdrawalRequests},
		{"allowance string", append([]byte{0x08, 0xc3, 0x79, 0xa0}, allowance...), erc20.ErrInsufficientAllowance},
		{"paused string", append([]byte{0x08, 0xc3, 0x79, 0xa0}, paused...), ErrPaused},
		{"other string", append([]byte{0x08, 0xc3, 0x79, 0xa0}, other...), ErrUnknown},
		{"short", []byte{0x01}, ErrUnknown},
	} {
		require.ErrorIs(t, DecodeError(tc.data), tc.want, tc.name)
	}
	require.ErrorContains(t, DecodeError(append([]byte{0x08, 0xc3, 0x79, 0xa0}, other...)), "boom")
}
