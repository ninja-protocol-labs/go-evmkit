package v4

import (
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestSpokeFunctionSelectors(t *testing.T) {
	for _, tc := range []struct {
		name string
		fn   *abi.Function
		want string
	}{
		{"getReserveCountFn", getReserveCountFn, "0x99806546"},
		{"getReserveFn", getReserveFn, "0x77778db3"},
		{"getReserveConfigFn", getReserveConfigFn, "0x008754a2"},
		{"getDynamicReserveConfigFn", getDynamicReserveConfigFn, "0xec17bb00"},
		{"getReserveIDFn", getReserveIDFn, "0x42aef1f1"},
		{"getReserveSuppliedAssetsFn", getReserveSuppliedAssetsFn, "0x2fd00527"},
		{"getReserveSuppliedSharesFn", getReserveSuppliedSharesFn, "0xce603521"},
		{"getReserveDebtFn", getReserveDebtFn, "0x93eff7a8"},
		{"getReserveTotalDebtFn", getReserveTotalDebtFn, "0x1cdc762c"},
		{"getLiquidationConfigFn", getLiquidationConfigFn, "0xe0fd5c5c"},
		{"getLiquidationLogicFn", getLiquidationLogicFn, "0x911a3413"},
		{"getLiquidationBonusFn", getLiquidationBonusFn, "0x46fbf741"},
		{"getUserAccountDataFn", getUserAccountDataFn, "0xbf92857c"},
		{"getUserSuppliedAssetsFn", getUserSuppliedAssetsFn, "0xf1568a89"},
		{"getUserSuppliedSharesFn", getUserSuppliedSharesFn, "0x2fa08544"},
		{"getUserDebtFn", getUserDebtFn, "0x7445fb16"},
		{"getUserTotalDebtFn", getUserTotalDebtFn, "0x9b7172a6"},
		{"getUserPremiumDebtRayFn", getUserPremiumDebtRayFn, "0xac177f1b"},
		{"getUserPositionFn", getUserPositionFn, "0x869da9db"},
		{"getUserReserveStatusFn", getUserReserveStatusFn, "0xa2a522f1"},
		{"getUserLastRiskPremiumFn", getUserLastRiskPremiumFn, "0x238b26d3"},
		{"isPositionManagerFn", isPositionManagerFn, "0x2630faab"},
		{"isPositionManagerActiveFn", isPositionManagerActiveFn, "0x6a3b37da"},
		{"oracleFn", oracleFn, "0x38013f02"},
		{"maxUserReservesLimitFn", maxUserReservesLimitFn, "0x3d59ce76"},
		{"supplyFn", supplyFn, "0x852a56a5"},
		{"withdrawFn", withdrawFn, "0x0ad58d2f"},
		{"borrowFn", borrowFn, "0xd6bda0c0"},
		{"repayFn", repayFn, "0xb1e8f8ef"},
		{"setUsingAsCollateralFn", setUsingAsCollateralFn, "0x9e35c533"},
		{"setUserPositionManagerFn", setUserPositionManagerFn, "0x8874e104"},
	} {
		sel := tc.fn.Selector()
		require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(sel[:]), tc.name)
	}
}

