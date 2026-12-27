package v4

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc4626"
)

var _ ITokenizationSpokeReader = (*TokenizationSpokeReader)(nil)

// ITokenizationSpokeReader is the TokenizationSpoke read surface beyond ERC-4626 and ERC-2612, plus eth_call simulations of its signed and permit deposits.
type ITokenizationSpokeReader interface {
	GetHub(ctx context.Context, opts *bind.CallOptions, req *TokenizationSpokeRequest) (*types.Address, error)
	GetAssetID(ctx context.Context, opts *bind.CallOptions, req *TokenizationSpokeRequest) (*big.Int, error)
	GetMaxAllowedSpokeCap(ctx context.Context, opts *bind.CallOptions, req *TokenizationSpokeRequest) (*big.Int, error)
	GetPermitNonceNamespace(ctx context.Context, opts *bind.CallOptions, req *TokenizationSpokeRequest) (*big.Int, error)
	GetPermitTypehash(ctx context.Context, opts *bind.CallOptions, req *TokenizationSpokeRequest) (*types.Hash, error)
	GetDepositTypehash(ctx context.Context, opts *bind.CallOptions, req *TokenizationSpokeRequest) (*types.Hash, error)
	GetMintTypehash(ctx context.Context, opts *bind.CallOptions, req *TokenizationSpokeRequest) (*types.Hash, error)
	GetWithdrawTypehash(ctx context.Context, opts *bind.CallOptions, req *TokenizationSpokeRequest) (*types.Hash, error)
	GetRedeemTypehash(ctx context.Context, opts *bind.CallOptions, req *TokenizationSpokeRequest) (*types.Hash, error)
	GetNonces(ctx context.Context, opts *bind.CallOptions, req *KeyedNonceRequest) (*big.Int, error)
	CallDepositWithSig(ctx context.Context, opts *bind.CallOptions, req *TokenizedDepositWithSigRequest) (*big.Int, error)
	CallMintWithSig(ctx context.Context, opts *bind.CallOptions, req *TokenizedMintWithSigRequest) (*big.Int, error)
	CallWithdrawWithSig(ctx context.Context, opts *bind.CallOptions, req *TokenizedWithdrawWithSigRequest) (*big.Int, error)
	CallRedeemWithSig(ctx context.Context, opts *bind.CallOptions, req *TokenizedRedeemWithSigRequest) (*big.Int, error)
	CallDepositWithPermit(ctx context.Context, opts *bind.CallOptions, req *DepositWithPermitRequest) (*big.Int, error)
	CallDeposit(ctx context.Context, opts *bind.CallOptions, req *erc4626.DepositRequest) (*big.Int, error)
	CallMint(ctx context.Context, opts *bind.CallOptions, req *erc4626.MintRequest) (*big.Int, error)
	CallWithdraw(ctx context.Context, opts *bind.CallOptions, req *erc4626.WithdrawRequest) (*big.Int, error)
	CallRedeem(ctx context.Context, opts *bind.CallOptions, req *erc4626.RedeemRequest) (*big.Int, error)
}

// TokenizationSpokeReader reads an Aave V4 TokenizationSpoke over a Client.
type TokenizationSpokeReader struct {
	c rpc.Client
}

func NewTokenizationSpokeReader(c rpc.Client) *TokenizationSpokeReader {
	return &TokenizationSpokeReader{
		c: c,
	}
}

// GetHub returns the Hub req.Contract supplies its asset to.
func (r *TokenizationSpokeReader) GetHub(ctx context.Context, opts *bind.CallOptions, req *TokenizationSpokeRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: hub: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeTokenizationHub())
	if err != nil {
		return nil, fmt.Errorf("aavev4: hub: %w", MapRevertError(err))
	}

	out, err := DecodeTokenizationHub(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: hub: %w", err)
	}

	return out, nil
}

