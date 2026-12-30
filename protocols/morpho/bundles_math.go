package morpho

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

var sharePriceScale = ops.Pow10(27)

// PenaltyAssets returns the sum of ceil(Assets*Penalty/1e18) over allocations, what a Blue bundle flash loans to pay the public allocator.
func PenaltyAssets(allocations []PublicAllocation) (*big.Int, error) {
	total := new(big.Int)
	for i := range allocations {
		if !ops.IsUint(allocations[i].Assets, 128) {
			return nil, fmt.Errorf("morpho: penaltyAssets: %w: allocations[%d] assets %v is nil or not a uint128", bind.ErrInvalidRequest, i, allocations[i].Assets)
		}
		v, ok := ops.MulDivUint256(allocations[i].Assets, new(big.Int).SetUint64(allocations[i].Penalty), wad, ops.RoundUp)
		if !ok {
			return nil, fmt.Errorf("morpho: penaltyAssets: %w", ErrMathReverts)
		}
		total.Add(total, v)
	}
	if !ops.IsUint(total, 256) {
		return nil, fmt.Errorf("morpho: penaltyAssets: %w: total %s overflows", ErrMathReverts, total)
	}
	return total, nil
}

// DepositSharePriceE27 returns ceil(assets*1e27/shares) in raw units, the price a deposit or migration checks against its max share price.
func DepositSharePriceE27(assets, shares *big.Int) (*big.Int, error) {
	if !ops.IsUint(assets, 256) || !ops.IsUint(shares, 256) || shares.Sign() == 0 {
		return nil, fmt.Errorf("morpho: depositSharePriceE27: %w: assets %v or shares %v is nil, not a uint256 or zero shares", bind.ErrInvalidRequest, assets, shares)
	}
	v, ok := ops.MulDivUint256(assets, sharePriceScale, shares, ops.RoundUp)
	if !ok || ops.BigAdd(ops.BigMul(assets, sharePriceScale), ops.BigSub(shares, big.NewInt(1))).BitLen() > 256 {
		return nil, fmt.Errorf("morpho: depositSharePriceE27: %w", ErrMathReverts)
	}
	return v, nil
}

// ExitSharePriceE27 returns floor(assets*1e27/shares) in raw units, the price a force withdrawal checks against its min share price.
func ExitSharePriceE27(assets, shares *big.Int) (*big.Int, error) {
	if !ops.IsUint(assets, 256) || !ops.IsUint(shares, 256) || shares.Sign() == 0 {
		return nil, fmt.Errorf("morpho: exitSharePriceE27: %w: assets %v or shares %v is nil, not a uint256 or zero shares", bind.ErrInvalidRequest, assets, shares)
	}
	v, ok := ops.MulDivUint256(assets, sharePriceScale, shares, ops.RoundDown)
	if !ok {
		return nil, fmt.Errorf("morpho: exitSharePriceE27: %w", ErrMathReverts)
	}
	return v, nil
}

// AdapterMarketID returns keccak256(abi.encode("this/marketParams", adapter, params)), the id a MorphoMarketV1AdapterV2 and the public allocator key a market by.
func AdapterMarketID(adapter *types.Address, params *MarketParams) (*types.Hash, error) {
	if adapter == nil {
		return nil, fmt.Errorf("morpho: adapterMarketID: %w: adapter is nil", bind.ErrInvalidRequest)
	}
	if err := params.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: adapterMarketID: %w", err)
	}
	encoded, err := abi.Pack(adapterMarketIDTypes, "this/marketParams", adapter, []any{params.LoanToken, params.CollateralToken, params.Oracle, params.Irm, params.Lltv})
	if err != nil {
		return nil, fmt.Errorf("morpho: adapterMarketID: %w", err)
	}
	return core.Keccak256(encoded), nil
}
