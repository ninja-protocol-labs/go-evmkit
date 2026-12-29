package morpho

import (
	"errors"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// Tuples from IMidnight: CollateralParams and Market.
var (
	midnightCollateralParamsTuple = abi.Tuple(abi.Address, abi.Uint256, abi.Uint256, abi.Address)
	midnightMarketTuple           = abi.Tuple(abi.Uint256, abi.Address, abi.Address, abi.Slice(midnightCollateralParamsTuple), abi.Uint256, abi.Uint256, abi.Address, abi.Address)
)

// midnightSStore2Prefix is IdLib's SSTORE2_PREFIX, the creation code that deploys the abi-encoded market as runtime code.
var midnightSStore2Prefix = []byte{0x60, 0x0b, 0x38, 0x03, 0x80, 0x60, 0x0b, 0x5f, 0x39, 0x5f, 0xf3}

// Function signatures from IMidnight that a lender or borrower calls.
var (
	midnightConfiguratorFn               = abi.NewFunction("configurator", nil, abi.NewTypes(abi.Address))
	midnightFeeSetterFn                  = abi.NewFunction("feeSetter", nil, abi.NewTypes(abi.Address))
	midnightFeeClaimerFn                 = abi.NewFunction("feeClaimer", nil, abi.NewTypes(abi.Address))
	midnightTickSpacingSetterFn          = abi.NewFunction("tickSpacingSetter", nil, abi.NewTypes(abi.Address))
	midnightIsLltvEnabledFn              = abi.NewFunction("isLltvEnabled", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Bool))
	midnightIsLiquidationCursorEnabledFn = abi.NewFunction("isLiquidationCursorEnabled", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Bool))
	midnightIsAuthorizedFn               = abi.NewFunction("isAuthorized", abi.NewTypes(abi.Address, abi.Address), abi.NewTypes(abi.Bool))
	midnightConsumedFn                   = abi.NewFunction("consumed", abi.NewTypes(abi.Address, abi.Bytes32), abi.NewTypes(abi.Uint128))
	midnightDefaultSettlementFeeCbpFn    = abi.NewFunction("defaultSettlementFeeCbp", abi.NewTypes(abi.Address, abi.Uint256), abi.NewTypes(abi.Uint16))
	midnightDefaultContinuousFeeFn       = abi.NewFunction("defaultContinuousFee", abi.NewTypes(abi.Address), abi.NewTypes(abi.Uint32))
	midnightPositionFn                   = abi.NewFunction("position", abi.NewTypes(abi.Bytes32, abi.Address), abi.NewTypes(abi.Uint128, abi.Uint128, abi.Uint128, abi.Uint128, abi.Uint128, abi.Uint128))
	midnightCollateralFn                 = abi.NewFunction("collateral", abi.NewTypes(abi.Bytes32, abi.Address, abi.Uint256), abi.NewTypes(abi.Uint128))
	midnightMarketStateFn                = abi.NewFunction("marketState", abi.NewTypes(abi.Bytes32), abi.NewTypes(abi.Uint128, abi.Uint128, abi.Uint128, abi.Uint128, abi.Uint16, abi.Uint16, abi.Uint16, abi.Uint16, abi.Uint16, abi.Uint16, abi.Uint16, abi.Uint32, abi.Uint8))
	midnightToMarketFn                   = abi.NewFunction("toMarket", abi.NewTypes(abi.Bytes32), abi.NewTypes(midnightMarketTuple))
	midnightLiquidationLockedFn          = abi.NewFunction("liquidationLocked", abi.NewTypes(abi.Bytes32, abi.Address), abi.NewTypes(abi.Bool))
	midnightIsHealthyFn                  = abi.NewFunction("isHealthy", abi.NewTypes(midnightMarketTuple, abi.Bytes32, abi.Address), abi.NewTypes(abi.Bool))
	midnightSettlementFeeFn              = abi.NewFunction("settlementFee", abi.NewTypes(abi.Bytes32, abi.Uint256), abi.NewTypes(abi.Uint256))
	midnightUpdatePositionViewFn         = abi.NewFunction("updatePositionView", abi.NewTypes(midnightMarketTuple, abi.Bytes32, abi.Address), abi.NewTypes(abi.Uint128, abi.Uint128, abi.Uint128))
	midnightUpdatePositionFn             = abi.NewFunction("updatePosition", abi.NewTypes(midnightMarketTuple, abi.Address), abi.NewTypes(abi.Uint128, abi.Uint128, abi.Uint128))
	midnightTouchMarketFn                = abi.NewFunction("touchMarket", abi.NewTypes(midnightMarketTuple), abi.NewTypes(abi.Bytes32))
	midnightWithdrawFn                   = abi.NewFunction("withdraw", abi.NewTypes(midnightMarketTuple, abi.Uint256, abi.Address, abi.Address), nil)
	midnightRepayFn                      = abi.NewFunction("repay", abi.NewTypes(midnightMarketTuple, abi.Uint256, abi.Address, abi.Address, abi.Bytes), nil)
	midnightSupplyCollateralFn           = abi.NewFunction("supplyCollateral", abi.NewTypes(midnightMarketTuple, abi.Uint256, abi.Uint256, abi.Address), nil)
	midnightWithdrawCollateralFn         = abi.NewFunction("withdrawCollateral", abi.NewTypes(midnightMarketTuple, abi.Uint256, abi.Uint256, abi.Address, abi.Address), nil)
	midnightSetIsAuthorizedFn            = abi.NewFunction("setIsAuthorized", abi.NewTypes(abi.Address, abi.Bool, abi.Address), nil)
	midnightMulticallFn                  = abi.NewFunction("multicall", abi.NewTypes(abi.Slice(abi.Bytes)), nil)
)

