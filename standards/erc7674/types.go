package erc7674

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// TemporaryApproveRequest is temporaryApprove(spender, value) on Contract, with the allowance lasting only for the sending transaction.
type TemporaryApproveRequest struct {
	Contract *types.Address
	Spender  *types.Address
	Amount   *big.Int
}

func NewTemporaryApproveRequest(contract, spender *types.Address, amount *big.Int) *TemporaryApproveRequest {
	return &TemporaryApproveRequest{
		Contract: contract,
		Spender:  spender,
		Amount:   amount,
	}
}

func (r *TemporaryApproveRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Spender == nil {
		return fmt.Errorf("%w: spender is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Amount, 256) {
		return fmt.Errorf("%w: amount must be a uint256", bind.ErrInvalidRequest)
	}

	return nil
}

// TransientApprovalEvent is the optional TransientApproval: Owner temporarily allowed Spender Value on Contract.
type TransientApprovalEvent struct {
	Contract *types.Address
	Owner    *types.Address
	Spender  *types.Address
	Value    *big.Int
}

func NewTransientApprovalEvent(contract, owner, spender *types.Address, value *big.Int) *TransientApprovalEvent {
	return &TransientApprovalEvent{
		Contract: contract,
		Owner:    owner,
		Spender:  spender,
		Value:    value,
	}
}
