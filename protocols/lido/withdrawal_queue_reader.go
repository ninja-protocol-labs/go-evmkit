package lido

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IWithdrawalQueueReader = (*WithdrawalQueueReader)(nil)

// IWithdrawalQueueReader is the read surface of IWithdrawalQueue.
type IWithdrawalQueueReader interface {
	GetWithdrawalRequests(ctx context.Context, opts *bind.CallOptions, req *WithdrawalRequestsRequest) ([]*big.Int, error)
	GetWithdrawalStatus(ctx context.Context, opts *bind.CallOptions, req *WithdrawalStatusRequest) ([]WithdrawalRequestStatus, error)
	GetClaimableEther(ctx context.Context, opts *bind.CallOptions, req *ClaimableEtherRequest) ([]*big.Int, error)
	FindCheckpointHints(ctx context.Context, opts *bind.CallOptions, req *FindCheckpointHintsRequest) ([]*big.Int, error)
	GetLastRequestID(ctx context.Context, opts *bind.CallOptions, req *WithdrawalQueueRequest) (*big.Int, error)
	GetLastFinalizedRequestID(ctx context.Context, opts *bind.CallOptions, req *WithdrawalQueueRequest) (*big.Int, error)
	GetLastCheckpointIndex(ctx context.Context, opts *bind.CallOptions, req *WithdrawalQueueRequest) (*big.Int, error)
	GetLockedEtherAmount(ctx context.Context, opts *bind.CallOptions, req *WithdrawalQueueRequest) (*big.Int, error)
	UnfinalizedRequestNumber(ctx context.Context, opts *bind.CallOptions, req *WithdrawalQueueRequest) (*big.Int, error)
	UnfinalizedStETH(ctx context.Context, opts *bind.CallOptions, req *WithdrawalQueueRequest) (*big.Int, error)
	BunkerModeSinceTimestamp(ctx context.Context, opts *bind.CallOptions, req *WithdrawalQueueRequest) (*big.Int, error)
	MinStETHWithdrawalAmount(ctx context.Context, opts *bind.CallOptions, req *WithdrawalQueueRequest) (*big.Int, error)
	MaxStETHWithdrawalAmount(ctx context.Context, opts *bind.CallOptions, req *WithdrawalQueueRequest) (*big.Int, error)
	GetContractVersion(ctx context.Context, opts *bind.CallOptions, req *WithdrawalQueueRequest) (*big.Int, error)
	IsBunkerModeActive(ctx context.Context, opts *bind.CallOptions, req *WithdrawalQueueRequest) (bool, error)
	IsPaused(ctx context.Context, opts *bind.CallOptions, req *WithdrawalQueueRequest) (bool, error)
	StETH(ctx context.Context, opts *bind.CallOptions, req *WithdrawalQueueRequest) (*types.Address, error)
	WstETH(ctx context.Context, opts *bind.CallOptions, req *WithdrawalQueueRequest) (*types.Address, error)
	CallRequestWithdrawals(ctx context.Context, opts *bind.CallOptions, req *RequestWithdrawalsRequest) ([]*big.Int, error)
	CallRequestWithdrawalsWstETH(ctx context.Context, opts *bind.CallOptions, req *RequestWithdrawalsRequest) ([]*big.Int, error)
	CallRequestWithdrawalsWithPermit(ctx context.Context, opts *bind.CallOptions, req *RequestWithdrawalsWithPermitRequest) ([]*big.Int, error)
	CallRequestWithdrawalsWstETHWithPermit(ctx context.Context, opts *bind.CallOptions, req *RequestWithdrawalsWithPermitRequest) ([]*big.Int, error)
}

// WithdrawalQueueReader implements IWithdrawalQueueReader over a Client.
type WithdrawalQueueReader struct {
	c rpc.Client
}

// NewWithdrawalQueueReader returns a WithdrawalQueueReader calling contracts via c.
func NewWithdrawalQueueReader(c rpc.Client) *WithdrawalQueueReader {
	return &WithdrawalQueueReader{
		c: c,
	}
}

