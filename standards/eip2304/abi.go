package eip2304

import (
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
)

// AddressInterfaceID is the ERC-165 id of the multicoin addr profile, addr(bytes32,uint256)'s selector.
var AddressInterfaceID = erc165.InterfaceID{0xf1, 0xcb, 0x7e, 0x06}

var (
	addrFn    = abi.NewFunction("addr", abi.NewTypes(abi.Bytes32, abi.Uint256), abi.NewTypes(abi.Bytes))
	setAddrFn = abi.NewFunction("setAddr", abi.NewTypes(abi.Bytes32, abi.Uint256, abi.Bytes), nil)
)

// AddressChanged(bytes32 indexed node, uint256 coinType, bytes newAddress).
var addressChangedEvent = abi.NewEvent("AddressChanged", []abi.EventParam{
	{Type: abi.Bytes32, Indexed: true},
	{Type: abi.Uint256},
	{Type: abi.Bytes},
}, false)

// EncodeAddr returns the calldata for addr(node, coinType).
func EncodeAddr(node *types.Hash, coinType uint64) ([]byte, error) {
	if node == nil {
		return nil, fmt.Errorf("eip2304: encodeAddr: node is nil")
	}
	data, err := addrFn.EncodeCall(node.Bytes(), ops.BigFromUint(coinType))
	if err != nil {
		return nil, fmt.Errorf("eip2304: encodeAddr: %w", err)
	}
	return data, nil
}

// DecodeAddr decodes the binary address addr(node, coinType) returned, where empty means none is set.
func DecodeAddr(data []byte) ([]byte, error) {
	out, err := addrFn.DecodeSingleReturn[[]byte](data)
	if err != nil {
		return nil, fmt.Errorf("eip2304: decodeAddr: %w", err)
	}
	return out, nil
}

// EncodeSetAddr returns the calldata for setAddr(node, coinType, addr).
func EncodeSetAddr(node *types.Hash, coinType uint64, addr []byte) ([]byte, error) {
	if node == nil {
		return nil, fmt.Errorf("eip2304: encodeSetAddr: node is nil")
	}
	data, err := setAddrFn.EncodeCall(node.Bytes(), ops.BigFromUint(coinType), addr)
	if err != nil {
		return nil, fmt.Errorf("eip2304: encodeSetAddr: %w", err)
	}
	return data, nil
}
