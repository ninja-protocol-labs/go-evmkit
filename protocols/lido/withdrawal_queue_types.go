package lido

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// WithdrawalQueueRequest is the input of the WithdrawalQueue getters without arguments on Contract.
type WithdrawalQueueRequest struct {
	Contract *types.Address
}

func NewWithdrawalQueueRequest(contract *types.Address) *WithdrawalQueueRequest {
	return &WithdrawalQueueRequest{
		Contract: contract,
	}
}

func (r *WithdrawalQueueRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// WithdrawalRequestsRequest is getWithdrawalRequests(owner)'s input on Contract.
type WithdrawalRequestsRequest struct {
	Contract *types.Address
	Owner    *types.Address
}

func NewWithdrawalRequestsRequest(contract, owner *types.Address) *WithdrawalRequestsRequest {
	return &WithdrawalRequestsRequest{
		Contract: contract,
		Owner:    owner,
	}
}

func (r *WithdrawalRequestsRequest) Validate() error {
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

// WithdrawalStatusRequest is getWithdrawalStatus(requestIds)'s input on Contract, where an ID of 0 or above the last one reverts with ErrInvalidRequestID.
type WithdrawalStatusRequest struct {
	Contract   *types.Address
	RequestIDs []*big.Int
}

func NewWithdrawalStatusRequest(contract *types.Address, requestIDs []*big.Int) *WithdrawalStatusRequest {
	return &WithdrawalStatusRequest{
		Contract:   contract,
		RequestIDs: requestIDs,
	}
}

func (r *WithdrawalStatusRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if len(r.RequestIDs) == 0 {
		return fmt.Errorf("%w: requestIds is empty", bind.ErrInvalidRequest)
	}

	for i, id := range r.RequestIDs {
		if id == nil {
			return fmt.Errorf("%w: requestIds[%d] is nil", bind.ErrInvalidRequest, i)
		}
		if !ops.IsUint(id, 256) {
			return fmt.Errorf("%w: requestIds[%d] is out of uint256 range", bind.ErrInvalidRequest, i)
		}
	}

	return nil
}

// ClaimableEtherRequest is getClaimableEther(requestIds, hints)'s input on Contract, with one findCheckpointHints hint per ID.
type ClaimableEtherRequest struct {
	Contract   *types.Address
	RequestIDs []*big.Int
	Hints      []*big.Int
}

func NewClaimableEtherRequest(contract *types.Address, requestIDs, hints []*big.Int) *ClaimableEtherRequest {
	return &ClaimableEtherRequest{
		Contract:   contract,
		RequestIDs: requestIDs,
		Hints:      hints,
	}
}

func (r *ClaimableEtherRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if len(r.RequestIDs) == 0 {
		return fmt.Errorf("%w: requestIds is empty", bind.ErrInvalidRequest)
	}

	for i, id := range r.RequestIDs {
		if id == nil {
			return fmt.Errorf("%w: requestIds[%d] is nil", bind.ErrInvalidRequest, i)
		}
		if !ops.IsUint(id, 256) {
			return fmt.Errorf("%w: requestIds[%d] is out of uint256 range", bind.ErrInvalidRequest, i)
		}
	}

	if len(r.Hints) != len(r.RequestIDs) {
		return fmt.Errorf("%w: %d hints for %d requestIds", bind.ErrInvalidRequest, len(r.Hints), len(r.RequestIDs))
	}

	for i, hint := range r.Hints {
		if hint == nil {
			return fmt.Errorf("%w: hints[%d] is nil", bind.ErrInvalidRequest, i)
		}
		if !ops.IsUint(hint, 256) {
			return fmt.Errorf("%w: hints[%d] is out of uint256 range", bind.ErrInvalidRequest, i)
		}
	}

	return nil
}

// FindCheckpointHintsRequest is findCheckpointHints(requestIds, firstIndex, lastIndex)'s input on Contract, where RequestIDs must ascend and the range is usually 1 to getLastCheckpointIndex.
type FindCheckpointHintsRequest struct {
	Contract   *types.Address
	RequestIDs []*big.Int
	FirstIndex *big.Int
	LastIndex  *big.Int
}

func NewFindCheckpointHintsRequest(contract *types.Address, requestIDs []*big.Int, firstIndex, lastIndex *big.Int) *FindCheckpointHintsRequest {
	return &FindCheckpointHintsRequest{
		Contract:   contract,
		RequestIDs: requestIDs,
		FirstIndex: firstIndex,
		LastIndex:  lastIndex,
	}
}

func (r *FindCheckpointHintsRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if len(r.RequestIDs) == 0 {
		return fmt.Errorf("%w: requestIds is empty", bind.ErrInvalidRequest)
	}

	for i, id := range r.RequestIDs {
		if id == nil {
			return fmt.Errorf("%w: requestIds[%d] is nil", bind.ErrInvalidRequest, i)
		}
		if !ops.IsUint(id, 256) {
			return fmt.Errorf("%w: requestIds[%d] is out of uint256 range", bind.ErrInvalidRequest, i)
		}
	}

	if r.FirstIndex == nil {
		return fmt.Errorf("%w: firstIndex is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.FirstIndex, 256) {
		return fmt.Errorf("%w: firstIndex is out of uint256 range", bind.ErrInvalidRequest)
	}

	if r.LastIndex == nil {
		return fmt.Errorf("%w: lastIndex is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.LastIndex, 256) {
		return fmt.Errorf("%w: lastIndex is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// RequestWithdrawalsRequest is the input of requestWithdrawals and requestWithdrawalsWstETH on Contract: one request per amount, owned by Owner or the sender when Owner is zero.
// Amounts are stETH or wstETH, and each stETH value must lie within MinStETHWithdrawalAmount and MaxStETHWithdrawalAmount.
type RequestWithdrawalsRequest struct {
	Contract *types.Address
	Amounts  []*big.Int
	Owner    *types.Address
}

func NewRequestWithdrawalsRequest(contract *types.Address, amounts []*big.Int, owner *types.Address) *RequestWithdrawalsRequest {
	return &RequestWithdrawalsRequest{
		Contract: contract,
		Amounts:  amounts,
		Owner:    owner,
	}
}

func (r *RequestWithdrawalsRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if len(r.Amounts) == 0 {
		return fmt.Errorf("%w: amounts is empty", bind.ErrInvalidRequest)
	}

	for i, amount := range r.Amounts {
		if amount == nil {
			return fmt.Errorf("%w: amounts[%d] is nil", bind.ErrInvalidRequest, i)
		}
		if !ops.IsUint(amount, 256) {
			return fmt.Errorf("%w: amounts[%d] is out of uint256 range", bind.ErrInvalidRequest, i)
		}
	}

	if r.Owner == nil {
		return fmt.Errorf("%w: owner is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// PermitInput mirrors WithdrawalQueue.PermitInput: the EIP-2612 permit the queue submits for the sender before pulling its tokens.
type PermitInput struct {
	Value     *big.Int
	Deadline  *big.Int
	Signature *types.Signature
}

func NewPermitInput(value, deadline *big.Int, signature *types.Signature) *PermitInput {
	return &PermitInput{
		Value:     value,
		Deadline:  deadline,
		Signature: signature,
	}
}

func (p *PermitInput) Validate() error {
	if p == nil {
		return fmt.Errorf("%w: permit is nil", bind.ErrInvalidRequest)
	}

	if p.Value == nil {
		return fmt.Errorf("%w: permit value is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(p.Value, 256) {
		return fmt.Errorf("%w: permit value is out of uint256 range", bind.ErrInvalidRequest)
	}

	if p.Deadline == nil {
		return fmt.Errorf("%w: permit deadline is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(p.Deadline, 256) {
		return fmt.Errorf("%w: permit deadline is out of uint256 range", bind.ErrInvalidRequest)
	}

	if p.Signature == nil || p.Signature.IsZero() {
		return fmt.Errorf("%w: permit signature is nil or empty", bind.ErrInvalidRequest)
	}

	return nil
}

// RequestWithdrawalsWithPermitRequest is the input of requestWithdrawalsWithPermit and requestWithdrawalsWstETHWithPermit on Contract, with the permit signed for the queue as spender.
type RequestWithdrawalsWithPermitRequest struct {
	Contract *types.Address
	Amounts  []*big.Int
	Owner    *types.Address
	Permit   *PermitInput
}

func NewRequestWithdrawalsWithPermitRequest(contract *types.Address, amounts []*big.Int, owner *types.Address, permit *PermitInput) *RequestWithdrawalsWithPermitRequest {
	return &RequestWithdrawalsWithPermitRequest{
		Contract: contract,
		Amounts:  amounts,
		Owner:    owner,
		Permit:   permit,
	}
}

func (r *RequestWithdrawalsWithPermitRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if len(r.Amounts) == 0 {
		return fmt.Errorf("%w: amounts is empty", bind.ErrInvalidRequest)
	}

	for i, amount := range r.Amounts {
		if amount == nil {
			return fmt.Errorf("%w: amounts[%d] is nil", bind.ErrInvalidRequest, i)
		}
		if !ops.IsUint(amount, 256) {
			return fmt.Errorf("%w: amounts[%d] is out of uint256 range", bind.ErrInvalidRequest, i)
		}
	}

	if r.Owner == nil {
		return fmt.Errorf("%w: owner is nil", bind.ErrInvalidRequest)
	}

	if err := r.Permit.Validate(); err != nil {
		return err
	}

	return nil
}

// ClaimWithdrawalRequest is claimWithdrawal(requestId)'s input on Contract, which searches the hint on chain and sends the ETH to the owner.
type ClaimWithdrawalRequest struct {
	Contract  *types.Address
	RequestID *big.Int
}

func NewClaimWithdrawalRequest(contract *types.Address, requestID *big.Int) *ClaimWithdrawalRequest {
	return &ClaimWithdrawalRequest{
		Contract:  contract,
		RequestID: requestID,
	}
}

func (r *ClaimWithdrawalRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.RequestID == nil {
		return fmt.Errorf("%w: requestId is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.RequestID, 256) {
		return fmt.Errorf("%w: requestId is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// ClaimWithdrawalsRequest is claimWithdrawals(requestIds, hints)'s input on Contract, with one findCheckpointHints hint per ID.
type ClaimWithdrawalsRequest struct {
	Contract   *types.Address
	RequestIDs []*big.Int
	Hints      []*big.Int
}

func NewClaimWithdrawalsRequest(contract *types.Address, requestIDs, hints []*big.Int) *ClaimWithdrawalsRequest {
	return &ClaimWithdrawalsRequest{
		Contract:   contract,
		RequestIDs: requestIDs,
		Hints:      hints,
	}
}

func (r *ClaimWithdrawalsRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if len(r.RequestIDs) == 0 {
		return fmt.Errorf("%w: requestIds is empty", bind.ErrInvalidRequest)
	}

	for i, id := range r.RequestIDs {
		if id == nil {
			return fmt.Errorf("%w: requestIds[%d] is nil", bind.ErrInvalidRequest, i)
		}
		if !ops.IsUint(id, 256) {
			return fmt.Errorf("%w: requestIds[%d] is out of uint256 range", bind.ErrInvalidRequest, i)
		}
	}

	if len(r.Hints) != len(r.RequestIDs) {
		return fmt.Errorf("%w: %d hints for %d requestIds", bind.ErrInvalidRequest, len(r.Hints), len(r.RequestIDs))
	}

	for i, hint := range r.Hints {
		if hint == nil {
			return fmt.Errorf("%w: hints[%d] is nil", bind.ErrInvalidRequest, i)
		}
		if !ops.IsUint(hint, 256) {
			return fmt.Errorf("%w: hints[%d] is out of uint256 range", bind.ErrInvalidRequest, i)
		}
	}

	return nil
}

// ClaimWithdrawalsToRequest is claimWithdrawalsTo(requestIds, hints, recipient)'s input on Contract, where a zero Recipient reverts with ErrZeroRecipient.
type ClaimWithdrawalsToRequest struct {
	Contract   *types.Address
	RequestIDs []*big.Int
	Hints      []*big.Int
	Recipient  *types.Address
}

func NewClaimWithdrawalsToRequest(contract *types.Address, requestIDs, hints []*big.Int, recipient *types.Address) *ClaimWithdrawalsToRequest {
	return &ClaimWithdrawalsToRequest{
		Contract:   contract,
		RequestIDs: requestIDs,
		Hints:      hints,
		Recipient:  recipient,
	}
}

func (r *ClaimWithdrawalsToRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if len(r.RequestIDs) == 0 {
		return fmt.Errorf("%w: requestIds is empty", bind.ErrInvalidRequest)
	}

	for i, id := range r.RequestIDs {
		if id == nil {
			return fmt.Errorf("%w: requestIds[%d] is nil", bind.ErrInvalidRequest, i)
		}
		if !ops.IsUint(id, 256) {
			return fmt.Errorf("%w: requestIds[%d] is out of uint256 range", bind.ErrInvalidRequest, i)
		}
	}

	if len(r.Hints) != len(r.RequestIDs) {
		return fmt.Errorf("%w: %d hints for %d requestIds", bind.ErrInvalidRequest, len(r.Hints), len(r.RequestIDs))
	}

	for i, hint := range r.Hints {
		if hint == nil {
			return fmt.Errorf("%w: hints[%d] is nil", bind.ErrInvalidRequest, i)
		}
		if !ops.IsUint(hint, 256) {
			return fmt.Errorf("%w: hints[%d] is out of uint256 range", bind.ErrInvalidRequest, i)
		}
	}

	if r.Recipient == nil {
		return fmt.Errorf("%w: recipient is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// WithdrawalRequestStatus mirrors WithdrawalQueueBase.WithdrawalRequestStatus, where a request is claimable once IsFinalized and not IsClaimed.
type WithdrawalRequestStatus struct {
	AmountOfStETH  *big.Int
	AmountOfShares *big.Int
	Owner          *types.Address
	Timestamp      *big.Int
	IsFinalized    bool
	IsClaimed      bool
}

func NewWithdrawalRequestStatus(amountOfStETH, amountOfShares *big.Int, owner *types.Address, timestamp *big.Int, isFinalized, isClaimed bool) *WithdrawalRequestStatus {
	return &WithdrawalRequestStatus{
		AmountOfStETH:  amountOfStETH,
		AmountOfShares: amountOfShares,
		Owner:          owner,
		Timestamp:      timestamp,
		IsFinalized:    isFinalized,
		IsClaimed:      isClaimed,
	}
}

// WithdrawalRequestedEvent mirrors WithdrawalRequested(requestId, requestor, owner, amountOfStETH, amountOfShares), emitted once per new request next to its NFT mint.
type WithdrawalRequestedEvent struct {
	Contract       *types.Address
	RequestID      *big.Int
	Requestor      *types.Address
	Owner          *types.Address
	AmountOfStETH  *big.Int
	AmountOfShares *big.Int
}

func NewWithdrawalRequestedEvent(contract *types.Address, requestID *big.Int, requestor, owner *types.Address, amountOfStETH, amountOfShares *big.Int) *WithdrawalRequestedEvent {
	return &WithdrawalRequestedEvent{
		Contract:       contract,
		RequestID:      requestID,
		Requestor:      requestor,
		Owner:          owner,
		AmountOfStETH:  amountOfStETH,
		AmountOfShares: amountOfShares,
	}
}

// WithdrawalsFinalizedEvent mirrors WithdrawalsFinalized(from, to, amountOfETHLocked, sharesToBurn, timestamp), emitted by the oracle report that finalizes requests From to To.
type WithdrawalsFinalizedEvent struct {
	Contract          *types.Address
	From              *big.Int
	To                *big.Int
	AmountOfETHLocked *big.Int
	SharesToBurn      *big.Int
	Timestamp         *big.Int
}

func NewWithdrawalsFinalizedEvent(contract *types.Address, from, to, amountOfETHLocked, sharesToBurn, timestamp *big.Int) *WithdrawalsFinalizedEvent {
	return &WithdrawalsFinalizedEvent{
		Contract:          contract,
		From:              from,
		To:                to,
		AmountOfETHLocked: amountOfETHLocked,
		SharesToBurn:      sharesToBurn,
		Timestamp:         timestamp,
	}
}

// WithdrawalClaimedEvent mirrors WithdrawalClaimed(requestId, owner, receiver, amountOfETH), emitted once per claimed request next to its NFT burn.
type WithdrawalClaimedEvent struct {
	Contract    *types.Address
	RequestID   *big.Int
	Owner       *types.Address
	Receiver    *types.Address
	AmountOfETH *big.Int
}

func NewWithdrawalClaimedEvent(contract *types.Address, requestID *big.Int, owner, receiver *types.Address, amountOfETH *big.Int) *WithdrawalClaimedEvent {
	return &WithdrawalClaimedEvent{
		Contract:    contract,
		RequestID:   requestID,
		Owner:       owner,
		Receiver:    receiver,
		AmountOfETH: amountOfETH,
	}
}
