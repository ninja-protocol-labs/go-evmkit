package morpho

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IPublicAllocatorWriter = (*PublicAllocatorWriter)(nil)

// IPublicAllocatorWriter sends the public reallocation calls; the allocator-only settings are left out.
type IPublicAllocatorWriter interface {
	Reallocate(ctx context.Context, opts *bind.TransactOptions, req *PublicAllocationRequest) (core.Transaction, error)
}

// PublicAllocatorWriter signs and sends BluePublicAllocator transactions over a Client.
type PublicAllocatorWriter struct {
	c rpc.Client
}

func NewPublicAllocatorWriter(c rpc.Client) *PublicAllocatorWriter {
	return &PublicAllocatorWriter{
		c: c,
	}
}

// Reallocate sends reallocate, or allocateFromIdle when req.Allocation.FromIdle; the signer pays the penalty in the loan token, so it must have approved the allocator.
func (w *PublicAllocatorWriter) Reallocate(ctx context.Context, opts *bind.TransactOptions, req *PublicAllocationRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: reallocate: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("morpho: reallocate: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodePublicAllocatorReallocate(req.Allocation)
	if err != nil {
		return nil, fmt.Errorf("morpho: reallocate: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("morpho: reallocate: %w", mapVaultV2RevertError(err))
	}

	return signed, nil
}
