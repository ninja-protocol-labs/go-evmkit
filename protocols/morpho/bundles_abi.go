package morpho

import (
	"errors"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// Tuples from TokenLib, IBlueBundlesV1 and IMorpho as the bundles take them.
var (
	tokenPermitTuple         = abi.Tuple(abi.Uint8, abi.Bytes)
	sharesPermitTuple        = abi.Tuple(abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint8, abi.Bytes32, abi.Bytes32)
	signedAuthorizationTuple = abi.Tuple(signatureTuple, abi.Uint256, abi.Uint256)
	publicAllocationsTuple   = abi.Tuple(abi.Address, abi.Address, marketParamsTuple, abi.Bool, abi.Address, marketParamsTuple, abi.Uint128, abi.Uint64)
	erc2612PermitDataTypes   = abi.NewTypes(abi.Uint256, abi.Uint8, abi.Bytes32, abi.Bytes32)
	permit2PermitDataTypes   = abi.NewTypes(abi.Uint256, abi.Uint256, abi.Bytes)
	adapterMarketIDTypes     = abi.NewTypes(abi.String, abi.Address, marketParamsTuple)
)

// Function signatures from IVaultBundlesV1, IVaultExitBundlesV1, IBlueBundlesV1 and IBluePublicAllocator.
var (
	vaultBundlesDepositFn                   = abi.NewFunction("vaultBundlesV1Deposit", abi.NewTypes(abi.Address, abi.Uint256, abi.Uint256, tokenPermitTuple, abi.Uint256, abi.Address, abi.Uint256), nil)
	vaultBundlesWithdrawFn                  = abi.NewFunction("vaultBundlesV1Withdraw", abi.NewTypes(abi.Address, abi.Uint256, abi.Uint256, sharesPermitTuple, abi.Uint256, abi.Address, abi.Uint256), nil)
	vaultBundlesMigrateFn                   = abi.NewFunction("vaultBundlesV1Migrate", abi.NewTypes(abi.Address, abi.Address, abi.Uint256, abi.Uint256, abi.Uint256, sharesPermitTuple, abi.Uint256, abi.Address, abi.Uint256), nil)
	vaultExitForceWithdrawFn                = abi.NewFunction("vaultExitBundlesV1ForceWithdrawVaultV2", abi.NewTypes(abi.Address, abi.Address, abi.Uint256, abi.Uint256, sharesPermitTuple, abi.Uint256, abi.Address, abi.Uint256), nil)
	vaultExitInKindRedemptionFn             = abi.NewFunction("vaultExitBundlesV1InKindRedemptionVaultV2", abi.NewTypes(abi.Address, abi.Address, abi.Slice(marketParamsTuple), abi.Uint256, sharesPermitTuple, abi.Uint256), nil)
	blueBundlesSupplyFn                     = abi.NewFunction("blueBundlesV1Supply", abi.NewTypes(marketParamsTuple, abi.Uint256, tokenPermitTuple, abi.Uint256, abi.Address, abi.Uint256), nil)
	blueBundlesWithdrawFn                   = abi.NewFunction("blueBundlesV1Withdraw", abi.NewTypes(marketParamsTuple, abi.Uint256, abi.Uint256, signedAuthorizationTuple, abi.Slice(publicAllocationsTuple), abi.Uint256, abi.Address, abi.Uint256), nil)
	blueBundlesSupplyCollateralAndBorrowFn  = abi.NewFunction("blueBundlesV1SupplyCollateralAndBorrow", abi.NewTypes(marketParamsTuple, abi.Uint256, abi.Uint256, abi.Uint256, tokenPermitTuple, signedAuthorizationTuple, abi.Slice(publicAllocationsTuple), abi.Uint256, abi.Address, abi.Uint256), nil)
	blueBundlesRepayAndWithdrawCollateralFn = abi.NewFunction("blueBundlesV1RepayAndWithdrawCollateral", abi.NewTypes(marketParamsTuple, abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256, tokenPermitTuple, signedAuthorizationTuple, abi.Uint256, abi.Address, abi.Uint256), nil)
	blueBundlesMigrateBorrowPositionFn      = abi.NewFunction("blueBundlesV1MigrateBorrowPosition", abi.NewTypes(marketParamsTuple, marketParamsTuple, abi.Uint256, signedAuthorizationTuple, abi.Slice(publicAllocationsTuple), abi.Uint256, abi.Address, abi.Uint256), nil)
	allocatorAbsoluteCapFn                  = abi.NewFunction("absoluteCap", abi.NewTypes(abi.Address, abi.Bytes32), abi.NewTypes(abi.Uint256))
	allocatorCanPullFromMarketFn            = abi.NewFunction("canPullFromMarket", abi.NewTypes(abi.Address, abi.Bytes32), abi.NewTypes(abi.Bool))
	allocatorIsActiveAdapterFn              = abi.NewFunction("isActiveAdapter", abi.NewTypes(abi.Address, abi.Address), abi.NewTypes(abi.Bool))
	allocatorVaultDataFn                    = abi.NewFunction("vaultData", abi.NewTypes(abi.Address), abi.NewTypes(abi.Bool, abi.Uint64))
	allocatorReallocateFn                   = abi.NewFunction("reallocate", abi.NewTypes(abi.Address, abi.Address, marketParamsTuple, abi.Address, marketParamsTuple, abi.Uint128, abi.Uint64), nil)
	allocatorAllocateFromIdleFn             = abi.NewFunction("allocateFromIdle", abi.NewTypes(abi.Address, abi.Address, marketParamsTuple, abi.Uint128, abi.Uint64), nil)
)

// Events from IBluePublicAllocator that a caller of reallocate or allocateFromIdle sees.
var (
	allocatorReallocateEvent = abi.NewEvent("Reallocate", []abi.EventParam{
		{Type: abi.Address},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address},
		{Type: abi.Bytes32, Indexed: true},
		{Type: abi.Address},
		{Type: abi.Bytes32, Indexed: true},
		{Type: abi.Uint128},
		{Type: abi.Uint256},
	}, false)
	allocatorAllocateFromIdleEvent = abi.NewEvent("AllocateFromIdle", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address},
		{Type: abi.Bytes32, Indexed: true},
		{Type: abi.Uint128},
		{Type: abi.Uint256},
	}, false)
)

