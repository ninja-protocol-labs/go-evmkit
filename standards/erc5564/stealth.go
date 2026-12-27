package erc5564

import (
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-lib-cryptography/secp256k1"
)

// GenerateStealthAddress derives a scheme 1 stealth address for meta with a fresh ephemeral key.
func GenerateStealthAddress(meta *MetaAddress) (*StealthAddress, error) {
	ephemeral, err := types.GeneratePrivateKey()
	if err != nil {
		return nil, fmt.Errorf("erc5564: generateStealthAddress: %w", err)
	}
	return DeriveStealthAddress(meta, ephemeral)
}

// DeriveStealthAddress derives a scheme 1 stealth address for meta with the given ephemeral key.
func DeriveStealthAddress(meta *MetaAddress, ephemeral *types.PrivateKey) (*StealthAddress, error) {
	if err := meta.Validate(); err != nil {
		return nil, fmt.Errorf("erc5564: deriveStealthAddress: %w", err)
	}
	if ephemeral.IsZero() {
		return nil, fmt.Errorf("erc5564: deriveStealthAddress: ephemeral key is unset")
	}

	h, err := hashSharedSecret(ephemeral, meta.Viewing)
	if err != nil {
		return nil, fmt.Errorf("erc5564: deriveStealthAddress: %w", err)
	}
	address, err := stealthAddressOf(meta.Spending, h)
	if err != nil {
		return nil, fmt.Errorf("erc5564: deriveStealthAddress: %w", err)
	}
	return NewStealthAddress(address, ephemeral.PublicKey(), h[0]), nil
}

// CheckStealthAddress reports whether stealth was derived for the recipient holding viewing and spending.
func CheckStealthAddress(stealth *types.Address, ephemeral *types.PublicKey, viewing *types.PrivateKey, spending *types.PublicKey) (bool, error) {
	if stealth == nil || ephemeral.IsZero() || viewing.IsZero() || spending.IsZero() {
		return false, fmt.Errorf("erc5564: checkStealthAddress: stealth address and keys must be set")
	}

	h, err := hashSharedSecret(viewing, ephemeral)
	if err != nil {
		return false, fmt.Errorf("erc5564: checkStealthAddress: %w", err)
	}
	address, err := stealthAddressOf(spending, h)
	if err != nil {
		return false, fmt.Errorf("erc5564: checkStealthAddress: %w", err)
	}
	return address.Equal(stealth), nil
}

// CheckAnnouncement reports whether ev is a scheme 1 announcement for the recipient, rejecting on the view tag first and never failing on a malformed log.
func CheckAnnouncement(ev *AnnouncementEvent, viewing *types.PrivateKey, spending *types.PublicKey) (bool, error) {
	if viewing.IsZero() || spending.IsZero() {
		return false, fmt.Errorf("erc5564: checkAnnouncement: viewing and spending keys must be set")
	}
	if ev == nil || ev.SchemeID == nil || !ops.BigEqInt(ev.SchemeID, SchemeIDSECP256k1) || ev.StealthAddress == nil || len(ev.Metadata) == 0 {
		return false, nil
	}

	ephemeral, err := types.NewPublicKeyFromBytes(ev.EphemeralPubKey)
	if err != nil {
		return false, nil
	}
	h, err := hashSharedSecret(viewing, ephemeral)
	if err != nil || h[0] != ev.Metadata[0] {
		return false, nil
	}
	address, err := stealthAddressOf(spending, h)
	if err != nil {
		return false, nil
	}
	return address.Equal(ev.StealthAddress), nil
}

// ComputeStealthKey returns the private key of stealth, checking that it derives to stealth.
func ComputeStealthKey(stealth *types.Address, ephemeral *types.PublicKey, viewing, spending *types.PrivateKey) (*types.PrivateKey, error) {
	if stealth == nil || ephemeral.IsZero() || viewing.IsZero() || spending.IsZero() {
		return nil, fmt.Errorf("erc5564: computeStealthKey: stealth address and keys must be set")
	}

	h, err := hashSharedSecret(viewing, ephemeral)
	if err != nil {
		return nil, fmt.Errorf("erc5564: computeStealthKey: %w", err)
	}
	sk, err := secp256k1.PrivateKeyFromBytes(spending.Bytes())
	if err != nil {
		return nil, fmt.Errorf("erc5564: computeStealthKey: %w", err)
	}
	tweaked, err := sk.TweakAdd(h[:])
	if err != nil {
		return nil, fmt.Errorf("erc5564: computeStealthKey: %w", err)
	}
	b := tweaked.Bytes()
	key, err := types.NewPrivateKeyFromBytes(b[:])
	if err != nil {
		return nil, fmt.Errorf("erc5564: computeStealthKey: %w", err)
	}
	if !core.PubkeyToAddress(key.PublicKey()).Equal(stealth) {
		return nil, fmt.Errorf("erc5564: computeStealthKey: %w", ErrStealthAddressMismatch)
	}
	return key, nil
}

// hashSharedSecret returns keccak256 of the compressed ECDH point k·pub, as the ScopeLift SDK hashes it.
func hashSharedSecret(k *types.PrivateKey, pub *types.PublicKey) ([32]byte, error) {
	var h [32]byte

	sk, err := secp256k1.PrivateKeyFromBytes(k.Bytes())
	if err != nil {
		return h, err
	}
	pk, err := secp256k1.PublicKeyFromBytes(pub.Bytes())
	if err != nil {
		return h, err
	}
	shared, err := sk.SharedPoint(pk)
	if err != nil {
		return h, err
	}
	b := shared.Bytes()
	return core.Keccak256(b[:]).Array(), nil
}

// stealthAddressOf returns the address of spending + h·G.
func stealthAddressOf(spending *types.PublicKey, h [32]byte) (*types.Address, error) {
	pk, err := secp256k1.PublicKeyFromBytes(spending.Bytes())
	if err != nil {
		return nil, err
	}
	tweaked, err := pk.TweakAdd(h[:])
	if err != nil {
		return nil, err
	}
	b := tweaked.Bytes()
	pub, err := types.NewPublicKeyFromBytes(b[:])
	if err != nil {
		return nil, err
	}
	return core.PubkeyToAddress(pub), nil
}
