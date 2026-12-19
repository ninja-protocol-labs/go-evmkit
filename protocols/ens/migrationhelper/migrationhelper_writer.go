package migrationhelper

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IMigrationHelperWriter = (*MigrationHelperWriter)(nil)

// IMigrationHelperWriter is the write surface of IMigrationHelper.
type IMigrationHelperWriter interface {
	Migrate(ctx context.Context, opts *bind.TransactOptions, req *MigrateRequest) (core.Transaction, error)
}

// MigrationHelperWriter implements IMigrationHelperWriter over a Client.
type MigrationHelperWriter struct {
	c rpc.Client
}

// NewMigrationHelperWriter returns a MigrationHelperWriter calling contracts via c.
func NewMigrationHelperWriter(c rpc.Client) *MigrationHelperWriter {
	return &MigrationHelperWriter{
		c: c,
	}
}

// Migrate moves every listed name to its controller or parent registry, and locked children follow their parent, which must already be in v2 or earlier in the same call.
func (w *MigrationHelperWriter) Migrate(ctx context.Context, opts *bind.TransactOptions, req *MigrateRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("migrationhelper: migrate: %w", err)
	}

	calldata, err := EncodeMigrate(req.Unwrapped, req.UnlockedGroups, req.LockedGroups, req.LockedChildren)
	if err != nil {
		return nil, fmt.Errorf("migrationhelper: migrate: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("migrationhelper: migrate: %w", MapRevertError(err))
	}

	return signed, nil
}