// Sentinels for the custom errors of the bundles, TokenLib and the public allocator that Vault V2 does not share.
var (
	ErrAdapterNotPartOfVault       = errors.New("adapter not part of vault")
	ErrAlreadyInitiated            = errors.New("already initiated")
	ErrBothNativeAndToken          = errors.New("both native and token")
	ErrCannotPullFromIdle          = errors.New("cannot pull from idle")
	ErrCannotPullFromMarket        = errors.New("cannot pull from market")
	ErrDeadlinePassed              = errors.New("deadline passed")
	ErrInactiveAdapter             = errors.New("inactive adapter")
	ErrInconsistentAmountAndNative = errors.New("inconsistent amount and native")
	ErrInconsistentAssets          = errors.New("inconsistent assets")
	ErrInconsistentBorrowInput     = errors.New("inconsistent borrow input")
	ErrInconsistentTokens          = errors.New("inconsistent tokens")
	ErrIncorrectPenalty            = errors.New("incorrect penalty")
	ErrInvalidAdaptersLength       = errors.New("invalid adapters length")
	ErrLtvExceeded                 = errors.New("ltv exceeded")
	ErrMorphoMismatch              = errors.New("morpho mismatch")
	ErrNativeTransferFailed        = errors.New("native transfer failed")
	ErrNotExactlyOneZero           = errors.New("not exactly one zero")
	ErrNotVaultV2                  = errors.New("not vault v2")
	ErrPctExceeded                 = errors.New("pct exceeded")
	ErrSlippageExceeded            = errors.New("slippage exceeded")
	ErrUnauthorizedCallback        = errors.New("unauthorized callback")
)

