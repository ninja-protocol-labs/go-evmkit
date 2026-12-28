package nodeinterface

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

var defaultNodeInterfaceAddress = types.MustNewAddressFromHex("0x00000000000000000000000000000000000000C8")

// DefaultNodeInterfaceAddress returns the address where every Nitro node serves NodeInterface on eth_call, though it has no code on chain.
func DefaultNodeInterfaceAddress() *types.Address {
	return defaultNodeInterfaceAddress.Copy()
}

// Function signatures from solidity/NodeInterface.sol.
var (
	gasEstimateComponentsFn  = abi.NewFunction("gasEstimateComponents", abi.NewTypes(abi.Address, abi.Bool, abi.Bytes), abi.NewTypes(abi.Uint64, abi.Uint64, abi.Uint256, abi.Uint256))
	gasEstimateL1ComponentFn = abi.NewFunction("gasEstimateL1Component", abi.NewTypes(abi.Address, abi.Bool, abi.Bytes), abi.NewTypes(abi.Uint64, abi.Uint256, abi.Uint256))

	estimateRetryableTicketFn       = abi.NewFunction("estimateRetryableTicket", abi.NewTypes(abi.Address, abi.Uint256, abi.Address, abi.Uint256, abi.Address, abi.Address, abi.Bytes), nil)
	constructOutboxProofFn          = abi.NewFunction("constructOutboxProof", abi.NewTypes(abi.Uint64, abi.Uint64), abi.NewTypes(abi.Bytes32, abi.Bytes32, abi.Slice(abi.Bytes32)))
	findBatchContainingBlockFn      = abi.NewFunction("findBatchContainingBlock", abi.NewTypes(abi.Uint64), abi.NewTypes(abi.Uint64))
	getL1ConfirmationsFn            = abi.NewFunction("getL1Confirmations", abi.NewTypes(abi.Bytes32), abi.NewTypes(abi.Uint64))
	legacyLookupMessageBatchProofFn = abi.NewFunction("legacyLookupMessageBatchProof", abi.NewTypes(abi.Uint256, abi.Uint64), abi.NewTypes(abi.Slice(abi.Bytes32), abi.Uint256, abi.Address, abi.Address, abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256, abi.Bytes))
	nitroGenesisBlockFn             = abi.NewFunction("nitroGenesisBlock", nil, abi.NewTypes(abi.Uint256))
	blockL1NumFn                    = abi.NewFunction("blockL1Num", abi.NewTypes(abi.Uint64), abi.NewTypes(abi.Uint64))
	l2BlockRangeForL1Fn             = abi.NewFunction("l2BlockRangeForL1", abi.NewTypes(abi.Uint64), abi.NewTypes(abi.Uint64, abi.Uint64))
)

// EncodeGasEstimateComponents returns the calldata for gasEstimateComponents(to, contractCreation, data).
func EncodeGasEstimateComponents(to *types.Address, contractCreation bool, data []byte) ([]byte, error) {
	calldata, err := gasEstimateComponentsFn.EncodeCall(to, contractCreation, data)
	if err != nil {
		return nil, fmt.Errorf("nodeinterface: encodeGasEstimateComponents: %w", err)
	}
	return calldata, nil
}

// DecodeGasEstimateComponents decodes the return data of gasEstimateComponents.
func DecodeGasEstimateComponents(data []byte) (*GasEstimateComponents, error) {
	vals, err := gasEstimateComponentsFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("nodeinterface: decodeGasEstimateComponents: %w", err)
	}
	gasEstimate, ok := vals[0].(uint64)
	if !ok {
		return nil, fmt.Errorf("nodeinterface: decodeGasEstimateComponents: unexpected decoded type for gasEstimate: %T", vals[0])
	}
	gasEstimateForL1, ok := vals[1].(uint64)
	if !ok {
		return nil, fmt.Errorf("nodeinterface: decodeGasEstimateComponents: unexpected decoded type for gasEstimateForL1: %T", vals[1])
	}
	baseFee, ok := vals[2].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("nodeinterface: decodeGasEstimateComponents: unexpected decoded type for baseFee: %T", vals[2])
	}
	l1BaseFeeEstimate, ok := vals[3].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("nodeinterface: decodeGasEstimateComponents: unexpected decoded type for l1BaseFeeEstimate: %T", vals[3])
	}
	return NewGasEstimateComponents(gasEstimate, gasEstimateForL1, baseFee, l1BaseFeeEstimate), nil
}

