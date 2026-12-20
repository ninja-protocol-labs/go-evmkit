package reverseregistraradapter

import (
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// ContractRequest targets a call without arguments on Contract.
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

// NamerRequest is the input of isContractNamer(Namer) on Contract.
type NamerRequest struct {
	Contract *types.Address
	Namer    *types.Address
}

func NewNamerRequest(contract, namer *types.Address) *NamerRequest {
	return &NamerRequest{
		Contract: contract,
		Namer:    namer,
	}
}

func (r *NamerRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}
	if r.Namer == nil {
		return fmt.Errorf("%w: namer is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// ClaimRequest is the input of claim(Account, Resolver) or claimWithHCA(Account, Resolver) on Contract.
type ClaimRequest struct {
	Contract *types.Address
	Account  *types.Address
	Resolver *types.Address
}

func NewClaimRequest(contract, account, resolver *types.Address) *ClaimRequest {
	return &ClaimRequest{
		Contract: contract,
		Account:  account,
		Resolver: resolver,
	}
}

func (r *ClaimRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}
	if r.Account == nil {
		return fmt.Errorf("%w: account is nil", bind.ErrInvalidRequest)
	}
	if r.Resolver == nil {
		return fmt.Errorf("%w: resolver is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// AddressError is UnauthorizedNamer(namer) or HCADeploymentNotTrusted(hca) and unwraps to the matching sentinel.
type AddressError struct {
	Err     error
	Address *types.Address
}

func NewAddressError(err error, address *types.Address) *AddressError {
	return &AddressError{
		Err:     err,
		Address: address,
	}
}

// Error formats the revert with its decoded arguments.
func (e *AddressError) Error() string {
	return fmt.Sprintf("%s: %s", e.Err, e.Address)
}

// Unwrap returns Err, the sentinel for this revert, so errors.Is matches it.
func (e *AddressError) Unwrap() error {
	return e.Err
}

// HCAOwnerMismatchError is HCAOwnerMismatch(account, hcaOwner): the calling HCA is certified for HCAOwner, not Account.
type HCAOwnerMismatchError struct {
	Account  *types.Address
	HCAOwner *types.Address
}

func NewHCAOwnerMismatchError(account, hcaOwner *types.Address) *HCAOwnerMismatchError {
	return &HCAOwnerMismatchError{
		Account:  account,
		HCAOwner: hcaOwner,
	}
}

// Error formats the revert with its decoded arguments.
func (e *HCAOwnerMismatchError) Error() string {
	return fmt.Sprintf("%s: account %s, hca owner %s", ErrHCAOwnerMismatch, e.Account, e.HCAOwner)
}

// Unwrap returns ErrHCAOwnerMismatch, so errors.Is matches it.
func (e *HCAOwnerMismatchError) Unwrap() error {
	return ErrHCAOwnerMismatch
}
