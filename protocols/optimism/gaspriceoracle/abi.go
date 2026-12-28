package gaspriceoracle

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

var defaultGasPriceOracleAddress = types.MustNewAddressFromHex("0x420000000000000000000000000000000000000F")

// DefaultGasPriceOracleAddress returns the GasPriceOracle predeploy every OP Stack chain (Optimism, Base, Unichain, Celo …) serves.
func DefaultGasPriceOracleAddress() *types.Address {
	return defaultGasPriceOracleAddress.Copy()
}

// Function signatures from solidity/interfaces/IGasPriceOracle.sol (optimism 773798a, GasPriceOracle 1.6.0).
var (
	getL1FeeFn           = abi.NewFunction("getL1Fee", abi.NewTypes(abi.Bytes), abi.NewTypes(abi.Uint256))
	getL1FeeUpperBoundFn = abi.NewFunction("getL1FeeUpperBound", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Uint256))
	getOperatorFeeFn     = abi.NewFunction("getOperatorFee", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Uint256))
	isFjordFn            = abi.NewFunction("isFjord", nil, abi.NewTypes(abi.Bool))
	isIsthmusFn          = abi.NewFunction("isIsthmus", nil, abi.NewTypes(abi.Bool))
	isJovianFn           = abi.NewFunction("isJovian", nil, abi.NewTypes(abi.Bool))
)

// EncodeGetL1Fee returns the calldata for getL1Fee(unsignedTx).
func EncodeGetL1Fee(unsignedTx []byte) ([]byte, error) {
	calldata, err := getL1FeeFn.EncodeCall(unsignedTx)
	if err != nil {
		return nil, fmt.Errorf("gaspriceoracle: encodeGetL1Fee: %w", err)
	}
	return calldata, nil
}

// DecodeGetL1Fee decodes the return data of getL1Fee.
func DecodeGetL1Fee(data []byte) (*big.Int, error) {
	fee, err := getL1FeeFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("gaspriceoracle: decodeGetL1Fee: %w", err)
	}
	return fee, nil
}

// EncodeGetL1FeeUpperBound returns the calldata for getL1FeeUpperBound(unsignedTxSize).
func EncodeGetL1FeeUpperBound(unsignedTxSize uint64) ([]byte, error) {
	calldata, err := getL1FeeUpperBoundFn.EncodeCall(ops.BigFromUint(unsignedTxSize))
	if err != nil {
		return nil, fmt.Errorf("gaspriceoracle: encodeGetL1FeeUpperBound: %w", err)
	}
	return calldata, nil
}

// DecodeGetL1FeeUpperBound decodes the return data of getL1FeeUpperBound.
func DecodeGetL1FeeUpperBound(data []byte) (*big.Int, error) {
	fee, err := getL1FeeUpperBoundFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("gaspriceoracle: decodeGetL1FeeUpperBound: %w", err)
	}
	return fee, nil
}

// EncodeGetOperatorFee returns the calldata for getOperatorFee(gas).
func EncodeGetOperatorFee(gas uint64) ([]byte, error) {
	calldata, err := getOperatorFeeFn.EncodeCall(ops.BigFromUint(gas))
	if err != nil {
		return nil, fmt.Errorf("gaspriceoracle: encodeGetOperatorFee: %w", err)
	}
	return calldata, nil
}

// DecodeGetOperatorFee decodes the return data of getOperatorFee.
func DecodeGetOperatorFee(data []byte) (*big.Int, error) {
	fee, err := getOperatorFeeFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("gaspriceoracle: decodeGetOperatorFee: %w", err)
	}
	return fee, nil
}

// EncodeIsFjord returns the calldata for isFjord().
func EncodeIsFjord() []byte {
	return isFjordFn.SelectorBytes()
}

// DecodeIsFjord decodes the return data of isFjord.
func DecodeIsFjord(data []byte) (bool, error) {
	active, err := isFjordFn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("gaspriceoracle: decodeIsFjord: %w", err)
	}
	return active, nil
}

// EncodeIsIsthmus returns the calldata for isIsthmus().
func EncodeIsIsthmus() []byte {
	return isIsthmusFn.SelectorBytes()
}

// DecodeIsIsthmus decodes the return data of isIsthmus.
func DecodeIsIsthmus(data []byte) (bool, error) {
	active, err := isIsthmusFn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("gaspriceoracle: decodeIsIsthmus: %w", err)
	}
	return active, nil
}

// EncodeIsJovian returns the calldata for isJovian().
func EncodeIsJovian() []byte {
	return isJovianFn.SelectorBytes()
}

// DecodeIsJovian decodes the return data of isJovian.
func DecodeIsJovian(data []byte) (bool, error) {
	active, err := isJovianFn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("gaspriceoracle: decodeIsJovian: %w", err)
	}
	return active, nil
}
