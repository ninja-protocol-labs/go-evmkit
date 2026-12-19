package v3

import (
	"context"
	"errors"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc2612"
)

// IAToken mirrors IAToken's user surface: ERC-20 and permit through erc2612, plus the scaled balance getters.
type IAToken interface {
	erc2612.IERC2612

	UnderlyingAssetAddress(ctx context.Context, opts *bind.CallOptions, req *ATokenRequest) (*types.Address, error)
	ReserveTreasuryAddress(ctx context.Context, opts *bind.CallOptions, req *ATokenRequest) (*types.Address, error)
	Pool(ctx context.Context, opts *bind.CallOptions, req *ATokenRequest) (*types.Address, error)
	GetIncentivesController(ctx context.Context, opts *bind.CallOptions, req *ATokenRequest) (*types.Address, error)
	ScaledBalanceOf(ctx context.Context, opts *bind.CallOptions, req *ATokenUserRequest) (*big.Int, error)
	GetScaledUserBalanceAndSupply(ctx context.Context, opts *bind.CallOptions, req *ATokenUserRequest) (*ScaledUserBalanceAndSupply, error)
	ScaledTotalSupply(ctx context.Context, opts *bind.CallOptions, req *ATokenRequest) (*big.Int, error)
	GetPreviousIndex(ctx context.Context, opts *bind.CallOptions, req *ATokenUserRequest) (*big.Int, error)
}

var _ IAToken = (*AToken)(nil)

// AToken calls any Aave V3 aToken over a Client; its permit domain is the token name, version "1", the chain and the aToken.
type AToken struct {
	*erc2612.ERC2612

	c rpc.Client
}

// NewAToken returns an AToken calling contracts via cli.
func NewAToken(cli rpc.Client) *AToken {
	return &AToken{
		ERC2612: erc2612.New(cli),
		c:       cli,
	}
}

// UnderlyingAssetAddress returns the underlying asset of the aToken at req.Contract.
func (t *AToken) UnderlyingAssetAddress(ctx context.Context, opts *bind.CallOptions, req *ATokenRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: underlyingAssetAddress: %w", err)
	}

	data, err := bind.Call(ctx, t.c, opts, req.Contract, EncodeUnderlyingAssetAddress())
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
func (t *AToken) ReserveTreasuryAddress(ctx context.Context, opts *bind.CallOptions, req *ATokenRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: reserveTreasuryAddress: %w", err)
	}

	data, err := bind.Call(ctx, t.c, opts, req.Contract, EncodeReserveTreasuryAddress())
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
func (t *AToken) Pool(ctx context.Context, opts *bind.CallOptions, req *ATokenRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: pool: %w", err)
	}

	data, err := bind.Call(ctx, t.c, opts, req.Contract, EncodeProtocolPool())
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
func (t *AToken) GetIncentivesController(ctx context.Context, opts *bind.CallOptions, req *ATokenRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: getIncentivesController: %w", err)
	}

	data, err := bind.Call(ctx, t.c, opts, req.Contract, EncodeGetIncentivesController())
	if err != nil {
		return nil, fmt.Errorf("aavev3: getIncentivesController: %w", MapRevertError(err))
	}

	out, err := DecodeGetIncentivesController(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getIncentivesController: %w", err)
	}

	return out, nil
}

