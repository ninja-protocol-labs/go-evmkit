package v3

import (
	"bytes"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// Function signatures from IAaveOracle, where ADDRESSES_PROVIDER shares addressesProviderFn with the Pool.
var (
	baseCurrencyFn      = abi.NewFunction("BASE_CURRENCY", nil, abi.NewTypes(abi.Address))
	baseCurrencyUnitFn  = abi.NewFunction("BASE_CURRENCY_UNIT", nil, abi.NewTypes(abi.Uint256))
	getAssetPriceFn     = abi.NewFunction("getAssetPrice", abi.NewTypes(abi.Address), abi.NewTypes(abi.Uint256))
	getAssetsPricesFn   = abi.NewFunction("getAssetsPrices", abi.NewTypes(abi.Slice(abi.Address)), abi.NewTypes(abi.Slice(abi.Uint256)))
	getSourceOfAssetFn  = abi.NewFunction("getSourceOfAsset", abi.NewTypes(abi.Address), abi.NewTypes(abi.Address))
	getFallbackOracleFn = abi.NewFunction("getFallbackOracle", nil, abi.NewTypes(abi.Address))
)

// EncodeBaseCurrency returns the calldata for BASE_CURRENCY().
func EncodeBaseCurrency() []byte {
	return baseCurrencyFn.SelectorBytes()
}

// DecodeBaseCurrency decodes the return data of BASE_CURRENCY: the zero address for a USD-denominated market.
func DecodeBaseCurrency(data []byte) (*types.Address, error) {
	out, err := baseCurrencyFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: decodeBaseCurrency: %w", err)
	}
	return out, nil
}

// EncodeBaseCurrencyUnit returns the calldata for BASE_CURRENCY_UNIT().
func EncodeBaseCurrencyUnit() []byte {
	return baseCurrencyUnitFn.SelectorBytes()
}

// DecodeBaseCurrencyUnit decodes the return data of BASE_CURRENCY_UNIT.
func DecodeBaseCurrencyUnit(data []byte) (*big.Int, error) {
	out, err := baseCurrencyUnitFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: decodeBaseCurrencyUnit: %w", err)
	}
	return out, nil
}

// EncodeGetAssetPrice returns the calldata for getAssetPrice(asset).
func EncodeGetAssetPrice(asset *types.Address) ([]byte, error) {
	data, err := getAssetPriceFn.EncodeCall(asset)
	if err != nil {
		return nil, fmt.Errorf("aavev3: encodeGetAssetPrice: %w", err)
	}
	return data, nil
}

// DecodeGetAssetPrice decodes the return data of getAssetPrice.
func DecodeGetAssetPrice(data []byte) (*big.Int, error) {
	out, err := getAssetPriceFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: decodeGetAssetPrice: %w", err)
	}
	return out, nil
}

// EncodeGetAssetsPrices returns the calldata for getAssetsPrices(assets).
func EncodeGetAssetsPrices(assets []*types.Address) ([]byte, error) {
	items := make([]any, len(assets))
	for i, asset := range assets {
		if asset == nil {
			return nil, fmt.Errorf("aavev3: encodeGetAssetsPrices: assets[%d] is nil", i)
		}
		items[i] = asset
	}
	data, err := getAssetsPricesFn.EncodeCall(items)
	if err != nil {
		return nil, fmt.Errorf("aavev3: encodeGetAssetsPrices: %w", err)
	}
	return data, nil
}

// DecodeGetAssetsPrices decodes the return data of getAssetsPrices, rejecting any reply that is not its canonical ABI encoding.
func DecodeGetAssetsPrices(data []byte) ([]*big.Int, error) {
	if len(data) < 64 {
		return nil, fmt.Errorf("aavev3: decodeGetAssetsPrices: %d bytes, want at least 64", len(data))
	}
	if offset := new(big.Int).SetBytes(data[:32]); !ops.BigEq(offset, big.NewInt(32)) {
		return nil, fmt.Errorf("aavev3: decodeGetAssetsPrices: array offset %s, want 32", offset)
	}
	elems, err := getAssetsPricesFn.DecodeSingleReturn[[]any](data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: decodeGetAssetsPrices: %w", err)
	}
	if again, err := getAssetsPricesFn.EncodeReturn(elems); err != nil || !bytes.Equal(again, data) {
		return nil, fmt.Errorf("aavev3: decodeGetAssetsPrices: reply of %d bytes is not the canonical encoding of its %d entries", len(data), len(elems))
	}
	prices := make([]*big.Int, len(elems))
	for i, e := range elems {
		price, ok := e.(*big.Int)
		if !ok {
			return nil, fmt.Errorf("aavev3: decodeGetAssetsPrices: prices[%d]: unexpected decoded type: %T", i, e)
		}
		prices[i] = price
	}
	return prices, nil
}

// EncodeGetSourceOfAsset returns the calldata for getSourceOfAsset(asset).
func EncodeGetSourceOfAsset(asset *types.Address) ([]byte, error) {
	data, err := getSourceOfAssetFn.EncodeCall(asset)
	if err != nil {
		return nil, fmt.Errorf("aavev3: encodeGetSourceOfAsset: %w", err)
	}
	return data, nil
}

// DecodeGetSourceOfAsset decodes the return data of getSourceOfAsset: the zero address when the asset has no source.
func DecodeGetSourceOfAsset(data []byte) (*types.Address, error) {
	out, err := getSourceOfAssetFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: decodeGetSourceOfAsset: %w", err)
	}
	return out, nil
}

// EncodeGetFallbackOracle returns the calldata for getFallbackOracle().
func EncodeGetFallbackOracle() []byte {
	return getFallbackOracleFn.SelectorBytes()
}

// DecodeGetFallbackOracle decodes the return data of getFallbackOracle: the zero address when none is set.
func DecodeGetFallbackOracle(data []byte) (*types.Address, error) {
	out, err := getFallbackOracleFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: decodeGetFallbackOracle: %w", err)
	}
	return out, nil
}
