package morpho

import (
	"errors"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc4626"
)

// Function signatures from IVaultV2 beyond ERC-4626 and ERC-2612, IAdapter and IVaultV2Factory.
var (
	virtualSharesV2Fn           = abi.NewFunction("virtualShares", nil, abi.NewTypes(abi.Uint256))
	ownerV2Fn                   = abi.NewFunction("owner", nil, abi.NewTypes(abi.Address))
	curatorV2Fn                 = abi.NewFunction("curator", nil, abi.NewTypes(abi.Address))
	receiveSharesGateV2Fn       = abi.NewFunction("receiveSharesGate", nil, abi.NewTypes(abi.Address))
	sendSharesGateV2Fn          = abi.NewFunction("sendSharesGate", nil, abi.NewTypes(abi.Address))
	receiveAssetsGateV2Fn       = abi.NewFunction("receiveAssetsGate", nil, abi.NewTypes(abi.Address))
	sendAssetsGateV2Fn          = abi.NewFunction("sendAssetsGate", nil, abi.NewTypes(abi.Address))
	adapterRegistryV2Fn         = abi.NewFunction("adapterRegistry", nil, abi.NewTypes(abi.Address))
	firstTotalAssetsV2Fn        = abi.NewFunction("firstTotalAssets", nil, abi.NewTypes(abi.Uint256))
	storedTotalAssetsV2Fn       = abi.NewFunction("_totalAssets", nil, abi.NewTypes(abi.Uint128))
	lastUpdateV2Fn              = abi.NewFunction("lastUpdate", nil, abi.NewTypes(abi.Uint64))
	maxRateV2Fn                 = abi.NewFunction("maxRate", nil, abi.NewTypes(abi.Uint64))
	adaptersLengthV2Fn          = abi.NewFunction("adaptersLength", nil, abi.NewTypes(abi.Uint256))
	liquidityAdapterV2Fn        = abi.NewFunction("liquidityAdapter", nil, abi.NewTypes(abi.Address))
	liquidityDataV2Fn           = abi.NewFunction("liquidityData", nil, abi.NewTypes(abi.Bytes))
	performanceFeeV2Fn          = abi.NewFunction("performanceFee", nil, abi.NewTypes(abi.Uint96))
	performanceFeeRecipientV2Fn = abi.NewFunction("performanceFeeRecipient", nil, abi.NewTypes(abi.Address))
	managementFeeV2Fn           = abi.NewFunction("managementFee", nil, abi.NewTypes(abi.Uint96))
	managementFeeRecipientV2Fn  = abi.NewFunction("managementFeeRecipient", nil, abi.NewTypes(abi.Address))
	isSentinelV2Fn              = abi.NewFunction("isSentinel", abi.NewTypes(abi.Address), abi.NewTypes(abi.Bool))
	isAllocatorV2Fn             = abi.NewFunction("isAllocator", abi.NewTypes(abi.Address), abi.NewTypes(abi.Bool))
	isAdapterV2Fn               = abi.NewFunction("isAdapter", abi.NewTypes(abi.Address), abi.NewTypes(abi.Bool))
	canSendSharesV2Fn           = abi.NewFunction("canSendShares", abi.NewTypes(abi.Address), abi.NewTypes(abi.Bool))
	canReceiveSharesV2Fn        = abi.NewFunction("canReceiveShares", abi.NewTypes(abi.Address), abi.NewTypes(abi.Bool))
	canSendAssetsV2Fn           = abi.NewFunction("canSendAssets", abi.NewTypes(abi.Address), abi.NewTypes(abi.Bool))
	canReceiveAssetsV2Fn        = abi.NewFunction("canReceiveAssets", abi.NewTypes(abi.Address), abi.NewTypes(abi.Bool))
	allocationV2Fn              = abi.NewFunction("allocation", abi.NewTypes(abi.Bytes32), abi.NewTypes(abi.Uint256))
	absoluteCapV2Fn             = abi.NewFunction("absoluteCap", abi.NewTypes(abi.Bytes32), abi.NewTypes(abi.Uint256))
	relativeCapV2Fn             = abi.NewFunction("relativeCap", abi.NewTypes(abi.Bytes32), abi.NewTypes(abi.Uint256))
	adaptersV2Fn                = abi.NewFunction("adapters", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Address))
	forceDeallocatePenaltyV2Fn  = abi.NewFunction("forceDeallocatePenalty", abi.NewTypes(abi.Address), abi.NewTypes(abi.Uint256))
	timelockV2Fn                = abi.NewFunction("timelock", abi.NewTypes(abi.Bytes4), abi.NewTypes(abi.Uint256))
	abdicatedV2Fn               = abi.NewFunction("abdicated", abi.NewTypes(abi.Bytes4), abi.NewTypes(abi.Bool))
	executableAtV2Fn            = abi.NewFunction("executableAt", abi.NewTypes(abi.Bytes), abi.NewTypes(abi.Uint256))
	accrueInterestViewV2Fn      = abi.NewFunction("accrueInterestView", nil, abi.NewTypes(abi.Uint256, abi.Uint256, abi.Uint256))
	accrueInterestV2Fn          = abi.NewFunction("accrueInterest", nil, nil)
	forceDeallocateV2Fn         = abi.NewFunction("forceDeallocate", abi.NewTypes(abi.Address, abi.Bytes, abi.Uint256, abi.Address), abi.NewTypes(abi.Uint256))
	multicallV2Fn               = abi.NewFunction("multicall", abi.NewTypes(abi.Slice(abi.Bytes)), nil)
	realAssetsFn                = abi.NewFunction("realAssets", nil, abi.NewTypes(abi.Uint256))
	isVaultV2Fn                 = abi.NewFunction("isVaultV2", abi.NewTypes(abi.Address), abi.NewTypes(abi.Bool))
)

