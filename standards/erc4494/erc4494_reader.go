package erc4494

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IERC4494Reader = (*ERC4494Reader)(nil)

// IERC4494Reader is the read surface of IERC4494.
type IERC4494Reader interface {
	Nonces(ctx context.Context, opts *bind.CallOptions, req *NoncesRequest) (*big.Int, error)
	DomainSeparator(ctx context.Context, opts *bind.CallOptions, req *DomainSeparatorRequest) (*types.Hash, error)
}

// ERC4494Reader implements IERC4494Reader over a Client.
type ERC4494Reader struct {
	c rpc.Client
}

// NewERC4494Reader returns an ERC4494Reader calling contracts via c.
func NewERC4494Reader(c rpc.Client) *ERC4494Reader {
	return &ERC4494Reader{
		c: c,
	}
}

// Nonces returns req.TokenID's permit nonce, which moves on every transfer of the token, not on permit.
func (r *ERC4494Reader) Nonces(ctx context.Context, opts *bind.CallOptions, req *NoncesRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc4494: nonces: %w", err)
	}

	calldata, err := EncodeNonces(req.TokenID)
	if err != nil {
		return nil, fmt.Errorf("erc4494: nonces: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc4494: nonces: %w", MapRevertError(err))
	}

	nonce, err := DecodeNonces(data)
	if err != nil {
		return nil, fmt.Errorf("erc4494: nonces: %w", err)
	}

	return nonce, nil
}

// DomainSeparator returns req.Contract's EIP-712 domain separator.
func (r *ERC4494Reader) DomainSeparator(ctx context.Context, opts *bind.CallOptions, req *DomainSeparatorRequest) (*types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc4494: domainSeparator: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeDomainSeparator())
	if err != nil {
		return nil, fmt.Errorf("erc4494: domainSeparator: %w", MapRevertError(err))
	}

	separator, err := DecodeDomainSeparator(data)
	if err != nil {
		return nil, fmt.Errorf("erc4494: domainSeparator: %w", err)
	}

	return separator, nil
}
