package erc5267

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IERC5267Reader = (*ERC5267Reader)(nil)

// IERC5267Reader is the read surface of IERC5267.
type IERC5267Reader interface {
	EIP712Domain(ctx context.Context, opts *bind.CallOptions, req *EIP712DomainRequest) (*EIP712Domain, error)
}

// ERC5267Reader implements IERC5267Reader over a Client.
type ERC5267Reader struct {
	c rpc.Client
}

// NewERC5267Reader returns an ERC5267Reader calling contracts via c.
func NewERC5267Reader(c rpc.Client) *ERC5267Reader {
	return &ERC5267Reader{
		c: c,
	}
}

// EIP712Domain returns req.Contract's eip712Domain(), and calling Domain on the result gives an eip712.Domain.
func (r *ERC5267Reader) EIP712Domain(ctx context.Context, opts *bind.CallOptions, req *EIP712DomainRequest) (*EIP712Domain, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc5267: eip712Domain: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeEIP712Domain())
	if err != nil {
		return nil, fmt.Errorf("erc5267: eip712Domain: %w", MapRevertError(err))
	}

	domain, err := DecodeEIP712Domain(data)
	if err != nil {
		return nil, fmt.Errorf("erc5267: eip712Domain: %w: %w", ErrNotImplementedERC5267, err)
	}
	return domain, nil
}
