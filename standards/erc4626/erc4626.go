// Package erc4626 is a client for ERC-4626 tokenized vaults, mirroring IERC4626.sol; vault shares are ERC-20, so the
// ERC-20 surface is promoted from an embedded *erc20.ERC20.
package erc4626

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
)

// IERC4626 mirrors IERC4626.sol, embedding erc20 since ERC-4626 requires ERC-20 and its metadata.
type IERC4626 interface {
	erc20.IERC20Metadata

	Asset(ctx context.Context, opts *bind.CallOptions, req *AssetRequest) (*types.Address, error)
	TotalAssets(ctx context.Context, opts *bind.CallOptions, req *TotalAssetsRequest) (*big.Int, error)
	ConvertToShares(ctx context.Context, opts *bind.CallOptions, req *ConvertToSharesRequest) (*big.Int, error)
	ConvertToAssets(ctx context.Context, opts *bind.CallOptions, req *ConvertToAssetsRequest) (*big.Int, error)
	MaxDeposit(ctx context.Context, opts *bind.CallOptions, req *MaxDepositRequest) (*big.Int, error)
	PreviewDeposit(ctx context.Context, opts *bind.CallOptions, req *PreviewDepositRequest) (*big.Int, error)
	MaxMint(ctx context.Context, opts *bind.CallOptions, req *MaxMintRequest) (*big.Int, error)
	PreviewMint(ctx context.Context, opts *bind.CallOptions, req *PreviewMintRequest) (*big.Int, error)
	MaxWithdraw(ctx context.Context, opts *bind.CallOptions, req *MaxWithdrawRequest) (*big.Int, error)
	PreviewWithdraw(ctx context.Context, opts *bind.CallOptions, req *PreviewWithdrawRequest) (*big.Int, error)
	MaxRedeem(ctx context.Context, opts *bind.CallOptions, req *MaxRedeemRequest) (*big.Int, error)
	PreviewRedeem(ctx context.Context, opts *bind.CallOptions, req *PreviewRedeemRequest) (*big.Int, error)
	CallDeposit(ctx context.Context, opts *bind.CallOptions, req *DepositRequest) (*big.Int, error)
	CallMint(ctx context.Context, opts *bind.CallOptions, req *MintRequest) (*big.Int, error)
	CallWithdraw(ctx context.Context, opts *bind.CallOptions, req *WithdrawRequest) (*big.Int, error)
	CallRedeem(ctx context.Context, opts *bind.CallOptions, req *RedeemRequest) (*big.Int, error)

	Deposit(ctx context.Context, opts *bind.TransactOptions, req *DepositRequest) (core.Transaction, *types.Hash, error)
	Mint(ctx context.Context, opts *bind.TransactOptions, req *MintRequest) (core.Transaction, *types.Hash, error)
	Withdraw(ctx context.Context, opts *bind.TransactOptions, req *WithdrawRequest) (core.Transaction, *types.Hash, error)
	Redeem(ctx context.Context, opts *bind.TransactOptions, req *RedeemRequest) (core.Transaction, *types.Hash, error)
}

var _ IERC4626 = (*ERC4626)(nil)

// ERC4626 calls any ERC-4626 vault over a Client; ERC-20 share methods are promoted from the embedded *erc20.ERC20.
type ERC4626 struct {
	*erc20.ERC20

	c rpc.Client
}

// New returns an ERC4626 calling vaults via cli.
func New(cli rpc.Client) *ERC4626 {
	return &ERC4626{
		ERC20: erc20.New(cli),
		c:     cli,
	}
}

// Asset returns req.Contract's underlying asset token.
func (e *ERC4626) Asset(ctx context.Context, opts *bind.CallOptions, req *AssetRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc4626: asset: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, EncodeAsset())
	if err != nil {
		return nil, fmt.Errorf("erc4626: asset: %w", MapRevertError(err))
	}

	out, err := DecodeAsset(data)
	if err != nil {
		return nil, fmt.Errorf("erc4626: asset: %w", err)
	}

	return out, nil
}

