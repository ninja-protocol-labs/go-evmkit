package v3

import (
	"bytes"
	"encoding/json/v2"
	"errors"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

// reserveDataLegacyTuple mirrors DataTypes.ReserveDataLegacy, where configuration is the one-word ReserveConfigurationMap.
var reserveDataLegacyTuple = abi.Tuple(
	abi.Tuple(abi.Uint256),
	abi.Uint128,
	abi.Uint128,
	abi.Uint128,
	abi.Uint128,
	abi.Uint128,
	abi.Uint40,
	abi.Uint16,
	abi.Address,
	abi.Address,
	abi.Address,
	abi.Address,
	abi.Uint128,
	abi.Uint128,
	abi.Uint128,
)

// Function signatures from IPool.
var (
	supplyFn                        = abi.NewFunction("supply", abi.NewTypes(abi.Address, abi.Uint256, abi.Address, abi.Uint16), nil)
	withdrawFn                      = abi.NewFunction("withdraw", abi.NewTypes(abi.Address, abi.Uint256, abi.Address), abi.NewTypes(abi.Uint256))
	borrowFn                        = abi.NewFunction("borrow", abi.NewTypes(abi.Address, abi.Uint256, abi.Uint256, abi.Uint16, abi.Address), nil)
	repayFn                         = abi.NewFunction("repay", abi.NewTypes(abi.Address, abi.Uint256, abi.Uint256, abi.Address), abi.NewTypes(abi.Uint256))
	supplyWithPermitFn              = abi.NewFunction("supplyWithPermit", abi.NewTypes(abi.Address, abi.Uint256, abi.Address, abi.Uint16, abi.Uint256, abi.Uint8, abi.Bytes32, abi.Bytes32), nil)
	repayWithPermitFn               = abi.NewFunction("repayWithPermit", abi.NewTypes(abi.Address, abi.Uint256, abi.Uint256, abi.Address, abi.Uint256, abi.Uint8, abi.Bytes32, abi.Bytes32), abi.NewTypes(abi.Uint256))
	repayWithATokensFn              = abi.NewFunction("repayWithATokens", abi.NewTypes(abi.Address, abi.Uint256, abi.Uint256), abi.NewTypes(abi.Uint256))
	setUserUseReserveAsCollateralFn = abi.NewFunction("setUserUseReserveAsCollateral", abi.NewTypes(abi.Address, abi.Bool), nil)
	getUserAccountDataFn            = abi.NewFunction("getUserAccountData", abi.NewTypes(abi.Address), abi.NewTypes(abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256))
	getReserveDataFn                = abi.NewFunction("getReserveData", abi.NewTypes(abi.Address), abi.NewTypes(reserveDataLegacyTuple))
	getReservesListFn               = abi.NewFunction("getReservesList", nil, abi.NewTypes(abi.Slice(abi.Address)))
	getReserveAddressByIDFn         = abi.NewFunction("getReserveAddressById", abi.NewTypes(abi.Uint16), abi.NewTypes(abi.Address))
	addressesProviderFn             = abi.NewFunction("ADDRESSES_PROVIDER", nil, abi.NewTypes(abi.Address))
	getConfigurationFn              = abi.NewFunction("getConfiguration", abi.NewTypes(abi.Address), abi.NewTypes(abi.Uint256))
	getUserConfigurationFn          = abi.NewFunction("getUserConfiguration", abi.NewTypes(abi.Address), abi.NewTypes(abi.Uint256))
	getUserEModeFn                  = abi.NewFunction("getUserEMode", abi.NewTypes(abi.Address), abi.NewTypes(abi.Uint256))
	getReserveNormalizedIncomeFn    = abi.NewFunction("getReserveNormalizedIncome", abi.NewTypes(abi.Address), abi.NewTypes(abi.Uint256))
	getReserveNormalizedDebtFn      = abi.NewFunction("getReserveNormalizedVariableDebt", abi.NewTypes(abi.Address), abi.NewTypes(abi.Uint256))
	poolRevisionFn                  = abi.NewFunction("POOL_REVISION", nil, abi.NewTypes(abi.Uint256))
)

// eMode and position manager functions from IPool.
var (
	getEModeCategoryDataFn                    = abi.NewFunction("getEModeCategoryData", abi.NewTypes(abi.Uint8), abi.NewTypes(abi.Tuple(abi.Uint16, abi.Uint16, abi.Uint16, abi.Address, abi.String)))
	getEModeCategoryCollateralConfigFn        = abi.NewFunction("getEModeCategoryCollateralConfig", abi.NewTypes(abi.Uint8), abi.NewTypes(abi.Tuple(abi.Uint16, abi.Uint16, abi.Uint16)))
	getEModeCategoryLabelFn                   = abi.NewFunction("getEModeCategoryLabel", abi.NewTypes(abi.Uint8), abi.NewTypes(abi.String))
	getEModeCategoryCollateralBitmapFn        = abi.NewFunction("getEModeCategoryCollateralBitmap", abi.NewTypes(abi.Uint8), abi.NewTypes(abi.Uint128))
	getEModeCategoryBorrowableBitmapFn        = abi.NewFunction("getEModeCategoryBorrowableBitmap", abi.NewTypes(abi.Uint8), abi.NewTypes(abi.Uint128))
	getEModeCategoryLtvzeroBitmapFn           = abi.NewFunction("getEModeCategoryLtvzeroBitmap", abi.NewTypes(abi.Uint8), abi.NewTypes(abi.Uint128))
	getIsEModeCategoryIsolatedFn              = abi.NewFunction("getIsEModeCategoryIsolated", abi.NewTypes(abi.Uint8), abi.NewTypes(abi.Bool))
	setUserEModeFn                            = abi.NewFunction("setUserEMode", abi.NewTypes(abi.Uint8), nil)
	setUserEModeOnBehalfOfFn                  = abi.NewFunction("setUserEModeOnBehalfOf", abi.NewTypes(abi.Uint8, abi.Address), nil)
	setUserUseReserveAsCollateralOnBehalfOfFn = abi.NewFunction("setUserUseReserveAsCollateralOnBehalfOf", abi.NewTypes(abi.Address, abi.Bool, abi.Address), nil)
	approvePositionManagerFn                  = abi.NewFunction("approvePositionManager", abi.NewTypes(abi.Address, abi.Bool), nil)
	renouncePositionManagerRoleFn             = abi.NewFunction("renouncePositionManagerRole", abi.NewTypes(abi.Address), nil)
	isApprovedPositionManagerFn               = abi.NewFunction("isApprovedPositionManager", abi.NewTypes(abi.Address, abi.Address), abi.NewTypes(abi.Bool))
)

// eMode and position manager events from IPool.
var (
	userEModeSetEvent = abi.NewEvent("UserEModeSet", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint8},
	}, false)
	positionManagerApprovedEvent = abi.NewEvent("PositionManagerApproved", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address, Indexed: true},
	}, false)
	positionManagerRevokedEvent = abi.NewEvent("PositionManagerRevoked", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address, Indexed: true},
	}, false)
)

// Events from IPool.
var (
	supplyEvent = abi.NewEvent("Supply", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint256},
		{Type: abi.Uint16, Indexed: true},
	}, false)
	withdrawEvent = abi.NewEvent("Withdraw", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint256},
	}, false)
	borrowEvent = abi.NewEvent("Borrow", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint256},
		{Type: abi.Uint8},
		{Type: abi.Uint256},
		{Type: abi.Uint16, Indexed: true},
	}, false)
	repayEvent = abi.NewEvent("Repay", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint256},
		{Type: abi.Bool},
	}, false)
	liquidationCallEvent = abi.NewEvent("LiquidationCall", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
		{Type: abi.Address},
		{Type: abi.Bool},
	}, false)
	reserveUsedAsCollateralEnabledEvent = abi.NewEvent("ReserveUsedAsCollateralEnabled", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address, Indexed: true},
	}, false)
	reserveUsedAsCollateralDisabledEvent = abi.NewEvent("ReserveUsedAsCollateralDisabled", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address, Indexed: true},
	}, false)
)

