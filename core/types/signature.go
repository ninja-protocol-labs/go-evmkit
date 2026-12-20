package types

import (
	"fmt"
	"math/big"
	"slices"

	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
	"github.com/ninja-protocol-labs/go-lib-cryptography/secp256k1"
)

const (
	// SignatureLength is the byte length of a recoverable (r ∥ s ∥ v) signature.
	SignatureLength = secp256k1.SignatureCompactLen + 1

	// CompactSignatureLength is the byte length of an EIP-2098 compact (r ∥ yParityAndS) signature.
	CompactSignatureLength = secp256k1.SignatureCompactLen
)

// Signature is a recoverable ECDSA signature: r, s and a recovery id.
type Signature struct {
	sig *secp256k1.Signature
	v   byte
}

// NewSignatureFromBytes parses a recoverable (r ∥ s ∥ v) signature; v is a recovery id 0/1 or the wallet form 27/28, since Ethereum accepts no other.
func NewSignatureFromBytes(b []byte) (*Signature, error) {
	if len(b) != SignatureLength {
		return nil, fmt.Errorf("types: invalid signature length: %d", len(b))
	}

	v := b[secp256k1.SignatureCompactLen]
	switch v {
	case 0, 1:
	case 27, 28:
		v -= 27
	default:
		return nil, fmt.Errorf("types: invalid signature recovery id: %d", v)
	}

	sig, err := secp256k1.SignatureFromBytes(b[:secp256k1.SignatureCompactLen])
	if err != nil {
		return nil, fmt.Errorf("types: invalid signature: %w", err)
	}
	return &Signature{
		sig: sig,
		v:   v,
	}, nil
}

// NewSignatureFromRSV builds a Signature from r, s and a recovery id v of 0 or 1.
func NewSignatureFromRSV(r, s *big.Int, v byte) (*Signature, error) {
	if !ops.IsUint(r, 256) || !ops.IsUint(s, 256) {
		return nil, fmt.Errorf("types: invalid signature: r or s is not a uint256")
	}
	if v > 1 {
		return nil, fmt.Errorf("types: invalid signature recovery id: %d", v)
	}
	return NewSignatureFromBytes(slices.Concat(
		r.FillBytes(make([]byte, secp256k1.SignatureScalarLen)),
		s.FillBytes(make([]byte, secp256k1.SignatureScalarLen)),
		[]byte{v},
	))
}

// NewSignatureFromHex parses a hex-encoded recoverable signature (with or without a 0x prefix).
func NewSignatureFromHex(s string) (*Signature, error) {
	b, err := encoding.Hex.Decode(s)
	if err != nil {
		return nil, fmt.Errorf("types: invalid signature hex: %w", err)
	}
	return NewSignatureFromBytes(b)
}

// NewSignatureFromBig builds a Signature from its recoverable (r ∥ s ∥ v) encoding interpreted as a big-endian integer.
func NewSignatureFromBig(n *big.Int) (*Signature, error) {
	if !ops.IsUint(n, SignatureLength*8) {
		return nil, fmt.Errorf("types: invalid signature: nil, negative or too large")
	}
	return NewSignatureFromBytes(n.FillBytes(make([]byte, SignatureLength)))
}

// Bytes returns the recoverable encoding, r ∥ s ∥ v, as a copy.
func (s *Signature) Bytes() []byte {
	rs := s.sig.Bytes()
	return slices.Concat(rs[:], []byte{s.v})
}

// LegacyBytes returns the recoverable encoding, r ∥ s ∥ v, with v in its legacy (27/28) form.
func (s *Signature) LegacyBytes() []byte {
	b := s.Bytes()
	b[SignatureLength-1] = s.LegacyVByte()
	return b
}

// Big returns the recoverable encoding, r ∥ s ∥ v, interpreted as a big-endian integer.
func (s *Signature) Big() *big.Int {
	return new(big.Int).SetBytes(s.Bytes())
}

// RBytes returns r as a 32-byte big-endian array.
func (s *Signature) RBytes() [secp256k1.SignatureScalarLen]byte {
	rs := s.sig.Bytes()
	return [secp256k1.SignatureScalarLen]byte(rs[:secp256k1.SignatureScalarLen])
}

