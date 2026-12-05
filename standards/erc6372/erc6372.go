// Package erc6372 is a client for ERC-6372 contract clocks, mirroring IERC6372.sol; ERC-5805 voting tokens and governors expose it.
package erc6372

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

// IERC6372 mirrors IERC6372.sol.
type IERC6372 interface {
	Clock(ctx context.Context, opts *bind.CallOptions, req *ClockRequest) (uint64, error)
	ClockMode(ctx context.Context, opts *bind.CallOptions, req *ClockModeRequest) (string, error)
}

var _ IERC6372 = (*ERC6372)(nil)

// ERC6372 calls any ERC-6372 contract over a Client; it holds no contract address.
type ERC6372 struct {
	c rpc.Client
}

// New returns an ERC6372 calling contracts via cli.
func New(cli rpc.Client) *ERC6372 {
	return &ERC6372{
		c: cli,
	}
}

// Clock returns req.Contract's current timepoint (a uint48), in the unit its CLOCK_MODE names.
func (e *ERC6372) Clock(ctx context.Context, opts *bind.CallOptions, req *ClockRequest) (uint64, error) {
	if err := req.Validate(); err != nil {
		return 0, fmt.Errorf("erc6372: clock: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, EncodeClock())
	if err != nil {
		return 0, fmt.Errorf("erc6372: clock: %w", MapRevertError(err))
	}

	out, err := DecodeClock(data)
	if err != nil {
		return 0, fmt.Errorf("erc6372: clock: %w", err)
	}

	return out, nil
}

// ClockMode returns req.Contract's raw CLOCK_MODE() string; ParseClockMode reads it.
func (e *ERC6372) ClockMode(ctx context.Context, opts *bind.CallOptions, req *ClockModeRequest) (string, error) {
	if err := req.Validate(); err != nil {
		return "", fmt.Errorf("erc6372: clockMode: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, EncodeClockMode())
	if err != nil {
		return "", fmt.Errorf("erc6372: clockMode: %w", MapRevertError(err))
	}

	out, err := DecodeClockMode(data)
	if err != nil {
		return "", fmt.Errorf("erc6372: clockMode: %w", err)
	}

	return out, nil
}
