package gsm

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// Function signatures from Gsm4626 that users call, without the role-gated admin ones.
var (
	ghoTokenFn                    = abi.NewFunction("GHO_TOKEN", nil, abi.NewTypes(abi.Address))
	underlyingAssetFn             = abi.NewFunction("UNDERLYING_ASSET", nil, abi.NewTypes(abi.Address))
	priceStrategyFn               = abi.NewFunction("PRICE_STRATEGY", nil, abi.NewTypes(abi.Address))
	revisionFn                    = abi.NewFunction("GSM_REVISION", nil, abi.NewTypes(abi.Uint256))
	domainSeparatorFn             = abi.NewFunction("DOMAIN_SEPARATOR", nil, abi.NewTypes(abi.Bytes32))
	buyAssetWithSigTypehashFn     = abi.NewFunction("BUY_ASSET_WITH_SIG_TYPEHASH", nil, abi.NewTypes(abi.Bytes32))
	sellAssetWithSigTypehashFn    = abi.NewFunction("SELL_ASSET_WITH_SIG_TYPEHASH", nil, abi.NewTypes(abi.Bytes32))
	canSwapFn                     = abi.NewFunction("canSwap", nil, abi.NewTypes(abi.Bool))
	isFrozenFn                    = abi.NewFunction("getIsFrozen", nil, abi.NewTypes(abi.Bool))
	isSeizedFn                    = abi.NewFunction("getIsSeized", nil, abi.NewTypes(abi.Bool))
	availableLiquidityFn          = abi.NewFunction("getAvailableLiquidity", nil, abi.NewTypes(abi.Uint256))
	availableUnderlyingExposureFn = abi.NewFunction("getAvailableUnderlyingExposure", nil, abi.NewTypes(abi.Uint256))
	exposureCapFn                 = abi.NewFunction("getExposureCap", nil, abi.NewTypes(abi.Uint128))
	currentBackingFn              = abi.NewFunction("getCurrentBacking", nil, abi.NewTypes(abi.Uint256, abi.Uint256))
	feeStrategyFn                 = abi.NewFunction("getFeeStrategy", nil, abi.NewTypes(abi.Address))
	ghoReserveFn                  = abi.NewFunction("getGhoReserve", nil, abi.NewTypes(abi.Address))
	ghoTreasuryFn                 = abi.NewFunction("getGhoTreasury", nil, abi.NewTypes(abi.Address))
	limitFn                       = abi.NewFunction("getLimit", nil, abi.NewTypes(abi.Uint256))
	usedFn                        = abi.NewFunction("getUsed", nil, abi.NewTypes(abi.Uint256))
	accruedFeesFn                 = abi.NewFunction("getAccruedFees", nil, abi.NewTypes(abi.Uint256))
	noncesFn                      = abi.NewFunction("nonces", abi.NewTypes(abi.Address), abi.NewTypes(abi.Uint256))
	assetAmountForBuyAssetFn      = abi.NewFunction("getAssetAmountForBuyAsset", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256))
	assetAmountForSellAssetFn     = abi.NewFunction("getAssetAmountForSellAsset", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256))
	ghoAmountForBuyAssetFn        = abi.NewFunction("getGhoAmountForBuyAsset", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256))
	ghoAmountForSellAssetFn       = abi.NewFunction("getGhoAmountForSellAsset", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256))
	buyAssetFn                    = abi.NewFunction("buyAsset", abi.NewTypes(abi.Uint256, abi.Address), abi.NewTypes(abi.Uint256, abi.Uint256))
	sellAssetFn                   = abi.NewFunction("sellAsset", abi.NewTypes(abi.Uint256, abi.Address), abi.NewTypes(abi.Uint256, abi.Uint256))
	buyAssetWithSigFn             = abi.NewFunction("buyAssetWithSig", abi.NewTypes(abi.Address, abi.Uint256, abi.Address, abi.Uint256, abi.Bytes), abi.NewTypes(abi.Uint256, abi.Uint256))
	sellAssetWithSigFn            = abi.NewFunction("sellAssetWithSig", abi.NewTypes(abi.Address, abi.Uint256, abi.Address, abi.Uint256, abi.Bytes), abi.NewTypes(abi.Uint256, abi.Uint256))
)

