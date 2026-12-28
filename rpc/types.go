package rpc

import (
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// CallArgs is the transaction object eth_call, eth_estimateGas, eth_createAccessList and eth_simulateV1 take; empty fields are omitted.
type CallArgs struct {
	From                 string                 `json:"from,omitempty"`
	To                   string                 `json:"to,omitempty"`
	Gas                  string                 `json:"gas,omitempty"`
	GasPrice             string                 `json:"gasPrice,omitempty"`
	MaxFeePerGas         string                 `json:"maxFeePerGas,omitempty"`
	MaxPriorityFeePerGas string                 `json:"maxPriorityFeePerGas,omitempty"`
	Value                string                 `json:"value,omitempty"`
	Nonce                string                 `json:"nonce,omitempty"`
	Data                 string                 `json:"data,omitempty"`
	AccessList           core.AccessList        `json:"accessList,omitempty"`
	AuthorizationList    core.AuthorizationList `json:"authorizationList,omitempty"`
}

// Clone returns a deep copy of a whose access and authorization lists no longer follow later changes to a; nil clones to nil.
func (a *CallArgs) Clone() *CallArgs {
	if a == nil {
		return nil
	}
	c := *a
	c.AccessList = a.AccessList.Copy()
	c.AuthorizationList = a.AuthorizationList.Copy()
	return &c
}

// NewCallArgs returns CallArgs for a call from from carrying value and data; to and the gas, fee and list fields are set separately.
func NewCallArgs(from, value, data string) *CallArgs {
	return &CallArgs{
		From:  from,
		Value: value,
		Data:  data,
	}
}

// WithTo sets the recipient; leaving it empty deploys a contract.
func (a *CallArgs) WithTo(to string) *CallArgs {
	a.To = to
	return a
}

// WithGas sets the gas limit the node simulates with.
func (a *CallArgs) WithGas(gas string) *CallArgs {
	a.Gas = gas
	return a
}

// WithGasPrice sets a legacy gas price; do not combine with WithMaxFeePerGas.
func (a *CallArgs) WithGasPrice(gasPrice string) *CallArgs {
	a.GasPrice = gasPrice
	return a
}

// WithMaxFeePerGas sets an EIP-1559 fee cap; do not combine with WithGasPrice.
func (a *CallArgs) WithMaxFeePerGas(maxFeePerGas string) *CallArgs {
	a.MaxFeePerGas = maxFeePerGas
	return a
}

// WithMaxPriorityFeePerGas sets an EIP-1559 tip cap.
func (a *CallArgs) WithMaxPriorityFeePerGas(maxPriorityFeePerGas string) *CallArgs {
	a.MaxPriorityFeePerGas = maxPriorityFeePerGas
	return a
}

// WithNonce sets the sender nonce the node simulates with.
func (a *CallArgs) WithNonce(nonce string) *CallArgs {
	a.Nonce = nonce
	return a
}

// WithAccessList sets an EIP-2930 access list.
func (a *CallArgs) WithAccessList(az core.AccessList) *CallArgs {
	a.AccessList = az
	return a
}

// WithAuthorizationList sets an EIP-7702 authorization list; every entry must be signed when the args are encoded.
func (a *CallArgs) WithAuthorizationList(az core.AuthorizationList) *CallArgs {
	a.AuthorizationList = az
	return a
}

// BlockRef is an EIP-1898 block object naming a block by number or tag, or by hash, where with RequireCanonical a non-canonical or unknown hash makes the node return an error, surfaced as *ResponseError.
type BlockRef struct {
	BlockNumber      string `json:"blockNumber,omitempty"`
	BlockHash        string `json:"blockHash,omitempty"`
	RequireCanonical bool   `json:"requireCanonical,omitzero"`
}

// NewCanonicalBlockRef returns a BlockRef for hash that the node must find on the canonical chain.
func NewCanonicalBlockRef(hash string) *BlockRef {
	return &BlockRef{
		BlockHash:        hash,
		RequireCanonical: true,
	}
}

// Validate checks that r names exactly one block, by a tag or hex number or by a 32-byte hash, and sets RequireCanonical only with a hash.
func (r *BlockRef) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: block ref is nil", core.ErrInvalidRequest)
	}
	if r.BlockNumber != "" && r.BlockHash != "" {
		return fmt.Errorf("%w: block ref sets both blockNumber and blockHash", core.ErrInvalidRequest)
	}
	if r.BlockNumber == "" && r.BlockHash == "" {
		return fmt.Errorf("%w: block ref sets neither blockNumber nor blockHash", core.ErrInvalidRequest)
	}
	if r.BlockHash != "" && !ops.IsHexBytes(r.BlockHash, types.HashLength) {
		return fmt.Errorf("%w: blockHash %q is not a 32-byte hex hash", core.ErrInvalidRequest, r.BlockHash)
	}
	if r.BlockNumber != "" {
		switch r.BlockNumber {
		case BlockTagEarliest, BlockTagLatest, BlockTagPending, BlockTagSafe, BlockTagFinalized:
		default:
			if !ops.IsHexUint[uint64](r.BlockNumber) {
				return fmt.Errorf("%w: blockNumber %q is neither a block tag nor a hex number", core.ErrInvalidRequest, r.BlockNumber)
			}
		}
	}
	if r.RequireCanonical && r.BlockHash == "" {
		return fmt.Errorf("%w: requireCanonical needs blockHash", core.ErrInvalidRequest)
	}
	return nil
}
