package tx

import (
	"fmt"
	"math"
	"math/big"
	"slices"

	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

const (
	// defaultTipPercentile is the per-block tip percentile Build reads when none is set.
	defaultTipPercentile = 50
	// defaultTipBlocks is how many recent blocks Build reads tips from when none is set.
	defaultTipBlocks = 10
	// maxTipBlocks is the most blocks geth serves in one eth_feeHistory call.
	maxTipBlocks = 1024
)

// resolveTipPercentile applies the defaults to zero values and checks percentile is in [0, 100] and blocks at most 1024.
func resolveTipPercentile(percentile float64, blocks uint64) (float64, uint64, error) {
	if math.IsNaN(percentile) || percentile < 0 || percentile > 100 {
		return 0, 0, fmt.Errorf("tx: tipPercentile: percentile %v is outside [0, 100]", percentile)
	}
	if blocks > maxTipBlocks {
		return 0, 0, fmt.Errorf("tx: tipPercentile: blocks %d exceeds %d", blocks, maxTipBlocks)
	}

	if percentile == 0 {
		percentile = defaultTipPercentile
	}
	if blocks == 0 {
		blocks = defaultTipBlocks
	}
	return percentile, blocks, nil
}

// feeHistoryTips returns the median of the per-block tips at the single requested percentile (nil when the node reports none) and the next block's base fee.
func feeHistoryTips(h *rpc.FeeHistory) (*big.Int, *big.Int, error) {
	nextBaseFee := h.NextBaseFee()
	if nextBaseFee == nil {
		return nil, nil, fmt.Errorf("tx: feeHistory: chain does not report baseFeePerGas")
	}
	if len(h.Reward) == 0 {
		return nil, nextBaseFee, nil
	}
	tips := make([]*big.Int, len(h.Reward))
	for i := range h.Reward {
		if len(h.Reward[i]) != 1 {
			return nil, nil, fmt.Errorf("tx: feeHistory: reward[%d]: expected one percentile, got %d", i, len(h.Reward[i]))
		}
		tips[i] = h.Reward[i][0]
	}

	slices.SortFunc(tips, (*big.Int).Cmp)
	mid := len(tips) / 2
	if len(tips)%2 == 1 {
		return ops.BigCopy(tips[mid]), nextBaseFee, nil
	}
	tip := ops.BigAdd(tips[mid-1], tips[mid])
	return tip.Rsh(tip, 1), nextBaseFee, nil
}
