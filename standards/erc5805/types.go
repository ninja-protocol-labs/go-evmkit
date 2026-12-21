package erc5805

import (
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
	primaryType = "Delegation"

	delegateeName = "delegatee"
	nonceName     = "nonce"
	expiryName    = "expiry"
)

// DefaultVersion is OpenZeppelin's conventional domain version, not a spec-mandated one.
const DefaultVersion = "1"

// delegationTypes is the EIP-712 schema for Delegation.
var delegationTypes = eip712.NewTypes(primaryType,
	eip712.NewField(delegateeName, abi.Address.String()),
	eip712.NewField(nonceName, abi.Uint256.String()),
	eip712.NewField(expiryName, abi.Uint256.String()),
)

// Delegation is ERC-5805's signable struct: the signer delegates its votes to Delegatee, valid until Expiry (a unix timestamp).
type Delegation struct {
	Delegatee *types.Address
	Nonce     *big.Int
	Expiry    *big.Int
}

func NewDelegation(delegatee *types.Address, nonce, expiry *big.Int) *Delegation {
	return &Delegation{
		Delegatee: delegatee,
		Nonce:     nonce,
		Expiry:    expiry,
	}
}

// Hash returns the signable EIP-712 digest for d under domain.
func (d *Delegation) Hash(domain *eip712.Domain) (*types.Hash, error) {
	if d == nil {
		return nil, fmt.Errorf("erc5805: hash: %w: delegation is nil", bind.ErrInvalidRequest)
	}

	message := map[string]any{
		delegateeName: d.Delegatee,
		nonceName:     d.Nonce,
		expiryName:    d.Expiry,
	}

	h, err := eip712.Hash(domain, primaryType, delegationTypes, message)
	if err != nil {
		return nil, fmt.Errorf("erc5805: hash: %w", err)
	}
	return h, nil
}

// Sign returns signer's signature over d's EIP-712 digest under domain, the v, r, s delegateBySig needs.
func (d *Delegation) Sign(domain *eip712.Domain, signer core.Signer) (*types.Signature, error) {
	digest, err := d.Hash(domain)
	if err != nil {
		return nil, err
	}

	if signer == nil {
		return nil, fmt.Errorf("erc5805: sign: %w", core.ErrSignerUnset)
	}
	sig, err := signer.Sign(digest)
	if err != nil {
		return nil, fmt.Errorf("erc5805: sign: %w", err)
	}
	return sig, nil
}

// GetVotesRequest is getVotes(account)'s input on Contract.
type GetVotesRequest struct {
	Contract *types.Address
	Account  *types.Address
}

func NewGetVotesRequest(contract, account *types.Address) *GetVotesRequest {
	return &GetVotesRequest{
		Contract: contract,
		Account:  account,
	}
}