// Events from IVaultV2 beyond ERC-4626 and ERC-20.
var (
	forceDeallocateV2Event = abi.NewEvent("ForceDeallocate", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address},
		{Type: abi.Uint256},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Slice(abi.Bytes32)},
		{Type: abi.Uint256},
	}, false)
	accrueInterestV2Event = abi.NewEvent("AccrueInterest", []abi.EventParam{
		{Type: abi.Uint256},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
	}, false)
)

// Sentinels for the Vault V2 custom errors in ErrorsLib, matched with errors.Is after MapRevertError.
var (
	ErrAbdicated                 = errors.New("abdicated")
	ErrAbsoluteCapExceeded       = errors.New("absolute cap exceeded")
	ErrAbsoluteCapNotDecreasing  = errors.New("absolute cap not decreasing")
	ErrAbsoluteCapNotIncreasing  = errors.New("absolute cap not increasing")
	ErrApproveReturnedFalse      = errors.New("approve returned false")
	ErrApproveReverted           = errors.New("approve reverted")
	ErrAutomaticallyTimelocked   = errors.New("automatically timelocked")
	ErrCannotReceiveShares       = errors.New("cannot receive shares")
	ErrCannotReceiveAssets       = errors.New("cannot receive assets")
	ErrCannotSendShares          = errors.New("cannot send shares")
	ErrCannotSendAssets          = errors.New("cannot send assets")
	ErrCapExceeded               = errors.New("cap exceeded")
	ErrCastOverflow              = errors.New("cast overflow")
	ErrDataAlreadyPending        = errors.New("data already pending")
	ErrDataNotTimelocked         = errors.New("data not timelocked")
	ErrFeeInvariantBroken        = errors.New("fee invariant broken")
	ErrFeeTooHigh                = errors.New("fee too high")
	ErrInvalidSigner             = errors.New("invalid signer")
	ErrMaxRateTooHigh            = errors.New("max rate too high")
	ErrNoCode                    = errors.New("no code")
	ErrNotAdapter                = errors.New("not adapter")
	ErrNotInAdapterRegistry      = errors.New("not in adapter registry")
	ErrPenaltyTooHigh            = errors.New("penalty too high")
	ErrPermitDeadlineExpired     = errors.New("permit deadline expired")
	ErrRelativeCapAboveOne       = errors.New("relative cap above one")
	ErrRelativeCapExceeded       = errors.New("relative cap exceeded")
	ErrRelativeCapNotDecreasing  = errors.New("relative cap not decreasing")
	ErrRelativeCapNotIncreasing  = errors.New("relative cap not increasing")
	ErrTimelockNotDecreasing     = errors.New("timelock not decreasing")
	ErrTimelockNotExpired        = errors.New("timelock not expired")
	ErrTimelockNotIncreasing     = errors.New("timelock not increasing")
	ErrTransferFromReturnedFalse = errors.New("transfer from returned false")
	ErrTransferFromReverted      = errors.New("transfer from reverted")
	ErrTransferReturnedFalse     = errors.New("transfer returned false")
	ErrTransferReverted          = errors.New("transfer reverted")
	ErrUnauthorized              = errors.New("unauthorized")
	ErrZeroAbsoluteCap           = errors.New("zero absolute cap")
	ErrZeroAddress               = errors.New("zero address")
	ErrZeroAllocation            = errors.New("zero allocation")
	ErrUnknown                   = errors.New("unknown revert")
)

