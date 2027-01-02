package gsm

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IGSMReader = (*GSMReader)(nil)

// IGSMReader is the GSM read surface: state, quotes and trade simulations.
type IGSMReader interface {
	GhoToken(ctx context.Context, opts *bind.CallOptions, req *GSMRequest) (*types.Address, error)
	UnderlyingAsset(ctx context.Context, opts *bind.CallOptions, req *GSMRequest) (*types.Address, error)
	PriceStrategy(ctx context.Context, opts *bind.CallOptions, req *GSMRequest) (*types.Address, error)
	Revision(ctx context.Context, opts *bind.CallOptions, req *GSMRequest) (*big.Int, error)
	DomainSeparator(ctx context.Context, opts *bind.CallOptions, req *GSMRequest) ([]byte, error)
	BuyAssetWithSigTypehash(ctx context.Context, opts *bind.CallOptions, req *GSMRequest) ([]byte, error)
	SellAssetWithSigTypehash(ctx context.Context, opts *bind.CallOptions, req *GSMRequest) ([]byte, error)
	CanSwap(ctx context.Context, opts *bind.CallOptions, req *GSMRequest) (bool, error)
	IsFrozen(ctx context.Context, opts *bind.CallOptions, req *GSMRequest) (bool, error)
	IsSeized(ctx context.Context, opts *bind.CallOptions, req *GSMRequest) (bool, error)
	AvailableLiquidity(ctx context.Context, opts *bind.CallOptions, req *GSMRequest) (*big.Int, error)
	AvailableUnderlyingExposure(ctx context.Context, opts *bind.CallOptions, req *GSMRequest) (*big.Int, error)
	ExposureCap(ctx context.Context, opts *bind.CallOptions, req *GSMRequest) (*big.Int, error)
	CurrentBacking(ctx context.Context, opts *bind.CallOptions, req *GSMRequest) (*Backing, error)
	FeeStrategy(ctx context.Context, opts *bind.CallOptions, req *GSMRequest) (*types.Address, error)
	GhoReserve(ctx context.Context, opts *bind.CallOptions, req *GSMRequest) (*types.Address, error)
	GhoTreasury(ctx context.Context, opts *bind.CallOptions, req *GSMRequest) (*types.Address, error)
	Limit(ctx context.Context, opts *bind.CallOptions, req *GSMRequest) (*big.Int, error)
	Used(ctx context.Context, opts *bind.CallOptions, req *GSMRequest) (*big.Int, error)
	AccruedFees(ctx context.Context, opts *bind.CallOptions, req *GSMRequest) (*big.Int, error)
	Nonces(ctx context.Context, opts *bind.CallOptions, req *NoncesRequest) (*big.Int, error)
	AssetAmountForBuyAsset(ctx context.Context, opts *bind.CallOptions, req *QuoteRequest) (*Quote, error)
	AssetAmountForSellAsset(ctx context.Context, opts *bind.CallOptions, req *QuoteRequest) (*Quote, error)
	GhoAmountForBuyAsset(ctx context.Context, opts *bind.CallOptions, req *QuoteRequest) (*Quote, error)
	GhoAmountForSellAsset(ctx context.Context, opts *bind.CallOptions, req *QuoteRequest) (*Quote, error)
	CallBuyAsset(ctx context.Context, opts *bind.CallOptions, req *SwapRequest) (*Swap, error)
	CallSellAsset(ctx context.Context, opts *bind.CallOptions, req *SwapRequest) (*Swap, error)
	CallBuyAssetWithSig(ctx context.Context, opts *bind.CallOptions, req *SwapWithSigRequest) (*Swap, error)
	CallSellAssetWithSig(ctx context.Context, opts *bind.CallOptions, req *SwapWithSigRequest) (*Swap, error)
}

// GSMReader implements IGSMReader over a Client.
type GSMReader struct {
	c rpc.Client
}

// NewGSMReader returns a GSMReader calling contracts via c.
func NewGSMReader(c rpc.Client) *GSMReader {
	return &GSMReader{
		c: c,
	}
}

