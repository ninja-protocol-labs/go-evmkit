package bind

import (
	"context"
	"fmt"
	"strings"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

// blockHashHexLen is the length of a 0x-prefixed 32-byte block hash.
const blockHashHexLen = 2 + 64

// PinBlock returns a copy of opts whose Block names one fixed block, so several calls read the same state; latest, safe, finalized and empty are resolved with one RPC call, earliest becomes 0x0, a hex number or block hash is kept, and pending is rejected.
func PinBlock(ctx context.Context, c rpc.Client, opts *CallOptions) (*CallOptions, error) {
	out := NewCallOptions()
	if opts != nil {
		*out = *opts
	}

	var tag string
	switch b := out.Block; b {
	case "", rpc.BlockTagLatest:
		var number string
		if err := c.Call(ctx, rpc.ETHBlockNumber("pin", &number)); err != nil {
			return nil, fmt.Errorf("bind: pinBlock: %w", err)
		}
		if !ops.IsHexUint[uint64](number) {
			return nil, fmt.Errorf("bind: pinBlock: %w: block number %q", rpc.ErrInvalidResponse, number)
		}
		tag = number
	case rpc.BlockTagSafe, rpc.BlockTagFinalized:
		var block core.Block
		if err := c.Call(ctx, rpc.ETHGetBlockByNumber("pin", b, false, &block)); err != nil {
			return nil, fmt.Errorf("bind: pinBlock: %w", err)
		}
		if block.Hash == nil {
			return nil, fmt.Errorf("bind: pinBlock: %w: no %s block", rpc.ErrInvalidResponse, b)
		}
		tag = encoding.Hex.EncodeUint64(block.Number)
	case rpc.BlockTagEarliest:
		tag = encoding.Hex.EncodeUint64(0)
	case rpc.BlockTagPending:
		return nil, fmt.Errorf("bind: pinBlock: %w: pending state cannot be pinned", ErrInvalidOptions)
	default:
		if strings.HasPrefix(b, "0x") && len(b) == blockHashHexLen {
			if _, err := types.NewHashFromHex(b); err != nil {
				return nil, fmt.Errorf("bind: pinBlock: %w: block hash %q: %w", ErrInvalidOptions, b, err)
			}
		} else if !ops.IsHexUint[uint64](b) {
			return nil, fmt.Errorf("bind: pinBlock: %w: unknown block tag %q", ErrInvalidOptions, b)
		}
		tag = b
	}

	return out.WithBlock(tag), nil
}
