package types

import (
	"fmt"
	"math/big"
	"slices"

	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
	"github.com/ninja-protocol-labs/go-lib-cryptography/keccak"
)

// AddressLength is the size of an Ethereum address in bytes.
const AddressLength = 20

// Address is a 20-byte Ethereum account or contract address.
type Address struct {
	bytes [AddressLength]byte
}

// NewAddressFromBytes builds an Address from raw bytes, normalizing to AddressLength.
func NewAddressFromBytes(b []byte) *Address {
	a := new(Address)
	a.SetBytes(b)
	return a
}

// NewAddressFromHex parses a hex string (with or without a 0x prefix) into an Address.
func NewAddressFromHex(s string) (*Address, error) {
	b, err := encoding.Hex.Decode(s)
	if err != nil {
		return nil, fmt.Errorf("types: invalid address hex: %w", err)
	}
	if len(b) != AddressLength {
		return nil, fmt.Errorf("types: invalid address length: %d", len(b))
	}
	return NewAddressFromBytes(b), nil
}

// MustNewAddressFromHex is NewAddressFromHex for constants, panicking on an invalid string.
func MustNewAddressFromHex(s string) *Address {
	a, err := NewAddressFromHex(s)
	if err != nil {
		panic("failed to NewAddressFromHex: " + err.Error())
	}
	return a
}

// NewAddressFromBig builds an Address from a big-endian integer.
func NewAddressFromBig(a *big.Int) *Address {
	return NewAddressFromBytes(a.Bytes())
}

// IsHexAddress reports whether s is a validly formatted address (with or without a 0x prefix).
func IsHexAddress(s string) bool {
	b, err := encoding.Hex.Decode(s)
	return err == nil && len(b) == AddressLength
}

// SetBytes replaces the address with b, left-padding or right-truncating to AddressLength.
func (a *Address) SetBytes(b []byte) {
	if len(b) > len(a.bytes) {
		b = b[len(b)-AddressLength:]
	}
	a.bytes = [AddressLength]byte{}
	copy(a.bytes[AddressLength-len(b):], b)
}

// Copy returns an independent Address with the same bytes, safe to mutate
// via SetBytes without affecting a.
func (a *Address) Copy() *Address {
	return &Address{
		bytes: a.bytes,
	}
}

// Bytes returns a copy of the address's raw bytes.
func (a *Address) Bytes() []byte {
	return slices.Clone(a.bytes[:])
}

// Array returns the address as a fixed-size array.
func (a *Address) Array() [AddressLength]byte {
	return a.bytes
}

// IsZero reports whether the address is nil or the all-zero address.
func (a *Address) IsZero() bool {
	return a == nil || a.bytes == [AddressLength]byte{}
}

// Equal reports whether a and o are the same address. It is nil-safe.
func (a *Address) Equal(o *Address) bool {
	if a == nil || o == nil {
		return a == o
	}
	return a.bytes == o.bytes
}

// String returns the EIP-55 mixed-case checksum encoding.
func (a *Address) String() string {
	return a.checksum()
}

// MarshalText encodes the address as its EIP-55 checksum string, so JSON of *Address and addressable values matches String.
func (a *Address) MarshalText() ([]byte, error) {
	return []byte(a.checksum()), nil
}

// UnmarshalText parses a hex address with or without a 0x prefix, as NewAddressFromHex does.
func (a *Address) UnmarshalText(b []byte) error {
	v, err := NewAddressFromHex(string(b))
	if err != nil {
		return err
	}
	a.bytes = v.bytes
	return nil
}

// Big returns the address's bytes interpreted as a big-endian integer.
func (a *Address) Big() *big.Int {
	return new(big.Int).SetBytes(a.bytes[:])
}

// checksum implements EIP-55: keccak256 of the lowercase hex (without the
// 0x prefix, as ASCII) decides, nibble by nibble, whether each hex letter
// in the address is upper- or lowercased.
func (a *Address) checksum() string {
	lower := encoding.Hex.Encode(a.bytes[:])
	digest := keccak.Hash256([]byte(lower)).Bytes()

	buf := []byte(lower)
	for i, c := range buf {
		if ops.IsLower(c) && digest[i/2]>>(4*(1-i%2))&0x0f >= 8 {
			buf[i] = c &^ 0x20
		}
	}
	return "0x" + string(buf)
}

var (
	// zeroAddress is the all-zero Address.
	zeroAddress = MustNewAddressFromHex("0x0000000000000000000000000000000000000000")

	// deadAddress is 0x000...dEaD, the de facto standard (not enforced by the
	// EVM) address tokens are sent to to be destroyed.
	deadAddress = MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
)

// ZeroAddress returns a copy of the all-zero address.
func ZeroAddress() *Address {
	return zeroAddress.Copy()
}

// DeadAddress returns a copy of the 0x000...dEaD burn address.
func DeadAddress() *Address {
	return deadAddress.Copy()
}