func TestSpokeCalldata(t *testing.T) {
	hub := types.MustNewAddressFromHex("0xCca852Bc40e560adC3b1Cc58CA5b55638ce826c9")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	gateway := types.MustNewAddressFromHex("0xe68ab4F90Fe026B9873F5F276eD2d7efBbbE42Be")
	seven := big.NewInt(7)
	userWord := "000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d52"
	sevenWord := "0000000000000000000000000000000000000000000000000000000000000007"

	require.Equal(t, "0x99806546", encoding.Hex.EncodePrefixed(EncodeGetReserveCount()))
	require.Equal(t, "0xe0fd5c5c", encoding.Hex.EncodePrefixed(EncodeGetLiquidationConfig()))
	require.Equal(t, "0x911a3413", encoding.Hex.EncodePrefixed(EncodeGetLiquidationLogic()))
	require.Equal(t, "0x38013f02", encoding.Hex.EncodePrefixed(EncodeOracle()))
	require.Equal(t, "0x3d59ce76", encoding.Hex.EncodePrefixed(EncodeMaxUserReservesLimit()))

	for _, tc := range []struct {
		name   string
		encode func() ([]byte, error)
		want   string
	}{
		{"getReserve", func() ([]byte, error) { return EncodeGetReserve(seven) }, "0x77778db3" + sevenWord},
		{"getReserveConfig", func() ([]byte, error) { return EncodeGetReserveConfig(seven) }, "0x008754a2" + sevenWord},
		{"getReserveSuppliedAssets", func() ([]byte, error) { return EncodeGetReserveSuppliedAssets(seven) }, "0x2fd00527" + sevenWord},
		{"getReserveSuppliedShares", func() ([]byte, error) { return EncodeGetReserveSuppliedShares(seven) }, "0xce603521" + sevenWord},
		{"getReserveDebt", func() ([]byte, error) { return EncodeGetReserveDebt(seven) }, "0x93eff7a8" + sevenWord},
		{"getReserveTotalDebt", func() ([]byte, error) { return EncodeGetReserveTotalDebt(seven) }, "0x1cdc762c" + sevenWord},
		{"getDynamicReserveConfig", func() ([]byte, error) { return EncodeGetDynamicReserveConfig(seven, 2) }, "0xec17bb00" + sevenWord + "0000000000000000000000000000000000000000000000000000000000000002"},
		{"getReserveId", func() ([]byte, error) { return EncodeGetReserveID(hub, big.NewInt(5)) }, "0x42aef1f1000000000000000000000000cca852bc40e560adc3b1cc58ca5b55638ce826c90000000000000000000000000000000000000000000000000000000000000005"},
		{"getLiquidationBonus", func() ([]byte, error) {
			return EncodeGetLiquidationBonus(seven, user, big.NewInt(1_000_000_000_000_000_000))
		}, "0x46fbf741" + sevenWord + userWord + "0000000000000000000000000000000000000000000000000de0b6b3a7640000"},
		{"getUserAccountData", func() ([]byte, error) { return EncodeGetUserAccountData(user) }, "0xbf92857c" + userWord},
		{"getUserLastRiskPremium", func() ([]byte, error) { return EncodeGetUserLastRiskPremium(user) }, "0x238b26d3" + userWord},
		{"getUserSuppliedAssets", func() ([]byte, error) { return EncodeGetUserSuppliedAssets(seven, user) }, "0xf1568a89" + sevenWord + userWord},
		{"getUserSuppliedShares", func() ([]byte, error) { return EncodeGetUserSuppliedShares(seven, user) }, "0x2fa08544" + sevenWord + userWord},
		{"getUserDebt", func() ([]byte, error) { return EncodeGetUserDebt(seven, user) }, "0x7445fb16" + sevenWord + userWord},
		{"getUserTotalDebt", func() ([]byte, error) { return EncodeGetUserTotalDebt(seven, user) }, "0x9b7172a6" + sevenWord + userWord},
		{"getUserPremiumDebtRay", func() ([]byte, error) { return EncodeGetUserPremiumDebtRay(seven, user) }, "0xac177f1b" + sevenWord + userWord},
		{"getUserPosition", func() ([]byte, error) { return EncodeGetUserPosition(seven, user) }, "0x869da9db" + sevenWord + userWord},
		{"getUserReserveStatus", func() ([]byte, error) { return EncodeGetUserReserveStatus(seven, user) }, "0xa2a522f1" + sevenWord + userWord},
		{"isPositionManager", func() ([]byte, error) { return EncodeIsPositionManager(user, gateway) }, "0x2630faab" + userWord + "000000000000000000000000e68ab4f90fe026b9873f5f276ed2d7efbbbe42be"},
		{"isPositionManagerActive", func() ([]byte, error) { return EncodeIsPositionManagerActive(gateway) }, "0x6a3b37da000000000000000000000000e68ab4f90fe026b9873f5f276ed2d7efbbbe42be"},
		{"supply", func() ([]byte, error) { return EncodeSupply(seven, big.NewInt(1_000_000), user) }, "0x852a56a5" + sevenWord + "00000000000000000000000000000000000000000000000000000000000f4240" + userWord},
		{"withdraw", func() ([]byte, error) { return EncodeWithdraw(seven, big.NewInt(1_000_000), user) }, "0x0ad58d2f" + sevenWord + "00000000000000000000000000000000000000000000000000000000000f4240" + userWord},
		{"borrow", func() ([]byte, error) { return EncodeBorrow(seven, big.NewInt(1_000_000), user) }, "0xd6bda0c0" + sevenWord + "00000000000000000000000000000000000000000000000000000000000f4240" + userWord},
		{"repay max", func() ([]byte, error) { return EncodeRepay(seven, MaxAmount(), user) }, "0xb1e8f8ef" + sevenWord + "ffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff" + userWord},
		{"setUsingAsCollateral", func() ([]byte, error) { return EncodeSetUsingAsCollateral(new(big.Int), true, user) }, "0x9e35c533" + "0000000000000000000000000000000000000000000000000000000000000000" + "0000000000000000000000000000000000000000000000000000000000000001" + userWord},
		{"setUserPositionManager", func() ([]byte, error) { return EncodeSetUserPositionManager(gateway, true) }, "0x8874e104000000000000000000000000e68ab4f90fe026b9873f5f276ed2d7efbbbe42be0000000000000000000000000000000000000000000000000000000000000001"},
	} {
		data, err := tc.encode()
		require.NoError(t, err, tc.name)
		require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(data), tc.name)
	}
}