// ScaledBalanceOf returns req.User's scaled balance; BalanceOf is it times the reserve's normalized income, rounded half up before revision 9 (v3.5) and down from it.
func (t *AToken) ScaledBalanceOf(ctx context.Context, opts *bind.CallOptions, req *ATokenUserRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: scaledBalanceOf: %w", err)
	}

	calldata, err := EncodeScaledBalanceOf(req.User)
	if err != nil {
		return nil, fmt.Errorf("aavev3: scaledBalanceOf: %w", err)
	}

	data, err := bind.Call(ctx, t.c, opts, req.Contract, calldata)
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
func (t *AToken) GetScaledUserBalanceAndSupply(ctx context.Context, opts *bind.CallOptions, req *ATokenUserRequest) (*ScaledUserBalanceAndSupply, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: getScaledUserBalanceAndSupply: %w", err)
	}

	calldata, err := EncodeGetScaledUserBalanceAndSupply(req.User)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getScaledUserBalanceAndSupply: %w", err)
	}

	data, err := bind.Call(ctx, t.c, opts, req.Contract, calldata)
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
func (t *AToken) ScaledTotalSupply(ctx context.Context, opts *bind.CallOptions, req *ATokenRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: scaledTotalSupply: %w", err)
	}

	data, err := bind.Call(ctx, t.c, opts, req.Contract, EncodeScaledTotalSupply())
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
func (t *AToken) GetPreviousIndex(ctx context.Context, opts *bind.CallOptions, req *ATokenUserRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: getPreviousIndex: %w", err)
	}

	calldata, err := EncodeGetPreviousIndex(req.User)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getPreviousIndex: %w", err)
	}

	data, err := bind.Call(ctx, t.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getPreviousIndex: %w", MapRevertError(err))
	}

	out, err := DecodeGetPreviousIndex(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getPreviousIndex: %w", err)
	}

	return out, nil
}

