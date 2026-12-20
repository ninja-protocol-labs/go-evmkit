package eip634

import (
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
)

// TextInterfaceID is IERC634's ERC-165 id, text(bytes32,string)'s selector.
var TextInterfaceID = erc165.InterfaceID{0x59, 0xd1, 0xd4, 0x3c}

var textFn = abi.NewFunction("text", abi.NewTypes(abi.Bytes32, abi.String), abi.NewTypes(abi.String))

// EncodeText returns the calldata for text(node, key).
func EncodeText(node *types.Hash, key string) ([]byte, error) {
	if node == nil {
		return nil, fmt.Errorf("eip634: encodeText: node is nil")
	}
	data, err := textFn.EncodeCall(node.Bytes(), key)
	if err != nil {
		return nil, fmt.Errorf("eip634: encodeText: %w", err)
	}
	return data, nil
}

// DecodeText decodes the string text(node, key) returned, where empty means the key is not set.
func DecodeText(data []byte) (string, error) {
	out, err := textFn.DecodeSingleReturn[string](data)
	if err != nil {
		return "", fmt.Errorf("eip634: decodeText: %w", err)
	}
	return out, nil
}
