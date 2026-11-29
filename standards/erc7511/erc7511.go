// Package erc7511 builds and reads ERC-7511 minimal proxies, the PUSH0 form of EIP-1167, exactly as the ERC specifies (solidity/Clone0Factory.sol).
package erc7511

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

// IERC7511 is implemented by *ERC7511.
type IERC7511 interface {
	GetClone(ctx context.Context, opts *bind.CallOptions, req *GetCloneRequest) (*Clone, error)
}

var _ IERC7511 = (*ERC7511)(nil)

// ERC7511 reads contract code over a Client; it holds no address.
type ERC7511 struct {
	c rpc.Client
}

// New returns an ERC7511 reading via cli.
func New(cli rpc.Client) *ERC7511 {
	return &ERC7511{
		c: cli,
	}
}

// GetCloneElement validates opts and req and builds the eth_getCode element decoding into result, for sending in an rpc batch; result.Implementation stays nil when the code is not a clone.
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

	block := opts.Block
	if block == "" {
		block = rpc.BlockTagLatest
	}

	*result = Clone{}
	return rpc.NewElement(id, rpc.MethodETHGetCode, []any{req.Contract.String(), block}, result), nil
}

// GetClone reads req.Contract's code at opts.Block and returns its Clone, or nil when the code is not an ERC-7511 proxy; only Block is read from opts.
func (e *ERC7511) GetClone(ctx context.Context, opts *bind.CallOptions, req *GetCloneRequest) (*Clone, error) {
	var clone Clone
	elem, err := GetCloneElement("code", opts, req, &clone)
	if err != nil {
		return nil, err
	}

	if err := e.c.Call(ctx, elem); err != nil {
		return nil, fmt.Errorf("erc7511: getClone: %w", err)
	}
	if clone.Implementation == nil {
		return nil, nil
	}
	return &clone, nil
}
