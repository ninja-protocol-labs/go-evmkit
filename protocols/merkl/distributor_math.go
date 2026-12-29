package merkl

import (
	"errors"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
)

// ErrCumulativeBelowClaimed is Claimable's error for a cumulative amount under the claimed one, where claim would revert with an arithmetic panic.
var ErrCumulativeBelowClaimed = errors.New("cumulative amount below claimed")

// Claimable returns what claim pays out for a leaf, its cumulative amount minus claimed(user, token).Amount.
func Claimable(cumulative, claimed *big.Int) (*big.Int, error) {
	if !ops.IsUint(cumulative, 256) {
		return nil, fmt.Errorf("merkl: claimable: %w: cumulative %v is nil or not a uint256", bind.ErrInvalidRequest, cumulative)
	}
	if !ops.IsUint(claimed, 256) {
		return nil, fmt.Errorf("merkl: claimable: %w: claimed %v is nil or not a uint256", bind.ErrInvalidRequest, claimed)
	}
	if cumulative.Cmp(claimed) < 0 {
		return nil, fmt.Errorf("merkl: claimable: %w: %s is below %s", ErrCumulativeBelowClaimed, cumulative, claimed)
	}
	return new(big.Int).Sub(cumulative, claimed), nil
}
