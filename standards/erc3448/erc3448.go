// Package erc3448 builds and reads ERC-3448 MetaProxies, minimal proxies with immutable metadata and its length appended to their code, mirroring solidity/MetaProxyFactory.sol.
package erc3448

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

// IERC3448 is implemented by *ERC3448.
type IERC3448 interface {
	GetMetaProxy(ctx context.Context, opts *bind.CallOptions, req *GetMetaProxyRequest) (*MetaProxy, error)
}

var _ IERC3448 = (*ERC3448)(nil)

// ERC3448 reads contract code over a Client; it holds no address.
type ERC3448 struct {
	c rpc.Client
}

// New returns an ERC3448 reading via cli.
func New(cli rpc.Client) *ERC3448 {
	return &ERC3448{
		c: cli,
	}
}

// GetMetaProxyElement validates opts and req and builds the eth_getCode element decoding into result, for sending in an rpc batch; result.Target stays nil when the code is not a MetaProxy.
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

	block := opts.Block
	if block == "" {
		block = rpc.BlockTagLatest
	}

	*result = MetaProxy{}
	return rpc.NewElement(id, rpc.MethodETHGetCode, []any{req.Contract.String(), block}, result), nil
}

// GetMetaProxy reads req.Contract's code at opts.Block and returns its MetaProxy, or nil when the code is not one; only Block is read from opts.
func (e *ERC3448) GetMetaProxy(ctx context.Context, opts *bind.CallOptions, req *GetMetaProxyRequest) (*MetaProxy, error) {
	var proxy MetaProxy
	elem, err := GetMetaProxyElement("code", opts, req, &proxy)
	if err != nil {
		return nil, err
	}

	if err := e.c.Call(ctx, elem); err != nil {
		return nil, fmt.Errorf("erc3448: getMetaProxy: %w", err)
	}
	if proxy.Target == nil {
		return nil, nil
	}
	return &proxy, nil
}
