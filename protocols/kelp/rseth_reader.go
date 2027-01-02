package kelp

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IRSETHReader = (*RSETHReader)(nil)

// IRSETHReader is the rsETH read surface beyond ERC-20: the daily mint limit, transfer blocks and pausing.
type IRSETHReader interface {
	MaxMintAmountPerDay(ctx context.Context, opts *bind.CallOptions, req *RSETHRequest) (*big.Int, error)
	RemainingDailyMintLimit(ctx context.Context, opts *bind.CallOptions, req *RSETHRequest) (*big.Int, error)
	TransfersBlockedUntil(ctx context.Context, opts *bind.CallOptions, req *UserRequest) (*big.Int, error)
	IsPermanentlyExempt(ctx context.Context, opts *bind.CallOptions, req *UserRequest) (bool, error)
	Paused(ctx context.Context, opts *bind.CallOptions, req *RSETHRequest) (bool, error)
}

// RSETHReader implements IRSETHReader over a Client.
type RSETHReader struct {
	c rpc.Client
}

// NewRSETHReader returns a RSETHReader calling contracts via c.
func NewRSETHReader(c rpc.Client) *RSETHReader {
	return &RSETHReader{
		c: c,
	}
}

// MaxMintAmountPerDay returns the daily cap on rsETH minting.
func (r *RSETHReader) MaxMintAmountPerDay(ctx context.Context, opts *bind.CallOptions, req *RSETHRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("kelp: maxMintAmountPerDay: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeMaxMintAmountPerDay())
	if err != nil {
		return nil, fmt.Errorf("kelp: maxMintAmountPerDay: %w", MapRevertError(err))
	}

	out, err := DecodeMaxMintAmountPerDay(data)
	if err != nil {
		return nil, fmt.Errorf("kelp: maxMintAmountPerDay: %w", err)
	}

	return out, nil
}

// RemainingDailyMintLimit returns the rsETH that can still be minted in the current period.
func (r *RSETHReader) RemainingDailyMintLimit(ctx context.Context, opts *bind.CallOptions, req *RSETHRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("kelp: remainingDailyMintLimit: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeRemainingDailyMintLimit())
	if err != nil {
		return nil, fmt.Errorf("kelp: remainingDailyMintLimit: %w", MapRevertError(err))
	}

	out, err := DecodeRemainingDailyMintLimit(data)
	if err != nil {
		return nil, fmt.Errorf("kelp: remainingDailyMintLimit: %w", err)
	}

	return out, nil
}

// TransfersBlockedUntil returns the timestamp until which the User cannot send or receive rsETH, 0 when free.
func (r *RSETHReader) TransfersBlockedUntil(ctx context.Context, opts *bind.CallOptions, req *UserRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("kelp: transfersBlockedUntil: %w", err)
	}

	calldata, err := EncodeTransfersBlockedUntil(req.User)
	if err != nil {
		return nil, fmt.Errorf("kelp: transfersBlockedUntil: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("kelp: transfersBlockedUntil: %w", MapRevertError(err))
	}

	out, err := DecodeTransfersBlockedUntil(data)
	if err != nil {
		return nil, fmt.Errorf("kelp: transfersBlockedUntil: %w", err)
	}

	return out, nil
}

// IsPermanentlyExempt returns whether the User can never be transfer blocked.
func (r *RSETHReader) IsPermanentlyExempt(ctx context.Context, opts *bind.CallOptions, req *UserRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("kelp: isPermanentlyExempt: %w", err)
	}

	calldata, err := EncodeIsPermanentlyExempt(req.User)
	if err != nil {
		return false, fmt.Errorf("kelp: isPermanentlyExempt: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("kelp: isPermanentlyExempt: %w", MapRevertError(err))
	}

	out, err := DecodeIsPermanentlyExempt(data)
	if err != nil {
		return false, fmt.Errorf("kelp: isPermanentlyExempt: %w", err)
	}

	return out, nil
}

// Paused returns whether rsETH mints, burns and transfers are paused.
func (r *RSETHReader) Paused(ctx context.Context, opts *bind.CallOptions, req *RSETHRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("kelp: paused: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodePaused())
	if err != nil {
		return false, fmt.Errorf("kelp: paused: %w", MapRevertError(err))
	}

	out, err := DecodePaused(data)
	if err != nil {
		return false, fmt.Errorf("kelp: paused: %w", err)
	}

	return out, nil
}