// Custom errors from Errors.sol at V3.8, then those only v3.6 deployments still revert with.
var (
	errCallerNotPoolAdmin                        = abi.NewError("CallerNotPoolAdmin", abi.NewTypes())
	errCallerNotPoolOrEmergencyAdmin             = abi.NewError("CallerNotPoolOrEmergencyAdmin", abi.NewTypes())
	errCallerNotRiskOrPoolAdmin                  = abi.NewError("CallerNotRiskOrPoolAdmin", abi.NewTypes())
	errCallerNotAssetListingOrPoolAdmin          = abi.NewError("CallerNotAssetListingOrPoolAdmin", abi.NewTypes())
	errAddressesProviderNotRegistered            = abi.NewError("AddressesProviderNotRegistered", abi.NewTypes())
	errInvalidAddressesProviderId                = abi.NewError("InvalidAddressesProviderId", abi.NewTypes())
	errNotContract                               = abi.NewError("NotContract", abi.NewTypes())
	errCallerNotPoolConfigurator                 = abi.NewError("CallerNotPoolConfigurator", abi.NewTypes())
	errCallerNotAToken                           = abi.NewError("CallerNotAToken", abi.NewTypes())
	errInvalidAddressesProvider                  = abi.NewError("InvalidAddressesProvider", abi.NewTypes())
	errInvalidFlashloanExecutorReturn            = abi.NewError("InvalidFlashloanExecutorReturn", abi.NewTypes())
	errReserveAlreadyAdded                       = abi.NewError("ReserveAlreadyAdded", abi.NewTypes())
	errNoMoreReservesAllowed                     = abi.NewError("NoMoreReservesAllowed", abi.NewTypes())
	errEModeCategoryReserved                     = abi.NewError("EModeCategoryReserved", abi.NewTypes())
	errReserveLiquidityNotZero                   = abi.NewError("ReserveLiquidityNotZero", abi.NewTypes())
	errFlashloanPremiumInvalid                   = abi.NewError("FlashloanPremiumInvalid", abi.NewTypes())
	errInvalidReserveParams                      = abi.NewError("InvalidReserveParams", abi.NewTypes())
	errInvalidEmodeCategoryParams                = abi.NewError("InvalidEmodeCategoryParams", abi.NewTypes())
	errCallerMustBePool                          = abi.NewError("CallerMustBePool", abi.NewTypes())
	errInvalidMintAmount                         = abi.NewError("InvalidMintAmount", abi.NewTypes())
	errInvalidBurnAmount                         = abi.NewError("InvalidBurnAmount", abi.NewTypes())
	errInvalidAmount                             = abi.NewError("InvalidAmount", abi.NewTypes())
	errReserveInactive                           = abi.NewError("ReserveInactive", abi.NewTypes())
	errReserveFrozen                             = abi.NewError("ReserveFrozen", abi.NewTypes())
	errReservePaused                             = abi.NewError("ReservePaused", abi.NewTypes())
	errBorrowingNotEnabled                       = abi.NewError("BorrowingNotEnabled", abi.NewTypes())
	errNotEnoughAvailableUserBalance             = abi.NewError("NotEnoughAvailableUserBalance", abi.NewTypes())
	errInvalidInterestRateModeSelected           = abi.NewError("InvalidInterestRateModeSelected", abi.NewTypes())
	errHealthFactorLowerThanLiquidationThreshold = abi.NewError("HealthFactorLowerThanLiquidationThreshold", abi.NewTypes())
	errCollateralCannotCoverNewBorrow            = abi.NewError("CollateralCannotCoverNewBorrow", abi.NewTypes())
	errNoDebtOfSelectedType                      = abi.NewError("NoDebtOfSelectedType", abi.NewTypes())
	errNoExplicitAmountToRepayOnBehalf           = abi.NewError("NoExplicitAmountToRepayOnBehalf", abi.NewTypes())
	errUnderlyingBalanceZero                     = abi.NewError("UnderlyingBalanceZero", abi.NewTypes())
	errHealthFactorNotBelowThreshold             = abi.NewError("HealthFactorNotBelowThreshold", abi.NewTypes())
	errCollateralCannotBeLiquidated              = abi.NewError("CollateralCannotBeLiquidated", abi.NewTypes())
	errSpecifiedCurrencyNotBorrowedByUser        = abi.NewError("SpecifiedCurrencyNotBorrowedByUser", abi.NewTypes())
	errInconsistentFlashloanParams               = abi.NewError("InconsistentFlashloanParams", abi.NewTypes())
	errBorrowCapExceeded                         = abi.NewError("BorrowCapExceeded", abi.NewTypes())
	errSupplyCapExceeded                         = abi.NewError("SupplyCapExceeded", abi.NewTypes())
	errLtvValidationFailed                       = abi.NewError("LtvValidationFailed", abi.NewTypes())
	errInconsistentEModeCategory                 = abi.NewError("InconsistentEModeCategory", abi.NewTypes())
	errReserveAlreadyInitialized                 = abi.NewError("ReserveAlreadyInitialized", abi.NewTypes())
	errUserHasAssetWithZeroLtv                   = abi.NewError("UserHasAssetWithZeroLtv", abi.NewTypes())
	errInvalidLtv                                = abi.NewError("InvalidLtv", abi.NewTypes())
	errInvalidLiquidationThreshold               = abi.NewError("InvalidLiquidationThreshold", abi.NewTypes())
	errInvalidLiquidationBonus                   = abi.NewError("InvalidLiquidationBonus", abi.NewTypes())
	errInvalidDecimals                           = abi.NewError("InvalidDecimals", abi.NewTypes())
	errInvalidReserveFactor                      = abi.NewError("InvalidReserveFactor", abi.NewTypes())
	errInvalidBorrowCap                          = abi.NewError("InvalidBorrowCap", abi.NewTypes())
	errInvalidSupplyCap                          = abi.NewError("InvalidSupplyCap", abi.NewTypes())
	errInvalidLiquidationProtocolFee             = abi.NewError("InvalidLiquidationProtocolFee", abi.NewTypes())
	errInvalidReserveIndex                       = abi.NewError("InvalidReserveIndex", abi.NewTypes())
	errAclAdminCannotBeZero                      = abi.NewError("AclAdminCannotBeZero", abi.NewTypes())
	errInconsistentParamsLength                  = abi.NewError("InconsistentParamsLength", abi.NewTypes())
	errZeroAddressNotValid                       = abi.NewError("ZeroAddressNotValid", abi.NewTypes())
	errInvalidExpiration                         = abi.NewError("InvalidExpiration", abi.NewTypes())
	errInvalidSignature                          = abi.NewError("InvalidSignature", abi.NewTypes())
	errOperationNotSupported                     = abi.NewError("OperationNotSupported", abi.NewTypes())
	errAssetNotListed                            = abi.NewError("AssetNotListed", abi.NewTypes())
	errInvalidOptimalUsageRatio                  = abi.NewError("InvalidOptimalUsageRatio", abi.NewTypes())
	errUnderlyingCannotBeRescued                 = abi.NewError("UnderlyingCannotBeRescued", abi.NewTypes())
	errAddressesProviderAlreadyAdded             = abi.NewError("AddressesProviderAlreadyAdded", abi.NewTypes())
	errPoolAddressesDoNotMatch                   = abi.NewError("PoolAddressesDoNotMatch", abi.NewTypes())
	errReserveDebtNotZero                        = abi.NewError("ReserveDebtNotZero", abi.NewTypes())
	errFlashloanDisabled                         = abi.NewError("FlashloanDisabled", abi.NewTypes())
	errInvalidMaxRate                            = abi.NewError("InvalidMaxRate", abi.NewTypes())
	errWithdrawToAToken                          = abi.NewError("WithdrawToAToken", abi.NewTypes())
	errSupplyToAToken                            = abi.NewError("SupplyToAToken", abi.NewTypes())
	errSlope2MustBeGteSlope1                     = abi.NewError("Slope2MustBeGteSlope1", abi.NewTypes())
	errCallerNotRiskOrPoolOrEmergencyAdmin       = abi.NewError("CallerNotRiskOrPoolOrEmergencyAdmin", abi.NewTypes())
	errLiquidationGraceSentinelCheckFailed       = abi.NewError("LiquidationGraceSentinelCheckFailed", abi.NewTypes())
	errInvalidGracePeriod                        = abi.NewError("InvalidGracePeriod", abi.NewTypes())
	errInvalidFreezeState                        = abi.NewError("InvalidFreezeState", abi.NewTypes())
	errInvalidLtvzeroState                       = abi.NewError("InvalidLtvzeroState", abi.NewTypes())
	errNotBorrowableInEMode                      = abi.NewError("NotBorrowableInEMode", abi.NewTypes())
	errCallerNotUmbrella                         = abi.NewError("CallerNotUmbrella", abi.NewTypes())
	errReserveNotInDeficit                       = abi.NewError("ReserveNotInDeficit", abi.NewTypes())
	errMustNotLeaveDust                          = abi.NewError("MustNotLeaveDust", abi.NewTypes())
	errUserCannotHaveDebt                        = abi.NewError("UserCannotHaveDebt", abi.NewTypes())
	errSelfLiquidation                           = abi.NewError("SelfLiquidation", abi.NewTypes())
	errCallerNotPositionManager                  = abi.NewError("CallerNotPositionManager", abi.NewTypes())
	errInvalidCollateralInEmode                  = abi.NewError("InvalidCollateralInEmode", abi.NewTypes(abi.Address, abi.Uint256))
	errInvalidDebtInEmode                        = abi.NewError("InvalidDebtInEmode", abi.NewTypes(abi.Address, abi.Uint256))
	errMustBeEmodeCollateral                     = abi.NewError("MustBeEmodeCollateral", abi.NewTypes(abi.Address, abi.Uint256))

	errDebtCeilingExceeded              = abi.NewError("DebtCeilingExceeded", abi.NewTypes())
	errUnderlyingClaimableRightsNotZero = abi.NewError("UnderlyingClaimableRightsNotZero", abi.NewTypes())
	errVariableDebtSupplyNotZero        = abi.NewError("VariableDebtSupplyNotZero", abi.NewTypes())
	errPriceOracleSentinelCheckFailed   = abi.NewError("PriceOracleSentinelCheckFailed", abi.NewTypes())
	errAssetNotBorrowableInIsolation    = abi.NewError("AssetNotBorrowableInIsolation", abi.NewTypes())
	errUserInIsolationModeOrLtvZero     = abi.NewError("UserInIsolationModeOrLtvZero", abi.NewTypes())
	errInvalidDebtCeiling               = abi.NewError("InvalidDebtCeiling", abi.NewTypes())
	errDebtCeilingNotZero               = abi.NewError("DebtCeilingNotZero", abi.NewTypes())
	errSiloedBorrowingViolation         = abi.NewError("SiloedBorrowingViolation", abi.NewTypes())
	errCollateralBalanceIsZero          = abi.NewError("CollateralBalanceIsZero", abi.NewTypes())
	errInsufficientBorrowAllowance      = abi.NewError("InsufficientBorrowAllowance", abi.NewTypes(abi.Address, abi.Uint256, abi.Uint256))
)