func TestSpokeEncodeRejectsOutOfRangeIDs(t *testing.T) {
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	wide := new(big.Int).Lsh(big.NewInt(1), 256)

	_, err := EncodeGetReserve(big.NewInt(-1))
	require.ErrorIs(t, err, abi.ErrIntegerOutOfRange)
	require.ErrorContains(t, err, "aavev4: encodeGetReserve: ")
	_, err = EncodeGetUserDebt(wide, user)
	require.ErrorIs(t, err, abi.ErrIntegerOutOfRange)
	require.ErrorContains(t, err, "aavev4: encodeGetUserDebt: ")
	_, err = EncodeGetReserveID(user, wide)
	require.ErrorIs(t, err, abi.ErrIntegerOutOfRange)
	require.ErrorContains(t, err, "aavev4: encodeGetReserveID: ")
}

func TestSpokeDecodeReserve(t *testing.T) {
	data, err := encoding.Hex.Decode("0x000000000000000000000000c02aaa39b223fe8d0a0e5c4f27ead9083c756cc2000000000000000000000000cca852bc40e560adc3b1cc58ca5b55638ce826c9000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000120000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000c0000000000000000000000000000000000000000000000000000000000000003")
	require.NoError(t, err)

	r, err := DecodeGetReserve(data)
	require.NoError(t, err)
	require.True(t, r.Underlying.Equal(types.MustNewAddressFromHex("0xC02aaA39b223FE8D0A0e5C4F27eAD9083C756Cc2")))
	require.True(t, r.Hub.Equal(types.MustNewAddressFromHex("0xCca852Bc40e560adC3b1Cc58CA5b55638ce826c9")))
	require.Equal(t, uint16(0), r.AssetID)
	require.Equal(t, uint8(18), r.Decimals)
	require.Zero(t, r.CollateralRisk.Sign())
	require.Equal(t, uint8(12), r.Flags)
	require.Equal(t, uint32(3), r.DynamicConfigKey)
	require.False(t, r.Paused())
	require.False(t, r.Frozen())
	require.True(t, r.Borrowable())
	require.True(t, r.ReceiveSharesEnabled())

	_, err = DecodeGetReserve(data[:len(data)-1])
	require.ErrorContains(t, err, "aavev4: decodeGetReserve: ")
	wide := append([]byte{}, data...)
	wide[2*32+29] = 0x01
	_, err = DecodeGetReserve(wide)
	require.ErrorIs(t, err, abi.ErrIntegerOutOfRange)
}

