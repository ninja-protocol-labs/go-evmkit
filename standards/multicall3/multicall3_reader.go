package multicall3

import (
	"context"
	"errors"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IMulticall3Reader = (*Multicall3Reader)(nil)

// IMulticall3Reader is the read surface of IMulticall3.
type IMulticall3Reader interface {
	CallAggregate(ctx context.Context, opts *bind.CallOptions, req *AggregateRequest) (*AggregateResult, error)
	CallTryAggregate(ctx context.Context, opts *bind.CallOptions, req *TryAggregateRequest) ([]Result, error)
	CallBlockAndAggregate(ctx context.Context, opts *bind.CallOptions, req *BlockAndAggregateRequest) (*BlockResults, error)
	CallTryBlockAndAggregate(ctx context.Context, opts *bind.CallOptions, req *TryBlockAndAggregateRequest) (*BlockResults, error)
	CallAggregate3(ctx context.Context, opts *bind.CallOptions, req *Aggregate3Request) ([]Result, error)
	CallAggregate3Value(ctx context.Context, opts *bind.CallOptions, req *Aggregate3ValueRequest) ([]Result, error)
	GetBasefee(ctx context.Context, opts *bind.CallOptions, req *GetBasefeeRequest) (*big.Int, error)
	GetBlockHash(ctx context.Context, opts *bind.CallOptions, req *GetBlockHashRequest) (*types.Hash, error)
	GetBlockNumber(ctx context.Context, opts *bind.CallOptions, req *GetBlockNumberRequest) (*big.Int, error)
	GetChainID(ctx context.Context, opts *bind.CallOptions, req *GetChainIDRequest) (*big.Int, error)
	GetCurrentBlockCoinbase(ctx context.Context, opts *bind.CallOptions, req *GetCurrentBlockCoinbaseRequest) (*types.Address, error)
	GetCurrentBlockDifficulty(ctx context.Context, opts *bind.CallOptions, req *GetCurrentBlockDifficultyRequest) (*big.Int, error)
	GetCurrentBlockGasLimit(ctx context.Context, opts *bind.CallOptions, req *GetCurrentBlockGasLimitRequest) (*big.Int, error)
	GetCurrentBlockTimestamp(ctx context.Context, opts *bind.CallOptions, req *GetCurrentBlockTimestampRequest) (*big.Int, error)
	GetEthBalance(ctx context.Context, opts *bind.CallOptions, req *GetEthBalanceRequest) (*big.Int, error)
	GetLastBlockHash(ctx context.Context, opts *bind.CallOptions, req *GetLastBlockHashRequest) (*types.Hash, error)
}

// Multicall3Reader implements IMulticall3Reader over a Client.
type Multicall3Reader struct {
	c rpc.Client
}

// NewMulticall3Reader returns a Multicall3Reader calling contracts via c.
func NewMulticall3Reader(c rpc.Client) *Multicall3Reader {
	return &Multicall3Reader{
		c: c,
	}
}

// CallAggregate runs aggregate(calls) via eth_call, where any failing call reverts the whole call with ErrCallFailed.
func (r *Multicall3Reader) CallAggregate(ctx context.Context, opts *bind.CallOptions, req *AggregateRequest) (*AggregateResult, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("multicall3: callAggregate: %w", err)
	}

	calldata, err := EncodeAggregate(req.Calls)
	if err != nil {
		return nil, fmt.Errorf("multicall3: callAggregate: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("multicall3: callAggregate: %w", MapRevertError(err))
	}

	out, err := DecodeAggregate(data)
	if err != nil {
		return nil, fmt.Errorf("multicall3: callAggregate: %w", err)
	}

	if len(out.ReturnData) != len(req.Calls) {
		return nil, fmt.Errorf("multicall3: callAggregate: %w: %d results for %d calls", rpc.ErrInvalidResponse, len(out.ReturnData), len(req.Calls))
	}

	return out, nil
}

// CallTryAggregate runs tryAggregate(requireSuccess, calls) via eth_call, returning each call's result.
func (r *Multicall3Reader) CallTryAggregate(ctx context.Context, opts *bind.CallOptions, req *TryAggregateRequest) ([]Result, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("multicall3: callTryAggregate: %w", err)
	}

	calldata, err := EncodeTryAggregate(req.RequireSuccess, req.Calls)
	if err != nil {
		return nil, fmt.Errorf("multicall3: callTryAggregate: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("multicall3: callTryAggregate: %w", MapRevertError(err))
	}

	out, err := DecodeResults(data)
	if err != nil {
		return nil, fmt.Errorf("multicall3: callTryAggregate: %w", err)
	}

	if len(out) != len(req.Calls) {
		return nil, fmt.Errorf("multicall3: callTryAggregate: %w: %d results for %d calls", rpc.ErrInvalidResponse, len(out), len(req.Calls))
	}

	for i := range out {
		if req.RequireSuccess && !out[i].Success {
			return nil, fmt.Errorf("multicall3: callTryAggregate: %w: results[%d] failed though the call requires success", rpc.ErrInvalidResponse, i)
		}
	}

	return out, nil
}

// CallBlockAndAggregate runs blockAndAggregate(calls) via eth_call: tryBlockAndAggregate with requireSuccess true.
func (r *Multicall3Reader) CallBlockAndAggregate(ctx context.Context, opts *bind.CallOptions, req *BlockAndAggregateRequest) (*BlockResults, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("multicall3: callBlockAndAggregate: %w", err)
	}

	calldata, err := EncodeBlockAndAggregate(req.Calls)
	if err != nil {
		return nil, fmt.Errorf("multicall3: callBlockAndAggregate: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("multicall3: callBlockAndAggregate: %w", MapRevertError(err))
	}

	out, err := DecodeBlockAndAggregate(data)
	if err != nil {
		return nil, fmt.Errorf("multicall3: callBlockAndAggregate: %w", err)
	}

	if len(out.Results) != len(req.Calls) {
		return nil, fmt.Errorf("multicall3: callBlockAndAggregate: %w: %d results for %d calls", rpc.ErrInvalidResponse, len(out.Results), len(req.Calls))
	}

	for i := range out.Results {
		if !out.Results[i].Success {
			return nil, fmt.Errorf("multicall3: callBlockAndAggregate: %w: results[%d] failed though the call requires success", rpc.ErrInvalidResponse, i)
		}
	}

	return out, nil
}

// CallTryBlockAndAggregate runs tryBlockAndAggregate(requireSuccess, calls) via eth_call, returning the block and each call's result.
func (r *Multicall3Reader) CallTryBlockAndAggregate(ctx context.Context, opts *bind.CallOptions, req *TryBlockAndAggregateRequest) (*BlockResults, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("multicall3: callTryBlockAndAggregate: %w", err)
	}

	calldata, err := EncodeTryBlockAndAggregate(req.RequireSuccess, req.Calls)
	if err != nil {
		return nil, fmt.Errorf("multicall3: callTryBlockAndAggregate: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("multicall3: callTryBlockAndAggregate: %w", MapRevertError(err))
	}

	out, err := DecodeBlockAndAggregate(data)
	if err != nil {
		return nil, fmt.Errorf("multicall3: callTryBlockAndAggregate: %w", err)
	}

	if len(out.Results) != len(req.Calls) {
		return nil, fmt.Errorf("multicall3: callTryBlockAndAggregate: %w: %d results for %d calls", rpc.ErrInvalidResponse, len(out.Results), len(req.Calls))
	}

	for i := range out.Results {
		if req.RequireSuccess && !out.Results[i].Success {
			return nil, fmt.Errorf("multicall3: callTryBlockAndAggregate: %w: results[%d] failed though the call requires success", rpc.ErrInvalidResponse, i)
		}
	}

	return out, nil
}

// CallAggregate3 runs aggregate3(calls) via eth_call, where a failing call without AllowFailure reverts with ErrCallFailed.
func (r *Multicall3Reader) CallAggregate3(ctx context.Context, opts *bind.CallOptions, req *Aggregate3Request) ([]Result, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("multicall3: callAggregate3: %w", err)
	}

	calldata, err := EncodeAggregate3(req.Calls)
	if err != nil {
		return nil, fmt.Errorf("multicall3: callAggregate3: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("multicall3: callAggregate3: %w", MapRevertError(err))
	}

	out, err := DecodeResults(data)
	if err != nil {
		return nil, fmt.Errorf("multicall3: callAggregate3: %w", err)
	}

	if len(out) != len(req.Calls) {
		return nil, fmt.Errorf("multicall3: callAggregate3: %w: %d results for %d calls", rpc.ErrInvalidResponse, len(out), len(req.Calls))
	}

	for i := range out {
		if !req.Calls[i].AllowFailure && !out[i].Success {
			return nil, fmt.Errorf("multicall3: callAggregate3: %w: results[%d] failed though the call requires success", rpc.ErrInvalidResponse, i)
		}
	}

	return out, nil
}

// CallAggregate3Value runs aggregate3Value(calls) via eth_call with msg.value set to req.TotalValue(), so opts.Value must be nil.
func (r *Multicall3Reader) CallAggregate3Value(ctx context.Context, opts *bind.CallOptions, req *Aggregate3ValueRequest) ([]Result, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("multicall3: callAggregate3Value: %w", err)
	}

	if opts != nil && opts.Value != nil {
		return nil, fmt.Errorf("multicall3: callAggregate3Value: %w: value must be nil", bind.ErrInvalidOptions)
	}

	calldata, err := EncodeAggregate3Value(req.Calls)
	if err != nil {
		return nil, fmt.Errorf("multicall3: callAggregate3Value: %w", err)
	}

	callOpts := bind.NewCallOptions()
	if opts != nil {
		*callOpts = *opts
	}
	callOpts.Value = req.TotalValue()

	data, err := bind.Call(ctx, r.c, callOpts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("multicall3: callAggregate3Value: %w", MapRevertError(err))
	}

	out, err := DecodeResults(data)
	if err != nil {
		return nil, fmt.Errorf("multicall3: callAggregate3Value: %w", err)
	}

	if len(out) != len(req.Calls) {
		return nil, fmt.Errorf("multicall3: callAggregate3Value: %w: %d results for %d calls", rpc.ErrInvalidResponse, len(out), len(req.Calls))
	}

	for i := range out {
		if !req.Calls[i].AllowFailure && !out[i].Success {
			return nil, fmt.Errorf("multicall3: callAggregate3Value: %w: results[%d] failed though the call requires success", rpc.ErrInvalidResponse, i)
		}
	}

	return out, nil
}

