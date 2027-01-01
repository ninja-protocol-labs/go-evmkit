package rocketpool

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IDepositSettings = (*DepositSettings)(nil)

// IDepositSettings is the read surface of RocketDAOProtocolSettingsDeposit, whose address RocketStorage resolves under ContractDepositSettings.
type IDepositSettings interface {
	GetDepositEnabled(ctx context.Context, opts *bind.CallOptions, req *RocketPoolRequest) (bool, error)
	GetAssignDepositsEnabled(ctx context.Context, opts *bind.CallOptions, req *RocketPoolRequest) (bool, error)
	GetMinimumDeposit(ctx context.Context, opts *bind.CallOptions, req *RocketPoolRequest) (*big.Int, error)
	GetMaximumDepositPoolSize(ctx context.Context, opts *bind.CallOptions, req *RocketPoolRequest) (*big.Int, error)
	GetDepositFee(ctx context.Context, opts *bind.CallOptions, req *RocketPoolRequest) (*big.Int, error)
}

// DepositSettings calls the RocketDAOProtocolSettingsDeposit contract over a Client.
type DepositSettings struct {
	c rpc.Client
}

// NewDepositSettings returns a DepositSettings calling contracts via c.
func NewDepositSettings(c rpc.Client) *DepositSettings {
	return &DepositSettings{
		c: c,
	}
}

// GetDepositEnabled reports whether Deposit accepts ETH, else it reverts with ErrDepositsDisabled.
func (s *DepositSettings) GetDepositEnabled(ctx context.Context, opts *bind.CallOptions, req *RocketPoolRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("rocketpool: getDepositEnabled: %w", err)
	}

	data, err := bind.Call(ctx, s.c, opts, req.Contract, EncodeGetDepositEnabled())
	if err != nil {
		return false, fmt.Errorf("rocketpool: getDepositEnabled: %w", MapRevertError(err))
	}

	out, err := DecodeGetDepositEnabled(data)
	if err != nil {
		return false, fmt.Errorf("rocketpool: getDepositEnabled: %w", err)
	}

	return out, nil
}

// GetAssignDepositsEnabled reports whether deposits are assigned to queued validators, which lifts the deposit pool cap by the queue capacity.
func (s *DepositSettings) GetAssignDepositsEnabled(ctx context.Context, opts *bind.CallOptions, req *RocketPoolRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("rocketpool: getAssignDepositsEnabled: %w", err)
	}

	data, err := bind.Call(ctx, s.c, opts, req.Contract, EncodeGetAssignDepositsEnabled())
	if err != nil {
		return false, fmt.Errorf("rocketpool: getAssignDepositsEnabled: %w", MapRevertError(err))
	}

	out, err := DecodeGetAssignDepositsEnabled(data)
	if err != nil {
		return false, fmt.Errorf("rocketpool: getAssignDepositsEnabled: %w", err)
	}

	return out, nil
}

// GetMinimumDeposit returns the smallest ETH amount Deposit accepts, else it reverts with ErrBelowMinimumDeposit.
func (s *DepositSettings) GetMinimumDeposit(ctx context.Context, opts *bind.CallOptions, req *RocketPoolRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("rocketpool: getMinimumDeposit: %w", err)
	}

	data, err := bind.Call(ctx, s.c, opts, req.Contract, EncodeGetMinimumDeposit())
	if err != nil {
		return nil, fmt.Errorf("rocketpool: getMinimumDeposit: %w", MapRevertError(err))
	}

	out, err := DecodeGetMinimumDeposit(data)
	if err != nil {
		return nil, fmt.Errorf("rocketpool: getMinimumDeposit: %w", err)
	}

	return out, nil
}

// GetMaximumDepositPoolSize returns the deposit pool cap before the queue capacity is added.
func (s *DepositSettings) GetMaximumDepositPoolSize(ctx context.Context, opts *bind.CallOptions, req *RocketPoolRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("rocketpool: getMaximumDepositPoolSize: %w", err)
	}

	data, err := bind.Call(ctx, s.c, opts, req.Contract, EncodeGetMaximumDepositPoolSize())
	if err != nil {
		return nil, fmt.Errorf("rocketpool: getMaximumDepositPoolSize: %w", MapRevertError(err))
	}

	out, err := DecodeGetMaximumDepositPoolSize(data)
	if err != nil {
		return nil, fmt.Errorf("rocketpool: getMaximumDepositPoolSize: %w", err)
	}

	return out, nil
}

// GetDepositFee returns the fee Deposit takes from the ETH before minting rETH, as a fraction of 1e18.
func (s *DepositSettings) GetDepositFee(ctx context.Context, opts *bind.CallOptions, req *RocketPoolRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("rocketpool: getDepositFee: %w", err)
	}

	data, err := bind.Call(ctx, s.c, opts, req.Contract, EncodeGetDepositFee())
	if err != nil {
		return nil, fmt.Errorf("rocketpool: getDepositFee: %w", MapRevertError(err))
	}

	out, err := DecodeGetDepositFee(data)
	if err != nil {
		return nil, fmt.Errorf("rocketpool: getDepositFee: %w", err)
	}

	return out, nil
}