// GhoToken returns GHO_TOKEN, the GHO the GSM mints and burns.
func (r *GSMReader) GhoToken(ctx context.Context, opts *bind.CallOptions, req *GSMRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("gsm: ghoToken: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeGhoToken())
	if err != nil {
		return nil, fmt.Errorf("gsm: ghoToken: %w", MapRevertError(err))
	}

	out, err := DecodeGhoToken(data)
	if err != nil {
		return nil, fmt.Errorf("gsm: ghoToken: %w", err)
	}

	return out, nil
}

// UnderlyingAsset returns UNDERLYING_ASSET, the ERC-4626 stata token the GSM trades.
func (r *GSMReader) UnderlyingAsset(ctx context.Context, opts *bind.CallOptions, req *GSMRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("gsm: underlyingAsset: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeUnderlyingAsset())
	if err != nil {
		return nil, fmt.Errorf("gsm: underlyingAsset: %w", MapRevertError(err))
	}

	out, err := DecodeUnderlyingAsset(data)
	if err != nil {
		return nil, fmt.Errorf("gsm: underlyingAsset: %w", err)
	}

	return out, nil
}

// PriceStrategy returns PRICE_STRATEGY, the contract pricing the underlying in GHO.
func (r *GSMReader) PriceStrategy(ctx context.Context, opts *bind.CallOptions, req *GSMRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("gsm: priceStrategy: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodePriceStrategy())
	if err != nil {
		return nil, fmt.Errorf("gsm: priceStrategy: %w", MapRevertError(err))
	}

	out, err := DecodePriceStrategy(data)
	if err != nil {
		return nil, fmt.Errorf("gsm: priceStrategy: %w", err)
	}

	return out, nil
}

// Revision returns GSM_REVISION, the implementation's initializer revision.
func (r *GSMReader) Revision(ctx context.Context, opts *bind.CallOptions, req *GSMRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("gsm: revision: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeRevision())
	if err != nil {
		return nil, fmt.Errorf("gsm: revision: %w", MapRevertError(err))
	}

	out, err := DecodeRevision(data)
	if err != nil {
		return nil, fmt.Errorf("gsm: revision: %w", err)
	}

	return out, nil
}

// DomainSeparator returns the EIP-712 domain hash of the WithSig trades.
func (r *GSMReader) DomainSeparator(ctx context.Context, opts *bind.CallOptions, req *GSMRequest) ([]byte, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("gsm: domainSeparator: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeDomainSeparator())
	if err != nil {
		return nil, fmt.Errorf("gsm: domainSeparator: %w", MapRevertError(err))
	}

	out, err := DecodeDomainSeparator(data)
	if err != nil {
		return nil, fmt.Errorf("gsm: domainSeparator: %w", err)
	}

	return out, nil
}

// BuyAssetWithSigTypehash returns BUY_ASSET_WITH_SIG_TYPEHASH.
func (r *GSMReader) BuyAssetWithSigTypehash(ctx context.Context, opts *bind.CallOptions, req *GSMRequest) ([]byte, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("gsm: buyAssetWithSigTypehash: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeBuyAssetWithSigTypehash())
	if err != nil {
		return nil, fmt.Errorf("gsm: buyAssetWithSigTypehash: %w", MapRevertError(err))
	}

	out, err := DecodeBuyAssetWithSigTypehash(data)
	if err != nil {
		return nil, fmt.Errorf("gsm: buyAssetWithSigTypehash: %w", err)
	}

	return out, nil
}

// SellAssetWithSigTypehash returns SELL_ASSET_WITH_SIG_TYPEHASH.
func (r *GSMReader) SellAssetWithSigTypehash(ctx context.Context, opts *bind.CallOptions, req *GSMRequest) ([]byte, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("gsm: sellAssetWithSigTypehash: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeSellAssetWithSigTypehash())
	if err != nil {
		return nil, fmt.Errorf("gsm: sellAssetWithSigTypehash: %w", MapRevertError(err))
	}

	out, err := DecodeSellAssetWithSigTypehash(data)
	if err != nil {
		return nil, fmt.Errorf("gsm: sellAssetWithSigTypehash: %w", err)
	}

	return out, nil
}

// CanSwap reports whether the GSM is neither frozen nor seized.
func (r *GSMReader) CanSwap(ctx context.Context, opts *bind.CallOptions, req *GSMRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("gsm: canSwap: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeCanSwap())
	if err != nil {
		return false, fmt.Errorf("gsm: canSwap: %w", MapRevertError(err))
	}

	out, err := DecodeCanSwap(data)
	if err != nil {
		return false, fmt.Errorf("gsm: canSwap: %w", err)
	}

	return out, nil
}

// IsFrozen reports whether a freezer has paused swaps.
func (r *GSMReader) IsFrozen(ctx context.Context, opts *bind.CallOptions, req *GSMRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("gsm: isFrozen: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeIsFrozen())
	if err != nil {
		return false, fmt.Errorf("gsm: isFrozen: %w", MapRevertError(err))
	}

	out, err := DecodeIsFrozen(data)
	if err != nil {
		return false, fmt.Errorf("gsm: isFrozen: %w", err)
	}

	return out, nil
}

// IsSeized reports whether a liquidator has seized the underlying for good.
func (r *GSMReader) IsSeized(ctx context.Context, opts *bind.CallOptions, req *GSMRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("gsm: isSeized: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeIsSeized())
	if err != nil {
		return false, fmt.Errorf("gsm: isSeized: %w", MapRevertError(err))
	}

	out, err := DecodeIsSeized(data)
	if err != nil {
		return false, fmt.Errorf("gsm: isSeized: %w", err)
	}

	return out, nil
}

// AvailableLiquidity returns the underlying a buy can take.
func (r *GSMReader) AvailableLiquidity(ctx context.Context, opts *bind.CallOptions, req *GSMRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("gsm: availableLiquidity: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeAvailableLiquidity())
	if err != nil {
		return nil, fmt.Errorf("gsm: availableLiquidity: %w", MapRevertError(err))
	}

	out, err := DecodeAvailableLiquidity(data)
	if err != nil {
		return nil, fmt.Errorf("gsm: availableLiquidity: %w", err)
	}

	return out, nil
}

// AvailableUnderlyingExposure returns the underlying a sell can still add under the exposure cap.
func (r *GSMReader) AvailableUnderlyingExposure(ctx context.Context, opts *bind.CallOptions, req *GSMRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("gsm: availableUnderlyingExposure: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeAvailableUnderlyingExposure())
	if err != nil {
		return nil, fmt.Errorf("gsm: availableUnderlyingExposure: %w", MapRevertError(err))
	}

	out, err := DecodeAvailableUnderlyingExposure(data)
	if err != nil {
		return nil, fmt.Errorf("gsm: availableUnderlyingExposure: %w", err)
	}

	return out, nil
}

// ExposureCap returns the most underlying the GSM may hold.
func (r *GSMReader) ExposureCap(ctx context.Context, opts *bind.CallOptions, req *GSMRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("gsm: exposureCap: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeExposureCap())
	if err != nil {
		return nil, fmt.Errorf("gsm: exposureCap: %w", MapRevertError(err))
	}

	out, err := DecodeExposureCap(data)
	if err != nil {
		return nil, fmt.Errorf("gsm: exposureCap: %w", err)
	}

	return out, nil
}

// CurrentBacking returns the GHO excess and deficit of the held underlying against the GHO drawn.
func (r *GSMReader) CurrentBacking(ctx context.Context, opts *bind.CallOptions, req *GSMRequest) (*Backing, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("gsm: currentBacking: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeCurrentBacking())
	if err != nil {
		return nil, fmt.Errorf("gsm: currentBacking: %w", MapRevertError(err))
	}

	out, err := DecodeCurrentBacking(data)
	if err != nil {
		return nil, fmt.Errorf("gsm: currentBacking: %w", err)
	}

	return out, nil
}

// FeeStrategy returns the fee strategy, the zero address when trades are fee-free.
func (r *GSMReader) FeeStrategy(ctx context.Context, opts *bind.CallOptions, req *GSMRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("gsm: feeStrategy: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeFeeStrategy())
	if err != nil {
		return nil, fmt.Errorf("gsm: feeStrategy: %w", MapRevertError(err))
	}

	out, err := DecodeFeeStrategy(data)
	if err != nil {
		return nil, fmt.Errorf("gsm: feeStrategy: %w", err)
	}

	return out, nil
}

// GhoReserve returns the reserve sells draw GHO from and buys return it to.
func (r *GSMReader) GhoReserve(ctx context.Context, opts *bind.CallOptions, req *GSMRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("gsm: ghoReserve: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeGhoReserve())
	if err != nil {
		return nil, fmt.Errorf("gsm: ghoReserve: %w", MapRevertError(err))
	}

	out, err := DecodeGhoReserve(data)
	if err != nil {
		return nil, fmt.Errorf("gsm: ghoReserve: %w", err)
	}

	return out, nil
}

// GhoTreasury returns where accrued fees go.
func (r *GSMReader) GhoTreasury(ctx context.Context, opts *bind.CallOptions, req *GSMRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("gsm: ghoTreasury: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeGhoTreasury())
	if err != nil {
		return nil, fmt.Errorf("gsm: ghoTreasury: %w", MapRevertError(err))
	}

	out, err := DecodeGhoTreasury(data)
	if err != nil {
		return nil, fmt.Errorf("gsm: ghoTreasury: %w", err)
	}

	return out, nil
}

// Limit returns the most GHO the reserve lets the GSM draw.
func (r *GSMReader) Limit(ctx context.Context, opts *bind.CallOptions, req *GSMRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("gsm: limit: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeLimit())
	if err != nil {
		return nil, fmt.Errorf("gsm: limit: %w", MapRevertError(err))
	}

	out, err := DecodeLimit(data)
	if err != nil {
		return nil, fmt.Errorf("gsm: limit: %w", err)
	}

	return out, nil
}

// Used returns the GHO the GSM has drawn from the reserve.
func (r *GSMReader) Used(ctx context.Context, opts *bind.CallOptions, req *GSMRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("gsm: used: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeUsed())
	if err != nil {
		return nil, fmt.Errorf("gsm: used: %w", MapRevertError(err))
	}

	out, err := DecodeUsed(data)
	if err != nil {
		return nil, fmt.Errorf("gsm: used: %w", err)
	}

	return out, nil
}

// AccruedFees returns the GHO fees not yet sent to the treasury.
func (r *GSMReader) AccruedFees(ctx context.Context, opts *bind.CallOptions, req *GSMRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("gsm: accruedFees: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeAccruedFees())
	if err != nil {
		return nil, fmt.Errorf("gsm: accruedFees: %w", MapRevertError(err))
	}

	out, err := DecodeAccruedFees(data)
	if err != nil {
		return nil, fmt.Errorf("gsm: accruedFees: %w", err)
	}

	return out, nil
}

// Nonces returns the next WithSig nonce of req.Owner.
func (r *GSMReader) Nonces(ctx context.Context, opts *bind.CallOptions, req *NoncesRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("gsm: nonces: %w", err)
	}

	calldata, err := EncodeNonces(req.Owner)
	if err != nil {
		return nil, fmt.Errorf("gsm: nonces: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("gsm: nonces: %w", MapRevertError(err))
	}

	out, err := DecodeNonces(data)
	if err != nil {
		return nil, fmt.Errorf("gsm: nonces: %w", err)
	}

	return out, nil
}

// AssetAmountForBuyAsset quotes a buy spending at most req.Amount GHO: the underlying it gets and the GHO it pays.
func (r *GSMReader) AssetAmountForBuyAsset(ctx context.Context, opts *bind.CallOptions, req *QuoteRequest) (*Quote, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("gsm: assetAmountForBuyAsset: %w", err)
	}

	calldata, err := EncodeAssetAmountForBuyAsset(req.Amount)
	if err != nil {
		return nil, fmt.Errorf("gsm: assetAmountForBuyAsset: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("gsm: assetAmountForBuyAsset: %w", MapRevertError(err))
	}

	out, err := DecodeAssetAmountForBuyAsset(data)
	if err != nil {
		return nil, fmt.Errorf("gsm: assetAmountForBuyAsset: %w", err)
	}

	return out, nil
}

// AssetAmountForSellAsset quotes a sell getting at least req.Amount GHO: the underlying it needs and the GHO it gets.
func (r *GSMReader) AssetAmountForSellAsset(ctx context.Context, opts *bind.CallOptions, req *QuoteRequest) (*Quote, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("gsm: assetAmountForSellAsset: %w", err)
	}

	calldata, err := EncodeAssetAmountForSellAsset(req.Amount)
	if err != nil {
		return nil, fmt.Errorf("gsm: assetAmountForSellAsset: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("gsm: assetAmountForSellAsset: %w", MapRevertError(err))
	}

	out, err := DecodeAssetAmountForSellAsset(data)
	if err != nil {
		return nil, fmt.Errorf("gsm: assetAmountForSellAsset: %w", err)
	}

	return out, nil
}

// GhoAmountForBuyAsset quotes buying at least req.Amount underlying: the GHO it pays, fee included.
func (r *GSMReader) GhoAmountForBuyAsset(ctx context.Context, opts *bind.CallOptions, req *QuoteRequest) (*Quote, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("gsm: ghoAmountForBuyAsset: %w", err)
	}

	calldata, err := EncodeGhoAmountForBuyAsset(req.Amount)
	if err != nil {
		return nil, fmt.Errorf("gsm: ghoAmountForBuyAsset: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("gsm: ghoAmountForBuyAsset: %w", MapRevertError(err))
	}

	out, err := DecodeGhoAmountForBuyAsset(data)
	if err != nil {
		return nil, fmt.Errorf("gsm: ghoAmountForBuyAsset: %w", err)
	}

	return out, nil
}

// GhoAmountForSellAsset quotes selling at most req.Amount underlying: the GHO it gets after the fee.
func (r *GSMReader) GhoAmountForSellAsset(ctx context.Context, opts *bind.CallOptions, req *QuoteRequest) (*Quote, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("gsm: ghoAmountForSellAsset: %w", err)
	}

	calldata, err := EncodeGhoAmountForSellAsset(req.Amount)
	if err != nil {
		return nil, fmt.Errorf("gsm: ghoAmountForSellAsset: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("gsm: ghoAmountForSellAsset: %w", MapRevertError(err))
	}

	out, err := DecodeGhoAmountForSellAsset(data)
	if err != nil {
		return nil, fmt.Errorf("gsm: ghoAmountForSellAsset: %w", err)
	}

	return out, nil
}

// CallBuyAsset simulates BuyAsset from opts.From and returns the underlying it would buy and the GHO it would pay.
func (r *GSMReader) CallBuyAsset(ctx context.Context, opts *bind.CallOptions, req *SwapRequest) (*Swap, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("gsm: callBuyAsset: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return nil, fmt.Errorf("gsm: callBuyAsset: %w: opts.From is unset, and the sender pays the trade", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("gsm: callBuyAsset: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeBuyAsset(req.Amount, req.Receiver)
	if err != nil {
		return nil, fmt.Errorf("gsm: callBuyAsset: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("gsm: callBuyAsset: %w", MapRevertError(err))
	}

	out, err := DecodeBuyAsset(data)
	if err != nil {
		return nil, fmt.Errorf("gsm: callBuyAsset: %w", err)
	}

	return out, nil
}

// CallSellAsset simulates SellAsset from opts.From and returns the underlying it would sell and the GHO it would get.
func (r *GSMReader) CallSellAsset(ctx context.Context, opts *bind.CallOptions, req *SwapRequest) (*Swap, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("gsm: callSellAsset: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return nil, fmt.Errorf("gsm: callSellAsset: %w: opts.From is unset, and the sender pays the trade", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("gsm: callSellAsset: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeSellAsset(req.Amount, req.Receiver)
	if err != nil {
		return nil, fmt.Errorf("gsm: callSellAsset: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("gsm: callSellAsset: %w", MapRevertError(err))
	}

	out, err := DecodeSellAsset(data)
	if err != nil {
		return nil, fmt.Errorf("gsm: callSellAsset: %w", err)
	}

	return out, nil
}

// CallBuyAssetWithSig simulates BuyAssetWithSig from any sender, since req.Originator pays the trade.
func (r *GSMReader) CallBuyAssetWithSig(ctx context.Context, opts *bind.CallOptions, req *SwapWithSigRequest) (*Swap, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("gsm: callBuyAssetWithSig: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("gsm: callBuyAssetWithSig: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeBuyAssetWithSig(req.Originator, req.Amount, req.Receiver, req.Deadline, req.Signature)
	if err != nil {
		return nil, fmt.Errorf("gsm: callBuyAssetWithSig: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("gsm: callBuyAssetWithSig: %w", MapRevertError(err))
	}

	out, err := DecodeBuyAssetWithSig(data)
	if err != nil {
		return nil, fmt.Errorf("gsm: callBuyAssetWithSig: %w", err)
	}

	return out, nil
}

// CallSellAssetWithSig simulates SellAssetWithSig from any sender, since req.Originator pays the trade.
func (r *GSMReader) CallSellAssetWithSig(ctx context.Context, opts *bind.CallOptions, req *SwapWithSigRequest) (*Swap, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("gsm: callSellAssetWithSig: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("gsm: callSellAssetWithSig: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeSellAssetWithSig(req.Originator, req.Amount, req.Receiver, req.Deadline, req.Signature)
	if err != nil {
		return nil, fmt.Errorf("gsm: callSellAssetWithSig: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("gsm: callSellAssetWithSig: %w", MapRevertError(err))
	}

	out, err := DecodeSellAssetWithSig(data)
	if err != nil {
		return nil, fmt.Errorf("gsm: callSellAssetWithSig: %w", err)
	}

	return out, nil
}