// Events from Midnight's EventsLib that a lender or borrower sees.
var (
	midnightMarketCreatedEvent = abi.NewEvent("MarketCreated", []abi.EventParam{
		{Type: midnightMarketTuple},
		{Type: abi.Bytes32, Indexed: true},
	}, false)
	midnightRepayEvent = abi.NewEvent("Repay", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
		{Type: abi.Bytes32, Indexed: true},
		{Type: abi.Uint256},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address},
	}, false)
	midnightWithdrawEvent = abi.NewEvent("Withdraw", []abi.EventParam{
		{Type: abi.Address},
		{Type: abi.Bytes32, Indexed: true},
		{Type: abi.Uint256},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint256},
	}, false)
	midnightSupplyCollateralEvent = abi.NewEvent("SupplyCollateral", []abi.EventParam{
		{Type: abi.Address},
		{Type: abi.Bytes32, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint256},
		{Type: abi.Address, Indexed: true},
	}, false)
	midnightWithdrawCollateralEvent = abi.NewEvent("WithdrawCollateral", []abi.EventParam{
		{Type: abi.Address},
		{Type: abi.Bytes32, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint256},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address},
	}, false)
	midnightSetIsAuthorizedEvent = abi.NewEvent("SetIsAuthorized", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Bool},
		{Type: abi.Address, Indexed: true},
	}, false)
	midnightUpdatePositionEvent = abi.NewEvent("UpdatePosition", []abi.EventParam{
		{Type: abi.Bytes32, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
	}, false)
	midnightTakeEvent = abi.NewEvent("Take", []abi.EventParam{
		{Type: abi.Address},
		{Type: abi.Bytes32},
		{Type: abi.Bytes32, Indexed: true},
		{Type: abi.Bool},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Bytes32},
		{Type: abi.Address},
		{Type: abi.Bytes},
		{Type: abi.Uint256},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
		{Type: abi.Int256},
		{Type: abi.Address},
		{Type: abi.Address},
	}, false)
	midnightLiquidateEvent = abi.NewEvent("Liquidate", []abi.EventParam{
		{Type: abi.Address},
		{Type: abi.Bytes32, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Bool},
		{Type: abi.Address},
		{Type: abi.Address},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
	}, false)
)

// Sentinels for the Midnight custom errors that the Blue and Vault V2 sentinels do not already cover, matched with errors.Is after MapRevertError.
var (
	ErrAlreadyConsumed                       = errors.New("already consumed")
	ErrBuyerGatedFromIncreasingCredit        = errors.New("buyer gated from increasing credit")
	ErrCannotIncreaseDebtPostMaturity        = errors.New("cannot increase debt post maturity")
	ErrCollateralParamsNotSorted             = errors.New("collateral params not sorted")
	ErrConsumedAssets                        = errors.New("consumed assets")
	ErrConsumedUnits                         = errors.New("consumed units")
	ErrContinuousFeeAboveMax                 = errors.New("continuous fee above max")
	ErrContinuousFeeAboveOfferCap            = errors.New("continuous fee above offer cap")
	ErrFeeNotMultipleOfFeeCbp                = errors.New("fee not multiple of fee cbp")
	ErrInvalidChainID                        = errors.New("invalid chain id")
	ErrInvalidFeeIndex                       = errors.New("invalid fee index")
	ErrInvalidLiquidationCursor              = errors.New("invalid liquidation cursor")
	ErrInvalidLltv                           = errors.New("invalid lltv")
	ErrInvalidMaxLif                         = errors.New("invalid max lif")
	ErrInvalidMidnight                       = errors.New("invalid midnight")
	ErrInvalidOfferCaps                      = errors.New("invalid offer caps")
	ErrInvalidTickSpacing                    = errors.New("invalid tick spacing")
	ErrLiquidationCursorNotEnabled           = errors.New("liquidation cursor not enabled")
	ErrLiquidatorGatedFromLiquidating        = errors.New("liquidator gated from liquidating")
	ErrMakerCreditOrDebtIncreased            = errors.New("maker credit or debt increased")
	ErrMarketLossFactorMaxedOut              = errors.New("market loss factor maxed out")
	ErrMaturityTooFar                        = errors.New("maturity too far")
	ErrMaxLifTooHigh                         = errors.New("max lif too high")
	ErrNoCollateralParams                    = errors.New("no collateral params")
	ErrNotBorrower                           = errors.New("not borrower")
	ErrNotLiquidatable                       = errors.New("not liquidatable")
	ErrOfferExpired                          = errors.New("offer expired")
	ErrOfferNotStarted                       = errors.New("offer not started")
	ErrOnlyConfigurator                      = errors.New("only configurator")
	ErrOnlyFeeClaimer                        = errors.New("only fee claimer")
	ErrOnlyFeeSetter                         = errors.New("only fee setter")
	ErrOnlyTickSpacingSetter                 = errors.New("only tick spacing setter")
	ErrPriceGreaterThanOne                   = errors.New("price greater than one")
	ErrRatifierFailed                        = errors.New("ratifier failed")
	ErrRatifierUnauthorized                  = errors.New("ratifier unauthorized")
	ErrRecoveryCloseFactorConditionsViolated = errors.New("recovery close factor conditions violated")
	ErrSStore2DeploymentFailed               = errors.New("sstore2 deployment failed")
	ErrSelfTake                              = errors.New("self take")
	ErrSellerGatedFromIncreasingDebt         = errors.New("seller gated from increasing debt")
	ErrSellerIsLiquidatable                  = errors.New("seller is liquidatable")
	ErrSettlementFeeAboveMax                 = errors.New("settlement fee above max")
	ErrTakerUnauthorized                     = errors.New("taker unauthorized")
	ErrTickNotAccessible                     = errors.New("tick not accessible")
	ErrTickOutOfRange                        = errors.New("tick out of range")
	ErrTooManyActivatedCollaterals           = errors.New("too many activated collaterals")
	ErrTooManyCollateralParams               = errors.New("too many collateral params")
	ErrUnhealthyBorrower                     = errors.New("unhealthy borrower")
	ErrUnusedReceiverMustBeZero              = errors.New("unused receiver must be zero")
	ErrWrongBuyCallbackReturnValue           = errors.New("wrong buy callback return value")
	ErrWrongFlashLoanCallbackReturnValue     = errors.New("wrong flash loan callback return value")
	ErrWrongLiquidateCallbackReturnValue     = errors.New("wrong liquidate callback return value")
	ErrWrongRepayCallbackReturnValue         = errors.New("wrong repay callback return value")
	ErrWrongSellCallbackReturnValue          = errors.New("wrong sell callback return value")
)

