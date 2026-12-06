// Package eip2304 is a client for EIP-2304 multichain ENS addresses: the addr(bytes32,uint256) profile, its recommended setAddr, and the spec's text/binary address encodings.
package eip2304

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
)

// IEIP2304 is the multicoin addr resolver profile plus its recommended setter and the ERC-165 it is detected by.
type IEIP2304 interface {
	erc165.IERC165

	Addr(ctx context.Context, opts *bind.CallOptions, req *AddrRequest) ([]byte, error)
	SetAddr(ctx context.Context, opts *bind.TransactOptions, req *SetAddrRequest) (core.Transaction, *types.Hash, error)
}

var _ IEIP2304 = (*EIP2304)(nil)

// EIP2304 calls any EIP-2304 resolver over a Client; it holds no contract address.
type EIP2304 struct {
	*erc165.ERC165

	c rpc.Client
}

// New returns an EIP2304 calling resolvers via cli.
func New(cli rpc.Client) *EIP2304 {
	return &EIP2304{
		ERC165: erc165.New(cli),
		c:      cli,
	}
}

// Addr calls addr(req.Node, req.CoinType) on the resolver req.Contract; empty means no address, see FormatAddress for text.
func (e *EIP2304) Addr(ctx context.Context, opts *bind.CallOptions, req *AddrRequest) ([]byte, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("eip2304: addr: %w", err)
	}

	calldata, err := EncodeAddr(req.Node, req.CoinType)
	if err != nil {
		return nil, fmt.Errorf("eip2304: addr: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("eip2304: addr: %w", err)
	}

	addr, err := DecodeAddr(data)
	if err != nil {
		return nil, fmt.Errorf("eip2304: addr: %w", err)
	}
	return addr, nil
}

// SetAddr sends setAddr(req.Node, req.CoinType, req.Addr); the resolver decides who may call it, and it emits AddressChanged.
func (e *EIP2304) SetAddr(ctx context.Context, opts *bind.TransactOptions, req *SetAddrRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("eip2304: setAddr: %w", err)
	}

	calldata, err := EncodeSetAddr(req.Node, req.CoinType, req.Addr)
	if err != nil {
		return nil, nil, fmt.Errorf("eip2304: setAddr: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("eip2304: setAddr: %w", err)
	}

	return signed, hash, nil
}
