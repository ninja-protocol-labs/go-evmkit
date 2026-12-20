package v3

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
)

var _ IATokenReader = (*ATokenReader)(nil)

// IATokenReader is the read surface of IAToken.
type IATokenReader interface {
	UnderlyingAssetAddress(ctx context.Context, opts *bind.CallOptions, req *ATokenRequest) (*types.Address, error)
	ReserveTreasuryAddress(ctx context.Context, opts *bind.CallOptions, req *ATokenRequest) (*types.Address, error)
	Pool(ctx context.Context, opts *bind.CallOptions, req *ATokenRequest) (*types.Address, error)
	GetIncentivesController(ctx context.Context, opts *bind.CallOptions, req *ATokenRequest) (*types.Address, error)
	ScaledBalanceOf(ctx context.Context, opts *bind.CallOptions, req *ATokenUserRequest) (*big.Int, error)
	GetScaledUserBalanceAndSupply(ctx context.Context, opts *bind.CallOptions, req *ATokenUserRequest) (*ScaledUserBalanceAndSupply, error)
	ScaledTotalSupply(ctx context.Context, opts *bind.CallOptions, req *ATokenRequest) (*big.Int, error)
	GetPreviousIndex(ctx context.Context, opts *bind.CallOptions, req *ATokenUserRequest) (*big.Int, error)
	CallTransfer(ctx context.Context, opts *bind.CallOptions, req *erc20.TransferRequest) (bool, error)
	CallApprove(ctx context.Context, opts *bind.CallOptions, req *erc20.ApproveRequest) (bool, error)
	CallTransferFrom(ctx context.Context, opts *bind.CallOptions, req *erc20.TransferFromRequest) (bool, error)
}

// ATokenReader implements IATokenReader over a Client.
type ATokenReader struct {
	c rpc.Client
}

// NewATokenReader returns an ATokenReader calling contracts via c.
func NewATokenReader(c rpc.Client) *ATokenReader {
	return &ATokenReader{
		c: c,
	}
}

// UnderlyingAssetAddress returns the underlying asset of the aToken at req.Contract.
func (r *ATokenReader) UnderlyingAssetAddress(ctx context.Context, opts *bind.CallOptions, req *ATokenRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: underlyingAssetAddress: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeUnderlyingAssetAddress())
	if err != nil {
		return nil, fmt.Errorf("aavev3: underlyingAssetAddress: %w", MapRevertError(err))
	}

	out, err := DecodeUnderlyingAssetAddress(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: underlyingAssetAddress: %w", err)
	}

	return out, nil
}

// ReserveTreasuryAddress returns the treasury of the aToken at req.Contract.
func (r *ATokenReader) ReserveTreasuryAddress(ctx context.Context, opts *bind.CallOptions, req *ATokenRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: reserveTreasuryAddress: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeReserveTreasuryAddress())
	if err != nil {
		return nil, fmt.Errorf("aavev3: reserveTreasuryAddress: %w", MapRevertError(err))
	}

	out, err := DecodeReserveTreasuryAddress(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: reserveTreasuryAddress: %w", err)
	}

	return out, nil
}

// Pool returns the Pool the aToken at req.Contract belongs to.
func (r *ATokenReader) Pool(ctx context.Context, opts *bind.CallOptions, req *ATokenRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: pool: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeProtocolPool())
	if err != nil {
		return nil, fmt.Errorf("aavev3: pool: %w", MapRevertError(err))
	}

	out, err := DecodeProtocolPool(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: pool: %w", err)
	}

	return out, nil
}

// GetIncentivesController returns the incentives controller of req.Contract, the zero address when none is set.
func (r *ATokenReader) GetIncentivesController(ctx context.Context, opts *bind.CallOptions, req *ATokenRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: getIncentivesController: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeGetIncentivesController())
	if err != nil {
		return nil, fmt.Errorf("aavev3: getIncentivesController: %w", MapRevertError(err))
	}

	out, err := DecodeGetIncentivesController(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getIncentivesController: %w", err)
	}

	return out, nil
}

// ScaledBalanceOf returns req.User's scaled balance, which BalanceOf multiplies by the normalized income, rounding half up before revision 9 (v3.5) and down from it.
func (r *ATokenReader) ScaledBalanceOf(ctx context.Context, opts *bind.CallOptions, req *ATokenUserRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: scaledBalanceOf: %w", err)
	}

	calldata, err := EncodeScaledBalanceOf(req.User)
	if err != nil {
		return nil, fmt.Errorf("aavev3: scaledBalanceOf: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev3: scaledBalanceOf: %w", MapRevertError(err))
	}

	out, err := DecodeScaledBalanceOf(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: scaledBalanceOf: %w", err)
	}

	return out, nil
}

// GetScaledUserBalanceAndSupply returns req.User's scaled balance and the scaled total supply in one call.
func (r *ATokenReader) GetScaledUserBalanceAndSupply(ctx context.Context, opts *bind.CallOptions, req *ATokenUserRequest) (*ScaledUserBalanceAndSupply, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: getScaledUserBalanceAndSupply: %w", err)
	}

	calldata, err := EncodeGetScaledUserBalanceAndSupply(req.User)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getScaledUserBalanceAndSupply: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getScaledUserBalanceAndSupply: %w", MapRevertError(err))
	}

	out, err := DecodeGetScaledUserBalanceAndSupply(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getScaledUserBalanceAndSupply: %w", err)
	}

	return out, nil
}

