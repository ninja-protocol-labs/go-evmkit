package erc4626

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IERC4626Reader = (*ERC4626Reader)(nil)

// IERC4626Reader is the read surface of IERC4626.
type IERC4626Reader interface {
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
}

// ERC4626Reader implements IERC4626Reader over a Client.
type ERC4626Reader struct {
	c rpc.Client
}

// NewERC4626Reader returns an ERC4626Reader calling contracts via c.
func NewERC4626Reader(c rpc.Client) *ERC4626Reader {
	return &ERC4626Reader{
		c: c,
	}
}

// Asset returns req.Contract's underlying asset token.
func (r *ERC4626Reader) Asset(ctx context.Context, opts *bind.CallOptions, req *AssetRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc4626: asset: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeAsset())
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
func (r *ERC4626Reader) TotalAssets(ctx context.Context, opts *bind.CallOptions, req *TotalAssetsRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc4626: totalAssets: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeTotalAssets())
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
func (r *ERC4626Reader) ConvertToShares(ctx context.Context, opts *bind.CallOptions, req *ConvertToSharesRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc4626: convertToShares: %w", err)
	}

	calldata, err := EncodeConvertToShares(req.Assets)
	if err != nil {
		return nil, fmt.Errorf("erc4626: convertToShares: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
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
func (r *ERC4626Reader) ConvertToAssets(ctx context.Context, opts *bind.CallOptions, req *ConvertToAssetsRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc4626: convertToAssets: %w", err)
	}

	calldata, err := EncodeConvertToAssets(req.Shares)
	if err != nil {
		return nil, fmt.Errorf("erc4626: convertToAssets: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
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
func (r *ERC4626Reader) MaxDeposit(ctx context.Context, opts *bind.CallOptions, req *MaxDepositRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc4626: maxDeposit: %w", err)
	}

	calldata, err := EncodeMaxDeposit(req.Receiver)
	if err != nil {
		return nil, fmt.Errorf("erc4626: maxDeposit: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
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
func (r *ERC4626Reader) PreviewDeposit(ctx context.Context, opts *bind.CallOptions, req *PreviewDepositRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc4626: previewDeposit: %w", err)
	}

	calldata, err := EncodePreviewDeposit(req.Assets)
	if err != nil {
		return nil, fmt.Errorf("erc4626: previewDeposit: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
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
func (r *ERC4626Reader) MaxMint(ctx context.Context, opts *bind.CallOptions, req *MaxMintRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc4626: maxMint: %w", err)
	}

	calldata, err := EncodeMaxMint(req.Receiver)
	if err != nil {
		return nil, fmt.Errorf("erc4626: maxMint: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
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
func (r *ERC4626Reader) PreviewMint(ctx context.Context, opts *bind.CallOptions, req *PreviewMintRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc4626: previewMint: %w", err)
	}

	calldata, err := EncodePreviewMint(req.Shares)
	if err != nil {
		return nil, fmt.Errorf("erc4626: previewMint: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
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
func (r *ERC4626Reader) MaxWithdraw(ctx context.Context, opts *bind.CallOptions, req *MaxWithdrawRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc4626: maxWithdraw: %w", err)
	}

	calldata, err := EncodeMaxWithdraw(req.Owner)
	if err != nil {
		return nil, fmt.Errorf("erc4626: maxWithdraw: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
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
func (r *ERC4626Reader) PreviewWithdraw(ctx context.Context, opts *bind.CallOptions, req *PreviewWithdrawRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc4626: previewWithdraw: %w", err)
	}

	calldata, err := EncodePreviewWithdraw(req.Assets)
	if err != nil {
		return nil, fmt.Errorf("erc4626: previewWithdraw: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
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
func (r *ERC4626Reader) MaxRedeem(ctx context.Context, opts *bind.CallOptions, req *MaxRedeemRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc4626: maxRedeem: %w", err)
	}

	calldata, err := EncodeMaxRedeem(req.Owner)
	if err != nil {
		return nil, fmt.Errorf("erc4626: maxRedeem: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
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
func (r *ERC4626Reader) PreviewRedeem(ctx context.Context, opts *bind.CallOptions, req *PreviewRedeemRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc4626: previewRedeem: %w", err)
	}

	calldata, err := EncodePreviewRedeem(req.Shares)
	if err != nil {
		return nil, fmt.Errorf("erc4626: previewRedeem: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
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
func (r *ERC4626Reader) CallDeposit(ctx context.Context, opts *bind.CallOptions, req *DepositRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc4626: callDeposit: %w", err)
	}

	calldata, err := EncodeDeposit(req.Assets, req.Receiver)
	if err != nil {
		return nil, fmt.Errorf("erc4626: callDeposit: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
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
func (r *ERC4626Reader) CallMint(ctx context.Context, opts *bind.CallOptions, req *MintRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc4626: callMint: %w", err)
	}

	calldata, err := EncodeMint(req.Shares, req.Receiver)
	if err != nil {
		return nil, fmt.Errorf("erc4626: callMint: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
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
func (r *ERC4626Reader) CallWithdraw(ctx context.Context, opts *bind.CallOptions, req *WithdrawRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc4626: callWithdraw: %w", err)
	}

	calldata, err := EncodeWithdraw(req.Assets, req.Receiver, req.Owner)
	if err != nil {
		return nil, fmt.Errorf("erc4626: callWithdraw: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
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
func (r *ERC4626Reader) CallRedeem(ctx context.Context, opts *bind.CallOptions, req *RedeemRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc4626: callRedeem: %w", err)
	}

	calldata, err := EncodeRedeem(req.Shares, req.Receiver, req.Owner)
	if err != nil {
		return nil, fmt.Errorf("erc4626: callRedeem: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc4626: callRedeem: %w", MapRevertError(err))
	}

	out, err := DecodeRedeem(data)
	if err != nil {
		return nil, fmt.Errorf("erc4626: callRedeem: %w", err)
	}

	return out, nil
}
