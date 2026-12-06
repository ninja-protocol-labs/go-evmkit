package eip137

import (
	"slices"
	"strings"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// Namehash returns the node of an already-normalized name per the spec pseudocode: "" is the zero node and a trailing "." adds no label.
func Namehash(name string) *types.Hash {
	node := make([]byte, types.HashLength)
	if name == "" {
		return types.NewHashFromBytes(node)
	}
	labels := strings.Split(name, ".")
	if labels[len(labels)-1] == "" {
		labels = labels[:len(labels)-1]
	}
	for _, label := range slices.Backward(labels) {
		node = core.Keccak256(append(node, core.Keccak256([]byte(label)).Bytes()...)).Bytes()
	}
	return types.NewHashFromBytes(node)
}

// Labelhash returns keccak256(label), the label argument of setSubnodeOwner.
func Labelhash(label string) *types.Hash {
	return core.Keccak256([]byte(label))
}

// Subnode returns keccak256(node ‖ label), the node setSubnodeOwner(node, label, …) creates; nil counts as the zero hash.
func Subnode(node, label *types.Hash) *types.Hash {
	buf := make([]byte, 2*types.HashLength)
	if node != nil {
		copy(buf, node.Bytes())
	}
	if label != nil {
		copy(buf[types.HashLength:], label.Bytes())
	}
	return core.Keccak256(buf)
}
