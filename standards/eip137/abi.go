package eip137

import (
	"errors"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// AddrInterfaceID is the ERC-165 id of the addr resolver profile, addr(bytes32)'s selector.
var AddrInterfaceID = [4]byte{0x3b, 0x3b, 0x57, 0xde}

var (
	ownerFn           = abi.NewFunction("owner", abi.NewTypes(abi.Bytes32), abi.NewTypes(abi.Address))
	resolverFn        = abi.NewFunction("resolver", abi.NewTypes(abi.Bytes32), abi.NewTypes(abi.Address))
	ttlFn             = abi.NewFunction("ttl", abi.NewTypes(abi.Bytes32), abi.NewTypes(abi.Uint64))
	setOwnerFn        = abi.NewFunction("setOwner", abi.NewTypes(abi.Bytes32, abi.Address), nil)
	setSubnodeOwnerFn = abi.NewFunction("setSubnodeOwner", abi.NewTypes(abi.Bytes32, abi.Bytes32, abi.Address), nil)
	setResolverFn     = abi.NewFunction("setResolver", abi.NewTypes(abi.Bytes32, abi.Address), nil)
	setTTLFn          = abi.NewFunction("setTTL", abi.NewTypes(abi.Bytes32, abi.Uint64), nil)
	addrFn            = abi.NewFunction("addr", abi.NewTypes(abi.Bytes32), abi.NewTypes(abi.Address))
)

// Registry events have an indexed node; NewOwner also indexes the label.
var (
	newOwnerEvent = abi.NewEvent("NewOwner", []abi.EventParam{
		{Type: abi.Bytes32, Indexed: true},
		{Type: abi.Bytes32, Indexed: true},
		{Type: abi.Address},
	}, false)
	transferEvent = abi.NewEvent("Transfer", []abi.EventParam{
		{Type: abi.Bytes32, Indexed: true},
		{Type: abi.Address},
	}, false)
	newResolverEvent = abi.NewEvent("NewResolver", []abi.EventParam{
		{Type: abi.Bytes32, Indexed: true},
		{Type: abi.Address},
	}, false)
	newTTLEvent = abi.NewEvent("NewTTL", []abi.EventParam{
		{Type: abi.Bytes32, Indexed: true},
		{Type: abi.Uint64},
	}, false)
	addrChangedEvent = abi.NewEvent("AddrChanged", []abi.EventParam{
		{Type: abi.Bytes32, Indexed: true},
		{Type: abi.Address},
	}, false)
)

// ErrNoResolver and ErrNoAddress are the two outcomes EIP-137 says a client must treat as "no address": refuse to send funds.
var (
	ErrNoResolver = errors.New("name has no resolver")
	ErrNoAddress  = errors.New("name has no addr record")
)

// EncodeOwner returns the calldata for owner(node).
func EncodeOwner(node *types.Hash) ([]byte, error) {
	if node == nil {
		return nil, fmt.Errorf("eip137: encodeOwner: node is nil")
	}
	data, err := ownerFn.EncodeCall(node.Bytes())
	if err != nil {
		return nil, fmt.Errorf("eip137: encodeOwner: %w", err)
	}
	return data, nil
}

// DecodeOwner decodes the address owner(node) returned.
func DecodeOwner(data []byte) (*types.Address, error) {
	out, err := ownerFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("eip137: decodeOwner: %w", err)
	}
	return out, nil
}

// EncodeResolver returns the calldata for resolver(node).
func EncodeResolver(node *types.Hash) ([]byte, error) {
	if node == nil {
		return nil, fmt.Errorf("eip137: encodeResolver: node is nil")
	}
	data, err := resolverFn.EncodeCall(node.Bytes())
	if err != nil {
		return nil, fmt.Errorf("eip137: encodeResolver: %w", err)
	}
	return data, nil
}

// DecodeResolver decodes the address resolver(node) returned.
func DecodeResolver(data []byte) (*types.Address, error) {
	out, err := resolverFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("eip137: decodeResolver: %w", err)
	}
	return out, nil
}

// EncodeTTL returns the calldata for ttl(node).
func EncodeTTL(node *types.Hash) ([]byte, error) {
	if node == nil {
		return nil, fmt.Errorf("eip137: encodeTTL: node is nil")
	}
	data, err := ttlFn.EncodeCall(node.Bytes())
	if err != nil {
		return nil, fmt.Errorf("eip137: encodeTTL: %w", err)
	}
	return data, nil
}

// DecodeTTL decodes the uint64 ttl(node) returned.
func DecodeTTL(data []byte) (uint64, error) {
	out, err := ttlFn.DecodeSingleReturn[uint64](data)
	if err != nil {
		return 0, fmt.Errorf("eip137: decodeTTL: %w", err)
	}
	return out, nil
}

// EncodeSetOwner returns the calldata for setOwner(node, owner).
func EncodeSetOwner(node *types.Hash, owner *types.Address) ([]byte, error) {
	if node == nil || owner == nil {
		return nil, fmt.Errorf("eip137: encodeSetOwner: node and owner must not be nil")
	}
	data, err := setOwnerFn.EncodeCall(node.Bytes(), owner)
	if err != nil {
		return nil, fmt.Errorf("eip137: encodeSetOwner: %w", err)
	}
	return data, nil
}

// EncodeSetSubnodeOwner returns the calldata for setSubnodeOwner(node, label, owner), where label is a labelhash.
func EncodeSetSubnodeOwner(node, label *types.Hash, owner *types.Address) ([]byte, error) {
	if node == nil || label == nil || owner == nil {
		return nil, fmt.Errorf("eip137: encodeSetSubnodeOwner: node, label and owner must not be nil")
	}
	data, err := setSubnodeOwnerFn.EncodeCall(node.Bytes(), label.Bytes(), owner)
	if err != nil {
		return nil, fmt.Errorf("eip137: encodeSetSubnodeOwner: %w", err)
	}
	return data, nil
}

// EncodeSetResolver returns the calldata for setResolver(node, resolver).
func EncodeSetResolver(node *types.Hash, resolver *types.Address) ([]byte, error) {
	if node == nil || resolver == nil {
		return nil, fmt.Errorf("eip137: encodeSetResolver: node and resolver must not be nil")
	}
	data, err := setResolverFn.EncodeCall(node.Bytes(), resolver)
	if err != nil {
		return nil, fmt.Errorf("eip137: encodeSetResolver: %w", err)
	}
	return data, nil
}

// EncodeSetTTL returns the calldata for setTTL(node, ttl).
func EncodeSetTTL(node *types.Hash, ttl uint64) ([]byte, error) {
	if node == nil {
		return nil, fmt.Errorf("eip137: encodeSetTTL: node is nil")
	}
	data, err := setTTLFn.EncodeCall(node.Bytes(), ttl)
	if err != nil {
		return nil, fmt.Errorf("eip137: encodeSetTTL: %w", err)
	}
	return data, nil
}

// EncodeAddr returns the calldata for a resolver's addr(node).
func EncodeAddr(node *types.Hash) ([]byte, error) {
	if node == nil {
		return nil, fmt.Errorf("eip137: encodeAddr: node is nil")
	}
	data, err := addrFn.EncodeCall(node.Bytes())
	if err != nil {
		return nil, fmt.Errorf("eip137: encodeAddr: %w", err)
	}
	return data, nil
}

// DecodeAddr decodes the address addr(node) returned; the zero address means no record.
func DecodeAddr(data []byte) (*types.Address, error) {
	out, err := addrFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("eip137: decodeAddr: %w", err)
	}
	return out, nil
}