// TotalAssets returns the underlying assets req.Contract manages.
func (e *ERC4626) TotalAssets(ctx context.Context, opts *bind.CallOptions, req *TotalAssetsRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc4626: totalAssets: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, EncodeTotalAssets())
	if err != nil {
		return nil, fmt.Errorf("erc4626: totalAssets: %w", MapRevertError(err))
	}

	out, err := DecodeTotalAssets(data)
	if err != nil {
		return nil, fmt.Errorf("erc4626: totalAssets: %w", err)
	}

	return out, nil
}

// ConvertToShares returns the shares req.Assets is worth at the current rate, ignoring fees and limits.
func (e *ERC4626) ConvertToShares(ctx context.Context, opts *bind.CallOptions, req *ConvertToSharesRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc4626: convertToShares: %w", err)
	}

	calldata, err := EncodeConvertToShares(req.Assets)
	if err != nil {
		return nil, fmt.Errorf("erc4626: convertToShares: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc4626: convertToShares: %w", MapRevertError(err))
	}

	out, err := DecodeConvertToShares(data)
	if err != nil {
		return nil, fmt.Errorf("erc4626: convertToShares: %w", err)
	}

	return out, nil
}

// ConvertToAssets returns the assets req.Shares is worth at the current rate, ignoring fees and limits.
func (e *ERC4626) ConvertToAssets(ctx context.Context, opts *bind.CallOptions, req *ConvertToAssetsRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc4626: convertToAssets: %w", err)
	}

	calldata, err := EncodeConvertToAssets(req.Shares)
	if err != nil {
		return nil, fmt.Errorf("erc4626: convertToAssets: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc4626: convertToAssets: %w", MapRevertError(err))
	}

	out, err := DecodeConvertToAssets(data)
	if err != nil {
		return nil, fmt.Errorf("erc4626: convertToAssets: %w", err)
	}

	return out, nil
}

// MaxDeposit returns the most assets req.Receiver can deposit now.
func (e *ERC4626) MaxDeposit(ctx context.Context, opts *bind.CallOptions, req *MaxDepositRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc4626: maxDeposit: %w", err)
	}

	calldata, err := EncodeMaxDeposit(req.Receiver)
	if err != nil {
		return nil, fmt.Errorf("erc4626: maxDeposit: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc4626: maxDeposit: %w", MapRevertError(err))
	}

	out, err := DecodeMaxDeposit(data)
	if err != nil {
		return nil, fmt.Errorf("erc4626: maxDeposit: %w", err)
	}

	return out, nil
}

// PreviewDeposit returns the shares a deposit of req.Assets would mint now (rounded down).
func (e *ERC4626) PreviewDeposit(ctx context.Context, opts *bind.CallOptions, req *PreviewDepositRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc4626: previewDeposit: %w", err)
	}

	calldata, err := EncodePreviewDeposit(req.Assets)
	if err != nil {
		return nil, fmt.Errorf("erc4626: previewDeposit: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc4626: previewDeposit: %w", MapRevertError(err))
	}

	out, err := DecodePreviewDeposit(data)
	if err != nil {
		return nil, fmt.Errorf("erc4626: previewDeposit: %w", err)
	}

	return out, nil
}

// MaxMint returns the most shares req.Receiver can mint now.
func (e *ERC4626) MaxMint(ctx context.Context, opts *bind.CallOptions, req *MaxMintRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc4626: maxMint: %w", err)
	}

	calldata, err := EncodeMaxMint(req.Receiver)
	if err != nil {
		return nil, fmt.Errorf("erc4626: maxMint: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc4626: maxMint: %w", MapRevertError(err))
	}

	out, err := DecodeMaxMint(data)
	if err != nil {
		return nil, fmt.Errorf("erc4626: maxMint: %w", err)
	}

	return out, nil
}

