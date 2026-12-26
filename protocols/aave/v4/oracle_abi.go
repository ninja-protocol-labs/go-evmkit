package v4

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// Function signatures from IAaveOracle's read surface.
var (
	oracleDecimalsFn    = abi.NewFunction("decimals", nil, abi.NewTypes(abi.Uint8))
	oracleSpokeFn       = abi.NewFunction("spoke", nil, abi.NewTypes(abi.Address))
	getReservePriceFn   = abi.NewFunction("getReservePrice", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Uint256))
	getReserveSourceFn  = abi.NewFunction("getReserveSource", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Address))
	getReservesPricesFn = abi.NewFunction("getReservesPrices", abi.NewTypes(abi.Slice(abi.Uint256)), abi.NewTypes(abi.Slice(abi.Uint256)))
)

// EncodeOracleDecimals returns the calldata for decimals().
func EncodeOracleDecimals() []byte {
	return oracleDecimalsFn.SelectorBytes()
}

// DecodeOracleDecimals decodes the return data of decimals.
func DecodeOracleDecimals(data []byte) (uint8, error) {
	out, err := oracleDecimalsFn.DecodeSingleReturn[uint8](data)
	if err != nil {
		return 0, fmt.Errorf("aavev4: decodeOracleDecimals: %w", err)
	}
	return out, nil
}

// EncodeOracleSpoke returns the calldata for spoke().
func EncodeOracleSpoke() []byte {
	return oracleSpokeFn.SelectorBytes()
}

// DecodeOracleSpoke decodes the return data of spoke.
func DecodeOracleSpoke(data []byte) (*types.Address, error) {
	out, err := oracleSpokeFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodeOracleSpoke: %w", err)
	}
	return out, nil
}

// EncodeGetReservePrice returns the calldata for getReservePrice(reserveId).
func EncodeGetReservePrice(reserveID *big.Int) ([]byte, error) {
	data, err := getReservePriceFn.EncodeCall(reserveID)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeGetReservePrice: %w", err)
	}
	return data, nil
}

// DecodeGetReservePrice decodes the return data of getReservePrice.
func DecodeGetReservePrice(data []byte) (*big.Int, error) {
	out, err := getReservePriceFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodeGetReservePrice: %w", err)
	}
	return out, nil
}

// EncodeGetReserveSource returns the calldata for getReserveSource(reserveId).
func EncodeGetReserveSource(reserveID *big.Int) ([]byte, error) {
	data, err := getReserveSourceFn.EncodeCall(reserveID)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeGetReserveSource: %w", err)
	}
	return data, nil
}

// DecodeGetReserveSource decodes the return data of getReserveSource.
func DecodeGetReserveSource(data []byte) (*types.Address, error) {
	out, err := getReserveSourceFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodeGetReserveSource: %w", err)
	}
	return out, nil
}

// EncodeGetReservesPrices returns the calldata for getReservesPrices(reserveIds).
func EncodeGetReservesPrices(reserveIDs []*big.Int) ([]byte, error) {
	data, err := getReservesPricesFn.EncodeCall(reserveIDs)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeGetReservesPrices: %w", err)
	}
	return data, nil
}

// DecodeGetReservesPrices decodes the uint256[] getReservesPrices returns.
func DecodeGetReservesPrices(data []byte) ([]*big.Int, error) {
	vals, err := getReservesPricesFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodeGetReservesPrices: %w", err)
	}
	if len(vals) != 1 {
		return nil, fmt.Errorf("aavev4: decodeGetReservesPrices: expected 1 return value, got %d", len(vals))
	}
	elems, ok := vals[0].([]any)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeGetReservesPrices: unexpected decoded type for prices: %T", vals[0])
	}

	out := make([]*big.Int, len(elems))
	for i, e := range elems {
		v, ok := e.(*big.Int)
		if !ok {
			return nil, fmt.Errorf("aavev4: decodeGetReservesPrices: unexpected decoded type for prices[%d]: %T", i, e)
		}
		out[i] = v
	}
	return out, nil
}
