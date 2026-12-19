package v3

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

// IWrappedTokenGateway mirrors aave-v3-origin's WrappedTokenGatewayV3 user surface; v3.0 testnet gateways with a rate mode argument are not supported.
type IWrappedTokenGateway interface {
	WETH(ctx context.Context, opts *bind.CallOptions, req *GatewayRequest) (*types.Address, error)
	Pool(ctx context.Context, opts *bind.CallOptions, req *GatewayRequest) (*types.Address, error)
	GetWETHAddress(ctx context.Context, opts *bind.CallOptions, req *GatewayRequest) (*types.Address, error)

	DepositETH(ctx context.Context, opts *bind.TransactOptions, req *DepositETHRequest) (core.Transaction, error)
	WithdrawETH(ctx context.Context, opts *bind.TransactOptions, req *WithdrawETHRequest) (core.Transaction, error)
	RepayETH(ctx context.Context, opts *bind.TransactOptions, req *RepayETHRequest) (core.Transaction, error)
	BorrowETH(ctx context.Context, opts *bind.TransactOptions, req *BorrowETHRequest) (core.Transaction, error)
	WithdrawETHWithPermit(ctx context.Context, opts *bind.TransactOptions, req *WithdrawETHWithPermitRequest) (core.Transaction, error)
}

var _ IWrappedTokenGateway = (*WrappedTokenGateway)(nil)

// WrappedTokenGateway calls any WrappedTokenGatewayV3 over a Client; the pool argument is always sent, since older gateways use it.
type WrappedTokenGateway struct {
	c rpc.Client
}

// NewWrappedTokenGateway returns a WrappedTokenGateway calling gateways via cli.
func NewWrappedTokenGateway(cli rpc.Client) *WrappedTokenGateway {
	return &WrappedTokenGateway{
		c: cli,
	}
}

// WETH returns the wrapped native token of the gateway at req.Contract; gateways before v3.2 lack it, so use GetWETHAddress there.
func (g *WrappedTokenGateway) WETH(ctx context.Context, opts *bind.CallOptions, req *GatewayRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: weth: %w", err)
	}

	data, err := bind.Call(ctx, g.c, opts, req.Contract, EncodeGatewayWETH())
	if err != nil {
		return nil, fmt.Errorf("aavev3: weth: %w", MapRevertError(err))
	}

	out, err := DecodeGatewayWETH(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: weth: %w", err)
	}

	return out, nil
}

// Pool returns the Pool the gateway at req.Contract is bound to; gateways that take the pool per call lack it.
func (g *WrappedTokenGateway) Pool(ctx context.Context, opts *bind.CallOptions, req *GatewayRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: pool: %w", err)
	}

	data, err := bind.Call(ctx, g.c, opts, req.Contract, EncodeProtocolPool())
	if err != nil {
		return nil, fmt.Errorf("aavev3: pool: %w", MapRevertError(err))
	}

	out, err := DecodeProtocolPool(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: pool: %w", err)
	}

	return out, nil
}

// GetWETHAddress returns the wrapped native token of the gateway at req.Contract; every gateway version has it.
func (g *WrappedTokenGateway) GetWETHAddress(ctx context.Context, opts *bind.CallOptions, req *GatewayRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: getWETHAddress: %w", err)
	}

	data, err := bind.Call(ctx, g.c, opts, req.Contract, EncodeGetWETHAddress())
	if err != nil {
		return nil, fmt.Errorf("aavev3: getWETHAddress: %w", MapRevertError(err))
	}

	out, err := DecodeGetWETHAddress(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getWETHAddress: %w", err)
	}

	return out, nil
}

// DepositETH sends depositETH on req.Contract with msg.value set to req.Amount, wrapping it and supplying it for req.OnBehalfOf; opts.Value must be nil.
func (g *WrappedTokenGateway) DepositETH(ctx context.Context, opts *bind.TransactOptions, req *DepositETHRequest) (core.Transaction, error) {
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
	signed, err := bind.Transact(ctx, g.c, &o, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev3: depositETH: %w", mapATokenRevertError(err))
	}

	return signed, nil
}

// WithdrawETH sends withdrawETH on req.Contract, pulling opts.Signer's aWETH, which needs an aToken allowance to the gateway, and paying req.To in native.
func (g *WrappedTokenGateway) WithdrawETH(ctx context.Context, opts *bind.TransactOptions, req *WithdrawETHRequest) (core.Transaction, error) {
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

	signed, err := bind.Transact(ctx, g.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev3: withdrawETH: %w", mapATokenRevertError(err))
	}

	return signed, nil
}

// RepayETH sends repayETH on req.Contract; opts.Value is required and must cover the smaller of req.Amount and the debt, and the gateway refunds the excess.
func (g *WrappedTokenGateway) RepayETH(ctx context.Context, opts *bind.TransactOptions, req *RepayETHRequest) (core.Transaction, error) {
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

	signed, err := bind.Transact(ctx, g.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev3: repayETH: %w", mapATokenRevertError(err))
	}

	return signed, nil
}

// BorrowETH sends borrowETH on req.Contract, borrowing for opts.Signer, who must first approveDelegation the WETH variable debt token to the gateway.
func (g *WrappedTokenGateway) BorrowETH(ctx context.Context, opts *bind.TransactOptions, req *BorrowETHRequest) (core.Transaction, error) {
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

	signed, err := bind.Transact(ctx, g.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev3: borrowETH: %w", mapATokenRevertError(err))
	}

	return signed, nil
}

// WithdrawETHWithPermit sends withdrawETHWithPermit on req.Contract; aave-v3-origin gateways ignore a failing permit and then need an existing aWETH allowance, older ones revert.
func (g *WrappedTokenGateway) WithdrawETHWithPermit(ctx context.Context, opts *bind.TransactOptions, req *WithdrawETHWithPermitRequest) (core.Transaction, error) {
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

	signed, err := bind.Transact(ctx, g.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev3: withdrawETHWithPermit: %w", mapATokenRevertError(err))
	}

	return signed, nil
}
