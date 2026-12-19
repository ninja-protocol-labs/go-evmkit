package erc4626

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IERC4626Writer = (*ERC4626Writer)(nil)

// IERC4626Writer is the write surface of IERC4626.
type IERC4626Writer interface {
	Deposit(ctx context.Context, opts *bind.TransactOptions, req *DepositRequest) (core.Transaction, error)
	Mint(ctx context.Context, opts *bind.TransactOptions, req *MintRequest) (core.Transaction, error)
	Withdraw(ctx context.Context, opts *bind.TransactOptions, req *WithdrawRequest) (core.Transaction, error)
	Redeem(ctx context.Context, opts *bind.TransactOptions, req *RedeemRequest) (core.Transaction, error)
}

// ERC4626Writer implements IERC4626Writer over a Client.
type ERC4626Writer struct {
	c rpc.Client
}

// NewERC4626Writer returns an ERC4626Writer calling contracts via c.
func NewERC4626Writer(c rpc.Client) *ERC4626Writer {
	return &ERC4626Writer{
		c: c,
	}
}

// Deposit sends deposit(assets, receiver) on req.Contract, signed by opts.Signer, and vaults that pull assets with transferFrom (OpenZeppelin's) need an allowance of req.Assets first.
func (w *ERC4626Writer) Deposit(ctx context.Context, opts *bind.TransactOptions, req *DepositRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc4626: deposit: %w", err)
	}

	calldata, err := EncodeDeposit(req.Assets, req.Receiver)
	if err != nil {
		return nil, fmt.Errorf("erc4626: deposit: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("erc4626: deposit: %w", MapRevertError(err))
	}

	return signed, nil
}

// Mint sends mint(shares, receiver) on req.Contract, signed by opts.Signer, and transferFrom vaults need an allowance covering the cost, which PreviewMint quotes at the queried block.
func (w *ERC4626Writer) Mint(ctx context.Context, opts *bind.TransactOptions, req *MintRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc4626: mint: %w", err)
	}

	calldata, err := EncodeMint(req.Shares, req.Receiver)
	if err != nil {
		return nil, fmt.Errorf("erc4626: mint: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("erc4626: mint: %w", MapRevertError(err))
	}

	return signed, nil
}

// Withdraw sends withdraw(assets, receiver, owner) on req.Contract, signed by opts.Signer as owner or as a share spender.
func (w *ERC4626Writer) Withdraw(ctx context.Context, opts *bind.TransactOptions, req *WithdrawRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc4626: withdraw: %w", err)
	}

	calldata, err := EncodeWithdraw(req.Assets, req.Receiver, req.Owner)
	if err != nil {
		return nil, fmt.Errorf("erc4626: withdraw: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("erc4626: withdraw: %w", MapRevertError(err))
	}

	return signed, nil
}

// Redeem sends redeem(shares, receiver, owner) on req.Contract, signed by opts.Signer as owner or as a share spender.
func (w *ERC4626Writer) Redeem(ctx context.Context, opts *bind.TransactOptions, req *RedeemRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc4626: redeem: %w", err)
	}

	calldata, err := EncodeRedeem(req.Shares, req.Receiver, req.Owner)
	if err != nil {
		return nil, fmt.Errorf("erc4626: redeem: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("erc4626: redeem: %w", MapRevertError(err))
	}

	return signed, nil
}
