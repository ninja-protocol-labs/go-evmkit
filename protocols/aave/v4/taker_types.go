package v4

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

// TakerAllowanceRequest is withdrawAllowance and borrowAllowance(spoke, reserveId, owner, spender)'s input on the Taker Contract.
type TakerAllowanceRequest struct {
	Contract  *types.Address
	Spoke     *types.Address
	ReserveID *big.Int
	Owner     *types.Address
	Spender   *types.Address
}

func NewTakerAllowanceRequest(contract, spoke *types.Address, reserveID *big.Int, owner, spender *types.Address) *TakerAllowanceRequest {
	return &TakerAllowanceRequest{
		Contract:  contract,
		Spoke:     spoke,
		ReserveID: reserveID,
		Owner:     owner,
		Spender:   spender,
	}
}

func (r *TakerAllowanceRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Spoke == nil {
		return fmt.Errorf("%w: spoke is nil", bind.ErrInvalidRequest)
	}

	if r.Spoke.IsZero() {
		return fmt.Errorf("%w: spoke is the zero address", bind.ErrInvalidRequest)
	}

	if r.ReserveID == nil {
		return fmt.Errorf("%w: reserveId is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.ReserveID, 256) {
		return fmt.Errorf("%w: reserveId is out of uint256 range", bind.ErrInvalidRequest)
	}

	if r.Owner == nil {
		return fmt.Errorf("%w: owner is nil", bind.ErrInvalidRequest)
	}

	if r.Owner.IsZero() {
		return fmt.Errorf("%w: owner is the zero address", bind.ErrInvalidRequest)
	}

	if r.Spender == nil {
		return fmt.Errorf("%w: spender is nil", bind.ErrInvalidRequest)
	}

	if r.Spender.IsZero() {
		return fmt.Errorf("%w: spender is the zero address", bind.ErrInvalidRequest)
	}

	return nil
}

// ApproveWithdrawRequest is approveWithdraw(spoke, reserveId, spender, amount)'s input on the Taker Contract.
type ApproveWithdrawRequest struct {
	Contract  *types.Address
	Spoke     *types.Address
	ReserveID *big.Int
	Spender   *types.Address
	Amount    *big.Int
}

func NewApproveWithdrawRequest(contract, spoke *types.Address, reserveID *big.Int, spender *types.Address, amount *big.Int) *ApproveWithdrawRequest {
	return &ApproveWithdrawRequest{
		Contract:  contract,
		Spoke:     spoke,
		ReserveID: reserveID,
		Spender:   spender,
		Amount:    amount,
	}
}

func (r *ApproveWithdrawRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Spoke == nil {
		return fmt.Errorf("%w: spoke is nil", bind.ErrInvalidRequest)
	}

	if r.Spoke.IsZero() {
		return fmt.Errorf("%w: spoke is the zero address", bind.ErrInvalidRequest)
	}

	if r.ReserveID == nil {
		return fmt.Errorf("%w: reserveId is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.ReserveID, 256) {
		return fmt.Errorf("%w: reserveId is out of uint256 range", bind.ErrInvalidRequest)
	}

	if r.Spender == nil {
		return fmt.Errorf("%w: spender is nil", bind.ErrInvalidRequest)
	}

	if r.Spender.IsZero() {
		return fmt.Errorf("%w: spender is the zero address", bind.ErrInvalidRequest)
	}

	if r.Amount == nil {
		return fmt.Errorf("%w: amount is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Amount, 256) {
		return fmt.Errorf("%w: amount is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// ApproveBorrowRequest is approveBorrow(spoke, reserveId, spender, amount)'s input on the Taker Contract.
type ApproveBorrowRequest struct {
	Contract  *types.Address
	Spoke     *types.Address
	ReserveID *big.Int
	Spender   *types.Address
	Amount    *big.Int
}

func NewApproveBorrowRequest(contract, spoke *types.Address, reserveID *big.Int, spender *types.Address, amount *big.Int) *ApproveBorrowRequest {
	return &ApproveBorrowRequest{
		Contract:  contract,
		Spoke:     spoke,
		ReserveID: reserveID,
		Spender:   spender,
		Amount:    amount,
	}
}

func (r *ApproveBorrowRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Spoke == nil {
		return fmt.Errorf("%w: spoke is nil", bind.ErrInvalidRequest)
	}

	if r.Spoke.IsZero() {
		return fmt.Errorf("%w: spoke is the zero address", bind.ErrInvalidRequest)
	}

	if r.ReserveID == nil {
		return fmt.Errorf("%w: reserveId is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.ReserveID, 256) {
		return fmt.Errorf("%w: reserveId is out of uint256 range", bind.ErrInvalidRequest)
	}

	if r.Spender == nil {
		return fmt.Errorf("%w: spender is nil", bind.ErrInvalidRequest)
	}

	if r.Spender.IsZero() {
		return fmt.Errorf("%w: spender is the zero address", bind.ErrInvalidRequest)
	}

	if r.Amount == nil {
		return fmt.Errorf("%w: amount is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Amount, 256) {
		return fmt.Errorf("%w: amount is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// RenounceWithdrawAllowanceRequest is renounceWithdrawAllowance(spoke, reserveId, owner)'s input on the Taker Contract, renouncing the caller's allowance from Owner.
type RenounceWithdrawAllowanceRequest struct {
	Contract  *types.Address
	Spoke     *types.Address
	ReserveID *big.Int
	Owner     *types.Address
}

func NewRenounceWithdrawAllowanceRequest(contract, spoke *types.Address, reserveID *big.Int, owner *types.Address) *RenounceWithdrawAllowanceRequest {
	return &RenounceWithdrawAllowanceRequest{
		Contract:  contract,
		Spoke:     spoke,
		ReserveID: reserveID,
		Owner:     owner,
	}
}

func (r *RenounceWithdrawAllowanceRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Spoke == nil {
		return fmt.Errorf("%w: spoke is nil", bind.ErrInvalidRequest)
	}

	if r.Spoke.IsZero() {
		return fmt.Errorf("%w: spoke is the zero address", bind.ErrInvalidRequest)
	}

	if r.ReserveID == nil {
		return fmt.Errorf("%w: reserveId is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.ReserveID, 256) {
		return fmt.Errorf("%w: reserveId is out of uint256 range", bind.ErrInvalidRequest)
	}

	if r.Owner == nil {
		return fmt.Errorf("%w: owner is nil", bind.ErrInvalidRequest)
	}

	if r.Owner.IsZero() {
		return fmt.Errorf("%w: owner is the zero address", bind.ErrInvalidRequest)
	}

	return nil
}

// RenounceBorrowAllowanceRequest is renounceBorrowAllowance(spoke, reserveId, owner)'s input on the Taker Contract, renouncing the caller's allowance from Owner.
type RenounceBorrowAllowanceRequest struct {
	Contract  *types.Address
	Spoke     *types.Address
	ReserveID *big.Int
	Owner     *types.Address
}

func NewRenounceBorrowAllowanceRequest(contract, spoke *types.Address, reserveID *big.Int, owner *types.Address) *RenounceBorrowAllowanceRequest {
	return &RenounceBorrowAllowanceRequest{
		Contract:  contract,
		Spoke:     spoke,
		ReserveID: reserveID,
		Owner:     owner,
	}
}

func (r *RenounceBorrowAllowanceRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Spoke == nil {
		return fmt.Errorf("%w: spoke is nil", bind.ErrInvalidRequest)
	}

	if r.Spoke.IsZero() {
		return fmt.Errorf("%w: spoke is the zero address", bind.ErrInvalidRequest)
	}

	if r.ReserveID == nil {
		return fmt.Errorf("%w: reserveId is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.ReserveID, 256) {
		return fmt.Errorf("%w: reserveId is out of uint256 range", bind.ErrInvalidRequest)
	}

	if r.Owner == nil {
		return fmt.Errorf("%w: owner is nil", bind.ErrInvalidRequest)
	}

	if r.Owner.IsZero() {
		return fmt.Errorf("%w: owner is the zero address", bind.ErrInvalidRequest)
	}

	return nil
}

// WithdrawOnBehalfOfRequest is withdrawOnBehalfOf(spoke, reserveId, amount, onBehalfOf)'s input on the Taker Contract, which OnBehalfOf must have approved on Spoke.
type WithdrawOnBehalfOfRequest struct {
	Contract   *types.Address
	Spoke      *types.Address
	ReserveID  *big.Int
	Amount     *big.Int
	OnBehalfOf *types.Address
}

func NewWithdrawOnBehalfOfRequest(contract, spoke *types.Address, reserveID, amount *big.Int, onBehalfOf *types.Address) *WithdrawOnBehalfOfRequest {
	return &WithdrawOnBehalfOfRequest{
		Contract:   contract,
		Spoke:      spoke,
		ReserveID:  reserveID,
		Amount:     amount,
		OnBehalfOf: onBehalfOf,
	}
}

func (r *WithdrawOnBehalfOfRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Spoke == nil {
		return fmt.Errorf("%w: spoke is nil", bind.ErrInvalidRequest)
	}

	if r.Spoke.IsZero() {
		return fmt.Errorf("%w: spoke is the zero address", bind.ErrInvalidRequest)
	}

	if r.ReserveID == nil {
		return fmt.Errorf("%w: reserveId is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.ReserveID, 256) {
		return fmt.Errorf("%w: reserveId is out of uint256 range", bind.ErrInvalidRequest)
	}

	if r.Amount == nil {
		return fmt.Errorf("%w: amount is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Amount, 256) {
		return fmt.Errorf("%w: amount is out of uint256 range", bind.ErrInvalidRequest)
	}

	if ops.BigIsZero(r.Amount) {
		return fmt.Errorf("%w: %w: amount is zero", bind.ErrInvalidRequest, ErrInvalidAmount)
	}

	if r.OnBehalfOf == nil {
		return fmt.Errorf("%w: onBehalfOf is nil", bind.ErrInvalidRequest)
	}

	if r.OnBehalfOf.IsZero() {
		return fmt.Errorf("%w: onBehalfOf is the zero address", bind.ErrInvalidRequest)
	}

	return nil
}

// BorrowOnBehalfOfRequest is borrowOnBehalfOf(spoke, reserveId, amount, onBehalfOf)'s input on the Taker Contract, which OnBehalfOf must have approved on Spoke.
type BorrowOnBehalfOfRequest struct {
	Contract   *types.Address
	Spoke      *types.Address
	ReserveID  *big.Int
	Amount     *big.Int
	OnBehalfOf *types.Address
}

func NewBorrowOnBehalfOfRequest(contract, spoke *types.Address, reserveID, amount *big.Int, onBehalfOf *types.Address) *BorrowOnBehalfOfRequest {
	return &BorrowOnBehalfOfRequest{
		Contract:   contract,
		Spoke:      spoke,
		ReserveID:  reserveID,
		Amount:     amount,
		OnBehalfOf: onBehalfOf,
	}
}

func (r *BorrowOnBehalfOfRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Spoke == nil {
		return fmt.Errorf("%w: spoke is nil", bind.ErrInvalidRequest)
	}

	if r.Spoke.IsZero() {
		return fmt.Errorf("%w: spoke is the zero address", bind.ErrInvalidRequest)
	}

	if r.ReserveID == nil {
		return fmt.Errorf("%w: reserveId is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.ReserveID, 256) {
		return fmt.Errorf("%w: reserveId is out of uint256 range", bind.ErrInvalidRequest)
	}

	if r.Amount == nil {
		return fmt.Errorf("%w: amount is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Amount, 256) {
		return fmt.Errorf("%w: amount is out of uint256 range", bind.ErrInvalidRequest)
	}

	if ops.BigIsZero(r.Amount) {
		return fmt.Errorf("%w: %w: amount is zero", bind.ErrInvalidRequest, ErrInvalidAmount)
	}

	if r.OnBehalfOf == nil {
		return fmt.Errorf("%w: onBehalfOf is nil", bind.ErrInvalidRequest)
	}

	if r.OnBehalfOf.IsZero() {
		return fmt.Errorf("%w: onBehalfOf is the zero address", bind.ErrInvalidRequest)
	}

	return nil
}

// WithdrawApprovalEvent is a WithdrawApproval log setting Spender's withdraw allowance from Owner to Amount, with Contract the Taker that emitted it.
type WithdrawApprovalEvent struct {
	Contract  *types.Address
	Spoke     *types.Address
	Owner     *types.Address
	Spender   *types.Address
	ReserveID *big.Int
	Amount    *big.Int
}

func NewWithdrawApprovalEvent(contract, spoke, owner, spender *types.Address, reserveID, amount *big.Int) *WithdrawApprovalEvent {
	return &WithdrawApprovalEvent{
		Contract:  contract,
		Spoke:     spoke,
		Owner:     owner,
		Spender:   spender,
		ReserveID: reserveID,
		Amount:    amount,
	}
}

// BorrowApprovalEvent is a BorrowApproval log setting Spender's borrow allowance from Owner to Amount, with Contract the Taker that emitted it.
type BorrowApprovalEvent struct {
	Contract  *types.Address
	Spoke     *types.Address
	Owner     *types.Address
	Spender   *types.Address
	ReserveID *big.Int
	Amount    *big.Int
}

func NewBorrowApprovalEvent(contract, spoke, owner, spender *types.Address, reserveID, amount *big.Int) *BorrowApprovalEvent {
	return &BorrowApprovalEvent{
		Contract:  contract,
		Spoke:     spoke,
		Owner:     owner,
		Spender:   spender,
		ReserveID: reserveID,
		Amount:    amount,
	}
}

// WithdrawOnBehalfOfEvent is a WithdrawOnBehalfOf log, where Caller received OnBehalfOf's supply, with Contract the Taker that emitted it.
type WithdrawOnBehalfOfEvent struct {
	Contract        *types.Address
	Spoke           *types.Address
	Caller          *types.Address
	OnBehalfOf      *types.Address
	ReserveID       *big.Int
	WithdrawnShares *big.Int
	WithdrawnAmount *big.Int
}

func NewWithdrawOnBehalfOfEvent(contract, spoke, caller, onBehalfOf *types.Address, reserveID, withdrawnShares, withdrawnAmount *big.Int) *WithdrawOnBehalfOfEvent {
	return &WithdrawOnBehalfOfEvent{
		Contract:        contract,
		Spoke:           spoke,
		Caller:          caller,
		OnBehalfOf:      onBehalfOf,
		ReserveID:       reserveID,
		WithdrawnShares: withdrawnShares,
		WithdrawnAmount: withdrawnAmount,
	}
}

// BorrowOnBehalfOfEvent is a BorrowOnBehalfOf log, where Caller received a borrow drawn against OnBehalfOf, with Contract the Taker that emitted it.
type BorrowOnBehalfOfEvent struct {
	Contract    *types.Address
	Spoke       *types.Address
	Caller      *types.Address
	OnBehalfOf  *types.Address
	ReserveID   *big.Int
	DrawnShares *big.Int
	DrawnAmount *big.Int
}

func NewBorrowOnBehalfOfEvent(contract, spoke, caller, onBehalfOf *types.Address, reserveID, drawnShares, drawnAmount *big.Int) *BorrowOnBehalfOfEvent {
	return &BorrowOnBehalfOfEvent{
		Contract:    contract,
		Spoke:       spoke,
		Caller:      caller,
		OnBehalfOf:  onBehalfOf,
		ReserveID:   reserveID,
		DrawnShares: drawnShares,
		DrawnAmount: drawnAmount,
	}
}

// NewTakerPositionManagerDomain returns the EIP-712 domain the TakerPositionManager at contract checks signed permits against.
func NewTakerPositionManagerDomain(chainID *big.Int, contract *types.Address) *eip712.Domain {
	return eip712.NewDomain("TakerPositionManager", "1", chainID, contract, nil)
}

// withdrawPermitTypes matches WithdrawPermit's typehash.
var withdrawPermitTypes = eip712.NewTypes("WithdrawPermit",
	eip712.NewField("spoke", abi.Address.String()),
	eip712.NewField("reserveId", abi.Uint256.String()),
	eip712.NewField("owner", abi.Address.String()),
	eip712.NewField("spender", abi.Address.String()),
	eip712.NewField("amount", abi.Uint256.String()),
	eip712.NewField("nonce", abi.Uint256.String()),
	eip712.NewField("deadline", abi.Uint256.String()),
)

// WithdrawPermit is ITakerPositionManager.WithdrawPermit, setting Spender's withdraw allowance over Owner's reserve supply to Amount.
type WithdrawPermit struct {
	Spoke     *types.Address
	ReserveID *big.Int
	Owner     *types.Address
	Spender   *types.Address
	Amount    *big.Int
	Nonce     *big.Int
	Deadline  *big.Int
}

func NewWithdrawPermit(spoke *types.Address, reserveID *big.Int, owner, spender *types.Address, amount, nonce, deadline *big.Int) *WithdrawPermit {
	return &WithdrawPermit{
		Spoke:     spoke,
		ReserveID: reserveID,
		Owner:     owner,
		Spender:   spender,
		Amount:    amount,
		Nonce:     nonce,
		Deadline:  deadline,
	}
}

func (p *WithdrawPermit) Validate() error {
	if p == nil {
		return fmt.Errorf("%w: params are nil", bind.ErrInvalidRequest)
	}

	if p.Spoke == nil {
		return fmt.Errorf("%w: spoke is nil", bind.ErrInvalidRequest)
	}

	if p.Spoke.IsZero() {
		return fmt.Errorf("%w: spoke is the zero address", bind.ErrInvalidRequest)
	}

	if p.ReserveID == nil {
		return fmt.Errorf("%w: reserveId is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(p.ReserveID, 256) {
		return fmt.Errorf("%w: reserveId is out of uint256 range", bind.ErrInvalidRequest)
	}

	if p.Owner == nil {
		return fmt.Errorf("%w: owner is nil", bind.ErrInvalidRequest)
	}

	if p.Owner.IsZero() {
		return fmt.Errorf("%w: owner is the zero address", bind.ErrInvalidRequest)
	}

	if p.Spender == nil {
		return fmt.Errorf("%w: spender is nil", bind.ErrInvalidRequest)
	}

	if p.Spender.IsZero() {
		return fmt.Errorf("%w: spender is the zero address", bind.ErrInvalidRequest)
	}

	if p.Amount == nil {
		return fmt.Errorf("%w: amount is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(p.Amount, 256) {
		return fmt.Errorf("%w: amount is out of uint256 range", bind.ErrInvalidRequest)
	}

	if p.Nonce == nil {
		return fmt.Errorf("%w: nonce is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(p.Nonce, 256) {
		return fmt.Errorf("%w: nonce is out of uint256 range", bind.ErrInvalidRequest)
	}

	if p.Deadline == nil {
		return fmt.Errorf("%w: deadline is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(p.Deadline, 256) {
		return fmt.Errorf("%w: deadline is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// Hash returns the EIP-712 digest Owner signs for p under domain.
func (p *WithdrawPermit) Hash(domain *eip712.Domain) (*types.Hash, error) {
	if err := p.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: withdrawPermit: hash: %w", err)
	}

	if domain == nil {
		return nil, fmt.Errorf("aavev4: withdrawPermit: hash: %w: domain is nil", bind.ErrInvalidRequest)
	}

	message := eip712.Message{
		"spoke":     p.Spoke,
		"reserveId": p.ReserveID,
		"owner":     p.Owner,
		"spender":   p.Spender,
		"amount":    p.Amount,
		"nonce":     p.Nonce,
		"deadline":  p.Deadline,
	}

	h, err := eip712.Hash(domain, "WithdrawPermit", withdrawPermitTypes, message)
	if err != nil {
		return nil, fmt.Errorf("aavev4: withdrawPermit: hash: %w", err)
	}

	return h, nil
}

// Sign returns signer's signature over p's digest under domain, so pass LegacyBytes() as the call's signature.
func (p *WithdrawPermit) Sign(domain *eip712.Domain, signer core.Signer) (*types.Signature, error) {
	digest, err := p.Hash(domain)
	if err != nil {
		return nil, err
	}

	if signer == nil {
		return nil, fmt.Errorf("aavev4: withdrawPermit: sign: %w", core.ErrSignerUnset)
	}
	sig, err := signer.Sign(digest)
	if err != nil {
		return nil, fmt.Errorf("aavev4: withdrawPermit: sign: %w", err)
	}

	return sig, nil
}

// borrowPermitTypes matches BorrowPermit's typehash.
var borrowPermitTypes = eip712.NewTypes("BorrowPermit",
	eip712.NewField("spoke", abi.Address.String()),
	eip712.NewField("reserveId", abi.Uint256.String()),
	eip712.NewField("owner", abi.Address.String()),
	eip712.NewField("spender", abi.Address.String()),
	eip712.NewField("amount", abi.Uint256.String()),
	eip712.NewField("nonce", abi.Uint256.String()),
	eip712.NewField("deadline", abi.Uint256.String()),
)

// BorrowPermit is ITakerPositionManager.BorrowPermit, setting Spender's borrow allowance against Owner's position to Amount.
type BorrowPermit struct {
	Spoke     *types.Address
	ReserveID *big.Int
	Owner     *types.Address
	Spender   *types.Address
	Amount    *big.Int
	Nonce     *big.Int
	Deadline  *big.Int
}

func NewBorrowPermit(spoke *types.Address, reserveID *big.Int, owner, spender *types.Address, amount, nonce, deadline *big.Int) *BorrowPermit {
	return &BorrowPermit{
		Spoke:     spoke,
		ReserveID: reserveID,
		Owner:     owner,
		Spender:   spender,
		Amount:    amount,
		Nonce:     nonce,
		Deadline:  deadline,
	}
}

func (p *BorrowPermit) Validate() error {
	if p == nil {
		return fmt.Errorf("%w: params are nil", bind.ErrInvalidRequest)
	}

	if p.Spoke == nil {
		return fmt.Errorf("%w: spoke is nil", bind.ErrInvalidRequest)
	}

	if p.Spoke.IsZero() {
		return fmt.Errorf("%w: spoke is the zero address", bind.ErrInvalidRequest)
	}

	if p.ReserveID == nil {
		return fmt.Errorf("%w: reserveId is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(p.ReserveID, 256) {
		return fmt.Errorf("%w: reserveId is out of uint256 range", bind.ErrInvalidRequest)
	}

	if p.Owner == nil {
		return fmt.Errorf("%w: owner is nil", bind.ErrInvalidRequest)
	}

	if p.Owner.IsZero() {
		return fmt.Errorf("%w: owner is the zero address", bind.ErrInvalidRequest)
	}

	if p.Spender == nil {
		return fmt.Errorf("%w: spender is nil", bind.ErrInvalidRequest)
	}

	if p.Spender.IsZero() {
		return fmt.Errorf("%w: spender is the zero address", bind.ErrInvalidRequest)
	}

	if p.Amount == nil {
		return fmt.Errorf("%w: amount is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(p.Amount, 256) {
		return fmt.Errorf("%w: amount is out of uint256 range", bind.ErrInvalidRequest)
	}

	if p.Nonce == nil {
		return fmt.Errorf("%w: nonce is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(p.Nonce, 256) {
		return fmt.Errorf("%w: nonce is out of uint256 range", bind.ErrInvalidRequest)
	}

	if p.Deadline == nil {
		return fmt.Errorf("%w: deadline is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(p.Deadline, 256) {
		return fmt.Errorf("%w: deadline is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// Hash returns the EIP-712 digest Owner signs for p under domain.
func (p *BorrowPermit) Hash(domain *eip712.Domain) (*types.Hash, error) {
	if err := p.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: borrowPermit: hash: %w", err)
	}

	if domain == nil {
		return nil, fmt.Errorf("aavev4: borrowPermit: hash: %w: domain is nil", bind.ErrInvalidRequest)
	}

	message := eip712.Message{
		"spoke":     p.Spoke,
		"reserveId": p.ReserveID,
		"owner":     p.Owner,
		"spender":   p.Spender,
		"amount":    p.Amount,
		"nonce":     p.Nonce,
		"deadline":  p.Deadline,
	}

	h, err := eip712.Hash(domain, "BorrowPermit", borrowPermitTypes, message)
	if err != nil {
		return nil, fmt.Errorf("aavev4: borrowPermit: hash: %w", err)
	}

	return h, nil
}

// Sign returns signer's signature over p's digest under domain, so pass LegacyBytes() as the call's signature.
func (p *BorrowPermit) Sign(domain *eip712.Domain, signer core.Signer) (*types.Signature, error) {
	digest, err := p.Hash(domain)
	if err != nil {
		return nil, err
	}

	if signer == nil {
		return nil, fmt.Errorf("aavev4: borrowPermit: sign: %w", core.ErrSignerUnset)
	}
	sig, err := signer.Sign(digest)
	if err != nil {
		return nil, fmt.Errorf("aavev4: borrowPermit: sign: %w", err)
	}

	return sig, nil
}

// ApproveWithdrawWithSigRequest is approveWithdrawWithSig(params, signature)'s input on Contract, where Signature is the signer's LegacyBytes() or an ERC-1271 signature.
type ApproveWithdrawWithSigRequest struct {
	Contract  *types.Address
	Params    *WithdrawPermit
	Signature []byte
}

func NewApproveWithdrawWithSigRequest(contract *types.Address, params *WithdrawPermit, signature []byte) *ApproveWithdrawWithSigRequest {
	return &ApproveWithdrawWithSigRequest{
		Contract:  contract,
		Params:    params,
		Signature: signature,
	}
}

func (r *ApproveWithdrawWithSigRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if err := r.Params.Validate(); err != nil {
		return err
	}

	if len(r.Signature) == 0 {
		return fmt.Errorf("%w: signature is empty", bind.ErrInvalidRequest)
	}

	return nil
}

// ApproveBorrowWithSigRequest is approveBorrowWithSig(params, signature)'s input on Contract, where Signature is the signer's LegacyBytes() or an ERC-1271 signature.
type ApproveBorrowWithSigRequest struct {
	Contract  *types.Address
	Params    *BorrowPermit
	Signature []byte
}

func NewApproveBorrowWithSigRequest(contract *types.Address, params *BorrowPermit, signature []byte) *ApproveBorrowWithSigRequest {
	return &ApproveBorrowWithSigRequest{
		Contract:  contract,
		Params:    params,
		Signature: signature,
	}
}

func (r *ApproveBorrowWithSigRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if err := r.Params.Validate(); err != nil {
		return err
	}

	if len(r.Signature) == 0 {
		return fmt.Errorf("%w: signature is empty", bind.ErrInvalidRequest)
	}

	return nil
}