var bundlesRevertErrors = map[abi.Selector]error{
	abi.NewError("AdapterNotPartOfVault", nil).Selector():       ErrAdapterNotPartOfVault,
	abi.NewError("AlreadyInitiated", nil).Selector():            ErrAlreadyInitiated,
	abi.NewError("BothNativeAndToken", nil).Selector():          ErrBothNativeAndToken,
	abi.NewError("CannotPullFromIdle", nil).Selector():          ErrCannotPullFromIdle,
	abi.NewError("CannotPullFromMarket", nil).Selector():        ErrCannotPullFromMarket,
	abi.NewError("DeadlinePassed", nil).Selector():              ErrDeadlinePassed,
	abi.NewError("InactiveAdapter", nil).Selector():             ErrInactiveAdapter,
	abi.NewError("InconsistentAmountAndNative", nil).Selector(): ErrInconsistentAmountAndNative,
	abi.NewError("InconsistentAssets", nil).Selector():          ErrInconsistentAssets,
	abi.NewError("InconsistentBorrowInput", nil).Selector():     ErrInconsistentBorrowInput,
	abi.NewError("InconsistentTokens", nil).Selector():          ErrInconsistentTokens,
	abi.NewError("IncorrectPenalty", nil).Selector():            ErrIncorrectPenalty,
	abi.NewError("InvalidAdaptersLength", nil).Selector():       ErrInvalidAdaptersLength,
	abi.NewError("LtvExceeded", nil).Selector():                 ErrLtvExceeded,
	abi.NewError("MorphoMismatch", nil).Selector():              ErrMorphoMismatch,
	abi.NewError("NativeTransferFailed", nil).Selector():        ErrNativeTransferFailed,
	abi.NewError("NotExactlyOneZero", nil).Selector():           ErrNotExactlyOneZero,
	abi.NewError("NotVaultV2", nil).Selector():                  ErrNotVaultV2,
	abi.NewError("PctExceeded", nil).Selector():                 ErrPctExceeded,
	abi.NewError("SlippageExceeded", nil).Selector():            ErrSlippageExceeded,
	abi.NewError("UnauthorizedCallback", nil).Selector():        ErrUnauthorizedCallback,
}

// EncodeVaultBundlesDeposit returns the calldata for vaultBundlesV1Deposit; a nil permit pulls by allowance and a nil fee charges none.
func EncodeVaultBundlesDeposit(vault *types.Address, assets, maxSharePriceE27 *big.Int, permit *TokenPermit, fee *ReferralFee, deadline *big.Int) ([]byte, error) {
	pct, recipient := fee.Value()
	data, err := vaultBundlesDepositFn.EncodeCall(vault, assets, maxSharePriceE27, permit.Value(), pct, recipient, deadline)
	if err != nil {
		return nil, fmt.Errorf("morpho: encodeVaultBundlesDeposit: %w", err)
	}
	return data, nil
}

// EncodeVaultBundlesWithdraw returns the calldata for vaultBundlesV1Withdraw; a nil permit relies on the share allowance and a nil fee charges none.
func EncodeVaultBundlesWithdraw(vault *types.Address, assets, shares *big.Int, permit *SharesPermit, fee *ReferralFee, deadline *big.Int) ([]byte, error) {
	pct, recipient := fee.Value()
	data, err := vaultBundlesWithdrawFn.EncodeCall(vault, assets, shares, permit.Value(), pct, recipient, deadline)
	if err != nil {
		return nil, fmt.Errorf("morpho: encodeVaultBundlesWithdraw: %w", err)
	}
	return data, nil
}

// EncodeVaultBundlesMigrate returns the calldata for vaultBundlesV1Migrate; a nil permit relies on the share allowance and a nil fee charges none.
func EncodeVaultBundlesMigrate(sourceVault, destVault *types.Address, assets, shares, destMaxSharePriceE27 *big.Int, permit *SharesPermit, fee *ReferralFee, deadline *big.Int) ([]byte, error) {
	pct, recipient := fee.Value()
	data, err := vaultBundlesMigrateFn.EncodeCall(sourceVault, destVault, assets, shares, destMaxSharePriceE27, permit.Value(), pct, recipient, deadline)
	if err != nil {
		return nil, fmt.Errorf("morpho: encodeVaultBundlesMigrate: %w", err)
	}
	return data, nil
}

// EncodeVaultExitForceWithdraw returns the calldata for vaultExitBundlesV1ForceWithdrawVaultV2; a nil permit relies on the share allowance and a nil fee charges none.
func EncodeVaultExitForceWithdraw(vault, adapter *types.Address, exitAssets, minSharePriceE27 *big.Int, permit *SharesPermit, fee *ReferralFee, deadline *big.Int) ([]byte, error) {
	pct, recipient := fee.Value()
	data, err := vaultExitForceWithdrawFn.EncodeCall(vault, adapter, exitAssets, minSharePriceE27, permit.Value(), pct, recipient, deadline)
	if err != nil {
		return nil, fmt.Errorf("morpho: encodeVaultExitForceWithdraw: %w", err)
	}
	return data, nil
}

