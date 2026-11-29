// Package erc5267 is a client for ERC-5267 EIP-712 domain retrieval, mirroring solidity/interfaces/IERC5267.sol.
package erc5267

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

// IERC5267 is implemented by *ERC5267.
type IERC5267 interface {
	EIP712Domain(ctx context.Context, opts *bind.CallOptions, req *EIP712DomainRequest) (*EIP712Domain, error)
}

var _ IERC5267 = (*ERC5267)(nil)

// ERC5267 calls any ERC-5267 contract over a Client; it holds no address.
type ERC5267 struct {
	c rpc.Client
}

// New returns an ERC5267 calling contracts via cli.
func New(cli rpc.Client) *ERC5267 {
	return &ERC5267{
		c: cli,
	}
}

// EIP712Domain returns req.Contract's eip712Domain(); call Domain on the result for an eip712.Domain.
func (e *ERC5267) EIP712Domain(ctx context.Context, opts *bind.CallOptions, req *EIP712DomainRequest) (*EIP712Domain, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc5267: eip712Domain: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, EncodeEIP712Domain())
	if err != nil {
		return nil, fmt.Errorf("erc5267: eip712Domain: %w", MapRevertError(err))
	}

	domain, err := DecodeEIP712Domain(data)
	if err != nil {
		return nil, fmt.Errorf("erc5267: eip712Domain: %w: %w", ErrNotImplementedERC5267, err)
	}
	return domain, nil
}
