// Package erc3448 builds and reads ERC-3448 MetaProxies, minimal proxies with immutable metadata and its length appended to their code, mirroring solidity/MetaProxyFactory.sol.
package erc3448

import (
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IERC3448 = (*ERC3448)(nil)

// IERC3448 is implemented by *ERC3448.
type IERC3448 interface {
	IERC3448Reader
}

// ERC3448 reads contract code over a Client and holds no address.
type ERC3448 struct {
	*ERC3448Reader
}

// New returns an ERC3448 reading via c.
func New(c rpc.Client) *ERC3448 {
	return &ERC3448{
		ERC3448Reader: NewERC3448Reader(c),
	}
}

// GetMetaProxyElement validates opts and req and builds the eth_getCode element decoding into result, for an rpc batch, leaving result.Target nil when the code is not a MetaProxy.
func GetMetaProxyElement(id string, opts *bind.CallOptions, req *GetMetaProxyRequest, result *MetaProxy) (rpc.Element, error) {
	if err := req.Validate(); err != nil {
		return rpc.Element{}, fmt.Errorf("erc3448: getMetaProxy: %w", err)
	}
	if result == nil {
		return rpc.Element{}, fmt.Errorf("erc3448: getMetaProxy: %w: result is nil", bind.ErrInvalidRequest)
	}
	if opts == nil {
		opts = bind.NewCallOptions()
	}
	if opts.StateOverride != nil {
		return rpc.Element{}, fmt.Errorf("erc3448: getMetaProxy: %w: eth_getCode takes no state override", bind.ErrInvalidOptions)
	}

	block, err := opts.BlockParam()
	if err != nil {
		return rpc.Element{}, fmt.Errorf("erc3448: getMetaProxy: %w", err)
	}

	*result = MetaProxy{}
	return rpc.NewElement(id, rpc.MethodETHGetCode, []any{req.Contract.String(), block}, result), nil
}