// Custom errors from Vault V2's ErrorsLib.
var (
	errAbdicatedV2                 = abi.NewError("Abdicated", nil)
	errAbsoluteCapExceededV2       = abi.NewError("AbsoluteCapExceeded", nil)
	errAbsoluteCapNotDecreasingV2  = abi.NewError("AbsoluteCapNotDecreasing", nil)
	errAbsoluteCapNotIncreasingV2  = abi.NewError("AbsoluteCapNotIncreasing", nil)
	errApproveReturnedFalseV2      = abi.NewError("ApproveReturnedFalse", nil)
	errApproveRevertedV2           = abi.NewError("ApproveReverted", nil)
	errAutomaticallyTimelockedV2   = abi.NewError("AutomaticallyTimelocked", nil)
	errCannotReceiveSharesV2       = abi.NewError("CannotReceiveShares", nil)
	errCannotReceiveAssetsV2       = abi.NewError("CannotReceiveAssets", nil)
	errCannotSendSharesV2          = abi.NewError("CannotSendShares", nil)
	errCannotSendAssetsV2          = abi.NewError("CannotSendAssets", nil)
	errCapExceededV2               = abi.NewError("CapExceeded", nil)
	errCastOverflowV2              = abi.NewError("CastOverflow", nil)
	errDataAlreadyPendingV2        = abi.NewError("DataAlreadyPending", nil)
	errDataNotTimelockedV2         = abi.NewError("DataNotTimelocked", nil)
	errFeeInvariantBrokenV2        = abi.NewError("FeeInvariantBroken", nil)
	errFeeTooHighV2                = abi.NewError("FeeTooHigh", nil)
	errInvalidSignerV2             = abi.NewError("InvalidSigner", nil)
	errMaxRateTooHighV2            = abi.NewError("MaxRateTooHigh", nil)
	errNoCodeV2                    = abi.NewError("NoCode", nil)
	errNotAdapterV2                = abi.NewError("NotAdapter", nil)
	errNotInAdapterRegistryV2      = abi.NewError("NotInAdapterRegistry", nil)
	errPenaltyTooHighV2            = abi.NewError("PenaltyTooHigh", nil)
	errPermitDeadlineExpiredV2     = abi.NewError("PermitDeadlineExpired", nil)
	errRelativeCapAboveOneV2       = abi.NewError("RelativeCapAboveOne", nil)
	errRelativeCapExceededV2       = abi.NewError("RelativeCapExceeded", nil)
	errRelativeCapNotDecreasingV2  = abi.NewError("RelativeCapNotDecreasing", nil)
	errRelativeCapNotIncreasingV2  = abi.NewError("RelativeCapNotIncreasing", nil)
	errTimelockNotDecreasingV2     = abi.NewError("TimelockNotDecreasing", nil)
	errTimelockNotExpiredV2        = abi.NewError("TimelockNotExpired", nil)
	errTimelockNotIncreasingV2     = abi.NewError("TimelockNotIncreasing", nil)
	errTransferFromReturnedFalseV2 = abi.NewError("TransferFromReturnedFalse", nil)
	errTransferFromRevertedV2      = abi.NewError("TransferFromReverted", nil)
	errTransferReturnedFalseV2     = abi.NewError("TransferReturnedFalse", nil)
	errTransferRevertedV2          = abi.NewError("TransferReverted", nil)
	errUnauthorizedV2              = abi.NewError("Unauthorized", nil)
	errZeroAbsoluteCapV2           = abi.NewError("ZeroAbsoluteCap", nil)
	errZeroAddressV2               = abi.NewError("ZeroAddress", nil)
	errZeroAllocationV2            = abi.NewError("ZeroAllocation", nil)
)

var revertErrors = map[abi.Selector]error{
	errAbdicatedV2.Selector():                 ErrAbdicated,
	errAbsoluteCapExceededV2.Selector():       ErrAbsoluteCapExceeded,
	errAbsoluteCapNotDecreasingV2.Selector():  ErrAbsoluteCapNotDecreasing,
	errAbsoluteCapNotIncreasingV2.Selector():  ErrAbsoluteCapNotIncreasing,
	errApproveReturnedFalseV2.Selector():      ErrApproveReturnedFalse,
	errApproveRevertedV2.Selector():           ErrApproveReverted,
	errAutomaticallyTimelockedV2.Selector():   ErrAutomaticallyTimelocked,
	errCannotReceiveSharesV2.Selector():       ErrCannotReceiveShares,
	errCannotReceiveAssetsV2.Selector():       ErrCannotReceiveAssets,
	errCannotSendSharesV2.Selector():          ErrCannotSendShares,
	errCannotSendAssetsV2.Selector():          ErrCannotSendAssets,
	errCapExceededV2.Selector():               ErrCapExceeded,
	errCastOverflowV2.Selector():              ErrCastOverflow,
	errDataAlreadyPendingV2.Selector():        ErrDataAlreadyPending,
	errDataNotTimelockedV2.Selector():         ErrDataNotTimelocked,
	errFeeInvariantBrokenV2.Selector():        ErrFeeInvariantBroken,
	errFeeTooHighV2.Selector():                ErrFeeTooHigh,
	errInvalidSignerV2.Selector():             ErrInvalidSigner,
	errMaxRateTooHighV2.Selector():            ErrMaxRateTooHigh,
	errNoCodeV2.Selector():                    ErrNoCode,
	errNotAdapterV2.Selector():                ErrNotAdapter,
	errNotInAdapterRegistryV2.Selector():      ErrNotInAdapterRegistry,
	errPenaltyTooHighV2.Selector():            ErrPenaltyTooHigh,
	errPermitDeadlineExpiredV2.Selector():     ErrPermitDeadlineExpired,
	errRelativeCapAboveOneV2.Selector():       ErrRelativeCapAboveOne,
	errRelativeCapExceededV2.Selector():       ErrRelativeCapExceeded,
	errRelativeCapNotDecreasingV2.Selector():  ErrRelativeCapNotDecreasing,
	errRelativeCapNotIncreasingV2.Selector():  ErrRelativeCapNotIncreasing,
	errTimelockNotDecreasingV2.Selector():     ErrTimelockNotDecreasing,
	errTimelockNotExpiredV2.Selector():        ErrTimelockNotExpired,
	errTimelockNotIncreasingV2.Selector():     ErrTimelockNotIncreasing,
	errTransferFromReturnedFalseV2.Selector(): ErrTransferFromReturnedFalse,
	errTransferFromRevertedV2.Selector():      ErrTransferFromReverted,
	errTransferReturnedFalseV2.Selector():     ErrTransferReturnedFalse,
	errTransferRevertedV2.Selector():          ErrTransferReverted,
	errUnauthorizedV2.Selector():              ErrUnauthorized,
	errZeroAbsoluteCapV2.Selector():           ErrZeroAbsoluteCap,
	errZeroAddressV2.Selector():               ErrZeroAddress,
	errZeroAllocationV2.Selector():            ErrZeroAllocation,
}