func TestSpokeDecodeTuples(t *testing.T) {
	position, err := abi.Pack(getUserPositionFn.Outputs(), []any{big.NewInt(5), big.NewInt(6), big.NewInt(-7), big.NewInt(8), uint32(9)})
	require.NoError(t, err)
	require.Equal(t, "0x00000000000000000000000000000000000000000000000000000000000000050000000000000000000000000000000000000000000000000000000000000006fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff900000000000000000000000000000000000000000000000000000000000000080000000000000000000000000000000000000000000000000000000000000009", encoding.Hex.EncodePrefixed(position))
	p, err := DecodeGetUserPosition(position)
	require.NoError(t, err)
	require.Equal(t, "5 6 -7 8 9", fmt.Sprint(p.DrawnShares, p.PremiumShares, p.PremiumOffsetRay, p.SuppliedShares, p.DynamicConfigKey))

	config, err := abi.Pack(getReserveConfigFn.Outputs(), []any{big.NewInt(500), true, false, true, false})
	require.NoError(t, err)
	c, err := DecodeGetReserveConfig(config)
	require.NoError(t, err)
	require.Equal(t, "500 true false true false", fmt.Sprint(c.CollateralRisk, c.Paused, c.Frozen, c.Borrowable, c.ReceiveSharesEnabled))

	dynamic, err := abi.Pack(getDynamicReserveConfigFn.Outputs(), []any{uint16(8_000), uint32(10_500), uint16(1_000)})
	require.NoError(t, err)
	d, err := DecodeGetDynamicReserveConfig(dynamic)
	require.NoError(t, err)
	require.Equal(t, NewDynamicReserveConfig(8_000, 10_500, 1_000), d)

	liquidation, err := abi.Pack(getLiquidationConfigFn.Outputs(), []any{big.NewInt(1_050_000_000_000_000_000), uint64(950_000_000_000_000_000), uint16(9_000)})
	require.NoError(t, err)
	l, err := DecodeGetLiquidationConfig(liquidation)
	require.NoError(t, err)
	require.Equal(t, "1050000000000000000 950000000000000000 9000", fmt.Sprint(l.TargetHealthFactor, l.HealthFactorForMaxBonus, l.LiquidationBonusFactor))

	account, err := abi.Pack(getUserAccountDataFn.Outputs(), []any{big.NewInt(1), big.NewInt(2), ops.MaxUint(256), big.NewInt(4), big.NewInt(5), big.NewInt(6), big.NewInt(7)})
	require.NoError(t, err)
	a, err := DecodeGetUserAccountData(account)
	require.NoError(t, err)
	require.Equal(t, fmt.Sprint(1, 2, ops.MaxUint(256), 4, 5, 6, 7), fmt.Sprint(a.RiskPremium, a.AvgCollateralFactor, a.HealthFactor, a.TotalCollateralValue, a.TotalDebtValueRay, a.ActiveCollateralCount, a.BorrowCount))

	debt, err := abi.Pack(getUserDebtFn.Outputs(), big.NewInt(11), big.NewInt(12))
	require.NoError(t, err)
	ud, err := DecodeGetUserDebt(debt)
	require.NoError(t, err)
	require.Equal(t, "11 12", fmt.Sprint(ud.Drawn, ud.Premium))
	rd, err := DecodeGetReserveDebt(debt)
	require.NoError(t, err)
	require.Equal(t, "11 12", fmt.Sprint(rd.Drawn, rd.Premium))

	status, err := abi.Pack(getUserReserveStatusFn.Outputs(), true, false)
	require.NoError(t, err)
	s, err := DecodeGetUserReserveStatus(status)
	require.NoError(t, err)
	require.Equal(t, NewUserReserveStatus(true, false), s)

	for name, decode := range map[string]func([]byte) (any, error){
		"decodeGetReserveConfig":        func(b []byte) (any, error) { return DecodeGetReserveConfig(b) },
		"decodeGetDynamicReserveConfig": func(b []byte) (any, error) { return DecodeGetDynamicReserveConfig(b) },
		"decodeGetLiquidationConfig":    func(b []byte) (any, error) { return DecodeGetLiquidationConfig(b) },
		"decodeGetUserAccountData":      func(b []byte) (any, error) { return DecodeGetUserAccountData(b) },
		"decodeGetUserPosition":         func(b []byte) (any, error) { return DecodeGetUserPosition(b) },
		"decodeGetUserDebt":             func(b []byte) (any, error) { return DecodeGetUserDebt(b) },
		"decodeGetReserveDebt":          func(b []byte) (any, error) { return DecodeGetReserveDebt(b) },
		"decodeGetUserReserveStatus":    func(b []byte) (any, error) { return DecodeGetUserReserveStatus(b) },
	} {
		_, err := decode([]byte{0x01})
		require.ErrorContains(t, err, "aavev4: "+name+": ", name)
	}

	flag := append([]byte{}, status...)
	flag[31] = 0x02
	_, err = DecodeGetUserReserveStatus(flag)
	require.Error(t, err)
	narrow := append([]byte{}, dynamic...)
	narrow[29] = 0x01
	_, err = DecodeGetDynamicReserveConfig(narrow)
	require.ErrorIs(t, err, abi.ErrIntegerOutOfRange)
}

