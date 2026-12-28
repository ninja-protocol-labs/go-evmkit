package erc7821

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// Mode is an ERC-7579 execution mode word.
type Mode [32]byte

var (
	modeBatch           = Mode{0x01}
	modeBatchWithOpData = Mode{0x01, 0x00, 0x00, 0x00, 0x00, 0x00, 0x78, 0x21, 0x00, 0x01}
	modeBatchOfBatches  = Mode{0x01, 0x00, 0x00, 0x00, 0x00, 0x00, 0x78, 0x21, 0x00, 0x02}
)

// ModeBatch returns the mode for a single batch without opData (0x01000000000000000000…).
func ModeBatch() Mode {
	return modeBatch
}

// ModeBatchWithOpData returns the mode for a single batch with optional opData (0x01000000000078210001…).
func ModeBatchWithOpData() Mode {
	return modeBatchWithOpData
}

// ModeBatchOfBatches returns the mode that runs each inner executionData as a ModeBatchWithOpData batch (0x01000000000078210002…).
func ModeBatchOfBatches() Mode {
	return modeBatchOfBatches
}

// Call is one entry of an execution batch, where a nil To targets the executor itself.
type Call struct {
	To    *types.Address
	Value *big.Int
	Data  []byte
}

func NewCall(to *types.Address, value *big.Int, data []byte) *Call {
	return &Call{
		To:    to,
		Value: value,
		Data:  data,
	}
}

func (c *Call) Validate() error {
	if c == nil {
		return fmt.Errorf("%w: call is nil", bind.ErrInvalidRequest)
	}

	if c.Value != nil && !ops.IsUint(c.Value, 256) {
		return fmt.Errorf("%w: value must be a uint256", bind.ErrInvalidRequest)
	}

	return nil
}

func (c *Call) tuple() []any {
	to := c.To
	if to == nil {
		to = types.ZeroAddress()
	}

	value := ops.BigOrZero(c.Value)

	data := c.Data
	if data == nil {
		data = []byte{}
	}

	return []any{to, value, data}
}

// SupportsExecutionModeRequest is supportsExecutionMode(mode)'s input on Contract.
type SupportsExecutionModeRequest struct {
	Contract *types.Address
	Mode     Mode
}

func NewSupportsExecutionModeRequest(contract *types.Address, mode Mode) *SupportsExecutionModeRequest {
	return &SupportsExecutionModeRequest{
		Contract: contract,
		Mode:     mode,
	}
}

func (r *SupportsExecutionModeRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// ExecuteRequest is execute(mode, executionData)'s input on Contract, with ExecutionData built by the EncodeExecutionData helpers.
type ExecuteRequest struct {
	Contract      *types.Address
	Mode          Mode
	ExecutionData []byte
}

func NewExecuteRequest(contract *types.Address, mode Mode, executionData []byte) *ExecuteRequest {
	return &ExecuteRequest{
		Contract:      contract,
		Mode:          mode,
		ExecutionData: executionData,
	}
}

func (r *ExecuteRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if len(r.ExecutionData) == 0 {
		return fmt.Errorf("%w: executionData is empty", bind.ErrInvalidRequest)
	}

	return nil
}
