package v3

import (
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestPoolFunctionSelectors(t *testing.T) {
	for _, tc := range []struct {
		name string
		fn   *abi.Function
		want string
	}{
		{"supplyFn", supplyFn, "0x617ba037"},
		{"withdrawFn", withdrawFn, "0x69328dec"},
		{"borrowFn", borrowFn, "0xa415bcad"},
		{"repayFn", repayFn, "0x573ade81"},
		{"supplyWithPermitFn", supplyWithPermitFn, "0x02c205f0"},
		{"repayWithPermitFn", repayWithPermitFn, "0xee3e210b"},
		{"repayWithATokensFn", repayWithATokensFn, "0x2dad97d4"},
		{"setUserUseReserveAsCollateralFn", setUserUseReserveAsCollateralFn, "0x5a3b74b9"},
		{"getUserAccountDataFn", getUserAccountDataFn, "0xbf92857c"},
		{"getReserveDataFn", getReserveDataFn, "0x35ea6a75"},
		{"getReservesListFn", getReservesListFn, "0xd1946dbc"},
		{"getReserveAddressByIDFn", getReserveAddressByIDFn, "0x52751797"},
		{"addressesProviderFn", addressesProviderFn, "0x0542975c"},
		{"getEModeCategoryDataFn", getEModeCategoryDataFn, "0x6c6f6ae1"},
		{"getEModeCategoryCollateralConfigFn", getEModeCategoryCollateralConfigFn, "0xb286f467"},
		{"getEModeCategoryLabelFn", getEModeCategoryLabelFn, "0x2083e183"},
		{"getEModeCategoryCollateralBitmapFn", getEModeCategoryCollateralBitmapFn, "0xb0771dba"},
		{"getEModeCategoryBorrowableBitmapFn", getEModeCategoryBorrowableBitmapFn, "0x903a2c71"},
		{"getEModeCategoryLtvzeroBitmapFn", getEModeCategoryLtvzeroBitmapFn, "0xfd89dee5"},
		{"getIsEModeCategoryIsolatedFn", getIsEModeCategoryIsolatedFn, "0x05f68acb"},
		{"setUserEModeFn", setUserEModeFn, "0x28530a47"},
		{"setUserEModeOnBehalfOfFn", setUserEModeOnBehalfOfFn, "0x4ba06814"},
		{"setUserUseReserveAsCollateralOnBehalfOfFn", setUserUseReserveAsCollateralOnBehalfOfFn, "0x972b35fa"},
		{"approvePositionManagerFn", approvePositionManagerFn, "0xb8caa7c5"},
		{"renouncePositionManagerRoleFn", renouncePositionManagerRoleFn, "0xfea149a6"},
		{"isApprovedPositionManagerFn", isApprovedPositionManagerFn, "0xf9c2bd87"},
	} {
		sel := tc.fn.Selector()
		require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(sel[:]), tc.name)
	}
}

func TestPoolEventTopics(t *testing.T) {
	for _, tc := range []struct {
		name  string
		event *abi.Event
		want  string
		count int
	}{
		{"supplyEvent", supplyEvent, "0x2b627736bca15cd5381dcf80b0bf11fd197d01a037c52b927a881a10fb73ba61", 4},
		{"withdrawEvent", withdrawEvent, "0x3115d1449a7b732c986cba18244e897a450f61e1bb8d589cd2e69e6c8924f9f7", 4},
		{"borrowEvent", borrowEvent, "0xb3d084820fb1a9decffb176436bd02558d15fac9b0ddfed8c465bc7359d7dce0", 4},
		{"repayEvent", repayEvent, "0xa534c8dbe71f871f9f3530e97a74601fea17b426cae02e1c5aee42c96c784051", 4},
		{"liquidationCallEvent", liquidationCallEvent, "0xe413a321e8681d831f4dbccbca790d2952b56f977908e45be37335533e005286", 4},
		{"reserveUsedAsCollateralEnabledEvent", reserveUsedAsCollateralEnabledEvent, "0x00058a56ea94653cdf4f152d227ace22d4c00ad99e2a43f58cb7d9e3feb295f2", 3},
		{"reserveUsedAsCollateralDisabledEvent", reserveUsedAsCollateralDisabledEvent, "0x44c58d81365b66dd4b1a7f36c25aa97b8c71c361ee4937adc1a00000227db5dd", 3},
		{"userEModeSetEvent", userEModeSetEvent, "0xd728da875fc88944cbf17638bcbe4af0eedaef63becd1d1c57cc097eb4608d84", 2},
		{"positionManagerApprovedEvent", positionManagerApprovedEvent, "0x540e692f36c2fa13e7583c4deeffd91ce6bc04f91e7d84f295d9d858372875fc", 3},
		{"positionManagerRevokedEvent", positionManagerRevokedEvent, "0x08c92c3870d10c79e9673fecea8f4ff261f8e6b661067d9ca63fd777882bff15", 3},
	} {
		topic, ok := tc.event.Topic0()
		require.True(t, ok, tc.name)
		require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(topic[:]), tc.name)
		require.Equal(t, tc.count, tc.event.TopicCount(), tc.name)
	}
}

func TestPoolErrorSelectorsAreUnique(t *testing.T) {
	seen := map[abi.Selector]string{}
	for _, e := range []*abi.Error{
		errCallerNotPoolAdmin,
		errCallerNotPoolOrEmergencyAdmin,
		errCallerNotRiskOrPoolAdmin,
		errCallerNotAssetListingOrPoolAdmin,
		errAddressesProviderNotRegistered,
		errInvalidAddressesProviderId,
		errNotContract,
		errCallerNotPoolConfigurator,
		errCallerNotAToken,
		errInvalidAddressesProvider,
		errInvalidFlashloanExecutorReturn,
		errReserveAlreadyAdded,
		errNoMoreReservesAllowed,
		errEModeCategoryReserved,
		errReserveLiquidityNotZero,
		errFlashloanPremiumInvalid,
		errInvalidReserveParams,
		errInvalidEmodeCategoryParams,
		errCallerMustBePool,
		errInvalidMintAmount,
		errInvalidBurnAmount,
		errInvalidAmount,
		errReserveInactive,
		errReserveFrozen,
		errReservePaused,
		errBorrowingNotEnabled,
		errNotEnoughAvailableUserBalance,
		errInvalidInterestRateModeSelected,
		errHealthFactorLowerThanLiquidationThreshold,
		errCollateralCannotCoverNewBorrow,
		errNoDebtOfSelectedType,
		errNoExplicitAmountToRepayOnBehalf,
		errUnderlyingBalanceZero,
		errHealthFactorNotBelowThreshold,
		errCollateralCannotBeLiquidated,
		errSpecifiedCurrencyNotBorrowedByUser,
		errInconsistentFlashloanParams,
		errBorrowCapExceeded,
		errSupplyCapExceeded,
		errLtvValidationFailed,
		errInconsistentEModeCategory,
		errReserveAlreadyInitialized,
		errUserHasAssetWithZeroLtv,
		errInvalidLtv,
		errInvalidLiquidationThreshold,
		errInvalidLiquidationBonus,
		errInvalidDecimals,
		errInvalidReserveFactor,
		errInvalidBorrowCap,
		errInvalidSupplyCap,
		errInvalidLiquidationProtocolFee,
		errInvalidReserveIndex,
		errAclAdminCannotBeZero,
		errInconsistentParamsLength,
		errZeroAddressNotValid,
		errInvalidExpiration,
		errInvalidSignature,
		errOperationNotSupported,
		errAssetNotListed,
		errInvalidOptimalUsageRatio,
		errUnderlyingCannotBeRescued,
		errAddressesProviderAlreadyAdded,
		errPoolAddressesDoNotMatch,
		errReserveDebtNotZero,
		errFlashloanDisabled,
		errInvalidMaxRate,
		errWithdrawToAToken,
		errSupplyToAToken,
		errSlope2MustBeGteSlope1,
		errCallerNotRiskOrPoolOrEmergencyAdmin,
		errLiquidationGraceSentinelCheckFailed,
		errInvalidGracePeriod,
		errInvalidFreezeState,
		errInvalidLtvzeroState,
		errNotBorrowableInEMode,
		errCallerNotUmbrella,
		errReserveNotInDeficit,
		errMustNotLeaveDust,
		errUserCannotHaveDebt,
		errSelfLiquidation,
		errCallerNotPositionManager,
		errInvalidCollateralInEmode,
		errInvalidDebtInEmode,
		errMustBeEmodeCollateral,
		errDebtCeilingExceeded,
		errUnderlyingClaimableRightsNotZero,
		errVariableDebtSupplyNotZero,
		errPriceOracleSentinelCheckFailed,
		errAssetNotBorrowableInIsolation,
		errUserInIsolationModeOrLtvZero,
		errInvalidDebtCeiling,
		errDebtCeilingNotZero,
		errSiloedBorrowingViolation,
		errCollateralBalanceIsZero,
		errInsufficientBorrowAllowance,
	} {
		sel := e.Selector()
		prev, dup := seen[sel]
		require.False(t, dup, "%s collides with %s", e.Name(), prev)
		seen[sel] = e.Name()
	}
	require.Len(t, seen, 95)
}

