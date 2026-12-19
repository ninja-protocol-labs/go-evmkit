package v3

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IWrappedTokenGatewayWriter = (*WrappedTokenGatewayWriter)(nil)

// IWrappedTokenGatewayWriter is the write surface of IWrappedTokenGateway.
type IWrappedTokenGatewayWriter interface {
	DepositETH(ctx context.Context, opts *bind.TransactOptions, req *DepositETHRequest) (core.Transaction, error)
	WithdrawETH(ctx context.Context, opts *bind.TransactOptions, req *WithdrawETHRequest) (core.Transaction, error)
	RepayETH(ctx context.Context, opts *bind.TransactOptions, req *RepayETHRequest) (core.Transaction, error)
	BorrowETH(ctx context.Context, opts *bind.TransactOptions, req *BorrowETHRequest) (core.Transaction, error)
	WithdrawETHWithPermit(ctx context.Context, opts *bind.TransactOptions, req *WithdrawETHWithPermitRequest) (core.Transaction, error)
}

// WrappedTokenGatewayWriter implements IWrappedTokenGatewayWriter over a Client.
type WrappedTokenGatewayWriter struct {
	c rpc.Client
}

// NewWrappedTokenGatewayWriter returns a WrappedTokenGatewayWriter calling contracts via c.
func NewWrappedTokenGatewayWriter(c rpc.Client) *WrappedTokenGatewayWriter {
	return &WrappedTokenGatewayWriter{
		c: c,
	}
}

// DepositETH sends depositETH on req.Contract with msg.value set to req.Amount, wrapping and supplying it for req.OnBehalfOf, and opts.Value must be nil.
func (w *WrappedTokenGatewayWriter) DepositETH(ctx context.Context, opts *bind.TransactOptions, req *DepositETHRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: depositETH: %w", err)
	}

	if opts == nil {
		return nil, fmt.Errorf("aavev3: depositETH: %w: options are nil", bind.ErrInvalidOptions)
	}
	if opts.Value != nil {
		return nil, fmt.Errorf("aavev3: depositETH: %w: value must be nil, the request amount is sent", bind.ErrInvalidOptions)
	}

	calldata, err := EncodeDepositETH(req.Pool, req.OnBehalfOf, req.ReferralCode)
	if err != nil {
		return nil, fmt.Errorf("aavev3: depositETH: %w", err)
	}

	o := *opts
	o.Value = req.Amount
	signed, err := bind.Transact(ctx, w.c, &o, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev3: depositETH: %w", mapATokenRevertError(err))
	}

	return signed, nil
}

// WithdrawETH sends withdrawETH on req.Contract, pulling opts.Signer's aWETH, which needs an aToken allowance to the gateway, and paying req.To in native.
func (w *WrappedTokenGatewayWriter) WithdrawETH(ctx context.Context, opts *bind.TransactOptions, req *WithdrawETHRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: withdrawETH: %w", err)
	}

	if opts != nil && opts.Value != nil && opts.Value.Sign() != 0 {
		return nil, fmt.Errorf("aavev3: withdrawETH: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeWithdrawETH(req.Pool, req.Amount, req.To)
	if err != nil {
		return nil, fmt.Errorf("aavev3: withdrawETH: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev3: withdrawETH: %w", mapATokenRevertError(err))
	}

	return signed, nil
}

// RepayETH sends repayETH on req.Contract with the required opts.Value covering the smaller of req.Amount and the debt, and the gateway refunds the excess.
func (w *WrappedTokenGatewayWriter) RepayETH(ctx context.Context, opts *bind.TransactOptions, req *RepayETHRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: repayETH: %w", err)
	}

	if opts == nil || opts.Value == nil || opts.Value.Sign() <= 0 {
		return nil, fmt.Errorf("aavev3: repayETH: %w: value must be positive, it pays the debt", bind.ErrInvalidOptions)
	}
	if opts.Value.BitLen() > 256 {
		return nil, fmt.Errorf("aavev3: repayETH: %w: value exceeds uint256", bind.ErrInvalidOptions)
	}

	calldata, err := EncodeRepayETH(req.Pool, req.Amount, req.OnBehalfOf)
	if err != nil {
		return nil, fmt.Errorf("aavev3: repayETH: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev3: repayETH: %w", mapATokenRevertError(err))
	}

	return signed, nil
}

// BorrowETH sends borrowETH on req.Contract, borrowing for opts.Signer, who must first approveDelegation the WETH variable debt token to the gateway.
func (w *WrappedTokenGatewayWriter) BorrowETH(ctx context.Context, opts *bind.TransactOptions, req *BorrowETHRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: borrowETH: %w", err)
	}

	if opts != nil && opts.Value != nil && opts.Value.Sign() != 0 {
		return nil, fmt.Errorf("aavev3: borrowETH: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeBorrowETH(req.Pool, req.Amount, req.ReferralCode)
	if err != nil {
		return nil, fmt.Errorf("aavev3: borrowETH: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev3: borrowETH: %w", mapATokenRevertError(err))
	}

	return signed, nil
}

// WithdrawETHWithPermit sends withdrawETHWithPermit on req.Contract, where aave-v3-origin gateways ignore a failing permit and need an existing aWETH allowance, while older ones revert.
func (w *WrappedTokenGatewayWriter) WithdrawETHWithPermit(ctx context.Context, opts *bind.TransactOptions, req *WithdrawETHWithPermitRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: withdrawETHWithPermit: %w", err)
	}

	if opts != nil && opts.Value != nil && opts.Value.Sign() != 0 {
		return nil, fmt.Errorf("aavev3: withdrawETHWithPermit: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeWithdrawETHWithPermit(req.Pool, req.Amount, req.To, req.Deadline, req.Signature)
	if err != nil {
		return nil, fmt.Errorf("aavev3: withdrawETHWithPermit: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev3: withdrawETHWithPermit: %w", mapATokenRevertError(err))
	}

	return signed, nil
}
