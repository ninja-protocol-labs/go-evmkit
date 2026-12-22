package bind

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

// CheckChainID returns ErrChainMismatch when c is connected to a chain other than chainID, so a misconfigured RPC URL fails before any state is read.
func CheckChainID(ctx context.Context, c rpc.Client, chainID uint64) error {
	var raw string
	if err := c.Call(ctx, rpc.ETHChainID("chainId", &raw)); err != nil {
		return fmt.Errorf("bind: checkChainID: %w", err)
	}
	if !ops.IsHexUint[uint64](raw) {
		return fmt.Errorf("bind: checkChainID: %w: chain id %q", rpc.ErrInvalidResponse, raw)
	}
	id, _ := encoding.Hex.DecodeUint64(raw)
	if id != chainID {
		return fmt.Errorf("bind: checkChainID: %w: client is on chain %d, not %d", ErrChainMismatch, id, chainID)
	}
	return nil
}
