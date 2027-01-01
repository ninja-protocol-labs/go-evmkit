package rocketpool

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// DepositRequest is deposit()'s input on Contract, with Amount sent as msg.value.
type DepositRequest struct {
	Contract *types.Address
	Amount   *big.Int
}

func NewDepositRequest(contract *types.Address, amount *big.Int) *DepositRequest {
	return &DepositRequest{
		Contract: contract,
		Amount:   amount,
	}
}

func (r *DepositRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Amount == nil {
		return fmt.Errorf("%w: amount is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Amount, 256) {
		return fmt.Errorf("%w: amount is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// DepositReceivedEvent is a decoded DepositReceived log: From staked Amount wei, fee included, at Time.
type DepositReceivedEvent struct {
	Contract *types.Address
	From     *types.Address
	Amount   *big.Int
	Time     *big.Int
}

func NewDepositReceivedEvent(contract, from *types.Address, amount, time *big.Int) *DepositReceivedEvent {
	return &DepositReceivedEvent{
		Contract: contract,
		From:     from,
		Amount:   amount,
		Time:     time,
	}
}