// EncodeGasEstimateL1Component returns the calldata for gasEstimateL1Component(to, contractCreation, data).
func EncodeGasEstimateL1Component(to *types.Address, contractCreation bool, data []byte) ([]byte, error) {
	calldata, err := gasEstimateL1ComponentFn.EncodeCall(to, contractCreation, data)
	if err != nil {
		return nil, fmt.Errorf("nodeinterface: encodeGasEstimateL1Component: %w", err)
	}
	return calldata, nil
}

// DecodeGasEstimateL1Component decodes the return data of gasEstimateL1Component.
func DecodeGasEstimateL1Component(data []byte) (*GasEstimateL1Component, error) {
	vals, err := gasEstimateL1ComponentFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("nodeinterface: decodeGasEstimateL1Component: %w", err)
	}
	gasEstimateForL1, ok := vals[0].(uint64)
	if !ok {
		return nil, fmt.Errorf("nodeinterface: decodeGasEstimateL1Component: unexpected decoded type for gasEstimateForL1: %T", vals[0])
	}
	baseFee, ok := vals[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("nodeinterface: decodeGasEstimateL1Component: unexpected decoded type for baseFee: %T", vals[1])
	}
	l1BaseFeeEstimate, ok := vals[2].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("nodeinterface: decodeGasEstimateL1Component: unexpected decoded type for l1BaseFeeEstimate: %T", vals[2])
	}
	return NewGasEstimateL1Component(gasEstimateForL1, baseFee, l1BaseFeeEstimate), nil
}

// PosterGasDifference returns the poster gas eth_estimateGas leaves out for an authorization list as (withAuth − base) × 8/7 rounded up,
// matching eth_estimateGas's 7/8 price padding, and returns 0 for a non-positive difference.
func PosterGasDifference(base, withAuth uint64) (uint64, error) {
	if withAuth <= base {
		return 0, nil
	}
	extra := ops.BigFromUint(withAuth - base)
	extra.Mul(extra, big.NewInt(8))
	extra.Add(extra, big.NewInt(6))
	extra.Div(extra, big.NewInt(7))
	if !extra.IsUint64() {
		return 0, fmt.Errorf("nodeinterface: posterGasDifference: %d overflows uint64", extra)
	}
	return extra.Uint64(), nil
}

// EncodeEstimateRetryableTicket returns the calldata for estimateRetryableTicket, to be sent with eth_estimateGas, not eth_call.
func EncodeEstimateRetryableTicket(sender *types.Address, deposit *big.Int, to *types.Address, l2CallValue *big.Int, excessFeeRefundAddress, callValueRefundAddress *types.Address, data []byte) ([]byte, error) {
	calldata, err := estimateRetryableTicketFn.EncodeCall(sender, deposit, to, l2CallValue, excessFeeRefundAddress, callValueRefundAddress, data)
	if err != nil {
		return nil, fmt.Errorf("nodeinterface: encodeEstimateRetryableTicket: %w", err)
	}
	return calldata, nil
}

// EncodeConstructOutboxProof returns the calldata for constructOutboxProof(size, leaf).
func EncodeConstructOutboxProof(size, leaf uint64) ([]byte, error) {
	calldata, err := constructOutboxProofFn.EncodeCall(size, leaf)
	if err != nil {
		return nil, fmt.Errorf("nodeinterface: encodeConstructOutboxProof: %w", err)
	}
	return calldata, nil
}

