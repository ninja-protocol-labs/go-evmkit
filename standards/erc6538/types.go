package erc6538

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip712"
)

// DomainName and DomainVersion are the registry's fixed EIP-712 domain fields.
const (
	DomainName    = "ERC6538Registry"
	DomainVersion = "1.0"
)

const (
	registryEntryType      = "Erc6538RegistryEntry"
	schemeIDName           = "schemeId"
	stealthMetaAddressName = "stealthMetaAddress"
	nonceName              = "nonce"
)

var registryEntryTypes = eip712.NewTypes(registryEntryType,
	eip712.NewField(schemeIDName, abi.Uint256.String()),
	eip712.NewField(stealthMetaAddressName, abi.Bytes.String()),
	eip712.NewField(nonceName, abi.Uint256.String()),
)

// NewDomain returns the EIP-712 domain of the registry at contract on chainID.
func NewDomain(chainID *big.Int, contract *types.Address) *eip712.Domain {
	return eip712.NewDomain(DomainName, DomainVersion, chainID, contract, nil)
}

// RegistryEntry is what a registrant signs to let anyone register StealthMetaAddress for them at Nonce.
type RegistryEntry struct {
	SchemeID           *big.Int
	StealthMetaAddress []byte
	Nonce              *big.Int
}

func NewRegistryEntry(schemeID *big.Int, stealthMetaAddress []byte, nonce *big.Int) *RegistryEntry {
	return &RegistryEntry{
		SchemeID:           schemeID,
		StealthMetaAddress: stealthMetaAddress,
		Nonce:              nonce,
	}
}

func (e *RegistryEntry) Validate() error {
	if e == nil {
		return fmt.Errorf("%w: entry is nil", bind.ErrInvalidRequest)
	}

	if e.SchemeID == nil || e.SchemeID.Sign() < 0 || e.SchemeID.BitLen() > 256 {
		return fmt.Errorf("%w: schemeId must be a uint256", bind.ErrInvalidRequest)
	}

	if e.Nonce == nil || e.Nonce.Sign() < 0 || e.Nonce.BitLen() > 256 {
		return fmt.Errorf("%w: nonce must be a uint256", bind.ErrInvalidRequest)
	}

	return nil
}

// Hash returns the EIP-712 digest of e under domain, as registerKeysOnBehalf checks it.
func (e *RegistryEntry) Hash(domain *eip712.Domain) (*types.Hash, error) {
	if err := e.Validate(); err != nil {
		return nil, fmt.Errorf("erc6538: hash: %w", err)
	}

	stealthMetaAddress := e.StealthMetaAddress
	if stealthMetaAddress == nil {
		stealthMetaAddress = []byte{}
	}
	h, err := eip712.Hash(domain, registryEntryType, registryEntryTypes, eip712.Message{
		schemeIDName:           e.SchemeID,
		stealthMetaAddressName: stealthMetaAddress,
		nonceName:              e.Nonce,
	})
	if err != nil {
		return nil, fmt.Errorf("erc6538: hash: %w", err)
	}
	return h, nil
}

// Sign returns signer's signature over e's digest under domain, to be sent with LegacyBytes for an EOA registrant.
func (e *RegistryEntry) Sign(domain *eip712.Domain, signer core.Signer) (*types.Signature, error) {
	digest, err := e.Hash(domain)
	if err != nil {
		return nil, err
	}

	if signer == nil {
		return nil, fmt.Errorf("erc6538: sign: %w", core.ErrSignerUnset)
	}
	sig, err := signer.Sign(digest)
	if err != nil {
		return nil, fmt.Errorf("erc6538: sign: %w", err)
	}
	return sig, nil
}

// ContractRequest is a read on Contract that takes no arguments.
type ContractRequest struct {
	Contract *types.Address
}

func NewContractRequest(contract *types.Address) *ContractRequest {
	return &ContractRequest{
		Contract: contract,
	}
}

