package v3

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip712"
)

const (
	delegationPrimaryType = "DelegationWithSig"

	delegationDelegateeName = "delegatee"
	delegationValueName     = "value"
	delegationNonceName     = "nonce"
	delegationDeadlineName  = "deadline"
)

// DelegationDomainVersion is EIP712Base's EIP712_REVISION, used with the debt token's name(), the chain and the token as its domain.
const DelegationDomainVersion = "1"

// delegationTypes is the EIP-712 schema DebtTokenBase hashes with DELEGATION_WITH_SIG_TYPEHASH.
var delegationTypes = eip712.NewTypes(delegationPrimaryType,
	eip712.NewField(delegationDelegateeName, abi.Address.String()),
	eip712.NewField(delegationValueName, abi.Uint256.String()),
	eip712.NewField(delegationNonceName, abi.Uint256.String()),
	eip712.NewField(delegationDeadlineName, abi.Uint256.String()),
)

// DelegationWithSig is the struct a delegator signs to let Delegatee borrow Value on their credit, using the delegator's nonces() value.
type DelegationWithSig struct {
	Delegatee *types.Address
	Value     *big.Int
	Nonce     *big.Int
	Deadline  *big.Int
}

func NewDelegationWithSig(delegatee *types.Address, value, nonce, deadline *big.Int) *DelegationWithSig {
	return &DelegationWithSig{
		Delegatee: delegatee,
		Value:     value,
		Nonce:     nonce,
		Deadline:  deadline,
	}
}

// Hash returns the signable EIP-712 digest for d under domain.
func (d *DelegationWithSig) Hash(domain *eip712.Domain) (*types.Hash, error) {
	if d == nil {
		return nil, fmt.Errorf("aavev3: delegationWithSig hash: %w: delegation is nil", bind.ErrInvalidRequest)
	}

	message := map[string]any{
		delegationDelegateeName: d.Delegatee,
		delegationValueName:     d.Value,
		delegationNonceName:     d.Nonce,
		delegationDeadlineName:  d.Deadline,
	}

	h, err := eip712.Hash(domain, delegationPrimaryType, delegationTypes, message)
	if err != nil {
		return nil, fmt.Errorf("aavev3: delegationWithSig hash: %w", err)
	}
	return h, nil
}

// Sign returns signer's signature over d's EIP-712 digest under domain, the v, r, s delegationWithSig takes.
func (d *DelegationWithSig) Sign(domain *eip712.Domain, signer core.Signer) (*types.Signature, error) {
	digest, err := d.Hash(domain)
	if err != nil {
		return nil, err
	}

	if signer == nil {
		return nil, fmt.Errorf("aavev3: delegationWithSig sign: %w", core.ErrSignerUnset)
	}
	sig, err := signer.Sign(digest)
	if err != nil {
		return nil, fmt.Errorf("aavev3: delegationWithSig sign: %w", err)
	}
	return sig, nil
}

// DebtTokenRequest is the input of a variable debt token's parameterless getters on Contract.
type DebtTokenRequest struct {
	Contract *types.Address
}

func NewDebtTokenRequest(contract *types.Address) *DebtTokenRequest {
	return &DebtTokenRequest{
		Contract: contract,
	}
}

