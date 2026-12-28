package rpc

import (
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

// SimulateRequest is the eth_simulateV1 payload: blocks simulated in order on top of the requested block.
type SimulateRequest struct {
	BlockStateCalls        []SimulateBlock `json:"blockStateCalls"`
	TraceTransfers         bool            `json:"traceTransfers,omitzero"`
	Validation             bool            `json:"validation,omitzero"`
	ReturnFullTransactions bool            `json:"returnFullTransactions,omitzero"`
}

// SimulateBlock is one simulated block: header overrides, state overrides applied before its calls, and the calls in order.
type SimulateBlock struct {
	BlockOverrides *BlockOverrides `json:"blockOverrides,omitempty"`
	StateOverrides *StateOverride  `json:"stateOverrides,omitempty"`
	Calls          []CallArgs      `json:"calls"`
}

// BlockOverrides replaces header fields of a simulated block; nil fields keep the node's defaults.
type BlockOverrides struct {
	Number        *uint64
	Time          *uint64
	GasLimit      *uint64
	FeeRecipient  *types.Address
	PrevRandao    *types.Hash
	BaseFeePerGas *big.Int
	BlobBaseFee   *big.Int
	Withdrawals   []core.Withdrawal
}

// NewSimulateRequest returns an eth_simulateV1 payload simulating blocks in order; it copies the block list but shares each block's calls and overrides, so use Clone before handing it to another goroutine.
func NewSimulateRequest(blocks ...SimulateBlock) *SimulateRequest {
	return &SimulateRequest{BlockStateCalls: append([]SimulateBlock{}, blocks...)}
}

// Clone returns a deep copy of r that shares nothing with it; nil clones to nil.
func (r *SimulateRequest) Clone() *SimulateRequest {
	if r == nil {
		return nil
	}
	c := *r
	c.BlockStateCalls = make([]SimulateBlock, len(r.BlockStateCalls))
	for i := range r.BlockStateCalls {
		c.BlockStateCalls[i] = *r.BlockStateCalls[i].Clone()
	}
	return &c
}

// WithTraceTransfers makes the node report native transfers as ERC-7528 logs.
func (r *SimulateRequest) WithTraceTransfers() *SimulateRequest {
	r.TraceTransfers = true
	return r
}

// WithValidation makes the node enforce nonce, balance and fee checks like a real block.
func (r *SimulateRequest) WithValidation() *SimulateRequest {
	r.Validation = true
	return r
}

// WithReturnFullTransactions makes the node return full transaction objects in the blocks.
func (r *SimulateRequest) WithReturnFullTransactions() *SimulateRequest {
	r.ReturnFullTransactions = true
	return r
}

// NewSimulateBlock returns a simulated block running calls in order; it copies the call list but shares each call's access and authorization lists.
func NewSimulateBlock(calls ...CallArgs) *SimulateBlock {
	return &SimulateBlock{
		Calls: append([]CallArgs{}, calls...),
	}
}

// Clone returns a deep copy of b, its overrides and calls included; nil clones to nil.
func (b *SimulateBlock) Clone() *SimulateBlock {
	if b == nil {
		return nil
	}

	c := NewSimulateBlock().WithBlockOverrides(b.BlockOverrides.Clone())
	if b.StateOverrides != nil {
		c.StateOverrides = b.StateOverrides.Clone()
	}
	if b.Calls != nil {
		c.Calls = make([]CallArgs, len(b.Calls))
		for i := range b.Calls {
			c.Calls[i] = *b.Calls[i].Clone()
		}
	}
	return c
}

// WithBlockOverrides sets the block's header overrides.
func (b *SimulateBlock) WithBlockOverrides(o *BlockOverrides) *SimulateBlock {
	b.BlockOverrides = o
	return b
}

// WithStateOverrides sets the state overrides applied before the block's calls.
func (b *SimulateBlock) WithStateOverrides(o *StateOverride) *SimulateBlock {
	b.StateOverrides = o
	return b
}

// Clone returns a deep copy of o; nil clones to nil.
func (o *BlockOverrides) Clone() *BlockOverrides {
	if o == nil {
		return nil
	}
	c := NewBlockOverrides()
	if o.Number != nil {
		c.Number = new(*o.Number)
	}
	if o.Time != nil {
		c.Time = new(*o.Time)
	}
	if o.GasLimit != nil {
		c.GasLimit = new(*o.GasLimit)
	}
	if o.FeeRecipient != nil {
		c.FeeRecipient = o.FeeRecipient.Copy()
	}
	if o.PrevRandao != nil {
		c.PrevRandao = o.PrevRandao.Copy()
	}
	if o.BaseFeePerGas != nil {
		c.BaseFeePerGas = new(big.Int).Set(o.BaseFeePerGas)
	}
	if o.BlobBaseFee != nil {
		c.BlobBaseFee = new(big.Int).Set(o.BlobBaseFee)
	}
	if o.Withdrawals != nil {
		c.Withdrawals = make([]core.Withdrawal, len(o.Withdrawals))
		for i, w := range o.Withdrawals {
			c.Withdrawals[i] = w
			if w.Address != nil {
				c.Withdrawals[i].Address = w.Address.Copy()
			}
		}
	}
	return c
}

// NewBlockOverrides returns empty header overrides that keep every node default.
func NewBlockOverrides() *BlockOverrides {
	return &BlockOverrides{}
}

// WithNumber overrides the block number.
func (o *BlockOverrides) WithNumber(number uint64) *BlockOverrides {
	o.Number = &number
	return o
}

// WithTime overrides the block timestamp in seconds.
func (o *BlockOverrides) WithTime(time uint64) *BlockOverrides {
	o.Time = &time
	return o
}

// WithGasLimit overrides the block gas limit.
func (o *BlockOverrides) WithGasLimit(gasLimit uint64) *BlockOverrides {
	o.GasLimit = &gasLimit
	return o
}

// WithFeeRecipient overrides the block coinbase.
func (o *BlockOverrides) WithFeeRecipient(feeRecipient *types.Address) *BlockOverrides {
	o.FeeRecipient = feeRecipient
	return o
}

// WithPrevRandao overrides the block prevRandao.
func (o *BlockOverrides) WithPrevRandao(prevRandao *types.Hash) *BlockOverrides {
	o.PrevRandao = prevRandao
	return o
}

// WithBaseFeePerGas overrides the block base fee.
func (o *BlockOverrides) WithBaseFeePerGas(baseFeePerGas *big.Int) *BlockOverrides {
	o.BaseFeePerGas = baseFeePerGas
	return o
}

// WithBlobBaseFee overrides the block blob base fee.
func (o *BlockOverrides) WithBlobBaseFee(blobBaseFee *big.Int) *BlockOverrides {
	o.BlobBaseFee = blobBaseFee
	return o
}

// WithWithdrawals overrides the block's withdrawals.
func (o *BlockOverrides) WithWithdrawals(withdrawals []core.Withdrawal) *BlockOverrides {
	o.Withdrawals = withdrawals
	return o
}

// MarshalJSON encodes the set fields as hex quantities; a negative or nil-address value fails.
func (o *BlockOverrides) MarshalJSON() ([]byte, error) {
	type withdrawal struct {
		Index          string `json:"index"`
		ValidatorIndex string `json:"validatorIndex"`
		Address        string `json:"address"`
		Amount         string `json:"amount"`
	}
	var out struct {
		Number        string       `json:"number,omitempty"`
		Time          string       `json:"time,omitempty"`
		GasLimit      string       `json:"gasLimit,omitempty"`
		FeeRecipient  string       `json:"feeRecipient,omitempty"`
		PrevRandao    string       `json:"prevRandao,omitempty"`
		BaseFeePerGas string       `json:"baseFeePerGas,omitempty"`
		BlobBaseFee   string       `json:"blobBaseFee,omitempty"`
		Withdrawals   []withdrawal `json:"withdrawals,omitempty"`
	}
	if o.Number != nil {
		out.Number = encoding.Hex.EncodeUint64(*o.Number)
	}
	if o.Time != nil {
		out.Time = encoding.Hex.EncodeUint64(*o.Time)
	}
	if o.GasLimit != nil {
		out.GasLimit = encoding.Hex.EncodeUint64(*o.GasLimit)
	}
	if o.FeeRecipient != nil {
		out.FeeRecipient = o.FeeRecipient.String()
	}
	if o.PrevRandao != nil {
		out.PrevRandao = o.PrevRandao.String()
	}
	var err error
	if o.BaseFeePerGas != nil {
		if out.BaseFeePerGas, err = encoding.Hex.EncodeBig(o.BaseFeePerGas); err != nil {
			return nil, fmt.Errorf("rpc: blockOverrides: baseFeePerGas: %w", err)
		}
	}
	if o.BlobBaseFee != nil {
		if out.BlobBaseFee, err = encoding.Hex.EncodeBig(o.BlobBaseFee); err != nil {
			return nil, fmt.Errorf("rpc: blockOverrides: blobBaseFee: %w", err)
		}
	}
	for i := range o.Withdrawals {
		if o.Withdrawals[i].Address == nil {
			return nil, fmt.Errorf("rpc: blockOverrides: withdrawals[%d]: address is nil", i)
		}
		out.Withdrawals = append(out.Withdrawals, withdrawal{
			Index:          encoding.Hex.EncodeUint64(o.Withdrawals[i].Index),
			ValidatorIndex: encoding.Hex.EncodeUint64(o.Withdrawals[i].ValidatorIndex),
			Address:        o.Withdrawals[i].Address.String(),
			Amount:         encoding.Hex.EncodeUint64(o.Withdrawals[i].Amount),
		})
	}
	return json.Marshal(out)
}

// SimulatedBlock is one block of an eth_simulateV1 result: its header and the outcome of each call.
type SimulatedBlock struct {
	core.Block
	Calls []SimulatedCall
}

// SimulatedCall is the outcome of one simulated call.
type SimulatedCall struct {
	Status     bool // true for 0x1, false for 0x0
	GasUsed    uint64
	ReturnData []byte
	Logs       []core.Log
	Error      *ResponseError // the node's error when the call fails, nil otherwise; Monad omits its code
}

// UnmarshalJSON decodes a simulated block: the header as a core.Block and its calls; null resets b.
func (b *SimulatedBlock) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		*b = SimulatedBlock{}
		return nil
	}

	var out SimulatedBlock
	if err := out.Block.UnmarshalJSON(data); err != nil {
		return fmt.Errorf("rpc: simulatedBlock: %w", err)
	}
	var j struct {
		Calls *[]struct {
			Status     *string          `json:"status"`
			GasUsed    *string          `json:"gasUsed"`
			ReturnData *string          `json:"returnData"`
			Logs       []jsontext.Value `json:"logs"`
			Error      *struct {
				Code    int            `json:"code"`
				Message string         `json:"message"`
				Data    jsontext.Value `json:"data"`
			} `json:"error"`
		} `json:"calls"`
	}
	if err := json.Unmarshal(data, &j); err != nil {
		return fmt.Errorf("rpc: simulatedBlock: %w", err)
	}
	if j.Calls == nil {
		return fmt.Errorf("rpc: simulatedBlock: missing calls")
	}

	out.Calls = make([]SimulatedCall, len(*j.Calls))
	for i, c := range *j.Calls {
		if c.Status == nil || (*c.Status != "0x0" && *c.Status != "0x1") {
			return fmt.Errorf("rpc: simulatedBlock: calls[%d]: invalid status", i)
		}
		out.Calls[i].Status = *c.Status == "0x1"
		if c.GasUsed == nil {
			return fmt.Errorf("rpc: simulatedBlock: calls[%d]: missing gasUsed", i)
		}
		gasUsed, err := encoding.Hex.DecodeUint64(*c.GasUsed)
		if err != nil {
			return fmt.Errorf("rpc: simulatedBlock: calls[%d]: gasUsed: %w", i, err)
		}
		out.Calls[i].GasUsed = gasUsed
		if c.ReturnData == nil {
			return fmt.Errorf("rpc: simulatedBlock: calls[%d]: missing returnData", i)
		}
		if out.Calls[i].ReturnData, err = encoding.Hex.Decode(*c.ReturnData); err != nil {
			return fmt.Errorf("rpc: simulatedBlock: calls[%d]: returnData: %w", i, err)
		}
		if c.Logs != nil {
			out.Calls[i].Logs = make([]core.Log, len(c.Logs))
		}
		for k := range c.Logs {
			if err := out.Calls[i].Logs[k].UnmarshalJSON(c.Logs[k]); err != nil {
				return fmt.Errorf("rpc: simulatedBlock: calls[%d]: logs[%d]: %w", i, k, err)
			}
		}
		if c.Error != nil {
			if out.Calls[i].Status {
				return fmt.Errorf("rpc: simulatedBlock: calls[%d]: status 0x1 with an error", i)
			}
			out.Calls[i].Error = &ResponseError{Code: c.Error.Code, Message: c.Error.Message, Data: bytes.Clone(c.Error.Data)}
		}
	}

	*b = out
	return nil
}
