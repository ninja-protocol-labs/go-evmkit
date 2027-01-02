package kelp

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// Function signatures of the Kelp LRTConfig registry views.
var (
	rsETHFn               = abi.NewFunction("rsETH", nil, abi.NewTypes(abi.Address))
	supportedAssetListFn  = abi.NewFunction("getSupportedAssetList", nil, abi.NewTypes(abi.Slice(abi.Address)))
	isSupportedAssetFn    = abi.NewFunction("isSupportedAsset", abi.NewTypes(abi.Address), abi.NewTypes(abi.Bool))
	depositLimitByAssetFn = abi.NewFunction("depositLimitByAsset", abi.NewTypes(abi.Address), abi.NewTypes(abi.Uint256))
	assetStrategyFn       = abi.NewFunction("assetStrategy", abi.NewTypes(abi.Address), abi.NewTypes(abi.Address))
	protocolFeeInBPSFn    = abi.NewFunction("protocolFeeInBPS", nil, abi.NewTypes(abi.Uint256))
	contractFn            = abi.NewFunction("getContract", abi.NewTypes(abi.Bytes32), abi.NewTypes(abi.Address))
)

// EncodeRSETH returns the calldata for rsETH().
func EncodeRSETH() []byte {
	return rsETHFn.SelectorBytes()
}

// DecodeRSETH decodes the return data of rsETH, the rsETH token.
func DecodeRSETH(data []byte) (*types.Address, error) {
	out, err := rsETHFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("kelp: decodeRSETH: %w", err)
	}
	return out, nil
}

// EncodeSupportedAssetList returns the calldata for getSupportedAssetList().
func EncodeSupportedAssetList() []byte {
	return supportedAssetListFn.SelectorBytes()
}

// DecodeSupportedAssetList decodes the return data of getSupportedAssetList, the assets Kelp accepts.
func DecodeSupportedAssetList(data []byte) ([]types.Address, error) {
	vals, err := supportedAssetListFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("kelp: decodeSupportedAssetList: %w", err)
	}
	if len(vals) != 1 {
		return nil, fmt.Errorf("kelp: decodeSupportedAssetList: %d values, not 1", len(vals))
	}
	list, ok := vals[0].([]any)
	if !ok {
		return nil, fmt.Errorf("kelp: decodeSupportedAssetList: unexpected decoded type for the list: %T", vals[0])
	}
	out := make([]types.Address, len(list))
	for i := range list {
		addr, ok := list[i].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("kelp: decodeSupportedAssetList: unexpected decoded type for list[%d]: %T", i, list[i])
		}
		out[i] = *addr
	}
	return out, nil
}

// EncodeIsSupportedAsset returns the calldata for isSupportedAsset(asset).
func EncodeIsSupportedAsset(asset *types.Address) ([]byte, error) {
	data, err := isSupportedAssetFn.EncodeCall(asset)
	if err != nil {
		return nil, fmt.Errorf("kelp: encodeIsSupportedAsset: %w", err)
	}
	return data, nil
}

// DecodeIsSupportedAsset decodes the return data of isSupportedAsset, whether Asset is accepted.
func DecodeIsSupportedAsset(data []byte) (bool, error) {
	out, err := isSupportedAssetFn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("kelp: decodeIsSupportedAsset: %w", err)
	}
	return out, nil
}

// EncodeDepositLimitByAsset returns the calldata for depositLimitByAsset(asset).
func EncodeDepositLimitByAsset(asset *types.Address) ([]byte, error) {
	data, err := depositLimitByAssetFn.EncodeCall(asset)
	if err != nil {
		return nil, fmt.Errorf("kelp: encodeDepositLimitByAsset: %w", err)
	}
	return data, nil
}

// DecodeDepositLimitByAsset decodes the return data of depositLimitByAsset, the cap on total Asset deposits.
func DecodeDepositLimitByAsset(data []byte) (*big.Int, error) {
	out, err := depositLimitByAssetFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("kelp: decodeDepositLimitByAsset: %w", err)
	}
	return out, nil
}

// EncodeAssetStrategy returns the calldata for assetStrategy(asset).
func EncodeAssetStrategy(asset *types.Address) ([]byte, error) {
	data, err := assetStrategyFn.EncodeCall(asset)
	if err != nil {
		return nil, fmt.Errorf("kelp: encodeAssetStrategy: %w", err)
	}
	return data, nil
}

// DecodeAssetStrategy decodes the return data of assetStrategy, the EigenLayer strategy for Asset, zero for ETH.
func DecodeAssetStrategy(data []byte) (*types.Address, error) {
	out, err := assetStrategyFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("kelp: decodeAssetStrategy: %w", err)
	}
	return out, nil
}

// EncodeProtocolFeeInBPS returns the calldata for protocolFeeInBPS().
func EncodeProtocolFeeInBPS() []byte {
	return protocolFeeInBPSFn.SelectorBytes()
}

// DecodeProtocolFeeInBPS decodes the return data of protocolFeeInBPS, the protocol fee on rewards in basis points.
func DecodeProtocolFeeInBPS(data []byte) (*big.Int, error) {
	out, err := protocolFeeInBPSFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("kelp: decodeProtocolFeeInBPS: %w", err)
	}
	return out, nil
}

// EncodeContract returns the calldata for getContract(key).
func EncodeContract(key *types.Hash) ([]byte, error) {
	if key == nil {
		return nil, fmt.Errorf("kelp: encodeContract: key is nil")
	}
	data, err := contractFn.EncodeCall(key.Bytes())
	if err != nil {
		return nil, fmt.Errorf("kelp: encodeContract: %w", err)
	}
	return data, nil
}

// DecodeContract decodes the return data of getContract, the address registered under Key, reverting for an unset key.
func DecodeContract(data []byte) (*types.Address, error) {
	out, err := contractFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("kelp: decodeContract: %w", err)
	}
	return out, nil
}
