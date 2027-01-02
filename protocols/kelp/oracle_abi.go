package kelp

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// Function signatures of the Kelp LRTOracle price views.
var (
	rsETHPriceFn           = abi.NewFunction("rsETHPrice", nil, abi.NewTypes(abi.Uint256))
	highestRSETHPriceFn    = abi.NewFunction("highestRsethPrice", nil, abi.NewTypes(abi.Uint256))
	pricePercentageLimitFn = abi.NewFunction("pricePercentageLimit", nil, abi.NewTypes(abi.Uint256))
	assetPriceFn           = abi.NewFunction("getAssetPrice", abi.NewTypes(abi.Address), abi.NewTypes(abi.Uint256))
	assetPriceOracleFn     = abi.NewFunction("assetPriceOracle", abi.NewTypes(abi.Address), abi.NewTypes(abi.Address))
)

// EncodeRSETHPrice returns the calldata for rsETHPrice().
func EncodeRSETHPrice() []byte {
	return rsETHPriceFn.SelectorBytes()
}

// DecodeRSETHPrice decodes the return data of rsETHPrice, the ETH value of 1e18 rsETH as last updated.
func DecodeRSETHPrice(data []byte) (*big.Int, error) {
	out, err := rsETHPriceFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("kelp: decodeRSETHPrice: %w", err)
	}
	return out, nil
}

// EncodeHighestRSETHPrice returns the calldata for highestRsethPrice().
func EncodeHighestRSETHPrice() []byte {
	return highestRSETHPriceFn.SelectorBytes()
}

// DecodeHighestRSETHPrice decodes the return data of highestRsethPrice, the highest rsETH price recorded.
func DecodeHighestRSETHPrice(data []byte) (*big.Int, error) {
	out, err := highestRSETHPriceFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("kelp: decodeHighestRSETHPrice: %w", err)
	}
	return out, nil
}

// EncodePricePercentageLimit returns the calldata for pricePercentageLimit().
func EncodePricePercentageLimit() []byte {
	return pricePercentageLimitFn.SelectorBytes()
}

// DecodePricePercentageLimit decodes the return data of pricePercentageLimit, how far one price update may move the rsETH price.
func DecodePricePercentageLimit(data []byte) (*big.Int, error) {
	out, err := pricePercentageLimitFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("kelp: decodePricePercentageLimit: %w", err)
	}
	return out, nil
}

// EncodeAssetPrice returns the calldata for getAssetPrice(asset).
func EncodeAssetPrice(asset *types.Address) ([]byte, error) {
	data, err := assetPriceFn.EncodeCall(asset)
	if err != nil {
		return nil, fmt.Errorf("kelp: encodeAssetPrice: %w", err)
	}
	return data, nil
}

// DecodeAssetPrice decodes the return data of getAssetPrice, the ETH value of 1e18 Asset, 1e18 for ETH.
func DecodeAssetPrice(data []byte) (*big.Int, error) {
	out, err := assetPriceFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("kelp: decodeAssetPrice: %w", err)
	}
	return out, nil
}

// EncodeAssetPriceOracle returns the calldata for assetPriceOracle(asset).
func EncodeAssetPriceOracle(asset *types.Address) ([]byte, error) {
	data, err := assetPriceOracleFn.EncodeCall(asset)
	if err != nil {
		return nil, fmt.Errorf("kelp: encodeAssetPriceOracle: %w", err)
	}
	return data, nil
}

// DecodeAssetPriceOracle decodes the return data of assetPriceOracle, the price feed behind Asset.
func DecodeAssetPriceOracle(data []byte) (*types.Address, error) {
	out, err := assetPriceOracleFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("kelp: decodeAssetPriceOracle: %w", err)
	}
	return out, nil
}
