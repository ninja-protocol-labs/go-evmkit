package eip137

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IRegistryWriter = (*RegistryWriter)(nil)

// IRegistryWriter is the EIP-137 registry write surface: setOwner, setSubnodeOwner, setResolver and setTTL.
type IRegistryWriter interface {
	SetOwner(ctx context.Context, opts *bind.TransactOptions, req *SetOwnerRequest) (core.Transaction, error)
	SetSubnodeOwner(ctx context.Context, opts *bind.TransactOptions, req *SetSubnodeOwnerRequest) (core.Transaction, error)
	SetResolver(ctx context.Context, opts *bind.TransactOptions, req *SetResolverRequest) (core.Transaction, error)
	SetTTL(ctx context.Context, opts *bind.TransactOptions, req *SetTTLRequest) (core.Transaction, error)
}

// RegistryWriter signs and sends EIP-137 registry writes over a Client.
type RegistryWriter struct {
	c rpc.Client
}

// NewRegistryWriter returns a RegistryWriter sending transactions via c.
func NewRegistryWriter(c rpc.Client) *RegistryWriter {
	return &RegistryWriter{
		c: c,
	}
}

// SetOwner sends setOwner(node, owner), callable only by the node owner and emitting Transfer.
func (w *RegistryWriter) SetOwner(ctx context.Context, opts *bind.TransactOptions, req *SetOwnerRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("eip137: setOwner: %w", err)
	}

	calldata, err := EncodeSetOwner(req.Node, req.Owner)
	if err != nil {
		return nil, fmt.Errorf("eip137: setOwner: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("eip137: setOwner: %w", err)
	}

	return signed, nil
}

// SetSubnodeOwner sends setSubnodeOwner(node, label, owner), callable only by the node owner and emitting NewOwner.
func (w *RegistryWriter) SetSubnodeOwner(ctx context.Context, opts *bind.TransactOptions, req *SetSubnodeOwnerRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("eip137: setSubnodeOwner: %w", err)
	}

	calldata, err := EncodeSetSubnodeOwner(req.Node, req.Label, req.Owner)
	if err != nil {
		return nil, fmt.Errorf("eip137: setSubnodeOwner: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("eip137: setSubnodeOwner: %w", err)
	}

	return signed, nil
}

// SetResolver sends setResolver(node, resolver), callable only by the node owner and emitting NewResolver.
func (w *RegistryWriter) SetResolver(ctx context.Context, opts *bind.TransactOptions, req *SetResolverRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("eip137: setResolver: %w", err)
	}

	calldata, err := EncodeSetResolver(req.Node, req.Resolver)
	if err != nil {
		return nil, fmt.Errorf("eip137: setResolver: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("eip137: setResolver: %w", err)
	}

	return signed, nil
}

// SetTTL sends setTTL(node, ttl), callable only by the node owner and emitting NewTTL.
func (w *RegistryWriter) SetTTL(ctx context.Context, opts *bind.TransactOptions, req *SetTTLRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("eip137: setTTL: %w", err)
	}

	calldata, err := EncodeSetTTL(req.Node, req.TTL)
	if err != nil {
		return nil, fmt.Errorf("eip137: setTTL: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("eip137: setTTL: %w", err)
	}

	return signed, nil
}