func TestSpokeErrorSelectors(t *testing.T) {
	for _, tc := range []struct {
		name     string
		abiErr   *abi.Error
		sentinel error
		want     string
	}{
		{"AccessManagedInvalidAuthority", errAccessManagedInvalidAuthority, ErrAccessManagedInvalidAuthority, "0xc2f31e5e"},
		{"AccessManagedRequiredDelay", errAccessManagedRequiredDelay, ErrAccessManagedRequiredDelay, "0xaf77169d"},
		{"AccessManagedUnauthorized", errAccessManagedUnauthorized, ErrAccessManagedUnauthorized, "0x068ca9d8"},
		{"AssetNotListed", errAssetNotListed, ErrAssetNotListed, "0xb77e1e0f"},
		{"CannotReceiveShares", errCannotReceiveShares, ErrCannotReceiveShares, "0x861a96d6"},
		{"DynamicConfigKeyUninitialized", errDynamicConfigKeyUninitialized, ErrDynamicConfigKeyUninitialized, "0x17e5b997"},
		{"HealthFactorBelowThreshold", errHealthFactorBelowThreshold, ErrHealthFactorBelowThreshold, "0x851aedc1"},
		{"HealthFactorNotBelowThreshold", errHealthFactorNotBelowThreshold, ErrHealthFactorNotBelowThreshold, "0x930bb771"},
		{"InvalidAccountNonce", errInvalidAccountNonce, ErrInvalidAccountNonce, "0x752d88c0"},
		{"InvalidAddress", errInvalidAddress, ErrInvalidAddress, "0xe6c4247b"},
		{"InvalidAssetDecimals", errInvalidAssetDecimals, ErrInvalidAssetDecimals, "0xe2364765"},
		{"InvalidAssetId", errInvalidAssetId, ErrInvalidAssetId, "0xfafca5a0"},
		{"InvalidCollateralFactor", errInvalidCollateralFactor, ErrInvalidCollateralFactor, "0xbc8b2b40"},
		{"InvalidCollateralFactorAndMaxLiquidationBonus", errInvalidCollateralFactorAndMaxLiquidationBonus, ErrInvalidCollateralFactorAndMaxLiquidationBonus, "0xcf8e83b1"},
		{"InvalidCollateralRisk", errInvalidCollateralRisk, ErrInvalidCollateralRisk, "0xc0534e95"},
		{"InvalidDebtToCover", errInvalidDebtToCover, ErrInvalidDebtToCover, "0x411dcff5"},
		{"InvalidLiquidationConfig", errInvalidLiquidationConfig, ErrInvalidLiquidationConfig, "0xa3f02e7f"},
		{"InvalidLiquidationFee", errInvalidLiquidationFee, ErrInvalidLiquidationFee, "0x16535458"},
		{"InvalidMaxUserReservesLimit", errInvalidMaxUserReservesLimit, ErrInvalidMaxUserReservesLimit, "0xbdf3f563"},
		{"InvalidOracleDecimals", errInvalidOracleDecimals, ErrInvalidOracleDecimals, "0x38bebeba"},
		{"InvalidSignature", errInvalidSignature, ErrInvalidSignature, "0x8baa579f"},
		{"MaximumDynamicConfigKeyReached", errMaximumDynamicConfigKeyReached, ErrMaximumDynamicConfigKeyReached, "0x8affb4f4"},
		{"MaximumUserReservesExceeded", errMaximumUserReservesExceeded, ErrMaximumUserReservesExceeded, "0x0f04df18"},
		{"MustNotLeaveDust", errMustNotLeaveDust, ErrMustNotLeaveDust, "0xb629b0e4"},
		{"ReserveExists", errReserveExists, ErrReserveExists, "0xe71301f8"},
		{"ReserveFrozen", errReserveFrozen, ErrReserveFrozen, "0x6d305815"},
		{"ReserveNotBorrowable", errReserveNotBorrowable, ErrReserveNotBorrowable, "0xaac43c92"},
		{"ReserveNotBorrowed", errReserveNotBorrowed, ErrReserveNotBorrowed, "0x7b55ea4a"},
		{"ReserveNotEnabledAsCollateral", errReserveNotEnabledAsCollateral, ErrReserveNotEnabledAsCollateral, "0x95aaa7c8"},
		{"ReserveNotListed", errReserveNotListed, ErrReserveNotListed, "0x2e5d6bb4"},
		{"ReserveNotSupplied", errReserveNotSupplied, ErrReserveNotSupplied, "0xe2fadb09"},
		{"ReservePaused", errReservePaused, ErrReservePaused, "0xd37f5f1c"},
		{"SelfLiquidation", errSelfLiquidation, ErrSelfLiquidation, "0x44511af1"},
		{"Unauthorized", errUnauthorized, ErrUnauthorized, "0x82b42900"},
		{"AddCapExceeded", errAddCapExceeded, ErrAddCapExceeded, "0xde3fc6ae"},
		{"DrawCapExceeded", errDrawCapExceeded, ErrDrawCapExceeded, "0x3ad30dd0"},
		{"InsufficientLiquidity", errInsufficientLiquidity, ErrInsufficientLiquidity, "0xc730333f"},
		{"InsufficientTransferred", errInsufficientTransferred, ErrInsufficientTransferred, "0x80561eeb"},
		{"InvalidAmount", errInvalidAmount, ErrInvalidAmount, "0x2c5211c6"},
		{"InvalidInterestRateStrategy", errInvalidInterestRateStrategy, ErrInvalidInterestRateStrategy, "0x38ad7932"},
		{"InvalidLiquidityFee", errInvalidLiquidityFee, ErrInvalidLiquidityFee, "0xe15e46cb"},
		{"InvalidPremiumChange", errInvalidPremiumChange, ErrInvalidPremiumChange, "0xa664e075"},
		{"InvalidReinvestmentController", errInvalidReinvestmentController, ErrInvalidReinvestmentController, "0x91eaafa1"},
		{"InvalidShares", errInvalidShares, ErrInvalidShares, "0x6edcc523"},
		{"OnlyReinvestmentController", errOnlyReinvestmentController, ErrOnlyReinvestmentController, "0x3c6b7746"},
		{"SpokeAlreadyListed", errSpokeAlreadyListed, ErrSpokeAlreadyListed, "0x04c94583"},
		{"SpokeHalted", errSpokeHalted, ErrSpokeHalted, "0x9db9b355"},
		{"SpokeNotActive", errSpokeNotActive, ErrSpokeNotActive, "0xe86fa032"},
		{"SpokeNotListed", errSpokeNotListed, ErrSpokeNotListed, "0xaa1b05f0"},
		{"SurplusDrawnDeficitReported", errSurplusDrawnDeficitReported, ErrSurplusDrawnDeficitReported, "0x04ddd91f"},
		{"SurplusDrawnRestored", errSurplusDrawnRestored, ErrSurplusDrawnRestored, "0x4bd9e476"},
		{"SurplusPremiumRayDeficitReported", errSurplusPremiumRayDeficitReported, ErrSurplusPremiumRayDeficitReported, "0x37f3f9b7"},
		{"SurplusPremiumRayRestored", errSurplusPremiumRayRestored, ErrSurplusPremiumRayRestored, "0xdc868246"},
		{"UnderlyingAlreadyListed", errUnderlyingAlreadyListed, ErrUnderlyingAlreadyListed, "0x603c058b"},
	} {
		sel := tc.abiErr.Selector()
		require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(sel[:]), tc.name)
		require.ErrorIs(t, DecodeError(sel[:]), tc.sentinel, tc.name)
	}
	require.Len(t, revertErrors, 70)
}