// ErrCallerNotPoolAdmin, etc. mirror the Pool's custom errors, for errors.Is.
var (
	ErrCallerNotPoolAdmin                        = errors.New("caller not pool admin")
	ErrCallerNotPoolOrEmergencyAdmin             = errors.New("caller not pool or emergency admin")
	ErrCallerNotRiskOrPoolAdmin                  = errors.New("caller not risk or pool admin")
	ErrCallerNotAssetListingOrPoolAdmin          = errors.New("caller not asset listing or pool admin")
	ErrAddressesProviderNotRegistered            = errors.New("addresses provider not registered")
	ErrInvalidAddressesProviderId                = errors.New("invalid addresses provider id")
	ErrNotContract                               = errors.New("not contract")
	ErrCallerNotPoolConfigurator                 = errors.New("caller not pool configurator")
	ErrCallerNotAToken                           = errors.New("caller not atoken")
	ErrInvalidAddressesProvider                  = errors.New("invalid addresses provider")
	ErrInvalidFlashloanExecutorReturn            = errors.New("invalid flashloan executor return")
	ErrReserveAlreadyAdded                       = errors.New("reserve already added")
	ErrNoMoreReservesAllowed                     = errors.New("no more reserves allowed")
	ErrEModeCategoryReserved                     = errors.New("emode category reserved")
	ErrReserveLiquidityNotZero                   = errors.New("reserve liquidity not zero")
	ErrFlashloanPremiumInvalid                   = errors.New("flashloan premium invalid")
	ErrInvalidReserveParams                      = errors.New("invalid reserve params")
	ErrInvalidEmodeCategoryParams                = errors.New("invalid emode category params")
	ErrCallerMustBePool                          = errors.New("caller must be pool")
	ErrInvalidMintAmount                         = errors.New("invalid mint amount")
	ErrInvalidBurnAmount                         = errors.New("invalid burn amount")
	ErrInvalidAmount                             = errors.New("invalid amount")
	ErrReserveInactive                           = errors.New("reserve inactive")
	ErrReserveFrozen                             = errors.New("reserve frozen")
	ErrReservePaused                             = errors.New("reserve paused")
	ErrBorrowingNotEnabled                       = errors.New("borrowing not enabled")
	ErrNotEnoughAvailableUserBalance             = errors.New("not enough available user balance")
	ErrInvalidInterestRateModeSelected           = errors.New("invalid interest rate mode selected")
	ErrHealthFactorLowerThanLiquidationThreshold = errors.New("health factor lower than liquidation threshold")
	ErrCollateralCannotCoverNewBorrow            = errors.New("collateral cannot cover new borrow")
	ErrNoDebtOfSelectedType                      = errors.New("no debt of selected type")
	ErrNoExplicitAmountToRepayOnBehalf           = errors.New("no explicit amount to repay on behalf")
	ErrUnderlyingBalanceZero                     = errors.New("underlying balance zero")
	ErrHealthFactorNotBelowThreshold             = errors.New("health factor not below threshold")
	ErrCollateralCannotBeLiquidated              = errors.New("collateral cannot be liquidated")
	ErrSpecifiedCurrencyNotBorrowedByUser        = errors.New("specified currency not borrowed by user")
	ErrInconsistentFlashloanParams               = errors.New("inconsistent flashloan params")
	ErrBorrowCapExceeded                         = errors.New("borrow cap exceeded")
	ErrSupplyCapExceeded                         = errors.New("supply cap exceeded")
	ErrLtvValidationFailed                       = errors.New("ltv validation failed")
	ErrInconsistentEModeCategory                 = errors.New("inconsistent emode category")
	ErrReserveAlreadyInitialized                 = errors.New("reserve already initialized")
	ErrUserHasAssetWithZeroLtv                   = errors.New("user has asset with zero ltv")
	ErrInvalidLtv                                = errors.New("invalid ltv")
	ErrInvalidLiquidationThreshold               = errors.New("invalid liquidation threshold")
	ErrInvalidLiquidationBonus                   = errors.New("invalid liquidation bonus")
	ErrInvalidDecimals                           = errors.New("invalid decimals")
	ErrInvalidReserveFactor                      = errors.New("invalid reserve factor")
	ErrInvalidBorrowCap                          = errors.New("invalid borrow cap")
	ErrInvalidSupplyCap                          = errors.New("invalid supply cap")
	ErrInvalidLiquidationProtocolFee             = errors.New("invalid liquidation protocol fee")
	ErrInvalidReserveIndex                       = errors.New("invalid reserve index")
	ErrAclAdminCannotBeZero                      = errors.New("acl admin cannot be zero")
	ErrInconsistentParamsLength                  = errors.New("inconsistent params length")
	ErrZeroAddressNotValid                       = errors.New("zero address not valid")
	ErrInvalidExpiration                         = errors.New("invalid expiration")
	ErrInvalidSignature                          = errors.New("invalid signature")
	ErrOperationNotSupported                     = errors.New("operation not supported")
	ErrAssetNotListed                            = errors.New("asset not listed")
	ErrInvalidOptimalUsageRatio                  = errors.New("invalid optimal usage ratio")
	ErrUnderlyingCannotBeRescued                 = errors.New("underlying cannot be rescued")
	ErrAddressesProviderAlreadyAdded             = errors.New("addresses provider already added")
	ErrPoolAddressesDoNotMatch                   = errors.New("pool addresses do not match")
	ErrReserveDebtNotZero                        = errors.New("reserve debt not zero")
	ErrFlashloanDisabled                         = errors.New("flashloan disabled")
	ErrInvalidMaxRate                            = errors.New("invalid max rate")
	ErrWithdrawToAToken                          = errors.New("withdraw to atoken")
	ErrSupplyToAToken                            = errors.New("supply to atoken")
	ErrSlope2MustBeGteSlope1                     = errors.New("slope2 must be gte slope1")
	ErrCallerNotRiskOrPoolOrEmergencyAdmin       = errors.New("caller not risk or pool or emergency admin")
	ErrLiquidationGraceSentinelCheckFailed       = errors.New("liquidation grace sentinel check failed")
	ErrInvalidGracePeriod                        = errors.New("invalid grace period")
	ErrInvalidFreezeState                        = errors.New("invalid freeze state")
	ErrInvalidLtvzeroState                       = errors.New("invalid ltvzero state")
	ErrNotBorrowableInEMode                      = errors.New("not borrowable in emode")
	ErrCallerNotUmbrella                         = errors.New("caller not umbrella")
	ErrReserveNotInDeficit                       = errors.New("reserve not in deficit")
	ErrMustNotLeaveDust                          = errors.New("must not leave dust")
	ErrUserCannotHaveDebt                        = errors.New("user cannot have debt")
	ErrSelfLiquidation                           = errors.New("self liquidation")
	ErrCallerNotPositionManager                  = errors.New("caller not position manager")
	ErrInvalidCollateralInEmode                  = errors.New("invalid collateral in emode")
	ErrInvalidDebtInEmode                        = errors.New("invalid debt in emode")
	ErrMustBeEmodeCollateral                     = errors.New("must be emode collateral")
	ErrDebtCeilingExceeded                       = errors.New("debt ceiling exceeded")
	ErrUnderlyingClaimableRightsNotZero          = errors.New("underlying claimable rights not zero")
	ErrVariableDebtSupplyNotZero                 = errors.New("variable debt supply not zero")
	ErrPriceOracleSentinelCheckFailed            = errors.New("price oracle sentinel check failed")
	ErrAssetNotBorrowableInIsolation             = errors.New("asset not borrowable in isolation")
	ErrUserInIsolationModeOrLtvZero              = errors.New("user in isolation mode or ltv zero")
	ErrInvalidDebtCeiling                        = errors.New("invalid debt ceiling")
	ErrDebtCeilingNotZero                        = errors.New("debt ceiling not zero")
	ErrSiloedBorrowingViolation                  = errors.New("siloed borrowing violation")
	ErrUnknown                                   = errors.New("unknown revert")
)

// ErrCallerNotEmergencyAdmin, etc. cover v3.0-v3.3 Error(string) codes, v3.4 errors missing from V3.8 and debt token errors a borrow can surface.
var (
	ErrCallerNotEmergencyAdmin               = errors.New("caller not emergency admin")
	ErrCallerNotBridge                       = errors.New("caller not bridge")
	ErrInvalidEModeCategoryAssignment        = errors.New("invalid emode category assignment")
	ErrBridgeProtocolFeeInvalid              = errors.New("bridge protocol fee invalid")
	ErrStableBorrowingNotEnabled             = errors.New("stable borrowing not enabled")
	ErrCollateralBalanceIsZero               = errors.New("collateral balance is zero")
	ErrInsufficientBorrowAllowance           = errors.New("insufficient borrow allowance")
	ErrCollateralSameAsBorrowingCurrency     = errors.New("collateral same as borrowing currency")
	ErrAmountBiggerThanMaxLoanSizeStable     = errors.New("amount bigger than max loan size stable")
	ErrNoOutstandingStableDebt               = errors.New("no outstanding stable debt")
	ErrNoOutstandingVariableDebt             = errors.New("no outstanding variable debt")
	ErrInterestRateRebalanceConditionsNotMet = errors.New("interest rate rebalance conditions not met")
	ErrUnbackedMintCapExceeded               = errors.New("unbacked mint cap exceeded")
	ErrStableDebtNotZero                     = errors.New("stable debt not zero")
	ErrInvalidLiqThreshold                   = errors.New("invalid liq threshold")
	ErrInvalidLiqBonus                       = errors.New("invalid liq bonus")
	ErrInvalidEModeCategory                  = errors.New("invalid emode category")
	ErrInvalidUnbackedMintCap                = errors.New("invalid unbacked mint cap")
	ErrInvalidOptimalStableToTotalDebtRatio  = errors.New("invalid optimal stable to total debt ratio")
	ErrStableBorrowingEnabled                = errors.New("stable borrowing enabled")
)

