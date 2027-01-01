package rocketpool

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IDepositPoolReader = (*DepositPoolReader)(nil)

// IDepositPoolReader is the read surface of IDepositPool.
type IDepositPoolReader interface {
	GetBalance(ctx context.Context, opts *bind.CallOptions, req *RocketPoolRequest) (*big.Int, error)
	GetExcessBalance(ctx context.Context, opts *bind.CallOptions, req *RocketPoolRequest) (*big.Int, error)
	GetMaximumDepositAmount(ctx context.Context, opts *bind.CallOptions, req *RocketPoolRequest) (*big.Int, error)
	CallDeposit(ctx context.Context, opts *bind.CallOptions, req *DepositRequest) error
}

// DepositPoolReader implements IDepositPoolReader over a Client.
type DepositPoolReader struct {
	c rpc.Client
}

// NewDepositPoolReader returns a DepositPoolReader calling contracts via c.
func NewDepositPoolReader(c rpc.Client) *DepositPoolReader {
	return &DepositPoolReader{
		c: c,
	}
}

// GetBalance returns the ETH the deposit pool holds for users, in the vault.
func (r *DepositPoolReader) GetBalance(ctx context.Context, opts *bind.CallOptions, req *RocketPoolRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("rocketpool: getBalance: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeGetBalance())
	if err != nil {
		return nil, fmt.Errorf("rocketpool: getBalance: %w", MapRevertError(err))
	}

	out, err := DecodeGetBalance(data)
	if err != nil {
		return nil, fmt.Errorf("rocketpool: getBalance: %w", err)
	}

	return out, nil
}

// GetExcessBalance returns the deposit pool ETH not reserved for queued validators, which rETH burns can draw on.
func (r *DepositPoolReader) GetExcessBalance(ctx context.Context, opts *bind.CallOptions, req *RocketPoolRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("rocketpool: getExcessBalance: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeGetExcessBalance())
	if err != nil {
		return nil, fmt.Errorf("rocketpool: getExcessBalance: %w", MapRevertError(err))
	}

	out, err := DecodeGetExcessBalance(data)
	if err != nil {
		return nil, fmt.Errorf("rocketpool: getExcessBalance: %w", err)
	}

	return out, nil
}

// GetMaximumDepositAmount returns the most ETH Deposit accepts now, 0 when deposits are disabled.
func (r *DepositPoolReader) GetMaximumDepositAmount(ctx context.Context, opts *bind.CallOptions, req *RocketPoolRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("rocketpool: getMaximumDepositAmount: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeGetMaximumDepositAmount())
	if err != nil {
		return nil, fmt.Errorf("rocketpool: getMaximumDepositAmount: %w", MapRevertError(err))
	}

	out, err := DecodeGetMaximumDepositAmount(data)
	if err != nil {
		return nil, fmt.Errorf("rocketpool: getMaximumDepositAmount: %w", err)
	}

	return out, nil
}

// CallDeposit simulates Deposit with msg.value set to req.Amount, so opts.Value must be nil; deposit returns nothing, so preview the rETH with RETH.GetRethValue after the fee.
func (r *DepositPoolReader) CallDeposit(ctx context.Context, opts *bind.CallOptions, req *DepositRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("rocketpool: callDeposit: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return fmt.Errorf("rocketpool: callDeposit: %w: opts.From is unset, and rETH would mint to the zero address", bind.ErrInvalidRequest)
	}

	if opts.Value != nil {
		return fmt.Errorf("rocketpool: callDeposit: %w: value must be nil, the request amount is sent", bind.ErrInvalidOptions)
	}

	if _, err := bind.Call(ctx, r.c, opts.Clone().WithValue(req.Amount), req.Contract, EncodeDeposit()); err != nil {
		return fmt.Errorf("rocketpool: callDeposit: %w", MapRevertError(err))
	}

	return nil
}
