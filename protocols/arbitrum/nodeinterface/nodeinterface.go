// Package nodeinterface is a client for Arbitrum Nitro's NodeInterface, the eth_call-only virtual contract every Nitro chain (Arbitrum One, Orbit chains such as Robinhood) serves.
package nodeinterface

import (
	"errors"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

var _ INodeInterface = (*NodeInterface)(nil)

// ErrPriceMoved AuthorizationPosterGas's two answers saw different L2 base fees or L1 prices twice in a row, so their difference is not the authorizations' share.
var ErrPriceMoved = errors.New("nodeinterface: prices changed between the poster gas calls")

// INodeInterface mirrors solidity/NodeInterface.sol, plus AuthorizationPosterGas for type-4 gas limits.
type INodeInterface interface {
	INodeInterfaceReader
}

// NodeInterface calls Nitro's NodeInterface at each request's Contract over a Client, with opts carrying the simulated from, value and block.
type NodeInterface struct {
	*NodeInterfaceReader
}

// New returns a NodeInterface calling via c.
func New(c rpc.Client) *NodeInterface {
	return &NodeInterface{
		NodeInterfaceReader: NewNodeInterfaceReader(c),
	}
}

// GasEstimateL1ComponentElement returns a batchable eth_call for gasEstimateL1Component that decodes into result.
func GasEstimateL1ComponentElement(id string, opts *bind.CallOptions, req *GasEstimateL1ComponentRequest, result *GasEstimateL1Component) (rpc.Element, error) {
	if err := req.Validate(); err != nil {
		return rpc.Element{}, fmt.Errorf("nodeinterface: gasEstimateL1Component: %w", err)
	}
	if result == nil {
		return rpc.Element{}, fmt.Errorf("nodeinterface: gasEstimateL1Component: %w: result is nil", bind.ErrInvalidRequest)
	}
	if opts == nil {
		opts = bind.NewCallOptions()
	}
	if err := opts.StateOverride.Validate(); err != nil {
		return rpc.Element{}, fmt.Errorf("nodeinterface: gasEstimateL1Component: %w: %w", bind.ErrInvalidOptions, err)
	}

	to := req.To
	if to == nil {
		to = types.NewAddressFromBytes(nil)
	}
	calldata, err := EncodeGasEstimateL1Component(to, req.ContractCreation, req.Data)
	if err != nil {
		return rpc.Element{}, fmt.Errorf("nodeinterface: gasEstimateL1Component: %w", err)
	}

	var from, value string
	if opts.From != nil {
		from = opts.From.String()
	}
	if opts.Value != nil {
		value, err = encoding.Hex.EncodeBig(opts.Value)
		if err != nil {
			return rpc.Element{}, fmt.Errorf("nodeinterface: gasEstimateL1Component: %w: value: %w", bind.ErrInvalidOptions, err)
		}
	}
	args := rpc.NewCallArgs(from, value, encoding.Hex.EncodePrefixed(calldata)).WithTo(req.Contract.String())
	block, err := opts.BlockParam()
	if err != nil {
		return rpc.Element{}, fmt.Errorf("nodeinterface: gasEstimateL1Component: %w", err)
	}

	*result = GasEstimateL1Component{}
	e := rpc.ETHCall(id, args, block, opts.StateOverride, nil)
	e.Result = result
	return e, nil
}
