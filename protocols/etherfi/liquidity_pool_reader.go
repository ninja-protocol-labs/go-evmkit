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

var _ ILiquidityPoolReader = (*LiquidityPoolReader)(nil)

// ILiquidityPoolReader is the read surface of ILiquidityPool.
type ILiquidityPoolReader interface {
	GetTotalPooledEther(ctx context.Context, opts *bind.CallOptions, req *EtherFiRequest) (*big.Int, error)
	AmountForShare(ctx context.Context, opts *bind.CallOptions, req *AmountRequest) (*big.Int, error)
	SharesForAmount(ctx context.Context, opts *bind.CallOptions, req *AmountRequest) (*big.Int, error)
	SharesForWithdrawalAmount(ctx context.Context, opts *bind.CallOptions, req *AmountRequest) (*big.Int, error)
	GetTotalEtherClaimOf(ctx context.Context, opts *bind.CallOptions, req *AccountRequest) (*big.Int, error)
	MinWithdrawAmount(ctx context.Context, opts *bind.CallOptions, req *EtherFiRequest) (*big.Int, error)
	MaxWithdrawAmount(ctx context.Context, opts *bind.CallOptions, req *EtherFiRequest) (*big.Int, error)
	Paused(ctx context.Context, opts *bind.CallOptions, req *EtherFiRequest) (bool, error)
	EETH(ctx context.Context, opts *bind.CallOptions, req *EtherFiRequest) (*types.Address, error)
	WithdrawRequestNFT(ctx context.Context, opts *bind.CallOptions, req *EtherFiRequest) (*types.Address, error)
	CallDeposit(ctx context.Context, opts *bind.CallOptions, req *DepositRequest) (*big.Int, error)
	CallRequestWithdraw(ctx context.Context, opts *bind.CallOptions, req *RequestWithdrawRequest) (*big.Int, error)
	CallRequestWithdrawWithPermit(ctx context.Context, opts *bind.CallOptions, req *RequestWithdrawWithPermitRequest) (*big.Int, error)
}

// LiquidityPoolReader implements ILiquidityPoolReader over a Client.
type LiquidityPoolReader struct {
	c rpc.Client
}

// NewLiquidityPoolReader returns a LiquidityPoolReader calling contracts via c.
func NewLiquidityPoolReader(c rpc.Client) *LiquidityPoolReader {
	return &LiquidityPoolReader{
		c: c,
	}
}

