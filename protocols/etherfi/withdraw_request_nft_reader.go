package etherfi

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IWithdrawRequestNFTReader = (*WithdrawRequestNFTReader)(nil)

// IWithdrawRequestNFTReader is the read surface of IWithdrawRequestNFT.
type IWithdrawRequestNFTReader interface {
	GetClaimableAmount(ctx context.Context, opts *bind.CallOptions, req *RequestIDRequest) (*big.Int, error)
	IsFinalized(ctx context.Context, opts *bind.CallOptions, req *RequestIDRequest) (bool, error)
	IsValid(ctx context.Context, opts *bind.CallOptions, req *RequestIDRequest) (bool, error)
	LiquidityPool(ctx context.Context, opts *bind.CallOptions, req *EtherFiRequest) (*types.Address, error)
	Paused(ctx context.Context, opts *bind.CallOptions, req *EtherFiRequest) (bool, error)
	GetRequest(ctx context.Context, opts *bind.CallOptions, req *RequestIDRequest) (*WithdrawRequest, error)
	NextRequestID(ctx context.Context, opts *bind.CallOptions, req *EtherFiRequest) (*big.Int, error)
	LastFinalizedRequestID(ctx context.Context, opts *bind.CallOptions, req *EtherFiRequest) (*big.Int, error)
	CallClaimWithdraw(ctx context.Context, opts *bind.CallOptions, req *ClaimWithdrawRequest) error
	CallBatchClaimWithdraw(ctx context.Context, opts *bind.CallOptions, req *BatchClaimWithdrawRequest) error
}

// WithdrawRequestNFTReader implements IWithdrawRequestNFTReader over a Client.
type WithdrawRequestNFTReader struct {
	c rpc.Client
}

// NewWithdrawRequestNFTReader returns a WithdrawRequestNFTReader calling contracts via c.
func NewWithdrawRequestNFTReader(c rpc.Client) *WithdrawRequestNFTReader {
	return &WithdrawRequestNFTReader{
		c: c,
	}
}

// GetClaimableAmount returns the ETH a finalized request pays, the lesser of its eETH amount and its shares at the finalization rate, and reverts with ErrRequestNotFinalized before then.
func (r *WithdrawRequestNFTReader) GetClaimableAmount(ctx context.Context, opts *bind.CallOptions, req *RequestIDRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("etherfi: getClaimableAmount: %w", err)
	}

	calldata, err := EncodeGetClaimableAmount(req.RequestID)
	if err != nil {
		return nil, fmt.Errorf("etherfi: getClaimableAmount: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("etherfi: getClaimableAmount: %w", MapRevertError(err))
	}

	out, err := DecodeGetClaimableAmount(data)
	if err != nil {
		return nil, fmt.Errorf("etherfi: getClaimableAmount: %w", err)
	}

	return out, nil
}

// IsFinalized reports whether req.RequestID is at or below the last finalized ID, true also for claimed or unknown past IDs.
func (r *WithdrawRequestNFTReader) IsFinalized(ctx context.Context, opts *bind.CallOptions, req *RequestIDRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("etherfi: isFinalized: %w", err)
	}

	calldata, err := EncodeIsFinalized(req.RequestID)
	if err != nil {
		return false, fmt.Errorf("etherfi: isFinalized: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("etherfi: isFinalized: %w", MapRevertError(err))
	}

	out, err := DecodeIsFinalized(data)
	if err != nil {
		return false, fmt.Errorf("etherfi: isFinalized: %w", err)
	}

	return out, nil
}

// IsValid reports whether an existing request was not invalidated by the guardian, and reverts with ErrRequestNotFound once claimed.
func (r *WithdrawRequestNFTReader) IsValid(ctx context.Context, opts *bind.CallOptions, req *RequestIDRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("etherfi: isValid: %w", err)
	}

	calldata, err := EncodeIsValid(req.RequestID)
	if err != nil {
		return false, fmt.Errorf("etherfi: isValid: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("etherfi: isValid: %w", MapRevertError(err))
	}

	out, err := DecodeIsValid(data)
	if err != nil {
		return false, fmt.Errorf("etherfi: isValid: %w", err)
	}

	return out, nil
}

