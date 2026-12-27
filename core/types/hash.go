package types

import (
	"fmt"
	"math/big"
	"slices"

	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

// HashLength is the size of a 32-byte hash in bytes.
const HashLength = 32

// Hash is a 32-byte hash value.
type Hash struct {
	bytes [HashLength]byte
}

// NewHashFromBytes builds a Hash from raw bytes, normalizing to HashLength.
func NewHashFromBytes(b []byte) *Hash {
	h := new(Hash)
	h.SetBytes(b)
	return h
}

// NewHashFromHex parses a hex string (with or without a 0x prefix) into a Hash.
func NewHashFromHex(s string) (*Hash, error) {
	b, err := encoding.Hex.Decode(s)
	if err != nil {
		return nil, fmt.Errorf("types: invalid hash hex: %w", err)
	}
	if len(b) != HashLength {
		return nil, fmt.Errorf("types: invalid hash length: %d", len(b))
	}
	return NewHashFromBytes(b), nil
}

// MustNewHashFromHex is NewHashFromHex for constants, panicking on an invalid string.
func MustNewHashFromHex(s string) *Hash {
	a, err := NewHashFromHex(s)
	if err != nil {
		panic("failed to NewHashFromHex: " + err.Error())
	}
	return a
}

// NewHashFromBig builds a Hash from a big-endian integer.
func NewHashFromBig(n *big.Int) *Hash {
	return NewHashFromBytes(n.Bytes())
}

// IsHexHash reports whether s is a validly formatted hash (with or without a 0x prefix).
func IsHexHash(s string) bool {
	b, err := encoding.Hex.Decode(s)
	return err == nil && len(b) == HashLength
}

// SetBytes replaces the hash with b, left-padding or right-truncating to HashLength.
func (h *Hash) SetBytes(b []byte) {
	if len(b) > len(h.bytes) {
		b = b[len(b)-HashLength:]
	}
	h.bytes = [HashLength]byte{}
	copy(h.bytes[HashLength-len(b):], b)
}

// Copy returns an independent Hash with the same bytes, safe to mutate
// via SetBytes without affecting h.
func (h *Hash) Copy() *Hash {
	return &Hash{
		bytes: h.bytes,
	}
}

// Bytes returns a copy of the hash's raw bytes.
func (h *Hash) Bytes() []byte {
	return slices.Clone(h.bytes[:])
}

// Array returns the hash as a fixed-size array.
func (h *Hash) Array() [HashLength]byte {
	return h.bytes
}

// IsZero reports whether the hash is nil or the all-zero hash.
func (h *Hash) IsZero() bool {
	return h == nil || h.bytes == [HashLength]byte{}
}

// Equal reports whether h and o are the same hash. It is nil-safe.
func (h *Hash) Equal(o *Hash) bool {
	if h == nil || o == nil {
		return h == o
	}
	return h.bytes == o.bytes
}

// Big returns the hash's bytes interpreted as a big-endian integer.
func (h *Hash) Big() *big.Int {
	return new(big.Int).SetBytes(h.bytes[:])
}

// String returns the lowercase hex encoding of the hash.
func (h *Hash) String() string {
	return encoding.Hex.EncodePrefixed(h.bytes[:])
}

// MarshalText encodes the hash as its lowercase 0x hex string, so JSON of *Hash and addressable values matches String.
func (h *Hash) MarshalText() ([]byte, error) {
	return []byte(encoding.Hex.EncodePrefixed(h.bytes[:])), nil
}

// UnmarshalText parses a hex hash with or without a 0x prefix, as NewHashFromHex does.
func (h *Hash) UnmarshalText(b []byte) error {
	v, err := NewHashFromHex(string(b))
	if err != nil {
		return err
	}
	h.bytes = v.bytes
	return nil
}