// DecodeConstructOutboxProof decodes the return data of constructOutboxProof.
func DecodeConstructOutboxProof(data []byte) (*OutboxProof, error) {
	vals, err := constructOutboxProofFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("nodeinterface: decodeConstructOutboxProof: %w", err)
	}
	send, ok := vals[0].([]byte)
	if !ok {
		return nil, fmt.Errorf("nodeinterface: decodeConstructOutboxProof: unexpected decoded type for send: %T", vals[0])
	}
	root, ok := vals[1].([]byte)
	if !ok {
		return nil, fmt.Errorf("nodeinterface: decodeConstructOutboxProof: unexpected decoded type for root: %T", vals[1])
	}
	rawProof, ok := vals[2].([]any)
	if !ok {
		return nil, fmt.Errorf("nodeinterface: decodeConstructOutboxProof: unexpected decoded type for proof: %T", vals[2])
	}
	proof := make([]types.Hash, len(rawProof))
	for i, v := range rawProof {
		b, ok := v.([]byte)
		if !ok {
			return nil, fmt.Errorf("nodeinterface: decodeConstructOutboxProof: unexpected decoded type for proof[%d]: %T", i, v)
		}
		proof[i] = *types.NewHashFromBytes(b)
	}
	return NewOutboxProof(types.NewHashFromBytes(send), types.NewHashFromBytes(root), proof), nil
}

// EncodeFindBatchContainingBlock returns the calldata for findBatchContainingBlock(blockNum).
func EncodeFindBatchContainingBlock(blockNum uint64) ([]byte, error) {
	calldata, err := findBatchContainingBlockFn.EncodeCall(blockNum)
	if err != nil {
		return nil, fmt.Errorf("nodeinterface: encodeFindBatchContainingBlock: %w", err)
	}
	return calldata, nil
}

// DecodeFindBatchContainingBlock decodes the return data of findBatchContainingBlock.
func DecodeFindBatchContainingBlock(data []byte) (uint64, error) {
	batch, err := findBatchContainingBlockFn.DecodeSingleReturn[uint64](data)
	if err != nil {
		return 0, fmt.Errorf("nodeinterface: decodeFindBatchContainingBlock: %w", err)
	}
	return batch, nil
}

// EncodeGetL1Confirmations returns the calldata for getL1Confirmations(blockHash).
func EncodeGetL1Confirmations(blockHash *types.Hash) ([]byte, error) {
	if blockHash == nil {
		return nil, fmt.Errorf("nodeinterface: encodeGetL1Confirmations: blockHash is nil")
	}
	calldata, err := getL1ConfirmationsFn.EncodeCall(blockHash.Bytes())
	if err != nil {
		return nil, fmt.Errorf("nodeinterface: encodeGetL1Confirmations: %w", err)
	}
	return calldata, nil
}

// DecodeGetL1Confirmations decodes the return data of getL1Confirmations.
func DecodeGetL1Confirmations(data []byte) (uint64, error) {
	confirmations, err := getL1ConfirmationsFn.DecodeSingleReturn[uint64](data)
	if err != nil {
		return 0, fmt.Errorf("nodeinterface: decodeGetL1Confirmations: %w", err)
	}
	return confirmations, nil
}

// EncodeLegacyLookupMessageBatchProof returns the calldata for legacyLookupMessageBatchProof(batchNum, index).
func EncodeLegacyLookupMessageBatchProof(batchNum *big.Int, index uint64) ([]byte, error) {
	calldata, err := legacyLookupMessageBatchProofFn.EncodeCall(batchNum, index)
	if err != nil {
		return nil, fmt.Errorf("nodeinterface: encodeLegacyLookupMessageBatchProof: %w", err)
	}
	return calldata, nil
}

