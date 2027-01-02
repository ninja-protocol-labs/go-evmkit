package sgho

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// Function signatures from sGho beyond ERC-4626 and ERC-2612.
var (
	ghoFn               = abi.NewFunction("GHO", nil, abi.NewTypes(abi.Address))
	maxSafeRateFn       = abi.NewFunction("MAX_SAFE_RATE", nil, abi.NewTypes(abi.Uint16))
	revisionFn          = abi.NewFunction("SGHO_REVISION", nil, abi.NewTypes(abi.Uint64))
	targetRateFn        = abi.NewFunction("targetRate", nil, abi.NewTypes(abi.Uint16))
	pendingTargetRateFn = abi.NewFunction("pendingTargetRate", nil, abi.NewTypes(abi.Uint16, abi.Uint40))
	supplyCapFn         = abi.NewFunction("supplyCap", nil, abi.NewTypes(abi.Uint256))
	yieldIndexFn        = abi.NewFunction("yieldIndex", nil, abi.NewTypes(abi.Uint256))
	lastUpdateFn        = abi.NewFunction("lastUpdate", nil, abi.NewTypes(abi.Uint256))
	pausedFn            = abi.NewFunction("paused", nil, abi.NewTypes(abi.Bool))
	depositWithPermitFn = abi.NewFunction("depositWithPermit", abi.NewTypes(abi.Uint256, abi.Address, abi.Uint256, abi.Tuple(abi.Uint8, abi.Bytes32, abi.Bytes32)), abi.NewTypes(abi.Uint256))
)

// EncodeGHO returns the calldata for GHO().
func EncodeGHO() []byte {
	return ghoFn.SelectorBytes()
}

// DecodeGHO decodes the return data of GHO, the vault's asset.
func DecodeGHO(data []byte) (*types.Address, error) {
	out, err := ghoFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("sgho: decodeGHO: %w", err)
	}
	return out, nil
}

// EncodeMaxSafeRate returns the calldata for MAX_SAFE_RATE().
func EncodeMaxSafeRate() []byte {
	return maxSafeRateFn.SelectorBytes()
}

// DecodeMaxSafeRate decodes the return data of MAX_SAFE_RATE, the highest target rate in basis points.
func DecodeMaxSafeRate(data []byte) (*big.Int, error) {
	out, err := maxSafeRateFn.DecodeSingleReturn[uint16](data)
	if err != nil {
		return nil, fmt.Errorf("sgho: decodeMaxSafeRate: %w", err)
	}
	return new(big.Int).SetUint64(uint64(out)), nil
}

// EncodeRevision returns the calldata for SGHO_REVISION().
func EncodeRevision() []byte {
	return revisionFn.SelectorBytes()
}

// DecodeRevision decodes the return data of SGHO_REVISION, the implementation's initializer revision.
func DecodeRevision(data []byte) (uint64, error) {
	out, err := revisionFn.DecodeSingleReturn[uint64](data)
	if err != nil {
		return 0, fmt.Errorf("sgho: decodeRevision: %w", err)
	}
	return out, nil
}

// EncodeTargetRate returns the calldata for targetRate().
func EncodeTargetRate() []byte {
	return targetRateFn.SelectorBytes()
}

// DecodeTargetRate decodes the return data of targetRate, the annual rate in basis points compounded every second.
func DecodeTargetRate(data []byte) (*big.Int, error) {
	out, err := targetRateFn.DecodeSingleReturn[uint16](data)
	if err != nil {
		return nil, fmt.Errorf("sgho: decodeTargetRate: %w", err)
	}
	return new(big.Int).SetUint64(uint64(out)), nil
}

// EncodePendingTargetRate returns the calldata for pendingTargetRate().
func EncodePendingTargetRate() []byte {
	return pendingTargetRateFn.SelectorBytes()
}

// DecodePendingTargetRate decodes the return data of pendingTargetRate, zero in both fields when nothing is scheduled.
func DecodePendingTargetRate(data []byte) (*PendingTargetRate, error) {
	vals, err := pendingTargetRateFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("sgho: decodePendingTargetRate: %w", err)
	}
	if len(vals) != 2 {
		return nil, fmt.Errorf("sgho: decodePendingTargetRate: %d values, not 2", len(vals))
	}
	rate, ok := vals[0].(uint16)
	if !ok {
		return nil, fmt.Errorf("sgho: decodePendingTargetRate: unexpected decoded type for rate: %T", vals[0])
	}
	effectiveAt, ok := vals[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("sgho: decodePendingTargetRate: unexpected decoded type for effectiveAt: %T", vals[1])
	}
	return NewPendingTargetRate(new(big.Int).SetUint64(uint64(rate)), effectiveAt), nil
}

// EncodeSupplyCap returns the calldata for supplyCap().
func EncodeSupplyCap() []byte {
	return supplyCapFn.SelectorBytes()
}

// DecodeSupplyCap decodes the return data of supplyCap, the cap on total assets in whole GHO, not wei.
func DecodeSupplyCap(data []byte) (*big.Int, error) {
	out, err := supplyCapFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("sgho: decodeSupplyCap: %w", err)
	}
	return out, nil
}

// EncodeYieldIndex returns the calldata for yieldIndex().
func EncodeYieldIndex() []byte {
	return yieldIndexFn.SelectorBytes()
}

// DecodeYieldIndex decodes the return data of yieldIndex, the ray index at the last checkpoint.
func DecodeYieldIndex(data []byte) (*big.Int, error) {
	out, err := yieldIndexFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("sgho: decodeYieldIndex: %w", err)
	}
	return out, nil
}

// EncodeLastUpdate returns the calldata for lastUpdate().
func EncodeLastUpdate() []byte {
	return lastUpdateFn.SelectorBytes()
}

// DecodeLastUpdate decodes the return data of lastUpdate, the timestamp of the last checkpoint.
func DecodeLastUpdate(data []byte) (*big.Int, error) {
	out, err := lastUpdateFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("sgho: decodeLastUpdate: %w", err)
	}
	return out, nil
}

// EncodePaused returns the calldata for paused().
func EncodePaused() []byte {
	return pausedFn.SelectorBytes()
}

// DecodePaused decodes the return data of paused, true while every transfer, deposit and redeem reverts.
func DecodePaused(data []byte) (bool, error) {
	out, err := pausedFn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("sgho: decodePaused: %w", err)
	}
	return out, nil
}

// EncodeDepositWithPermit returns the calldata for depositWithPermit(assets, receiver, deadline, (v, r, s)).
func EncodeDepositWithPermit(assets *big.Int, receiver *types.Address, deadline *big.Int, sig *types.Signature) ([]byte, error) {
	if sig == nil || sig.IsZero() {
		return nil, fmt.Errorf("sgho: encodeDepositWithPermit: signature is nil or empty")
	}
	r, s := sig.RBytes(), sig.SBytes()
	data, err := depositWithPermitFn.EncodeCall(assets, receiver, deadline, []any{sig.LegacyVByte(), r[:], s[:]})
	if err != nil {
		return nil, fmt.Errorf("sgho: encodeDepositWithPermit: %w", err)
	}
	return data, nil
}

// DecodeDepositWithPermit decodes the return data of depositWithPermit, the shares minted.
func DecodeDepositWithPermit(data []byte) (*big.Int, error) {
	out, err := depositWithPermitFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("sgho: decodeDepositWithPermit: %w", err)
	}
	return out, nil
}
