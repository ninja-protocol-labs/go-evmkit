package erc7598

import (
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc3009"
)

// TransferWithAuthorizationTypehashRequest is TRANSFER_WITH_AUTHORIZATION_TYPEHASH()'s input on Contract.
type TransferWithAuthorizationTypehashRequest struct {
	Contract *types.Address
}

func NewTransferWithAuthorizationTypehashRequest(contract *types.Address) *TransferWithAuthorizationTypehashRequest {
	return &TransferWithAuthorizationTypehashRequest{
		Contract: contract,
	}
}

func (r *TransferWithAuthorizationTypehashRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// ReceiveWithAuthorizationTypehashRequest is RECEIVE_WITH_AUTHORIZATION_TYPEHASH()'s input on Contract.
type ReceiveWithAuthorizationTypehashRequest struct {
	Contract *types.Address
}

func NewReceiveWithAuthorizationTypehashRequest(contract *types.Address) *ReceiveWithAuthorizationTypehashRequest {
	return &ReceiveWithAuthorizationTypehashRequest{
		Contract: contract,
	}
}

func (r *ReceiveWithAuthorizationTypehashRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// CancelAuthorizationTypehashRequest is CANCEL_AUTHORIZATION_TYPEHASH()'s input on Contract.
type CancelAuthorizationTypehashRequest struct {
	Contract *types.Address
}

func NewCancelAuthorizationTypehashRequest(contract *types.Address) *CancelAuthorizationTypehashRequest {
	return &CancelAuthorizationTypehashRequest{
		Contract: contract,
	}
}

func (r *CancelAuthorizationTypehashRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// TransferWithSignatureRequest is transferWithAuthorization(..., bytes signature)'s input on Contract, which anyone may relay
// with Signature as Authorization.From's EOA (r ∥ s ∥ v) or ERC-1271 signature.
type TransferWithSignatureRequest struct {
	Contract      *types.Address
	Authorization *erc3009.TransferWithAuthorization
	Signature     []byte
}

func NewTransferWithSignatureRequest(contract *types.Address, authorization *erc3009.TransferWithAuthorization, signature []byte) *TransferWithSignatureRequest {
	return &TransferWithSignatureRequest{
		Contract:      contract,
		Authorization: authorization,
		Signature:     signature,
	}
}

func (r *TransferWithSignatureRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if err := r.Authorization.Validate(); err != nil {
		return err
	}

	if len(r.Signature) == 0 {
		return fmt.Errorf("%w: signature is empty", bind.ErrInvalidRequest)
	}

	return nil
}

// ReceiveWithSignatureRequest is receiveWithAuthorization(..., bytes signature)'s input on Contract, where the sender must be Authorization.To.
type ReceiveWithSignatureRequest struct {
	Contract      *types.Address
	Authorization *erc3009.ReceiveWithAuthorization
	Signature     []byte
}

func NewReceiveWithSignatureRequest(contract *types.Address, authorization *erc3009.ReceiveWithAuthorization, signature []byte) *ReceiveWithSignatureRequest {
	return &ReceiveWithSignatureRequest{
		Contract:      contract,
		Authorization: authorization,
		Signature:     signature,
	}
}

func (r *ReceiveWithSignatureRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if err := r.Authorization.Validate(); err != nil {
		return err
	}

	if len(r.Signature) == 0 {
		return fmt.Errorf("%w: signature is empty", bind.ErrInvalidRequest)
	}

	return nil
}

// CancelWithSignatureRequest is cancelAuthorization(authorizer, nonce, bytes signature)'s input on Contract, signed by Authorization.Authorizer.
type CancelWithSignatureRequest struct {
	Contract      *types.Address
	Authorization *erc3009.CancelAuthorization
	Signature     []byte
}

func NewCancelWithSignatureRequest(contract *types.Address, authorization *erc3009.CancelAuthorization, signature []byte) *CancelWithSignatureRequest {
	return &CancelWithSignatureRequest{
		Contract:      contract,
		Authorization: authorization,
		Signature:     signature,
	}
}

func (r *CancelWithSignatureRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if err := r.Authorization.Validate(); err != nil {
		return err
	}

	if len(r.Signature) == 0 {
		return fmt.Errorf("%w: signature is empty", bind.ErrInvalidRequest)
	}

	return nil
}
