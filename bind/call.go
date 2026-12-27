package bind

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

// CallOptions configures an eth_call, where nil means no from, latest block and no value.
// The With methods change o in place, so build options per request instead of sharing one across goroutines.
type CallOptions struct {
	// From is the simulated msg.sender, omitted when nil.
	From *types.Address
	// Block is the block tag, hex number or block hash, where empty means rpc.BlockTagLatest.
	Block string
	// Value is the simulated msg.value for payable functions, omitted when nil.
	Value *big.Int
	// StateOverride is the eth_call state override, omitted when nil.
	StateOverride *rpc.StateOverride
}

// NewCallOptions returns empty CallOptions: no from, latest block, no value.
func NewCallOptions() *CallOptions {
	return new(CallOptions)
}

// WithFrom sets From in place and returns o.
func (o *CallOptions) WithFrom(from *types.Address) *CallOptions {
	o.From = from
	return o
}

// WithBlock sets Block in place and returns o.
func (o *CallOptions) WithBlock(tag string) *CallOptions {
	o.Block = tag
	return o
}

// WithValue sets Value in place and returns o.
func (o *CallOptions) WithValue(value *big.Int) *CallOptions {
	o.Value = value
	return o
}

// WithStateOverride sets StateOverride in place and returns o.
func (o *CallOptions) WithStateOverride(override *rpc.StateOverride) *CallOptions {
	o.StateOverride = override
	return o
}

// Clone returns a deep copy of o whose From, Value and StateOverride no longer follow later changes to o; nil clones to empty options.
func (o *CallOptions) Clone() *CallOptions {
	c := NewCallOptions()
	if o == nil {
		return c
	}
	c.Block = o.Block
	if o.From != nil {
		c.From = o.From.Copy()
	}
	if o.Value != nil {
		c.Value = new(big.Int).Set(o.Value)
	}
	if o.StateOverride != nil {
		c.StateOverride = o.StateOverride.Clone()
	}
	return c
}

// Call runs eth_call against to and returns the raw return data. RPC
// errors are returned unwrapped so callers can map revert data to sentinels.
func Call(ctx context.Context, c rpc.Client, opts *CallOptions, to *types.Address, calldata []byte) ([]byte, error) {
	if to == nil {
		return nil, fmt.Errorf("bind: call: %w: to is nil", ErrInvalidRequest)
	}
	if opts == nil {
		opts = NewCallOptions()
	}
	if err := opts.StateOverride.Validate(); err != nil {
		return nil, fmt.Errorf("bind: call: %w: %w", ErrInvalidOptions, err)
	}

	var from, value string
	if opts.From != nil {
		from = opts.From.String()
	}
	if opts.Value != nil {
		v, err := encoding.Hex.EncodeBig(opts.Value)
		if err != nil {
			return nil, fmt.Errorf("bind: call: %w: value: %w", ErrInvalidOptions, err)
		}
		value = v
	}
	args := rpc.NewCallArgs(from, value, encoding.Hex.EncodePrefixed(calldata)).WithTo(to.String())

	block := opts.Block
	if block == "" {
		block = rpc.BlockTagLatest
	}

	var raw string
	if err := c.Call(ctx, rpc.ETHCall("call", args, block, opts.StateOverride, &raw)); err != nil {
		return nil, err
	}
	if raw == "" {
		return nil, fmt.Errorf("bind: call: %w: eth_call: result is null or empty", rpc.ErrInvalidResponse)
	}
	data, err := encoding.Hex.Decode(raw)
	if err != nil {
		return nil, fmt.Errorf("bind: call: %w", err)
	}
	return data, nil
}
