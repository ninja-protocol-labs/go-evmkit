package v4

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IPoolManagerWriter = (*PoolManagerWriter)(nil)

// IPoolManagerWriter is the write surface of IPoolManager.
type IPoolManagerWriter interface {
	Initialize(ctx context.Context, opts *bind.TransactOptions, req *InitializeRequest) (core.Transaction, error)
	ModifyLiquidity(ctx context.Context, opts *bind.TransactOptions, req *ModifyLiquidityRequest) (core.Transaction, error)
	Swap(ctx context.Context, opts *bind.TransactOptions, req *SwapRequest) (core.Transaction, error)
	Donate(ctx context.Context, opts *bind.TransactOptions, req *DonateRequest) (core.Transaction, error)
	Unlock(ctx context.Context, opts *bind.TransactOptions, req *UnlockRequest) (core.Transaction, error)
	Sync(ctx context.Context, opts *bind.TransactOptions, req *SyncRequest) (core.Transaction, error)
	Take(ctx context.Context, opts *bind.TransactOptions, req *TakeRequest) (core.Transaction, error)
	Settle(ctx context.Context, opts *bind.TransactOptions, req *SettleRequest) (core.Transaction, error)
	SettleFor(ctx context.Context, opts *bind.TransactOptions, req *SettleForRequest) (core.Transaction, error)
	Clear(ctx context.Context, opts *bind.TransactOptions, req *ClearRequest) (core.Transaction, error)
	Mint(ctx context.Context, opts *bind.TransactOptions, req *MintRequest) (core.Transaction, error)
	Burn(ctx context.Context, opts *bind.TransactOptions, req *BurnRequest) (core.Transaction, error)
	UpdateDynamicLPFee(ctx context.Context, opts *bind.TransactOptions, req *UpdateDynamicLPFeeRequest) (core.Transaction, error)
}

// PoolManagerWriter implements IPoolManagerWriter over a Client.
type PoolManagerWriter struct {
	c rpc.Client
}

// NewPoolManagerWriter returns a PoolManagerWriter calling contracts via c.
func NewPoolManagerWriter(c rpc.Client) *PoolManagerWriter {
	return &PoolManagerWriter{
		c: c,
	}
}

// Initialize sends initialize(key, sqrtPriceX96) on req.Contract, signed by opts.Signer, and the new pool comes back via ExtractInitialize.
func (w *PoolManagerWriter) Initialize(ctx context.Context, opts *bind.TransactOptions, req *InitializeRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv4: initialize: %w", err)
	}

	calldata, err := EncodeInitialize(req.Key, req.SqrtPriceX96)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: initialize: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("uniswapv4: initialize: %w", mapPoolManagerRevertError(err))
	}

	return signed, nil
}

// ModifyLiquidity sends modifyLiquidity(key, params, hookData) on req.Contract, signed by opts.Signer, and reverts with ErrManagerLocked from an EOA.
func (w *PoolManagerWriter) ModifyLiquidity(ctx context.Context, opts *bind.TransactOptions, req *ModifyLiquidityRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv4: modifyLiquidity: %w", err)
	}

	calldata, err := EncodeModifyLiquidity(req.Key, req.Params, req.HookData)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: modifyLiquidity: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("uniswapv4: modifyLiquidity: %w", mapPoolManagerRevertError(err))
	}

	return signed, nil
}

// Swap sends swap(key, params, hookData) on req.Contract, signed by opts.Signer, and reverts with ErrManagerLocked from an EOA.
func (w *PoolManagerWriter) Swap(ctx context.Context, opts *bind.TransactOptions, req *SwapRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv4: swap: %w", err)
	}

	calldata, err := EncodeSwap(req.Key, req.Params, req.HookData)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: swap: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("uniswapv4: swap: %w", mapPoolManagerRevertError(err))
	}

	return signed, nil
}

// Donate sends donate(key, amount0, amount1, hookData) on req.Contract, signed by opts.Signer, and reverts with ErrManagerLocked from an EOA.
func (w *PoolManagerWriter) Donate(ctx context.Context, opts *bind.TransactOptions, req *DonateRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv4: donate: %w", err)
	}

	calldata, err := EncodeDonate(req.Key, req.Amount0, req.Amount1, req.HookData)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: donate: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("uniswapv4: donate: %w", mapPoolManagerRevertError(err))
	}

	return signed, nil
}

// Unlock sends unlock(data) on req.Contract, signed by opts.Signer, and reverts from an EOA because PoolManager calls back into the sender.
func (w *PoolManagerWriter) Unlock(ctx context.Context, opts *bind.TransactOptions, req *UnlockRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv4: unlock: %w", err)
	}

	calldata, err := EncodeUnlock(req.Data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: unlock: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("uniswapv4: unlock: %w", mapPoolManagerRevertError(err))
	}

	return signed, nil
}

