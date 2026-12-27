package tx

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

// ErrReceiptHashMismatch means the node returned a receipt for a different transaction than the one requested.
var ErrReceiptHashMismatch = errors.New("tx: receipt is for a different transaction")

// defaultReceiptPollInterval is used by WaitForReceipt when pollInterval is <= 0.
const defaultReceiptPollInterval = 2 * time.Second

// WaitForReceipt polls eth_getTransactionReceipt for hash until a receipt appears, ctx is done, or a non-zero timeout elapses.
// A nil error means mined, not successful or final: check Success and wait for depth, safe or finalized separately.
func WaitForReceipt(ctx context.Context, c rpc.Client, hash *types.Hash, pollInterval, timeout time.Duration) (*core.Receipt, error) {
	if hash == nil {
		return nil, fmt.Errorf("tx: wait for receipt: hash is nil")
	}
	if pollInterval <= 0 {
		pollInterval = defaultReceiptPollInterval
	}
	if timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, timeout)
		defer cancel()
	}

	for {
		var receipt core.Receipt
		if err := c.Call(ctx, rpc.ETHGetTransactionReceipt("receipt", hash.String(), &receipt)); err != nil {
			return nil, fmt.Errorf("tx: wait for receipt: %w", err)
		}
		if receipt.Mined() {
			if !receipt.TxHash.Equal(hash) {
				return nil, fmt.Errorf("%w: receipt hash %s, not %s", ErrReceiptHashMismatch, receipt.TxHash, hash)
			}
			return &receipt, nil
		}

		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(pollInterval):
		}
	}
}