// EncodeVaultV2VirtualShares returns the calldata for virtualShares().
func EncodeVaultV2VirtualShares() []byte {
	return virtualSharesV2Fn.SelectorBytes()
}

// DecodeVaultV2VirtualShares decodes the return data of virtualShares.
func DecodeVaultV2VirtualShares(data []byte) (*big.Int, error) {
	out, err := virtualSharesV2Fn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("morpho: decodeVaultV2VirtualShares: %w", err)
	}
	return out, nil
}

// EncodeVaultV2Owner returns the calldata for owner().
func EncodeVaultV2Owner() []byte {
	return ownerV2Fn.SelectorBytes()
}

// DecodeVaultV2Owner decodes the return data of owner.
func DecodeVaultV2Owner(data []byte) (*types.Address, error) {
	out, err := ownerV2Fn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("morpho: decodeVaultV2Owner: %w", err)
	}
	return out, nil
}

// EncodeVaultV2Curator returns the calldata for curator().
func EncodeVaultV2Curator() []byte {
	return curatorV2Fn.SelectorBytes()
}

// DecodeVaultV2Curator decodes the return data of curator.
func DecodeVaultV2Curator(data []byte) (*types.Address, error) {
	out, err := curatorV2Fn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("morpho: decodeVaultV2Curator: %w", err)
	}
	return out, nil
}

// EncodeVaultV2ReceiveSharesGate returns the calldata for receiveSharesGate().
func EncodeVaultV2ReceiveSharesGate() []byte {
	return receiveSharesGateV2Fn.SelectorBytes()
}

// DecodeVaultV2ReceiveSharesGate decodes the return data of receiveSharesGate.
func DecodeVaultV2ReceiveSharesGate(data []byte) (*types.Address, error) {
	out, err := receiveSharesGateV2Fn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("morpho: decodeVaultV2ReceiveSharesGate: %w", err)
	}
	return out, nil
}

// EncodeVaultV2SendSharesGate returns the calldata for sendSharesGate().
func EncodeVaultV2SendSharesGate() []byte {
	return sendSharesGateV2Fn.SelectorBytes()
}

// DecodeVaultV2SendSharesGate decodes the return data of sendSharesGate.
func DecodeVaultV2SendSharesGate(data []byte) (*types.Address, error) {
	out, err := sendSharesGateV2Fn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("morpho: decodeVaultV2SendSharesGate: %w", err)
	}
	return out, nil
}

// EncodeVaultV2ReceiveAssetsGate returns the calldata for receiveAssetsGate().
func EncodeVaultV2ReceiveAssetsGate() []byte {
	return receiveAssetsGateV2Fn.SelectorBytes()
}

// DecodeVaultV2ReceiveAssetsGate decodes the return data of receiveAssetsGate.
func DecodeVaultV2ReceiveAssetsGate(data []byte) (*types.Address, error) {
	out, err := receiveAssetsGateV2Fn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("morpho: decodeVaultV2ReceiveAssetsGate: %w", err)
	}
	return out, nil
}

// EncodeVaultV2SendAssetsGate returns the calldata for sendAssetsGate().
func EncodeVaultV2SendAssetsGate() []byte {
	return sendAssetsGateV2Fn.SelectorBytes()
}

// DecodeVaultV2SendAssetsGate decodes the return data of sendAssetsGate.
func DecodeVaultV2SendAssetsGate(data []byte) (*types.Address, error) {
	out, err := sendAssetsGateV2Fn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("morpho: decodeVaultV2SendAssetsGate: %w", err)
	}
	return out, nil
}

// EncodeVaultV2AdapterRegistry returns the calldata for adapterRegistry().
func EncodeVaultV2AdapterRegistry() []byte {
	return adapterRegistryV2Fn.SelectorBytes()
}

// DecodeVaultV2AdapterRegistry decodes the return data of adapterRegistry.
func DecodeVaultV2AdapterRegistry(data []byte) (*types.Address, error) {
	out, err := adapterRegistryV2Fn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("morpho: decodeVaultV2AdapterRegistry: %w", err)
	}
	return out, nil
}

// EncodeVaultV2FirstTotalAssets returns the calldata for firstTotalAssets().
func EncodeVaultV2FirstTotalAssets() []byte {
	return firstTotalAssetsV2Fn.SelectorBytes()
}

// DecodeVaultV2FirstTotalAssets decodes the return data of firstTotalAssets.
func DecodeVaultV2FirstTotalAssets(data []byte) (*big.Int, error) {
	out, err := firstTotalAssetsV2Fn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("morpho: decodeVaultV2FirstTotalAssets: %w", err)
	}
	return out, nil
}

// EncodeVaultV2StoredTotalAssets returns the calldata for _totalAssets().
func EncodeVaultV2StoredTotalAssets() []byte {
	return storedTotalAssetsV2Fn.SelectorBytes()
}

// DecodeVaultV2StoredTotalAssets decodes the return data of _totalAssets.
func DecodeVaultV2StoredTotalAssets(data []byte) (*big.Int, error) {
	out, err := storedTotalAssetsV2Fn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("morpho: decodeVaultV2StoredTotalAssets: %w", err)
	}
	return out, nil
}

