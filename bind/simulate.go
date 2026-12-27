package bind

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

// SimulateOptions configures Simulate; a nil *SimulateOptions means latest block and no flags.
type SimulateOptions struct {
	// Block is the parent block tag or hex number; empty means rpc.BlockTagLatest.
	Block string
	// StateOverride is applied before the first call; nil omits it.
	StateOverride *rpc.StateOverride
	// TraceTransfers adds a synthetic Transfer log for every native value transfer.
	TraceTransfers bool
	// Validation enforces nonce, balance and fee checks as for a real transaction.
	Validation bool
}

// NewSimulateOptions returns empty SimulateOptions: latest block, no override, no flags.
func NewSimulateOptions() *SimulateOptions {
	return new(SimulateOptions)
}

// WithBlock sets Block in place and returns o.
func (o *SimulateOptions) WithBlock(tag string) *SimulateOptions {
	o.Block = tag
	return o
}

// WithStateOverride sets StateOverride in place and returns o.
func (o *SimulateOptions) WithStateOverride(override *rpc.StateOverride) *SimulateOptions {
	o.StateOverride = override
	return o
}

// WithTraceTransfers enables TraceTransfers in place and returns o.
func (o *SimulateOptions) WithTraceTransfers() *SimulateOptions {
	o.TraceTransfers = true
	return o
}

// WithValidation enables Validation in place and returns o.
func (o *SimulateOptions) WithValidation() *SimulateOptions {
	o.Validation = true
	return o
}

// SimulateCall is one call of a simulation; calls run in order, each seeing the state left by the previous ones.
type SimulateCall struct {
	From *types.Address
	// To is the callee; nil creates a contract from Data.
	To *types.Address
	// Value is msg.value in wei; nil omits it.
	Value *big.Int
	Data  []byte
}

// NewSimulateCall returns a SimulateCall from from to to with value and data.
func NewSimulateCall(from, to *types.Address, value *big.Int, data []byte) SimulateCall {
	return SimulateCall{
		From:  from,
		To:    to,
		Value: value,
		Data:  data,
	}
}

// Validate reports whether c can be sent: From is required and Value must fit uint256.
func (c *SimulateCall) Validate() error {
	if c == nil {
		return fmt.Errorf("%w: call is nil", ErrInvalidRequest)
	}

	if c.From == nil {
		return fmt.Errorf("%w: from is nil", ErrInvalidRequest)
	}

	if ops.BigIsNegative(c.Value) {
		return fmt.Errorf("%w: value is negative", ErrInvalidRequest)
	}

	if c.Value != nil && !ops.IsUint(c.Value, 256) {
		return fmt.Errorf("%w: value exceeds uint256", ErrInvalidRequest)
	}

	return nil
}

// SimulateResult is the outcome of one SimulateCall.
type SimulateResult struct {
	Success    bool
	GasUsed    uint64
	ReturnData []byte
	// Logs are decoded like receipt logs, so event extractors accept them directly.
	Logs []core.Log
	// Error is the call's revert as an *rpc.ResponseError, ready for the protocol MapRevertError functions; nil on success.
	Error error
}

// SimulateResults decodes an eth_simulateV1 response into one SimulateResult per call; SimulateElement sets how many calls to expect.
type SimulateResults struct {
	Calls []SimulateResult

	expected int
}

// UnmarshalJSON decodes the single simulated block, failing if its call count differs from the one SimulateElement recorded.
func (r *SimulateResults) UnmarshalJSON(data []byte) error {
	var blocks []jsontext.Value
	if err := json.Unmarshal(data, &blocks); err != nil {
		return fmt.Errorf("bind: simulate: %w", err)
	}
	if len(blocks) != 1 {
		return fmt.Errorf("bind: simulate: expected 1 block, got %d", len(blocks))
	}
	var block rpc.SimulatedBlock
	if err := block.UnmarshalJSON(blocks[0]); err != nil {
		return fmt.Errorf("bind: simulate: %w", err)
	}
	if r.expected > 0 && len(block.Calls) != r.expected {
		return fmt.Errorf("bind: simulate: %w: %d call results, not %d", rpc.ErrInvalidResponse, len(block.Calls), r.expected)
	}

	results := make([]SimulateResult, len(block.Calls))
	for i := range block.Calls {
		results[i] = SimulateResult{
			Success:    block.Calls[i].Status,
			GasUsed:    block.Calls[i].GasUsed,
			ReturnData: block.Calls[i].ReturnData,
			Logs:       block.Calls[i].Logs,
		}
		if block.Calls[i].Error != nil {
			results[i].Error = block.Calls[i].Error
		}
	}
	r.Calls = results
	return nil
}

// SimulateElement validates opts and calls and builds the eth_simulateV1 element decoding into result, for sending in an rpc batch.
func SimulateElement(id string, opts *SimulateOptions, calls []SimulateCall, result *SimulateResults) (rpc.Element, error) {
	if result == nil {
		return rpc.Element{}, fmt.Errorf("bind: simulate: %w: result is nil", ErrInvalidRequest)
	}

	if opts == nil {
		opts = NewSimulateOptions()
	}
	if err := opts.StateOverride.Validate(); err != nil {
		return rpc.Element{}, fmt.Errorf("bind: simulate: %w: %w", ErrInvalidOptions, err)
	}

	if len(calls) == 0 {
		return rpc.Element{}, fmt.Errorf("bind: simulate: %w: calls is empty", ErrInvalidRequest)
	}

	params := make([]rpc.CallArgs, len(calls))
	for i, call := range calls {
		if err := call.Validate(); err != nil {
			return rpc.Element{}, fmt.Errorf("bind: simulate: calls[%d]: %w", i, err)
		}

		var value string
		if call.Value != nil {
			v, err := encoding.Hex.EncodeBig(call.Value)
			if err != nil {
				return rpc.Element{}, fmt.Errorf("bind: simulate: calls[%d]: value: %w", i, err)
			}
			value = v
		}
		params[i] = *rpc.NewCallArgs(call.From.String(), value, encoding.Hex.EncodePrefixed(call.Data))
		if call.To != nil {
			params[i].WithTo(call.To.String())
		}
	}

	payload := &rpc.SimulateRequest{
		BlockStateCalls: []rpc.SimulateBlock{{StateOverrides: opts.StateOverride, Calls: params}},
		TraceTransfers:  opts.TraceTransfers,
		Validation:      opts.Validation,
	}

	block := opts.Block
	if block == "" {
		block = rpc.BlockTagLatest
	}

	result.Calls = nil
	result.expected = len(calls)
	return rpc.NewElement(id, rpc.MethodETHSimulateV1, []any{payload, block}, result), nil
}

// Simulate runs calls in order in one eth_simulateV1 block, returning one result per call; RPC errors are returned unwrapped.
func Simulate(ctx context.Context, c rpc.Client, opts *SimulateOptions, calls []SimulateCall) ([]SimulateResult, error) {
	var results SimulateResults
	e, err := SimulateElement("simulate", opts, calls, &results)
	if err != nil {
		return nil, err
	}

	if err = c.Call(ctx, e); err != nil {
		return nil, err
	}

	if len(results.Calls) != len(calls) {
		return nil, fmt.Errorf("bind: simulate: %w: %d call results, not %d", rpc.ErrInvalidResponse, len(results.Calls), len(calls))
	}
	return results.Calls, nil
}