// PreviewMint returns the assets minting req.Shares would cost now (rounded up).
func (e *ERC4626) PreviewMint(ctx context.Context, opts *bind.CallOptions, req *PreviewMintRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc4626: previewMint: %w", err)
	}

	calldata, err := EncodePreviewMint(req.Shares)
	if err != nil {
		return nil, fmt.Errorf("erc4626: previewMint: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc4626: previewMint: %w", MapRevertError(err))
	}

	out, err := DecodePreviewMint(data)
	if err != nil {
		return nil, fmt.Errorf("erc4626: previewMint: %w", err)
	}

	return out, nil
}

// MaxWithdraw returns the most assets req.Owner can withdraw now.
func (e *ERC4626) MaxWithdraw(ctx context.Context, opts *bind.CallOptions, req *MaxWithdrawRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc4626: maxWithdraw: %w", err)
	}

	calldata, err := EncodeMaxWithdraw(req.Owner)
	if err != nil {
		return nil, fmt.Errorf("erc4626: maxWithdraw: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc4626: maxWithdraw: %w", MapRevertError(err))
	}

	out, err := DecodeMaxWithdraw(data)
	if err != nil {
		return nil, fmt.Errorf("erc4626: maxWithdraw: %w", err)
	}

	return out, nil
}

// PreviewWithdraw returns the shares withdrawing req.Assets would burn now (rounded up).
func (e *ERC4626) PreviewWithdraw(ctx context.Context, opts *bind.CallOptions, req *PreviewWithdrawRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc4626: previewWithdraw: %w", err)
	}

	calldata, err := EncodePreviewWithdraw(req.Assets)
	if err != nil {
		return nil, fmt.Errorf("erc4626: previewWithdraw: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc4626: previewWithdraw: %w", MapRevertError(err))
	}

	out, err := DecodePreviewWithdraw(data)
	if err != nil {
		return nil, fmt.Errorf("erc4626: previewWithdraw: %w", err)
	}

	return out, nil
}

// MaxRedeem returns the most shares req.Owner can redeem now.
func (e *ERC4626) MaxRedeem(ctx context.Context, opts *bind.CallOptions, req *MaxRedeemRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc4626: maxRedeem: %w", err)
	}

	calldata, err := EncodeMaxRedeem(req.Owner)
	if err != nil {
		return nil, fmt.Errorf("erc4626: maxRedeem: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc4626: maxRedeem: %w", MapRevertError(err))
	}

	out, err := DecodeMaxRedeem(data)
	if err != nil {
		return nil, fmt.Errorf("erc4626: maxRedeem: %w", err)
	}

	return out, nil
}

// PreviewRedeem returns the assets redeeming req.Shares would send now (rounded down).
func (e *ERC4626) PreviewRedeem(ctx context.Context, opts *bind.CallOptions, req *PreviewRedeemRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc4626: previewRedeem: %w", err)
	}

	calldata, err := EncodePreviewRedeem(req.Shares)
	if err != nil {
		return nil, fmt.Errorf("erc4626: previewRedeem: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc4626: previewRedeem: %w", MapRevertError(err))
	}

	out, err := DecodePreviewRedeem(data)
	if err != nil {
		return nil, fmt.Errorf("erc4626: previewRedeem: %w", err)
	}

	return out, nil
}

// CallDeposit runs deposit via eth_call as opts.From, returning the shares minted or the revert a real deposit would hit.
func (e *ERC4626) CallDeposit(ctx context.Context, opts *bind.CallOptions, req *DepositRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc4626: callDeposit: %w", err)
	}

	calldata, err := EncodeDeposit(req.Assets, req.Receiver)
	if err != nil {
		return nil, fmt.Errorf("erc4626: callDeposit: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc4626: callDeposit: %w", MapRevertError(err))
	}

	out, err := DecodeDeposit(data)
	if err != nil {
		return nil, fmt.Errorf("erc4626: callDeposit: %w", err)
	}

	return out, nil
}

