// Package eip1167 builds and reads EIP-1167 minimal proxies (clones), including OpenZeppelin's immutable-args variant, mirroring solidity/proxy/Clones.sol.
package eip1167

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

// IEIP1167 is implemented by *EIP1167.
type IEIP1167 interface {
	GetClone(ctx context.Context, opts *bind.CallOptions, req *GetCloneRequest) (*Clone, error)
}

var _ IEIP1167 = (*EIP1167)(nil)

// EIP1167 reads contract code over a Client; it holds no address.
type EIP1167 struct {
	c rpc.Client
}

// New returns an EIP1167 reading via cli.
func New(cli rpc.Client) *EIP1167 {
	return &EIP1167{
		c: cli,
	}
}

// GetCloneElement validates opts and req and builds the eth_getCode element decoding into result, for sending in an rpc batch; result.Implementation stays nil when the code is not a clone.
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

	block := opts.Block
	if block == "" {
		block = rpc.BlockTagLatest
	}

	*result = Clone{}
	return rpc.NewElement(id, rpc.MethodETHGetCode, []any{req.Contract.String(), block}, result), nil
}

// GetClone reads req.Contract's code at opts.Block and returns its Clone, or nil when the code is not a minimal proxy; only Block is read from opts.
func (e *EIP1167) GetClone(ctx context.Context, opts *bind.CallOptions, req *GetCloneRequest) (*Clone, error) {
	var clone Clone
	elem, err := GetCloneElement("code", opts, req, &clone)
	if err != nil {
		return nil, err
	}

	if err := e.c.Call(ctx, elem); err != nil {
		return nil, fmt.Errorf("eip1167: getClone: %w", err)
	}
	if clone.Implementation == nil {
		return nil, nil
	}
	return &clone, nil
}