func TestEncodePoolWrites(t *testing.T) {
	weth := types.MustNewAddressFromHex("0x4200000000000000000000000000000000000006")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")

	supply, err := EncodeSupply(weth, big.NewInt(1_000_000_000_000_000_000), user, 7)
	require.NoError(t, err)
	require.Equal(t, "0x617ba03700000000000000000000000042000000000000000000000000000000000000060000000000000000000000000000000000000000000000000de0b6b3a7640000000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d520000000000000000000000000000000000000000000000000000000000000007", encoding.Hex.EncodePrefixed(supply))

	withdraw, err := EncodeWithdraw(weth, MaxAmount(), user)
	require.NoError(t, err)
	require.Equal(t, "0x69328dec0000000000000000000000004200000000000000000000000000000000000006ffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d52", encoding.Hex.EncodePrefixed(withdraw))

	borrow, err := EncodeBorrow(weth, big.NewInt(5), InterestRateModeVariable, 7, user)
	require.NoError(t, err)
	require.Equal(t, "0xa415bcad0000000000000000000000004200000000000000000000000000000000000006000000000000000000000000000000000000000000000000000000000000000500000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000007000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d52", encoding.Hex.EncodePrefixed(borrow))

	repay, err := EncodeRepay(weth, MaxAmount(), InterestRateModeVariable, user)
	require.NoError(t, err)
	require.Equal(t, "0x573ade810000000000000000000000004200000000000000000000000000000000000006ffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d52", encoding.Hex.EncodePrefixed(repay))

	collateral, err := EncodeSetUserUseReserveAsCollateral(weth, true)
	require.NoError(t, err)
	require.Equal(t, "0x5a3b74b900000000000000000000000042000000000000000000000000000000000000060000000000000000000000000000000000000000000000000000000000000001", encoding.Hex.EncodePrefixed(collateral))
}

func TestEncodePoolWritesRejectOutOfRange(t *testing.T) {
	weth := types.MustNewAddressFromHex("0x4200000000000000000000000000000000000006")
	tooBig := new(big.Int).Lsh(big.NewInt(1), 256)

	_, err := EncodeSupply(weth, tooBig, weth, 0)
	require.ErrorIs(t, err, abi.ErrIntegerOutOfRange)
	require.ErrorContains(t, err, "aavev3: encodeSupply: ")
	_, err = EncodeWithdraw(weth, big.NewInt(-1), weth)
	require.ErrorIs(t, err, abi.ErrIntegerOutOfRange)
	require.ErrorContains(t, err, "aavev3: encodeWithdraw: ")
	_, err = EncodeBorrow(weth, tooBig, InterestRateModeVariable, 0, weth)
	require.ErrorIs(t, err, abi.ErrIntegerOutOfRange)
	require.ErrorContains(t, err, "aavev3: encodeBorrow: ")
	_, err = EncodeRepay(weth, big.NewInt(-1), InterestRateModeVariable, weth)
	require.ErrorIs(t, err, abi.ErrIntegerOutOfRange)
	require.ErrorContains(t, err, "aavev3: encodeRepay: ")
}

func TestEncodePoolPermitAndATokenRepays(t *testing.T) {
	weth := types.MustNewAddressFromHex("0x4200000000000000000000000000000000000006")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	sig28, err := types.NewSignatureFromHex("0x1111111111111111111111111111111111111111111111111111111111111111222222222222222222222222222222222222222222222222222222222222222201")
	require.NoError(t, err)
	sig27, err := types.NewSignatureFromHex("0x111111111111111111111111111111111111111111111111111111111111111122222222222222222222222222222222222222222222222222222222222222221b")
	require.NoError(t, err)

	supply, err := EncodeSupplyWithPermit(weth, big.NewInt(1_000_000_000_000_000_000), user, 7, big.NewInt(1_767_225_600), sig28)
	require.NoError(t, err)
	require.Equal(t, "0x02c205f000000000000000000000000042000000000000000000000000000000000000060000000000000000000000000000000000000000000000000de0b6b3a7640000000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d520000000000000000000000000000000000000000000000000000000000000007000000000000000000000000000000000000000000000000000000006955b900000000000000000000000000000000000000000000000000000000000000001c11111111111111111111111111111111111111111111111111111111111111112222222222222222222222222222222222222222222222222222222222222222", encoding.Hex.EncodePrefixed(supply))

	repay, err := EncodeRepayWithPermit(weth, MaxAmount(), InterestRateModeVariable, user, big.NewInt(1_767_225_600), sig27)
	require.NoError(t, err)
	require.Equal(t, "0xee3e210b0000000000000000000000004200000000000000000000000000000000000006ffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d52000000000000000000000000000000000000000000000000000000006955b900000000000000000000000000000000000000000000000000000000000000001b11111111111111111111111111111111111111111111111111111111111111112222222222222222222222222222222222222222222222222222222222222222", encoding.Hex.EncodePrefixed(repay))

	aTokens, err := EncodeRepayWithATokens(weth, MaxAmount(), InterestRateModeVariable)
	require.NoError(t, err)
	require.Equal(t, "0x2dad97d40000000000000000000000004200000000000000000000000000000000000006ffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff0000000000000000000000000000000000000000000000000000000000000002", encoding.Hex.EncodePrefixed(aTokens))

	tooBig := new(big.Int).Lsh(big.NewInt(1), 256)
	_, err = EncodeSupplyWithPermit(weth, big.NewInt(1), user, 0, tooBig, sig27)
	require.ErrorIs(t, err, abi.ErrIntegerOutOfRange)
	require.ErrorContains(t, err, "aavev3: encodeSupplyWithPermit: ")
	_, err = EncodeRepayWithPermit(weth, big.NewInt(-1), InterestRateModeVariable, user, big.NewInt(1), sig27)
	require.ErrorIs(t, err, abi.ErrIntegerOutOfRange)
	require.ErrorContains(t, err, "aavev3: encodeRepayWithPermit: ")
	_, err = EncodeRepayWithATokens(weth, tooBig, InterestRateModeVariable)
	require.ErrorIs(t, err, abi.ErrIntegerOutOfRange)
	require.ErrorContains(t, err, "aavev3: encodeRepayWithATokens: ")

	_, err = EncodeSupplyWithPermit(weth, big.NewInt(1), user, 0, big.NewInt(1), nil)
	require.EqualError(t, err, "aavev3: encodeSupplyWithPermit: signature is nil or empty")
	_, err = EncodeRepayWithPermit(weth, big.NewInt(1), InterestRateModeVariable, user, big.NewInt(1), new(types.Signature))
	require.EqualError(t, err, "aavev3: encodeRepayWithPermit: signature is nil or empty")

	data, err := encoding.Hex.Decode("0x00000000000000000000000000000000000000000000000000000000000003e7")
	require.NoError(t, err)
	repaid, err := DecodeRepayWithPermit(data)
	require.NoError(t, err)
	require.Equal(t, "999", repaid.String())
	repaid, err = DecodeRepayWithATokens(data)
	require.NoError(t, err)
	require.Equal(t, "999", repaid.String())
	_, err = DecodeRepayWithPermit(data[:31])
	require.ErrorContains(t, err, "aavev3: decodeRepayWithPermit: ")
	_, err = DecodeRepayWithATokens(nil)
	require.ErrorContains(t, err, "aavev3: decodeRepayWithATokens: ")
}