// midnightRevertErrors maps the custom errors of IMidnight, IdLib, TickLib and UtilsLib; Unauthorized, CastOverflow and the SafeTransferLib errors share Vault V2's selectors.
var midnightRevertErrors = map[abi.Selector]error{
	abi.NewError("AlreadyConsumed", nil).Selector():                       ErrAlreadyConsumed,
	abi.NewError("BuyerGatedFromIncreasingCredit", nil).Selector():        ErrBuyerGatedFromIncreasingCredit,
	abi.NewError("CannotIncreaseDebtPostMaturity", nil).Selector():        ErrCannotIncreaseDebtPostMaturity,
	abi.NewError("CollateralParamsNotSorted", nil).Selector():             ErrCollateralParamsNotSorted,
	abi.NewError("ConsumedAssets", nil).Selector():                        ErrConsumedAssets,
	abi.NewError("ConsumedUnits", nil).Selector():                         ErrConsumedUnits,
	abi.NewError("ContinuousFeeAboveMax", nil).Selector():                 ErrContinuousFeeAboveMax,
	abi.NewError("ContinuousFeeAboveOfferCap", nil).Selector():            ErrContinuousFeeAboveOfferCap,
	abi.NewError("FeeNotMultipleOfFeeCbp", nil).Selector():                ErrFeeNotMultipleOfFeeCbp,
	abi.NewError("InconsistentInput", nil).Selector():                     ErrInconsistentInput,
	abi.NewError("InvalidChainId", nil).Selector():                        ErrInvalidChainID,
	abi.NewError("InvalidFeeIndex", nil).Selector():                       ErrInvalidFeeIndex,
	abi.NewError("InvalidLiquidationCursor", nil).Selector():              ErrInvalidLiquidationCursor,
	abi.NewError("InvalidLltv", nil).Selector():                           ErrInvalidLltv,
	abi.NewError("InvalidMaxLif", nil).Selector():                         ErrInvalidMaxLif,
	abi.NewError("InvalidMidnight", nil).Selector():                       ErrInvalidMidnight,
	abi.NewError("InvalidOfferCaps", nil).Selector():                      ErrInvalidOfferCaps,
	abi.NewError("InvalidTickSpacing", nil).Selector():                    ErrInvalidTickSpacing,
	abi.NewError("LiquidationCursorNotEnabled", nil).Selector():           ErrLiquidationCursorNotEnabled,
	abi.NewError("LiquidatorGatedFromLiquidating", nil).Selector():        ErrLiquidatorGatedFromLiquidating,
	abi.NewError("LltvNotEnabled", nil).Selector():                        ErrLltvNotEnabled,
	abi.NewError("MakerCreditOrDebtIncreased", nil).Selector():            ErrMakerCreditOrDebtIncreased,
	abi.NewError("MarketLossFactorMaxedOut", nil).Selector():              ErrMarketLossFactorMaxedOut,
	abi.NewError("MarketNotCreated", nil).Selector():                      ErrMarketNotCreated,
	abi.NewError("MaturityTooFar", nil).Selector():                        ErrMaturityTooFar,
	abi.NewError("MaxLifTooHigh", nil).Selector():                         ErrMaxLifTooHigh,
	abi.NewError("NoCollateralParams", nil).Selector():                    ErrNoCollateralParams,
	abi.NewError("NotBorrower", nil).Selector():                           ErrNotBorrower,
	abi.NewError("NotLiquidatable", nil).Selector():                       ErrNotLiquidatable,
	abi.NewError("OfferExpired", nil).Selector():                          ErrOfferExpired,
	abi.NewError("OfferNotStarted", nil).Selector():                       ErrOfferNotStarted,
	abi.NewError("OnlyConfigurator", nil).Selector():                      ErrOnlyConfigurator,
	abi.NewError("OnlyFeeClaimer", nil).Selector():                        ErrOnlyFeeClaimer,
	abi.NewError("OnlyFeeSetter", nil).Selector():                         ErrOnlyFeeSetter,
	abi.NewError("OnlyTickSpacingSetter", nil).Selector():                 ErrOnlyTickSpacingSetter,
	abi.NewError("PriceGreaterThanOne", nil).Selector():                   ErrPriceGreaterThanOne,
	abi.NewError("RatifierFailed", nil).Selector():                        ErrRatifierFailed,
	abi.NewError("RatifierUnauthorized", nil).Selector():                  ErrRatifierUnauthorized,
	abi.NewError("RecoveryCloseFactorConditionsViolated", nil).Selector(): ErrRecoveryCloseFactorConditionsViolated,
	abi.NewError("SStore2DeploymentFailed", nil).Selector():               ErrSStore2DeploymentFailed,
	abi.NewError("SelfTake", nil).Selector():                              ErrSelfTake,
	abi.NewError("SellerGatedFromIncreasingDebt", nil).Selector():         ErrSellerGatedFromIncreasingDebt,
	abi.NewError("SellerIsLiquidatable", nil).Selector():                  ErrSellerIsLiquidatable,
	abi.NewError("SettlementFeeAboveMax", nil).Selector():                 ErrSettlementFeeAboveMax,
	abi.NewError("TakerUnauthorized", nil).Selector():                     ErrTakerUnauthorized,
	abi.NewError("TickNotAccessible", nil).Selector():                     ErrTickNotAccessible,
	abi.NewError("TickOutOfRange", nil).Selector():                        ErrTickOutOfRange,
	abi.NewError("TooManyActivatedCollaterals", nil).Selector():           ErrTooManyActivatedCollaterals,
	abi.NewError("TooManyCollateralParams", nil).Selector():               ErrTooManyCollateralParams,
	abi.NewError("UnhealthyBorrower", nil).Selector():                     ErrUnhealthyBorrower,
	abi.NewError("UnusedReceiverMustBeZero", nil).Selector():              ErrUnusedReceiverMustBeZero,
	abi.NewError("WrongBuyCallbackReturnValue", nil).Selector():           ErrWrongBuyCallbackReturnValue,
	abi.NewError("WrongFlashLoanCallbackReturnValue", nil).Selector():     ErrWrongFlashLoanCallbackReturnValue,
	abi.NewError("WrongLiquidateCallbackReturnValue", nil).Selector():     ErrWrongLiquidateCallbackReturnValue,
	abi.NewError("WrongRepayCallbackReturnValue", nil).Selector():         ErrWrongRepayCallbackReturnValue,
	abi.NewError("WrongSellCallbackReturnValue", nil).Selector():          ErrWrongSellCallbackReturnValue,
}

