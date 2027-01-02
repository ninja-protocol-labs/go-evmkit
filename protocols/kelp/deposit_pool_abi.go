package kelp

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// Function signatures of the Kelp LRTDepositPool deposit calls and views, without the operator and manager ones.
var (
	minAmountToDepositFn    = abi.NewFunction("minAmountToDeposit", nil, abi.NewTypes(abi.Uint256))
	rsETHAmountToMintFn     = abi.NewFunction("getRsETHAmountToMint", abi.NewTypes(abi.Address, abi.Uint256), abi.NewTypes(abi.Uint256))
	assetCurrentLimitFn     = abi.NewFunction("getAssetCurrentLimit", abi.NewTypes(abi.Address), abi.NewTypes(abi.Uint256))
	totalAssetDepositsFn    = abi.NewFunction("getTotalAssetDeposits", abi.NewTypes(abi.Address), abi.NewTypes(abi.Uint256))
	assetDistributionDataFn = abi.NewFunction("getAssetDistributionData", abi.NewTypes(abi.Address), abi.NewTypes(abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256))
	ethDistributionDataFn   = abi.NewFunction("getETHDistributionData", nil, abi.NewTypes(abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256))
	pausedFn                = abi.NewFunction("paused", nil, abi.NewTypes(abi.Bool))
	depositETHFn            = abi.NewFunction("depositETH", abi.NewTypes(abi.Uint256, abi.String), nil)
	depositAssetFn          = abi.NewFunction("depositAsset", abi.NewTypes(abi.Address, abi.Uint256, abi.Uint256, abi.String), nil)
)

// EncodeMinAmountToDeposit returns the calldata for minAmountToDeposit().
func EncodeMinAmountToDeposit() []byte {
	return minAmountToDepositFn.SelectorBytes()
}

// DecodeMinAmountToDeposit decodes the return data of minAmountToDeposit, the smallest deposit in asset wei.
func DecodeMinAmountToDeposit(data []byte) (*big.Int, error) {
	out, err := minAmountToDepositFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("kelp: decodeMinAmountToDeposit: %w", err)
	}
	return out, nil
}

// EncodeRSETHAmountToMint returns the calldata for getRsETHAmountToMint(asset, amount).
func EncodeRSETHAmountToMint(asset *types.Address, amount *big.Int) ([]byte, error) {
	data, err := rsETHAmountToMintFn.EncodeCall(asset, amount)
	if err != nil {
		return nil, fmt.Errorf("kelp: encodeRSETHAmountToMint: %w", err)
	}
	return data, nil
}

// DecodeRSETHAmountToMint decodes the return data of getRsETHAmountToMint, the rsETH a deposit of Amount Asset mints at the oracle prices.
func DecodeRSETHAmountToMint(data []byte) (*big.Int, error) {
	out, err := rsETHAmountToMintFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("kelp: decodeRSETHAmountToMint: %w", err)
	}
	return out, nil
}

// EncodeAssetCurrentLimit returns the calldata for getAssetCurrentLimit(asset).
func EncodeAssetCurrentLimit(asset *types.Address) ([]byte, error) {
	data, err := assetCurrentLimitFn.EncodeCall(asset)
	if err != nil {
		return nil, fmt.Errorf("kelp: encodeAssetCurrentLimit: %w", err)
	}
	return data, nil
}

// DecodeAssetCurrentLimit decodes the return data of getAssetCurrentLimit, how much more of Asset the pool accepts before its deposit limit.
func DecodeAssetCurrentLimit(data []byte) (*big.Int, error) {
	out, err := assetCurrentLimitFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("kelp: decodeAssetCurrentLimit: %w", err)
	}
	return out, nil
}

// EncodeTotalAssetDeposits returns the calldata for getTotalAssetDeposits(asset).
func EncodeTotalAssetDeposits(asset *types.Address) ([]byte, error) {
	data, err := totalAssetDepositsFn.EncodeCall(asset)
	if err != nil {
		return nil, fmt.Errorf("kelp: encodeTotalAssetDeposits: %w", err)
	}
	return data, nil
}

// DecodeTotalAssetDeposits decodes the return data of getTotalAssetDeposits, the Asset held across the pool, node delegators, EigenLayer and the vaults.
func DecodeTotalAssetDeposits(data []byte) (*big.Int, error) {
	out, err := totalAssetDepositsFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("kelp: decodeTotalAssetDeposits: %w", err)
	}
	return out, nil
}

// EncodeAssetDistributionData returns the calldata for getAssetDistributionData(asset).
func EncodeAssetDistributionData(asset *types.Address) ([]byte, error) {
	data, err := assetDistributionDataFn.EncodeCall(asset)
	if err != nil {
		return nil, fmt.Errorf("kelp: encodeAssetDistributionData: %w", err)
	}
	return data, nil
}