func (r *ContractRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// NonceOfRequest is nonceOf(Registrant) on Contract.
type NonceOfRequest struct {
	Contract   *types.Address
	Registrant *types.Address
}

func NewNonceOfRequest(contract, registrant *types.Address) *NonceOfRequest {
	return &NonceOfRequest{
		Contract:   contract,
		Registrant: registrant,
	}
}

func (r *NonceOfRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Registrant == nil {
		return fmt.Errorf("%w: registrant is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// StealthMetaAddressOfRequest is stealthMetaAddressOf(Registrant, SchemeID) on Contract.
type StealthMetaAddressOfRequest struct {
	Contract   *types.Address
	Registrant *types.Address
	SchemeID   *big.Int
}

func NewStealthMetaAddressOfRequest(contract, registrant *types.Address, schemeID *big.Int) *StealthMetaAddressOfRequest {
	return &StealthMetaAddressOfRequest{
		Contract:   contract,
		Registrant: registrant,
		SchemeID:   schemeID,
	}
}

func (r *StealthMetaAddressOfRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Registrant == nil {
		return fmt.Errorf("%w: registrant is nil", bind.ErrInvalidRequest)
	}

	if r.SchemeID == nil || r.SchemeID.Sign() < 0 || r.SchemeID.BitLen() > 256 {
		return fmt.Errorf("%w: schemeId must be a uint256", bind.ErrInvalidRequest)
	}

	return nil
}

// RegisterKeysRequest is registerKeys on Contract for the sender, where an empty StealthMetaAddress clears it.
type RegisterKeysRequest struct {
	Contract           *types.Address
	SchemeID           *big.Int
	StealthMetaAddress []byte
}

func NewRegisterKeysRequest(contract *types.Address, schemeID *big.Int, stealthMetaAddress []byte) *RegisterKeysRequest {
	return &RegisterKeysRequest{
		Contract:           contract,
		SchemeID:           schemeID,
		StealthMetaAddress: stealthMetaAddress,
	}
}

func (r *RegisterKeysRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.SchemeID == nil || r.SchemeID.Sign() < 0 || r.SchemeID.BitLen() > 256 {
		return fmt.Errorf("%w: schemeId must be a uint256", bind.ErrInvalidRequest)
	}

	return nil
}

// RegisterKeysOnBehalfRequest is registerKeysOnBehalf on Contract with Registrant's EOA or ERC-1271 Signature over the RegistryEntry.
type RegisterKeysOnBehalfRequest struct {
	Contract           *types.Address
	Registrant         *types.Address
	SchemeID           *big.Int
	Signature          []byte
	StealthMetaAddress []byte
}

func NewRegisterKeysOnBehalfRequest(contract, registrant *types.Address, schemeID *big.Int, signature, stealthMetaAddress []byte) *RegisterKeysOnBehalfRequest {
	return &RegisterKeysOnBehalfRequest{
		Contract:           contract,
		Registrant:         registrant,
		SchemeID:           schemeID,
		Signature:          signature,
		StealthMetaAddress: stealthMetaAddress,
	}
}

func (r *RegisterKeysOnBehalfRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Registrant == nil {
		return fmt.Errorf("%w: registrant is nil", bind.ErrInvalidRequest)
	}

	if r.SchemeID == nil || r.SchemeID.Sign() < 0 || r.SchemeID.BitLen() > 256 {
		return fmt.Errorf("%w: schemeId must be a uint256", bind.ErrInvalidRequest)
	}

	if len(r.Signature) == 0 {
		return fmt.Errorf("%w: signature is empty", bind.ErrInvalidRequest)
	}

	return nil
}

// StealthMetaAddressSetEvent is StealthMetaAddressSet: Registrant registered StealthMetaAddress under SchemeID.
type StealthMetaAddressSetEvent struct {
	Contract           *types.Address
	Registrant         *types.Address
	SchemeID           *big.Int
	StealthMetaAddress []byte
}

func NewStealthMetaAddressSetEvent(contract, registrant *types.Address, schemeID *big.Int, stealthMetaAddress []byte) *StealthMetaAddressSetEvent {
	return &StealthMetaAddressSetEvent{
		Contract:           contract,
		Registrant:         registrant,
		SchemeID:           schemeID,
		StealthMetaAddress: stealthMetaAddress,
	}
}

// NonceIncrementedEvent is NonceIncremented: Registrant's nonce is now NewNonce.
type NonceIncrementedEvent struct {
	Contract   *types.Address
	Registrant *types.Address
	NewNonce   *big.Int
}

func NewNonceIncrementedEvent(contract, registrant *types.Address, newNonce *big.Int) *NonceIncrementedEvent {
	return &NonceIncrementedEvent{
		Contract:   contract,
		Registrant: registrant,
		NewNonce:   newNonce,
	}
}