// EncodeVaultV2LastUpdate returns the calldata for lastUpdate().
func EncodeVaultV2LastUpdate() []byte {
	return lastUpdateV2Fn.SelectorBytes()
}

// DecodeVaultV2LastUpdate decodes the return data of lastUpdate.
func DecodeVaultV2LastUpdate(data []byte) (uint64, error) {
	out, err := lastUpdateV2Fn.DecodeSingleReturn[uint64](data)
	if err != nil {
		return 0, fmt.Errorf("morpho: decodeVaultV2LastUpdate: %w", err)
	}
	return out, nil
}

// EncodeVaultV2MaxRate returns the calldata for maxRate().
func EncodeVaultV2MaxRate() []byte {
	return maxRateV2Fn.SelectorBytes()
}

// DecodeVaultV2MaxRate decodes the return data of maxRate.
func DecodeVaultV2MaxRate(data []byte) (uint64, error) {
	out, err := maxRateV2Fn.DecodeSingleReturn[uint64](data)
	if err != nil {
		return 0, fmt.Errorf("morpho: decodeVaultV2MaxRate: %w", err)
	}
	return out, nil
}

// EncodeVaultV2AdaptersLength returns the calldata for adaptersLength().
func EncodeVaultV2AdaptersLength() []byte {
	return adaptersLengthV2Fn.SelectorBytes()
}

// DecodeVaultV2AdaptersLength decodes the return data of adaptersLength.
func DecodeVaultV2AdaptersLength(data []byte) (*big.Int, error) {
	out, err := adaptersLengthV2Fn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("morpho: decodeVaultV2AdaptersLength: %w", err)
	}
	return out, nil
}

// EncodeVaultV2LiquidityAdapter returns the calldata for liquidityAdapter().
func EncodeVaultV2LiquidityAdapter() []byte {
	return liquidityAdapterV2Fn.SelectorBytes()
}

// DecodeVaultV2LiquidityAdapter decodes the return data of liquidityAdapter.
func DecodeVaultV2LiquidityAdapter(data []byte) (*types.Address, error) {
	out, err := liquidityAdapterV2Fn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("morpho: decodeVaultV2LiquidityAdapter: %w", err)
	}
	return out, nil
}

// EncodeVaultV2LiquidityData returns the calldata for liquidityData().
func EncodeVaultV2LiquidityData() []byte {
	return liquidityDataV2Fn.SelectorBytes()
}

// DecodeVaultV2LiquidityData decodes the return data of liquidityData.
func DecodeVaultV2LiquidityData(data []byte) ([]byte, error) {
	out, err := liquidityDataV2Fn.DecodeSingleReturn[[]byte](data)
	if err != nil {
		return nil, fmt.Errorf("morpho: decodeVaultV2LiquidityData: %w", err)
	}
	return out, nil
}

// EncodeVaultV2PerformanceFee returns the calldata for performanceFee().
func EncodeVaultV2PerformanceFee() []byte {
	return performanceFeeV2Fn.SelectorBytes()
}

// DecodeVaultV2PerformanceFee decodes the return data of performanceFee.
func DecodeVaultV2PerformanceFee(data []byte) (*big.Int, error) {
	out, err := performanceFeeV2Fn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("morpho: decodeVaultV2PerformanceFee: %w", err)
	}
	return out, nil
}

// EncodeVaultV2PerformanceFeeRecipient returns the calldata for performanceFeeRecipient().
func EncodeVaultV2PerformanceFeeRecipient() []byte {
	return performanceFeeRecipientV2Fn.SelectorBytes()
}

// DecodeVaultV2PerformanceFeeRecipient decodes the return data of performanceFeeRecipient.
func DecodeVaultV2PerformanceFeeRecipient(data []byte) (*types.Address, error) {
	out, err := performanceFeeRecipientV2Fn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("morpho: decodeVaultV2PerformanceFeeRecipient: %w", err)
	}
	return out, nil
}

// EncodeVaultV2ManagementFee returns the calldata for managementFee().
func EncodeVaultV2ManagementFee() []byte {
	return managementFeeV2Fn.SelectorBytes()
}

// DecodeVaultV2ManagementFee decodes the return data of managementFee.
func DecodeVaultV2ManagementFee(data []byte) (*big.Int, error) {
	out, err := managementFeeV2Fn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("morpho: decodeVaultV2ManagementFee: %w", err)
	}
	return out, nil
}

// EncodeVaultV2ManagementFeeRecipient returns the calldata for managementFeeRecipient().
func EncodeVaultV2ManagementFeeRecipient() []byte {
	return managementFeeRecipientV2Fn.SelectorBytes()
}

// DecodeVaultV2ManagementFeeRecipient decodes the return data of managementFeeRecipient.
func DecodeVaultV2ManagementFeeRecipient(data []byte) (*types.Address, error) {
	out, err := managementFeeRecipientV2Fn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("morpho: decodeVaultV2ManagementFeeRecipient: %w", err)
	}
	return out, nil
}

// EncodeVaultV2IsSentinel returns the calldata for isSentinel(account).
func EncodeVaultV2IsSentinel(account *types.Address) ([]byte, error) {
	data, err := isSentinelV2Fn.EncodeCall(account)
	if err != nil {
		return nil, fmt.Errorf("morpho: encodeVaultV2IsSentinel: %w", err)
	}
	return data, nil
}