// EncodeMidnightConfigurator returns the calldata for configurator().
func EncodeMidnightConfigurator() []byte {
	return midnightConfiguratorFn.SelectorBytes()
}

// EncodeMidnightFeeSetter returns the calldata for feeSetter().
func EncodeMidnightFeeSetter() []byte {
	return midnightFeeSetterFn.SelectorBytes()
}

// EncodeMidnightFeeClaimer returns the calldata for feeClaimer().
func EncodeMidnightFeeClaimer() []byte {
	return midnightFeeClaimerFn.SelectorBytes()
}

// EncodeMidnightTickSpacingSetter returns the calldata for tickSpacingSetter().
func EncodeMidnightTickSpacingSetter() []byte {
	return midnightTickSpacingSetterFn.SelectorBytes()
}

// DecodeMidnightRole decodes the address returned by configurator, feeSetter, feeClaimer and tickSpacingSetter.
func DecodeMidnightRole(data []byte) (*types.Address, error) {
	out, err := midnightConfiguratorFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("morpho: decodeMidnightRole: %w", err)
	}
	return out, nil
}

// EncodeMidnightIsLltvEnabled returns the calldata for isLltvEnabled(lltv).
func EncodeMidnightIsLltvEnabled(lltv *big.Int) ([]byte, error) {
	data, err := midnightIsLltvEnabledFn.EncodeCall(lltv)
	if err != nil {
		return nil, fmt.Errorf("morpho: encodeMidnightIsLltvEnabled: %w", err)
	}
	return data, nil
}