// ErrRepayValueTooLow and ErrETHTransferFailed map WrappedTokenGatewayV3's require messages.
var (
	ErrRepayValueTooLow  = errors.New("msg.value is less than repayment amount")
	ErrETHTransferFailed = errors.New("eth transfer failed")
)

// EncodeSupply returns the calldata for supply(asset, amount, onBehalfOf, referralCode).
func EncodeSupply(asset *types.Address, amount *big.Int, onBehalfOf *types.Address, referralCode uint16) ([]byte, error) {
	data, err := supplyFn.EncodeCall(asset, amount, onBehalfOf, referralCode)
	if err != nil {
		return nil, fmt.Errorf("aavev3: encodeSupply: %w", err)
	}
	return data, nil
}

// EncodeWithdraw returns the calldata for withdraw(asset, amount, to).
func EncodeWithdraw(asset *types.Address, amount *big.Int, to *types.Address) ([]byte, error) {
	data, err := withdrawFn.EncodeCall(asset, amount, to)
	if err != nil {
		return nil, fmt.Errorf("aavev3: encodeWithdraw: %w", err)
	}
	return data, nil
}

// DecodeWithdraw decodes the return data of withdraw: the amount withdrawn.
func DecodeWithdraw(data []byte) (*big.Int, error) {
	out, err := withdrawFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: decodeWithdraw: %w", err)
	}
	return out, nil
}

// EncodeBorrow returns the calldata for borrow(asset, amount, interestRateMode, referralCode, onBehalfOf).
func EncodeBorrow(asset *types.Address, amount *big.Int, interestRateMode InterestRateMode, referralCode uint16, onBehalfOf *types.Address) ([]byte, error) {
	data, err := borrowFn.EncodeCall(asset, amount, new(big.Int).SetUint64(uint64(interestRateMode)), referralCode, onBehalfOf)
	if err != nil {
		return nil, fmt.Errorf("aavev3: encodeBorrow: %w", err)
	}
	return data, nil
}

// EncodeRepay returns the calldata for repay(asset, amount, interestRateMode, onBehalfOf).
func EncodeRepay(asset *types.Address, amount *big.Int, interestRateMode InterestRateMode, onBehalfOf *types.Address) ([]byte, error) {
	data, err := repayFn.EncodeCall(asset, amount, new(big.Int).SetUint64(uint64(interestRateMode)), onBehalfOf)
	if err != nil {
		return nil, fmt.Errorf("aavev3: encodeRepay: %w", err)
	}
	return data, nil
}

// DecodeRepay decodes the return data of repay: the amount repaid.
func DecodeRepay(data []byte) (*big.Int, error) {
	out, err := repayFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: decodeRepay: %w", err)
	}
	return out, nil
}

// EncodeSupplyWithPermit returns the calldata for supplyWithPermit(asset, amount, onBehalfOf, referralCode, deadline, v, r, s).
func EncodeSupplyWithPermit(asset *types.Address, amount *big.Int, onBehalfOf *types.Address, referralCode uint16, deadline *big.Int, sig *types.Signature) ([]byte, error) {
	if sig.IsZero() {
		return nil, fmt.Errorf("aavev3: encodeSupplyWithPermit: signature is nil or empty")
	}
	r, s := make([]byte, 32), make([]byte, 32)
	sig.R().FillBytes(r)
	sig.S().FillBytes(s)
	data, err := supplyWithPermitFn.EncodeCall(asset, amount, onBehalfOf, referralCode, deadline, uint8(sig.LegacyV().Uint64()), r, s)
	if err != nil {
		return nil, fmt.Errorf("aavev3: encodeSupplyWithPermit: %w", err)
	}
	return data, nil
}

// EncodeRepayWithPermit returns the calldata for repayWithPermit(asset, amount, interestRateMode, onBehalfOf, deadline, v, r, s).
func EncodeRepayWithPermit(asset *types.Address, amount *big.Int, interestRateMode InterestRateMode, onBehalfOf *types.Address, deadline *big.Int, sig *types.Signature) ([]byte, error) {
	if sig.IsZero() {
		return nil, fmt.Errorf("aavev3: encodeRepayWithPermit: signature is nil or empty")
	}
	r, s := make([]byte, 32), make([]byte, 32)
	sig.R().FillBytes(r)
	sig.S().FillBytes(s)
	data, err := repayWithPermitFn.EncodeCall(asset, amount, new(big.Int).SetUint64(uint64(interestRateMode)), onBehalfOf, deadline, uint8(sig.LegacyV().Uint64()), r, s)
	if err != nil {
		return nil, fmt.Errorf("aavev3: encodeRepayWithPermit: %w", err)
	}
	return data, nil
}

// DecodeRepayWithPermit decodes the return data of repayWithPermit: the amount repaid.
func DecodeRepayWithPermit(data []byte) (*big.Int, error) {
	out, err := repayWithPermitFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: decodeRepayWithPermit: %w", err)
	}
	return out, nil
}

// EncodeRepayWithATokens returns the calldata for repayWithATokens(asset, amount, interestRateMode).
func EncodeRepayWithATokens(asset *types.Address, amount *big.Int, interestRateMode InterestRateMode) ([]byte, error) {
	data, err := repayWithATokensFn.EncodeCall(asset, amount, new(big.Int).SetUint64(uint64(interestRateMode)))
	if err != nil {
		return nil, fmt.Errorf("aavev3: encodeRepayWithATokens: %w", err)
	}
	return data, nil
}

// DecodeRepayWithATokens decodes the return data of repayWithATokens: the amount repaid.
func DecodeRepayWithATokens(data []byte) (*big.Int, error) {
	out, err := repayWithATokensFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: decodeRepayWithATokens: %w", err)
	}
	return out, nil
}

// EncodeSetUserUseReserveAsCollateral returns the calldata for setUserUseReserveAsCollateral(asset, useAsCollateral).
func EncodeSetUserUseReserveAsCollateral(asset *types.Address, useAsCollateral bool) ([]byte, error) {
	data, err := setUserUseReserveAsCollateralFn.EncodeCall(asset, useAsCollateral)
	if err != nil {
		return nil, fmt.Errorf("aavev3: encodeSetUserUseReserveAsCollateral: %w", err)
	}
	return data, nil
}

// EncodeGetUserAccountData returns the calldata for getUserAccountData(user).
func EncodeGetUserAccountData(user *types.Address) ([]byte, error) {
	data, err := getUserAccountDataFn.EncodeCall(user)
	if err != nil {
		return nil, fmt.Errorf("aavev3: encodeGetUserAccountData: %w", err)
	}
	return data, nil
}

// DecodeGetUserAccountData decodes the return data of getUserAccountData.
func DecodeGetUserAccountData(data []byte) (*UserAccountData, error) {
	vals, err := getUserAccountDataFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: decodeGetUserAccountData: %w", err)
	}
	if len(vals) != 6 {
		return nil, fmt.Errorf("aavev3: decodeGetUserAccountData: expected 6 return values, got %d", len(vals))
	}

	totalCollateralBase, ok := vals[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev3: decodeGetUserAccountData: unexpected decoded type for totalCollateralBase: %T", vals[0])
	}
	totalDebtBase, ok := vals[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev3: decodeGetUserAccountData: unexpected decoded type for totalDebtBase: %T", vals[1])
	}
	availableBorrowsBase, ok := vals[2].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev3: decodeGetUserAccountData: unexpected decoded type for availableBorrowsBase: %T", vals[2])
	}
	currentLiquidationThreshold, ok := vals[3].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev3: decodeGetUserAccountData: unexpected decoded type for currentLiquidationThreshold: %T", vals[3])
	}
	ltv, ok := vals[4].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev3: decodeGetUserAccountData: unexpected decoded type for ltv: %T", vals[4])
	}
	healthFactor, ok := vals[5].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev3: decodeGetUserAccountData: unexpected decoded type for healthFactor: %T", vals[5])
	}

	return NewUserAccountData(totalCollateralBase, totalDebtBase, availableBorrowsBase, currentLiquidationThreshold, ltv, healthFactor), nil
}

// EncodeGetReserveData returns the calldata for getReserveData(asset).
func EncodeGetReserveData(asset *types.Address) ([]byte, error) {
	data, err := getReserveDataFn.EncodeCall(asset)
	if err != nil {
		return nil, fmt.Errorf("aavev3: encodeGetReserveData: %w", err)
	}
	return data, nil
}