// GetWithdrawalRequests returns req.Owner's unclaimed request IDs, in the contract's set order rather than sorted.
func (r *WithdrawalQueueReader) GetWithdrawalRequests(ctx context.Context, opts *bind.CallOptions, req *WithdrawalRequestsRequest) ([]*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("lido: getWithdrawalRequests: %w", err)
	}

	calldata, err := EncodeGetWithdrawalRequests(req.Owner)
	if err != nil {
		return nil, fmt.Errorf("lido: getWithdrawalRequests: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("lido: getWithdrawalRequests: %w", MapRevertError(err))
	}

	out, err := DecodeGetWithdrawalRequests(data)
	if err != nil {
		return nil, fmt.Errorf("lido: getWithdrawalRequests: %w", err)
	}

	return out, nil
}

// GetWithdrawalStatus returns one status per ID in req.RequestIDs, in order.
func (r *WithdrawalQueueReader) GetWithdrawalStatus(ctx context.Context, opts *bind.CallOptions, req *WithdrawalStatusRequest) ([]WithdrawalRequestStatus, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("lido: getWithdrawalStatus: %w", err)
	}

	calldata, err := EncodeGetWithdrawalStatus(req.RequestIDs)
	if err != nil {
		return nil, fmt.Errorf("lido: getWithdrawalStatus: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("lido: getWithdrawalStatus: %w", MapRevertError(err))
	}

	out, err := DecodeGetWithdrawalStatus(data)
	if err != nil {
		return nil, fmt.Errorf("lido: getWithdrawalStatus: %w", err)
	}

	if len(out) != len(req.RequestIDs) {
		return nil, fmt.Errorf("lido: getWithdrawalStatus: %w: %d statuses, not %d", rpc.ErrInvalidResponse, len(out), len(req.RequestIDs))
	}

	return out, nil
}

// GetClaimableEther returns the ETH each ID in req.RequestIDs pays out with its hint, zero when unfinalized or claimed.
func (r *WithdrawalQueueReader) GetClaimableEther(ctx context.Context, opts *bind.CallOptions, req *ClaimableEtherRequest) ([]*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("lido: getClaimableEther: %w", err)
	}

	calldata, err := EncodeGetClaimableEther(req.RequestIDs, req.Hints)
	if err != nil {
		return nil, fmt.Errorf("lido: getClaimableEther: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("lido: getClaimableEther: %w", MapRevertError(err))
	}

	out, err := DecodeGetClaimableEther(data)
	if err != nil {
		return nil, fmt.Errorf("lido: getClaimableEther: %w", err)
	}

	if len(out) != len(req.RequestIDs) {
		return nil, fmt.Errorf("lido: getClaimableEther: %w: %d values, not %d", rpc.ErrInvalidResponse, len(out), len(req.RequestIDs))
	}

	return out, nil
}

// FindCheckpointHints returns the checkpoint hint for each ID in req.RequestIDs, zero for unfinalized ones.
func (r *WithdrawalQueueReader) FindCheckpointHints(ctx context.Context, opts *bind.CallOptions, req *FindCheckpointHintsRequest) ([]*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("lido: findCheckpointHints: %w", err)
	}

	calldata, err := EncodeFindCheckpointHints(req.RequestIDs, req.FirstIndex, req.LastIndex)
	if err != nil {
		return nil, fmt.Errorf("lido: findCheckpointHints: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("lido: findCheckpointHints: %w", MapRevertError(err))
	}

	out, err := DecodeFindCheckpointHints(data)
	if err != nil {
		return nil, fmt.Errorf("lido: findCheckpointHints: %w", err)
	}

	if len(out) != len(req.RequestIDs) {
		return nil, fmt.Errorf("lido: findCheckpointHints: %w: %d hints, not %d", rpc.ErrInvalidResponse, len(out), len(req.RequestIDs))
	}

	return out, nil
}