// EncodeMidnightIsLiquidationCursorEnabled returns the calldata for isLiquidationCursorEnabled(liquidationCursor).
func EncodeMidnightIsLiquidationCursorEnabled(liquidationCursor *big.Int) ([]byte, error) {
	data, err := midnightIsLiquidationCursorEnabledFn.EncodeCall(liquidationCursor)
	if err != nil {
		return nil, fmt.Errorf("morpho: encodeMidnightIsLiquidationCursorEnabled: %w", err)
	}
	return data, nil
}

// EncodeMidnightIsAuthorized returns the calldata for isAuthorized(authorizer, authorized).
func EncodeMidnightIsAuthorized(authorizer, authorized *types.Address) ([]byte, error) {
	data, err := midnightIsAuthorizedFn.EncodeCall(authorizer, authorized)
	if err != nil {
		return nil, fmt.Errorf("morpho: encodeMidnightIsAuthorized: %w", err)
	}
	return data, nil
}

// EncodeMidnightLiquidationLocked returns the calldata for liquidationLocked(id, user).
func EncodeMidnightLiquidationLocked(id *types.Hash, user *types.Address) ([]byte, error) {
	if id == nil {
		return nil, errors.New("morpho: encodeMidnightLiquidationLocked: id is nil")
	}
	data, err := midnightLiquidationLockedFn.EncodeCall(id.Bytes(), user)
	if err != nil {
		return nil, fmt.Errorf("morpho: encodeMidnightLiquidationLocked: %w", err)
	}
	return data, nil
}

// EncodeMidnightIsHealthy returns the calldata for isHealthy(market, id, borrower) with the id computed from market.
func EncodeMidnightIsHealthy(market *MidnightMarket, borrower *types.Address) ([]byte, error) {
	value, err := market.Value()
	if err != nil {
		return nil, fmt.Errorf("morpho: encodeMidnightIsHealthy: %w", err)
	}
	id, err := market.ID()
	if err != nil {
		return nil, fmt.Errorf("morpho: encodeMidnightIsHealthy: %w", err)
	}
	data, err := midnightIsHealthyFn.EncodeCall(value, id.Bytes(), borrower)
	if err != nil {
		return nil, fmt.Errorf("morpho: encodeMidnightIsHealthy: %w", err)
	}
	return data, nil
}

// DecodeMidnightBool decodes the bool returned by isLltvEnabled, isLiquidationCursorEnabled, isAuthorized, liquidationLocked and isHealthy.
func DecodeMidnightBool(data []byte) (bool, error) {
	out, err := midnightIsAuthorizedFn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("morpho: decodeMidnightBool: %w", err)
	}
	return out, nil
}

// EncodeMidnightConsumed returns the calldata for consumed(user, group).
func EncodeMidnightConsumed(user *types.Address, group *types.Hash) ([]byte, error) {
	if group == nil {
		return nil, errors.New("morpho: encodeMidnightConsumed: group is nil")
	}
	data, err := midnightConsumedFn.EncodeCall(user, group.Bytes())
	if err != nil {
		return nil, fmt.Errorf("morpho: encodeMidnightConsumed: %w", err)
	}
	return data, nil
}

// EncodeMidnightCollateral returns the calldata for collateral(id, user, index).
func EncodeMidnightCollateral(id *types.Hash, user *types.Address, index int) ([]byte, error) {
	if id == nil {
		return nil, errors.New("morpho: encodeMidnightCollateral: id is nil")
	}
	if index < 0 {
		return nil, fmt.Errorf("morpho: encodeMidnightCollateral: collateral index %d is negative", index)
	}
	data, err := midnightCollateralFn.EncodeCall(id.Bytes(), user, big.NewInt(int64(index)))
	if err != nil {
		return nil, fmt.Errorf("morpho: encodeMidnightCollateral: %w", err)
	}
	return data, nil
}

// DecodeMidnightUint128 decodes the uint128 returned by consumed and collateral.
func DecodeMidnightUint128(data []byte) (*big.Int, error) {
	out, err := midnightConsumedFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("morpho: decodeMidnightUint128: %w", err)
	}
	return out, nil
}

// EncodeMidnightDefaultSettlementFeeCbp returns the calldata for defaultSettlementFeeCbp(loanToken, index).
func EncodeMidnightDefaultSettlementFeeCbp(loanToken *types.Address, index int) ([]byte, error) {
	if index < 0 {
		return nil, fmt.Errorf("morpho: encodeMidnightDefaultSettlementFeeCbp: index %d is negative", index)
	}
	data, err := midnightDefaultSettlementFeeCbpFn.EncodeCall(loanToken, big.NewInt(int64(index)))
	if err != nil {
		return nil, fmt.Errorf("morpho: encodeMidnightDefaultSettlementFeeCbp: %w", err)
	}
	return data, nil
}

// DecodeMidnightDefaultSettlementFeeCbp decodes the return data of defaultSettlementFeeCbp, in cbp.
func DecodeMidnightDefaultSettlementFeeCbp(data []byte) (uint16, error) {
	out, err := midnightDefaultSettlementFeeCbpFn.DecodeSingleReturn[uint16](data)
	if err != nil {
		return 0, fmt.Errorf("morpho: decodeMidnightDefaultSettlementFeeCbp: %w", err)
	}
	return out, nil
}

