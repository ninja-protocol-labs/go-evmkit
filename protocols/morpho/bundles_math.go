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

// Deduct returns the fee a bundle deducts from assets, floor(assets*Pct/1e18): deposits, supplies, withdrawals and borrows net of penalties.
func (f *ReferralFee) Deduct(assets *big.Int) (*big.Int, error) {
	if err := f.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: referralFeeDeduct: %w", err)
	}
	if !ops.IsUint(assets, 256) {
		return nil, fmt.Errorf("morpho: referralFeeDeduct: %w: assets %v is nil or not a uint256", bind.ErrInvalidRequest, assets)
	}
	if f == nil {
		return new(big.Int), nil
	}
	v, ok := ops.MulDivUint256(assets, f.Pct, wad, ops.RoundDown)
	if !ok {
		return nil, fmt.Errorf("morpho: referralFeeDeduct: %w", ErrMathReverts)
	}
	return v, nil
}

// OnTop returns the fee a bundle charges on top of repaid assets, floor(assets*Pct/(1e18-Pct)): repays and borrow migrations.
func (f *ReferralFee) OnTop(assets *big.Int) (*big.Int, error) {
	if err := f.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: referralFeeOnTop: %w", err)
	}
	if !ops.IsUint(assets, 256) {
		return nil, fmt.Errorf("morpho: referralFeeOnTop: %w: assets %v is nil or not a uint256", bind.ErrInvalidRequest, assets)
	}
	if f == nil {
		return new(big.Int), nil
	}
	v, ok := ops.MulDivUint256(assets, f.Pct, new(big.Int).Sub(wad, f.Pct), ops.RoundDown)
	if !ok {
		return nil, fmt.Errorf("morpho: referralFeeOnTop: %w", ErrMathReverts)
	}
	return v, nil
}

// Gross returns floor(net*1e18/(1e18-Pct)), the amount to pass so that net is left after Deduct; add the reallocation penalties for a borrow or withdrawal.
func (f *ReferralFee) Gross(net *big.Int) (*big.Int, error) {
	if err := f.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: referralFeeGross: %w", err)
	}
	if !ops.IsUint(net, 256) {
		return nil, fmt.Errorf("morpho: referralFeeGross: %w: net %v is nil or not a uint256", bind.ErrInvalidRequest, net)
	}
	if f == nil {
		return new(big.Int).Set(net), nil
	}
	v, ok := ops.MulDivUint256(net, wad, new(big.Int).Sub(wad, f.Pct), ops.RoundDown)
	if !ok {
		return nil, fmt.Errorf("morpho: referralFeeGross: %w", ErrMathReverts)
	}
	return v, nil
}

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
	if !ok || new(big.Int).Add(new(big.Int).Mul(assets, sharePriceScale), new(big.Int).Sub(shares, big.NewInt(1))).BitLen() > 256 {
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
