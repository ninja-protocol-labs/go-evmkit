package defaultreverseregistraradapter

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IDefaultReverseRegistrarAdapterWriter = (*DefaultReverseRegistrarAdapterWriter)(nil)

// IDefaultReverseRegistrarAdapterWriter is the write surface of IDefaultReverseRegistrarAdapter.
type IDefaultReverseRegistrarAdapterWriter interface {
	SetName(ctx context.Context, opts *bind.TransactOptions, req *SetNameRequest) (core.Transaction, error)
	SetNameWithHCA(ctx context.Context, opts *bind.TransactOptions, req *SetNameRequest) (core.Transaction, error)
}

// DefaultReverseRegistrarAdapterWriter implements IDefaultReverseRegistrarAdapterWriter over a Client.
type DefaultReverseRegistrarAdapterWriter struct {
	c rpc.Client
}

// NewDefaultReverseRegistrarAdapterWriter returns a DefaultReverseRegistrarAdapterWriter calling contracts via c.
func NewDefaultReverseRegistrarAdapterWriter(c rpc.Client) *DefaultReverseRegistrarAdapterWriter {
	return &DefaultReverseRegistrarAdapterWriter{
		c: c,
	}
}

// SetName sets req.Account's default.reverse name, and the sender must be the account, its Ownable owner or an approved contract namer.
func (w *DefaultReverseRegistrarAdapterWriter) SetName(ctx context.Context, opts *bind.TransactOptions, req *SetNameRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("defaultreverseregistraradapter: setName: %w", err)
	}

	calldata, err := EncodeSetName(req.Account, req.Name)
	if err != nil {
		return nil, fmt.Errorf("defaultreverseregistraradapter: setName: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("defaultreverseregistraradapter: setName: %w", MapRevertError(err))
	}

	return signed, nil
}

// SetNameWithHCA sets req.Account's default.reverse name, and the sender must be an HCA the factory certified for req.Account.
func (w *DefaultReverseRegistrarAdapterWriter) SetNameWithHCA(ctx context.Context, opts *bind.TransactOptions, req *SetNameRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("defaultreverseregistraradapter: setNameWithHCA: %w", err)
	}

	calldata, err := EncodeSetNameWithHCA(req.Account, req.Name)
	if err != nil {
		return nil, fmt.Errorf("defaultreverseregistraradapter: setNameWithHCA: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("defaultreverseregistraradapter: setNameWithHCA: %w", MapRevertError(err))
	}

	return signed, nil
}
