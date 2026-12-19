package reverseregistraradapter

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IReverseRegistrarAdapterWriter = (*ReverseRegistrarAdapterWriter)(nil)

// IReverseRegistrarAdapterWriter is the write surface of IReverseRegistrarAdapter.
type IReverseRegistrarAdapterWriter interface {
	Claim(ctx context.Context, opts *bind.TransactOptions, req *ClaimRequest) (core.Transaction, error)
	ClaimWithHCA(ctx context.Context, opts *bind.TransactOptions, req *ClaimRequest) (core.Transaction, error)
}

// ReverseRegistrarAdapterWriter implements IReverseRegistrarAdapterWriter over a Client.
type ReverseRegistrarAdapterWriter struct {
	c rpc.Client
}

// NewReverseRegistrarAdapterWriter returns a ReverseRegistrarAdapterWriter calling contracts via c.
func NewReverseRegistrarAdapterWriter(c rpc.Client) *ReverseRegistrarAdapterWriter {
	return &ReverseRegistrarAdapterWriter{
		c: c,
	}
}

// Claim gives req.Account's reverse record to the sender with req.Resolver, and the sender must be the account, its Ownable owner or an approved contract namer.
func (w *ReverseRegistrarAdapterWriter) Claim(ctx context.Context, opts *bind.TransactOptions, req *ClaimRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("reverseregistraradapter: claim: %w", err)
	}

	calldata, err := EncodeClaim(req.Account, req.Resolver)
	if err != nil {
		return nil, fmt.Errorf("reverseregistraradapter: claim: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("reverseregistraradapter: claim: %w", MapRevertError(err))
	}

	return signed, nil
}

// ClaimWithHCA gives req.Account's reverse record to it with req.Resolver, and the sender must be an HCA the factory certified for req.Account.
func (w *ReverseRegistrarAdapterWriter) ClaimWithHCA(ctx context.Context, opts *bind.TransactOptions, req *ClaimRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("reverseregistraradapter: claimWithHCA: %w", err)
	}

	calldata, err := EncodeClaimWithHCA(req.Account, req.Resolver)
	if err != nil {
		return nil, fmt.Errorf("reverseregistraradapter: claimWithHCA: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("reverseregistraradapter: claimWithHCA: %w", MapRevertError(err))
	}

	return signed, nil
}
