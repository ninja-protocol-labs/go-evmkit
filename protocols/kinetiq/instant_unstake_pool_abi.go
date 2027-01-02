package kinetiq

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
)

// Function signatures of the Kinetiq InstantUnstakePool views.
var (
	instantUnstakeFeeRateFn  = abi.NewFunction("instantUnstakeFeeRate", nil, abi.NewTypes(abi.Uint256))
	feeDistributionBurnBpsFn = abi.NewFunction("feeDistributionBurnBps", nil, abi.NewTypes(abi.Uint256))
	instantUnstakeBufferFn   = abi.NewFunction("instantUnstakeBuffer", nil, abi.NewTypes(abi.Uint256))
	previewInstantUnstakeFn  = abi.NewFunction("previewInstantUnstake", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Uint256, abi.Uint256, abi.Uint256, abi.Bool))
)

// EncodeInstantUnstakeFeeRate returns the calldata for instantUnstakeFeeRate().
func EncodeInstantUnstakeFeeRate() []byte {
	return instantUnstakeFeeRateFn.SelectorBytes()
}

// DecodeInstantUnstakeFeeRate decodes the return data of instantUnstakeFeeRate, the instant unstake fee in basis points of the kHYPE amount.
func DecodeInstantUnstakeFeeRate(data []byte) (*big.Int, error) {
	out, err := instantUnstakeFeeRateFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("kinetiq: decodeInstantUnstakeFeeRate: %w", err)
	}
	return out, nil
}

// EncodeFeeDistributionBurnBps returns the calldata for feeDistributionBurnBps().
func EncodeFeeDistributionBurnBps() []byte {
	return feeDistributionBurnBpsFn.SelectorBytes()
}

// DecodeFeeDistributionBurnBps decodes the return data of feeDistributionBurnBps, the basis points of the fee that are burned, the rest going to the treasury.
func DecodeFeeDistributionBurnBps(data []byte) (*big.Int, error) {
	out, err := feeDistributionBurnBpsFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("kinetiq: decodeFeeDistributionBurnBps: %w", err)
	}
	return out, nil
}

// EncodeInstantUnstakeBuffer returns the calldata for instantUnstakeBuffer().
func EncodeInstantUnstakeBuffer() []byte {
	return instantUnstakeBufferFn.SelectorBytes()
}

// DecodeInstantUnstakeBuffer decodes the return data of instantUnstakeBuffer, the HYPE available to pay instant unstakes.
func DecodeInstantUnstakeBuffer(data []byte) (*big.Int, error) {
	out, err := instantUnstakeBufferFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("kinetiq: decodeInstantUnstakeBuffer: %w", err)
	}
	return out, nil
}

// EncodePreviewInstantUnstake returns the calldata for previewInstantUnstake(amount).
func EncodePreviewInstantUnstake(amount *big.Int) ([]byte, error) {
	data, err := previewInstantUnstakeFn.EncodeCall(amount)
	if err != nil {
		return nil, fmt.Errorf("kinetiq: encodePreviewInstantUnstake: %w", err)
	}
	return data, nil
}

// DecodePreviewInstantUnstake decodes the return data of previewInstantUnstake, what an instant unstake of Amount kHYPE pays and whether the buffer covers it.
func DecodePreviewInstantUnstake(data []byte) (*InstantUnstakePreview, error) {
	vals, err := previewInstantUnstakeFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("kinetiq: decodePreviewInstantUnstake: %w", err)
	}
	if len(vals) != 4 {
		return nil, fmt.Errorf("kinetiq: decodePreviewInstantUnstake: %d values, not 4", len(vals))
	}
	hypeAmount, ok := vals[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("kinetiq: decodePreviewInstantUnstake: unexpected decoded type for hypeAmount: %T", vals[0])
	}
	kHYPEFee, ok := vals[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("kinetiq: decodePreviewInstantUnstake: unexpected decoded type for kHYPEFee: %T", vals[1])
	}
	feeRateBps, ok := vals[2].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("kinetiq: decodePreviewInstantUnstake: unexpected decoded type for feeRateBps: %T", vals[2])
	}
	bufferSufficient, ok := vals[3].(bool)
	if !ok {
		return nil, fmt.Errorf("kinetiq: decodePreviewInstantUnstake: unexpected decoded type for bufferSufficient: %T", vals[3])
	}
	return NewInstantUnstakePreview(hypeAmount, kHYPEFee, feeRateBps, bufferSufficient), nil
}
