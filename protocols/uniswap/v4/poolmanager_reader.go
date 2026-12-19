package v4

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IPoolManagerReader = (*PoolManagerReader)(nil)

// IPoolManagerReader is the read surface of IPoolManager.
type IPoolManagerReader interface {
	CallInitialize(ctx context.Context, opts *bind.CallOptions, req *InitializeRequest) (*big.Int, error)
	CallModifyLiquidity(ctx context.Context, opts *bind.CallOptions, req *ModifyLiquidityRequest) (*BalanceDelta, *BalanceDelta, error)
	CallSwap(ctx context.Context, opts *bind.CallOptions, req *SwapRequest) (*BalanceDelta, error)
	CallDonate(ctx context.Context, opts *bind.CallOptions, req *DonateRequest) (*BalanceDelta, error)
	CallUnlock(ctx context.Context, opts *bind.CallOptions, req *UnlockRequest) ([]byte, error)
	CallSettle(ctx context.Context, opts *bind.CallOptions, req *SettleRequest) (*big.Int, error)
	CallSettleFor(ctx context.Context, opts *bind.CallOptions, req *SettleForRequest) (*big.Int, error)
}

// PoolManagerReader implements IPoolManagerReader over a Client.
type PoolManagerReader struct {
	c rpc.Client
}

// NewPoolManagerReader returns a PoolManagerReader calling contracts via c.
func NewPoolManagerReader(c rpc.Client) *PoolManagerReader {
	return &PoolManagerReader{
		c: c,
	}
}

// CallInitialize runs initialize(key, sqrtPriceX96) via eth_call as opts.From, returning the pool's initial tick or the revert.
func (r *PoolManagerReader) CallInitialize(ctx context.Context, opts *bind.CallOptions, req *InitializeRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv4: callInitialize: %w", err)
	}

	calldata, err := EncodeInitialize(req.Key, req.SqrtPriceX96)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: callInitialize: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: callInitialize: %w", mapPoolManagerRevertError(err))
	}

	out, err := DecodeInitialize(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: callInitialize: %w", err)
	}

	return out, nil
}

// CallModifyLiquidity runs modifyLiquidity via eth_call as opts.From, returning (callerDelta, feesAccrued) or the revert.
func (r *PoolManagerReader) CallModifyLiquidity(ctx context.Context, opts *bind.CallOptions, req *ModifyLiquidityRequest) (*BalanceDelta, *BalanceDelta, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("uniswapv4: callModifyLiquidity: %w", err)
	}

	calldata, err := EncodeModifyLiquidity(req.Key, req.Params, req.HookData)
	if err != nil {
		return nil, nil, fmt.Errorf("uniswapv4: callModifyLiquidity: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, nil, fmt.Errorf("uniswapv4: callModifyLiquidity: %w", mapPoolManagerRevertError(err))
	}

	callerDelta, feesAccrued, err := DecodeModifyLiquidity(data)
	if err != nil {
		return nil, nil, fmt.Errorf("uniswapv4: callModifyLiquidity: %w", err)
	}

	return callerDelta, feesAccrued, nil
}

// CallSwap runs swap via eth_call as opts.From, returning the swap's BalanceDelta or the revert.
func (r *PoolManagerReader) CallSwap(ctx context.Context, opts *bind.CallOptions, req *SwapRequest) (*BalanceDelta, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv4: callSwap: %w", err)
	}

	calldata, err := EncodeSwap(req.Key, req.Params, req.HookData)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: callSwap: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: callSwap: %w", mapPoolManagerRevertError(err))
	}

	out, err := DecodeSwap(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: callSwap: %w", err)
	}

	return out, nil
}

// CallDonate runs donate via eth_call as opts.From, returning the donation's BalanceDelta or the revert.
func (r *PoolManagerReader) CallDonate(ctx context.Context, opts *bind.CallOptions, req *DonateRequest) (*BalanceDelta, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv4: callDonate: %w", err)
	}

	calldata, err := EncodeDonate(req.Key, req.Amount0, req.Amount1, req.HookData)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: callDonate: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: callDonate: %w", mapPoolManagerRevertError(err))
	}

	out, err := DecodeDonate(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: callDonate: %w", err)
	}

	return out, nil
}

// CallUnlock runs unlock(data) via eth_call as opts.From, returning what opts.From's unlockCallback returned or the revert.
func (r *PoolManagerReader) CallUnlock(ctx context.Context, opts *bind.CallOptions, req *UnlockRequest) ([]byte, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv4: callUnlock: %w", err)
	}

	calldata, err := EncodeUnlock(req.Data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: callUnlock: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: callUnlock: %w", mapPoolManagerRevertError(err))
	}

	out, err := DecodeUnlock(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: callUnlock: %w", err)
	}

	return out, nil
}

// CallSettle runs settle() via eth_call as opts.From with req.NativeAmount as msg.value (opts.Value must be nil), returning the amount paid or the revert.
func (r *PoolManagerReader) CallSettle(ctx context.Context, opts *bind.CallOptions, req *SettleRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv4: callSettle: %w", err)
	}

	if opts != nil && opts.Value != nil {
		return nil, fmt.Errorf("uniswapv4: callSettle: %w: value must be nil", bind.ErrInvalidOptions)
	}

	calldata, err := EncodeSettle()
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: callSettle: %w", err)
	}

	callOpts := bind.NewCallOptions()
	if opts != nil {
		*callOpts = *opts
	}
	callOpts.Value = req.NativeAmount

	data, err := bind.Call(ctx, r.c, callOpts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: callSettle: %w", mapPoolManagerRevertError(err))
	}

	out, err := DecodeSettle(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: callSettle: %w", err)
	}

	return out, nil
}

// CallSettleFor runs settleFor(recipient) via eth_call as opts.From with req.NativeAmount as msg.value (opts.Value must be nil), returning the amount paid or the revert.
func (r *PoolManagerReader) CallSettleFor(ctx context.Context, opts *bind.CallOptions, req *SettleForRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv4: callSettleFor: %w", err)
	}

	if opts != nil && opts.Value != nil {
		return nil, fmt.Errorf("uniswapv4: callSettleFor: %w: value must be nil", bind.ErrInvalidOptions)
	}

	calldata, err := EncodeSettleFor(req.Recipient)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: callSettleFor: %w", err)
	}

	callOpts := bind.NewCallOptions()
	if opts != nil {
		*callOpts = *opts
	}
	callOpts.Value = req.NativeAmount

	data, err := bind.Call(ctx, r.c, callOpts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: callSettleFor: %w", mapPoolManagerRevertError(err))
	}

	out, err := DecodeSettleFor(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: callSettleFor: %w", err)
	}

	return out, nil
}