func TestSpokeDecodeErrorFallsBackToUnknown(t *testing.T) {
	reason, err := abi.Pack(abi.NewTypes(abi.String), "SafeERC20: low-level call failed")
	require.NoError(t, err)
	revert := append([]byte{0x08, 0xc3, 0x79, 0xa0}, reason...)

	for _, tc := range []struct {
		name string
		data []byte
		want string
	}{
		{"empty", nil, "unknown revert: 0x"},
		{"short", []byte{0x82, 0xb4}, "unknown revert: 0x82b4"},
		{"unknown selector", []byte{0xde, 0xad, 0xbe, 0xef}, "unknown revert: 0xdeadbeef"},
		{"reason", revert, "unknown revert: SafeERC20: low-level call failed"},
	} {
		err := DecodeError(tc.data)
		require.ErrorIs(t, err, ErrUnknown, tc.name)
		require.EqualError(t, err, tc.want, tc.name)
	}
}

func TestSpokeMapRevertError(t *testing.T) {
	notListed := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x2e5d6bb4"`)}
	err := MapRevertError(fmt.Errorf("rpc: eth_call: %w", notListed))
	require.ErrorIs(t, err, ErrReserveNotListed)
	var rpcErr *rpc.ResponseError
	require.ErrorAs(t, err, &rpcErr)

	dial := errors.New("dial tcp: connection refused")
	require.Same(t, dial, MapRevertError(dial))
	require.Nil(t, MapRevertError(nil))

	noData := &rpc.ResponseError{Code: -32000, Message: "header not found"}
	require.Same(t, error(noData), MapRevertError(noData))
}

