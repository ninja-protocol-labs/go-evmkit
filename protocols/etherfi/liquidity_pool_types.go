package etherfi

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// DepositRequest is deposit()'s input on Contract, with Amount sent as msg.value, or deposit(referral)'s when Referral is set.
type DepositRequest struct {
	Contract *types.Address
	Amount   *big.Int
	Referral *types.Address
}

func NewDepositRequest(contract *types.Address, amount *big.Int, referral *types.Address) *DepositRequest {
	return &DepositRequest{
		Contract: contract,
		Amount:   amount,
		Referral: referral,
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

// RequestWithdrawRequest is requestWithdraw(recipient, amount)'s input on Contract, pulling Amount eETH from the sender and minting the request NFT to Recipient.
type RequestWithdrawRequest struct {
	Contract  *types.Address
	Recipient *types.Address
	Amount    *big.Int
}

func NewRequestWithdrawRequest(contract, recipient *types.Address, amount *big.Int) *RequestWithdrawRequest {
	return &RequestWithdrawRequest{
		Contract:  contract,
		Recipient: recipient,
		Amount:    amount,
	}
}

func (r *RequestWithdrawRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Recipient == nil {
		return fmt.Errorf("%w: recipient is nil", bind.ErrInvalidRequest)
	}

	if r.Amount == nil {
		return fmt.Errorf("%w: amount is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Amount, 256) {
		return fmt.Errorf("%w: amount is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// RequestWithdrawWithPermitRequest is requestWithdrawWithPermit(recipient, amount, permit)'s input on Contract, whose Permit lets the pool pull the sender's eETH.
type RequestWithdrawWithPermitRequest struct {
	Contract  *types.Address
	Recipient *types.Address
	Amount    *big.Int
	Permit    *PermitInput
}

func NewRequestWithdrawWithPermitRequest(contract, recipient *types.Address, amount *big.Int, permit *PermitInput) *RequestWithdrawWithPermitRequest {
	return &RequestWithdrawWithPermitRequest{
		Contract:  contract,
		Recipient: recipient,
		Amount:    amount,
		Permit:    permit,
	}
}

func (r *RequestWithdrawWithPermitRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Recipient == nil {
		return fmt.Errorf("%w: recipient is nil", bind.ErrInvalidRequest)
	}

	if r.Amount == nil {
		return fmt.Errorf("%w: amount is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Amount, 256) {
		return fmt.Errorf("%w: amount is out of uint256 range", bind.ErrInvalidRequest)
	}

	if err := r.Permit.Validate(); err != nil {
		return err
	}

	return nil
}

// DepositEvent is a decoded LiquidityPool Deposit log: Sender staked Amount wei from Source (1 for eETH staking) with Referral.
type DepositEvent struct {
	Contract *types.Address
	Sender   *types.Address
	Amount   *big.Int
	Source   uint8
	Referral *types.Address
}

func NewDepositEvent(contract, sender *types.Address, amount *big.Int, source uint8, referral *types.Address) *DepositEvent {
	return &DepositEvent{
		Contract: contract,
		Sender:   sender,
		Amount:   amount,
		Source:   source,
		Referral: referral,
	}
}

// WithdrawEvent is a decoded LiquidityPool Withdraw log: Sender requested or withdrew Amount eETH for Recipient from Source.
type WithdrawEvent struct {
	Contract  *types.Address
	Sender    *types.Address
	Recipient *types.Address
	Amount    *big.Int
	Source    uint8
}

func NewWithdrawEvent(contract, sender, recipient *types.Address, amount *big.Int, source uint8) *WithdrawEvent {
	return &WithdrawEvent{
		Contract:  contract,
		Sender:    sender,
		Recipient: recipient,
		Amount:    amount,
		Source:    source,
	}
}