// DecodeGetReserveData decodes the return data of getReserveData.
func DecodeGetReserveData(data []byte) (*ReserveDataLegacy, error) {
	fields, err := getReserveDataFn.DecodeSingleReturn[[]any](data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: decodeGetReserveData: %w", err)
	}
	if len(fields) != 15 {
		return nil, fmt.Errorf("aavev3: decodeGetReserveData: expected 15 fields, got %d", len(fields))
	}

	configurationMap, ok := fields[0].([]any)
	if !ok || len(configurationMap) != 1 {
		return nil, fmt.Errorf("aavev3: decodeGetReserveData: unexpected decoded type for configuration: %T", fields[0])
	}
	configuration, ok := configurationMap[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev3: decodeGetReserveData: unexpected decoded type for configuration.data: %T", configurationMap[0])
	}
	liquidityIndex, ok := fields[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev3: decodeGetReserveData: unexpected decoded type for liquidityIndex: %T", fields[1])
	}
	currentLiquidityRate, ok := fields[2].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev3: decodeGetReserveData: unexpected decoded type for currentLiquidityRate: %T", fields[2])
	}
	variableBorrowIndex, ok := fields[3].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev3: decodeGetReserveData: unexpected decoded type for variableBorrowIndex: %T", fields[3])
	}
	currentVariableBorrowRate, ok := fields[4].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev3: decodeGetReserveData: unexpected decoded type for currentVariableBorrowRate: %T", fields[4])
	}
	currentStableBorrowRate, ok := fields[5].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev3: decodeGetReserveData: unexpected decoded type for currentStableBorrowRate: %T", fields[5])
	}
	lastUpdateTimestamp, ok := fields[6].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev3: decodeGetReserveData: unexpected decoded type for lastUpdateTimestamp: %T", fields[6])
	}
	id, ok := fields[7].(uint16)
	if !ok {
		return nil, fmt.Errorf("aavev3: decodeGetReserveData: unexpected decoded type for id: %T", fields[7])
	}
	aTokenAddress, ok := fields[8].(*types.Address)
	if !ok {
		return nil, fmt.Errorf("aavev3: decodeGetReserveData: unexpected decoded type for aTokenAddress: %T", fields[8])
	}
	stableDebtTokenAddress, ok := fields[9].(*types.Address)
	if !ok {
		return nil, fmt.Errorf("aavev3: decodeGetReserveData: unexpected decoded type for stableDebtTokenAddress: %T", fields[9])
	}
	variableDebtTokenAddress, ok := fields[10].(*types.Address)
	if !ok {
		return nil, fmt.Errorf("aavev3: decodeGetReserveData: unexpected decoded type for variableDebtTokenAddress: %T", fields[10])
	}
	interestRateStrategyAddress, ok := fields[11].(*types.Address)
	if !ok {
		return nil, fmt.Errorf("aavev3: decodeGetReserveData: unexpected decoded type for interestRateStrategyAddress: %T", fields[11])
	}
	accruedToTreasury, ok := fields[12].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev3: decodeGetReserveData: unexpected decoded type for accruedToTreasury: %T", fields[12])
	}
	unbacked, ok := fields[13].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev3: decodeGetReserveData: unexpected decoded type for unbacked: %T", fields[13])
	}
	isolationModeTotalDebt, ok := fields[14].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev3: decodeGetReserveData: unexpected decoded type for isolationModeTotalDebt: %T", fields[14])
	}

	return NewReserveDataLegacy(
		configuration,
		liquidityIndex,
		currentLiquidityRate,
		variableBorrowIndex,
		currentVariableBorrowRate,
		currentStableBorrowRate,
		lastUpdateTimestamp.Uint64(),
		id,
		aTokenAddress,
		stableDebtTokenAddress,
		variableDebtTokenAddress,
		interestRateStrategyAddress,
		accruedToTreasury,
		unbacked,
		isolationModeTotalDebt,
	), nil
}

// EncodeGetReservesList returns the calldata for getReservesList().
func EncodeGetReservesList() []byte {
	return getReservesListFn.SelectorBytes()
}

// DecodeGetReservesList decodes the return data of getReservesList: the listed underlying assets, rejecting any reply that is not its canonical ABI encoding.
func DecodeGetReservesList(data []byte) ([]*types.Address, error) {
	if len(data) < 64 {
		return nil, fmt.Errorf("aavev3: decodeGetReservesList: %d bytes, want at least 64", len(data))
	}
	if offset := new(big.Int).SetBytes(data[:32]); offset.Cmp(big.NewInt(32)) != 0 {
		return nil, fmt.Errorf("aavev3: decodeGetReservesList: array offset %s, want 32", offset)
	}
	if n := new(big.Int).SetBytes(data[32:64]); n.Cmp(big.NewInt(MaxReservesCount)) > 0 {
		return nil, fmt.Errorf("aavev3: decodeGetReservesList: %s entries, more than the %d reserves a market can list", n, MaxReservesCount)
	}
	elems, err := getReservesListFn.DecodeSingleReturn[[]any](data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: decodeGetReservesList: %w", err)
	}
	if again, err := getReservesListFn.EncodeReturn(elems); err != nil || !bytes.Equal(again, data) {
		return nil, fmt.Errorf("aavev3: decodeGetReservesList: reply of %d bytes is not the canonical encoding of its %d entries", len(data), len(elems))
	}
	assets := make([]*types.Address, len(elems))
	for i, e := range elems {
		asset, ok := e.(*types.Address)
		if !ok {
			return nil, fmt.Errorf("aavev3: decodeGetReservesList: assets[%d]: unexpected decoded type: %T", i, e)
		}
		assets[i] = asset
	}
	return assets, nil
}

// EncodeGetReserveAddressByID returns the calldata for getReserveAddressById(id).
func EncodeGetReserveAddressByID(id uint16) ([]byte, error) {
	data, err := getReserveAddressByIDFn.EncodeCall(id)
	if err != nil {
		return nil, fmt.Errorf("aavev3: encodeGetReserveAddressByID: %w", err)
	}
	return data, nil
}

// DecodeGetReserveAddressByID decodes the return data of getReserveAddressById: the zero address when id is unused.
func DecodeGetReserveAddressByID(data []byte) (*types.Address, error) {
	out, err := getReserveAddressByIDFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: decodeGetReserveAddressByID: %w", err)
	}
	return out, nil
}

// EncodeGetConfiguration returns the calldata for getConfiguration(asset).
func EncodeGetConfiguration(asset *types.Address) ([]byte, error) {
	data, err := getConfigurationFn.EncodeCall(asset)
	if err != nil {
		return nil, fmt.Errorf("aavev3: encodeGetConfiguration: %w", err)
	}
	return data, nil
}

// DecodeGetConfiguration decodes the return data of getConfiguration, a one-word ReserveConfigurationMap.
func DecodeGetConfiguration(data []byte) (*ReserveConfiguration, error) {
	word, err := getConfigurationFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: decodeGetConfiguration: %w", err)
	}
	return NewReserveConfiguration(word), nil
}

// EncodeGetUserConfiguration returns the calldata for getUserConfiguration(user).
func EncodeGetUserConfiguration(user *types.Address) ([]byte, error) {
	data, err := getUserConfigurationFn.EncodeCall(user)
	if err != nil {
		return nil, fmt.Errorf("aavev3: encodeGetUserConfiguration: %w", err)
	}
	return data, nil
}

// DecodeGetUserConfiguration decodes the return data of getUserConfiguration, a one-word UserConfigurationMap.
func DecodeGetUserConfiguration(data []byte) (*UserConfiguration, error) {
	word, err := getUserConfigurationFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: decodeGetUserConfiguration: %w", err)
	}
	return NewUserConfiguration(word), nil
}

// EncodeGetUserEMode returns the calldata for getUserEMode(user).
func EncodeGetUserEMode(user *types.Address) ([]byte, error) {
	data, err := getUserEModeFn.EncodeCall(user)
	if err != nil {
		return nil, fmt.Errorf("aavev3: encodeGetUserEMode: %w", err)
	}
	return data, nil
}

// DecodeGetUserEMode decodes the return data of getUserEMode, rejecting a category above 255 since categories are uint8.
func DecodeGetUserEMode(data []byte) (*big.Int, error) {
	category, err := getUserEModeFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: decodeGetUserEMode: %w", err)
	}
	if category.BitLen() > 8 {
		return nil, fmt.Errorf("aavev3: decodeGetUserEMode: category %s does not fit uint8", category)
	}
	return category, nil
}

// EncodeGetEModeCategoryData returns the calldata for getEModeCategoryData(id).
func EncodeGetEModeCategoryData(id uint8) ([]byte, error) {
	data, err := getEModeCategoryDataFn.EncodeCall(id)
	if err != nil {
		return nil, fmt.Errorf("aavev3: encodeGetEModeCategoryData: %w", err)
	}
	return data, nil
}

// EncodeGetEModeCategoryCollateralConfig returns the calldata for getEModeCategoryCollateralConfig(id).
func EncodeGetEModeCategoryCollateralConfig(id uint8) ([]byte, error) {
	data, err := getEModeCategoryCollateralConfigFn.EncodeCall(id)
	if err != nil {
		return nil, fmt.Errorf("aavev3: encodeGetEModeCategoryCollateralConfig: %w", err)
	}
	return data, nil
}

// EncodeGetEModeCategoryLabel returns the calldata for getEModeCategoryLabel(id).
func EncodeGetEModeCategoryLabel(id uint8) ([]byte, error) {
	data, err := getEModeCategoryLabelFn.EncodeCall(id)
	if err != nil {
		return nil, fmt.Errorf("aavev3: encodeGetEModeCategoryLabel: %w", err)
	}
	return data, nil
}

// EncodeGetEModeCategoryCollateralBitmap returns the calldata for getEModeCategoryCollateralBitmap(id).
func EncodeGetEModeCategoryCollateralBitmap(id uint8) ([]byte, error) {
	data, err := getEModeCategoryCollateralBitmapFn.EncodeCall(id)
	if err != nil {
		return nil, fmt.Errorf("aavev3: encodeGetEModeCategoryCollateralBitmap: %w", err)
	}
	return data, nil
}

// EncodeGetEModeCategoryBorrowableBitmap returns the calldata for getEModeCategoryBorrowableBitmap(id).
func EncodeGetEModeCategoryBorrowableBitmap(id uint8) ([]byte, error) {
	data, err := getEModeCategoryBorrowableBitmapFn.EncodeCall(id)
	if err != nil {
		return nil, fmt.Errorf("aavev3: encodeGetEModeCategoryBorrowableBitmap: %w", err)
	}
	return data, nil
}

