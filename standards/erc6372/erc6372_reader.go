package erc6372

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IERC6372Reader = (*ERC6372Reader)(nil)

// IERC6372Reader is the read surface of IERC6372.
type IERC6372Reader interface {
	Clock(ctx context.Context, opts *bind.CallOptions, req *ClockRequest) (uint64, error)
	ClockMode(ctx context.Context, opts *bind.CallOptions, req *ClockModeRequest) (string, error)
}

// ERC6372Reader implements IERC6372Reader over a Client.
type ERC6372Reader struct {
	c rpc.Client
}

// NewERC6372Reader returns an ERC6372Reader calling contracts via c.
func NewERC6372Reader(c rpc.Client) *ERC6372Reader {
	return &ERC6372Reader{
		c: c,
	}
}

// Clock returns req.Contract's current timepoint (a uint48), in the unit its CLOCK_MODE names.
func (r *ERC6372Reader) Clock(ctx context.Context, opts *bind.CallOptions, req *ClockRequest) (uint64, error) {
	if err := req.Validate(); err != nil {
		return 0, fmt.Errorf("erc6372: clock: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeClock())
	if err != nil {
		return 0, fmt.Errorf("erc6372: clock: %w", MapRevertError(err))
	}

	out, err := DecodeClock(data)
	if err != nil {
		return 0, fmt.Errorf("erc6372: clock: %w", err)
	}

	return out, nil
}

// ClockMode returns req.Contract's raw CLOCK_MODE() string for ParseClockMode to read.
func (r *ERC6372Reader) ClockMode(ctx context.Context, opts *bind.CallOptions, req *ClockModeRequest) (string, error) {
	if err := req.Validate(); err != nil {
		return "", fmt.Errorf("erc6372: clockMode: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeClockMode())
	if err != nil {
		return "", fmt.Errorf("erc6372: clockMode: %w", MapRevertError(err))
	}

	out, err := DecodeClockMode(data)
	if err != nil {
		return "", fmt.Errorf("erc6372: clockMode: %w", err)
	}

	return out, nil
}
