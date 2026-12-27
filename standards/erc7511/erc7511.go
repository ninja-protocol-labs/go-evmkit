// Package erc7511 builds and reads ERC-7511 minimal proxies, the PUSH0 form of EIP-1167, exactly as the ERC specifies (solidity/Clone0Factory.sol).
package erc7511

import (
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IERC7511 = (*ERC7511)(nil)

// IERC7511 is implemented by *ERC7511.
type IERC7511 interface {
	IERC7511Reader
}

// ERC7511 reads contract code over a Client and holds no address.
type ERC7511 struct {
	*ERC7511Reader
}

// New returns an ERC7511 reading via c.
func New(c rpc.Client) *ERC7511 {
	return &ERC7511{
		ERC7511Reader: NewERC7511Reader(c),
	}
}

// GetCloneElement validates opts and req and builds the eth_getCode element decoding into result, for an rpc batch, leaving result.Implementation nil when the code is not a clone.
func GetCloneElement(id string, opts *bind.CallOptions, req *GetCloneRequest, result *Clone) (rpc.Element, error) {
	if err := req.Validate(); err != nil {
		return rpc.Element{}, fmt.Errorf("erc7511: getClone: %w", err)
	}
	if result == nil {
		return rpc.Element{}, fmt.Errorf("erc7511: getClone: %w: result is nil", bind.ErrInvalidRequest)
	}
	if opts == nil {
		opts = bind.NewCallOptions()
	}
	if opts.StateOverride != nil {
		return rpc.Element{}, fmt.Errorf("erc7511: getClone: %w: eth_getCode takes no state override", bind.ErrInvalidOptions)
	}

	block, err := opts.BlockParam()
	if err != nil {
		return rpc.Element{}, fmt.Errorf("erc7511: getClone: %w", err)
	}

	*result = Clone{}
	return rpc.NewElement(id, rpc.MethodETHGetCode, []any{req.Contract.String(), block}, result), nil
}