// CallTransfer runs transfer(to, value) on the aToken via eth_call as opts.From, which is required, with no value; the reply must be one ABI bool word.
func (t *AToken) CallTransfer(ctx context.Context, opts *bind.CallOptions, req *erc20.TransferRequest) (bool, error) {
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
	if opts.Value != nil && opts.Value.Sign() != 0 {
		return false, fmt.Errorf("aavev3: callTransfer: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := erc20.EncodeTransfer(req.To, req.Amount)
	if err != nil {
		return false, fmt.Errorf("aavev3: callTransfer: %w", err)
	}

	data, err := bind.Call(ctx, t.c, opts, req.Contract, calldata)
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

// CallApprove runs approve(spender, value) on the aToken via eth_call as opts.From, which is required, with no value; the reply must be one ABI bool word.
func (t *AToken) CallApprove(ctx context.Context, opts *bind.CallOptions, req *erc20.ApproveRequest) (bool, error) {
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
	if opts.Value != nil && opts.Value.Sign() != 0 {
		return false, fmt.Errorf("aavev3: callApprove: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := erc20.EncodeApprove(req.Spender, req.Amount)
	if err != nil {
		return false, fmt.Errorf("aavev3: callApprove: %w", err)
	}

	data, err := bind.Call(ctx, t.c, opts, req.Contract, calldata)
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

// CallTransferFrom runs transferFrom(from, to, value) on the aToken via eth_call as opts.From, which is required, with no value; the reply must be one ABI bool word.
func (t *AToken) CallTransferFrom(ctx context.Context, opts *bind.CallOptions, req *erc20.TransferFromRequest) (bool, error) {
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
	if opts.Value != nil && opts.Value.Sign() != 0 {
		return false, fmt.Errorf("aavev3: callTransferFrom: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := erc20.EncodeTransferFrom(req.From, req.To, req.Amount)
	if err != nil {
		return false, fmt.Errorf("aavev3: callTransferFrom: %w", err)
	}

	data, err := bind.Call(ctx, t.c, opts, req.Contract, calldata)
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

// Transfer sends transfer(to, value) on the aToken, signed by opts.Signer.
func (t *AToken) Transfer(ctx context.Context, opts *bind.TransactOptions, req *erc20.TransferRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: transfer: %w", err)
	}
	if req.Contract.IsZero() {
		return nil, fmt.Errorf("aavev3: transfer: %w: contract is the zero address", bind.ErrInvalidRequest)
	}
	if req.To.IsZero() {
		return nil, fmt.Errorf("aavev3: transfer: %w: to is the zero address", bind.ErrInvalidRequest)
	}
	if opts != nil && opts.Value != nil && opts.Value.Sign() != 0 {
		return nil, fmt.Errorf("aavev3: transfer: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := erc20.EncodeTransfer(req.To, req.Amount)
	if err != nil {
		return nil, fmt.Errorf("aavev3: transfer: %w", err)
	}

	signed, err := bind.Transact(ctx, t.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev3: transfer: %w", mapATokenRevertError(err))
	}

	return signed, nil
}

// Approve sends approve(spender, value) on the aToken, signed by opts.Signer.
func (t *AToken) Approve(ctx context.Context, opts *bind.TransactOptions, req *erc20.ApproveRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: approve: %w", err)
	}
	if req.Contract.IsZero() {
		return nil, fmt.Errorf("aavev3: approve: %w: contract is the zero address", bind.ErrInvalidRequest)
	}
	if req.Spender.IsZero() {
		return nil, fmt.Errorf("aavev3: approve: %w: spender is the zero address", bind.ErrInvalidRequest)
	}
	if opts != nil && opts.Value != nil && opts.Value.Sign() != 0 {
		return nil, fmt.Errorf("aavev3: approve: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := erc20.EncodeApprove(req.Spender, req.Amount)
	if err != nil {
		return nil, fmt.Errorf("aavev3: approve: %w", err)
	}

	signed, err := bind.Transact(ctx, t.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev3: approve: %w", mapATokenRevertError(err))
	}

	return signed, nil
}

// TransferFrom sends transferFrom(from, to, value) on the aToken, signed by opts.Signer as the spender.
func (t *AToken) TransferFrom(ctx context.Context, opts *bind.TransactOptions, req *erc20.TransferFromRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: transferFrom: %w", err)
	}
	if req.Contract.IsZero() {
		return nil, fmt.Errorf("aavev3: transferFrom: %w: contract is the zero address", bind.ErrInvalidRequest)
	}
	if req.From.IsZero() {
		return nil, fmt.Errorf("aavev3: transferFrom: %w: from is the zero address", bind.ErrInvalidRequest)
	}
	if req.To.IsZero() {
		return nil, fmt.Errorf("aavev3: transferFrom: %w: to is the zero address", bind.ErrInvalidRequest)
	}
	if opts != nil && opts.Value != nil && opts.Value.Sign() != 0 {
		return nil, fmt.Errorf("aavev3: transferFrom: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := erc20.EncodeTransferFrom(req.From, req.To, req.Amount)
	if err != nil {
		return nil, fmt.Errorf("aavev3: transferFrom: %w", err)
	}

	signed, err := bind.Transact(ctx, t.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev3: transferFrom: %w", mapATokenRevertError(err))
	}

	return signed, nil
}

// Permit sends permit(owner, spender, value, deadline, v, r, s) on the aToken, signed by opts.Signer.
func (t *AToken) Permit(ctx context.Context, opts *bind.TransactOptions, req *erc2612.PermitRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: permit: %w", err)
	}
	if req.Contract.IsZero() {
		return nil, fmt.Errorf("aavev3: permit: %w: contract is the zero address", bind.ErrInvalidRequest)
	}
	if req.Owner.IsZero() {
		return nil, fmt.Errorf("aavev3: permit: %w: owner is the zero address", bind.ErrInvalidRequest)
	}
	if req.Spender.IsZero() {
		return nil, fmt.Errorf("aavev3: permit: %w: spender is the zero address", bind.ErrInvalidRequest)
	}
	if opts != nil && opts.Value != nil && opts.Value.Sign() != 0 {
		return nil, fmt.Errorf("aavev3: permit: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := erc2612.EncodePermit(req.Owner, req.Spender, req.Amount, req.Deadline, req.Signature)
	if err != nil {
		return nil, fmt.Errorf("aavev3: permit: %w", err)
	}

	signed, err := bind.Transact(ctx, t.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev3: permit: %w", mapATokenRevertError(err))
	}

	return signed, nil
}

// mapATokenRevertError maps Aave errors first, then the OpenZeppelin ERC-20 errors newer aTokens revert with.
func mapATokenRevertError(err error) error {
	mapped := MapRevertError(err)
	if !errors.Is(mapped, ErrUnknown) {
		return mapped
	}
	if fallback := erc20.MapRevertError(err); !errors.Is(fallback, erc20.ErrUnknown) {
		return fallback
	}

	return mapped
}