// EncodeGhoToken returns the calldata for GHO_TOKEN().
func EncodeGhoToken() []byte {
	return ghoTokenFn.SelectorBytes()
}

// DecodeGhoToken decodes the return data of GHO_TOKEN, the GHO the GSM mints and burns.
func DecodeGhoToken(data []byte) (*types.Address, error) {
	out, err := ghoTokenFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("gsm: decodeGhoToken: %w", err)
	}
	return out, nil
}

// EncodeUnderlyingAsset returns the calldata for UNDERLYING_ASSET().
func EncodeUnderlyingAsset() []byte {
	return underlyingAssetFn.SelectorBytes()
}

// DecodeUnderlyingAsset decodes the return data of UNDERLYING_ASSET, the ERC-4626 stata token the GSM trades, not the stablecoin itself.
func DecodeUnderlyingAsset(data []byte) (*types.Address, error) {
	out, err := underlyingAssetFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("gsm: decodeUnderlyingAsset: %w", err)
	}
	return out, nil
}

// EncodePriceStrategy returns the calldata for PRICE_STRATEGY().
func EncodePriceStrategy() []byte {
	return priceStrategyFn.SelectorBytes()
}

// DecodePriceStrategy decodes the return data of PRICE_STRATEGY, the contract pricing the underlying in GHO.
func DecodePriceStrategy(data []byte) (*types.Address, error) {
	out, err := priceStrategyFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("gsm: decodePriceStrategy: %w", err)
	}
	return out, nil
}

// EncodeRevision returns the calldata for GSM_REVISION().
func EncodeRevision() []byte {
	return revisionFn.SelectorBytes()
}

// DecodeRevision decodes the return data of GSM_REVISION, the implementation's initializer revision.
func DecodeRevision(data []byte) (*big.Int, error) {
	out, err := revisionFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("gsm: decodeRevision: %w", err)
	}
	return out, nil
}

// EncodeDomainSeparator returns the calldata for DOMAIN_SEPARATOR().
func EncodeDomainSeparator() []byte {
	return domainSeparatorFn.SelectorBytes()
}

// DecodeDomainSeparator decodes the return data of DOMAIN_SEPARATOR, the EIP-712 domain hash of the WithSig trades.
func DecodeDomainSeparator(data []byte) ([]byte, error) {
	out, err := domainSeparatorFn.DecodeSingleReturn[[]byte](data)
	if err != nil {
		return nil, fmt.Errorf("gsm: decodeDomainSeparator: %w", err)
	}
	return out, nil
}

// EncodeBuyAssetWithSigTypehash returns the calldata for BUY_ASSET_WITH_SIG_TYPEHASH().
func EncodeBuyAssetWithSigTypehash() []byte {
	return buyAssetWithSigTypehashFn.SelectorBytes()
}

// DecodeBuyAssetWithSigTypehash decodes the return data of BUY_ASSET_WITH_SIG_TYPEHASH.
func DecodeBuyAssetWithSigTypehash(data []byte) ([]byte, error) {
	out, err := buyAssetWithSigTypehashFn.DecodeSingleReturn[[]byte](data)
	if err != nil {
		return nil, fmt.Errorf("gsm: decodeBuyAssetWithSigTypehash: %w", err)
	}
	return out, nil
}

// EncodeSellAssetWithSigTypehash returns the calldata for SELL_ASSET_WITH_SIG_TYPEHASH().
func EncodeSellAssetWithSigTypehash() []byte {
	return sellAssetWithSigTypehashFn.SelectorBytes()
}

// DecodeSellAssetWithSigTypehash decodes the return data of SELL_ASSET_WITH_SIG_TYPEHASH.
func DecodeSellAssetWithSigTypehash(data []byte) ([]byte, error) {
	out, err := sellAssetWithSigTypehashFn.DecodeSingleReturn[[]byte](data)
	if err != nil {
		return nil, fmt.Errorf("gsm: decodeSellAssetWithSigTypehash: %w", err)
	}
	return out, nil
}