// EncodeMidnightDefaultContinuousFee returns the calldata for defaultContinuousFee(loanToken).
func EncodeMidnightDefaultContinuousFee(loanToken *types.Address) ([]byte, error) {
	data, err := midnightDefaultContinuousFeeFn.EncodeCall(loanToken)
	if err != nil {
		return nil, fmt.Errorf("morpho: encodeMidnightDefaultContinuousFee: %w", err)
	}
	return data, nil
}

// DecodeMidnightDefaultContinuousFee decodes the return data of defaultContinuousFee, a WAD rate per second.
func DecodeMidnightDefaultContinuousFee(data []byte) (uint32, error) {
	out, err := midnightDefaultContinuousFeeFn.DecodeSingleReturn[uint32](data)
	if err != nil {
		return 0, fmt.Errorf("morpho: decodeMidnightDefaultContinuousFee: %w", err)
	}
	return out, nil
}

// EncodeMidnightPosition returns the calldata for position(id, user).
func EncodeMidnightPosition(id *types.Hash, user *types.Address) ([]byte, error) {
	if id == nil {
		return nil, errors.New("morpho: encodeMidnightPosition: id is nil")
	}
	data, err := midnightPositionFn.EncodeCall(id.Bytes(), user)
	if err != nil {
		return nil, fmt.Errorf("morpho: encodeMidnightPosition: %w", err)
	}
	return data, nil
}

// DecodeMidnightPosition decodes the return data of position into a MidnightPosition.
func DecodeMidnightPosition(data []byte) (*MidnightPosition, error) {
	vals, err := midnightPositionFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("morpho: decodeMidnightPosition: %w", err)
	}
	credit, ok := vals[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("morpho: decodeMidnightPosition: unexpected decoded type for credit: %T", vals[0])
	}
	pendingFee, ok := vals[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("morpho: decodeMidnightPosition: unexpected decoded type for pendingFee: %T", vals[1])
	}
	lastLossFactor, ok := vals[2].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("morpho: decodeMidnightPosition: unexpected decoded type for lastLossFactor: %T", vals[2])
	}
	lastAccrual, ok := vals[3].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("morpho: decodeMidnightPosition: unexpected decoded type for lastAccrual: %T", vals[3])
	}
	debt, ok := vals[4].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("morpho: decodeMidnightPosition: unexpected decoded type for debt: %T", vals[4])
	}
	bitmap, ok := vals[5].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("morpho: decodeMidnightPosition: unexpected decoded type for collateralBitmap: %T", vals[5])
	}
	return NewMidnightPosition(credit, pendingFee, lastLossFactor, lastAccrual, debt, bitmap), nil
}

// EncodeMidnightMarketState returns the calldata for marketState(id).
func EncodeMidnightMarketState(id *types.Hash) ([]byte, error) {
	if id == nil {
		return nil, errors.New("morpho: encodeMidnightMarketState: id is nil")
	}
	data, err := midnightMarketStateFn.EncodeCall(id.Bytes())
	if err != nil {
		return nil, fmt.Errorf("morpho: encodeMidnightMarketState: %w", err)
	}
	return data, nil
}

// DecodeMidnightMarketState decodes the return data of marketState into a MidnightMarketState.
func DecodeMidnightMarketState(data []byte) (*MidnightMarketState, error) {
	vals, err := midnightMarketStateFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("morpho: decodeMidnightMarketState: %w", err)
	}
	totalUnits, ok := vals[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("morpho: decodeMidnightMarketState: unexpected decoded type for totalUnits: %T", vals[0])
	}
	lossFactor, ok := vals[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("morpho: decodeMidnightMarketState: unexpected decoded type for lossFactor: %T", vals[1])
	}
	withdrawable, ok := vals[2].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("morpho: decodeMidnightMarketState: unexpected decoded type for withdrawable: %T", vals[2])
	}
	continuousFeeCredit, ok := vals[3].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("morpho: decodeMidnightMarketState: unexpected decoded type for continuousFeeCredit: %T", vals[3])
	}
	var cbps [7]uint16
	if cbps[0], ok = vals[4].(uint16); !ok {
		return nil, fmt.Errorf("morpho: decodeMidnightMarketState: unexpected decoded type for settlementFeeCbp0: %T", vals[4])
	}
	if cbps[1], ok = vals[5].(uint16); !ok {
		return nil, fmt.Errorf("morpho: decodeMidnightMarketState: unexpected decoded type for settlementFeeCbp1: %T", vals[5])
	}
	if cbps[2], ok = vals[6].(uint16); !ok {
		return nil, fmt.Errorf("morpho: decodeMidnightMarketState: unexpected decoded type for settlementFeeCbp2: %T", vals[6])
	}
	if cbps[3], ok = vals[7].(uint16); !ok {
		return nil, fmt.Errorf("morpho: decodeMidnightMarketState: unexpected decoded type for settlementFeeCbp3: %T", vals[7])
	}
	if cbps[4], ok = vals[8].(uint16); !ok {
		return nil, fmt.Errorf("morpho: decodeMidnightMarketState: unexpected decoded type for settlementFeeCbp4: %T", vals[8])
	}
	if cbps[5], ok = vals[9].(uint16); !ok {
		return nil, fmt.Errorf("morpho: decodeMidnightMarketState: unexpected decoded type for settlementFeeCbp5: %T", vals[9])
	}
	if cbps[6], ok = vals[10].(uint16); !ok {
		return nil, fmt.Errorf("morpho: decodeMidnightMarketState: unexpected decoded type for settlementFeeCbp6: %T", vals[10])
	}
	continuousFee, ok := vals[11].(uint32)
	if !ok {
		return nil, fmt.Errorf("morpho: decodeMidnightMarketState: unexpected decoded type for continuousFee: %T", vals[11])
	}
	tickSpacing, ok := vals[12].(uint8)
	if !ok {
		return nil, fmt.Errorf("morpho: decodeMidnightMarketState: unexpected decoded type for tickSpacing: %T", vals[12])
	}
	return NewMidnightMarketState(totalUnits, lossFactor, withdrawable, continuousFeeCredit, cbps, continuousFee, tickSpacing), nil
}

