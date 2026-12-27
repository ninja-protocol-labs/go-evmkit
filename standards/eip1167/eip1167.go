// Package eip1167 builds and reads EIP-1167 minimal proxies (clones), including OpenZeppelin's immutable-args variant, mirroring solidity/proxy/Clones.sol.
package eip1167

import (
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IEIP1167 = (*EIP1167)(nil)

// IEIP1167 is implemented by *EIP1167.
type IEIP1167 interface {
	IEIP1167Reader
}

// EIP1167 reads contract code over a Client and holds no address.
type EIP1167 struct {
	*EIP1167Reader
}

// New returns an EIP1167 reading via c.
func New(c rpc.Client) *EIP1167 {
	return &EIP1167{
		EIP1167Reader: NewEIP1167Reader(c),
	}
}

// GetCloneElement validates opts and req and builds the eth_getCode element decoding into result, for an rpc batch, leaving result.Implementation nil when the code is not a clone.
func GetCloneElement(id string, opts *bind.CallOptions, req *GetCloneRequest, result *Clone) (rpc.Element, error) {
	if err := req.Validate(); err != nil {
		return rpc.Element{}, fmt.Errorf("eip1167: getClone: %w", err)
	}
	if result == nil {
		return rpc.Element{}, fmt.Errorf("eip1167: getClone: %w: result is nil", bind.ErrInvalidRequest)
	}
	if opts == nil {
		opts = bind.NewCallOptions()
	}
	if opts.StateOverride != nil {
		return rpc.Element{}, fmt.Errorf("eip1167: getClone: %w: eth_getCode takes no state override", bind.ErrInvalidOptions)
	}

	block, err := opts.BlockParam()
	if err != nil {
		return rpc.Element{}, fmt.Errorf("eip1167: getClone: %w", err)
	}

	*result = Clone{}
	return rpc.NewElement(id, rpc.MethodETHGetCode, []any{req.Contract.String(), block}, result), nil
}
