package erc7540

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc4626"
)

var _ IERC7540Writer = (*ERC7540Writer)(nil)

// IERC7540Writer is the write surface of IERC7540.
type IERC7540Writer interface {
	RequestDeposit(ctx context.Context, opts *bind.TransactOptions, req *RequestDepositRequest) (core.Transaction, error)
	RequestRedeem(ctx context.Context, opts *bind.TransactOptions, req *RequestRedeemRequest) (core.Transaction, error)
	SetOperator(ctx context.Context, opts *bind.TransactOptions, req *SetOperatorRequest) (core.Transaction, error)
	DepositWithController(ctx context.Context, opts *bind.TransactOptions, req *DepositWithControllerRequest) (core.Transaction, error)
	MintWithController(ctx context.Context, opts *bind.TransactOptions, req *MintWithControllerRequest) (core.Transaction, error)
	Deposit(ctx context.Context, opts *bind.TransactOptions, req *erc4626.DepositRequest) (core.Transaction, error)
	Mint(ctx context.Context, opts *bind.TransactOptions, req *erc4626.MintRequest) (core.Transaction, error)
	Withdraw(ctx context.Context, opts *bind.TransactOptions, req *erc4626.WithdrawRequest) (core.Transaction, error)
	Redeem(ctx context.Context, opts *bind.TransactOptions, req *erc4626.RedeemRequest) (core.Transaction, error)
}

// ERC7540Writer implements IERC7540Writer over a Client.
type ERC7540Writer struct {
	c rpc.Client
}

// NewERC7540Writer returns an ERC7540Writer calling contracts via c.
func NewERC7540Writer(c rpc.Client) *ERC7540Writer {
	return &ERC7540Writer{
		c: c,
	}
}

// RequestDeposit sends requestDeposit on req.Contract, signed by opts.Signer: moves req.Assets from req.Owner into a Pending deposit request for req.Controller, and returns the signed transaction; read the requestId from CallRequestDeposit before sending or from ExtractDepositRequests on the receipt.
func (w *ERC7540Writer) RequestDeposit(ctx context.Context, opts *bind.TransactOptions, req *RequestDepositRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc7540: requestDeposit: %w", err)
	}
	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("erc7540: requestDeposit: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeRequestDeposit(req.Assets, req.Controller, req.Owner)
	if err != nil {
		return nil, fmt.Errorf("erc7540: requestDeposit: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("erc7540: requestDeposit: %w", MapRevertError(err))
	}

	return signed, nil
}

// RequestRedeem sends requestRedeem on req.Contract, signed by opts.Signer: takes req.Shares from req.Owner into a Pending redeem request for req.Controller, and returns the signed transaction; read the requestId from CallRequestRedeem before sending or from ExtractRedeemRequests on the receipt.
func (w *ERC7540Writer) RequestRedeem(ctx context.Context, opts *bind.TransactOptions, req *RequestRedeemRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc7540: requestRedeem: %w", err)
	}
	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("erc7540: requestRedeem: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeRequestRedeem(req.Shares, req.Controller, req.Owner)
	if err != nil {
		return nil, fmt.Errorf("erc7540: requestRedeem: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("erc7540: requestRedeem: %w", MapRevertError(err))
	}

	return signed, nil
}

// SetOperator sends setOperator on req.Contract, signed by opts.Signer: grants or revokes req.Operator for the sender's requests.
func (w *ERC7540Writer) SetOperator(ctx context.Context, opts *bind.TransactOptions, req *SetOperatorRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc7540: setOperator: %w", err)
	}
	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("erc7540: setOperator: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeSetOperator(req.Operator, req.Approved)
	if err != nil {
		return nil, fmt.Errorf("erc7540: setOperator: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("erc7540: setOperator: %w", MapRevertError(err))
	}

	return signed, nil
}

// DepositWithController sends deposit on req.Contract, signed by opts.Signer: claims req.Assets of req.Controller's Claimable deposit as shares for req.Receiver (the ERC-7540 deposit overload).
func (w *ERC7540Writer) DepositWithController(ctx context.Context, opts *bind.TransactOptions, req *DepositWithControllerRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc7540: depositWithController: %w", err)
	}
	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("erc7540: depositWithController: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeDepositWithController(req.Assets, req.Receiver, req.Controller)
	if err != nil {
		return nil, fmt.Errorf("erc7540: depositWithController: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("erc7540: depositWithController: %w", MapRevertError(err))
	}

	return signed, nil
}

// MintWithController sends mint on req.Contract, signed by opts.Signer: claims exactly req.Shares from req.Controller's Claimable deposit for req.Receiver (the ERC-7540 mint overload).
func (w *ERC7540Writer) MintWithController(ctx context.Context, opts *bind.TransactOptions, req *MintWithControllerRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc7540: mintWithController: %w", err)
	}
	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("erc7540: mintWithController: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeMintWithController(req.Shares, req.Receiver, req.Controller)
	if err != nil {
		return nil, fmt.Errorf("erc7540: mintWithController: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("erc7540: mintWithController: %w", MapRevertError(err))
	}

	return signed, nil
}

// Deposit sends deposit(assets, receiver) on req.Contract, mapping ERC-7540 reverts, and on an async vault claims the signer's Claimable deposit.
func (w *ERC7540Writer) Deposit(ctx context.Context, opts *bind.TransactOptions, req *erc4626.DepositRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc7540: deposit: %w", err)
	}
	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("erc7540: deposit: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := erc4626.EncodeDeposit(req.Assets, req.Receiver)
	if err != nil {
		return nil, fmt.Errorf("erc7540: deposit: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("erc7540: deposit: %w", MapRevertError(err))
	}

	return signed, nil
}

// Mint sends mint(shares, receiver) on req.Contract, mapping ERC-7540 reverts, and on an async vault claims the signer's Claimable deposit.
func (w *ERC7540Writer) Mint(ctx context.Context, opts *bind.TransactOptions, req *erc4626.MintRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc7540: mint: %w", err)
	}
	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("erc7540: mint: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := erc4626.EncodeMint(req.Shares, req.Receiver)
	if err != nil {
		return nil, fmt.Errorf("erc7540: mint: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("erc7540: mint: %w", MapRevertError(err))
	}

	return signed, nil
}

// Withdraw sends withdraw(assets, receiver, owner) on req.Contract, mapping ERC-7540 reverts. On an async vault the signer must be the controller or its operator.
func (w *ERC7540Writer) Withdraw(ctx context.Context, opts *bind.TransactOptions, req *erc4626.WithdrawRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc7540: withdraw: %w", err)
	}
	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("erc7540: withdraw: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := erc4626.EncodeWithdraw(req.Assets, req.Receiver, req.Owner)
	if err != nil {
		return nil, fmt.Errorf("erc7540: withdraw: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("erc7540: withdraw: %w", MapRevertError(err))
	}

	return signed, nil
}

// Redeem sends redeem(shares, receiver, owner) on req.Contract, mapping ERC-7540 reverts. On an async vault the signer must be the controller or its operator.
func (w *ERC7540Writer) Redeem(ctx context.Context, opts *bind.TransactOptions, req *erc4626.RedeemRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc7540: redeem: %w", err)
	}
	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("erc7540: redeem: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := erc4626.EncodeRedeem(req.Shares, req.Receiver, req.Owner)
	if err != nil {
		return nil, fmt.Errorf("erc7540: redeem: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("erc7540: redeem: %w", MapRevertError(err))
	}

	return signed, nil
}