// EncodeCanSwap returns the calldata for canSwap().
func EncodeCanSwap() []byte {
	return canSwapFn.SelectorBytes()
}

// DecodeCanSwap decodes the return data of canSwap, true when the GSM is neither frozen nor seized.
func DecodeCanSwap(data []byte) (bool, error) {
	out, err := canSwapFn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("gsm: decodeCanSwap: %w", err)
	}
	return out, nil
}

// EncodeIsFrozen returns the calldata for getIsFrozen().
func EncodeIsFrozen() []byte {
	return isFrozenFn.SelectorBytes()
}

// DecodeIsFrozen decodes the return data of getIsFrozen, true while a freezer has paused swaps.
func DecodeIsFrozen(data []byte) (bool, error) {
	out, err := isFrozenFn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("gsm: decodeIsFrozen: %w", err)
	}
	return out, nil
}

// EncodeIsSeized returns the calldata for getIsSeized().
func EncodeIsSeized() []byte {
	return isSeizedFn.SelectorBytes()
}

// DecodeIsSeized decodes the return data of getIsSeized, true once a liquidator has seized the underlying for good.
func DecodeIsSeized(data []byte) (bool, error) {
	out, err := isSeizedFn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("gsm: decodeIsSeized: %w", err)
	}
	return out, nil
}

// EncodeAvailableLiquidity returns the calldata for getAvailableLiquidity().
func EncodeAvailableLiquidity() []byte {
	return availableLiquidityFn.SelectorBytes()
}

// DecodeAvailableLiquidity decodes the return data of getAvailableLiquidity, the underlying a buy can take.
func DecodeAvailableLiquidity(data []byte) (*big.Int, error) {
	out, err := availableLiquidityFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("gsm: decodeAvailableLiquidity: %w", err)
	}
	return out, nil
}

// EncodeAvailableUnderlyingExposure returns the calldata for getAvailableUnderlyingExposure().
func EncodeAvailableUnderlyingExposure() []byte {
	return availableUnderlyingExposureFn.SelectorBytes()
}

// DecodeAvailableUnderlyingExposure decodes the return data of getAvailableUnderlyingExposure, the underlying a sell can still add under the cap.
func DecodeAvailableUnderlyingExposure(data []byte) (*big.Int, error) {
	out, err := availableUnderlyingExposureFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("gsm: decodeAvailableUnderlyingExposure: %w", err)
	}
	return out, nil
}

// EncodeExposureCap returns the calldata for getExposureCap().
func EncodeExposureCap() []byte {
	return exposureCapFn.SelectorBytes()
}

// DecodeExposureCap decodes the return data of getExposureCap, the most underlying the GSM may hold.
func DecodeExposureCap(data []byte) (*big.Int, error) {
	out, err := exposureCapFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("gsm: decodeExposureCap: %w", err)
	}
	return out, nil
}

// EncodeCurrentBacking returns the calldata for getCurrentBacking().
func EncodeCurrentBacking() []byte {
	return currentBackingFn.SelectorBytes()
}

// DecodeCurrentBacking decodes the return data of getCurrentBacking, the GHO excess and deficit of the held underlying against the GHO used.
func DecodeCurrentBacking(data []byte) (*Backing, error) {
	vals, err := currentBackingFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("gsm: decodeCurrentBacking: %w", err)
	}
	if len(vals) != 2 {
		return nil, fmt.Errorf("gsm: decodeCurrentBacking: %d values, not 2", len(vals))
	}
	excess, ok := vals[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("gsm: decodeCurrentBacking: unexpected decoded type for excess: %T", vals[0])
	}
	deficit, ok := vals[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("gsm: decodeCurrentBacking: unexpected decoded type for deficit: %T", vals[1])
	}
	return NewBacking(excess, deficit), nil
}

