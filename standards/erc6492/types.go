package erc6492

import (
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// WrappedSignature is an ERC-6492 signature: Factory is called with FactoryCalldata to deploy or prepare the account before Signature is checked with ERC-1271.
type WrappedSignature struct {
	Factory         *types.Address
	FactoryCalldata []byte
	Signature       []byte
}

func NewWrappedSignature(factory *types.Address, factoryCalldata, signature []byte) *WrappedSignature {
	return &WrappedSignature{
		Factory:         factory,
		FactoryCalldata: factoryCalldata,
		Signature:       signature,
	}
}

func (w *WrappedSignature) Validate() error {
	if w == nil {
		return fmt.Errorf("%w: wrapped signature is nil", bind.ErrInvalidRequest)
	}

	if w.Factory == nil {
		return fmt.Errorf("%w: factory is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// ValidateSigOffchainRequest is ValidateSigOffchain's constructor input: Signature may be ERC-6492 wrapped, ERC-1271 or a 65-byte ECDSA signature, and at least 32 bytes.
type ValidateSigOffchainRequest struct {
	Signer    *types.Address
	Hash      [32]byte
	Signature []byte
}

func NewValidateSigOffchainRequest(signer *types.Address, hash [32]byte, signature []byte) *ValidateSigOffchainRequest {
	return &ValidateSigOffchainRequest{
		Signer:    signer,
		Hash:      hash,
		Signature: signature,
	}
}

func (r *ValidateSigOffchainRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Signer.IsZero() {
		return fmt.Errorf("%w: signer is nil or the zero address", bind.ErrInvalidRequest)
	}

	if len(r.Signature) < len(MagicBytes) {
		return fmt.Errorf("%w: signature is %d bytes; the reference validator reads its last 32", bind.ErrInvalidRequest, len(r.Signature))
	}

	return nil
}

// IsValidSigRequest is isValidSig(signer, hash, signature)'s input on the UniversalSigValidator at Contract.
type IsValidSigRequest struct {
	Contract  *types.Address
	Signer    *types.Address
	Hash      [32]byte
	Signature []byte
}

func NewIsValidSigRequest(contract, signer *types.Address, hash [32]byte, signature []byte) *IsValidSigRequest {
	return &IsValidSigRequest{
		Contract:  contract,
		Signer:    signer,
		Hash:      hash,
		Signature: signature,
	}
}

func (r *IsValidSigRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Signer.IsZero() {
		return fmt.Errorf("%w: signer is nil or the zero address", bind.ErrInvalidRequest)
	}

	if len(r.Signature) < len(MagicBytes) {
		return fmt.Errorf("%w: signature is %d bytes; the reference validator reads its last 32", bind.ErrInvalidRequest, len(r.Signature))
	}

	return nil
}

// IsValidSigWithSideEffectsRequest is isValidSigWithSideEffects(signer, hash, signature)'s input on the UniversalSigValidator at Contract.
type IsValidSigWithSideEffectsRequest struct {
	Contract  *types.Address
	Signer    *types.Address
	Hash      [32]byte
	Signature []byte
}

func NewIsValidSigWithSideEffectsRequest(contract, signer *types.Address, hash [32]byte, signature []byte) *IsValidSigWithSideEffectsRequest {
	return &IsValidSigWithSideEffectsRequest{
		Contract:  contract,
		Signer:    signer,
		Hash:      hash,
		Signature: signature,
	}
}

func (r *IsValidSigWithSideEffectsRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Signer.IsZero() {
		return fmt.Errorf("%w: signer is nil or the zero address", bind.ErrInvalidRequest)
	}

	if len(r.Signature) < len(MagicBytes) {
		return fmt.Errorf("%w: signature is %d bytes; the reference validator reads its last 32", bind.ErrInvalidRequest, len(r.Signature))
	}

	return nil
}

// IsValidSigImplRequest is isValidSigImpl(signer, hash, signature, allowSideEffects, tryPrepare)'s input on the UniversalSigValidator at Contract.
type IsValidSigImplRequest struct {
	Contract         *types.Address
	Signer           *types.Address
	Hash             [32]byte
	Signature        []byte
	AllowSideEffects bool
	TryPrepare       bool
}

func NewIsValidSigImplRequest(contract, signer *types.Address, hash [32]byte, signature []byte, allowSideEffects, tryPrepare bool) *IsValidSigImplRequest {
	return &IsValidSigImplRequest{
		Contract:         contract,
		Signer:           signer,
		Hash:             hash,
		Signature:        signature,
		AllowSideEffects: allowSideEffects,
		TryPrepare:       tryPrepare,
	}
}

func (r *IsValidSigImplRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Signer.IsZero() {
		return fmt.Errorf("%w: signer is nil or the zero address", bind.ErrInvalidRequest)
	}

	if len(r.Signature) < len(MagicBytes) {
		return fmt.Errorf("%w: signature is %d bytes; the reference validator reads its last 32", bind.ErrInvalidRequest, len(r.Signature))
	}

	return nil
}
