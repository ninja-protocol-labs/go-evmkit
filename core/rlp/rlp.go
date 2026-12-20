// Package rlp wraps go-ethereum's RLP codec. It is the only package allowed to
// import go-ethereum.
package rlp

import (
	"fmt"

	grpl "github.com/ethereum/go-ethereum/rlp"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// Encode returns the RLP encoding of v.
func Encode(v any) ([]byte, error) {
	b, err := grpl.EncodeToBytes(v)
	if err != nil {
		return nil, fmt.Errorf("rlp: encode: %w", err)
	}
	return b, nil
}

// Decode parses data into v. Non-canonical encodings and trailing bytes are errors.
func Decode(data []byte, v any) error {
	if err := grpl.DecodeBytes(data, v); err != nil {
		return fmt.Errorf("rlp: decode: %w", err)
	}
	return nil
}

// FromAddress converts a nullable To address for rlp:"nil" fields, nil meaning contract creation.
func FromAddress(a *types.Address) *[types.AddressLength]byte {
	if a == nil {
		return nil
	}

	out := a.Array()
	return &out
}

// ToAddress is the inverse of FromAddress.
func ToAddress(a *[types.AddressLength]byte) *types.Address {
	if a == nil {
		return nil
	}
	return types.NewAddressFromBytes(a[:])
}
