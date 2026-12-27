package bind

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

// PinBlock returns a shallow copy of opts, sharing From, Value and StateOverride (Clone opts first to keep the pin apart from later changes), whose Block names one fixed block so several calls read the same state; latest, safe, finalized and empty are resolved with one RPC call, earliest becomes 0x0, a hex number or block hash is kept, and pending or RequireCanonical with a number is rejected.
func PinBlock(ctx context.Context, c rpc.Client, opts *CallOptions) (*CallOptions, error) {
	out := NewCallOptions()
	if opts != nil {
		*out = *opts
	}

	if out.RequireCanonical && !ops.IsHexBytes(out.Block, types.HashLength) {
		return nil, fmt.Errorf("bind: pinBlock: %w: requireCanonical needs a block hash, so pin with PinBlockHash", ErrInvalidOptions)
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
		if !ops.IsHexBytes(b, types.HashLength) && !ops.IsHexUint[uint64](b) {
			return nil, fmt.Errorf("bind: pinBlock: %w: unknown block tag %q", ErrInvalidOptions, b)
		}
		tag = b
	}
	return out.WithBlock(tag), nil
}

// PinBlockHash returns a shallow copy of opts, sharing From, Value and StateOverride (Clone opts first to keep the pin apart from later changes), whose Block is the hash of the block opts names so later calls never read another block at the same height, though a node that still has a reorged-out block may serve it unless RequireCanonical is set; a block hash is kept without an RPC call and pending is rejected.
func PinBlockHash(ctx context.Context, c rpc.Client, opts *CallOptions) (*CallOptions, error) {
	out := NewCallOptions()
	if opts != nil {
		*out = *opts
	}

	b := out.Block
	switch b {
	case "":
		b = rpc.BlockTagLatest
	case rpc.BlockTagLatest, rpc.BlockTagSafe, rpc.BlockTagFinalized, rpc.BlockTagEarliest:
	case rpc.BlockTagPending:
		return nil, fmt.Errorf("bind: pinBlockHash: %w: pending state cannot be pinned", ErrInvalidOptions)
	default:
		if ops.IsHexBytes(b, types.HashLength) {
			return out, nil
		}
		if !ops.IsHexUint[uint64](b) {
			return nil, fmt.Errorf("bind: pinBlockHash: %w: unknown block tag %q", ErrInvalidOptions, b)
		}
	}

	var block core.Block
	if err := c.Call(ctx, rpc.ETHGetBlockByNumber("pin", b, false, &block)); err != nil {
		return nil, fmt.Errorf("bind: pinBlockHash: %w", err)
	}
	if block.Hash == nil {
		return nil, fmt.Errorf("bind: pinBlockHash: %w: no %s block", rpc.ErrInvalidResponse, b)
	}
	if n, err := encoding.Hex.DecodeUint64(b); err == nil && n != block.Number {
		return nil, fmt.Errorf("bind: pinBlockHash: %w: block %s resolved to block %d", rpc.ErrInvalidResponse, b, block.Number)
	}

	return out.WithBlock(block.Hash.String()), nil
}