// EncodeFeeStrategy returns the calldata for getFeeStrategy().
func EncodeFeeStrategy() []byte {
	return feeStrategyFn.SelectorBytes()
}

// DecodeFeeStrategy decodes the return data of getFeeStrategy, the zero address when trades are fee-free.
func DecodeFeeStrategy(data []byte) (*types.Address, error) {
	out, err := feeStrategyFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("gsm: decodeFeeStrategy: %w", err)
	}
	return out, nil
}

// EncodeGhoReserve returns the calldata for getGhoReserve().
func EncodeGhoReserve() []byte {
	return ghoReserveFn.SelectorBytes()
}

// DecodeGhoReserve decodes the return data of getGhoReserve, the reserve sells draw GHO from and buys return it to.
func DecodeGhoReserve(data []byte) (*types.Address, error) {
	out, err := ghoReserveFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("gsm: decodeGhoReserve: %w", err)
	}
	return out, nil
}

// EncodeGhoTreasury returns the calldata for getGhoTreasury().
func EncodeGhoTreasury() []byte {
	return ghoTreasuryFn.SelectorBytes()
}

// DecodeGhoTreasury decodes the return data of getGhoTreasury, where accrued fees go.
func DecodeGhoTreasury(data []byte) (*types.Address, error) {
	out, err := ghoTreasuryFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("gsm: decodeGhoTreasury: %w", err)
	}
	return out, nil
}

// EncodeLimit returns the calldata for getLimit().
func EncodeLimit() []byte {
	return limitFn.SelectorBytes()
}

// DecodeLimit decodes the return data of getLimit, the most GHO the reserve lets the GSM use.
func DecodeLimit(data []byte) (*big.Int, error) {
	out, err := limitFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("gsm: decodeLimit: %w", err)
	}
	return out, nil
}

// EncodeUsed returns the calldata for getUsed().
func EncodeUsed() []byte {
	return usedFn.SelectorBytes()
}

// DecodeUsed decodes the return data of getUsed, the GHO the GSM has drawn from the reserve.
func DecodeUsed(data []byte) (*big.Int, error) {
	out, err := usedFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("gsm: decodeUsed: %w", err)
	}
	return out, nil
}

// EncodeAccruedFees returns the calldata for getAccruedFees().
func EncodeAccruedFees() []byte {
	return accruedFeesFn.SelectorBytes()
}

// DecodeAccruedFees decodes the return data of getAccruedFees, the GHO fees not yet sent to the treasury.
func DecodeAccruedFees(data []byte) (*big.Int, error) {
	out, err := accruedFeesFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("gsm: decodeAccruedFees: %w", err)
	}
	return out, nil
}

// EncodeNonces returns the calldata for nonces(owner).
func EncodeNonces(owner *types.Address) ([]byte, error) {
	data, err := noncesFn.EncodeCall(owner)
	if err != nil {
		return nil, fmt.Errorf("gsm: encodeNonces: %w", err)
	}
	return data, nil
}

// DecodeNonces decodes the return data of nonces, the next WithSig nonce of the owner.
func DecodeNonces(data []byte) (*big.Int, error) {
	out, err := noncesFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("gsm: decodeNonces: %w", err)
	}
	return out, nil
}

// EncodeAssetAmountForBuyAsset returns the calldata for getAssetAmountForBuyAsset(maxGhoAmount).
func EncodeAssetAmountForBuyAsset(maxGhoAmount *big.Int) ([]byte, error) {
	data, err := assetAmountForBuyAssetFn.EncodeCall(maxGhoAmount)
	if err != nil {
		return nil, fmt.Errorf("gsm: encodeAssetAmountForBuyAsset: %w", err)
	}
	return data, nil
}

// DecodeAssetAmountForBuyAsset decodes the return data of getAssetAmountForBuyAsset.
func DecodeAssetAmountForBuyAsset(data []byte) (*Quote, error) {
	out, err := decodeQuote(assetAmountForBuyAssetFn, data)
	if err != nil {
		return nil, fmt.Errorf("gsm: decodeAssetAmountForBuyAsset: %w", err)
	}
	return out, nil
}