// EncodeMidnightToMarket returns the calldata for toMarket(id).
func EncodeMidnightToMarket(id *types.Hash) ([]byte, error) {
	if id == nil {
		return nil, errors.New("morpho: encodeMidnightToMarket: id is nil")
	}
	data, err := midnightToMarketFn.EncodeCall(id.Bytes())
	if err != nil {
		return nil, fmt.Errorf("morpho: encodeMidnightToMarket: %w", err)
	}
	return data, nil
}

// DecodeMidnightToMarket decodes the return data of toMarket into a MidnightMarket.
func DecodeMidnightToMarket(data []byte) (*MidnightMarket, error) {
	vals, err := midnightToMarketFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("morpho: decodeMidnightToMarket: %w", err)
	}
	m, err := MidnightMarketFromValue(vals[0])
	if err != nil {
		return nil, fmt.Errorf("morpho: decodeMidnightToMarket: %w", err)
	}
	return m, nil
}

// EncodeMidnightSettlementFee returns the calldata for settlementFee(id, timeToMaturity).
func EncodeMidnightSettlementFee(id *types.Hash, timeToMaturity *big.Int) ([]byte, error) {
	if id == nil {
		return nil, errors.New("morpho: encodeMidnightSettlementFee: id is nil")
	}
	data, err := midnightSettlementFeeFn.EncodeCall(id.Bytes(), timeToMaturity)
	if err != nil {
		return nil, fmt.Errorf("morpho: encodeMidnightSettlementFee: %w", err)
	}
	return data, nil
}

// DecodeMidnightSettlementFee decodes the return data of settlementFee, in WAD.
func DecodeMidnightSettlementFee(data []byte) (*big.Int, error) {
	out, err := midnightSettlementFeeFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("morpho: decodeMidnightSettlementFee: %w", err)
	}
	return out, nil
}

// EncodeMidnightUpdatePositionView returns the calldata for updatePositionView(market, id, user) with the id computed from market.
func EncodeMidnightUpdatePositionView(market *MidnightMarket, user *types.Address) ([]byte, error) {
	value, err := market.Value()
	if err != nil {
		return nil, fmt.Errorf("morpho: encodeMidnightUpdatePositionView: %w", err)
	}
	id, err := market.ID()
	if err != nil {
		return nil, fmt.Errorf("morpho: encodeMidnightUpdatePositionView: %w", err)
	}
	data, err := midnightUpdatePositionViewFn.EncodeCall(value, id.Bytes(), user)
	if err != nil {
		return nil, fmt.Errorf("morpho: encodeMidnightUpdatePositionView: %w", err)
	}
	return data, nil
}

// EncodeMidnightUpdatePosition returns the calldata for updatePosition(market, user), which anyone may send.
func EncodeMidnightUpdatePosition(market *MidnightMarket, user *types.Address) ([]byte, error) {
	value, err := market.Value()
	if err != nil {
		return nil, fmt.Errorf("morpho: encodeMidnightUpdatePosition: %w", err)
	}
	data, err := midnightUpdatePositionFn.EncodeCall(value, user)
	if err != nil {
		return nil, fmt.Errorf("morpho: encodeMidnightUpdatePosition: %w", err)
	}
	return data, nil
}

// DecodeMidnightUpdatedPosition decodes the (newCredit, newPendingFee, accruedFee) return data of updatePositionView and updatePosition.
func DecodeMidnightUpdatedPosition(data []byte) (*MidnightUpdatedPosition, error) {
	vals, err := midnightUpdatePositionViewFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("morpho: decodeMidnightUpdatedPosition: %w", err)
	}
	credit, ok := vals[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("morpho: decodeMidnightUpdatedPosition: unexpected decoded type for newCredit: %T", vals[0])
	}
	pendingFee, ok := vals[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("morpho: decodeMidnightUpdatedPosition: unexpected decoded type for newPendingFee: %T", vals[1])
	}
	accruedFee, ok := vals[2].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("morpho: decodeMidnightUpdatedPosition: unexpected decoded type for accruedFee: %T", vals[2])
	}
	return NewMidnightUpdatedPosition(credit, pendingFee, accruedFee), nil
}