// CallMint runs mint via eth_call as opts.From, returning the assets pulled or the revert a real mint would hit.
func (e *ERC4626) CallMint(ctx context.Context, opts *bind.CallOptions, req *MintRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc4626: callMint: %w", err)
	}

	calldata, err := EncodeMint(req.Shares, req.Receiver)
	if err != nil {
		return nil, fmt.Errorf("erc4626: callMint: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc4626: callMint: %w", MapRevertError(err))
	}

	out, err := DecodeMint(data)
	if err != nil {
		return nil, fmt.Errorf("erc4626: callMint: %w", err)
	}

	return out, nil
}

// CallWithdraw runs withdraw via eth_call as opts.From, returning the shares burned or the revert a real withdraw would hit.
func (e *ERC4626) CallWithdraw(ctx context.Context, opts *bind.CallOptions, req *WithdrawRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc4626: callWithdraw: %w", err)
	}

	calldata, err := EncodeWithdraw(req.Assets, req.Receiver, req.Owner)
	if err != nil {
		return nil, fmt.Errorf("erc4626: callWithdraw: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc4626: callWithdraw: %w", MapRevertError(err))
	}

	out, err := DecodeWithdraw(data)
	if err != nil {
		return nil, fmt.Errorf("erc4626: callWithdraw: %w", err)
	}

	return out, nil
}

// CallRedeem runs redeem via eth_call as opts.From, returning the assets sent or the revert a real redeem would hit.
func (e *ERC4626) CallRedeem(ctx context.Context, opts *bind.CallOptions, req *RedeemRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc4626: callRedeem: %w", err)
	}

	calldata, err := EncodeRedeem(req.Shares, req.Receiver, req.Owner)
	if err != nil {
		return nil, fmt.Errorf("erc4626: callRedeem: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc4626: callRedeem: %w", MapRevertError(err))
	}

	out, err := DecodeRedeem(data)
	if err != nil {
		return nil, fmt.Errorf("erc4626: callRedeem: %w", err)
	}

	return out, nil
}

// Deposit sends deposit(assets, receiver) on req.Contract, signed by opts.Signer; vaults that pull assets with transferFrom (OpenZeppelin's) need an allowance of req.Assets first.
func (e *ERC4626) Deposit(ctx context.Context, opts *bind.TransactOptions, req *DepositRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("erc4626: deposit: %w", err)
	}

	calldata, err := EncodeDeposit(req.Assets, req.Receiver)
	if err != nil {
		return nil, nil, fmt.Errorf("erc4626: deposit: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("erc4626: deposit: %w", MapRevertError(err))
	}

	return signed, hash, nil
}

// Mint sends mint(shares, receiver) on req.Contract, signed by opts.Signer; transferFrom vaults need an allowance covering the cost, which PreviewMint quotes at the queried block.
func (e *ERC4626) Mint(ctx context.Context, opts *bind.TransactOptions, req *MintRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("erc4626: mint: %w", err)
	}

	calldata, err := EncodeMint(req.Shares, req.Receiver)
	if err != nil {
		return nil, nil, fmt.Errorf("erc4626: mint: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("erc4626: mint: %w", MapRevertError(err))
	}

	return signed, hash, nil
}

// Withdraw sends withdraw(assets, receiver, owner) on req.Contract, signed by opts.Signer as owner or as a share spender.
func (e *ERC4626) Withdraw(ctx context.Context, opts *bind.TransactOptions, req *WithdrawRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("erc4626: withdraw: %w", err)
	}

	calldata, err := EncodeWithdraw(req.Assets, req.Receiver, req.Owner)
	if err != nil {
		return nil, nil, fmt.Errorf("erc4626: withdraw: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("erc4626: withdraw: %w", MapRevertError(err))
	}

	return signed, hash, nil
}

// Redeem sends redeem(shares, receiver, owner) on req.Contract, signed by opts.Signer as owner or as a share spender.
func (e *ERC4626) Redeem(ctx context.Context, opts *bind.TransactOptions, req *RedeemRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("erc4626: redeem: %w", err)
	}

	calldata, err := EncodeRedeem(req.Shares, req.Receiver, req.Owner)
	if err != nil {
		return nil, nil, fmt.Errorf("erc4626: redeem: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("erc4626: redeem: %w", MapRevertError(err))
	}

	return signed, hash, nil
}