// DecodeVaultV2IsSentinel decodes the return data of isSentinel.
func DecodeVaultV2IsSentinel(data []byte) (bool, error) {
	out, err := isSentinelV2Fn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("morpho: decodeVaultV2IsSentinel: %w", err)
	}
	return out, nil
}

// EncodeVaultV2IsAllocator returns the calldata for isAllocator(account).
func EncodeVaultV2IsAllocator(account *types.Address) ([]byte, error) {
	data, err := isAllocatorV2Fn.EncodeCall(account)
	if err != nil {
		return nil, fmt.Errorf("morpho: encodeVaultV2IsAllocator: %w", err)
	}
	return data, nil
}

// DecodeVaultV2IsAllocator decodes the return data of isAllocator.
func DecodeVaultV2IsAllocator(data []byte) (bool, error) {
	out, err := isAllocatorV2Fn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("morpho: decodeVaultV2IsAllocator: %w", err)
	}
	return out, nil
}

// EncodeVaultV2IsAdapter returns the calldata for isAdapter(account).
func EncodeVaultV2IsAdapter(account *types.Address) ([]byte, error) {
	data, err := isAdapterV2Fn.EncodeCall(account)
	if err != nil {
		return nil, fmt.Errorf("morpho: encodeVaultV2IsAdapter: %w", err)
	}
	return data, nil
}

// DecodeVaultV2IsAdapter decodes the return data of isAdapter.
func DecodeVaultV2IsAdapter(data []byte) (bool, error) {
	out, err := isAdapterV2Fn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("morpho: decodeVaultV2IsAdapter: %w", err)
	}
	return out, nil
}

// EncodeVaultV2CanSendShares returns the calldata for canSendShares(account).
func EncodeVaultV2CanSendShares(account *types.Address) ([]byte, error) {
	data, err := canSendSharesV2Fn.EncodeCall(account)
	if err != nil {
		return nil, fmt.Errorf("morpho: encodeVaultV2CanSendShares: %w", err)
	}
	return data, nil
}

// DecodeVaultV2CanSendShares decodes the return data of canSendShares.
func DecodeVaultV2CanSendShares(data []byte) (bool, error) {
	out, err := canSendSharesV2Fn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("morpho: decodeVaultV2CanSendShares: %w", err)
	}
	return out, nil
}

// EncodeVaultV2CanReceiveShares returns the calldata for canReceiveShares(account).
func EncodeVaultV2CanReceiveShares(account *types.Address) ([]byte, error) {
	data, err := canReceiveSharesV2Fn.EncodeCall(account)
	if err != nil {
		return nil, fmt.Errorf("morpho: encodeVaultV2CanReceiveShares: %w", err)
	}
	return data, nil
}

// DecodeVaultV2CanReceiveShares decodes the return data of canReceiveShares.
func DecodeVaultV2CanReceiveShares(data []byte) (bool, error) {
	out, err := canReceiveSharesV2Fn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("morpho: decodeVaultV2CanReceiveShares: %w", err)
	}
	return out, nil
}

// EncodeVaultV2CanSendAssets returns the calldata for canSendAssets(account).
func EncodeVaultV2CanSendAssets(account *types.Address) ([]byte, error) {
	data, err := canSendAssetsV2Fn.EncodeCall(account)
	if err != nil {
		return nil, fmt.Errorf("morpho: encodeVaultV2CanSendAssets: %w", err)
	}
	return data, nil
}

// DecodeVaultV2CanSendAssets decodes the return data of canSendAssets.
func DecodeVaultV2CanSendAssets(data []byte) (bool, error) {
	out, err := canSendAssetsV2Fn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("morpho: decodeVaultV2CanSendAssets: %w", err)
	}
	return out, nil
}

// EncodeVaultV2CanReceiveAssets returns the calldata for canReceiveAssets(account).
func EncodeVaultV2CanReceiveAssets(account *types.Address) ([]byte, error) {
	data, err := canReceiveAssetsV2Fn.EncodeCall(account)
	if err != nil {
		return nil, fmt.Errorf("morpho: encodeVaultV2CanReceiveAssets: %w", err)
	}
	return data, nil
}

// DecodeVaultV2CanReceiveAssets decodes the return data of canReceiveAssets.
func DecodeVaultV2CanReceiveAssets(data []byte) (bool, error) {
	out, err := canReceiveAssetsV2Fn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("morpho: decodeVaultV2CanReceiveAssets: %w", err)
	}
	return out, nil
}

// EncodeVaultV2Allocation returns the calldata for allocation(id).
func EncodeVaultV2Allocation(id *types.Hash) ([]byte, error) {
	if id == nil {
		return nil, fmt.Errorf("morpho: encodeVaultV2Allocation: id is nil")
	}
	data, err := allocationV2Fn.EncodeCall(id.Bytes())
	if err != nil {
		return nil, fmt.Errorf("morpho: encodeVaultV2Allocation: %w", err)
	}
	return data, nil
}

// DecodeVaultV2Allocation decodes the return data of allocation.
func DecodeVaultV2Allocation(data []byte) (*big.Int, error) {
	out, err := allocationV2Fn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("morpho: decodeVaultV2Allocation: %w", err)
	}
	return out, nil
}