// GetAssetID returns the Hub asset id of req.Contract's asset.
func (r *TokenizationSpokeReader) GetAssetID(ctx context.Context, opts *bind.CallOptions, req *TokenizationSpokeRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: assetId: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeTokenizationAssetID())
	if err != nil {
		return nil, fmt.Errorf("aavev4: assetId: %w", MapRevertError(err))
	}

	out, err := DecodeTokenizationAssetID(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: assetId: %w", err)
	}

	return out, nil
}

// GetMaxAllowedSpokeCap returns the Hub add cap that means unlimited, which maxDeposit reports as the uint256 max.
func (r *TokenizationSpokeReader) GetMaxAllowedSpokeCap(ctx context.Context, opts *bind.CallOptions, req *TokenizationSpokeRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: maxAllowedSpokeCap: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeMaxAllowedSpokeCap())
	if err != nil {
		return nil, fmt.Errorf("aavev4: maxAllowedSpokeCap: %w", MapRevertError(err))
	}

	out, err := DecodeMaxAllowedSpokeCap(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: maxAllowedSpokeCap: %w", err)
	}

	return out, nil
}

// GetPermitNonceNamespace returns the nonce key share permits consume, which nonces(owner) reads.
func (r *TokenizationSpokeReader) GetPermitNonceNamespace(ctx context.Context, opts *bind.CallOptions, req *TokenizationSpokeRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: permitNonceNamespace: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodePermitNonceNamespace())
	if err != nil {
		return nil, fmt.Errorf("aavev4: permitNonceNamespace: %w", MapRevertError(err))
	}

	out, err := DecodePermitNonceNamespace(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: permitNonceNamespace: %w", err)
	}

	return out, nil
}

// GetPermitTypehash returns PERMIT_TYPEHASH, the standard ERC-2612 typehash of share permits.
func (r *TokenizationSpokeReader) GetPermitTypehash(ctx context.Context, opts *bind.CallOptions, req *TokenizationSpokeRequest) (*types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: permitTypehash: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodePermitTypehash())
	if err != nil {
		return nil, fmt.Errorf("aavev4: permitTypehash: %w", MapRevertError(err))
	}

	out, err := DecodeTypehash(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: permitTypehash: %w", err)
	}

	return out, nil
}

// GetDepositTypehash returns DEPOSIT_TYPEHASH, the typehash of a signed TokenizedDeposit.
func (r *TokenizationSpokeReader) GetDepositTypehash(ctx context.Context, opts *bind.CallOptions, req *TokenizationSpokeRequest) (*types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: depositTypehash: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeDepositTypehash())
	if err != nil {
		return nil, fmt.Errorf("aavev4: depositTypehash: %w", MapRevertError(err))
	}

	out, err := DecodeTypehash(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: depositTypehash: %w", err)
	}

	return out, nil
}

// GetMintTypehash returns MINT_TYPEHASH, the typehash of a signed TokenizedMint.
func (r *TokenizationSpokeReader) GetMintTypehash(ctx context.Context, opts *bind.CallOptions, req *TokenizationSpokeRequest) (*types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: mintTypehash: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeMintTypehash())
	if err != nil {
		return nil, fmt.Errorf("aavev4: mintTypehash: %w", MapRevertError(err))
	}

	out, err := DecodeTypehash(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: mintTypehash: %w", err)
	}

	return out, nil
}

// GetWithdrawTypehash returns WITHDRAW_TYPEHASH, the typehash of a signed TokenizedWithdraw.
func (r *TokenizationSpokeReader) GetWithdrawTypehash(ctx context.Context, opts *bind.CallOptions, req *TokenizationSpokeRequest) (*types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: withdrawTypehash: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeWithdrawTypehash())
	if err != nil {
		return nil, fmt.Errorf("aavev4: withdrawTypehash: %w", MapRevertError(err))
	}

	out, err := DecodeTypehash(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: withdrawTypehash: %w", err)
	}

	return out, nil
}