// ScaledTotalSupply returns the scaled total supply of req.Contract.
func (r *ATokenReader) ScaledTotalSupply(ctx context.Context, opts *bind.CallOptions, req *ATokenRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: scaledTotalSupply: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeScaledTotalSupply())
	if err != nil {
		return nil, fmt.Errorf("aavev3: scaledTotalSupply: %w", MapRevertError(err))
	}

	out, err := DecodeScaledTotalSupply(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: scaledTotalSupply: %w", err)
	}

	return out, nil
}

// GetPreviousIndex returns the liquidity index at req.User's last balance update, in RAY.
func (r *ATokenReader) GetPreviousIndex(ctx context.Context, opts *bind.CallOptions, req *ATokenUserRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: getPreviousIndex: %w", err)
	}

	calldata, err := EncodeGetPreviousIndex(req.User)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getPreviousIndex: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getPreviousIndex: %w", MapRevertError(err))
	}

	out, err := DecodeGetPreviousIndex(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getPreviousIndex: %w", err)
	}

	return out, nil
}

// CallTransfer runs transfer(to, value) on the aToken via eth_call as the required opts.From with no value, and the reply must be one ABI bool word.
func (r *ATokenReader) CallTransfer(ctx context.Context, opts *bind.CallOptions, req *erc20.TransferRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("aavev3: callTransfer: %w", err)
	}
	if req.Contract.IsZero() {
		return false, fmt.Errorf("aavev3: callTransfer: %w: contract is the zero address", bind.ErrInvalidRequest)
	}
	if req.To.IsZero() {
		return false, fmt.Errorf("aavev3: callTransfer: %w: to is the zero address", bind.ErrInvalidRequest)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return false, fmt.Errorf("aavev3: callTransfer: %w: opts.From is unset, and the aToken would simulate for the zero address", bind.ErrInvalidRequest)
	}
	if !ops.BigIsZero(opts.Value) {
		return false, fmt.Errorf("aavev3: callTransfer: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := erc20.EncodeTransfer(req.To, req.Amount)
	if err != nil {
		return false, fmt.Errorf("aavev3: callTransfer: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("aavev3: callTransfer: %w", mapATokenRevertError(err))
	}
	if len(data) != 32 {
		return false, fmt.Errorf("aavev3: callTransfer: reply is %d bytes, want one 32-byte bool", len(data))
	}

	out, err := erc20.DecodeTransfer(data)
	if err != nil {
		return false, fmt.Errorf("aavev3: callTransfer: %w", err)
	}

	return out, nil
}

// CallApprove runs approve(spender, value) on the aToken via eth_call as the required opts.From with no value, and the reply must be one ABI bool word.
func (r *ATokenReader) CallApprove(ctx context.Context, opts *bind.CallOptions, req *erc20.ApproveRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("aavev3: callApprove: %w", err)
	}
	if req.Contract.IsZero() {
		return false, fmt.Errorf("aavev3: callApprove: %w: contract is the zero address", bind.ErrInvalidRequest)
	}
	if req.Spender.IsZero() {
		return false, fmt.Errorf("aavev3: callApprove: %w: spender is the zero address", bind.ErrInvalidRequest)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return false, fmt.Errorf("aavev3: callApprove: %w: opts.From is unset, and the aToken would simulate for the zero address", bind.ErrInvalidRequest)
	}
	if !ops.BigIsZero(opts.Value) {
		return false, fmt.Errorf("aavev3: callApprove: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := erc20.EncodeApprove(req.Spender, req.Amount)
	if err != nil {
		return false, fmt.Errorf("aavev3: callApprove: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("aavev3: callApprove: %w", mapATokenRevertError(err))
	}
	if len(data) != 32 {
		return false, fmt.Errorf("aavev3: callApprove: reply is %d bytes, want one 32-byte bool", len(data))
	}

	out, err := erc20.DecodeApprove(data)
	if err != nil {
		return false, fmt.Errorf("aavev3: callApprove: %w", err)
	}

	return out, nil
}

// CallTransferFrom runs transferFrom(from, to, value) on the aToken via eth_call as the required opts.From with no value, and the reply must be one ABI bool word.
func (r *ATokenReader) CallTransferFrom(ctx context.Context, opts *bind.CallOptions, req *erc20.TransferFromRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("aavev3: callTransferFrom: %w", err)
	}
	if req.Contract.IsZero() {
		return false, fmt.Errorf("aavev3: callTransferFrom: %w: contract is the zero address", bind.ErrInvalidRequest)
	}
	if req.From.IsZero() {
		return false, fmt.Errorf("aavev3: callTransferFrom: %w: from is the zero address", bind.ErrInvalidRequest)
	}
	if req.To.IsZero() {
		return false, fmt.Errorf("aavev3: callTransferFrom: %w: to is the zero address", bind.ErrInvalidRequest)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return false, fmt.Errorf("aavev3: callTransferFrom: %w: opts.From is unset, and the aToken would simulate for the zero address", bind.ErrInvalidRequest)
	}
	if !ops.BigIsZero(opts.Value) {
		return false, fmt.Errorf("aavev3: callTransferFrom: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := erc20.EncodeTransferFrom(req.From, req.To, req.Amount)
	if err != nil {
		return false, fmt.Errorf("aavev3: callTransferFrom: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("aavev3: callTransferFrom: %w", mapATokenRevertError(err))
	}
	if len(data) != 32 {
		return false, fmt.Errorf("aavev3: callTransferFrom: reply is %d bytes, want one 32-byte bool", len(data))
	}

	out, err := erc20.DecodeTransferFrom(data)
	if err != nil {
		return false, fmt.Errorf("aavev3: callTransferFrom: %w", err)
	}

	return out, nil
}