// DecodeLegacyLookupMessageBatchProof decodes the return data of legacyLookupMessageBatchProof.
func DecodeLegacyLookupMessageBatchProof(data []byte) (*LegacyMessageBatchProof, error) {
	vals, err := legacyLookupMessageBatchProofFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("nodeinterface: decodeLegacyLookupMessageBatchProof: %w", err)
	}
	rawProof, ok := vals[0].([]any)
	if !ok {
		return nil, fmt.Errorf("nodeinterface: decodeLegacyLookupMessageBatchProof: unexpected decoded type for proof: %T", vals[0])
	}
	proof := make([]types.Hash, len(rawProof))
	for i, v := range rawProof {
		b, ok := v.([]byte)
		if !ok {
			return nil, fmt.Errorf("nodeinterface: decodeLegacyLookupMessageBatchProof: unexpected decoded type for proof[%d]: %T", i, v)
		}
		proof[i] = *types.NewHashFromBytes(b)
	}
	path, ok := vals[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("nodeinterface: decodeLegacyLookupMessageBatchProof: unexpected decoded type for path: %T", vals[1])
	}
	l2Sender, ok := vals[2].(*types.Address)
	if !ok {
		return nil, fmt.Errorf("nodeinterface: decodeLegacyLookupMessageBatchProof: unexpected decoded type for l2Sender: %T", vals[2])
	}
	l1Dest, ok := vals[3].(*types.Address)
	if !ok {
		return nil, fmt.Errorf("nodeinterface: decodeLegacyLookupMessageBatchProof: unexpected decoded type for l1Dest: %T", vals[3])
	}
	nums := make([]*big.Int, 4)
	for i, name := range []string{"l2Block", "l1Block", "timestamp", "amount"} {
		n, ok := vals[4+i].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("nodeinterface: decodeLegacyLookupMessageBatchProof: unexpected decoded type for %s: %T", name, vals[4+i])
		}
		nums[i] = n
	}
	calldataForL1, ok := vals[8].([]byte)
	if !ok {
		return nil, fmt.Errorf("nodeinterface: decodeLegacyLookupMessageBatchProof: unexpected decoded type for calldataForL1: %T", vals[8])
	}
	return NewLegacyMessageBatchProof(proof, path, l2Sender, l1Dest, nums[0], nums[1], nums[2], nums[3], calldataForL1), nil
}

// EncodeNitroGenesisBlock returns the calldata for nitroGenesisBlock().
func EncodeNitroGenesisBlock() []byte {
	return nitroGenesisBlockFn.SelectorBytes()
}

// DecodeNitroGenesisBlock decodes the return data of nitroGenesisBlock.
func DecodeNitroGenesisBlock(data []byte) (*big.Int, error) {
	number, err := nitroGenesisBlockFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("nodeinterface: decodeNitroGenesisBlock: %w", err)
	}
	return number, nil
}

// EncodeBlockL1Num returns the calldata for blockL1Num(l2BlockNum).
func EncodeBlockL1Num(l2BlockNum uint64) ([]byte, error) {
	calldata, err := blockL1NumFn.EncodeCall(l2BlockNum)
	if err != nil {
		return nil, fmt.Errorf("nodeinterface: encodeBlockL1Num: %w", err)
	}
	return calldata, nil
}

// DecodeBlockL1Num decodes the return data of blockL1Num.
func DecodeBlockL1Num(data []byte) (uint64, error) {
	l1BlockNum, err := blockL1NumFn.DecodeSingleReturn[uint64](data)
	if err != nil {
		return 0, fmt.Errorf("nodeinterface: decodeBlockL1Num: %w", err)
	}
	return l1BlockNum, nil
}

// EncodeL2BlockRangeForL1 returns the calldata for l2BlockRangeForL1(blockNum).
func EncodeL2BlockRangeForL1(blockNum uint64) ([]byte, error) {
	calldata, err := l2BlockRangeForL1Fn.EncodeCall(blockNum)
	if err != nil {
		return nil, fmt.Errorf("nodeinterface: encodeL2BlockRangeForL1: %w", err)
	}
	return calldata, nil
}

// DecodeL2BlockRangeForL1 decodes the return data of l2BlockRangeForL1.
func DecodeL2BlockRangeForL1(data []byte) (*L2BlockRange, error) {
	vals, err := l2BlockRangeForL1Fn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("nodeinterface: decodeL2BlockRangeForL1: %w", err)
	}
	firstBlock, ok := vals[0].(uint64)
	if !ok {
		return nil, fmt.Errorf("nodeinterface: decodeL2BlockRangeForL1: unexpected decoded type for firstBlock: %T", vals[0])
	}
	lastBlock, ok := vals[1].(uint64)
	if !ok {
		return nil, fmt.Errorf("nodeinterface: decodeL2BlockRangeForL1: unexpected decoded type for lastBlock: %T", vals[1])
	}
	return NewL2BlockRange(firstBlock, lastBlock), nil
}
