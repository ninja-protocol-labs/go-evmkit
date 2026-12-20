package erc3009

import (
	"crypto/rand"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip712"
)

const (
	transferWithAuthorizationType = "TransferWithAuthorization"
	receiveWithAuthorizationType  = "ReceiveWithAuthorization"
	cancelAuthorizationType       = "CancelAuthorization"

	fromName        = "from"
	toName          = "to"
	valueName       = "value"
	validAfterName  = "validAfter"
	validBeforeName = "validBefore"
	nonceName       = "nonce"
	authorizerName  = "authorizer"
)

// EIP-712 schemas for the three ERC-3009 messages.
var (
	transferWithAuthorizationTypes = eip712.NewTypes(transferWithAuthorizationType,
		eip712.NewField(fromName, abi.Address.String()),
		eip712.NewField(toName, abi.Address.String()),
		eip712.NewField(valueName, abi.Uint256.String()),
		eip712.NewField(validAfterName, abi.Uint256.String()),
		eip712.NewField(validBeforeName, abi.Uint256.String()),
		eip712.NewField(nonceName, abi.Bytes32.String()),
	)
	receiveWithAuthorizationTypes = eip712.NewTypes(receiveWithAuthorizationType,
		eip712.NewField(fromName, abi.Address.String()),
		eip712.NewField(toName, abi.Address.String()),
		eip712.NewField(valueName, abi.Uint256.String()),
		eip712.NewField(validAfterName, abi.Uint256.String()),
		eip712.NewField(validBeforeName, abi.Uint256.String()),
		eip712.NewField(nonceName, abi.Bytes32.String()),
	)
	cancelAuthorizationTypes = eip712.NewTypes(cancelAuthorizationType,
		eip712.NewField(authorizerName, abi.Address.String()),
		eip712.NewField(nonceName, abi.Bytes32.String()),
	)
)

// NewNonce returns a random 32-byte nonce, as ERC-3009 expects instead of a sequential one.
func NewNonce() (*types.Hash, error) {
	var b [32]byte
	if _, err := rand.Read(b[:]); err != nil {
		return nil, fmt.Errorf("erc3009: newNonce: %w", err)
	}
	return types.NewHashFromBytes(b[:]), nil
}

// TransferWithAuthorization is the signed message letting anyone move Value from From to To within (ValidAfter, ValidBefore) unix seconds.
type TransferWithAuthorization struct {
	From        *types.Address
	To          *types.Address
	Value       *big.Int
	ValidAfter  *big.Int
	ValidBefore *big.Int
	Nonce       *types.Hash
}

func NewTransferWithAuthorization(from, to *types.Address, value, validAfter, validBefore *big.Int, nonce *types.Hash) *TransferWithAuthorization {
	return &TransferWithAuthorization{
		From:        from,
		To:          to,
		Value:       value,
		ValidAfter:  validAfter,
		ValidBefore: validBefore,
		Nonce:       nonce,
	}
}