// EncodeVaultExitInKindRedemption returns the calldata for vaultExitBundlesV1InKindRedemptionVaultV2; a nil permit relies on the share allowance.
func EncodeVaultExitInKindRedemption(vault, adapter *types.Address, paramsList []MarketParams, exitAssets *big.Int, permit *SharesPermit, deadline *big.Int) ([]byte, error) {
	list := make([]any, 0, len(paramsList))
	for i := range paramsList {
		mp, err := (&paramsList[i]).Value()
		if err != nil {
			return nil, fmt.Errorf("morpho: encodeVaultExitInKindRedemption: paramsList[%d]: %w", i, err)
		}
		list = append(list, mp)
	}
	data, err := vaultExitInKindRedemptionFn.EncodeCall(vault, adapter, list, exitAssets, permit.Value(), deadline)
	if err != nil {
		return nil, fmt.Errorf("morpho: encodeVaultExitInKindRedemption: %w", err)
	}
	return data, nil
}

// EncodeBlueBundlesSupply returns the calldata for blueBundlesV1Supply; a nil permit pulls by allowance and a nil fee charges none.
func EncodeBlueBundlesSupply(params *MarketParams, assets *big.Int, permit *TokenPermit, fee *ReferralFee, deadline *big.Int) ([]byte, error) {
	mp, err := params.Value()
	if err != nil {
		return nil, fmt.Errorf("morpho: encodeBlueBundlesSupply: %w", err)
	}
	pct, recipient := fee.Value()
	data, err := blueBundlesSupplyFn.EncodeCall(mp, assets, permit.Value(), pct, recipient, deadline)
	if err != nil {
		return nil, fmt.Errorf("morpho: encodeBlueBundlesSupply: %w", err)
	}
	return data, nil
}

// EncodeBlueBundlesWithdraw returns the calldata for blueBundlesV1Withdraw; a nil authorization relies on an existing one and a nil fee charges none.
func EncodeBlueBundlesWithdraw(params *MarketParams, assets, shares *big.Int, authorization *SignedAuthorization, reallocations []PublicAllocation, fee *ReferralFee, deadline *big.Int) ([]byte, error) {
	mp, err := params.Value()
	if err != nil {
		return nil, fmt.Errorf("morpho: encodeBlueBundlesWithdraw: %w", err)
	}
	allocations := make([]any, 0, len(reallocations))
	for i := range reallocations {
		v, err := (&reallocations[i]).Value()
		if err != nil {
			return nil, fmt.Errorf("morpho: encodeBlueBundlesWithdraw: reallocations[%d]: %w", i, err)
		}
		allocations = append(allocations, v)
	}
	pct, recipient := fee.Value()
	data, err := blueBundlesWithdrawFn.EncodeCall(mp, assets, shares, authorization.Value(), allocations, pct, recipient, deadline)
	if err != nil {
		return nil, fmt.Errorf("morpho: encodeBlueBundlesWithdraw: %w", err)
	}
	return data, nil
}

// EncodeBlueBundlesSupplyCollateralAndBorrow returns the calldata for blueBundlesV1SupplyCollateralAndBorrow; nil permit, authorization and fee submit none.
func EncodeBlueBundlesSupplyCollateralAndBorrow(params *MarketParams, collateralAssets, borrowAssets, maxLtv *big.Int, permit *TokenPermit, authorization *SignedAuthorization, reallocations []PublicAllocation, fee *ReferralFee, deadline *big.Int) ([]byte, error) {
	mp, err := params.Value()
	if err != nil {
		return nil, fmt.Errorf("morpho: encodeBlueBundlesSupplyCollateralAndBorrow: %w", err)
	}
	allocations := make([]any, 0, len(reallocations))
	for i := range reallocations {
		v, err := (&reallocations[i]).Value()
		if err != nil {
			return nil, fmt.Errorf("morpho: encodeBlueBundlesSupplyCollateralAndBorrow: reallocations[%d]: %w", i, err)
		}
		allocations = append(allocations, v)
	}
	pct, recipient := fee.Value()
	data, err := blueBundlesSupplyCollateralAndBorrowFn.EncodeCall(mp, collateralAssets, borrowAssets, maxLtv, permit.Value(), authorization.Value(), allocations, pct, recipient, deadline)
	if err != nil {
		return nil, fmt.Errorf("morpho: encodeBlueBundlesSupplyCollateralAndBorrow: %w", err)
	}
	return data, nil
}