// GetLastRequestID returns the newest request ID, 0 before any request.
func (r *WithdrawalQueueReader) GetLastRequestID(ctx context.Context, opts *bind.CallOptions, req *WithdrawalQueueRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("lido: getLastRequestId: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeGetLastRequestID())
	if err != nil {
		return nil, fmt.Errorf("lido: getLastRequestId: %w", MapRevertError(err))
	}

	out, err := DecodeGetLastRequestID(data)
	if err != nil {
		return nil, fmt.Errorf("lido: getLastRequestId: %w", err)
	}

	return out, nil
}

// GetLastFinalizedRequestID returns the newest finalized request ID; every ID up to it is claimable unless claimed.
func (r *WithdrawalQueueReader) GetLastFinalizedRequestID(ctx context.Context, opts *bind.CallOptions, req *WithdrawalQueueRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("lido: getLastFinalizedRequestId: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeGetLastFinalizedRequestID())
	if err != nil {
		return nil, fmt.Errorf("lido: getLastFinalizedRequestId: %w", MapRevertError(err))
	}

	out, err := DecodeGetLastFinalizedRequestID(data)
	if err != nil {
		return nil, fmt.Errorf("lido: getLastFinalizedRequestId: %w", err)
	}

	return out, nil
}

// GetLastCheckpointIndex returns the newest checkpoint index, the usual LastIndex for FindCheckpointHints.
func (r *WithdrawalQueueReader) GetLastCheckpointIndex(ctx context.Context, opts *bind.CallOptions, req *WithdrawalQueueRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("lido: getLastCheckpointIndex: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeGetLastCheckpointIndex())
	if err != nil {
		return nil, fmt.Errorf("lido: getLastCheckpointIndex: %w", MapRevertError(err))
	}

	out, err := DecodeGetLastCheckpointIndex(data)
	if err != nil {
		return nil, fmt.Errorf("lido: getLastCheckpointIndex: %w", err)
	}

	return out, nil
}

// GetLockedEtherAmount returns the ETH locked for finalized requests not yet claimed.
func (r *WithdrawalQueueReader) GetLockedEtherAmount(ctx context.Context, opts *bind.CallOptions, req *WithdrawalQueueRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("lido: getLockedEtherAmount: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeGetLockedEtherAmount())
	if err != nil {
		return nil, fmt.Errorf("lido: getLockedEtherAmount: %w", MapRevertError(err))
	}

	out, err := DecodeGetLockedEtherAmount(data)
	if err != nil {
		return nil, fmt.Errorf("lido: getLockedEtherAmount: %w", err)
	}

	return out, nil
}

// UnfinalizedRequestNumber returns how many requests wait for finalization.
func (r *WithdrawalQueueReader) UnfinalizedRequestNumber(ctx context.Context, opts *bind.CallOptions, req *WithdrawalQueueRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("lido: unfinalizedRequestNumber: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeUnfinalizedRequestNumber())
	if err != nil {
		return nil, fmt.Errorf("lido: unfinalizedRequestNumber: %w", MapRevertError(err))
	}

	out, err := DecodeUnfinalizedRequestNumber(data)
	if err != nil {
		return nil, fmt.Errorf("lido: unfinalizedRequestNumber: %w", err)
	}

	return out, nil
}

// UnfinalizedStETH returns the stETH locked in requests waiting for finalization.
func (r *WithdrawalQueueReader) UnfinalizedStETH(ctx context.Context, opts *bind.CallOptions, req *WithdrawalQueueRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("lido: unfinalizedStETH: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeUnfinalizedStETH())
	if err != nil {
		return nil, fmt.Errorf("lido: unfinalizedStETH: %w", MapRevertError(err))
	}

	out, err := DecodeUnfinalizedStETH(data)
	if err != nil {
		return nil, fmt.Errorf("lido: unfinalizedStETH: %w", err)
	}

	return out, nil
}

// BunkerModeSinceTimestamp returns when bunker mode started, 2^256 - 1 while it is off.
func (r *WithdrawalQueueReader) BunkerModeSinceTimestamp(ctx context.Context, opts *bind.CallOptions, req *WithdrawalQueueRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("lido: bunkerModeSinceTimestamp: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeBunkerModeSinceTimestamp())
	if err != nil {
		return nil, fmt.Errorf("lido: bunkerModeSinceTimestamp: %w", MapRevertError(err))
	}

	out, err := DecodeBunkerModeSinceTimestamp(data)
	if err != nil {
		return nil, fmt.Errorf("lido: bunkerModeSinceTimestamp: %w", err)
	}

	return out, nil
}

// MinStETHWithdrawalAmount returns the smallest stETH amount one request accepts.
func (r *WithdrawalQueueReader) MinStETHWithdrawalAmount(ctx context.Context, opts *bind.CallOptions, req *WithdrawalQueueRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("lido: MIN_STETH_WITHDRAWAL_AMOUNT: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeMinStETHWithdrawalAmount())
	if err != nil {
		return nil, fmt.Errorf("lido: MIN_STETH_WITHDRAWAL_AMOUNT: %w", MapRevertError(err))
	}

	out, err := DecodeMinStETHWithdrawalAmount(data)
	if err != nil {
		return nil, fmt.Errorf("lido: MIN_STETH_WITHDRAWAL_AMOUNT: %w", err)
	}

	return out, nil
}

// MaxStETHWithdrawalAmount returns the largest stETH amount one request accepts.
func (r *WithdrawalQueueReader) MaxStETHWithdrawalAmount(ctx context.Context, opts *bind.CallOptions, req *WithdrawalQueueRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("lido: MAX_STETH_WITHDRAWAL_AMOUNT: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeMaxStETHWithdrawalAmount())
	if err != nil {
		return nil, fmt.Errorf("lido: MAX_STETH_WITHDRAWAL_AMOUNT: %w", MapRevertError(err))
	}

	out, err := DecodeMaxStETHWithdrawalAmount(data)
	if err != nil {
		return nil, fmt.Errorf("lido: MAX_STETH_WITHDRAWAL_AMOUNT: %w", err)
	}

	return out, nil
}

// GetContractVersion returns the WithdrawalQueue contract version.
func (r *WithdrawalQueueReader) GetContractVersion(ctx context.Context, opts *bind.CallOptions, req *WithdrawalQueueRequest) (*big.Int, error) {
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

// IsBunkerModeActive reports whether bunker mode, which discounts finalization after a negative rebase, is on.
func (r *WithdrawalQueueReader) IsBunkerModeActive(ctx context.Context, opts *bind.CallOptions, req *WithdrawalQueueRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("lido: isBunkerModeActive: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeIsBunkerModeActive())
	if err != nil {
		return false, fmt.Errorf("lido: isBunkerModeActive: %w", MapRevertError(err))
	}

	out, err := DecodeIsBunkerModeActive(data)
	if err != nil {
		return false, fmt.Errorf("lido: isBunkerModeActive: %w", err)
	}

	return out, nil
}

// IsPaused reports whether requests are paused; claims still work while paused.
func (r *WithdrawalQueueReader) IsPaused(ctx context.Context, opts *bind.CallOptions, req *WithdrawalQueueRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("lido: isPaused: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeIsPaused())
	if err != nil {
		return false, fmt.Errorf("lido: isPaused: %w", MapRevertError(err))
	}

	out, err := DecodeIsPaused(data)
	if err != nil {
		return false, fmt.Errorf("lido: isPaused: %w", err)
	}

	return out, nil
}

// StETH returns the stETH token the queue pulls for requests.
func (r *WithdrawalQueueReader) StETH(ctx context.Context, opts *bind.CallOptions, req *WithdrawalQueueRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("lido: STETH: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeSTETH())
	if err != nil {
		return nil, fmt.Errorf("lido: STETH: %w", MapRevertError(err))
	}

	out, err := DecodeSTETH(data)
	if err != nil {
		return nil, fmt.Errorf("lido: STETH: %w", err)
	}

	return out, nil
}

// WstETH returns the wstETH token the queue unwraps for wstETH requests.
func (r *WithdrawalQueueReader) WstETH(ctx context.Context, opts *bind.CallOptions, req *WithdrawalQueueRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("lido: WSTETH: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeWSTETH())
	if err != nil {
		return nil, fmt.Errorf("lido: WSTETH: %w", MapRevertError(err))
	}

	out, err := DecodeWSTETH(data)
	if err != nil {
		return nil, fmt.Errorf("lido: WSTETH: %w", err)
	}

	return out, nil
}

// CallRequestWithdrawals simulates RequestWithdrawals and returns the request IDs it would create.
func (r *WithdrawalQueueReader) CallRequestWithdrawals(ctx context.Context, opts *bind.CallOptions, req *RequestWithdrawalsRequest) ([]*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("lido: requestWithdrawals: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return nil, fmt.Errorf("lido: requestWithdrawals: %w: opts.From is unset, and the queue would pull the stETH from the zero address", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("lido: requestWithdrawals: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeRequestWithdrawals(req.Amounts, req.Owner)
	if err != nil {
		return nil, fmt.Errorf("lido: requestWithdrawals: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("lido: requestWithdrawals: %w", MapRevertError(err))
	}

	out, err := DecodeRequestWithdrawals(data)
	if err != nil {
		return nil, fmt.Errorf("lido: requestWithdrawals: %w", err)
	}

	if len(out) != len(req.Amounts) {
		return nil, fmt.Errorf("lido: requestWithdrawals: %w: %d request ids, not %d", rpc.ErrInvalidResponse, len(out), len(req.Amounts))
	}

	return out, nil
}

// CallRequestWithdrawalsWstETH simulates RequestWithdrawalsWstETH and returns the request IDs it would create.
func (r *WithdrawalQueueReader) CallRequestWithdrawalsWstETH(ctx context.Context, opts *bind.CallOptions, req *RequestWithdrawalsRequest) ([]*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("lido: requestWithdrawalsWstETH: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return nil, fmt.Errorf("lido: requestWithdrawalsWstETH: %w: opts.From is unset, and the queue would pull the wstETH from the zero address", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("lido: requestWithdrawalsWstETH: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeRequestWithdrawalsWstETH(req.Amounts, req.Owner)
	if err != nil {
		return nil, fmt.Errorf("lido: requestWithdrawalsWstETH: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("lido: requestWithdrawalsWstETH: %w", MapRevertError(err))
	}

	out, err := DecodeRequestWithdrawals(data)
	if err != nil {
		return nil, fmt.Errorf("lido: requestWithdrawalsWstETH: %w", err)
	}

	if len(out) != len(req.Amounts) {
		return nil, fmt.Errorf("lido: requestWithdrawalsWstETH: %w: %d request ids, not %d", rpc.ErrInvalidResponse, len(out), len(req.Amounts))
	}

	return out, nil
}

// CallRequestWithdrawalsWithPermit simulates RequestWithdrawalsWithPermit and returns the request IDs it would create.
func (r *WithdrawalQueueReader) CallRequestWithdrawalsWithPermit(ctx context.Context, opts *bind.CallOptions, req *RequestWithdrawalsWithPermitRequest) ([]*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("lido: requestWithdrawalsWithPermit: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return nil, fmt.Errorf("lido: requestWithdrawalsWithPermit: %w: opts.From is unset, and the permit would not match the zero address", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("lido: requestWithdrawalsWithPermit: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeRequestWithdrawalsWithPermit(req.Amounts, req.Owner, req.Permit)
	if err != nil {
		return nil, fmt.Errorf("lido: requestWithdrawalsWithPermit: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("lido: requestWithdrawalsWithPermit: %w", MapRevertError(err))
	}

	out, err := DecodeRequestWithdrawals(data)
	if err != nil {
		return nil, fmt.Errorf("lido: requestWithdrawalsWithPermit: %w", err)
	}

	if len(out) != len(req.Amounts) {
		return nil, fmt.Errorf("lido: requestWithdrawalsWithPermit: %w: %d request ids, not %d", rpc.ErrInvalidResponse, len(out), len(req.Amounts))
	}

	return out, nil
}

// CallRequestWithdrawalsWstETHWithPermit simulates RequestWithdrawalsWstETHWithPermit and returns the request IDs it would create.
func (r *WithdrawalQueueReader) CallRequestWithdrawalsWstETHWithPermit(ctx context.Context, opts *bind.CallOptions, req *RequestWithdrawalsWithPermitRequest) ([]*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("lido: requestWithdrawalsWstETHWithPermit: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return nil, fmt.Errorf("lido: requestWithdrawalsWstETHWithPermit: %w: opts.From is unset, and the permit would not match the zero address", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("lido: requestWithdrawalsWstETHWithPermit: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeRequestWithdrawalsWstETHWithPermit(req.Amounts, req.Owner, req.Permit)
	if err != nil {
		return nil, fmt.Errorf("lido: requestWithdrawalsWstETHWithPermit: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("lido: requestWithdrawalsWstETHWithPermit: %w", MapRevertError(err))
	}

	out, err := DecodeRequestWithdrawals(data)
	if err != nil {
		return nil, fmt.Errorf("lido: requestWithdrawalsWstETHWithPermit: %w", err)
	}

	if len(out) != len(req.Amounts) {
		return nil, fmt.Errorf("lido: requestWithdrawalsWstETHWithPermit: %w: %d request ids, not %d", rpc.ErrInvalidResponse, len(out), len(req.Amounts))
	}

	return out, nil
}
