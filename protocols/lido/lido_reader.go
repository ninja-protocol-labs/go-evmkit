package lido

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip712"
)

var _ ILidoReader = (*LidoReader)(nil)

// ILidoReader is the read surface of ILido.
type ILidoReader interface {
	SharesOf(ctx context.Context, opts *bind.CallOptions, req *SharesOfRequest) (*big.Int, error)
	GetSharesByPooledEth(ctx context.Context, opts *bind.CallOptions, req *PooledEthRequest) (*big.Int, error)
	GetPooledEthByShares(ctx context.Context, opts *bind.CallOptions, req *SharesRequest) (*big.Int, error)
	GetPooledEthBySharesRoundUp(ctx context.Context, opts *bind.CallOptions, req *SharesRequest) (*big.Int, error)
	GetTotalPooledEther(ctx context.Context, opts *bind.CallOptions, req *LidoRequest) (*big.Int, error)
	GetTotalShares(ctx context.Context, opts *bind.CallOptions, req *LidoRequest) (*big.Int, error)
	GetBufferedEther(ctx context.Context, opts *bind.CallOptions, req *LidoRequest) (*big.Int, error)
	GetCurrentStakeLimit(ctx context.Context, opts *bind.CallOptions, req *LidoRequest) (*big.Int, error)
	GetStakeLimitFullInfo(ctx context.Context, opts *bind.CallOptions, req *LidoRequest) (*StakeLimitInfo, error)
	IsStakingPaused(ctx context.Context, opts *bind.CallOptions, req *LidoRequest) (bool, error)
	GetContractVersion(ctx context.Context, opts *bind.CallOptions, req *LidoRequest) (*big.Int, error)
	GetLidoLocator(ctx context.Context, opts *bind.CallOptions, req *LidoRequest) (*types.Address, error)
	EIP712Domain(ctx context.Context, opts *bind.CallOptions, req *LidoRequest) (*eip712.Domain, error)
	CallSubmit(ctx context.Context, opts *bind.CallOptions, req *SubmitRequest) (*big.Int, error)
	CallTransferShares(ctx context.Context, opts *bind.CallOptions, req *TransferSharesRequest) (*big.Int, error)
	CallTransferSharesFrom(ctx context.Context, opts *bind.CallOptions, req *TransferSharesFromRequest) (*big.Int, error)
}

// LidoReader implements ILidoReader over a Client.
type LidoReader struct {
	c rpc.Client
}

// NewLidoReader returns a LidoReader calling contracts via c.
func NewLidoReader(c rpc.Client) *LidoReader {
	return &LidoReader{
		c: c,
	}
}

// SharesOf returns req.Account's shares, which stay fixed across rebases while BalanceOf changes.
func (r *LidoReader) SharesOf(ctx context.Context, opts *bind.CallOptions, req *SharesOfRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("lido: sharesOf: %w", err)
	}

	calldata, err := EncodeSharesOf(req.Account)
	if err != nil {
		return nil, fmt.Errorf("lido: sharesOf: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("lido: sharesOf: %w", MapRevertError(err))
	}

	out, err := DecodeSharesOf(data)
	if err != nil {
		return nil, fmt.Errorf("lido: sharesOf: %w", err)
	}

	return out, nil
}

// GetSharesByPooledEth returns the shares req.EthAmount buys at the current share rate, rounded down.
func (r *LidoReader) GetSharesByPooledEth(ctx context.Context, opts *bind.CallOptions, req *PooledEthRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("lido: getSharesByPooledEth: %w", err)
	}

	calldata, err := EncodeGetSharesByPooledEth(req.EthAmount)
	if err != nil {
		return nil, fmt.Errorf("lido: getSharesByPooledEth: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("lido: getSharesByPooledEth: %w", MapRevertError(err))
	}

	out, err := DecodeGetSharesByPooledEth(data)
	if err != nil {
		return nil, fmt.Errorf("lido: getSharesByPooledEth: %w", err)
	}

	return out, nil
}

// GetPooledEthByShares returns the ETH req.SharesAmount is worth at the current share rate, rounded down.
func (r *LidoReader) GetPooledEthByShares(ctx context.Context, opts *bind.CallOptions, req *SharesRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("lido: getPooledEthByShares: %w", err)
	}

	calldata, err := EncodeGetPooledEthByShares(req.SharesAmount)
	if err != nil {
		return nil, fmt.Errorf("lido: getPooledEthByShares: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("lido: getPooledEthByShares: %w", MapRevertError(err))
	}

	out, err := DecodeGetPooledEthByShares(data)
	if err != nil {
		return nil, fmt.Errorf("lido: getPooledEthByShares: %w", err)
	}

	return out, nil
}