func (r *GetVotesRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Account == nil {
		return fmt.Errorf("%w: account is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// GetPastVotesRequest is getPastVotes(account, timepoint)'s input on Contract, where Timepoint is in the contract's clock and must be in the past.
type GetPastVotesRequest struct {
	Contract  *types.Address
	Account   *types.Address
	Timepoint *big.Int
}

func NewGetPastVotesRequest(contract, account *types.Address, timepoint *big.Int) *GetPastVotesRequest {
	return &GetPastVotesRequest{
		Contract:  contract,
		Account:   account,
		Timepoint: timepoint,
	}
}

func (r *GetPastVotesRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Account == nil {
		return fmt.Errorf("%w: account is nil", bind.ErrInvalidRequest)
	}

	if r.Timepoint == nil {
		return fmt.Errorf("%w: timepoint is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Timepoint, 256) {
		return fmt.Errorf("%w: timepoint is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// GetPastTotalSupplyRequest is getPastTotalSupply(timepoint)'s input on Contract, where Timepoint is in the contract's clock and must be in the past.
type GetPastTotalSupplyRequest struct {
	Contract  *types.Address
	Timepoint *big.Int
}

func NewGetPastTotalSupplyRequest(contract *types.Address, timepoint *big.Int) *GetPastTotalSupplyRequest {
	return &GetPastTotalSupplyRequest{
		Contract:  contract,
		Timepoint: timepoint,
	}
}

func (r *GetPastTotalSupplyRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Timepoint == nil {
		return fmt.Errorf("%w: timepoint is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Timepoint, 256) {
		return fmt.Errorf("%w: timepoint is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// DelegatesRequest is delegates(account)'s input on Contract.
type DelegatesRequest struct {
	Contract *types.Address
	Account  *types.Address
}

func NewDelegatesRequest(contract, account *types.Address) *DelegatesRequest {
	return &DelegatesRequest{
		Contract: contract,
		Account:  account,
	}
}

func (r *DelegatesRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Account == nil {
		return fmt.Errorf("%w: account is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// NoncesRequest is nonces(owner)'s input on Contract.
type NoncesRequest struct {
	Contract *types.Address
	Owner    *types.Address
}

func NewNoncesRequest(contract, owner *types.Address) *NoncesRequest {
	return &NoncesRequest{
		Contract: contract,
		Owner:    owner,
	}
}

func (r *NoncesRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Owner == nil {
		return fmt.Errorf("%w: owner is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// DelegateRequest is delegate(delegatee)'s input on Contract, where the sender delegates its own votes and the zero address undelegates.
type DelegateRequest struct {
	Contract  *types.Address
	Delegatee *types.Address
}

func NewDelegateRequest(contract, delegatee *types.Address) *DelegateRequest {
	return &DelegateRequest{
		Contract:  contract,
		Delegatee: delegatee,
	}
}

func (r *DelegateRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Delegatee == nil {
		return fmt.Errorf("%w: delegatee is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// DelegateBySigRequest is delegateBySig(delegatee, nonce, expiry, v, r, s)'s input on Contract, where Signature is the delegator's over the matching Delegation and anyone may relay it.
type DelegateBySigRequest struct {
	Contract  *types.Address
	Delegatee *types.Address
	Nonce     *big.Int
	Expiry    *big.Int
	Signature *types.Signature
}

func NewDelegateBySigRequest(contract, delegatee *types.Address, nonce, expiry *big.Int, signature *types.Signature) *DelegateBySigRequest {
	return &DelegateBySigRequest{
		Contract:  contract,
		Delegatee: delegatee,
		Nonce:     nonce,
		Expiry:    expiry,
		Signature: signature,
	}
}

func (r *DelegateBySigRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Delegatee == nil {
		return fmt.Errorf("%w: delegatee is nil", bind.ErrInvalidRequest)
	}

	if r.Nonce == nil {
		return fmt.Errorf("%w: nonce is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Nonce, 256) {
		return fmt.Errorf("%w: nonce is out of uint256 range", bind.ErrInvalidRequest)
	}

	if r.Expiry == nil {
		return fmt.Errorf("%w: expiry is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Expiry, 256) {
		return fmt.Errorf("%w: expiry is out of uint256 range", bind.ErrInvalidRequest)
	}

	if r.Signature.IsZero() {
		return fmt.Errorf("%w: signature is nil or empty", bind.ErrInvalidRequest)
	}

	return nil
}

// DelegateChangedEvent is IERC5805's DelegateChanged(address indexed delegator, address indexed fromDelegate, address indexed toDelegate).
type DelegateChangedEvent struct {
	Contract     *types.Address
	Delegator    *types.Address
	FromDelegate *types.Address
	ToDelegate   *types.Address
}

func NewDelegateChangedEvent(contract, delegator, fromDelegate, toDelegate *types.Address) *DelegateChangedEvent {
	return &DelegateChangedEvent{
		Contract:     contract,
		Delegator:    delegator,
		FromDelegate: fromDelegate,
		ToDelegate:   toDelegate,
	}
}

// DelegateVotesChangedEvent is IERC5805's DelegateVotesChanged(address indexed delegate, uint256 previousBalance, uint256 newBalance), balances being votes.
type DelegateVotesChangedEvent struct {
	Contract        *types.Address
	Delegate        *types.Address
	PreviousBalance *big.Int
	NewBalance      *big.Int
}

func NewDelegateVotesChangedEvent(contract, delegate *types.Address, previousBalance, newBalance *big.Int) *DelegateVotesChangedEvent {
	return &DelegateVotesChangedEvent{
		Contract:        contract,
		Delegate:        delegate,
		PreviousBalance: previousBalance,
		NewBalance:      newBalance,
	}
}
