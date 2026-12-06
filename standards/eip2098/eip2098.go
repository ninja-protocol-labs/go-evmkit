// Package eip2098 converts secp256k1 signatures to and from EIP-2098 compact form: r ∥ yParityAndS, 64 bytes instead of 65.
package eip2098

import (
	"errors"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

var (
	ErrInvalidLength     = errors.New("invalid signature length")
	ErrInvalidRecoveryID = errors.New("invalid recovery id")
	ErrHighS             = errors.New("s is not in the lower half of the curve order")
)

// Compact returns sig as r ∥ yParityAndS; s above n/2 is rejected, since EIP-2098 and secp256k1 recovery require low-s.
func Compact(sig *types.Signature) ([]byte, error) {
	if sig.IsZero() {
		return nil, fmt.Errorf("eip2098: compact: signature is nil or empty")
	}
	if !sig.IsLowS() {
		return nil, fmt.Errorf("eip2098: compact: %w", ErrHighS)
	}
	if sig.V().Uint64() > 1 {
		return nil, fmt.Errorf("eip2098: compact: %w: %s", ErrInvalidRecoveryID, sig.V())
	}

	compact, err := sig.CompactBytes()
	if err != nil {
		return nil, fmt.Errorf("eip2098: compact: %w", err)
	}
	return compact, nil
}

// Expand parses a compact signature into a signature with recovery id 0 or 1.
func Expand(compact []byte) (*types.Signature, error) {
	if len(compact) != types.CompactSignatureLength {
		return nil, fmt.Errorf("eip2098: expand: %w: %d", ErrInvalidLength, len(compact))
	}

	sig, err := types.NewSignatureFromCompact(compact)
	if err != nil {
		return nil, fmt.Errorf("eip2098: expand: %w", err)
	}
	return sig, nil
}

// ToCompact converts a 65-byte r ∥ s ∥ v signature (v 0/1 or 27/28) to compact form.
func ToCompact(signature []byte) ([]byte, error) {
	if len(signature) != types.SignatureLength {
		return nil, fmt.Errorf("eip2098: toCompact: %w: %d", ErrInvalidLength, len(signature))
	}

	normalized := append([]byte{}, signature...)
	switch v := normalized[types.SignatureLength-1]; v {
	case 0, 1:
	case 27, 28:
		normalized[types.SignatureLength-1] = v - 27
	default:
		return nil, fmt.Errorf("eip2098: toCompact: %w: %d", ErrInvalidRecoveryID, v)
	}

	sig, err := types.NewSignatureFromBytes(normalized)
	if err != nil {
		return nil, fmt.Errorf("eip2098: toCompact: %w", err)
	}
	compact, err := Compact(sig)
	if err != nil {
		return nil, fmt.Errorf("eip2098: toCompact: %w", err)
	}
	return compact, nil
}

// FromCompact converts a compact signature to 65-byte r ∥ s ∥ v with v 27/28, the form ecrecover-style verifiers take.
func FromCompact(compact []byte) ([]byte, error) {
	sig, err := Expand(compact)
	if err != nil {
		return nil, fmt.Errorf("eip2098: fromCompact: %w", err)
	}
	return sig.LegacyBytes(), nil
}

// IsCompact reports whether signature has the compact length; it does not validate r or s.
func IsCompact(signature []byte) bool {
	return len(signature) == types.CompactSignatureLength
}