// EncodeAssetAmountForSellAsset returns the calldata for getAssetAmountForSellAsset(minGhoAmount).
func EncodeAssetAmountForSellAsset(minGhoAmount *big.Int) ([]byte, error) {
	data, err := assetAmountForSellAssetFn.EncodeCall(minGhoAmount)
	if err != nil {
		return nil, fmt.Errorf("gsm: encodeAssetAmountForSellAsset: %w", err)
	}
	return data, nil
}

// DecodeAssetAmountForSellAsset decodes the return data of getAssetAmountForSellAsset.
func DecodeAssetAmountForSellAsset(data []byte) (*Quote, error) {
	out, err := decodeQuote(assetAmountForSellAssetFn, data)
	if err != nil {
		return nil, fmt.Errorf("gsm: decodeAssetAmountForSellAsset: %w", err)
	}
	return out, nil
}

// EncodeGhoAmountForBuyAsset returns the calldata for getGhoAmountForBuyAsset(minAssetAmount).
func EncodeGhoAmountForBuyAsset(minAssetAmount *big.Int) ([]byte, error) {
	data, err := ghoAmountForBuyAssetFn.EncodeCall(minAssetAmount)
	if err != nil {
		return nil, fmt.Errorf("gsm: encodeGhoAmountForBuyAsset: %w", err)
	}
	return data, nil
}

// DecodeGhoAmountForBuyAsset decodes the return data of getGhoAmountForBuyAsset.
func DecodeGhoAmountForBuyAsset(data []byte) (*Quote, error) {
	out, err := decodeQuote(ghoAmountForBuyAssetFn, data)
	if err != nil {
		return nil, fmt.Errorf("gsm: decodeGhoAmountForBuyAsset: %w", err)
	}
	return out, nil
}

// EncodeGhoAmountForSellAsset returns the calldata for getGhoAmountForSellAsset(maxAssetAmount).
func EncodeGhoAmountForSellAsset(maxAssetAmount *big.Int) ([]byte, error) {
	data, err := ghoAmountForSellAssetFn.EncodeCall(maxAssetAmount)
	if err != nil {
		return nil, fmt.Errorf("gsm: encodeGhoAmountForSellAsset: %w", err)
	}
	return data, nil
}

// DecodeGhoAmountForSellAsset decodes the return data of getGhoAmountForSellAsset.
func DecodeGhoAmountForSellAsset(data []byte) (*Quote, error) {
	out, err := decodeQuote(ghoAmountForSellAssetFn, data)
	if err != nil {
		return nil, fmt.Errorf("gsm: decodeGhoAmountForSellAsset: %w", err)
	}
	return out, nil
}

// decodeQuote decodes the four uint256 every quote view returns.
func decodeQuote(fn *abi.Function, data []byte) (*Quote, error) {
	vals, err := fn.DecodeReturn(data)
	if err != nil {
		return nil, err
	}
	if len(vals) != 4 {
		return nil, fmt.Errorf("%d values, not 4", len(vals))
	}
	assetAmount, ok := vals[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("unexpected decoded type for assetAmount: %T", vals[0])
	}
	ghoAmount, ok := vals[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("unexpected decoded type for ghoAmount: %T", vals[1])
	}
	grossAmount, ok := vals[2].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("unexpected decoded type for grossAmount: %T", vals[2])
	}
	fee, ok := vals[3].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("unexpected decoded type for fee: %T", vals[3])
	}
	return NewQuote(assetAmount, ghoAmount, grossAmount, fee), nil
}

// EncodeBuyAsset returns the calldata for buyAsset(minAmount, receiver).
func EncodeBuyAsset(minAmount *big.Int, receiver *types.Address) ([]byte, error) {
	data, err := buyAssetFn.EncodeCall(minAmount, receiver)
	if err != nil {
		return nil, fmt.Errorf("gsm: encodeBuyAsset: %w", err)
	}
	return data, nil
}