// EncodeMidnightTouchMarket returns the calldata for touchMarket(market), which creates the market on first use.
func EncodeMidnightTouchMarket(market *MidnightMarket) ([]byte, error) {
	value, err := market.Value()
	if err != nil {
		return nil, fmt.Errorf("morpho: encodeMidnightTouchMarket: %w", err)
	}
	data, err := midnightTouchMarketFn.EncodeCall(value)
	if err != nil {
		return nil, fmt.Errorf("morpho: encodeMidnightTouchMarket: %w", err)
	}
	return data, nil
}

// DecodeMidnightTouchMarket decodes the market id touchMarket returns.
func DecodeMidnightTouchMarket(data []byte) (*types.Hash, error) {
	out, err := midnightTouchMarketFn.DecodeSingleReturn[[]byte](data)
	if err != nil {
		return nil, fmt.Errorf("morpho: decodeMidnightTouchMarket: %w", err)
	}
	return types.NewHashFromBytes(out), nil
}

// EncodeMidnightWithdraw returns the calldata for withdraw(market, units, onBehalf, receiver).
func EncodeMidnightWithdraw(market *MidnightMarket, units *big.Int, onBehalf, receiver *types.Address) ([]byte, error) {
	value, err := market.Value()
	if err != nil {
		return nil, fmt.Errorf("morpho: encodeMidnightWithdraw: %w", err)
	}
	data, err := midnightWithdrawFn.EncodeCall(value, units, onBehalf, receiver)
	if err != nil {
		return nil, fmt.Errorf("morpho: encodeMidnightWithdraw: %w", err)
	}
	return data, nil
}

// EncodeMidnightRepay returns the calldata for repay(market, units, onBehalf, address(0), "") without a callback.
func EncodeMidnightRepay(market *MidnightMarket, units *big.Int, onBehalf *types.Address) ([]byte, error) {
	value, err := market.Value()
	if err != nil {
		return nil, fmt.Errorf("morpho: encodeMidnightRepay: %w", err)
	}
	data, err := midnightRepayFn.EncodeCall(value, units, onBehalf, types.ZeroAddress(), []byte{})
	if err != nil {
		return nil, fmt.Errorf("morpho: encodeMidnightRepay: %w", err)
	}
	return data, nil
}

// EncodeMidnightSupplyCollateral returns the calldata for supplyCollateral(market, index, assets, onBehalf).
func EncodeMidnightSupplyCollateral(market *MidnightMarket, index int, assets *big.Int, onBehalf *types.Address) ([]byte, error) {
	value, err := market.Value()
	if err != nil {
		return nil, fmt.Errorf("morpho: encodeMidnightSupplyCollateral: %w", err)
	}
	if err := market.ValidateIndex(index); err != nil {
		return nil, fmt.Errorf("morpho: encodeMidnightSupplyCollateral: %w", err)
	}
	data, err := midnightSupplyCollateralFn.EncodeCall(value, big.NewInt(int64(index)), assets, onBehalf)
	if err != nil {
		return nil, fmt.Errorf("morpho: encodeMidnightSupplyCollateral: %w", err)
	}
	return data, nil
}

// EncodeMidnightWithdrawCollateral returns the calldata for withdrawCollateral(market, index, assets, onBehalf, receiver).
func EncodeMidnightWithdrawCollateral(market *MidnightMarket, index int, assets *big.Int, onBehalf, receiver *types.Address) ([]byte, error) {
	value, err := market.Value()
	if err != nil {
		return nil, fmt.Errorf("morpho: encodeMidnightWithdrawCollateral: %w", err)
	}
	if err := market.ValidateIndex(index); err != nil {
		return nil, fmt.Errorf("morpho: encodeMidnightWithdrawCollateral: %w", err)
	}
	data, err := midnightWithdrawCollateralFn.EncodeCall(value, big.NewInt(int64(index)), assets, onBehalf, receiver)
	if err != nil {
		return nil, fmt.Errorf("morpho: encodeMidnightWithdrawCollateral: %w", err)
	}
	return data, nil
}

// EncodeMidnightSetIsAuthorized returns the calldata for setIsAuthorized(authorized, newIsAuthorized, onBehalf).
func EncodeMidnightSetIsAuthorized(authorized *types.Address, newIsAuthorized bool, onBehalf *types.Address) ([]byte, error) {
	data, err := midnightSetIsAuthorizedFn.EncodeCall(authorized, newIsAuthorized, onBehalf)
	if err != nil {
		return nil, fmt.Errorf("morpho: encodeMidnightSetIsAuthorized: %w", err)
	}
	return data, nil
}

// EncodeMidnightMulticall returns the calldata for multicall(calls), which delegatecalls each Midnight call in order as the sender.
func EncodeMidnightMulticall(calls [][]byte) ([]byte, error) {
	args := make([]any, 0, len(calls))
	for _, c := range calls {
		args = append(args, c)
	}
	data, err := midnightMulticallFn.EncodeCall(args)
	if err != nil {
		return nil, fmt.Errorf("morpho: encodeMidnightMulticall: %w", err)
	}
	return data, nil
}
