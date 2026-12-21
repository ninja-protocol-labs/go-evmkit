package erc1363

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// TransferAndCallRequest is transferAndCall(to, amount)'s input on Contract.
type TransferAndCallRequest struct {
	Contract *types.Address
	To       *types.Address
	Amount   *big.Int
}

func NewTransferAndCallRequest(contract *types.Address, to *types.Address, amount *big.Int) *TransferAndCallRequest {
	return &TransferAndCallRequest{
		Contract: contract,
		To:       to,
		Amount:   amount,
	}
}

func (r *TransferAndCallRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.To == nil {
		return fmt.Errorf("%w: to is nil", bind.ErrInvalidRequest)
	}

	if r.Amount == nil {
		return fmt.Errorf("%w: amount is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Amount, 256) {
		return fmt.Errorf("%w: amount is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// TransferAndCallWithDataRequest is transferAndCall(to, amount, data)'s input on Contract, where Data goes to the callback as is and may be empty but not nil.
type TransferAndCallWithDataRequest struct {
	Contract *types.Address
	To       *types.Address
	Amount   *big.Int
	Data     []byte
}

func NewTransferAndCallWithDataRequest(contract *types.Address, to *types.Address, amount *big.Int, data []byte) *TransferAndCallWithDataRequest {
	return &TransferAndCallWithDataRequest{
		Contract: contract,
		To:       to,
		Amount:   amount,
		Data:     data,
	}
}

func (r *TransferAndCallWithDataRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.To == nil {
		return fmt.Errorf("%w: to is nil", bind.ErrInvalidRequest)
	}

	if r.Amount == nil {
		return fmt.Errorf("%w: amount is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Amount, 256) {
		return fmt.Errorf("%w: amount is out of uint256 range", bind.ErrInvalidRequest)
	}

	if r.Data == nil {
		return fmt.Errorf("%w: data is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// TransferFromAndCallRequest is transferFromAndCall(from, to, amount)'s input on Contract.
type TransferFromAndCallRequest struct {
	Contract *types.Address
	From     *types.Address
	To       *types.Address
	Amount   *big.Int
}

func NewTransferFromAndCallRequest(contract *types.Address, from *types.Address, to *types.Address, amount *big.Int) *TransferFromAndCallRequest {
	return &TransferFromAndCallRequest{
		Contract: contract,
		From:     from,
		To:       to,
		Amount:   amount,
	}
}

func (r *TransferFromAndCallRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.From == nil {
		return fmt.Errorf("%w: from is nil", bind.ErrInvalidRequest)
	}

	if r.To == nil {
		return fmt.Errorf("%w: to is nil", bind.ErrInvalidRequest)
	}

	if r.Amount == nil {
		return fmt.Errorf("%w: amount is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Amount, 256) {
		return fmt.Errorf("%w: amount is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// TransferFromAndCallWithDataRequest is transferFromAndCall(from, to, amount, data)'s input on Contract, where Data goes to the callback as is and may be empty but not nil.
type TransferFromAndCallWithDataRequest struct {
	Contract *types.Address
	From     *types.Address
	To       *types.Address
	Amount   *big.Int
	Data     []byte
}

func NewTransferFromAndCallWithDataRequest(contract *types.Address, from *types.Address, to *types.Address, amount *big.Int, data []byte) *TransferFromAndCallWithDataRequest {
	return &TransferFromAndCallWithDataRequest{
		Contract: contract,
		From:     from,
		To:       to,
		Amount:   amount,
		Data:     data,
	}
}

func (r *TransferFromAndCallWithDataRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.From == nil {
		return fmt.Errorf("%w: from is nil", bind.ErrInvalidRequest)
	}

	if r.To == nil {
		return fmt.Errorf("%w: to is nil", bind.ErrInvalidRequest)
	}

	if r.Amount == nil {
		return fmt.Errorf("%w: amount is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Amount, 256) {
		return fmt.Errorf("%w: amount is out of uint256 range", bind.ErrInvalidRequest)
	}

	if r.Data == nil {
		return fmt.Errorf("%w: data is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// ApproveAndCallRequest is approveAndCall(spender, amount)'s input on Contract.
type ApproveAndCallRequest struct {
	Contract *types.Address
	Spender  *types.Address
	Amount   *big.Int
}

func NewApproveAndCallRequest(contract *types.Address, spender *types.Address, amount *big.Int) *ApproveAndCallRequest {
	return &ApproveAndCallRequest{
		Contract: contract,
		Spender:  spender,
		Amount:   amount,
	}
}

func (r *ApproveAndCallRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Spender == nil {
		return fmt.Errorf("%w: spender is nil", bind.ErrInvalidRequest)
	}

	if r.Amount == nil {
		return fmt.Errorf("%w: amount is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Amount, 256) {
		return fmt.Errorf("%w: amount is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// ApproveAndCallWithDataRequest is approveAndCall(spender, amount, data)'s input on Contract, where Data goes to the callback as is and may be empty but not nil.
type ApproveAndCallWithDataRequest struct {
	Contract *types.Address
	Spender  *types.Address
	Amount   *big.Int
	Data     []byte
}

func NewApproveAndCallWithDataRequest(contract *types.Address, spender *types.Address, amount *big.Int, data []byte) *ApproveAndCallWithDataRequest {
	return &ApproveAndCallWithDataRequest{
		Contract: contract,
		Spender:  spender,
		Amount:   amount,
		Data:     data,
	}
}

func (r *ApproveAndCallWithDataRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Spender == nil {
		return fmt.Errorf("%w: spender is nil", bind.ErrInvalidRequest)
	}

	if r.Amount == nil {
		return fmt.Errorf("%w: amount is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Amount, 256) {
		return fmt.Errorf("%w: amount is out of uint256 range", bind.ErrInvalidRequest)
	}

	if r.Data == nil {
		return fmt.Errorf("%w: data is nil", bind.ErrInvalidRequest)
	}

	return nil
}
