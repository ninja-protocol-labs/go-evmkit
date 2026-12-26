package link

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// TransferAndCallRequest is transferAndCall(to, amount, data)'s input on Contract, where nil Data sends empty bytes.
type TransferAndCallRequest struct {
	Contract *types.Address
	To       *types.Address
	Amount   *big.Int
	Data     []byte
}

func NewTransferAndCallRequest(contract, to *types.Address, amount *big.Int, data []byte) *TransferAndCallRequest {
	return &TransferAndCallRequest{
		Contract: contract,
		To:       to,
		Amount:   amount,
		Data:     data,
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

// TransferEvent mirrors IERC677's Transfer(from, to, value, data).
type TransferEvent struct {
	Contract *types.Address
	From     *types.Address
	To       *types.Address
	Value    *big.Int
	Data     []byte
}

func NewTransferEvent(contract, from, to *types.Address, value *big.Int, data []byte) *TransferEvent {
	return &TransferEvent{
		Contract: contract,
		From:     from,
		To:       to,
		Value:    value,
		Data:     data,
	}
}