func TestSpokeEventTopics(t *testing.T) {
	for _, tc := range []struct {
		name   string
		event  *abi.Event
		want   string
		topics int
	}{
		{"Supply", supplyEvent, "0xd986db228cb1fe8392c5f45ff5f2c639b7db6cbd9ca7d1fe70b2de90c2c8c961", 4},
		{"Withdraw", withdrawEvent, "0xfe7813e2866053d5c3938554e517b554fce6666a6561bed9eaa7419b29fa9b68", 4},
		{"Borrow", borrowEvent, "0xef18174796a5d2f91d51dc5e907a4d7867bbd6e800f6225168e0453d581d0dcd", 4},
		{"Repay", repayEvent, "0xd765a0263e8a360da8dd4fdb8c0dc5553adec12a96f29a462cdb45e5bea407dd", 4},
		{"SetUsingAsCollateral", setUsingAsCollateralEvent, "0x4763df430bc5274807f8ab4ce0734e7898513638418d6eec0c5285ef85f7f51f", 4},
		{"SetUserPositionManager", setUserPositionManagerEvent, "0x413bea992b9956f4f10f6c819bf7a6c8ed5baa119a2901fe221ae03171d52277", 3},
		{"LiquidationCall", liquidationCallEvent, "0x2a1f12d996f530f89d8038aa293f9fde81cac44b6dfd6225e3358d09b78a4a37", 4},
	} {
		topic, ok := tc.event.Topic0()
		require.True(t, ok, tc.name)
		require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(topic[:]), tc.name)
		require.Equal(t, tc.topics, tc.event.TopicCount(), tc.name)
	}
}

func TestSpokeDecodeActionResults(t *testing.T) {
	data, err := abi.Pack(supplyFn.Outputs(), big.NewInt(999_999_999_999_999_999), big.NewInt(1_000_000_000_000_000_000))
	require.NoError(t, err)

	for name, decode := range map[string]func([]byte) (*ActionResult, error){
		"decodeSupply":   DecodeSupply,
		"decodeWithdraw": DecodeWithdraw,
		"decodeBorrow":   DecodeBorrow,
		"decodeRepay":    DecodeRepay,
	} {
		r, err := decode(data)
		require.NoError(t, err, name)
		require.Equal(t, "999999999999999999 1000000000000000000", fmt.Sprint(r.Shares, r.Amount), name)
		_, err = decode(data[:63])
		require.ErrorContains(t, err, "aavev4: "+name+": ", name)
	}

	_, err = EncodeSupply(big.NewInt(-1), big.NewInt(1), types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52"))
	require.ErrorIs(t, err, abi.ErrIntegerOutOfRange)
	require.ErrorContains(t, err, "aavev4: encodeSupply: ")
}

func TestIntentConsumerSelectors(t *testing.T) {
	for _, tc := range []struct {
		name string
		fn   *abi.Function
		want string
	}{
		{"domainSeparatorFn", domainSeparatorFn, "0x3644e515"},
		{"noncesFn", noncesFn, "0xbef37613"},
		{"useNonceFn", useNonceFn, "0xd86b407f"},
		{"setUserPositionManagersTypehashFn", setUserPositionManagersTypehashFn, "0xf6acf369"},
		{"setUserPositionManagersWithSigFn", setUserPositionManagersWithSigFn, "0x03ed05c1"},
	} {
		sel := tc.fn.Selector()
		require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(sel[:]), tc.name)
	}
}