// GetTotalPooledEther returns the ETH backing all eETH, in and out of the pool.
func (r *LiquidityPoolReader) GetTotalPooledEther(ctx context.Context, opts *bind.CallOptions, req *EtherFiRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("etherfi: getTotalPooledEther: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeGetTotalPooledEther())
	if err != nil {
		return nil, fmt.Errorf("etherfi: getTotalPooledEther: %w", MapRevertError(err))
	}

	out, err := DecodeGetTotalPooledEther(data)
	if err != nil {
		return nil, fmt.Errorf("etherfi: getTotalPooledEther: %w", err)
	}

	return out, nil
}

// AmountForShare returns the eETH, in wei, that req.Amount shares are worth; the weETH to eETH rate for 1e18.
func (r *LiquidityPoolReader) AmountForShare(ctx context.Context, opts *bind.CallOptions, req *AmountRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("etherfi: amountForShare: %w", err)
	}

	calldata, err := EncodeAmountForShare(req.Amount)
	if err != nil {
		return nil, fmt.Errorf("etherfi: amountForShare: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("etherfi: amountForShare: %w", MapRevertError(err))
	}

	out, err := DecodeAmountForShare(data)
	if err != nil {
		return nil, fmt.Errorf("etherfi: amountForShare: %w", err)
	}

	return out, nil
}

// SharesForAmount returns the shares req.Amount eETH is worth, which is also the weETH Wrap mints for it.
func (r *LiquidityPoolReader) SharesForAmount(ctx context.Context, opts *bind.CallOptions, req *AmountRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("etherfi: sharesForAmount: %w", err)
	}

	calldata, err := EncodeSharesForAmount(req.Amount)
	if err != nil {
		return nil, fmt.Errorf("etherfi: sharesForAmount: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("etherfi: sharesForAmount: %w", MapRevertError(err))
	}

	out, err := DecodeSharesForAmount(data)
	if err != nil {
		return nil, fmt.Errorf("etherfi: sharesForAmount: %w", err)
	}

	return out, nil
}

// SharesForWithdrawalAmount returns the shares burned to withdraw req.Amount eETH, rounded up.
func (r *LiquidityPoolReader) SharesForWithdrawalAmount(ctx context.Context, opts *bind.CallOptions, req *AmountRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("etherfi: sharesForWithdrawalAmount: %w", err)
	}

	calldata, err := EncodeSharesForWithdrawalAmount(req.Amount)
	if err != nil {
		return nil, fmt.Errorf("etherfi: sharesForWithdrawalAmount: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("etherfi: sharesForWithdrawalAmount: %w", MapRevertError(err))
	}

	out, err := DecodeSharesForWithdrawalAmount(data)
	if err != nil {
		return nil, fmt.Errorf("etherfi: sharesForWithdrawalAmount: %w", err)
	}

	return out, nil
}

// GetTotalEtherClaimOf returns the ETH req.Account's eETH shares are worth.
func (r *LiquidityPoolReader) GetTotalEtherClaimOf(ctx context.Context, opts *bind.CallOptions, req *AccountRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("etherfi: getTotalEtherClaimOf: %w", err)
	}

	calldata, err := EncodeGetTotalEtherClaimOf(req.Account)
	if err != nil {
		return nil, fmt.Errorf("etherfi: getTotalEtherClaimOf: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("etherfi: getTotalEtherClaimOf: %w", MapRevertError(err))
	}

	out, err := DecodeGetTotalEtherClaimOf(data)
	if err != nil {
		return nil, fmt.Errorf("etherfi: getTotalEtherClaimOf: %w", err)
	}

	return out, nil
}

// MinWithdrawAmount returns the smallest eETH amount RequestWithdraw accepts.
func (r *LiquidityPoolReader) MinWithdrawAmount(ctx context.Context, opts *bind.CallOptions, req *EtherFiRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("etherfi: minWithdrawAmount: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeMinWithdrawAmount())
	if err != nil {
		return nil, fmt.Errorf("etherfi: minWithdrawAmount: %w", MapRevertError(err))
	}

	out, err := DecodeMinWithdrawAmount(data)
	if err != nil {
		return nil, fmt.Errorf("etherfi: minWithdrawAmount: %w", err)
	}

	return out, nil
}

// MaxWithdrawAmount returns the largest eETH amount RequestWithdraw accepts.
func (r *LiquidityPoolReader) MaxWithdrawAmount(ctx context.Context, opts *bind.CallOptions, req *EtherFiRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("etherfi: maxWithdrawAmount: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeMaxWithdrawAmount())
	if err != nil {
		return nil, fmt.Errorf("etherfi: maxWithdrawAmount: %w", MapRevertError(err))
	}

	out, err := DecodeMaxWithdrawAmount(data)
	if err != nil {
		return nil, fmt.Errorf("etherfi: maxWithdrawAmount: %w", err)
	}

	return out, nil
}

// Paused reports whether the contract is paused, which blocks deposits, withdrawal requests and claims, and wrap or unwrap on weETH.
func (r *LiquidityPoolReader) Paused(ctx context.Context, opts *bind.CallOptions, req *EtherFiRequest) (bool, error) {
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

// EETH returns the eETH token the pool mints.
func (r *LiquidityPoolReader) EETH(ctx context.Context, opts *bind.CallOptions, req *EtherFiRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("etherfi: eETH: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeEETH())
	if err != nil {
		return nil, fmt.Errorf("etherfi: eETH: %w", MapRevertError(err))
	}

	out, err := DecodeEETH(data)
	if err != nil {
		return nil, fmt.Errorf("etherfi: eETH: %w", err)
	}

	return out, nil
}

// WithdrawRequestNFT returns the WithdrawRequestNFT that escrows requests and pays claims.
func (r *LiquidityPoolReader) WithdrawRequestNFT(ctx context.Context, opts *bind.CallOptions, req *EtherFiRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("etherfi: withdrawRequestNFT: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeWithdrawRequestNFT())
	if err != nil {
		return nil, fmt.Errorf("etherfi: withdrawRequestNFT: %w", MapRevertError(err))
	}

	out, err := DecodeWithdrawRequestNFT(data)
	if err != nil {
		return nil, fmt.Errorf("etherfi: withdrawRequestNFT: %w", err)
	}

	return out, nil
}

// CallDeposit simulates Deposit with msg.value set to req.Amount, so opts.Value must be nil, and returns the eETH shares it would mint to opts.From.
func (r *LiquidityPoolReader) CallDeposit(ctx context.Context, opts *bind.CallOptions, req *DepositRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("etherfi: callDeposit: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return nil, fmt.Errorf("etherfi: callDeposit: %w: opts.From is unset, and eETH would mint to the zero address", bind.ErrInvalidRequest)
	}

	if opts.Value != nil {
		return nil, fmt.Errorf("etherfi: callDeposit: %w: value must be nil, the request amount is sent", bind.ErrInvalidOptions)
	}

	calldata, err := encodeDepositRequest(req)
	if err != nil {
		return nil, fmt.Errorf("etherfi: callDeposit: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts.Clone().WithValue(req.Amount), req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("etherfi: callDeposit: %w", MapRevertError(err))
	}

	out, err := DecodeDeposit(data)
	if err != nil {
		return nil, fmt.Errorf("etherfi: callDeposit: %w", err)
	}

	return out, nil
}

// CallRequestWithdraw simulates RequestWithdraw from opts.From, which must have approved the pool for req.Amount eETH, and returns the request ID it would mint.
func (r *LiquidityPoolReader) CallRequestWithdraw(ctx context.Context, opts *bind.CallOptions, req *RequestWithdrawRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("etherfi: callRequestWithdraw: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return nil, fmt.Errorf("etherfi: callRequestWithdraw: %w: opts.From is unset, and the pool would pull the zero address's eETH", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("etherfi: callRequestWithdraw: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeRequestWithdraw(req.Recipient, req.Amount)
	if err != nil {
		return nil, fmt.Errorf("etherfi: callRequestWithdraw: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("etherfi: callRequestWithdraw: %w", MapRevertError(err))
	}

	out, err := DecodeRequestWithdraw(data)
	if err != nil {
		return nil, fmt.Errorf("etherfi: callRequestWithdraw: %w", err)
	}

	return out, nil
}

// CallRequestWithdrawWithPermit simulates RequestWithdrawWithPermit from opts.From and returns the request ID it would mint.
func (r *LiquidityPoolReader) CallRequestWithdrawWithPermit(ctx context.Context, opts *bind.CallOptions, req *RequestWithdrawWithPermitRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("etherfi: callRequestWithdrawWithPermit: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return nil, fmt.Errorf("etherfi: callRequestWithdrawWithPermit: %w: opts.From is unset, and the pool would pull the zero address's eETH", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("etherfi: callRequestWithdrawWithPermit: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeRequestWithdrawWithPermit(req.Recipient, req.Amount, req.Permit)
	if err != nil {
		return nil, fmt.Errorf("etherfi: callRequestWithdrawWithPermit: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("etherfi: callRequestWithdrawWithPermit: %w", MapRevertError(err))
	}

	out, err := DecodeRequestWithdraw(data)
	if err != nil {
		return nil, fmt.Errorf("etherfi: callRequestWithdrawWithPermit: %w", err)
	}

	return out, nil
}

// encodeDepositRequest returns deposit() calldata, or deposit(referral) when req.Referral is set.
func encodeDepositRequest(req *DepositRequest) ([]byte, error) {
	if req.Referral == nil {
		return EncodeDeposit(), nil
	}
	return EncodeDepositWithReferral(req.Referral)
}