func TestEncodePoolReads(t *testing.T) {
	weth := types.MustNewAddressFromHex("0x4200000000000000000000000000000000000006")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")

	account, err := EncodeGetUserAccountData(user)
	require.NoError(t, err)
	require.Equal(t, "0xbf92857c000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d52", encoding.Hex.EncodePrefixed(account))

	reserve, err := EncodeGetReserveData(weth)
	require.NoError(t, err)
	require.Equal(t, "0x35ea6a750000000000000000000000004200000000000000000000000000000000000006", encoding.Hex.EncodePrefixed(reserve))

	require.Equal(t, "0xd1946dbc", encoding.Hex.EncodePrefixed(EncodeGetReservesList()))

	byID, err := EncodeGetReserveAddressByID(3)
	require.NoError(t, err)
	require.Equal(t, "0x527517970000000000000000000000000000000000000000000000000000000000000003", encoding.Hex.EncodePrefixed(byID))
}

func TestEncodePoolEModeAndPositionManagerCalls(t *testing.T) {
	weth := types.MustNewAddressFromHex("0x4200000000000000000000000000000000000006")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	manager := types.MustNewAddressFromHex("0x0A985E1558491B44D2de10c4D212A501FfD6840E")

	data, err := EncodeGetEModeCategoryData(1)
	require.NoError(t, err)
	require.Equal(t, "0x6c6f6ae10000000000000000000000000000000000000000000000000000000000000001", encoding.Hex.EncodePrefixed(data))

	for _, tc := range []struct {
		name   string
		encode func(uint8) ([]byte, error)
		sel    string
	}{
		{"collateralConfig", EncodeGetEModeCategoryCollateralConfig, "0xb286f467"},
		{"label", EncodeGetEModeCategoryLabel, "0x2083e183"},
		{"collateralBitmap", EncodeGetEModeCategoryCollateralBitmap, "0xb0771dba"},
		{"borrowableBitmap", EncodeGetEModeCategoryBorrowableBitmap, "0x903a2c71"},
		{"ltvzeroBitmap", EncodeGetEModeCategoryLtvzeroBitmap, "0xfd89dee5"},
		{"isolated", EncodeGetIsEModeCategoryIsolated, "0x05f68acb"},
	} {
		data, err := tc.encode(200)
		require.NoError(t, err, tc.name)
		require.Equal(t, tc.sel+"00000000000000000000000000000000000000000000000000000000000000c8", encoding.Hex.EncodePrefixed(data), tc.name)
	}

	data, err = EncodeSetUserEMode(255)
	require.NoError(t, err)
	require.Equal(t, "0x28530a4700000000000000000000000000000000000000000000000000000000000000ff", encoding.Hex.EncodePrefixed(data))

	data, err = EncodeSetUserEMode(0)
	require.NoError(t, err)
	require.Equal(t, "0x28530a470000000000000000000000000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(data))

	data, err = EncodeSetUserEModeOnBehalfOf(1, user)
	require.NoError(t, err)
	require.Equal(t, "0x4ba068140000000000000000000000000000000000000000000000000000000000000001000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d52", encoding.Hex.EncodePrefixed(data))

	data, err = EncodeSetUserUseReserveAsCollateralOnBehalfOf(weth, true, user)
	require.NoError(t, err)
	require.Equal(t, "0x972b35fa00000000000000000000000042000000000000000000000000000000000000060000000000000000000000000000000000000000000000000000000000000001000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d52", encoding.Hex.EncodePrefixed(data))

	data, err = EncodeApprovePositionManager(manager, true)
	require.NoError(t, err)
	require.Equal(t, "0xb8caa7c50000000000000000000000000a985e1558491b44d2de10c4d212a501ffd6840e0000000000000000000000000000000000000000000000000000000000000001", encoding.Hex.EncodePrefixed(data))

	data, err = EncodeApprovePositionManager(manager, false)
	require.NoError(t, err)
	require.Equal(t, "0xb8caa7c50000000000000000000000000a985e1558491b44d2de10c4d212a501ffd6840e0000000000000000000000000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(data))

	data, err = EncodeRenouncePositionManagerRole(user)
	require.NoError(t, err)
	require.Equal(t, "0xfea149a6000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d52", encoding.Hex.EncodePrefixed(data))

	data, err = EncodeIsApprovedPositionManager(user, manager)
	require.NoError(t, err)
	require.Equal(t, "0xf9c2bd87000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d520000000000000000000000000a985e1558491b44d2de10c4d212a501ffd6840e", encoding.Hex.EncodePrefixed(data))

	_, err = EncodeSetUserEModeOnBehalfOf(1, nil)
	require.ErrorContains(t, err, "aavev3: encodeSetUserEModeOnBehalfOf: ")
	_, err = EncodeApprovePositionManager(nil, true)
	require.ErrorContains(t, err, "aavev3: encodeApprovePositionManager: ")
}

func TestDecodeEModeCategoryData(t *testing.T) {
	data, err := encoding.Hex.Decode("0x00000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000002454000000000000000000000000000000000000000000000000000000000000251c000000000000000000000000000000000000000000000000000000000000280a000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000a0000000000000000000000000000000000000000000000000000000000000000e45544820636f7272656c61746564000000000000000000000000000000000000")
	require.NoError(t, err)

	got, err := DecodeGetEModeCategoryData(data)
	require.NoError(t, err)
	require.Equal(t, "&{9300 9500 10250 0x0000000000000000000000000000000000000000 ETH correlated}", fmt.Sprint(got))

	_, err = DecodeGetEModeCategoryData(data[:192])
	require.ErrorContains(t, err, "aavev3: decodeGetEModeCategoryData: ")

	overflow := append([]byte(nil), data...)
	overflow[32+29] = 1
	_, err = DecodeGetEModeCategoryData(overflow)
	require.ErrorContains(t, err, "aavev3: decodeGetEModeCategoryData: ")

	config, err := encoding.Hex.Decode("0x0000000000000000000000000000000000000000000000000000000000002454000000000000000000000000000000000000000000000000000000000000251c000000000000000000000000000000000000000000000000000000000000280a")
	require.NoError(t, err)

	cc, err := DecodeGetEModeCategoryCollateralConfig(config)
	require.NoError(t, err)
	require.Equal(t, "&{9300 9500 10250}", fmt.Sprint(cc))

	_, err = DecodeGetEModeCategoryCollateralConfig(config[:64])
	require.ErrorContains(t, err, "aavev3: decodeGetEModeCategoryCollateralConfig: ")

	overflow = append([]byte(nil), config...)
	overflow[64+29] = 1
	_, err = DecodeGetEModeCategoryCollateralConfig(overflow)
	require.ErrorContains(t, err, "aavev3: decodeGetEModeCategoryCollateralConfig: ")

	labelData, err := encoding.Hex.Decode("0x0000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000000e45544820636f7272656c61746564000000000000000000000000000000000000")
	require.NoError(t, err)
	label, err := DecodeGetEModeCategoryLabel(labelData)
	require.NoError(t, err)
	require.Equal(t, "ETH correlated", label)

	empty, err := encoding.Hex.Decode("0x00000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000000")
	require.NoError(t, err)
	label, err = DecodeGetEModeCategoryLabel(empty)
	require.NoError(t, err)
	require.Empty(t, label)

	_, err = DecodeGetEModeCategoryLabel(labelData[:64])
	require.ErrorContains(t, err, "aavev3: decodeGetEModeCategoryLabel: ")
}

func TestDecodeEModeBitmapsAndFlags(t *testing.T) {
	word, err := encoding.Hex.Decode("0x0000000000000000000000000000000080000000000000000000000000000018")
	require.NoError(t, err)

	for _, tc := range []struct {
		name   string
		decode func([]byte) (*EModeBitmap, error)
		op     string
	}{
		{"collateral", DecodeGetEModeCategoryCollateralBitmap, "decodeGetEModeCategoryCollateralBitmap"},
		{"borrowable", DecodeGetEModeCategoryBorrowableBitmap, "decodeGetEModeCategoryBorrowableBitmap"},
		{"ltvzero", DecodeGetEModeCategoryLtvzeroBitmap, "decodeGetEModeCategoryLtvzeroBitmap"},
	} {
		got, err := tc.decode(word)
		require.NoError(t, err, tc.name)
		require.Equal(t, "[3 4 127]", fmt.Sprint(got.ReserveIDs()), tc.name)

		over := append([]byte(nil), word...)
		over[15] = 1
		_, err = tc.decode(over)
		require.ErrorContains(t, err, "aavev3: "+tc.op+": ", tc.name)

		_, err = tc.decode(word[:31])
		require.ErrorContains(t, err, "aavev3: "+tc.op+": ", tc.name)
	}

	one, err := encoding.Hex.Decode("0x0000000000000000000000000000000000000000000000000000000000000001")
	require.NoError(t, err)
	zero := make([]byte, 32)
	two, err := encoding.Hex.Decode("0x0000000000000000000000000000000000000000000000000000000000000002")
	require.NoError(t, err)

	for _, tc := range []struct {
		name   string
		decode func([]byte) (bool, error)
		op     string
	}{
		{"isolated", DecodeGetIsEModeCategoryIsolated, "decodeGetIsEModeCategoryIsolated"},
		{"approved", DecodeIsApprovedPositionManager, "decodeIsApprovedPositionManager"},
	} {
		got, err := tc.decode(one)
		require.NoError(t, err, tc.name)
		require.True(t, got, tc.name)

		got, err = tc.decode(zero)
		require.NoError(t, err, tc.name)
		require.False(t, got, tc.name)

		_, err = tc.decode(two)
		require.ErrorContains(t, err, "aavev3: "+tc.op+": ", tc.name)

		_, err = tc.decode(nil)
		require.ErrorContains(t, err, "aavev3: "+tc.op+": ", tc.name)
	}
}

func TestDecodeWithdrawAndRepay(t *testing.T) {
	data, err := encoding.Hex.Decode("0x00000000000000000000000000000000000000000000000000000000000003e7")
	require.NoError(t, err)

	withdrawn, err := DecodeWithdraw(data)
	require.NoError(t, err)
	require.Equal(t, "999", withdrawn.String())

	repaid, err := DecodeRepay(data)
	require.NoError(t, err)
	require.Equal(t, "999", repaid.String())

	_, err = DecodeWithdraw(data[:31])
	require.ErrorContains(t, err, "aavev3: decodeWithdraw: ")
	_, err = DecodeRepay(nil)
	require.ErrorContains(t, err, "aavev3: decodeRepay: ")
}

func TestDecodeGetUserAccountData(t *testing.T) {
	data, err := encoding.Hex.Decode("0x0000000000000000000000000000000000000000000000000000003a35294400000000000000000000000000000000000000000000000000000000174876e800000000000000000000000000000000000000000000000000000000145f680b000000000000000000000000000000000000000000000000000000000000002134000000000000000000000000000000000000000000000000000000000000209e0000000000000000000000000000000000000000000000001d7d843dc3b48000")
	require.NoError(t, err)

	got, err := DecodeGetUserAccountData(data)
	require.NoError(t, err)
	require.Equal(t, "250000000000", got.TotalCollateralBase.String())
	require.Equal(t, "100000000000", got.TotalDebtBase.String())
	require.Equal(t, "87500000000", got.AvailableBorrowsBase.String())
	require.Equal(t, "8500", got.CurrentLiquidationThreshold.String())
	require.Equal(t, "8350", got.LTV.String())
	require.Equal(t, "2125000000000000000", got.HealthFactor.String())

	_, err = DecodeGetUserAccountData(data[:160])
	require.ErrorContains(t, err, "aavev3: decodeGetUserAccountData: ")
}

func TestDecodeGetReserveData(t *testing.T) {
	data, err := encoding.Hex.Decode("0x100000000000000000000003e80000009c40000004b003e88512283c2134209e000000000000000000000000000000000000000004c9b56ca9fdf021adfa9e310000000000000000000000000000000000000000000b26ed826e34936d554a520000000000000000000000000000000000000000051ff1d22c46e4ec845f644000000000000000000000000000000000000000000017616fbeb54b1e88b41bf80000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000006b23f67d000000000000000000000000000000000000000000000000000000000000000300000000000000000000000073a5bb60b0b0fc35710ddc0ea9c407031e31bdbb0000000000000000000000000000000000000000000000000000000000000000000000000000000000000000562abf6562d6a2b165ada02b5946bc3e7b4dd653000000000000000000000000705f7d9ed0ac3724ec974daf6a099ba59d254b920000000000000000000000000000000000000000000000003aa699ec1ab6871d00000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000")
	require.NoError(t, err)

	got, err := DecodeGetReserveData(data)
	require.NoError(t, err)
	require.Equal(t, "7237005577332262213973186568751985011860905440178522964845169798708905386142", got.Configuration.String())
	require.Equal(t, "1481790881858890694391406129", got.LiquidityIndex.String())
	require.Equal(t, "13482015218962716771568210", got.CurrentLiquidityRate.String())
	require.Equal(t, "1586043716843895002064970816", got.VariableBorrowIndex.String())
	require.Equal(t, "28265424730539440869743608", got.CurrentVariableBorrowRate.String())
	require.Equal(t, "0", got.CurrentStableBorrowRate.String())
	require.Equal(t, uint64(1797518973), got.LastUpdateTimestamp)
	require.Equal(t, uint16(3), got.ID)
	require.Equal(t, "0x73a5bB60b0B0fc35710DDc0ea9c407031E31Bdbb", got.ATokenAddress.String())
	require.Equal(t, "0x0000000000000000000000000000000000000000", got.StableDebtTokenAddress.String())
	require.Equal(t, "0x562abf6562d6A2b165aDa02b5946bc3E7b4dD653", got.VariableDebtTokenAddress.String())
	require.Equal(t, "0x705F7D9Ed0Ac3724eC974DaF6A099bA59d254b92", got.InterestRateStrategyAddress.String())
	require.Equal(t, "4226234539673290525", got.AccruedToTreasury.String())
	require.Equal(t, "0", got.Unbacked.String())
	require.Equal(t, "0", got.IsolationModeTotalDebt.String())

	_, err = DecodeGetReserveData(data[:len(data)-32])
	require.ErrorContains(t, err, "aavev3: decodeGetReserveData: ")
}

func TestDecodeGetReservesList(t *testing.T) {
	data, err := encoding.Hex.Decode("0x00000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000006000000000000000000000000ba50cd2a20f6da35d788639e581bca8d0b5d4d5f0000000000000000000000000a215d8ba66387dca84b284d18c3b4ec3de6e54a00000000000000000000000054114591963cf60ef3aa63befd6ec263d98145a40000000000000000000000004200000000000000000000000000000000000006000000000000000000000000d171b9694f7a2597ed006d41f7509aad4b485c4b000000000000000000000000810d46f9a9027e28f9b01f75e2bdde839da61115")
	require.NoError(t, err)

	got, err := DecodeGetReservesList(data)
	require.NoError(t, err)
	require.Equal(t, []types.Address{*types.MustNewAddressFromHex("0xba50Cd2A20f6DA35D788639E581bca8d0B5d4D5f"), *types.MustNewAddressFromHex("0x0a215D8ba66387DCA84B284D18c3B4ec3de6E54a"), *types.MustNewAddressFromHex("0x54114591963CF60EF3aA63bEfD6eC263D98145a4"), *types.MustNewAddressFromHex("0x4200000000000000000000000000000000000006"), *types.MustNewAddressFromHex("0xD171b9694f7A2597Ed006D41f7509aaD4B485c4B"), *types.MustNewAddressFromHex("0x810D46F9a9027E28F9B01F75E2bdde839dA61115")}, got)

	empty, err := encoding.Hex.Decode("0x00000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000000")
	require.NoError(t, err)
	none, err := DecodeGetReservesList(empty)
	require.NoError(t, err)
	require.Empty(t, none)

	_, err = DecodeGetReservesList(data[:64])
	require.ErrorContains(t, err, "aavev3: decodeGetReservesList: ")

	list, err := DecodeGetReservesList(make([]byte, 32))
	require.Nil(t, list)
	require.EqualError(t, err, "aavev3: decodeGetReservesList: 32 bytes, want at least 64")

	shifted := append(make([]byte, 31), append([]byte{0x40}, make([]byte, 64)...)...)
	list, err = DecodeGetReservesList(shifted)
	require.Nil(t, list)
	require.EqualError(t, err, "aavev3: decodeGetReservesList: array offset 64, want 32")

	zeroThenWord := append(append(new(big.Int).SetInt64(32).FillBytes(make([]byte, 32)), make([]byte, 32)...), new(big.Int).SetInt64(1).FillBytes(make([]byte, 32))...)
	list, err = DecodeGetReservesList(zeroThenWord)
	require.Nil(t, list)
	require.EqualError(t, err, "aavev3: decodeGetReservesList: reply of 96 bytes is not the canonical encoding of its 0 entries")

	list, err = DecodeGetReservesList(append(append([]byte{}, data...), make([]byte, 32)...))
	require.Nil(t, list)
	require.EqualError(t, err, "aavev3: decodeGetReservesList: reply of 288 bytes is not the canonical encoding of its 6 entries")

	count129 := append([]byte{}, data...)
	copy(count129[32:64], new(big.Int).SetInt64(129).FillBytes(make([]byte, 32)))
	list, err = DecodeGetReservesList(count129)
	require.Nil(t, list)
	require.EqualError(t, err, "aavev3: decodeGetReservesList: 129 entries, more than the 128 reserves a market can list")

	max128 := append(new(big.Int).SetInt64(32).FillBytes(make([]byte, 32)), new(big.Int).SetInt64(128).FillBytes(make([]byte, 32))...)
	max128 = append(max128, make([]byte, 128*32)...)
	list, err = DecodeGetReservesList(max128)
	require.NoError(t, err)
	require.Len(t, list, 128)
}

func TestDecodeGetReserveAddressByID(t *testing.T) {
	data, err := encoding.Hex.Decode("0x0000000000000000000000004200000000000000000000000000000000000006")
	require.NoError(t, err)

	got, err := DecodeGetReserveAddressByID(data)
	require.NoError(t, err)
	require.Equal(t, "0x4200000000000000000000000000000000000006", got.String())

	_, err = DecodeGetReserveAddressByID(data[:20])
	require.ErrorContains(t, err, "aavev3: decodeGetReserveAddressByID: ")
}

func TestMaxAmount(t *testing.T) {
	first := MaxAmount()
	require.Equal(t, 256, first.BitLen())
	require.Equal(t, "115792089237316195423570985008687907853269984665640564039457584007913129639935", first.String())
	first.SetInt64(0)
	require.Equal(t, 256, MaxAmount().BitLen())
}

func TestDecodeError(t *testing.T) {
	tests := []struct {
		data string
		want error
		msg  string
	}{
		{"0xcdd36a97", ErrCallerNotPoolAdmin, "caller not pool admin"},
		{"0x934f6050", ErrCallerNotPoolOrEmergencyAdmin, "caller not pool or emergency admin"},
		{"0x66e574d7", ErrCallerNotRiskOrPoolAdmin, "caller not risk or pool admin"},
		{"0x3a38503c", ErrCallerNotAssetListingOrPoolAdmin, "caller not asset listing or pool admin"},
		{"0x7498ebd0", ErrAddressesProviderNotRegistered, "addresses provider not registered"},
		{"0xf7717657", ErrInvalidAddressesProviderId, "invalid addresses provider id"},
		{"0x6f7c43f1", ErrNotContract, "not contract"},
		{"0x44ff885f", ErrCallerNotPoolConfigurator, "caller not pool configurator"},
		{"0x93b9ef1f", ErrCallerNotAToken, "caller not atoken"},
		{"0x3b175b87", ErrInvalidAddressesProvider, "invalid addresses provider"},
		{"0xfb37391e", ErrInvalidFlashloanExecutorReturn, "invalid flashloan executor return"},
		{"0xaecc2085", ErrReserveAlreadyAdded, "reserve already added"},
		{"0x923a9466", ErrNoMoreReservesAllowed, "no more reserves allowed"},
		{"0x92842113", ErrEModeCategoryReserved, "emode category reserved"},
		{"0x7999528e", ErrReserveLiquidityNotZero, "reserve liquidity not zero"},
		{"0x742d1c72", ErrFlashloanPremiumInvalid, "flashloan premium invalid"},
		{"0x32d6d3ef", ErrInvalidReserveParams, "invalid reserve params"},
		{"0xec1dd8d5", ErrInvalidEmodeCategoryParams, "invalid emode category params"},
		{"0x54b39ce2", ErrCallerMustBePool, "caller must be pool"},
		{"0xccfad018", ErrInvalidMintAmount, "invalid mint amount"},
		{"0x2075cc10", ErrInvalidBurnAmount, "invalid burn amount"},
		{"0x2c5211c6", ErrInvalidAmount, "invalid amount"},
		{"0x90cd6f24", ErrReserveInactive, "reserve inactive"},
		{"0x6d305815", ErrReserveFrozen, "reserve frozen"},
		{"0xd37f5f1c", ErrReservePaused, "reserve paused"},
		{"0x53587745", ErrBorrowingNotEnabled, "borrowing not enabled"},
		{"0x47bc4b2c", ErrNotEnoughAvailableUserBalance, "not enough available user balance"},
		{"0x17c5a78e", ErrInvalidInterestRateModeSelected, "invalid interest rate mode selected"},
		{"0x6679996d", ErrHealthFactorLowerThanLiquidationThreshold, "health factor lower than liquidation threshold"},
		{"0x911ceb81", ErrCollateralCannotCoverNewBorrow, "collateral cannot cover new borrow"},
		{"0xf0788fb2", ErrNoDebtOfSelectedType, "no debt of selected type"},
		{"0xcd3779c3", ErrNoExplicitAmountToRepayOnBehalf, "no explicit amount to repay on behalf"},
		{"0x5fe10377", ErrUnderlyingBalanceZero, "underlying balance zero"},
		{"0x930bb771", ErrHealthFactorNotBelowThreshold, "health factor not below threshold"},
		{"0x979b5ce8", ErrCollateralCannotBeLiquidated, "collateral cannot be liquidated"},
		{"0x3653732b", ErrSpecifiedCurrencyNotBorrowedByUser, "specified currency not borrowed by user"},
		{"0x039ebb30", ErrInconsistentFlashloanParams, "inconsistent flashloan params"},
		{"0x77a6a896", ErrBorrowCapExceeded, "borrow cap exceeded"},
		{"0xf58f733a", ErrSupplyCapExceeded, "supply cap exceeded"},
		{"0x5b263df7", ErrLtvValidationFailed, "ltv validation failed"},
		{"0xc1d88872", ErrInconsistentEModeCategory, "inconsistent emode category"},
		{"0xd71b1fd1", ErrReserveAlreadyInitialized, "reserve already initialized"},
		{"0x21e5c4ae", ErrUserHasAssetWithZeroLtv, "user has asset with zero ltv"},
		{"0x649641c2", ErrInvalidLtv, "invalid ltv"},
		{"0x3e51d2c0", ErrInvalidLiquidationThreshold, "invalid liquidation threshold"},
		{"0x54198c1c", ErrInvalidLiquidationBonus, "invalid liquidation bonus"},
		{"0xd25598a0", ErrInvalidDecimals, "invalid decimals"},
		{"0x373792d2", ErrInvalidReserveFactor, "invalid reserve factor"},
		{"0xa7e9b5b6", ErrInvalidBorrowCap, "invalid borrow cap"},
		{"0xc0d76d92", ErrInvalidSupplyCap, "invalid supply cap"},
		{"0x239eacb9", ErrInvalidLiquidationProtocolFee, "invalid liquidation protocol fee"},
		{"0x85e98beb", ErrInvalidReserveIndex, "invalid reserve index"},
		{"0xbb5bfbae", ErrAclAdminCannotBeZero, "acl admin cannot be zero"},
		{"0x0d10f63b", ErrInconsistentParamsLength, "inconsistent params length"},
		{"0x3bf95ba7", ErrZeroAddressNotValid, "zero address not valid"},
		{"0xfb2a6752", ErrInvalidExpiration, "invalid expiration"},
		{"0x8baa579f", ErrInvalidSignature, "invalid signature"},
		{"0x29a270f5", ErrOperationNotSupported, "operation not supported"},
		{"0xb77e1e0f", ErrAssetNotListed, "asset not listed"},
		{"0x35a8aee7", ErrInvalidOptimalUsageRatio, "invalid optimal usage ratio"},
		{"0xbf9cb8bb", ErrUnderlyingCannotBeRescued, "underlying cannot be rescued"},
		{"0x19e2f692", ErrAddressesProviderAlreadyAdded, "addresses provider already added"},
		{"0x4c2b89eb", ErrPoolAddressesDoNotMatch, "pool addresses do not match"},
		{"0x4f9d999f", ErrReserveDebtNotZero, "reserve debt not zero"},
		{"0x580f2f14", ErrFlashloanDisabled, "flashloan disabled"},
		{"0xee69f6c0", ErrInvalidMaxRate, "invalid max rate"},
		{"0xdbc4273c", ErrWithdrawToAToken, "withdraw to atoken"},
		{"0x18d2badf", ErrSupplyToAToken, "supply to atoken"},
		{"0xd33c1528", ErrSlope2MustBeGteSlope1, "slope2 must be gte slope1"},
		{"0x803ddb7b", ErrCallerNotRiskOrPoolOrEmergencyAdmin, "caller not risk or pool or emergency admin"},
		{"0x9e3e6060", ErrLiquidationGraceSentinelCheckFailed, "liquidation grace sentinel check failed"},
		{"0xd7c43e0f", ErrInvalidGracePeriod, "invalid grace period"},
		{"0x990c1656", ErrInvalidFreezeState, "invalid freeze state"},
		{"0x24812247", ErrInvalidLtvzeroState, "invalid ltvzero state"},
		{"0x57db5bba", ErrNotBorrowableInEMode, "not borrowable in emode"},
		{"0xc45a7cdd", ErrCallerNotUmbrella, "caller not umbrella"},
		{"0x94468f03", ErrReserveNotInDeficit, "reserve not in deficit"},
		{"0xb629b0e4", ErrMustNotLeaveDust, "must not leave dust"},
		{"0x16f1ef81", ErrUserCannotHaveDebt, "user cannot have debt"},
		{"0x44511af1", ErrSelfLiquidation, "self liquidation"},
		{"0xabd80224", ErrCallerNotPositionManager, "caller not position manager"},
		{"0xd2f93f12", ErrInvalidCollateralInEmode, "invalid collateral in emode"},
		{"0xe43ec917", ErrCollateralBalanceIsZero, "collateral balance is zero"},
		{"0x1cb19ef3000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d52000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000003e8", ErrInsufficientBorrowAllowance, "insufficient borrow allowance"},
		{"0x2c906631", ErrInvalidDebtInEmode, "invalid debt in emode"},
		{"0xd039d03d", ErrMustBeEmodeCollateral, "must be emode collateral"},
		{"0xe24734c2", ErrDebtCeilingExceeded, "debt ceiling exceeded"},
		{"0xc26e71fb", ErrUnderlyingClaimableRightsNotZero, "underlying claimable rights not zero"},
		{"0xdd04d593", ErrVariableDebtSupplyNotZero, "variable debt supply not zero"},
		{"0x91037009", ErrPriceOracleSentinelCheckFailed, "price oracle sentinel check failed"},
		{"0x30d1eeb9", ErrAssetNotBorrowableInIsolation, "asset not borrowable in isolation"},
		{"0x0cafc072", ErrUserInIsolationModeOrLtvZero, "user in isolation mode or ltv zero"},
		{"0x2a67d7f9", ErrInvalidDebtCeiling, "invalid debt ceiling"},
		{"0x495f4041", ErrDebtCeilingNotZero, "debt ceiling not zero"},
		{"0xc27f9abe", ErrSiloedBorrowingViolation, "siloed borrowing violation"},
		{"0xd2f93f1200000000000000000000000042000000000000000000000000000000000000060000000000000000000000000000000000000000000000000000000000000001", ErrInvalidCollateralInEmode, "invalid collateral in emode"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000013100000000000000000000000000000000000000000000000000000000000000", ErrCallerNotPoolAdmin, "caller not pool admin"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000013200000000000000000000000000000000000000000000000000000000000000", ErrCallerNotEmergencyAdmin, "caller not emergency admin"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000013300000000000000000000000000000000000000000000000000000000000000", ErrCallerNotPoolOrEmergencyAdmin, "caller not pool or emergency admin"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000013400000000000000000000000000000000000000000000000000000000000000", ErrCallerNotRiskOrPoolAdmin, "caller not risk or pool admin"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000013500000000000000000000000000000000000000000000000000000000000000", ErrCallerNotAssetListingOrPoolAdmin, "caller not asset listing or pool admin"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000013600000000000000000000000000000000000000000000000000000000000000", ErrCallerNotBridge, "caller not bridge"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000013700000000000000000000000000000000000000000000000000000000000000", ErrAddressesProviderNotRegistered, "addresses provider not registered"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000013800000000000000000000000000000000000000000000000000000000000000", ErrInvalidAddressesProviderId, "invalid addresses provider id"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000013900000000000000000000000000000000000000000000000000000000000000", ErrNotContract, "not contract"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000023130000000000000000000000000000000000000000000000000000000000000", ErrCallerNotPoolConfigurator, "caller not pool configurator"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000023131000000000000000000000000000000000000000000000000000000000000", ErrCallerNotAToken, "caller not atoken"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000023132000000000000000000000000000000000000000000000000000000000000", ErrInvalidAddressesProvider, "invalid addresses provider"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000023133000000000000000000000000000000000000000000000000000000000000", ErrInvalidFlashloanExecutorReturn, "invalid flashloan executor return"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000023134000000000000000000000000000000000000000000000000000000000000", ErrReserveAlreadyAdded, "reserve already added"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000023135000000000000000000000000000000000000000000000000000000000000", ErrNoMoreReservesAllowed, "no more reserves allowed"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000023136000000000000000000000000000000000000000000000000000000000000", ErrEModeCategoryReserved, "emode category reserved"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000023137000000000000000000000000000000000000000000000000000000000000", ErrInvalidEModeCategoryAssignment, "invalid emode category assignment"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000023138000000000000000000000000000000000000000000000000000000000000", ErrReserveLiquidityNotZero, "reserve liquidity not zero"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000023139000000000000000000000000000000000000000000000000000000000000", ErrFlashloanPremiumInvalid, "flashloan premium invalid"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000023230000000000000000000000000000000000000000000000000000000000000", ErrInvalidReserveParams, "invalid reserve params"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000023231000000000000000000000000000000000000000000000000000000000000", ErrInvalidEmodeCategoryParams, "invalid emode category params"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000023232000000000000000000000000000000000000000000000000000000000000", ErrBridgeProtocolFeeInvalid, "bridge protocol fee invalid"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000023233000000000000000000000000000000000000000000000000000000000000", ErrCallerMustBePool, "caller must be pool"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000023234000000000000000000000000000000000000000000000000000000000000", ErrInvalidMintAmount, "invalid mint amount"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000023235000000000000000000000000000000000000000000000000000000000000", ErrInvalidBurnAmount, "invalid burn amount"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000023236000000000000000000000000000000000000000000000000000000000000", ErrInvalidAmount, "invalid amount"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000023237000000000000000000000000000000000000000000000000000000000000", ErrReserveInactive, "reserve inactive"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000023238000000000000000000000000000000000000000000000000000000000000", ErrReserveFrozen, "reserve frozen"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000023239000000000000000000000000000000000000000000000000000000000000", ErrReservePaused, "reserve paused"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000023330000000000000000000000000000000000000000000000000000000000000", ErrBorrowingNotEnabled, "borrowing not enabled"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000023331000000000000000000000000000000000000000000000000000000000000", ErrStableBorrowingNotEnabled, "stable borrowing not enabled"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000023332000000000000000000000000000000000000000000000000000000000000", ErrNotEnoughAvailableUserBalance, "not enough available user balance"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000023333000000000000000000000000000000000000000000000000000000000000", ErrInvalidInterestRateModeSelected, "invalid interest rate mode selected"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000023334000000000000000000000000000000000000000000000000000000000000", ErrCollateralBalanceIsZero, "collateral balance is zero"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000023335000000000000000000000000000000000000000000000000000000000000", ErrHealthFactorLowerThanLiquidationThreshold, "health factor lower than liquidation threshold"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000023336000000000000000000000000000000000000000000000000000000000000", ErrCollateralCannotCoverNewBorrow, "collateral cannot cover new borrow"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000023337000000000000000000000000000000000000000000000000000000000000", ErrCollateralSameAsBorrowingCurrency, "collateral same as borrowing currency"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000023338000000000000000000000000000000000000000000000000000000000000", ErrAmountBiggerThanMaxLoanSizeStable, "amount bigger than max loan size stable"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000023339000000000000000000000000000000000000000000000000000000000000", ErrNoDebtOfSelectedType, "no debt of selected type"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000023430000000000000000000000000000000000000000000000000000000000000", ErrNoExplicitAmountToRepayOnBehalf, "no explicit amount to repay on behalf"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000023431000000000000000000000000000000000000000000000000000000000000", ErrNoOutstandingStableDebt, "no outstanding stable debt"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000023432000000000000000000000000000000000000000000000000000000000000", ErrNoOutstandingVariableDebt, "no outstanding variable debt"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000023433000000000000000000000000000000000000000000000000000000000000", ErrUnderlyingBalanceZero, "underlying balance zero"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000023434000000000000000000000000000000000000000000000000000000000000", ErrInterestRateRebalanceConditionsNotMet, "interest rate rebalance conditions not met"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000023435000000000000000000000000000000000000000000000000000000000000", ErrHealthFactorNotBelowThreshold, "health factor not below threshold"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000023436000000000000000000000000000000000000000000000000000000000000", ErrCollateralCannotBeLiquidated, "collateral cannot be liquidated"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000023437000000000000000000000000000000000000000000000000000000000000", ErrSpecifiedCurrencyNotBorrowedByUser, "specified currency not borrowed by user"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000023439000000000000000000000000000000000000000000000000000000000000", ErrInconsistentFlashloanParams, "inconsistent flashloan params"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000023530000000000000000000000000000000000000000000000000000000000000", ErrBorrowCapExceeded, "borrow cap exceeded"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000023531000000000000000000000000000000000000000000000000000000000000", ErrSupplyCapExceeded, "supply cap exceeded"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000023532000000000000000000000000000000000000000000000000000000000000", ErrUnbackedMintCapExceeded, "unbacked mint cap exceeded"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000023533000000000000000000000000000000000000000000000000000000000000", ErrDebtCeilingExceeded, "debt ceiling exceeded"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000023534000000000000000000000000000000000000000000000000000000000000", ErrUnderlyingClaimableRightsNotZero, "underlying claimable rights not zero"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000023535000000000000000000000000000000000000000000000000000000000000", ErrStableDebtNotZero, "stable debt not zero"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000023536000000000000000000000000000000000000000000000000000000000000", ErrVariableDebtSupplyNotZero, "variable debt supply not zero"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000023537000000000000000000000000000000000000000000000000000000000000", ErrLtvValidationFailed, "ltv validation failed"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000023538000000000000000000000000000000000000000000000000000000000000", ErrInconsistentEModeCategory, "inconsistent emode category"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000023539000000000000000000000000000000000000000000000000000000000000", ErrPriceOracleSentinelCheckFailed, "price oracle sentinel check failed"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000023630000000000000000000000000000000000000000000000000000000000000", ErrAssetNotBorrowableInIsolation, "asset not borrowable in isolation"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000023631000000000000000000000000000000000000000000000000000000000000", ErrReserveAlreadyInitialized, "reserve already initialized"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000023632000000000000000000000000000000000000000000000000000000000000", ErrUserInIsolationModeOrLtvZero, "user in isolation mode or ltv zero"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000023633000000000000000000000000000000000000000000000000000000000000", ErrInvalidLtv, "invalid ltv"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000023634000000000000000000000000000000000000000000000000000000000000", ErrInvalidLiqThreshold, "invalid liq threshold"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000023635000000000000000000000000000000000000000000000000000000000000", ErrInvalidLiqBonus, "invalid liq bonus"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000023636000000000000000000000000000000000000000000000000000000000000", ErrInvalidDecimals, "invalid decimals"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000023637000000000000000000000000000000000000000000000000000000000000", ErrInvalidReserveFactor, "invalid reserve factor"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000023638000000000000000000000000000000000000000000000000000000000000", ErrInvalidBorrowCap, "invalid borrow cap"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000023639000000000000000000000000000000000000000000000000000000000000", ErrInvalidSupplyCap, "invalid supply cap"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000023730000000000000000000000000000000000000000000000000000000000000", ErrInvalidLiquidationProtocolFee, "invalid liquidation protocol fee"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000023731000000000000000000000000000000000000000000000000000000000000", ErrInvalidEModeCategory, "invalid emode category"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000023732000000000000000000000000000000000000000000000000000000000000", ErrInvalidUnbackedMintCap, "invalid unbacked mint cap"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000023733000000000000000000000000000000000000000000000000000000000000", ErrInvalidDebtCeiling, "invalid debt ceiling"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000023734000000000000000000000000000000000000000000000000000000000000", ErrInvalidReserveIndex, "invalid reserve index"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000023735000000000000000000000000000000000000000000000000000000000000", ErrAclAdminCannotBeZero, "acl admin cannot be zero"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000023736000000000000000000000000000000000000000000000000000000000000", ErrInconsistentParamsLength, "inconsistent params length"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000023737000000000000000000000000000000000000000000000000000000000000", ErrZeroAddressNotValid, "zero address not valid"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000023738000000000000000000000000000000000000000000000000000000000000", ErrInvalidExpiration, "invalid expiration"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000023739000000000000000000000000000000000000000000000000000000000000", ErrInvalidSignature, "invalid signature"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000023830000000000000000000000000000000000000000000000000000000000000", ErrOperationNotSupported, "operation not supported"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000023831000000000000000000000000000000000000000000000000000000000000", ErrDebtCeilingNotZero, "debt ceiling not zero"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000023832000000000000000000000000000000000000000000000000000000000000", ErrAssetNotListed, "asset not listed"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000023833000000000000000000000000000000000000000000000000000000000000", ErrInvalidOptimalUsageRatio, "invalid optimal usage ratio"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000023834000000000000000000000000000000000000000000000000000000000000", ErrInvalidOptimalStableToTotalDebtRatio, "invalid optimal stable to total debt ratio"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000023835000000000000000000000000000000000000000000000000000000000000", ErrUnderlyingCannotBeRescued, "underlying cannot be rescued"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000023836000000000000000000000000000000000000000000000000000000000000", ErrAddressesProviderAlreadyAdded, "addresses provider already added"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000023837000000000000000000000000000000000000000000000000000000000000", ErrPoolAddressesDoNotMatch, "pool addresses do not match"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000023838000000000000000000000000000000000000000000000000000000000000", ErrStableBorrowingEnabled, "stable borrowing enabled"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000023839000000000000000000000000000000000000000000000000000000000000", ErrSiloedBorrowingViolation, "siloed borrowing violation"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000023930000000000000000000000000000000000000000000000000000000000000", ErrReserveDebtNotZero, "reserve debt not zero"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000023931000000000000000000000000000000000000000000000000000000000000", ErrFlashloanDisabled, "flashloan disabled"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000023932000000000000000000000000000000000000000000000000000000000000", ErrInvalidMaxRate, "invalid max rate"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000023933000000000000000000000000000000000000000000000000000000000000", ErrWithdrawToAToken, "withdraw to atoken"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000023934000000000000000000000000000000000000000000000000000000000000", ErrSupplyToAToken, "supply to atoken"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000023935000000000000000000000000000000000000000000000000000000000000", ErrSlope2MustBeGteSlope1, "slope2 must be gte slope1"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000023936000000000000000000000000000000000000000000000000000000000000", ErrCallerNotRiskOrPoolOrEmergencyAdmin, "caller not risk or pool or emergency admin"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000023937000000000000000000000000000000000000000000000000000000000000", ErrLiquidationGraceSentinelCheckFailed, "liquidation grace sentinel check failed"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000023938000000000000000000000000000000000000000000000000000000000000", ErrInvalidGracePeriod, "invalid grace period"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000023939000000000000000000000000000000000000000000000000000000000000", ErrInvalidFreezeState, "invalid freeze state"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000033130300000000000000000000000000000000000000000000000000000000000", ErrNotBorrowableInEMode, "not borrowable in emode"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000033130310000000000000000000000000000000000000000000000000000000000", ErrCallerNotUmbrella, "caller not umbrella"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000033130320000000000000000000000000000000000000000000000000000000000", ErrReserveNotInDeficit, "reserve not in deficit"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000033130330000000000000000000000000000000000000000000000000000000000", ErrMustNotLeaveDust, "must not leave dust"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000033130340000000000000000000000000000000000000000000000000000000000", ErrUserCannotHaveDebt, "user cannot have debt"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000033130350000000000000000000000000000000000000000000000000000000000", ErrUnknown, "unknown revert: 105"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000036e6f700000000000000000000000000000000000000000000000000000000000", ErrUnknown, "unknown revert: nop"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000276d73672e76616c7565206973206c657373207468616e2072657061796d656e7420616d6f756e7400000000000000000000000000000000000000000000000000", ErrRepayValueTooLow, "msg.value is less than repayment amount"},
		{"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000134554485f5452414e534645525f4641494c454400000000000000000000000000", ErrETHTransferFailed, "eth transfer failed"},
		{"0x08c379a0", ErrUnknown, "unknown revert: 0x08c379a0"},
		{"0xdeadbeef", ErrUnknown, "unknown revert: 0xdeadbeef"},
		{"0x0102", ErrUnknown, "unknown revert: 0x0102"},
		{"0x", ErrUnknown, "unknown revert: 0x"},
	}
	for _, tc := range tests {
		raw, err := encoding.Hex.Decode(tc.data)
		require.NoError(t, err)
		err = DecodeError(raw)
		require.ErrorIs(t, err, tc.want, tc.data)
		require.EqualError(t, err, tc.msg, tc.data)
	}
}

func TestMapRevertError(t *testing.T) {
	require.NoError(t, MapRevertError(nil))
	var success *rpc.ResponseError
	require.NoError(t, MapRevertError(success))

	plain := errors.New("dial tcp: connection refused")
	require.Equal(t, plain, MapRevertError(plain))

	for _, data := range []string{``, `"0x"`, `"0xzz"`, `"0x2c52"`, `{"x":1}`} {
		rpcErr := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(data)}
		require.Equal(t, rpcErr, MapRevertError(rpcErr), data)
	}

	for _, notRevert := range []*rpc.ResponseError{
		{Code: -32602, Message: "invalid params: revertReason is not a valid field", Data: jsontext.Value(`"0x2c5211c6"`)},
		{Code: -32601, Message: "method trace_revert is not supported", Data: jsontext.Value(`"0x2c5211c6"`)},
	} {
		mapped := MapRevertError(notRevert)
		require.Equal(t, notRevert, mapped)
		require.NotErrorIs(t, mapped, ErrInvalidAmount)
	}

	var rpcErr *rpc.ResponseError

	invalid := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x2c5211c6"`)}
	mapped := MapRevertError(fmt.Errorf("rpc: eth_call: %w", invalid))
	require.ErrorIs(t, mapped, ErrInvalidAmount)
	require.ErrorAs(t, mapped, &rpcErr)
	require.ErrorContains(t, mapped, "invalid amount: rpc: eth_call: ")

	unknown := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0xdeadbeef"`)}
	mapped = MapRevertError(unknown)
	require.ErrorIs(t, mapped, ErrUnknown)
	require.EqualError(t, mapped, "unknown revert: 0xdeadbeef: "+unknown.Error())

	long := append([]byte{0xde, 0xad, 0xbe, 0xef}, make([]byte, 4096)...)
	decoded := DecodeError(long)
	require.ErrorIs(t, decoded, ErrUnknown)
	require.Less(t, len(decoded.Error()), 600)
	require.ErrorContains(t, decoded, "... (4100 bytes)")
	packed, err := abi.Pack(abi.NewTypes(abi.String), strings.Repeat("x", 4096))
	require.NoError(t, err)
	decoded = DecodeError(append([]byte{0x08, 0xc3, 0x79, 0xa0}, packed...))
	require.ErrorIs(t, decoded, ErrUnknown)
	require.Less(t, len(decoded.Error()), 600)
	require.ErrorContains(t, decoded, "... (4096 bytes)")

	for _, code := range []int{-32602, -32603} {
		params := &rpc.ResponseError{Code: code, Message: "invalid params", Data: jsontext.Value(`"0x2c5211c6"`)}
		mapped = MapRevertError(fmt.Errorf("rpc: eth_call: %w", params))
		require.NotErrorIs(t, mapped, ErrInvalidAmount)
		require.NotErrorIs(t, mapped, ErrUnknown)
		require.ErrorAs(t, mapped, &rpcErr)
		require.Same(t, params, rpcErr)
	}
}