// DecodeBuyAsset decodes the return data of buyAsset, the underlying bought and the GHO sold with the fee.
func DecodeBuyAsset(data []byte) (*Swap, error) {
	out, err := decodeSwap(buyAssetFn, data)
	if err != nil {
		return nil, fmt.Errorf("gsm: decodeBuyAsset: %w", err)
	}
	return out, nil
}

// EncodeSellAsset returns the calldata for sellAsset(maxAmount, receiver).
func EncodeSellAsset(maxAmount *big.Int, receiver *types.Address) ([]byte, error) {
	data, err := sellAssetFn.EncodeCall(maxAmount, receiver)
	if err != nil {
		return nil, fmt.Errorf("gsm: encodeSellAsset: %w", err)
	}
	return data, nil
}

// DecodeSellAsset decodes the return data of sellAsset, the underlying sold and the GHO bought after the fee.
func DecodeSellAsset(data []byte) (*Swap, error) {
	out, err := decodeSwap(sellAssetFn, data)
	if err != nil {
		return nil, fmt.Errorf("gsm: decodeSellAsset: %w", err)
	}
	return out, nil
}

// EncodeBuyAssetWithSig returns the calldata for buyAssetWithSig(originator, minAmount, receiver, deadline, signature), with the signature as r ∥ s ∥ v and v 27/28.
func EncodeBuyAssetWithSig(originator *types.Address, minAmount *big.Int, receiver *types.Address, deadline *big.Int, sig *types.Signature) ([]byte, error) {
	if sig == nil || sig.IsZero() {
		return nil, fmt.Errorf("gsm: encodeBuyAssetWithSig: signature is nil or empty")
	}
	data, err := buyAssetWithSigFn.EncodeCall(originator, minAmount, receiver, deadline, sig.LegacyBytes())
	if err != nil {
		return nil, fmt.Errorf("gsm: encodeBuyAssetWithSig: %w", err)
	}
	return data, nil
}

// DecodeBuyAssetWithSig decodes the return data of buyAssetWithSig.
func DecodeBuyAssetWithSig(data []byte) (*Swap, error) {
	out, err := decodeSwap(buyAssetWithSigFn, data)
	if err != nil {
		return nil, fmt.Errorf("gsm: decodeBuyAssetWithSig: %w", err)
	}
	return out, nil
}

// EncodeSellAssetWithSig returns the calldata for sellAssetWithSig(originator, maxAmount, receiver, deadline, signature), with the signature as r ∥ s ∥ v and v 27/28.
func EncodeSellAssetWithSig(originator *types.Address, maxAmount *big.Int, receiver *types.Address, deadline *big.Int, sig *types.Signature) ([]byte, error) {
	if sig == nil || sig.IsZero() {
		return nil, fmt.Errorf("gsm: encodeSellAssetWithSig: signature is nil or empty")
	}
	data, err := sellAssetWithSigFn.EncodeCall(originator, maxAmount, receiver, deadline, sig.LegacyBytes())
	if err != nil {
		return nil, fmt.Errorf("gsm: encodeSellAssetWithSig: %w", err)
	}
	return data, nil
}

// DecodeSellAssetWithSig decodes the return data of sellAssetWithSig.
func DecodeSellAssetWithSig(data []byte) (*Swap, error) {
	out, err := decodeSwap(sellAssetWithSigFn, data)
	if err != nil {
		return nil, fmt.Errorf("gsm: decodeSellAssetWithSig: %w", err)
	}
	return out, nil
}

// decodeSwap decodes the underlying and GHO amounts every trade returns.
func decodeSwap(fn *abi.Function, data []byte) (*Swap, error) {
	vals, err := fn.DecodeReturn(data)
	if err != nil {
		return nil, err
	}
	if len(vals) != 2 {
		return nil, fmt.Errorf("%d values, not 2", len(vals))
	}
	assetAmount, ok := vals[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("unexpected decoded type for assetAmount: %T", vals[0])
	}
	ghoAmount, ok := vals[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("unexpected decoded type for ghoAmount: %T", vals[1])
	}
	return NewSwap(assetAmount, ghoAmount), nil
}