// SBytes returns s as a 32-byte big-endian array.
func (s *Signature) SBytes() [secp256k1.SignatureScalarLen]byte {
	rs := s.sig.Bytes()
	return [secp256k1.SignatureScalarLen]byte(rs[secp256k1.SignatureScalarLen:])
}

// R returns the signature's r value.
func (s *Signature) R() *big.Int {
	r := s.RBytes()
	return new(big.Int).SetBytes(r[:])
}

// S returns the signature's s value.
func (s *Signature) S() *big.Int {
	b := s.SBytes()
	return new(big.Int).SetBytes(b[:])
}

// V returns the recovery id (0 or 1).
func (s *Signature) V() *big.Int {
	return new(big.Int).SetUint64(uint64(s.v))
}

// RecoveryID returns the recovery id, always 0 or 1.
func (s *Signature) RecoveryID() byte {
	return s.v
}

// LegacyV returns the recovery id encoded as a pre-EIP-155 legacy transaction v value.
func (s *Signature) LegacyV() *big.Int {
	return big.NewInt(int64(s.LegacyVByte()))
}

// LegacyVByte returns the legacy v as a byte, RecoveryID() + 27, the uint8 v that permit-style calls take.
func (s *Signature) LegacyVByte() byte {
	return s.v + 27
}

// EIP155V returns the recovery id encoded as an EIP-155 transaction v value for the given chain id.
func (s *Signature) EIP155V(chainID *big.Int) *big.Int {
	v := new(big.Int).Lsh(chainID, 1)
	return v.Add(v, big.NewInt(int64(s.v)+35))
}

// CompactBytes returns the EIP-2098 compact encoding: r ∥ s, with the top bit of s set to the recovery id.
func (s *Signature) CompactBytes() []byte {
	rs := s.sig.Bytes()
	compact := rs[:]
	if s.v == 1 {
		compact[secp256k1.SignatureScalarLen] |= 0x80
	}
	return compact
}

// NewSignatureFromCompact parses an EIP-2098 compact (r ∥ yParityAndS) signature.
func NewSignatureFromCompact(b []byte) (*Signature, error) {
	if len(b) != CompactSignatureLength {
		return nil, fmt.Errorf("types: invalid compact signature length: %d", len(b))
	}

	ss := slices.Clone(b[secp256k1.SignatureScalarLen:])

	var v byte
	if ss[0]&0x80 != 0 {
		v = 1
		ss[0] &^= 0x80
	}

	return NewSignatureFromBytes(slices.Concat(b[:secp256k1.SignatureScalarLen], ss, []byte{v}))
}

// Equal reports whether sig and o hold the same r, s and recovery id. It is nil-safe.
func (s *Signature) Equal(o *Signature) bool {
	if s == nil || o == nil {
		return s == o
	}
	return s.sig.Equal(o.sig) && s.v == o.v
}

// IsZero reports whether the signature is nil or unset.
func (s *Signature) IsZero() bool {
	return s == nil || s.sig.IsZero()
}

// Copy returns an independent copy of s, or nil when s is nil.
func (s *Signature) Copy() *Signature {
	if s == nil {
		return nil
	}
	cp := &Signature{v: s.v}
	if s.sig != nil {
		sig := *s.sig
		cp.sig = &sig
	}
	return cp
}

// IsLowS reports whether s is at most n/2, the form EIP-2 and secp256k1 recovery require.
func (s *Signature) IsLowS() bool {
	return s.sig.IsLowS()
}

// String returns the recoverable encoding as lowercase hex.
func (s *Signature) String() string {
	return encoding.Hex.EncodePrefixed(s.Bytes())
}

// ECRecover returns the public key that produced sig over digest.
func (s *Signature) ECRecover(digest *Hash) (*PublicKey, error) {
	if s == nil {
		return nil, fmt.Errorf("types: ecrecover: nil signature")
	}

	k, err := secp256k1.Recover(digest.Bytes(), s.sig, s.v)
	if err != nil {
		return nil, fmt.Errorf("types: ecrecover: %w", err)
	}
	return &PublicKey{
		key: k,
	}, nil
}
