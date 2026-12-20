package eip1577

import (
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
)

// ContenthashInterfaceID is the ERC-165 id of the contenthash profile, contenthash(bytes32)'s selector.
var ContenthashInterfaceID = erc165.InterfaceID{0xbc, 0x1c, 0x58, 0xd1}

var contenthashFn = abi.NewFunction("contenthash", abi.NewTypes(abi.Bytes32), abi.NewTypes(abi.Bytes))

// EncodeContenthash returns the calldata for contenthash(node).
func EncodeContenthash(node *types.Hash) ([]byte, error) {
	if node == nil {
		return nil, fmt.Errorf("eip1577: encodeContenthash: node is nil")
	}
	data, err := contenthashFn.EncodeCall(node.Bytes())
	if err != nil {
		return nil, fmt.Errorf("eip1577: encodeContenthash: %w", err)
	}
	return data, nil
}

// DecodeContenthash decodes the bytes contenthash(node) returned, where empty means none is set.
func DecodeContenthash(data []byte) ([]byte, error) {
	out, err := contenthashFn.DecodeSingleReturn[[]byte](data)
	if err != nil {
		return nil, fmt.Errorf("eip1577: decodeContenthash: %w", err)
	}
	return out, nil
}