// GetRedeemTypehash returns REDEEM_TYPEHASH, the typehash of a signed TokenizedRedeem.
func (r *TokenizationSpokeReader) GetRedeemTypehash(ctx context.Context, opts *bind.CallOptions, req *TokenizationSpokeRequest) (*types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: redeemTypehash: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeRedeemTypehash())
	if err != nil {
		return nil, fmt.Errorf("aavev4: redeemTypehash: %w", MapRevertError(err))
	}

	out, err := DecodeTypehash(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: redeemTypehash: %w", err)
	}

	return out, nil
}

// GetNonces returns req.Owner's next key-prefixed nonce under req.Key, the value to sign as an intent's Nonce, where key 0 is shared with share permits.
func (r *TokenizationSpokeReader) GetNonces(ctx context.Context, opts *bind.CallOptions, req *KeyedNonceRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: nonces: %w", err)
	}

	calldata, err := EncodeNonces(req.Owner, req.Key)
	if err != nil {
		return nil, fmt.Errorf("aavev4: nonces: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev4: nonces: %w", MapRevertError(err))
	}

	out, err := DecodeNonces(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: nonces: %w", err)
	}

	return out, nil
}

// CallDepositWithSig simulates depositWithSig and returns the shares it would mint.
func (r *TokenizationSpokeReader) CallDepositWithSig(ctx context.Context, opts *bind.CallOptions, req *TokenizedDepositWithSigRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: callDepositWithSig: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("aavev4: callDepositWithSig: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeTokenizedDepositWithSig(req.Params, req.Signature)
	if err != nil {
		return nil, fmt.Errorf("aavev4: callDepositWithSig: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev4: callDepositWithSig: %w", mapTokenizationRevertError(err))
	}

	out, err := DecodeTokenizedDepositWithSig(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: callDepositWithSig: %w", err)
	}

	return out, nil
}

// CallMintWithSig simulates mintWithSig and returns the assets it would pull.
func (r *TokenizationSpokeReader) CallMintWithSig(ctx context.Context, opts *bind.CallOptions, req *TokenizedMintWithSigRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: callMintWithSig: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("aavev4: callMintWithSig: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeTokenizedMintWithSig(req.Params, req.Signature)
	if err != nil {
		return nil, fmt.Errorf("aavev4: callMintWithSig: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev4: callMintWithSig: %w", mapTokenizationRevertError(err))
	}

	out, err := DecodeTokenizedMintWithSig(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: callMintWithSig: %w", err)
	}

	return out, nil
}

// CallWithdrawWithSig simulates withdrawWithSig and returns the shares it would burn.
func (r *TokenizationSpokeReader) CallWithdrawWithSig(ctx context.Context, opts *bind.CallOptions, req *TokenizedWithdrawWithSigRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: callWithdrawWithSig: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("aavev4: callWithdrawWithSig: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeTokenizedWithdrawWithSig(req.Params, req.Signature)
	if err != nil {
		return nil, fmt.Errorf("aavev4: callWithdrawWithSig: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev4: callWithdrawWithSig: %w", mapTokenizationRevertError(err))
	}

	out, err := DecodeTokenizedWithdrawWithSig(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: callWithdrawWithSig: %w", err)
	}

	return out, nil
}

// CallRedeemWithSig simulates redeemWithSig and returns the assets it would pay out.
func (r *TokenizationSpokeReader) CallRedeemWithSig(ctx context.Context, opts *bind.CallOptions, req *TokenizedRedeemWithSigRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: callRedeemWithSig: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("aavev4: callRedeemWithSig: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeTokenizedRedeemWithSig(req.Params, req.Signature)
	if err != nil {
		return nil, fmt.Errorf("aavev4: callRedeemWithSig: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev4: callRedeemWithSig: %w", mapTokenizationRevertError(err))
	}

	out, err := DecodeTokenizedRedeemWithSig(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: callRedeemWithSig: %w", err)
	}

	return out, nil
}

// CallDepositWithPermit simulates depositWithPermit from opts.From, which is required as the permit owner and depositor, and returns the shares it would mint.
func (r *TokenizationSpokeReader) CallDepositWithPermit(ctx context.Context, opts *bind.CallOptions, req *DepositWithPermitRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: callDepositWithPermit: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return nil, fmt.Errorf("aavev4: callDepositWithPermit: %w: opts.From is unset, and the TokenizationSpoke would simulate for the zero address", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("aavev4: callDepositWithPermit: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeDepositWithPermit(req.Assets, req.Receiver, req.Deadline, req.Signature)
	if err != nil {
		return nil, fmt.Errorf("aavev4: callDepositWithPermit: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev4: callDepositWithPermit: %w", mapTokenizationRevertError(err))
	}

	out, err := DecodeDepositWithPermit(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: callDepositWithPermit: %w", err)
	}

	return out, nil
}

// CallDeposit simulates deposit on req.Contract from opts.From, which is required and pays the assets, returning the shares it would mint.
func (r *TokenizationSpokeReader) CallDeposit(ctx context.Context, opts *bind.CallOptions, req *erc4626.DepositRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: callDeposit: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return nil, fmt.Errorf("aavev4: callDeposit: %w: opts.From is unset, and the TokenizationSpoke would simulate for the zero address", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("aavev4: callDeposit: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := erc4626.EncodeDeposit(req.Assets, req.Receiver)
	if err != nil {
		return nil, fmt.Errorf("aavev4: callDeposit: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev4: callDeposit: %w", mapTokenizationRevertError(err))
	}

	out, err := erc4626.DecodeDeposit(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: callDeposit: %w", err)
	}

	return out, nil
}

// CallMint simulates mint on req.Contract from opts.From, which is required and pays the assets, returning the assets it would pull.
func (r *TokenizationSpokeReader) CallMint(ctx context.Context, opts *bind.CallOptions, req *erc4626.MintRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: callMint: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return nil, fmt.Errorf("aavev4: callMint: %w: opts.From is unset, and the TokenizationSpoke would simulate for the zero address", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("aavev4: callMint: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := erc4626.EncodeMint(req.Shares, req.Receiver)
	if err != nil {
		return nil, fmt.Errorf("aavev4: callMint: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev4: callMint: %w", mapTokenizationRevertError(err))
	}

	out, err := erc4626.DecodeMint(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: callMint: %w", err)
	}

	return out, nil
}

// CallWithdraw simulates withdraw on req.Contract from opts.From, which is required as the owner or a share spender, returning the shares it would burn.
func (r *TokenizationSpokeReader) CallWithdraw(ctx context.Context, opts *bind.CallOptions, req *erc4626.WithdrawRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: callWithdraw: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return nil, fmt.Errorf("aavev4: callWithdraw: %w: opts.From is unset, and the TokenizationSpoke would simulate for the zero address", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("aavev4: callWithdraw: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := erc4626.EncodeWithdraw(req.Assets, req.Receiver, req.Owner)
	if err != nil {
		return nil, fmt.Errorf("aavev4: callWithdraw: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev4: callWithdraw: %w", mapTokenizationRevertError(err))
	}

	out, err := erc4626.DecodeWithdraw(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: callWithdraw: %w", err)
	}

	return out, nil
}

// CallRedeem simulates redeem on req.Contract from opts.From, which is required as the owner or a share spender, returning the assets it would send.
func (r *TokenizationSpokeReader) CallRedeem(ctx context.Context, opts *bind.CallOptions, req *erc4626.RedeemRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: callRedeem: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return nil, fmt.Errorf("aavev4: callRedeem: %w: opts.From is unset, and the TokenizationSpoke would simulate for the zero address", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("aavev4: callRedeem: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := erc4626.EncodeRedeem(req.Shares, req.Receiver, req.Owner)
	if err != nil {
		return nil, fmt.Errorf("aavev4: callRedeem: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev4: callRedeem: %w", mapTokenizationRevertError(err))
	}

	out, err := erc4626.DecodeRedeem(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: callRedeem: %w", err)
	}

	return out, nil
}