// EncodeBlueBundlesRepayAndWithdrawCollateral returns the calldata for blueBundlesV1RepayAndWithdrawCollateral; nil permit, authorization and fee submit none.
func EncodeBlueBundlesRepayAndWithdrawCollateral(params *MarketParams, repayAssets, repayShares, maxRepayAssets, collateralAssets, maxLtv *big.Int, permit *TokenPermit, authorization *SignedAuthorization, fee *ReferralFee, deadline *big.Int) ([]byte, error) {
	mp, err := params.Value()
	if err != nil {
		return nil, fmt.Errorf("morpho: encodeBlueBundlesRepayAndWithdrawCollateral: %w", err)
	}
	pct, recipient := fee.Value()
	data, err := blueBundlesRepayAndWithdrawCollateralFn.EncodeCall(mp, repayAssets, repayShares, maxRepayAssets, collateralAssets, maxLtv, permit.Value(), authorization.Value(), pct, recipient, deadline)
	if err != nil {
		return nil, fmt.Errorf("morpho: encodeBlueBundlesRepayAndWithdrawCollateral: %w", err)
	}
	return data, nil
}

// EncodeBlueBundlesMigrateBorrowPosition returns the calldata for blueBundlesV1MigrateBorrowPosition; a nil authorization relies on an existing one and a nil fee charges none.
func EncodeBlueBundlesMigrateBorrowPosition(sourceParams, destParams *MarketParams, maxLtv *big.Int, authorization *SignedAuthorization, reallocations []PublicAllocation, fee *ReferralFee, deadline *big.Int) ([]byte, error) {
	source, err := sourceParams.Value()
	if err != nil {
		return nil, fmt.Errorf("morpho: encodeBlueBundlesMigrateBorrowPosition: source %w", err)
	}
	dest, err := destParams.Value()
	if err != nil {
		return nil, fmt.Errorf("morpho: encodeBlueBundlesMigrateBorrowPosition: dest %w", err)
	}
	allocations := make([]any, 0, len(reallocations))
	for i := range reallocations {
		v, err := (&reallocations[i]).Value()
		if err != nil {
			return nil, fmt.Errorf("morpho: encodeBlueBundlesMigrateBorrowPosition: reallocations[%d]: %w", i, err)
		}
		allocations = append(allocations, v)
	}
	pct, recipient := fee.Value()
	data, err := blueBundlesMigrateBorrowPositionFn.EncodeCall(source, dest, maxLtv, authorization.Value(), allocations, pct, recipient, deadline)
	if err != nil {
		return nil, fmt.Errorf("morpho: encodeBlueBundlesMigrateBorrowPosition: %w", err)
	}
	return data, nil
}

// EncodePublicAllocatorAbsoluteCap returns the calldata for absoluteCap(vault, id).
func EncodePublicAllocatorAbsoluteCap(vault *types.Address, id *types.Hash) ([]byte, error) {
	if id == nil {
		return nil, errors.New("morpho: encodePublicAllocatorAbsoluteCap: id is nil")
	}
	data, err := allocatorAbsoluteCapFn.EncodeCall(vault, id.Bytes())
	if err != nil {
		return nil, fmt.Errorf("morpho: encodePublicAllocatorAbsoluteCap: %w", err)
	}
	return data, nil
}

// DecodePublicAllocatorAbsoluteCap decodes the return data of absoluteCap.
func DecodePublicAllocatorAbsoluteCap(data []byte) (*big.Int, error) {
	out, err := allocatorAbsoluteCapFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("morpho: decodePublicAllocatorAbsoluteCap: %w", err)
	}
	return out, nil
}