// EncodeGetEModeCategoryLtvzeroBitmap returns the calldata for getEModeCategoryLtvzeroBitmap(id).
func EncodeGetEModeCategoryLtvzeroBitmap(id uint8) ([]byte, error) {
	data, err := getEModeCategoryLtvzeroBitmapFn.EncodeCall(id)
	if err != nil {
		return nil, fmt.Errorf("aavev3: encodeGetEModeCategoryLtvzeroBitmap: %w", err)
	}
	return data, nil
}

// EncodeGetIsEModeCategoryIsolated returns the calldata for getIsEModeCategoryIsolated(id).
func EncodeGetIsEModeCategoryIsolated(id uint8) ([]byte, error) {
	data, err := getIsEModeCategoryIsolatedFn.EncodeCall(id)
	if err != nil {
		return nil, fmt.Errorf("aavev3: encodeGetIsEModeCategoryIsolated: %w", err)
	}
	return data, nil
}

// EncodeSetUserEMode returns the calldata for setUserEMode(categoryId).
func EncodeSetUserEMode(categoryID uint8) ([]byte, error) {
	data, err := setUserEModeFn.EncodeCall(categoryID)
	if err != nil {
		return nil, fmt.Errorf("aavev3: encodeSetUserEMode: %w", err)
	}
	return data, nil
}

// EncodeSetUserEModeOnBehalfOf returns the calldata for setUserEModeOnBehalfOf(categoryId, onBehalfOf).
func EncodeSetUserEModeOnBehalfOf(categoryID uint8, onBehalfOf *types.Address) ([]byte, error) {
	data, err := setUserEModeOnBehalfOfFn.EncodeCall(categoryID, onBehalfOf)
	if err != nil {
		return nil, fmt.Errorf("aavev3: encodeSetUserEModeOnBehalfOf: %w", err)
	}
	return data, nil
}

// EncodeSetUserUseReserveAsCollateralOnBehalfOf returns the calldata for setUserUseReserveAsCollateralOnBehalfOf(asset, useAsCollateral, onBehalfOf).
func EncodeSetUserUseReserveAsCollateralOnBehalfOf(asset *types.Address, useAsCollateral bool, onBehalfOf *types.Address) ([]byte, error) {
	data, err := setUserUseReserveAsCollateralOnBehalfOfFn.EncodeCall(asset, useAsCollateral, onBehalfOf)
	if err != nil {
		return nil, fmt.Errorf("aavev3: encodeSetUserUseReserveAsCollateralOnBehalfOf: %w", err)
	}
	return data, nil
}

// EncodeApprovePositionManager returns the calldata for approvePositionManager(positionManager, approve).
func EncodeApprovePositionManager(positionManager *types.Address, approve bool) ([]byte, error) {
	data, err := approvePositionManagerFn.EncodeCall(positionManager, approve)
	if err != nil {
		return nil, fmt.Errorf("aavev3: encodeApprovePositionManager: %w", err)
	}
	return data, nil
}

// EncodeRenouncePositionManagerRole returns the calldata for renouncePositionManagerRole(user).
func EncodeRenouncePositionManagerRole(user *types.Address) ([]byte, error) {
	data, err := renouncePositionManagerRoleFn.EncodeCall(user)
	if err != nil {
		return nil, fmt.Errorf("aavev3: encodeRenouncePositionManagerRole: %w", err)
	}
	return data, nil
}

// EncodeIsApprovedPositionManager returns the calldata for isApprovedPositionManager(user, positionManager).
func EncodeIsApprovedPositionManager(user, positionManager *types.Address) ([]byte, error) {
	data, err := isApprovedPositionManagerFn.EncodeCall(user, positionManager)
	if err != nil {
		return nil, fmt.Errorf("aavev3: encodeIsApprovedPositionManager: %w", err)
	}
	return data, nil
}

// DecodeGetEModeCategoryData decodes the return data of getEModeCategoryData, whose PriceSource is the zero address from v3.2 on.
func DecodeGetEModeCategoryData(data []byte) (*EModeCategoryLegacy, error) {
	fields, err := getEModeCategoryDataFn.DecodeSingleReturn[[]any](data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: decodeGetEModeCategoryData: %w", err)
	}
	if len(fields) != 5 {
		return nil, fmt.Errorf("aavev3: decodeGetEModeCategoryData: expected 5 fields, got %d", len(fields))
	}
	ltv, ok := fields[0].(uint16)
	if !ok {
		return nil, fmt.Errorf("aavev3: decodeGetEModeCategoryData: unexpected decoded type for ltv: %T", fields[0])
	}
	liquidationThreshold, ok := fields[1].(uint16)
	if !ok {
		return nil, fmt.Errorf("aavev3: decodeGetEModeCategoryData: unexpected decoded type for liquidationThreshold: %T", fields[1])
	}
	liquidationBonus, ok := fields[2].(uint16)
	if !ok {
		return nil, fmt.Errorf("aavev3: decodeGetEModeCategoryData: unexpected decoded type for liquidationBonus: %T", fields[2])
	}
	priceSource, ok := fields[3].(*types.Address)
	if !ok {
		return nil, fmt.Errorf("aavev3: decodeGetEModeCategoryData: unexpected decoded type for priceSource: %T", fields[3])
	}
	label, ok := fields[4].(string)
	if !ok {
		return nil, fmt.Errorf("aavev3: decodeGetEModeCategoryData: unexpected decoded type for label: %T", fields[4])
	}
	return NewEModeCategoryLegacy(ltv, liquidationThreshold, liquidationBonus, priceSource, label), nil
}

// DecodeGetEModeCategoryCollateralConfig decodes the return data of getEModeCategoryCollateralConfig.
func DecodeGetEModeCategoryCollateralConfig(data []byte) (*CollateralConfig, error) {
	fields, err := getEModeCategoryCollateralConfigFn.DecodeSingleReturn[[]any](data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: decodeGetEModeCategoryCollateralConfig: %w", err)
	}
	if len(fields) != 3 {
		return nil, fmt.Errorf("aavev3: decodeGetEModeCategoryCollateralConfig: expected 3 fields, got %d", len(fields))
	}
	ltv, ok := fields[0].(uint16)
	if !ok {
		return nil, fmt.Errorf("aavev3: decodeGetEModeCategoryCollateralConfig: unexpected decoded type for ltv: %T", fields[0])
	}
	liquidationThreshold, ok := fields[1].(uint16)
	if !ok {
		return nil, fmt.Errorf("aavev3: decodeGetEModeCategoryCollateralConfig: unexpected decoded type for liquidationThreshold: %T", fields[1])
	}
	liquidationBonus, ok := fields[2].(uint16)
	if !ok {
		return nil, fmt.Errorf("aavev3: decodeGetEModeCategoryCollateralConfig: unexpected decoded type for liquidationBonus: %T", fields[2])
	}
	return NewCollateralConfig(ltv, liquidationThreshold, liquidationBonus), nil
}

// DecodeGetEModeCategoryLabel decodes the return data of getEModeCategoryLabel.
func DecodeGetEModeCategoryLabel(data []byte) (string, error) {
	label, err := getEModeCategoryLabelFn.DecodeSingleReturn[string](data)
	if err != nil {
		return "", fmt.Errorf("aavev3: decodeGetEModeCategoryLabel: %w", err)
	}
	return label, nil
}

// DecodeGetEModeCategoryCollateralBitmap decodes the return data of getEModeCategoryCollateralBitmap.
func DecodeGetEModeCategoryCollateralBitmap(data []byte) (*EModeBitmap, error) {
	word, err := getEModeCategoryCollateralBitmapFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: decodeGetEModeCategoryCollateralBitmap: %w", err)
	}
	return NewEModeBitmap(word), nil
}

// DecodeGetEModeCategoryBorrowableBitmap decodes the return data of getEModeCategoryBorrowableBitmap.
func DecodeGetEModeCategoryBorrowableBitmap(data []byte) (*EModeBitmap, error) {
	word, err := getEModeCategoryBorrowableBitmapFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: decodeGetEModeCategoryBorrowableBitmap: %w", err)
	}
	return NewEModeBitmap(word), nil
}

// DecodeGetEModeCategoryLtvzeroBitmap decodes the return data of getEModeCategoryLtvzeroBitmap.
func DecodeGetEModeCategoryLtvzeroBitmap(data []byte) (*EModeBitmap, error) {
	word, err := getEModeCategoryLtvzeroBitmapFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: decodeGetEModeCategoryLtvzeroBitmap: %w", err)
	}
	return NewEModeBitmap(word), nil
}

// DecodeGetIsEModeCategoryIsolated decodes the return data of getIsEModeCategoryIsolated.
func DecodeGetIsEModeCategoryIsolated(data []byte) (bool, error) {
	out, err := getIsEModeCategoryIsolatedFn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("aavev3: decodeGetIsEModeCategoryIsolated: %w", err)
	}
	return out, nil
}

// DecodeIsApprovedPositionManager decodes the return data of isApprovedPositionManager.
func DecodeIsApprovedPositionManager(data []byte) (bool, error) {
	out, err := isApprovedPositionManagerFn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("aavev3: decodeIsApprovedPositionManager: %w", err)
	}
	return out, nil
}

// EncodeGetReserveNormalizedIncome returns the calldata for getReserveNormalizedIncome(asset).
func EncodeGetReserveNormalizedIncome(asset *types.Address) ([]byte, error) {
	data, err := getReserveNormalizedIncomeFn.EncodeCall(asset)
	if err != nil {
		return nil, fmt.Errorf("aavev3: encodeGetReserveNormalizedIncome: %w", err)
	}
	return data, nil
}

