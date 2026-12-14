package core

import (
	"errors"

	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// ErrSignerUnset is returned for a nil signer or one without a public key.
var ErrSignerUnset = errors.New("signer is nil or unset")

// Signer produces signatures over a digest. *types.PrivateKey satisfies
// it directly; other implementations (hardware wallets, KMS) sign the
// same way without exposing the private key itself.
type Signer interface {
	Sign(digest *types.Hash) (*types.Signature, error)
	PublicKey() *types.PublicKey
}

// SignerAddress returns the address s signs for, failing with ErrSignerUnset when s is nil or has no public key.
func SignerAddress(s Signer) (*types.Address, error) {
	if s == nil {
		return nil, ErrSignerUnset
	}
	pub := s.PublicKey()
	if pub.IsZero() {
		return nil, ErrSignerUnset
	}
	return PubkeyToAddress(pub), nil
}

// PubkeyToAddress returns the Ethereum address derived from pub: the last
// 20 bytes of keccak256(X || Y), the uncompressed point without its 0x04
// prefix.
func PubkeyToAddress(pub *types.PublicKey) *types.Address {
	point := pub.BytesUncompressed()[1:]
	digest := Keccak256(point)
	return types.NewAddressFromBytes(digest.Bytes()[12:])
}

// VerifyAddress reports whether sig, over digest, was produced by the
// private key for address.
func VerifyAddress(digest *types.Hash, sig *types.Signature, address *types.Address) (bool, error) {
	pub, err := sig.ECRecover(digest)
	if err != nil {
		return false, err
	}
	return PubkeyToAddress(pub).Equal(address), nil
}