// GetBasefee returns the block's base fee, mapping a revert to ErrBasefeeNotImplemented on chains without BASEFEE.
func (r *Multicall3Reader) GetBasefee(ctx context.Context, opts *bind.CallOptions, req *GetBasefeeRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("multicall3: getBasefee: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeGetBasefee())
	if err != nil {
		if _, ok := errors.AsType[*rpc.ResponseError](err); ok {
			return nil, fmt.Errorf("multicall3: getBasefee: %w: %w", ErrBasefeeNotImplemented, err)
		}
		return nil, fmt.Errorf("multicall3: getBasefee: %w", err)
	}

	out, err := DecodeGetBasefee(data)
	if err != nil {
		return nil, fmt.Errorf("multicall3: getBasefee: %w", err)
	}

	return out, nil
}

// GetBlockHash returns blockhash(req.BlockNumber), zero outside the last 256 blocks.
func (r *Multicall3Reader) GetBlockHash(ctx context.Context, opts *bind.CallOptions, req *GetBlockHashRequest) (*types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("multicall3: getBlockHash: %w", err)
	}

	calldata, err := EncodeGetBlockHash(req.BlockNumber)
	if err != nil {
		return nil, fmt.Errorf("multicall3: getBlockHash: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("multicall3: getBlockHash: %w", MapRevertError(err))
	}

	out, err := DecodeGetBlockHash(data)
	if err != nil {
		return nil, fmt.Errorf("multicall3: getBlockHash: %w", err)
	}

	return out, nil
}

// GetBlockNumber returns block.number.
func (r *Multicall3Reader) GetBlockNumber(ctx context.Context, opts *bind.CallOptions, req *GetBlockNumberRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("multicall3: getBlockNumber: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeGetBlockNumber())
	if err != nil {
		return nil, fmt.Errorf("multicall3: getBlockNumber: %w", MapRevertError(err))
	}

	out, err := DecodeGetBlockNumber(data)
	if err != nil {
		return nil, fmt.Errorf("multicall3: getBlockNumber: %w", err)
	}

	return out, nil
}

// GetChainID returns block.chainid.
func (r *Multicall3Reader) GetChainID(ctx context.Context, opts *bind.CallOptions, req *GetChainIDRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("multicall3: getChainId: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeGetChainID())
	if err != nil {
		return nil, fmt.Errorf("multicall3: getChainId: %w", MapRevertError(err))
	}

	out, err := DecodeGetChainID(data)
	if err != nil {
		return nil, fmt.Errorf("multicall3: getChainId: %w", err)
	}

	return out, nil
}

// GetCurrentBlockCoinbase returns block.coinbase.
func (r *Multicall3Reader) GetCurrentBlockCoinbase(ctx context.Context, opts *bind.CallOptions, req *GetCurrentBlockCoinbaseRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("multicall3: getCurrentBlockCoinbase: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeGetCurrentBlockCoinbase())
	if err != nil {
		return nil, fmt.Errorf("multicall3: getCurrentBlockCoinbase: %w", MapRevertError(err))
	}

	out, err := DecodeGetCurrentBlockCoinbase(data)
	if err != nil {
		return nil, fmt.Errorf("multicall3: getCurrentBlockCoinbase: %w", err)
	}

	return out, nil
}

// GetCurrentBlockDifficulty returns block.difficulty (prevrandao after the merge).
func (r *Multicall3Reader) GetCurrentBlockDifficulty(ctx context.Context, opts *bind.CallOptions, req *GetCurrentBlockDifficultyRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("multicall3: getCurrentBlockDifficulty: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeGetCurrentBlockDifficulty())
	if err != nil {
		return nil, fmt.Errorf("multicall3: getCurrentBlockDifficulty: %w", MapRevertError(err))
	}

	out, err := DecodeGetCurrentBlockDifficulty(data)
	if err != nil {
		return nil, fmt.Errorf("multicall3: getCurrentBlockDifficulty: %w", err)
	}

	return out, nil
}

// GetCurrentBlockGasLimit returns block.gaslimit.
func (r *Multicall3Reader) GetCurrentBlockGasLimit(ctx context.Context, opts *bind.CallOptions, req *GetCurrentBlockGasLimitRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("multicall3: getCurrentBlockGasLimit: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeGetCurrentBlockGasLimit())
	if err != nil {
		return nil, fmt.Errorf("multicall3: getCurrentBlockGasLimit: %w", MapRevertError(err))
	}

	out, err := DecodeGetCurrentBlockGasLimit(data)
	if err != nil {
		return nil, fmt.Errorf("multicall3: getCurrentBlockGasLimit: %w", err)
	}

	return out, nil
}

// GetCurrentBlockTimestamp returns block.timestamp.
func (r *Multicall3Reader) GetCurrentBlockTimestamp(ctx context.Context, opts *bind.CallOptions, req *GetCurrentBlockTimestampRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("multicall3: getCurrentBlockTimestamp: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeGetCurrentBlockTimestamp())
	if err != nil {
		return nil, fmt.Errorf("multicall3: getCurrentBlockTimestamp: %w", MapRevertError(err))
	}

	out, err := DecodeGetCurrentBlockTimestamp(data)
	if err != nil {
		return nil, fmt.Errorf("multicall3: getCurrentBlockTimestamp: %w", err)
	}

	return out, nil
}

// GetEthBalance returns req.Addr's native balance.
func (r *Multicall3Reader) GetEthBalance(ctx context.Context, opts *bind.CallOptions, req *GetEthBalanceRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("multicall3: getEthBalance: %w", err)
	}

	calldata, err := EncodeGetEthBalance(req.Addr)
	if err != nil {
		return nil, fmt.Errorf("multicall3: getEthBalance: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("multicall3: getEthBalance: %w", MapRevertError(err))
	}

	out, err := DecodeGetEthBalance(data)
	if err != nil {
		return nil, fmt.Errorf("multicall3: getEthBalance: %w", err)
	}

	return out, nil
}

// GetLastBlockHash returns blockhash(block.number - 1).
func (r *Multicall3Reader) GetLastBlockHash(ctx context.Context, opts *bind.CallOptions, req *GetLastBlockHashRequest) (*types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("multicall3: getLastBlockHash: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeGetLastBlockHash())
	if err != nil {
		return nil, fmt.Errorf("multicall3: getLastBlockHash: %w", MapRevertError(err))
	}

	out, err := DecodeGetLastBlockHash(data)
	if err != nil {
		return nil, fmt.Errorf("multicall3: getLastBlockHash: %w", err)
	}

	return out, nil
}
