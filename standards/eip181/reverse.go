package eip181

import (
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip137"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

var addrReverseNode = types.MustNewHashFromHex("0x91d1777781884d03a6757a803996e38de2a42967fb37eeaca72729271025a9e2")

// AddrReverseNode returns namehash("addr.reverse"), the parent of every reverse record and the node the reverse registrar owns.
func AddrReverseNode() *types.Hash {
	return addrReverseNode.Copy()
}

// ReverseName returns "<lower-case hex of addr>.addr.reverse", the ENS name holding addr's reverse records, counting nil as the zero address.
func ReverseName(addr *types.Address) string {
	var raw [types.AddressLength]byte
	if addr != nil {
		raw = addr.Array()
	}
	return encoding.Hex.Encode(raw[:]) + ".addr.reverse"
}

// ReverseNode returns the node of ReverseName(addr), what the registrar's node(addr) computes on-chain.
func ReverseNode(addr *types.Address) *types.Hash {
	return eip137.Namehash(ReverseName(addr))
}
