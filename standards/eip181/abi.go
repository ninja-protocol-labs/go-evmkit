package eip181

import (
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
)

// NameInterfaceID is the ERC-165 id of the name resolver profile, name(bytes32)'s selector.
var NameInterfaceID = erc165.InterfaceID{0x69, 0x1f, 0x34, 0x31}

var (
	claimFn             = abi.NewFunction("claim", abi.NewTypes(abi.Address), abi.NewTypes(abi.Bytes32))
	claimWithResolverFn = abi.NewFunction("claimWithResolver", abi.NewTypes(abi.Address, abi.Address), abi.NewTypes(abi.Bytes32))
	setNameFn           = abi.NewFunction("setName", abi.NewTypes(abi.String), abi.NewTypes(abi.Bytes32))
	nodeFn              = abi.NewFunction("node", abi.NewTypes(abi.Address), abi.NewTypes(abi.Bytes32))
	nameFn              = abi.NewFunction("name", abi.NewTypes(abi.Bytes32), abi.NewTypes(abi.String))
)

// EncodeClaim returns the calldata for claim(owner).
func EncodeClaim(owner *types.Address) ([]byte, error) {
	if owner == nil {
		return nil, fmt.Errorf("eip181: encodeClaim: owner is nil")
	}
	data, err := claimFn.EncodeCall(owner)
	if err != nil {
		return nil, fmt.Errorf("eip181: encodeClaim: %w", err)
	}
	return data, nil
}

// EncodeClaimWithResolver returns the calldata for claimWithResolver(owner, resolver), where a zero resolver leaves it unchanged.
func EncodeClaimWithResolver(owner, resolver *types.Address) ([]byte, error) {
	if owner == nil || resolver == nil {
		return nil, fmt.Errorf("eip181: encodeClaimWithResolver: owner and resolver must not be nil")
	}
	data, err := claimWithResolverFn.EncodeCall(owner, resolver)
	if err != nil {
		return nil, fmt.Errorf("eip181: encodeClaimWithResolver: %w", err)
	}
	return data, nil
}

// EncodeSetName returns the calldata for setName(name).
func EncodeSetName(name string) ([]byte, error) {
	data, err := setNameFn.EncodeCall(name)
	if err != nil {
		return nil, fmt.Errorf("eip181: encodeSetName: %w", err)
	}
	return data, nil
}

// DecodeClaimedNode decodes the reverse node claim, claimWithResolver and setName return, e.g. from an eth_call simulation.
func DecodeClaimedNode(data []byte) (*types.Hash, error) {
	out, err := claimFn.DecodeSingleReturn[[]byte](data)
	if err != nil {
		return nil, fmt.Errorf("eip181: decodeClaimedNode: %w", err)
	}
	return types.NewHashFromBytes(out), nil
}

// EncodeNode returns the calldata for the registrar's node(addr).
func EncodeNode(addr *types.Address) ([]byte, error) {
	if addr == nil {
		return nil, fmt.Errorf("eip181: encodeNode: addr is nil")
	}
	data, err := nodeFn.EncodeCall(addr)
	if err != nil {
		return nil, fmt.Errorf("eip181: encodeNode: %w", err)
	}
	return data, nil
}

// DecodeNode decodes the reverse node node(addr) returned.
func DecodeNode(data []byte) (*types.Hash, error) {
	out, err := nodeFn.DecodeSingleReturn[[]byte](data)
	if err != nil {
		return nil, fmt.Errorf("eip181: decodeNode: %w", err)
	}
	return types.NewHashFromBytes(out), nil
}

// EncodeName returns the calldata for a resolver's name(node).
func EncodeName(node *types.Hash) ([]byte, error) {
	if node == nil {
		return nil, fmt.Errorf("eip181: encodeName: node is nil")
	}
	data, err := nameFn.EncodeCall(node.Bytes())
	if err != nil {
		return nil, fmt.Errorf("eip181: encodeName: %w", err)
	}
	return data, nil
}

// DecodeName decodes the string name(node) returned, where empty means no name.
func DecodeName(data []byte) (string, error) {
	out, err := nameFn.DecodeSingleReturn[string](data)
	if err != nil {
		return "", fmt.Errorf("eip181: decodeName: %w", err)
	}
	return out, nil
}