func TestIntentConsumerCalldata(t *testing.T) {
	spoke := types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	gateway := types.MustNewAddressFromHex("0x6E3B91A951DA9b515a5E98F0c7D210a697382e7F")
	nonce, err := PackKeyNonce(big.NewInt(5), 3)
	require.NoError(t, err)
	sig, err := encoding.Hex.Decode("0x" + strings.Repeat("ab", 65))
	require.NoError(t, err)

	require.Equal(t, "0x3644e515", encoding.Hex.EncodePrefixed(EncodeDomainSeparator()))
	require.Equal(t, "0xf6acf369", encoding.Hex.EncodePrefixed(EncodeSetUserPositionManagersTypehash()))

	data, err := EncodeNonces(user, big.NewInt(5))
	require.NoError(t, err)
	require.Equal(t, "0xbef37613000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d520000000000000000000000000000000000000000000000000000000000000005", encoding.Hex.EncodePrefixed(data))
	_, err = EncodeNonces(user, new(big.Int).Lsh(big.NewInt(1), 192))
	require.ErrorIs(t, err, abi.ErrIntegerOutOfRange)
	require.ErrorContains(t, err, "aavev4: encodeNonces: ")

	data, err = EncodeUseNonce(big.NewInt(5))
	require.NoError(t, err)
	require.Equal(t, "0xd86b407f0000000000000000000000000000000000000000000000000000000000000005", encoding.Hex.EncodePrefixed(data))
	_, err = EncodeUseNonce(big.NewInt(-1))
	require.ErrorIs(t, err, abi.ErrIntegerOutOfRange)
	require.ErrorContains(t, err, "aavev4: encodeUseNonce: ")

	params := NewSetUserPositionManagersIntent(user, []*PositionManagerUpdate{NewPositionManagerUpdate(gateway, true), NewPositionManagerUpdate(spoke, false)}, nonce, big.NewInt(1_800_000_000))
	data, err = EncodeSetUserPositionManagersWithSig(params, sig)
	require.NoError(t, err)
	require.Equal(t, "0x03ed05c1"+
		"0000000000000000000000000000000000000000000000000000000000000040"+
		"0000000000000000000000000000000000000000000000000000000000000160"+
		"000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d52"+
		"0000000000000000000000000000000000000000000000000000000000000080"+
		"0000000000000000000000000000000000000000000000050000000000000003"+
		"000000000000000000000000000000000000000000000000000000006b49d200"+
		"0000000000000000000000000000000000000000000000000000000000000002"+
		"0000000000000000000000006e3b91a951da9b515a5e98f0c7d210a697382e7f"+
		"0000000000000000000000000000000000000000000000000000000000000001"+
		"00000000000000000000000094e7a5dcbe816e498b89ab752661904e2f56c485"+
		"0000000000000000000000000000000000000000000000000000000000000000"+
		"0000000000000000000000000000000000000000000000000000000000000041"+
		strings.Repeat("ab", 65)+strings.Repeat("00", 31), encoding.Hex.EncodePrefixed(data))

	_, err = EncodeSetUserPositionManagersWithSig(nil, sig)
	require.EqualError(t, err, "aavev4: encodeSetUserPositionManagersWithSig: params are nil")
	_, err = EncodeSetUserPositionManagersWithSig(NewSetUserPositionManagersIntent(user, []*PositionManagerUpdate{nil}, nonce, big.NewInt(1)), sig)
	require.EqualError(t, err, "aavev4: encodeSetUserPositionManagersWithSig: update is nil")
}

func TestIntentConsumerDecodeResults(t *testing.T) {
	word, err := encoding.Hex.Decode("0x0827743ae0ea5f18b91b4e7825e1e7b0ea9c936a1dbb0759f610f64b2c8139de")
	require.NoError(t, err)
	domain, err := DecodeDomainSeparator(word)
	require.NoError(t, err)
	require.Equal(t, "0x0827743ae0ea5f18b91b4e7825e1e7b0ea9c936a1dbb0759f610f64b2c8139de", domain.String())
	typehash, err := DecodeTypehash(word)
	require.NoError(t, err)
	require.True(t, typehash.Equal(domain))

	nonce, err := abi.Pack(abi.NewTypes(abi.Uint256), new(big.Int).Lsh(big.NewInt(5), 64))
	require.NoError(t, err)
	out, err := DecodeNonces(nonce)
	require.NoError(t, err)
	require.Equal(t, "92233720368547758080", out.String())

	_, err = DecodeDomainSeparator(word[:31])
	require.ErrorContains(t, err, "aavev4: decodeDomainSeparator: ")
	_, err = DecodeTypehash(nil)
	require.ErrorContains(t, err, "aavev4: decodeTypehash: ")
	_, err = DecodeNonces([]byte{1})
	require.ErrorContains(t, err, "aavev4: decodeNonces: ")
}