// DecodeAssetDistributionData decodes the return data of getAssetDistributionData, where the deposited Asset sits.
func DecodeAssetDistributionData(data []byte) (*DistributionData, error) {
	vals, err := assetDistributionDataFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("kelp: decodeAssetDistributionData: %w", err)
	}
	if len(vals) != 6 {
		return nil, fmt.Errorf("kelp: decodeAssetDistributionData: %d values, not 6", len(vals))
	}
	inDepositPool, ok := vals[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("kelp: decodeAssetDistributionData: unexpected decoded type for inDepositPool: %T", vals[0])
	}
	inNodeDelegators, ok := vals[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("kelp: decodeAssetDistributionData: unexpected decoded type for inNodeDelegators: %T", vals[1])
	}
	stakedInEigenLayer, ok := vals[2].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("kelp: decodeAssetDistributionData: unexpected decoded type for stakedInEigenLayer: %T", vals[2])
	}
	unstakingFromEigenLayer, ok := vals[3].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("kelp: decodeAssetDistributionData: unexpected decoded type for unstakingFromEigenLayer: %T", vals[3])
	}
	inConverter, ok := vals[4].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("kelp: decodeAssetDistributionData: unexpected decoded type for inConverter: %T", vals[4])
	}
	inUnstakingVault, ok := vals[5].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("kelp: decodeAssetDistributionData: unexpected decoded type for inUnstakingVault: %T", vals[5])
	}
	return NewDistributionData(inDepositPool, inNodeDelegators, stakedInEigenLayer, unstakingFromEigenLayer, inConverter, inUnstakingVault), nil
}

// EncodeETHDistributionData returns the calldata for getETHDistributionData().
func EncodeETHDistributionData() []byte {
	return ethDistributionDataFn.SelectorBytes()
}

// DecodeETHDistributionData decodes the return data of getETHDistributionData, where the deposited ETH sits.
func DecodeETHDistributionData(data []byte) (*DistributionData, error) {
	vals, err := ethDistributionDataFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("kelp: decodeETHDistributionData: %w", err)
	}
	if len(vals) != 6 {
		return nil, fmt.Errorf("kelp: decodeETHDistributionData: %d values, not 6", len(vals))
	}
	inDepositPool, ok := vals[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("kelp: decodeETHDistributionData: unexpected decoded type for inDepositPool: %T", vals[0])
	}
	inNodeDelegators, ok := vals[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("kelp: decodeETHDistributionData: unexpected decoded type for inNodeDelegators: %T", vals[1])
	}
	stakedInEigenLayer, ok := vals[2].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("kelp: decodeETHDistributionData: unexpected decoded type for stakedInEigenLayer: %T", vals[2])
	}
	unstakingFromEigenLayer, ok := vals[3].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("kelp: decodeETHDistributionData: unexpected decoded type for unstakingFromEigenLayer: %T", vals[3])
	}
	inConverter, ok := vals[4].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("kelp: decodeETHDistributionData: unexpected decoded type for inConverter: %T", vals[4])
	}
	inUnstakingVault, ok := vals[5].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("kelp: decodeETHDistributionData: unexpected decoded type for inUnstakingVault: %T", vals[5])
	}
	return NewDistributionData(inDepositPool, inNodeDelegators, stakedInEigenLayer, unstakingFromEigenLayer, inConverter, inUnstakingVault), nil
}

// EncodePaused returns the calldata for paused().
func EncodePaused() []byte {
	return pausedFn.SelectorBytes()
}

// DecodePaused decodes the return data of paused, whether the contract is paused.
func DecodePaused(data []byte) (bool, error) {
	out, err := pausedFn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("kelp: decodePaused: %w", err)
	}
	return out, nil
}

// EncodeDepositETH returns the calldata for depositETH(minRSETHAmountExpected, referralID).
func EncodeDepositETH(minRSETHAmountExpected *big.Int, referralID string) ([]byte, error) {
	data, err := depositETHFn.EncodeCall(minRSETHAmountExpected, referralID)
	if err != nil {
		return nil, fmt.Errorf("kelp: encodeDepositETH: %w", err)
	}
	return data, nil
}

// EncodeDepositAsset returns the calldata for depositAsset(asset, amount, minRSETHAmountExpected, referralID).
func EncodeDepositAsset(asset *types.Address, amount, minRSETHAmountExpected *big.Int, referralID string) ([]byte, error) {
	data, err := depositAssetFn.EncodeCall(asset, amount, minRSETHAmountExpected, referralID)
	if err != nil {
		return nil, fmt.Errorf("kelp: encodeDepositAsset: %w", err)
	}
	return data, nil
}
