package eip137

import (
	"slices"
	"strings"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// Namehash returns the node of an already-normalized name per the spec pseudocode: "" is the zero node and a trailing "." adds no label.
func Namehash(name string) *types.Hash {
	var node [types.HashLength]byte
	if name == "" {
		return types.NewHashFromBytes(node[:])
	}
	labels := strings.Split(name, ".")
	if labels[len(labels)-1] == "" {
		labels = labels[:len(labels)-1]
	}
	for _, label := range slices.Backward(labels) {
		h := core.Keccak256([]byte(label)).Array()
		node = core.Keccak256(slices.Concat(node[:], h[:])).Array()
	}
	return types.NewHashFromBytes(node[:])
}

// Labelhash returns keccak256(label), the label argument of setSubnodeOwner.
func Labelhash(label string) *types.Hash {
	return core.Keccak256([]byte(label))
}

// Subnode returns keccak256(node ‖ label), the node setSubnodeOwner creates, treating nil as the zero hash.
func Subnode(node, label *types.Hash) *types.Hash {
	var n, l [types.HashLength]byte
	if node != nil {
		n = node.Array()
	}
	if label != nil {
		l = label.Array()
	}
	return core.Keccak256(slices.Concat(n[:], l[:]))
}
