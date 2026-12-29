package morpho

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
)

var (
	midnightCbp = ops.Pow10(12)
	midnightDay = big.NewInt(86_400)
)

// MidnightMaxLif returns ConstantsLib.maxLif, the liquidation incentive cap 1/(1 - cursor*(1 - lltv)) in WAD.
func MidnightMaxLif(lltv, liquidationCursor *big.Int) (*big.Int, error) {
	if !ops.IsUint(lltv, 256) || !ops.IsUint(liquidationCursor, 256) {
		return nil, fmt.Errorf("morpho: midnightMaxLif: %w: lltv %v or liquidation cursor %v is nil or not a uint256", bind.ErrInvalidRequest, lltv, liquidationCursor)
	}
	if lltv.Cmp(wad) > 0 {
		return nil, fmt.Errorf("morpho: midnightMaxLif: %w: lltv %s is above 1", ErrMathReverts, lltv)
	}
	inner, ok := ops.MulDivUint256(liquidationCursor, new(big.Int).Sub(wad, lltv), wad, ops.RoundDown)
	if !ok {
		return nil, fmt.Errorf("morpho: midnightMaxLif: %w", ErrMathReverts)
	}
	denominator := new(big.Int).Sub(wad, inner)
	if denominator.Sign() <= 0 {
		return nil, fmt.Errorf("morpho: midnightMaxLif: %w: cursor * (1 - lltv) = %s is not below 1", ErrMathReverts, inner)
	}
	v, ok := ops.MulDivUint256(wad, wad, denominator, ops.RoundDown)
	if !ok {
		return nil, fmt.Errorf("morpho: midnightMaxLif: %w", ErrMathReverts)
	}
	return v, nil
}