// LiquidityPool returns the LiquidityPool that creates the requests.
func (r *WithdrawRequestNFTReader) LiquidityPool(ctx context.Context, opts *bind.CallOptions, req *EtherFiRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("etherfi: liquidityPool: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeLiquidityPool())
	if err != nil {
		return nil, fmt.Errorf("etherfi: liquidityPool: %w", MapRevertError(err))
	}

	out, err := DecodeLiquidityPool(data)
	if err != nil {
		return nil, fmt.Errorf("etherfi: liquidityPool: %w", err)
	}

	return out, nil
}

// Paused reports whether the NFT is paused, which blocks new requests but not claims.
func (r *WithdrawRequestNFTReader) Paused(ctx context.Context, opts *bind.CallOptions, req *EtherFiRequest) (bool, error) {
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

// GetRequest returns the escrowed amount and shares of req.RequestID, all zero once claimed or if it never existed.
func (r *WithdrawRequestNFTReader) GetRequest(ctx context.Context, opts *bind.CallOptions, req *RequestIDRequest) (*WithdrawRequest, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("etherfi: getRequest: %w", err)
	}

	calldata, err := EncodeGetRequest(req.RequestID)
	if err != nil {
		return nil, fmt.Errorf("etherfi: getRequest: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("etherfi: getRequest: %w", MapRevertError(err))
	}

	out, err := DecodeGetRequest(data)
	if err != nil {
		return nil, fmt.Errorf("etherfi: getRequest: %w", err)
	}

	return out, nil
}

// NextRequestID returns the ID the next withdrawal request will get.
func (r *WithdrawRequestNFTReader) NextRequestID(ctx context.Context, opts *bind.CallOptions, req *EtherFiRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("etherfi: nextRequestID: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeNextRequestID())
	if err != nil {
		return nil, fmt.Errorf("etherfi: nextRequestID: %w", MapRevertError(err))
	}

	out, err := DecodeNextRequestID(data)
	if err != nil {
		return nil, fmt.Errorf("etherfi: nextRequestID: %w", err)
	}

	return out, nil
}

// LastFinalizedRequestID returns the highest finalized request ID; every request at or below it is claimable.
func (r *WithdrawRequestNFTReader) LastFinalizedRequestID(ctx context.Context, opts *bind.CallOptions, req *EtherFiRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("etherfi: lastFinalizedRequestID: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeLastFinalizedRequestID())
	if err != nil {
		return nil, fmt.Errorf("etherfi: lastFinalizedRequestID: %w", MapRevertError(err))
	}

	out, err := DecodeLastFinalizedRequestID(data)
	if err != nil {
		return nil, fmt.Errorf("etherfi: lastFinalizedRequestID: %w", err)
	}

	return out, nil
}

// CallClaimWithdraw simulates ClaimWithdraw from opts.From; claimWithdraw returns nothing, so preview the ETH with GetClaimableAmount.
func (r *WithdrawRequestNFTReader) CallClaimWithdraw(ctx context.Context, opts *bind.CallOptions, req *ClaimWithdrawRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("etherfi: callClaimWithdraw: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return fmt.Errorf("etherfi: callClaimWithdraw: %w: opts.From is unset, and the blacklist check would run on the zero address", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return fmt.Errorf("etherfi: callClaimWithdraw: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeClaimWithdraw(req.RequestID)
	if err != nil {
		return fmt.Errorf("etherfi: callClaimWithdraw: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("etherfi: callClaimWithdraw: %w", MapRevertError(err))
	}

	return nil
}

// CallBatchClaimWithdraw simulates BatchClaimWithdraw from opts.From.
func (r *WithdrawRequestNFTReader) CallBatchClaimWithdraw(ctx context.Context, opts *bind.CallOptions, req *BatchClaimWithdrawRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("etherfi: callBatchClaimWithdraw: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return fmt.Errorf("etherfi: callBatchClaimWithdraw: %w: opts.From is unset, and the blacklist check would run on the zero address", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return fmt.Errorf("etherfi: callBatchClaimWithdraw: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeBatchClaimWithdraw(req.RequestIDs)
	if err != nil {
		return fmt.Errorf("etherfi: callBatchClaimWithdraw: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("etherfi: callBatchClaimWithdraw: %w", MapRevertError(err))
	}

	return nil
}