// DecodeGetReserveNormalizedIncome decodes the return data of getReserveNormalizedIncome, the liquidity index now in ray.
func DecodeGetReserveNormalizedIncome(data []byte) (*big.Int, error) {
	out, err := getReserveNormalizedIncomeFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: decodeGetReserveNormalizedIncome: %w", err)
	}
	return out, nil
}

// EncodeGetReserveNormalizedVariableDebt returns the calldata for getReserveNormalizedVariableDebt(asset).
func EncodeGetReserveNormalizedVariableDebt(asset *types.Address) ([]byte, error) {
	data, err := getReserveNormalizedDebtFn.EncodeCall(asset)
	if err != nil {
		return nil, fmt.Errorf("aavev3: encodeGetReserveNormalizedVariableDebt: %w", err)
	}
	return data, nil
}

// DecodeGetReserveNormalizedVariableDebt decodes the return data of getReserveNormalizedVariableDebt, the borrow index now in ray.
func DecodeGetReserveNormalizedVariableDebt(data []byte) (*big.Int, error) {
	out, err := getReserveNormalizedDebtFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: decodeGetReserveNormalizedVariableDebt: %w", err)
	}
	return out, nil
}

// EncodePoolRevision returns the calldata for POOL_REVISION().
func EncodePoolRevision() []byte {
	return poolRevisionFn.SelectorBytes()
}

// DecodePoolRevision decodes the return data of POOL_REVISION, rejecting a revision above uint64.
func DecodePoolRevision(data []byte) (uint64, error) {
	out, err := poolRevisionFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return 0, fmt.Errorf("aavev3: decodePoolRevision: %w", err)
	}
	if !out.IsUint64() {
		return 0, fmt.Errorf("aavev3: decodePoolRevision: revision %s does not fit uint64", out)
	}
	return out.Uint64(), nil
}

// EncodeAddressesProvider returns the calldata for ADDRESSES_PROVIDER().
func EncodeAddressesProvider() []byte {
	return addressesProviderFn.SelectorBytes()
}

// DecodeAddressesProvider decodes the return data of ADDRESSES_PROVIDER.
func DecodeAddressesProvider(data []byte) (*types.Address, error) {
	out, err := addressesProviderFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: decodeAddressesProvider: %w", err)
	}
	return out, nil
}