// Sync sends sync(currency) on req.Contract, signed by opts.Signer, checkpointing its reserves of req.Currency before a settle.
func (w *PoolManagerWriter) Sync(ctx context.Context, opts *bind.TransactOptions, req *SyncRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv4: sync: %w", err)
	}

	calldata, err := EncodeSync(req.Currency)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: sync: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("uniswapv4: sync: %w", mapPoolManagerRevertError(err))
	}

	return signed, nil
}

// Take sends take(currency, to, amount) on req.Contract, signed by opts.Signer, and reverts with ErrManagerLocked from an EOA.
func (w *PoolManagerWriter) Take(ctx context.Context, opts *bind.TransactOptions, req *TakeRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv4: take: %w", err)
	}

	calldata, err := EncodeTake(req.Currency, req.To, req.Amount)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: take: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("uniswapv4: take: %w", mapPoolManagerRevertError(err))
	}

	return signed, nil
}

// Settle sends settle() on req.Contract, signed by opts.Signer with req.NativeAmount (nil sends none) as msg.value, and opts.Value must be nil.
func (w *PoolManagerWriter) Settle(ctx context.Context, opts *bind.TransactOptions, req *SettleRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv4: settle: %w", err)
	}

	if opts != nil && opts.Value != nil {
		return nil, fmt.Errorf("uniswapv4: settle: %w: value must be nil", bind.ErrInvalidOptions)
	}

	calldata, err := EncodeSettle()
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: settle: %w", err)
	}

	var txOpts *bind.TransactOptions
	if opts != nil {
		o := *opts
		o.Value = req.NativeAmount
		txOpts = &o
	}

	signed, err := bind.Transact(ctx, w.c, txOpts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("uniswapv4: settle: %w", mapPoolManagerRevertError(err))
	}

	return signed, nil
}

// SettleFor sends settleFor(recipient) on req.Contract, signed by opts.Signer with req.NativeAmount (nil sends none) as msg.value, and opts.Value must be nil.
func (w *PoolManagerWriter) SettleFor(ctx context.Context, opts *bind.TransactOptions, req *SettleForRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv4: settleFor: %w", err)
	}

	if opts != nil && opts.Value != nil {
		return nil, fmt.Errorf("uniswapv4: settleFor: %w: value must be nil", bind.ErrInvalidOptions)
	}

	calldata, err := EncodeSettleFor(req.Recipient)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: settleFor: %w", err)
	}

	var txOpts *bind.TransactOptions
	if opts != nil {
		o := *opts
		o.Value = req.NativeAmount
		txOpts = &o
	}

	signed, err := bind.Transact(ctx, w.c, txOpts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("uniswapv4: settleFor: %w", mapPoolManagerRevertError(err))
	}

	return signed, nil
}

// Clear sends clear(currency, amount) on req.Contract, signed by opts.Signer, and reverts with ErrManagerLocked from an EOA.
func (w *PoolManagerWriter) Clear(ctx context.Context, opts *bind.TransactOptions, req *ClearRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv4: clear: %w", err)
	}

	calldata, err := EncodeClear(req.Currency, req.Amount)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: clear: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("uniswapv4: clear: %w", mapPoolManagerRevertError(err))
	}

	return signed, nil
}

// Mint sends the ERC6909 claim-token mint(to, id, amount) on req.Contract, signed by opts.Signer, and reverts with ErrManagerLocked from an EOA.
func (w *PoolManagerWriter) Mint(ctx context.Context, opts *bind.TransactOptions, req *MintRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv4: mint: %w", err)
	}

	calldata, err := EncodeMint(req.To, req.ID, req.Amount)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: mint: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("uniswapv4: mint: %w", mapPoolManagerRevertError(err))
	}

	return signed, nil
}

// Burn sends the ERC6909 claim-token burn(from, id, amount) on req.Contract, signed by opts.Signer, and reverts with ErrManagerLocked from an EOA.
func (w *PoolManagerWriter) Burn(ctx context.Context, opts *bind.TransactOptions, req *BurnRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv4: burn: %w", err)
	}

	calldata, err := EncodeBurn(req.From, req.ID, req.Amount)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: burn: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("uniswapv4: burn: %w", mapPoolManagerRevertError(err))
	}

	return signed, nil
}

// UpdateDynamicLPFee sends updateDynamicLPFee(key, newDynamicLPFee) on req.Contract, signed by opts.Signer, which must be key.Hooks or it reverts with ErrUnauthorizedDynamicLPFeeUpdate.
func (w *PoolManagerWriter) UpdateDynamicLPFee(ctx context.Context, opts *bind.TransactOptions, req *UpdateDynamicLPFeeRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv4: updateDynamicLPFee: %w", err)
	}

	calldata, err := EncodeUpdateDynamicLPFee(req.Key, req.NewDynamicLPFee)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: updateDynamicLPFee: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("uniswapv4: updateDynamicLPFee: %w", mapPoolManagerRevertError(err))
	}

	return signed, nil
}