// GetPooledEthBySharesRoundUp returns the ETH req.SharesAmount is worth at the current share rate, rounded up.
func (r *LidoReader) GetPooledEthBySharesRoundUp(ctx context.Context, opts *bind.CallOptions, req *SharesRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("lido: getPooledEthBySharesRoundUp: %w", err)
	}

	calldata, err := EncodeGetPooledEthBySharesRoundUp(req.SharesAmount)
	if err != nil {
		return nil, fmt.Errorf("lido: getPooledEthBySharesRoundUp: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("lido: getPooledEthBySharesRoundUp: %w", MapRevertError(err))
	}

	out, err := DecodeGetPooledEthBySharesRoundUp(data)
	if err != nil {
		return nil, fmt.Errorf("lido: getPooledEthBySharesRoundUp: %w", err)
	}

	return out, nil
}

// GetTotalPooledEther returns the ETH the protocol controls, equal to the stETH total supply.
func (r *LidoReader) GetTotalPooledEther(ctx context.Context, opts *bind.CallOptions, req *LidoRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("lido: getTotalPooledEther: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeGetTotalPooledEther())
	if err != nil {
		return nil, fmt.Errorf("lido: getTotalPooledEther: %w", MapRevertError(err))
	}

	out, err := DecodeGetTotalPooledEther(data)
	if err != nil {
		return nil, fmt.Errorf("lido: getTotalPooledEther: %w", err)
	}

	return out, nil
}

// GetTotalShares returns the shares in existence.
func (r *LidoReader) GetTotalShares(ctx context.Context, opts *bind.CallOptions, req *LidoRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("lido: getTotalShares: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeGetTotalShares())
	if err != nil {
		return nil, fmt.Errorf("lido: getTotalShares: %w", MapRevertError(err))
	}

	out, err := DecodeGetTotalShares(data)
	if err != nil {
		return nil, fmt.Errorf("lido: getTotalShares: %w", err)
	}

	return out, nil
}

// GetBufferedEther returns the ETH held by the contract and not yet deposited to validators.
func (r *LidoReader) GetBufferedEther(ctx context.Context, opts *bind.CallOptions, req *LidoRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("lido: getBufferedEther: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeGetBufferedEther())
	if err != nil {
		return nil, fmt.Errorf("lido: getBufferedEther: %w", MapRevertError(err))
	}

	out, err := DecodeGetBufferedEther(data)
	if err != nil {
		return nil, fmt.Errorf("lido: getBufferedEther: %w", err)
	}

	return out, nil
}

// GetCurrentStakeLimit returns the most ETH Submit accepts in the current block: 2^256 - 1 when unlimited, 0 when paused or exhausted.
func (r *LidoReader) GetCurrentStakeLimit(ctx context.Context, opts *bind.CallOptions, req *LidoRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("lido: getCurrentStakeLimit: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeGetCurrentStakeLimit())
	if err != nil {
		return nil, fmt.Errorf("lido: getCurrentStakeLimit: %w", MapRevertError(err))
	}

	out, err := DecodeGetCurrentStakeLimit(data)
	if err != nil {
		return nil, fmt.Errorf("lido: getCurrentStakeLimit: %w", err)
	}

	return out, nil
}

// GetStakeLimitFullInfo returns the staking pause state and the stake limit parameters.
func (r *LidoReader) GetStakeLimitFullInfo(ctx context.Context, opts *bind.CallOptions, req *LidoRequest) (*StakeLimitInfo, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("lido: getStakeLimitFullInfo: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeGetStakeLimitFullInfo())
	if err != nil {
		return nil, fmt.Errorf("lido: getStakeLimitFullInfo: %w", MapRevertError(err))
	}

	out, err := DecodeGetStakeLimitFullInfo(data)
	if err != nil {
		return nil, fmt.Errorf("lido: getStakeLimitFullInfo: %w", err)
	}

	return out, nil
}

// IsStakingPaused reports whether Submit reverts with ErrStakingPaused.
func (r *LidoReader) IsStakingPaused(ctx context.Context, opts *bind.CallOptions, req *LidoRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("lido: isStakingPaused: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeIsStakingPaused())
	if err != nil {
		return false, fmt.Errorf("lido: isStakingPaused: %w", MapRevertError(err))
	}

	out, err := DecodeIsStakingPaused(data)
	if err != nil {
		return false, fmt.Errorf("lido: isStakingPaused: %w", err)
	}

	return out, nil
}

// GetContractVersion returns the Lido implementation version, 4 for v4.1.0.
func (r *LidoReader) GetContractVersion(ctx context.Context, opts *bind.CallOptions, req *LidoRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("lido: getContractVersion: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeGetContractVersion())
	if err != nil {
		return nil, fmt.Errorf("lido: getContractVersion: %w", MapRevertError(err))
	}

	out, err := DecodeGetContractVersion(data)
	if err != nil {
		return nil, fmt.Errorf("lido: getContractVersion: %w", err)
	}

	return out, nil
}

// GetLidoLocator returns the LidoLocator that lists the protocol contracts.
func (r *LidoReader) GetLidoLocator(ctx context.Context, opts *bind.CallOptions, req *LidoRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("lido: getLidoLocator: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeGetLidoLocator())
	if err != nil {
		return nil, fmt.Errorf("lido: getLidoLocator: %w", MapRevertError(err))
	}

	out, err := DecodeGetLidoLocator(data)
	if err != nil {
		return nil, fmt.Errorf("lido: getLidoLocator: %w", err)
	}

	return out, nil
}

// EIP712Domain returns stETH's permit domain, signed by a separate EIP712StETH helper for the stETH address.
func (r *LidoReader) EIP712Domain(ctx context.Context, opts *bind.CallOptions, req *LidoRequest) (*eip712.Domain, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("lido: eip712Domain: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeEIP712Domain())
	if err != nil {
		return nil, fmt.Errorf("lido: eip712Domain: %w", MapRevertError(err))
	}

	out, err := DecodeEIP712Domain(data)
	if err != nil {
		return nil, fmt.Errorf("lido: eip712Domain: %w", err)
	}

	return out, nil
}

// CallSubmit simulates Submit with msg.value set to req.Amount and returns the shares it would mint, so opts.Value must be nil.
func (r *LidoReader) CallSubmit(ctx context.Context, opts *bind.CallOptions, req *SubmitRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("lido: submit: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return nil, fmt.Errorf("lido: submit: %w: opts.From is unset, and stETH would mint to the zero address", bind.ErrInvalidRequest)
	}

	if opts.Value != nil {
		return nil, fmt.Errorf("lido: submit: %w: value must be nil, the request amount is sent", bind.ErrInvalidOptions)
	}

	calldata, err := EncodeSubmit(req.Referral)
	if err != nil {
		return nil, fmt.Errorf("lido: submit: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts.Clone().WithValue(req.Amount), req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("lido: submit: %w", MapRevertError(err))
	}

	out, err := DecodeSubmit(data)
	if err != nil {
		return nil, fmt.Errorf("lido: submit: %w", err)
	}

	return out, nil
}

// CallTransferShares simulates TransferShares and returns the stETH amount it would move.
func (r *LidoReader) CallTransferShares(ctx context.Context, opts *bind.CallOptions, req *TransferSharesRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("lido: transferShares: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return nil, fmt.Errorf("lido: transferShares: %w: opts.From is unset, and stETH would move the zero address's shares", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("lido: transferShares: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeTransferShares(req.Recipient, req.SharesAmount)
	if err != nil {
		return nil, fmt.Errorf("lido: transferShares: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("lido: transferShares: %w", MapRevertError(err))
	}

	out, err := DecodeTransferShares(data)
	if err != nil {
		return nil, fmt.Errorf("lido: transferShares: %w", err)
	}

	return out, nil
}

// CallTransferSharesFrom simulates TransferSharesFrom and returns the stETH amount it would move.
func (r *LidoReader) CallTransferSharesFrom(ctx context.Context, opts *bind.CallOptions, req *TransferSharesFromRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("lido: transferSharesFrom: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return nil, fmt.Errorf("lido: transferSharesFrom: %w: opts.From is unset, and stETH would spend the zero address's allowance", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("lido: transferSharesFrom: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeTransferSharesFrom(req.Sender, req.Recipient, req.SharesAmount)
	if err != nil {
		return nil, fmt.Errorf("lido: transferSharesFrom: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("lido: transferSharesFrom: %w", MapRevertError(err))
	}

	out, err := DecodeTransferSharesFrom(data)
	if err != nil {
		return nil, fmt.Errorf("lido: transferSharesFrom: %w", err)
	}

	return out, nil
}