// DecodeError maps a custom error, a v3.0-v3.3 Error(string) code or a WrappedTokenGatewayV3 require message to its sentinel, else ErrUnknown with the reason or raw data.
func DecodeError(data []byte) error {
	if len(data) < 4 {
		return fmt.Errorf("%w: 0x%x", ErrUnknown, data)
	}

	var sel abi.Selector
	copy(sel[:], data[:4])

	switch sel {
	case errCallerNotPoolAdmin.Selector():
		return ErrCallerNotPoolAdmin
	case errCallerNotPoolOrEmergencyAdmin.Selector():
		return ErrCallerNotPoolOrEmergencyAdmin
	case errCallerNotRiskOrPoolAdmin.Selector():
		return ErrCallerNotRiskOrPoolAdmin
	case errCallerNotAssetListingOrPoolAdmin.Selector():
		return ErrCallerNotAssetListingOrPoolAdmin
	case errAddressesProviderNotRegistered.Selector():
		return ErrAddressesProviderNotRegistered
	case errInvalidAddressesProviderId.Selector():
		return ErrInvalidAddressesProviderId
	case errNotContract.Selector():
		return ErrNotContract
	case errCallerNotPoolConfigurator.Selector():
		return ErrCallerNotPoolConfigurator
	case errCallerNotAToken.Selector():
		return ErrCallerNotAToken
	case errInvalidAddressesProvider.Selector():
		return ErrInvalidAddressesProvider
	case errInvalidFlashloanExecutorReturn.Selector():
		return ErrInvalidFlashloanExecutorReturn
	case errReserveAlreadyAdded.Selector():
		return ErrReserveAlreadyAdded
	case errNoMoreReservesAllowed.Selector():
		return ErrNoMoreReservesAllowed
	case errEModeCategoryReserved.Selector():
		return ErrEModeCategoryReserved
	case errReserveLiquidityNotZero.Selector():
		return ErrReserveLiquidityNotZero
	case errFlashloanPremiumInvalid.Selector():
		return ErrFlashloanPremiumInvalid
	case errInvalidReserveParams.Selector():
		return ErrInvalidReserveParams
	case errInvalidEmodeCategoryParams.Selector():
		return ErrInvalidEmodeCategoryParams
	case errCallerMustBePool.Selector():
		return ErrCallerMustBePool
	case errInvalidMintAmount.Selector():
		return ErrInvalidMintAmount
	case errInvalidBurnAmount.Selector():
		return ErrInvalidBurnAmount
	case errInvalidAmount.Selector():
		return ErrInvalidAmount
	case errReserveInactive.Selector():
		return ErrReserveInactive
	case errReserveFrozen.Selector():
		return ErrReserveFrozen
	case errReservePaused.Selector():
		return ErrReservePaused
	case errBorrowingNotEnabled.Selector():
		return ErrBorrowingNotEnabled
	case errNotEnoughAvailableUserBalance.Selector():
		return ErrNotEnoughAvailableUserBalance
	case errInvalidInterestRateModeSelected.Selector():
		return ErrInvalidInterestRateModeSelected
	case errHealthFactorLowerThanLiquidationThreshold.Selector():
		return ErrHealthFactorLowerThanLiquidationThreshold
	case errCollateralCannotCoverNewBorrow.Selector():
		return ErrCollateralCannotCoverNewBorrow
	case errNoDebtOfSelectedType.Selector():
		return ErrNoDebtOfSelectedType
	case errNoExplicitAmountToRepayOnBehalf.Selector():
		return ErrNoExplicitAmountToRepayOnBehalf
	case errUnderlyingBalanceZero.Selector():
		return ErrUnderlyingBalanceZero
	case errHealthFactorNotBelowThreshold.Selector():
		return ErrHealthFactorNotBelowThreshold
	case errCollateralCannotBeLiquidated.Selector():
		return ErrCollateralCannotBeLiquidated
	case errSpecifiedCurrencyNotBorrowedByUser.Selector():
		return ErrSpecifiedCurrencyNotBorrowedByUser
	case errInconsistentFlashloanParams.Selector():
		return ErrInconsistentFlashloanParams
	case errBorrowCapExceeded.Selector():
		return ErrBorrowCapExceeded
	case errSupplyCapExceeded.Selector():
		return ErrSupplyCapExceeded
	case errLtvValidationFailed.Selector():
		return ErrLtvValidationFailed
	case errInconsistentEModeCategory.Selector():
		return ErrInconsistentEModeCategory
	case errReserveAlreadyInitialized.Selector():
		return ErrReserveAlreadyInitialized
	case errUserHasAssetWithZeroLtv.Selector():
		return ErrUserHasAssetWithZeroLtv
	case errInvalidLtv.Selector():
		return ErrInvalidLtv
	case errInvalidLiquidationThreshold.Selector():
		return ErrInvalidLiquidationThreshold
	case errInvalidLiquidationBonus.Selector():
		return ErrInvalidLiquidationBonus
	case errInvalidDecimals.Selector():
		return ErrInvalidDecimals
	case errInvalidReserveFactor.Selector():
		return ErrInvalidReserveFactor
	case errInvalidBorrowCap.Selector():
		return ErrInvalidBorrowCap
	case errInvalidSupplyCap.Selector():
		return ErrInvalidSupplyCap
	case errInvalidLiquidationProtocolFee.Selector():
		return ErrInvalidLiquidationProtocolFee
	case errInvalidReserveIndex.Selector():
		return ErrInvalidReserveIndex
	case errAclAdminCannotBeZero.Selector():
		return ErrAclAdminCannotBeZero
	case errInconsistentParamsLength.Selector():
		return ErrInconsistentParamsLength
	case errZeroAddressNotValid.Selector():
		return ErrZeroAddressNotValid
	case errInvalidExpiration.Selector():
		return ErrInvalidExpiration
	case errInvalidSignature.Selector():
		return ErrInvalidSignature
	case errOperationNotSupported.Selector():
		return ErrOperationNotSupported
	case errAssetNotListed.Selector():
		return ErrAssetNotListed
	case errInvalidOptimalUsageRatio.Selector():
		return ErrInvalidOptimalUsageRatio
	case errUnderlyingCannotBeRescued.Selector():
		return ErrUnderlyingCannotBeRescued
	case errAddressesProviderAlreadyAdded.Selector():
		return ErrAddressesProviderAlreadyAdded
	case errPoolAddressesDoNotMatch.Selector():
		return ErrPoolAddressesDoNotMatch
	case errReserveDebtNotZero.Selector():
		return ErrReserveDebtNotZero
	case errFlashloanDisabled.Selector():
		return ErrFlashloanDisabled
	case errInvalidMaxRate.Selector():
		return ErrInvalidMaxRate
	case errWithdrawToAToken.Selector():
		return ErrWithdrawToAToken
	case errSupplyToAToken.Selector():
		return ErrSupplyToAToken
	case errSlope2MustBeGteSlope1.Selector():
		return ErrSlope2MustBeGteSlope1
	case errCallerNotRiskOrPoolOrEmergencyAdmin.Selector():
		return ErrCallerNotRiskOrPoolOrEmergencyAdmin
	case errLiquidationGraceSentinelCheckFailed.Selector():
		return ErrLiquidationGraceSentinelCheckFailed
	case errInvalidGracePeriod.Selector():
		return ErrInvalidGracePeriod
	case errInvalidFreezeState.Selector():
		return ErrInvalidFreezeState
	case errInvalidLtvzeroState.Selector():
		return ErrInvalidLtvzeroState
	case errNotBorrowableInEMode.Selector():
		return ErrNotBorrowableInEMode
	case errCallerNotUmbrella.Selector():
		return ErrCallerNotUmbrella
	case errReserveNotInDeficit.Selector():
		return ErrReserveNotInDeficit
	case errMustNotLeaveDust.Selector():
		return ErrMustNotLeaveDust
	case errUserCannotHaveDebt.Selector():
		return ErrUserCannotHaveDebt
	case errSelfLiquidation.Selector():
		return ErrSelfLiquidation
	case errCallerNotPositionManager.Selector():
		return ErrCallerNotPositionManager
	case errInvalidCollateralInEmode.Selector():
		return ErrInvalidCollateralInEmode
	case errInvalidDebtInEmode.Selector():
		return ErrInvalidDebtInEmode
	case errMustBeEmodeCollateral.Selector():
		return ErrMustBeEmodeCollateral
	case errDebtCeilingExceeded.Selector():
		return ErrDebtCeilingExceeded
	case errUnderlyingClaimableRightsNotZero.Selector():
		return ErrUnderlyingClaimableRightsNotZero
	case errVariableDebtSupplyNotZero.Selector():
		return ErrVariableDebtSupplyNotZero
	case errPriceOracleSentinelCheckFailed.Selector():
		return ErrPriceOracleSentinelCheckFailed
	case errAssetNotBorrowableInIsolation.Selector():
		return ErrAssetNotBorrowableInIsolation
	case errUserInIsolationModeOrLtvZero.Selector():
		return ErrUserInIsolationModeOrLtvZero
	case errInvalidDebtCeiling.Selector():
		return ErrInvalidDebtCeiling
	case errDebtCeilingNotZero.Selector():
		return ErrDebtCeilingNotZero
	case errSiloedBorrowingViolation.Selector():
		return ErrSiloedBorrowingViolation
	case errCollateralBalanceIsZero.Selector():
		return ErrCollateralBalanceIsZero
	case errInsufficientBorrowAllowance.Selector():
		return ErrInsufficientBorrowAllowance
	}

	reason, err := abi.DecodeRevert(data)
	if err != nil {
		return fmt.Errorf("%w: 0x%x", ErrUnknown, data)
	}

	switch reason {
	case "1":
		return ErrCallerNotPoolAdmin
	case "2":
		return ErrCallerNotEmergencyAdmin
	case "3":
		return ErrCallerNotPoolOrEmergencyAdmin
	case "4":
		return ErrCallerNotRiskOrPoolAdmin
	case "5":
		return ErrCallerNotAssetListingOrPoolAdmin
	case "6":
		return ErrCallerNotBridge
	case "7":
		return ErrAddressesProviderNotRegistered
	case "8":
		return ErrInvalidAddressesProviderId
	case "9":
		return ErrNotContract
	case "10":
		return ErrCallerNotPoolConfigurator
	case "11":
		return ErrCallerNotAToken
	case "12":
		return ErrInvalidAddressesProvider
	case "13":
		return ErrInvalidFlashloanExecutorReturn
	case "14":
		return ErrReserveAlreadyAdded
	case "15":
		return ErrNoMoreReservesAllowed
	case "16":
		return ErrEModeCategoryReserved
	case "17":
		return ErrInvalidEModeCategoryAssignment
	case "18":
		return ErrReserveLiquidityNotZero
	case "19":
		return ErrFlashloanPremiumInvalid
	case "20":
		return ErrInvalidReserveParams
	case "21":
		return ErrInvalidEmodeCategoryParams
	case "22":
		return ErrBridgeProtocolFeeInvalid
	case "23":
		return ErrCallerMustBePool
	case "24":
		return ErrInvalidMintAmount
	case "25":
		return ErrInvalidBurnAmount
	case "26":
		return ErrInvalidAmount
	case "27":
		return ErrReserveInactive
	case "28":
		return ErrReserveFrozen
	case "29":
		return ErrReservePaused
	case "30":
		return ErrBorrowingNotEnabled
	case "31":
		return ErrStableBorrowingNotEnabled
	case "32":
		return ErrNotEnoughAvailableUserBalance
	case "33":
		return ErrInvalidInterestRateModeSelected
	case "34":
		return ErrCollateralBalanceIsZero
	case "35":
		return ErrHealthFactorLowerThanLiquidationThreshold
	case "36":
		return ErrCollateralCannotCoverNewBorrow
	case "37":
		return ErrCollateralSameAsBorrowingCurrency
	case "38":
		return ErrAmountBiggerThanMaxLoanSizeStable
	case "39":
		return ErrNoDebtOfSelectedType
	case "40":
		return ErrNoExplicitAmountToRepayOnBehalf
	case "41":
		return ErrNoOutstandingStableDebt
	case "42":
		return ErrNoOutstandingVariableDebt
	case "43":
		return ErrUnderlyingBalanceZero
	case "44":
		return ErrInterestRateRebalanceConditionsNotMet
	case "45":
		return ErrHealthFactorNotBelowThreshold
	case "46":
		return ErrCollateralCannotBeLiquidated
	case "47":
		return ErrSpecifiedCurrencyNotBorrowedByUser
	case "49":
		return ErrInconsistentFlashloanParams
	case "50":
		return ErrBorrowCapExceeded
	case "51":
		return ErrSupplyCapExceeded
	case "52":
		return ErrUnbackedMintCapExceeded
	case "53":
		return ErrDebtCeilingExceeded
	case "54":
		return ErrUnderlyingClaimableRightsNotZero
	case "55":
		return ErrStableDebtNotZero
	case "56":
		return ErrVariableDebtSupplyNotZero
	case "57":
		return ErrLtvValidationFailed
	case "58":
		return ErrInconsistentEModeCategory
	case "59":
		return ErrPriceOracleSentinelCheckFailed
	case "60":
		return ErrAssetNotBorrowableInIsolation
	case "61":
		return ErrReserveAlreadyInitialized
	case "62":
		return ErrUserInIsolationModeOrLtvZero
	case "63":
		return ErrInvalidLtv
	case "64":
		return ErrInvalidLiqThreshold
	case "65":
		return ErrInvalidLiqBonus
	case "66":
		return ErrInvalidDecimals
	case "67":
		return ErrInvalidReserveFactor
	case "68":
		return ErrInvalidBorrowCap
	case "69":
		return ErrInvalidSupplyCap
	case "70":
		return ErrInvalidLiquidationProtocolFee
	case "71":
		return ErrInvalidEModeCategory
	case "72":
		return ErrInvalidUnbackedMintCap
	case "73":
		return ErrInvalidDebtCeiling
	case "74":
		return ErrInvalidReserveIndex
	case "75":
		return ErrAclAdminCannotBeZero
	case "76":
		return ErrInconsistentParamsLength
	case "77":
		return ErrZeroAddressNotValid
	case "78":
		return ErrInvalidExpiration
	case "79":
		return ErrInvalidSignature
	case "80":
		return ErrOperationNotSupported
	case "81":
		return ErrDebtCeilingNotZero
	case "82":
		return ErrAssetNotListed
	case "83":
		return ErrInvalidOptimalUsageRatio
	case "84":
		return ErrInvalidOptimalStableToTotalDebtRatio
	case "85":
		return ErrUnderlyingCannotBeRescued
	case "86":
		return ErrAddressesProviderAlreadyAdded
	case "87":
		return ErrPoolAddressesDoNotMatch
	case "88":
		return ErrStableBorrowingEnabled
	case "89":
		return ErrSiloedBorrowingViolation
	case "90":
		return ErrReserveDebtNotZero
	case "91":
		return ErrFlashloanDisabled
	case "92":
		return ErrInvalidMaxRate
	case "93":
		return ErrWithdrawToAToken
	case "94":
		return ErrSupplyToAToken
	case "95":
		return ErrSlope2MustBeGteSlope1
	case "96":
		return ErrCallerNotRiskOrPoolOrEmergencyAdmin
	case "97":
		return ErrLiquidationGraceSentinelCheckFailed
	case "98":
		return ErrInvalidGracePeriod
	case "99":
		return ErrInvalidFreezeState
	case "100":
		return ErrNotBorrowableInEMode
	case "101":
		return ErrCallerNotUmbrella
	case "102":
		return ErrReserveNotInDeficit
	case "103":
		return ErrMustNotLeaveDust
	case "104":
		return ErrUserCannotHaveDebt
	case "msg.value is less than repayment amount":
		return ErrRepayValueTooLow
	case "ETH_TRANSFER_FAILED":
		return ErrETHTransferFailed
	}
	return fmt.Errorf("%w: %s", ErrUnknown, reason)
}

// MapRevertError maps a revert in err to DecodeError's result, keeping err in the chain.
func MapRevertError(err error) error {
	rpcErr, ok := errors.AsType[*rpc.ResponseError](err)
	if ok && rpcErr == nil {
		return nil
	}
	if !ok || len(rpcErr.Data) == 0 {
		return err
	}

	var hexData string
	if jsonErr := json.Unmarshal(rpcErr.Data, &hexData); jsonErr != nil {
		return err
	}

	data, decErr := encoding.Hex.Decode(hexData)
	if decErr != nil || len(data) < 4 {
		return err
	}

	return fmt.Errorf("%w: %w", DecodeError(data), err)
}
