package eip181

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IReverseRegistrarWriter = (*ReverseRegistrarWriter)(nil)

// IReverseRegistrarWriter is the write surface of IReverseRegistrar.
type IReverseRegistrarWriter interface {
	Claim(ctx context.Context, opts *bind.TransactOptions, req *ClaimRequest) (core.Transaction, error)
	ClaimWithResolver(ctx context.Context, opts *bind.TransactOptions, req *ClaimWithResolverRequest) (core.Transaction, error)
	SetName(ctx context.Context, opts *bind.TransactOptions, req *SetNameRequest) (core.Transaction, error)
}

// ReverseRegistrarWriter implements IReverseRegistrarWriter over a Client.
type ReverseRegistrarWriter struct {
	c rpc.Client
}

// NewReverseRegistrarWriter returns a ReverseRegistrarWriter calling contracts via c.
func NewReverseRegistrarWriter(c rpc.Client) *ReverseRegistrarWriter {
	return &ReverseRegistrarWriter{
		c: c,
	}
}

// Claim sends claim(owner), giving the caller's reverse record to owner, and the registry emits NewOwner when the owner changes.
func (w *ReverseRegistrarWriter) Claim(ctx context.Context, opts *bind.TransactOptions, req *ClaimRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("eip181: claim: %w", err)
	}

	calldata, err := EncodeClaim(req.Owner)
	if err != nil {
		return nil, fmt.Errorf("eip181: claim: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("eip181: claim: %w", err)
	}

	return signed, nil
}

// ClaimWithResolver sends claimWithResolver(owner, resolver), setting the caller's reverse resolver first unless it is zero.
func (w *ReverseRegistrarWriter) ClaimWithResolver(ctx context.Context, opts *bind.TransactOptions, req *ClaimWithResolverRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("eip181: claimWithResolver: %w", err)
	}

	calldata, err := EncodeClaimWithResolver(req.Owner, req.Resolver)
	if err != nil {
		return nil, fmt.Errorf("eip181: claimWithResolver: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("eip181: claimWithResolver: %w", err)
	}

	return signed, nil
}

// SetName sends setName(name), pointing the caller's reverse record at the default resolver and storing name there.
func (w *ReverseRegistrarWriter) SetName(ctx context.Context, opts *bind.TransactOptions, req *SetNameRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("eip181: setName: %w", err)
	}

	calldata, err := EncodeSetName(req.Name)
	if err != nil {
		return nil, fmt.Errorf("eip181: setName: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("eip181: setName: %w", err)
	}

	return signed, nil
}
