package eip205

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
)

// ABIInterfaceID is the ERC-165 id of the ABI profile, ABI(bytes32,uint256)'s selector.
var ABIInterfaceID = erc165.InterfaceID{0x22, 0x03, 0xab, 0x56}

var abiFn = abi.NewFunction("ABI", abi.NewTypes(abi.Bytes32, abi.Uint256), abi.NewTypes(abi.Uint256, abi.Bytes))

// EncodeABI returns the calldata for ABI(node, contentTypes).
func EncodeABI(node *types.Hash, contentTypes uint64) ([]byte, error) {
	if node == nil {
		return nil, fmt.Errorf("eip205: encodeABI: node is nil")
	}
	data, err := abiFn.EncodeCall(node.Bytes(), new(big.Int).SetUint64(contentTypes))
	if err != nil {
		return nil, fmt.Errorf("eip205: encodeABI: %w", err)
	}
	return data, nil
}

// DecodeABI decodes the (contentType, data) ABI returned as is, where (0, "") means no ABI in a requested encoding.
func DecodeABI(data []byte) (*big.Int, []byte, error) {
	vals, err := abiFn.DecodeReturn(data)
	if err != nil {
		return nil, nil, fmt.Errorf("eip205: decodeABI: %w", err)
	}
	contentType, ok := vals[0].(*big.Int)
	if !ok {
		return nil, nil, fmt.Errorf("eip205: decodeABI: unexpected decoded type for contentType: %T", vals[0])
	}
	encoded, ok := vals[1].([]byte)
	if !ok {
		return nil, nil, fmt.Errorf("eip205: decodeABI: unexpected decoded type for data: %T", vals[1])
	}
	return contentType, encoded, nil
}

// CheckContentType returns ErrUnexpectedContentType unless contentType is 0 with no data or one bit of the requested contentTypes.
func CheckContentType(contentTypes uint64, contentType *big.Int, data []byte) error {
	if ops.BigIsZero(contentType) {
		if len(data) != 0 {
			return fmt.Errorf("%w: 0 with %d bytes of data", ErrUnexpectedContentType, len(data))
		}
		return nil
	}
	if !contentType.IsUint64() || !ops.IsPow2(contentType.Uint64()) || contentType.Uint64()&contentTypes == 0 {
		return fmt.Errorf("%w: %#x for request %#x", ErrUnexpectedContentType, contentType, contentTypes)
	}
	return nil
}