func (r *DebtTokenRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// DebtTokenUserRequest is the input of a variable debt token's per-user getters, nonces() included, for User on Contract.
type DebtTokenUserRequest struct {
	Contract *types.Address
	User     *types.Address
}

func NewDebtTokenUserRequest(contract, user *types.Address) *DebtTokenUserRequest {
	return &DebtTokenUserRequest{
		Contract: contract,
		User:     user,
	}
}

func (r *DebtTokenUserRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.User == nil {
		return fmt.Errorf("%w: user is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// BorrowAllowanceRequest is borrowAllowance(fromUser, toUser)'s input on Contract.
type BorrowAllowanceRequest struct {
	Contract *types.Address
	FromUser *types.Address
	ToUser   *types.Address
}

func NewBorrowAllowanceRequest(contract, fromUser, toUser *types.Address) *BorrowAllowanceRequest {
	return &BorrowAllowanceRequest{
		Contract: contract,
		FromUser: fromUser,
		ToUser:   toUser,
	}
}

func (r *BorrowAllowanceRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.FromUser == nil {
		return fmt.Errorf("%w: fromUser is nil", bind.ErrInvalidRequest)
	}

	if r.ToUser == nil {
		return fmt.Errorf("%w: toUser is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// ApproveDelegationRequest is approveDelegation's input on the debt token Contract, where Amount replaces the allowance and 0 revokes it.
type ApproveDelegationRequest struct {
	Contract  *types.Address
	Delegatee *types.Address
	Amount    *big.Int
}

func NewApproveDelegationRequest(contract, delegatee *types.Address, amount *big.Int) *ApproveDelegationRequest {
	return &ApproveDelegationRequest{
		Contract:  contract,
		Delegatee: delegatee,
		Amount:    amount,
	}
}

func (r *ApproveDelegationRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Delegatee == nil {
		return fmt.Errorf("%w: delegatee is nil", bind.ErrInvalidRequest)
	}

	if r.Delegatee.IsZero() {
		return fmt.Errorf("%w: delegatee is the zero address", bind.ErrInvalidRequest)
	}

	if r.Amount == nil {
		return fmt.Errorf("%w: amount is nil", bind.ErrInvalidRequest)
	}

	if r.Amount.Sign() < 0 || r.Amount.BitLen() > 256 {
		return fmt.Errorf("%w: amount is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// RenounceDelegationRequest is renounceDelegation's input on the debt token Contract, zeroing what Delegator lets the signer borrow.
type RenounceDelegationRequest struct {
	Contract  *types.Address
	Delegator *types.Address
}

func NewRenounceDelegationRequest(contract, delegator *types.Address) *RenounceDelegationRequest {
	return &RenounceDelegationRequest{
		Contract:  contract,
		Delegator: delegator,
	}
}

func (r *RenounceDelegationRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Delegator == nil {
		return fmt.Errorf("%w: delegator is nil", bind.ErrInvalidRequest)
	}

	if r.Delegator.IsZero() {
		return fmt.Errorf("%w: delegator is the zero address", bind.ErrInvalidRequest)
	}

	return nil
}

// DelegationWithSigRequest is delegationWithSig's input on the debt token Contract, signed by Delegator over a DelegationWithSig.
type DelegationWithSigRequest struct {
	Contract  *types.Address
	Delegator *types.Address
	Delegatee *types.Address
	Amount    *big.Int
	Deadline  *big.Int
	Signature *types.Signature
}

func NewDelegationWithSigRequest(contract, delegator, delegatee *types.Address, amount, deadline *big.Int, signature *types.Signature) *DelegationWithSigRequest {
	return &DelegationWithSigRequest{
		Contract:  contract,
		Delegator: delegator,
		Delegatee: delegatee,
		Amount:    amount,
		Deadline:  deadline,
		Signature: signature,
	}
}

func (r *DelegationWithSigRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Delegator == nil {
		return fmt.Errorf("%w: delegator is nil", bind.ErrInvalidRequest)
	}

	if r.Delegator.IsZero() {
		return fmt.Errorf("%w: delegator is the zero address", bind.ErrInvalidRequest)
	}

	if r.Delegatee == nil {
		return fmt.Errorf("%w: delegatee is nil", bind.ErrInvalidRequest)
	}

	if r.Delegatee.IsZero() {
		return fmt.Errorf("%w: delegatee is the zero address", bind.ErrInvalidRequest)
	}

	if r.Amount == nil {
		return fmt.Errorf("%w: amount is nil", bind.ErrInvalidRequest)
	}

	if r.Amount.Sign() < 0 || r.Amount.BitLen() > 256 {
		return fmt.Errorf("%w: amount is out of uint256 range", bind.ErrInvalidRequest)
	}

	if r.Deadline == nil {
		return fmt.Errorf("%w: deadline is nil", bind.ErrInvalidRequest)
	}

	if r.Deadline.Sign() < 0 || r.Deadline.BitLen() > 256 {
		return fmt.Errorf("%w: deadline is out of uint256 range", bind.ErrInvalidRequest)
	}

	if r.Signature.IsZero() {
		return fmt.Errorf("%w: signature is nil or empty", bind.ErrInvalidRequest)
	}

	return nil
}

// BorrowAllowanceDelegatedEvent mirrors ICreditDelegationToken's BorrowAllowanceDelegated, where Amount is the new allowance, not a delta.
type BorrowAllowanceDelegatedEvent struct {
	Contract *types.Address
	FromUser *types.Address
	ToUser   *types.Address
	Asset    *types.Address
	Amount   *big.Int
}

func NewBorrowAllowanceDelegatedEvent(contract, fromUser, toUser, asset *types.Address, amount *big.Int) *BorrowAllowanceDelegatedEvent {
	return &BorrowAllowanceDelegatedEvent{
		Contract: contract,
		FromUser: fromUser,
		ToUser:   toUser,
		Asset:    asset,
		Amount:   amount,
	}
}