// EncodePublicAllocatorCanPullFromMarket returns the calldata for canPullFromMarket(vault, id).
func EncodePublicAllocatorCanPullFromMarket(vault *types.Address, id *types.Hash) ([]byte, error) {
	if id == nil {
		return nil, errors.New("morpho: encodePublicAllocatorCanPullFromMarket: id is nil")
	}
	data, err := allocatorCanPullFromMarketFn.EncodeCall(vault, id.Bytes())
	if err != nil {
		return nil, fmt.Errorf("morpho: encodePublicAllocatorCanPullFromMarket: %w", err)
	}
	return data, nil
}

// DecodePublicAllocatorCanPullFromMarket decodes the return data of canPullFromMarket.
func DecodePublicAllocatorCanPullFromMarket(data []byte) (bool, error) {
	out, err := allocatorCanPullFromMarketFn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("morpho: decodePublicAllocatorCanPullFromMarket: %w", err)
	}
	return out, nil
}

// EncodePublicAllocatorIsActiveAdapter returns the calldata for isActiveAdapter(vault, adapter).
func EncodePublicAllocatorIsActiveAdapter(vault, adapter *types.Address) ([]byte, error) {
	data, err := allocatorIsActiveAdapterFn.EncodeCall(vault, adapter)
	if err != nil {
		return nil, fmt.Errorf("morpho: encodePublicAllocatorIsActiveAdapter: %w", err)
	}
	return data, nil
}

// DecodePublicAllocatorIsActiveAdapter decodes the return data of isActiveAdapter.
func DecodePublicAllocatorIsActiveAdapter(data []byte) (bool, error) {
	out, err := allocatorIsActiveAdapterFn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("morpho: decodePublicAllocatorIsActiveAdapter: %w", err)
	}
	return out, nil
}

// EncodePublicAllocatorVaultData returns the calldata for vaultData(vault).
func EncodePublicAllocatorVaultData(vault *types.Address) ([]byte, error) {
	data, err := allocatorVaultDataFn.EncodeCall(vault)
	if err != nil {
		return nil, fmt.Errorf("morpho: encodePublicAllocatorVaultData: %w", err)
	}
	return data, nil
}

// DecodePublicAllocatorVaultData decodes the return data of vaultData.
func DecodePublicAllocatorVaultData(data []byte) (*AllocatorVaultData, error) {
	vals, err := allocatorVaultDataFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("morpho: decodePublicAllocatorVaultData: %w", err)
	}
	canPullFromIdle, ok := vals[0].(bool)
	if !ok {
		return nil, fmt.Errorf("morpho: decodePublicAllocatorVaultData: unexpected decoded type for canPullFromIdle: %T", vals[0])
	}
	penalty, ok := vals[1].(uint64)
	if !ok {
		return nil, fmt.Errorf("morpho: decodePublicAllocatorVaultData: unexpected decoded type for penalty: %T", vals[1])
	}
	return NewAllocatorVaultData(canPullFromIdle, penalty), nil
}

// EncodePublicAllocatorReallocate returns the calldata for reallocate, or for allocateFromIdle when allocation.FromIdle is set.
func EncodePublicAllocatorReallocate(allocation *PublicAllocation) ([]byte, error) {
	if allocation == nil {
		return nil, errors.New("morpho: encodePublicAllocatorReallocate: allocation is nil")
	}
	mp, err := allocation.Params.Value()
	if err != nil {
		return nil, fmt.Errorf("morpho: encodePublicAllocatorReallocate: %w", err)
	}
	if allocation.FromIdle {
		data, err := allocatorAllocateFromIdleFn.EncodeCall(allocation.Vault, allocation.Adapter, mp, allocation.Assets, allocation.Penalty)
		if err != nil {
			return nil, fmt.Errorf("morpho: encodePublicAllocatorReallocate: %w", err)
		}
		return data, nil
	}
	source, err := allocation.SourceParams.Value()
	if err != nil {
		return nil, fmt.Errorf("morpho: encodePublicAllocatorReallocate: source %w", err)
	}
	data, err := allocatorReallocateFn.EncodeCall(allocation.Vault, allocation.SourceAdapter, source, allocation.Adapter, mp, allocation.Assets, allocation.Penalty)
	if err != nil {
		return nil, fmt.Errorf("morpho: encodePublicAllocatorReallocate: %w", err)
	}
	return data, nil
}
