package erc2612

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IERC2612Reader = (*ERC2612Reader)(nil)

// IERC2612Reader is the read surface of IERC2612.
type IERC2612Reader interface {
	Nonces(ctx context.Context, opts *bind.CallOptions, req *NoncesRequest) (*big.Int, error)
	DomainSeparator(ctx context.Context, opts *bind.CallOptions, req *DomainSeparatorRequest) (*types.Hash, error)
}

// ERC2612Reader implements IERC2612Reader over a Client.
type ERC2612Reader struct {
	c rpc.Client
}

// NewERC2612Reader returns an ERC2612Reader calling contracts via c.
func NewERC2612Reader(c rpc.Client) *ERC2612Reader {
	return &ERC2612Reader{
		c: c,
	}
}

// Nonces returns req.Owner's current permit nonce on req.Contract.
func (r *ERC2612Reader) Nonces(ctx context.Context, opts *bind.CallOptions, req *NoncesRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc2612: nonces: %w", err)
	}

	calldata, err := EncodeNonces(req.Owner)
	if err != nil {
		return nil, fmt.Errorf("erc2612: nonces: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc2612: nonces: %w", MapRevertError(err))
	}

	out, err := DecodeNonces(data)
	if err != nil {
		return nil, fmt.Errorf("erc2612: nonces: %w", err)
	}

	return out, nil
}

// DomainSeparator returns req.Contract's EIP-712 domain separator.
func (r *ERC2612Reader) DomainSeparator(ctx context.Context, opts *bind.CallOptions, req *DomainSeparatorRequest) (*types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc2612: domainSeparator: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeDomainSeparator())
	if err != nil {
		return nil, fmt.Errorf("erc2612: domainSeparator: %w", MapRevertError(err))
	}

	b, err := DecodeDomainSeparator(data)
	if err != nil {
		return nil, fmt.Errorf("erc2612: domainSeparator: %w", err)
	}

	return types.NewHashFromBytes(b), nil
}