// EncodeVaultV2AbsoluteCap returns the calldata for absoluteCap(id).
func EncodeVaultV2AbsoluteCap(id *types.Hash) ([]byte, error) {
	if id == nil {
		return nil, fmt.Errorf("morpho: encodeVaultV2AbsoluteCap: id is nil")
	}
	data, err := absoluteCapV2Fn.EncodeCall(id.Bytes())
	if err != nil {
		return nil, fmt.Errorf("morpho: encodeVaultV2AbsoluteCap: %w", err)
	}
	return data, nil
}

// DecodeVaultV2AbsoluteCap decodes the return data of absoluteCap.
func DecodeVaultV2AbsoluteCap(data []byte) (*big.Int, error) {
	out, err := absoluteCapV2Fn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("morpho: decodeVaultV2AbsoluteCap: %w", err)
	}
	return out, nil
}

// EncodeVaultV2RelativeCap returns the calldata for relativeCap(id).
func EncodeVaultV2RelativeCap(id *types.Hash) ([]byte, error) {
	if id == nil {
		return nil, fmt.Errorf("morpho: encodeVaultV2RelativeCap: id is nil")
	}
	data, err := relativeCapV2Fn.EncodeCall(id.Bytes())
	if err != nil {
		return nil, fmt.Errorf("morpho: encodeVaultV2RelativeCap: %w", err)
	}
	return data, nil
}

// DecodeVaultV2RelativeCap decodes the return data of relativeCap.
func DecodeVaultV2RelativeCap(data []byte) (*big.Int, error) {
	out, err := relativeCapV2Fn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("morpho: decodeVaultV2RelativeCap: %w", err)
	}
	return out, nil
}

// EncodeVaultV2Adapter returns the calldata for adapters(index).
func EncodeVaultV2Adapter(index *big.Int) ([]byte, error) {
	data, err := adaptersV2Fn.EncodeCall(index)
	if err != nil {
		return nil, fmt.Errorf("morpho: encodeVaultV2Adapter: %w", err)
	}
	return data, nil
}

// DecodeVaultV2Adapter decodes the return data of adapters.
func DecodeVaultV2Adapter(data []byte) (*types.Address, error) {
	out, err := adaptersV2Fn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("morpho: decodeVaultV2Adapter: %w", err)
	}
	return out, nil
}

// EncodeVaultV2ForceDeallocatePenalty returns the calldata for forceDeallocatePenalty(adapter).
func EncodeVaultV2ForceDeallocatePenalty(adapter *types.Address) ([]byte, error) {
	data, err := forceDeallocatePenaltyV2Fn.EncodeCall(adapter)
	if err != nil {
		return nil, fmt.Errorf("morpho: encodeVaultV2ForceDeallocatePenalty: %w", err)
	}
	return data, nil
}

// DecodeVaultV2ForceDeallocatePenalty decodes the return data of forceDeallocatePenalty.
func DecodeVaultV2ForceDeallocatePenalty(data []byte) (*big.Int, error) {
	out, err := forceDeallocatePenaltyV2Fn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("morpho: decodeVaultV2ForceDeallocatePenalty: %w", err)
	}
	return out, nil
}

// EncodeVaultV2Timelock returns the calldata for timelock(selector).
func EncodeVaultV2Timelock(selector abi.Selector) ([]byte, error) {
	data, err := timelockV2Fn.EncodeCall(selector[:])
	if err != nil {
		return nil, fmt.Errorf("morpho: encodeVaultV2Timelock: %w", err)
	}
	return data, nil
}

// DecodeVaultV2Timelock decodes the return data of timelock.
func DecodeVaultV2Timelock(data []byte) (*big.Int, error) {
	out, err := timelockV2Fn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("morpho: decodeVaultV2Timelock: %w", err)
	}
	return out, nil
}

// EncodeVaultV2IsAbdicated returns the calldata for abdicated(selector).
func EncodeVaultV2IsAbdicated(selector abi.Selector) ([]byte, error) {
	data, err := abdicatedV2Fn.EncodeCall(selector[:])
	if err != nil {
		return nil, fmt.Errorf("morpho: encodeVaultV2IsAbdicated: %w", err)
	}
	return data, nil
}

// DecodeVaultV2IsAbdicated decodes the return data of abdicated.
func DecodeVaultV2IsAbdicated(data []byte) (bool, error) {
	out, err := abdicatedV2Fn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("morpho: decodeVaultV2IsAbdicated: %w", err)
	}
	return out, nil
}

// EncodeVaultV2ExecutableAt returns the calldata for executableAt(data).
func EncodeVaultV2ExecutableAt(data []byte) ([]byte, error) {
	data, err := executableAtV2Fn.EncodeCall(data)
	if err != nil {
		return nil, fmt.Errorf("morpho: encodeVaultV2ExecutableAt: %w", err)
	}
	return data, nil
}

// DecodeVaultV2ExecutableAt decodes the return data of executableAt.
func DecodeVaultV2ExecutableAt(data []byte) (*big.Int, error) {
	out, err := executableAtV2Fn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("morpho: decodeVaultV2ExecutableAt: %w", err)
	}
	return out, nil
}

// EncodeVaultV2AccrueInterestView returns the calldata for accrueInterestView().
func EncodeVaultV2AccrueInterestView() []byte {
	return accrueInterestViewV2Fn.SelectorBytes()
}

