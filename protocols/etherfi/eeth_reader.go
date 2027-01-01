package etherfi

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IEETHReader = (*EETHReader)(nil)

// IEETHReader is the read surface of IEETH beyond ERC-20 and permit.
type IEETHReader interface {
	Shares(ctx context.Context, opts *bind.CallOptions, req *AccountRequest) (*big.Int, error)
	TotalShares(ctx context.Context, opts *bind.CallOptions, req *EtherFiRequest) (*big.Int, error)
	Paused(ctx context.Context, opts *bind.CallOptions, req *EtherFiRequest) (bool, error)
}

// EETHReader implements IEETHReader over a Client.
type EETHReader struct {
	c rpc.Client
}

// NewEETHReader returns an EETHReader calling contracts via c.
func NewEETHReader(c rpc.Client) *EETHReader {
	return &EETHReader{
		c: c,
	}
}

// Shares returns req.Account's eETH shares, which its balance tracks through rebases.
func (r *EETHReader) Shares(ctx context.Context, opts *bind.CallOptions, req *AccountRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("etherfi: shares: %w", err)
	}

	calldata, err := EncodeShares(req.Account)
	if err != nil {
		return nil, fmt.Errorf("etherfi: shares: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("etherfi: shares: %w", MapRevertError(err))
	}

	out, err := DecodeShares(data)
	if err != nil {
		return nil, fmt.Errorf("etherfi: shares: %w", err)
	}

	return out, nil
}

// TotalShares returns the eETH shares outstanding.
func (r *EETHReader) TotalShares(ctx context.Context, opts *bind.CallOptions, req *EtherFiRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("etherfi: totalShares: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeTotalShares())
	if err != nil {
		return nil, fmt.Errorf("etherfi: totalShares: %w", MapRevertError(err))
	}

	out, err := DecodeTotalShares(data)
	if err != nil {
		return nil, fmt.Errorf("etherfi: totalShares: %w", err)
	}

	return out, nil
}

// Paused reports whether eETH is paused, which blocks mints, burns and transfers.
func (r *EETHReader) Paused(ctx context.Context, opts *bind.CallOptions, req *EtherFiRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("etherfi: paused: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodePaused())
	if err != nil {
		return false, fmt.Errorf("etherfi: paused: %w", MapRevertError(err))
	}

	out, err := DecodePaused(data)
	if err != nil {
		return false, fmt.Errorf("etherfi: paused: %w", err)
	}

	return out, nil
}
