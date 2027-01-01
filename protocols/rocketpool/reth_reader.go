package rocketpool

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IRETHReader = (*RETHReader)(nil)

// IRETHReader is the rETH-specific read surface of IRETH.
type IRETHReader interface {
	GetEthValue(ctx context.Context, opts *bind.CallOptions, req *RethAmountRequest) (*big.Int, error)
	GetRethValue(ctx context.Context, opts *bind.CallOptions, req *EthAmountRequest) (*big.Int, error)
	GetExchangeRate(ctx context.Context, opts *bind.CallOptions, req *RocketPoolRequest) (*big.Int, error)
	GetTotalCollateral(ctx context.Context, opts *bind.CallOptions, req *RocketPoolRequest) (*big.Int, error)
	GetCollateralRate(ctx context.Context, opts *bind.CallOptions, req *RocketPoolRequest) (*big.Int, error)
	CallBurn(ctx context.Context, opts *bind.CallOptions, req *BurnRequest) error
}

// RETHReader implements IRETHReader over a Client.
type RETHReader struct {
	c rpc.Client
}

// NewRETHReader returns a RETHReader calling contracts via c.
func NewRETHReader(c rpc.Client) *RETHReader {
	return &RETHReader{
		c: c,
	}
}

// GetEthValue returns the ETH req.RethAmount is worth at the oracle-reported rate, which can differ from DEX prices.
func (r *RETHReader) GetEthValue(ctx context.Context, opts *bind.CallOptions, req *RethAmountRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("rocketpool: getEthValue: %w", err)
	}

	calldata, err := EncodeGetEthValue(req.RethAmount)
	if err != nil {
		return nil, fmt.Errorf("rocketpool: getEthValue: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("rocketpool: getEthValue: %w", MapRevertError(err))
	}

	out, err := DecodeGetEthValue(data)
	if err != nil {
		return nil, fmt.Errorf("rocketpool: getEthValue: %w", err)
	}

	return out, nil
}

// GetRethValue returns the rETH req.EthAmount mints at the oracle-reported rate, so pass the amount net of the deposit fee to preview Deposit.
func (r *RETHReader) GetRethValue(ctx context.Context, opts *bind.CallOptions, req *EthAmountRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("rocketpool: getRethValue: %w", err)
	}

	calldata, err := EncodeGetRethValue(req.EthAmount)
	if err != nil {
		return nil, fmt.Errorf("rocketpool: getRethValue: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("rocketpool: getRethValue: %w", MapRevertError(err))
	}

	out, err := DecodeGetRethValue(data)
	if err != nil {
		return nil, fmt.Errorf("rocketpool: getRethValue: %w", err)
	}

	return out, nil
}

// GetExchangeRate returns the wei backing 1e18 rETH, updated by the oracle DAO's balance reports.
func (r *RETHReader) GetExchangeRate(ctx context.Context, opts *bind.CallOptions, req *RocketPoolRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("rocketpool: getExchangeRate: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeGetExchangeRate())
	if err != nil {
		return nil, fmt.Errorf("rocketpool: getExchangeRate: %w", MapRevertError(err))
	}

	out, err := DecodeGetExchangeRate(data)
	if err != nil {
		return nil, fmt.Errorf("rocketpool: getExchangeRate: %w", err)
	}

	return out, nil
}

// GetTotalCollateral returns the ETH Burn can pay out now: the rETH contract balance plus the deposit pool's excess balance.
func (r *RETHReader) GetTotalCollateral(ctx context.Context, opts *bind.CallOptions, req *RocketPoolRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("rocketpool: getTotalCollateral: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeGetTotalCollateral())
	if err != nil {
		return nil, fmt.Errorf("rocketpool: getTotalCollateral: %w", MapRevertError(err))
	}

	out, err := DecodeGetTotalCollateral(data)
	if err != nil {
		return nil, fmt.Errorf("rocketpool: getTotalCollateral: %w", err)
	}

	return out, nil
}

// GetCollateralRate returns the rETH contract's ETH balance over the ETH value of the rETH supply, as a fraction of 1e18.
func (r *RETHReader) GetCollateralRate(ctx context.Context, opts *bind.CallOptions, req *RocketPoolRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("rocketpool: getCollateralRate: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeGetCollateralRate())
	if err != nil {
		return nil, fmt.Errorf("rocketpool: getCollateralRate: %w", MapRevertError(err))
	}

	out, err := DecodeGetCollateralRate(data)
	if err != nil {
		return nil, fmt.Errorf("rocketpool: getCollateralRate: %w", err)
	}

	return out, nil
}

// CallBurn simulates Burn; burn returns nothing, so preview the ETH with GetEthValue.
func (r *RETHReader) CallBurn(ctx context.Context, opts *bind.CallOptions, req *BurnRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("rocketpool: callBurn: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return fmt.Errorf("rocketpool: callBurn: %w: opts.From is unset, and rETH would burn the zero address's balance", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return fmt.Errorf("rocketpool: callBurn: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeBurn(req.RethAmount)
	if err != nil {
		return fmt.Errorf("rocketpool: callBurn: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("rocketpool: callBurn: %w", MapRevertError(err))
	}

	return nil
}
