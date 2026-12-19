package lockedmigrationcontroller

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/protocols/ens/unlockedmigrationcontroller"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ ILockedMigrationControllerWriter = (*LockedMigrationControllerWriter)(nil)

// ILockedMigrationControllerWriter is the write surface of ILockedMigrationController.
type ILockedMigrationControllerWriter interface {
	Migrate(ctx context.Context, opts *bind.TransactOptions, req *unlockedmigrationcontroller.MigrateRequest) (core.Transaction, error)
	MigrateBatch(ctx context.Context, opts *bind.TransactOptions, req *unlockedmigrationcontroller.MigrateBatchRequest) (core.Transaction, error)
}

// LockedMigrationControllerWriter implements ILockedMigrationControllerWriter over a Client.
type LockedMigrationControllerWriter struct {
	c rpc.Client
}

// NewLockedMigrationControllerWriter returns a LockedMigrationControllerWriter calling contracts via c.
func NewLockedMigrationControllerWriter(c rpc.Client) *LockedMigrationControllerWriter {
	return &LockedMigrationControllerWriter{
		c: c,
	}
}

// Migrate sends the locked name's NameWrapper token to req.Controller, ignoring Data.Subregistry, and also Data.Resolver once CANNOT_SET_RESOLVER is burned.
func (w *LockedMigrationControllerWriter) Migrate(ctx context.Context, opts *bind.TransactOptions, req *unlockedmigrationcontroller.MigrateRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("lockedmigrationcontroller: migrate: %w", err)
	}

	calldata, err := unlockedmigrationcontroller.EncodeMigrateWrapped(req.From, req.Controller, req.Data)
	if err != nil {
		return nil, fmt.Errorf("lockedmigrationcontroller: migrate: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Token, calldata)
	if err != nil {
		return signed, fmt.Errorf("lockedmigrationcontroller: migrate: %w", MapRevertError(err))
	}

	return signed, nil
}

// MigrateBatch sends every locked name's NameWrapper token to req.Controller in one safeBatchTransferFrom.
func (w *LockedMigrationControllerWriter) MigrateBatch(ctx context.Context, opts *bind.TransactOptions, req *unlockedmigrationcontroller.MigrateBatchRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("lockedmigrationcontroller: migrateBatch: %w", err)
	}

	calldata, err := unlockedmigrationcontroller.EncodeMigrateWrappedBatch(req.From, req.Controller, req.Data)
	if err != nil {
		return nil, fmt.Errorf("lockedmigrationcontroller: migrateBatch: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Token, calldata)
	if err != nil {
		return signed, fmt.Errorf("lockedmigrationcontroller: migrateBatch: %w", MapRevertError(err))
	}

	return signed, nil
}
