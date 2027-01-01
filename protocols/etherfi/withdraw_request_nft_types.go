package etherfi

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// ClaimWithdrawRequest is claimWithdraw(requestId)'s input on Contract; the ETH goes to the NFT owner, not the sender.
type ClaimWithdrawRequest struct {
	Contract  *types.Address
	RequestID *big.Int
}

func NewClaimWithdrawRequest(contract *types.Address, requestID *big.Int) *ClaimWithdrawRequest {
	return &ClaimWithdrawRequest{
		Contract:  contract,
		RequestID: requestID,
	}
}

func (r *ClaimWithdrawRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.RequestID == nil {
		return fmt.Errorf("%w: requestId is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.RequestID, 256) {
		return fmt.Errorf("%w: requestId is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// BatchClaimWithdrawRequest is batchClaimWithdraw(requestIds)'s input on Contract; each request pays its NFT owner.
type BatchClaimWithdrawRequest struct {
	Contract   *types.Address
	RequestIDs []*big.Int
}

func NewBatchClaimWithdrawRequest(contract *types.Address, requestIDs []*big.Int) *BatchClaimWithdrawRequest {
	return &BatchClaimWithdrawRequest{
		Contract:   contract,
		RequestIDs: requestIDs,
	}
}

func (r *BatchClaimWithdrawRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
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

// WithdrawRequest mirrors IWithdrawRequestNFT.WithdrawRequest: the eETH amount and shares escrowed, whether the request is still valid, and the unused fee in gwei.
type WithdrawRequest struct {
	AmountOfEETH *big.Int
	ShareOfEETH  *big.Int
	IsValid      bool
	FeeGwei      uint32
}

func NewWithdrawRequest(amountOfEETH, shareOfEETH *big.Int, isValid bool, feeGwei uint32) *WithdrawRequest {
	return &WithdrawRequest{
		AmountOfEETH: amountOfEETH,
		ShareOfEETH:  shareOfEETH,
		IsValid:      isValid,
		FeeGwei:      feeGwei,
	}
}

// WithdrawRequestCreatedEvent is a decoded WithdrawRequestCreated log: request RequestID escrowing AmountOfEETH eETH as ShareOfEETH shares for Owner.
type WithdrawRequestCreatedEvent struct {
	Contract     *types.Address
	RequestID    *big.Int
	AmountOfEETH *big.Int
	ShareOfEETH  *big.Int
	Owner        *types.Address
}

func NewWithdrawRequestCreatedEvent(contract *types.Address, requestID, amountOfEETH, shareOfEETH *big.Int, owner *types.Address) *WithdrawRequestCreatedEvent {
	return &WithdrawRequestCreatedEvent{
		Contract:     contract,
		RequestID:    requestID,
		AmountOfEETH: amountOfEETH,
		ShareOfEETH:  shareOfEETH,
		Owner:        owner,
	}
}

// WithdrawRequestClaimedEvent is a decoded WithdrawRequestClaimed log: request RequestID paid AmountOfEETH wei to Owner, burning ShareOfEETH shares.
type WithdrawRequestClaimedEvent struct {
	Contract     *types.Address
	RequestID    *big.Int
	AmountOfEETH *big.Int
	ShareOfEETH  *big.Int
	Owner        *types.Address
}

func NewWithdrawRequestClaimedEvent(contract *types.Address, requestID, amountOfEETH, shareOfEETH *big.Int, owner *types.Address) *WithdrawRequestClaimedEvent {
	return &WithdrawRequestClaimedEvent{
		Contract:     contract,
		RequestID:    requestID,
		AmountOfEETH: amountOfEETH,
		ShareOfEETH:  shareOfEETH,
		Owner:        owner,
	}
}
