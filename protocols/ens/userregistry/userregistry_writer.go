package userregistry

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc1967"
)

var _ IUserRegistryWriter = (*UserRegistryWriter)(nil)

// IUserRegistryWriter is the write surface of IUserRegistry.
type IUserRegistryWriter interface {
	Initialize(ctx context.Context, opts *bind.TransactOptions, req *InitializeRequest) (core.Transaction, error)
	UpgradeToAndCall(ctx context.Context, opts *bind.TransactOptions, req *erc1967.UpgradeToAndCallRequest) (core.Transaction, error)
}

// UserRegistryWriter implements IUserRegistryWriter over a Client.
type UserRegistryWriter struct {
	c rpc.Client
}

// NewUserRegistryWriter returns an UserRegistryWriter calling contracts via c.
func NewUserRegistryWriter(c rpc.Client) *UserRegistryWriter {
	return &UserRegistryWriter{
		c: c,
	}
}

// Initialize grants the root roles of a proxy deployed without initializer data, but anyone can call it first, so deploy with EncodeInitialize instead.
func (w *UserRegistryWriter) Initialize(ctx context.Context, opts *bind.TransactOptions, req *InitializeRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("userregistry: initialize: %w", err)
	}

	calldata, err := EncodeInitialize(req.Grants)
	if err != nil {
		return nil, fmt.Errorf("userregistry: initialize: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("userregistry: initialize: %w", MapRevertError(err))
	}

	return signed, nil
}

// UpgradeToAndCall moves the req.Proxy registry to req.Implementation, where the sender needs root ROLE_UPGRADE and an emancipated registry only accepts UPGRADE_SET members.
func (w *UserRegistryWriter) UpgradeToAndCall(ctx context.Context, opts *bind.TransactOptions, req *erc1967.UpgradeToAndCallRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("userregistry: upgradeToAndCall: %w", err)
	}

	calldata, err := erc1967.EncodeUpgradeToAndCall(req.Implementation, req.Data)
	if err != nil {
		return nil, fmt.Errorf("userregistry: upgradeToAndCall: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Proxy, calldata)
	if err != nil {
		return signed, fmt.Errorf("userregistry: upgradeToAndCall: %w", MapRevertError(err))
	}

	return signed, nil
}