func (a *TransferWithAuthorization) Validate() error {
	if a == nil {
		return fmt.Errorf("%w: authorization is nil", bind.ErrInvalidRequest)
	}

	if a.From == nil {
		return fmt.Errorf("%w: from is nil", bind.ErrInvalidRequest)
	}

	if a.To == nil {
		return fmt.Errorf("%w: to is nil", bind.ErrInvalidRequest)
	}

	if a.Value == nil {
		return fmt.Errorf("%w: value is nil", bind.ErrInvalidRequest)
	}

	if a.ValidAfter == nil {
		return fmt.Errorf("%w: validAfter is nil", bind.ErrInvalidRequest)
	}

	if a.ValidBefore == nil {
		return fmt.Errorf("%w: validBefore is nil", bind.ErrInvalidRequest)
	}

	if ops.BigGte(a.ValidAfter, a.ValidBefore) {
		return fmt.Errorf("%w: validAfter %s is not before validBefore %s", bind.ErrInvalidRequest, a.ValidAfter, a.ValidBefore)
	}

	if a.Nonce == nil {
		return fmt.Errorf("%w: nonce is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// Hash returns the signable EIP-712 digest for a under domain, which EIP712Domain reads when the token supports ERC-5267.
func (a *TransferWithAuthorization) Hash(domain *eip712.Domain) (*types.Hash, error) {
	if err := a.Validate(); err != nil {
		return nil, fmt.Errorf("erc3009: hash: %w", err)
	}

	h, err := eip712.Hash(domain, transferWithAuthorizationType, transferWithAuthorizationTypes, eip712.Message{
		fromName:        a.From,
		toName:          a.To,
		valueName:       a.Value,
		validAfterName:  a.ValidAfter,
		validBeforeName: a.ValidBefore,
		nonceName:       a.Nonce.Bytes(),
	})
	if err != nil {
		return nil, fmt.Errorf("erc3009: hash: %w", err)
	}
	return h, nil
}

// Sign returns signer's signature over a's EIP-712 digest under domain with the legacy v (27/28) encoders send.
func (a *TransferWithAuthorization) Sign(domain *eip712.Domain, signer core.Signer) (*types.Signature, error) {
	digest, err := a.Hash(domain)
	if err != nil {
		return nil, err
	}

	if signer == nil {
		return nil, fmt.Errorf("erc3009: sign: %w", core.ErrSignerUnset)
	}
	sig, err := signer.Sign(digest)
	if err != nil {
		return nil, fmt.Errorf("erc3009: sign: %w", err)
	}
	return sig, nil
}

// ReceiveWithAuthorization is TransferWithAuthorization that only To may submit, so a front-runner cannot use it elsewhere.
type ReceiveWithAuthorization struct {
	From        *types.Address
	To          *types.Address
	Value       *big.Int
	ValidAfter  *big.Int
	ValidBefore *big.Int
	Nonce       *types.Hash
}

func NewReceiveWithAuthorization(from, to *types.Address, value, validAfter, validBefore *big.Int, nonce *types.Hash) *ReceiveWithAuthorization {
	return &ReceiveWithAuthorization{
		From:        from,
		To:          to,
		Value:       value,
		ValidAfter:  validAfter,
		ValidBefore: validBefore,
		Nonce:       nonce,
	}
}

func (a *ReceiveWithAuthorization) Validate() error {
	if a == nil {
		return fmt.Errorf("%w: authorization is nil", bind.ErrInvalidRequest)
	}

	if a.From == nil {
		return fmt.Errorf("%w: from is nil", bind.ErrInvalidRequest)
	}

	if a.To == nil {
		return fmt.Errorf("%w: to is nil", bind.ErrInvalidRequest)
	}

	if a.Value == nil {
		return fmt.Errorf("%w: value is nil", bind.ErrInvalidRequest)
	}

	if a.ValidAfter == nil {
		return fmt.Errorf("%w: validAfter is nil", bind.ErrInvalidRequest)
	}

	if a.ValidBefore == nil {
		return fmt.Errorf("%w: validBefore is nil", bind.ErrInvalidRequest)
	}

	if ops.BigGte(a.ValidAfter, a.ValidBefore) {
		return fmt.Errorf("%w: validAfter %s is not before validBefore %s", bind.ErrInvalidRequest, a.ValidAfter, a.ValidBefore)
	}

	if a.Nonce == nil {
		return fmt.Errorf("%w: nonce is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// Hash returns the signable EIP-712 digest for a under domain, like TransferWithAuthorization.Hash.
func (a *ReceiveWithAuthorization) Hash(domain *eip712.Domain) (*types.Hash, error) {
	if err := a.Validate(); err != nil {
		return nil, fmt.Errorf("erc3009: hash: %w", err)
	}

	h, err := eip712.Hash(domain, receiveWithAuthorizationType, receiveWithAuthorizationTypes, eip712.Message{
		fromName:        a.From,
		toName:          a.To,
		valueName:       a.Value,
		validAfterName:  a.ValidAfter,
		validBeforeName: a.ValidBefore,
		nonceName:       a.Nonce.Bytes(),
	})
	if err != nil {
		return nil, fmt.Errorf("erc3009: hash: %w", err)
	}
	return h, nil
}

// Sign returns signer's signature over a's EIP-712 digest under domain.
func (a *ReceiveWithAuthorization) Sign(domain *eip712.Domain, signer core.Signer) (*types.Signature, error) {
	digest, err := a.Hash(domain)
	if err != nil {
		return nil, err
	}

	if signer == nil {
		return nil, fmt.Errorf("erc3009: sign: %w", core.ErrSignerUnset)
	}
	sig, err := signer.Sign(digest)
	if err != nil {
		return nil, fmt.Errorf("erc3009: sign: %w", err)
	}
	return sig, nil
}

// CancelAuthorization is the signed message that burns Authorizer's unused Nonce.
type CancelAuthorization struct {
	Authorizer *types.Address
	Nonce      *types.Hash
}

func NewCancelAuthorization(authorizer *types.Address, nonce *types.Hash) *CancelAuthorization {
	return &CancelAuthorization{
		Authorizer: authorizer,
		Nonce:      nonce,
	}
}

func (a *CancelAuthorization) Validate() error {
	if a == nil {
		return fmt.Errorf("%w: authorization is nil", bind.ErrInvalidRequest)
	}

	if a.Authorizer == nil {
		return fmt.Errorf("%w: authorizer is nil", bind.ErrInvalidRequest)
	}

	if a.Nonce == nil {
		return fmt.Errorf("%w: nonce is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// Hash returns the signable EIP-712 digest for a under domain.
func (a *CancelAuthorization) Hash(domain *eip712.Domain) (*types.Hash, error) {
	if err := a.Validate(); err != nil {
		return nil, fmt.Errorf("erc3009: hash: %w", err)
	}

	h, err := eip712.Hash(domain, cancelAuthorizationType, cancelAuthorizationTypes, eip712.Message{
		authorizerName: a.Authorizer,
		nonceName:      a.Nonce.Bytes(),
	})
	if err != nil {
		return nil, fmt.Errorf("erc3009: hash: %w", err)
	}
	return h, nil
}

// Sign returns signer's signature over a's EIP-712 digest under domain.
func (a *CancelAuthorization) Sign(domain *eip712.Domain, signer core.Signer) (*types.Signature, error) {
	digest, err := a.Hash(domain)
	if err != nil {
		return nil, err
	}

	if signer == nil {
		return nil, fmt.Errorf("erc3009: sign: %w", core.ErrSignerUnset)
	}
	sig, err := signer.Sign(digest)
	if err != nil {
		return nil, fmt.Errorf("erc3009: sign: %w", err)
	}
	return sig, nil
}

// AuthorizationStateRequest is authorizationState(authorizer, nonce)'s input on Contract.
type AuthorizationStateRequest struct {
	Contract   *types.Address
	Authorizer *types.Address
	Nonce      *types.Hash
}

func NewAuthorizationStateRequest(contract, authorizer *types.Address, nonce *types.Hash) *AuthorizationStateRequest {
	return &AuthorizationStateRequest{
		Contract:   contract,
		Authorizer: authorizer,
		Nonce:      nonce,
	}
}

func (r *AuthorizationStateRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Authorizer == nil {
		return fmt.Errorf("%w: authorizer is nil", bind.ErrInvalidRequest)
	}

	if r.Nonce == nil {
		return fmt.Errorf("%w: nonce is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// TransferWithAuthorizationRequest relays Authorization, signed by its From, to Contract, and any sender may submit it.
type TransferWithAuthorizationRequest struct {
	Contract      *types.Address
	Authorization *TransferWithAuthorization
	Signature     *types.Signature
}

func NewTransferWithAuthorizationRequest(contract *types.Address, authorization *TransferWithAuthorization, signature *types.Signature) *TransferWithAuthorizationRequest {
	return &TransferWithAuthorizationRequest{
		Contract:      contract,
		Authorization: authorization,
		Signature:     signature,
	}
}

func (r *TransferWithAuthorizationRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if err := r.Authorization.Validate(); err != nil {
		return err
	}

	if r.Signature.IsZero() {
		return fmt.Errorf("%w: signature is nil or empty", bind.ErrInvalidRequest)
	}

	return nil
}

// ReceiveWithAuthorizationRequest submits Authorization to Contract, where the sender must be Authorization.To.
type ReceiveWithAuthorizationRequest struct {
	Contract      *types.Address
	Authorization *ReceiveWithAuthorization
	Signature     *types.Signature
}

func NewReceiveWithAuthorizationRequest(contract *types.Address, authorization *ReceiveWithAuthorization, signature *types.Signature) *ReceiveWithAuthorizationRequest {
	return &ReceiveWithAuthorizationRequest{
		Contract:      contract,
		Authorization: authorization,
		Signature:     signature,
	}
}

func (r *ReceiveWithAuthorizationRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if err := r.Authorization.Validate(); err != nil {
		return err
	}

	if r.Signature.IsZero() {
		return fmt.Errorf("%w: signature is nil or empty", bind.ErrInvalidRequest)
	}

	return nil
}

// CancelAuthorizationRequest relays Authorization, signed by its Authorizer, to Contract.
type CancelAuthorizationRequest struct {
	Contract      *types.Address
	Authorization *CancelAuthorization
	Signature     *types.Signature
}

func NewCancelAuthorizationRequest(contract *types.Address, authorization *CancelAuthorization, signature *types.Signature) *CancelAuthorizationRequest {
	return &CancelAuthorizationRequest{
		Contract:      contract,
		Authorization: authorization,
		Signature:     signature,
	}
}

func (r *CancelAuthorizationRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if err := r.Authorization.Validate(); err != nil {
		return err
	}

	if r.Signature.IsZero() {
		return fmt.Errorf("%w: signature is nil or empty", bind.ErrInvalidRequest)
	}

	return nil
}

// AuthorizationUsedEvent is IERC3009's AuthorizationUsed(address indexed authorizer, bytes32 indexed nonce).
type AuthorizationUsedEvent struct {
	Contract   *types.Address
	Authorizer *types.Address
	Nonce      *types.Hash
}

func NewAuthorizationUsedEvent(contract, authorizer *types.Address, nonce *types.Hash) *AuthorizationUsedEvent {
	return &AuthorizationUsedEvent{
		Contract:   contract,
		Authorizer: authorizer,
		Nonce:      nonce,
	}
}

// AuthorizationCanceledEvent is IERC3009Cancel's AuthorizationCanceled(address indexed authorizer, bytes32 indexed nonce).
type AuthorizationCanceledEvent struct {
	Contract   *types.Address
	Authorizer *types.Address
	Nonce      *types.Hash
}

func NewAuthorizationCanceledEvent(contract, authorizer *types.Address, nonce *types.Hash) *AuthorizationCanceledEvent {
	return &AuthorizationCanceledEvent{
		Contract:   contract,
		Authorizer: authorizer,
		Nonce:      nonce,
	}
}