// DecodeVaultV2AccrueInterestView decodes accrueInterestView's (newTotalAssets, performanceFeeShares, managementFeeShares).
func DecodeVaultV2AccrueInterestView(data []byte) (*AccruedInterest, error) {
	vals, err := accrueInterestViewV2Fn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("morpho: decodeVaultV2AccrueInterestView: %w", err)
	}
	newTotalAssets, ok := vals[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("morpho: decodeVaultV2AccrueInterestView: unexpected decoded type for newTotalAssets: %T", vals[0])
	}
	performanceFeeShares, ok := vals[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("morpho: decodeVaultV2AccrueInterestView: unexpected decoded type for performanceFeeShares: %T", vals[1])
	}
	managementFeeShares, ok := vals[2].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("morpho: decodeVaultV2AccrueInterestView: unexpected decoded type for managementFeeShares: %T", vals[2])
	}
	return NewAccruedInterest(newTotalAssets, performanceFeeShares, managementFeeShares), nil
}

// EncodeVaultV2AccrueInterest returns the calldata for accrueInterest().
func EncodeVaultV2AccrueInterest() []byte {
	return accrueInterestV2Fn.SelectorBytes()
}

// EncodeVaultV2ForceDeallocate returns the calldata for forceDeallocate(adapter, data, assets, onBehalf).
func EncodeVaultV2ForceDeallocate(adapter *types.Address, data []byte, assets *big.Int, onBehalf *types.Address) ([]byte, error) {
	calldata, err := forceDeallocateV2Fn.EncodeCall(adapter, data, assets, onBehalf)
	if err != nil {
		return nil, fmt.Errorf("morpho: encodeVaultV2ForceDeallocate: %w", err)
	}
	return calldata, nil
}

// DecodeVaultV2ForceDeallocate decodes the penalty shares forceDeallocate burns from onBehalf.
func DecodeVaultV2ForceDeallocate(data []byte) (*big.Int, error) {
	out, err := forceDeallocateV2Fn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("morpho: decodeVaultV2ForceDeallocate: %w", err)
	}
	return out, nil
}

// EncodeVaultV2Multicall returns the calldata for multicall(calls), which delegatecalls each vault call in order as the caller and reverts all on the first failure.
func EncodeVaultV2Multicall(calls [][]byte) ([]byte, error) {
	args := make([]any, len(calls))
	for i, c := range calls {
		args[i] = c
	}
	calldata, err := multicallV2Fn.EncodeCall(args)
	if err != nil {
		return nil, fmt.Errorf("morpho: encodeVaultV2Multicall: %w", err)
	}
	return calldata, nil
}

// EncodeAdapterRealAssets returns the calldata for realAssets() on a Vault V2 adapter.
func EncodeAdapterRealAssets() []byte {
	return realAssetsFn.SelectorBytes()
}

// DecodeAdapterRealAssets decodes the assets an adapter reports for its vault.
func DecodeAdapterRealAssets(data []byte) (*big.Int, error) {
	out, err := realAssetsFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("morpho: decodeAdapterRealAssets: %w", err)
	}
	return out, nil
}

// EncodeIsVaultV2 returns the calldata for isVaultV2(account) on a VaultV2Factory.
func EncodeIsVaultV2(account *types.Address) ([]byte, error) {
	calldata, err := isVaultV2Fn.EncodeCall(account)
	if err != nil {
		return nil, fmt.Errorf("morpho: encodeIsVaultV2: %w", err)
	}
	return calldata, nil
}

// DecodeIsVaultV2 decodes whether the factory created the account.
func DecodeIsVaultV2(data []byte) (bool, error) {
	out, err := isVaultV2Fn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("morpho: decodeIsVaultV2: %w", err)
	}
	return out, nil
}

// DecodeError maps a Vault V2, bundle or public allocator custom error or a Morpho Blue require reason to its sentinel, else ErrUnknown with the reason or raw data.
func DecodeError(data []byte) error {
	if len(data) >= 4 {
		if err, ok := revertErrors[abi.Selector(data[:4])]; ok {
			return err
		}
		if err, ok := bundlesRevertErrors[abi.Selector(data[:4])]; ok {
			return err
		}
	}
	reason, err := abi.DecodeRevert(data)
	if err != nil {
		return fmt.Errorf("%w: %s", ErrUnknown, abi.TruncateRevertData(data))
	}
	if sentinel, ok := blueRevertReasons[reason]; ok {
		return sentinel
	}
	return fmt.Errorf("%w: %s", ErrUnknown, abi.TruncateRevertReason(reason))
}

// MapRevertError wraps a revert in err with DecodeError's result, keeping err in the chain, and returns other errors unchanged.
func MapRevertError(err error) error {
	rpcErr, ok := errors.AsType[*rpc.ResponseError](err)
	if ok && rpcErr == nil {
		return nil
	}
	if !ok {
		return err
	}

	data, hasData := rpcErr.RevertData()
	if !hasData {
		return err
	}

	return fmt.Errorf("%w: %w", DecodeError(data), err)
}

// mapVaultV2RevertError maps Vault V2 errors first, then the ERC-4626 and ERC-20 errors of the asset.
func mapVaultV2RevertError(err error) error {
	mapped := MapRevertError(err)
	if !errors.Is(mapped, ErrUnknown) {
		return mapped
	}
	if fallback := erc4626.MapRevertError(err); !errors.Is(fallback, erc4626.ErrUnknown) {
		return fallback
	}

	return mapped
}
