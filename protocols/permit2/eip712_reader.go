package permit2

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IEIP712Reader = (*EIP712Reader)(nil)

// IEIP712Reader is the read surface of IEIP712.
type IEIP712Reader interface {
	DomainSeparator(ctx context.Context, opts *bind.CallOptions, req *DomainSeparatorRequest) (*types.Hash, error)
}

// EIP712Reader implements IEIP712Reader over a Client.
type EIP712Reader struct {
	c rpc.Client
}

// NewEIP712Reader returns an EIP712Reader calling contracts via c.
func NewEIP712Reader(c rpc.Client) *EIP712Reader {
	return &EIP712Reader{
		c: c,
	}
}

// DomainSeparator returns req.Contract's EIP-712 domain separator.
func (r *EIP712Reader) DomainSeparator(ctx context.Context, opts *bind.CallOptions, req *DomainSeparatorRequest) (*types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("permit2: domainSeparator: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeDomainSeparator())
	if err != nil {
		return nil, fmt.Errorf("permit2: domainSeparator: %w", MapRevertError(err))
	}

	out, err := DecodeDomainSeparator(data)
	if err != nil {
		return nil, fmt.Errorf("permit2: domainSeparator: %w", err)
	}

	return out, nil
}
