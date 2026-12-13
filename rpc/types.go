package rpc

import "github.com/ninja-protocol-labs/go-evmkit/core"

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
