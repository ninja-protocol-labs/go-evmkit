package unlockedmigrationcontroller

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IUnlockedMigrationControllerWriter = (*UnlockedMigrationControllerWriter)(nil)

// IUnlockedMigrationControllerWriter is the write surface of IUnlockedMigrationController.
type IUnlockedMigrationControllerWriter interface {
	MigrateUnwrapped(ctx context.Context, opts *bind.TransactOptions, req *MigrateRequest) (core.Transaction, error)
	MigrateWrapped(ctx context.Context, opts *bind.TransactOptions, req *MigrateRequest) (core.Transaction, error)
	MigrateWrappedBatch(ctx context.Context, opts *bind.TransactOptions, req *MigrateBatchRequest) (core.Transaction, error)
}

// UnlockedMigrationControllerWriter implements IUnlockedMigrationControllerWriter over a Client.
type UnlockedMigrationControllerWriter struct {
	c rpc.Client
}

// NewUnlockedMigrationControllerWriter returns an UnlockedMigrationControllerWriter calling contracts via c.
func NewUnlockedMigrationControllerWriter(c rpc.Client) *UnlockedMigrationControllerWriter {
	return &UnlockedMigrationControllerWriter{
		c: c,
	}
}

// MigrateUnwrapped sends the unwrapped v1 token of req.Data.Label from the BaseRegistrar req.Token to the controller, registering it in v2 per req.Data.
func (w *UnlockedMigrationControllerWriter) MigrateUnwrapped(ctx context.Context, opts *bind.TransactOptions, req *MigrateRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("unlockedmigrationcontroller: migrateUnwrapped: %w", err)
	}

	calldata, err := EncodeMigrateUnwrapped(req.From, req.Controller, req.Data)
	if err != nil {
		return nil, fmt.Errorf("unlockedmigrationcontroller: migrateUnwrapped: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Token, calldata)
	if err != nil {
		return signed, fmt.Errorf("unlockedmigrationcontroller: migrateUnwrapped: %w", MapRevertError(err))
	}

	return signed, nil
}

// MigrateWrapped sends the wrapped, unlocked v1 token of req.Data.Label from the NameWrapper req.Token to the controller, registering it in v2 per req.Data.
func (w *UnlockedMigrationControllerWriter) MigrateWrapped(ctx context.Context, opts *bind.TransactOptions, req *MigrateRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("unlockedmigrationcontroller: migrateWrapped: %w", err)
	}

	calldata, err := EncodeMigrateWrapped(req.From, req.Controller, req.Data)
	if err != nil {
		return nil, fmt.Errorf("unlockedmigrationcontroller: migrateWrapped: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Token, calldata)
	if err != nil {
		return signed, fmt.Errorf("unlockedmigrationcontroller: migrateWrapped: %w", MapRevertError(err))
	}

	return signed, nil
}

// MigrateWrappedBatch migrates several wrapped, unlocked names in one NameWrapper batch transfer.
func (w *UnlockedMigrationControllerWriter) MigrateWrappedBatch(ctx context.Context, opts *bind.TransactOptions, req *MigrateBatchRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("unlockedmigrationcontroller: migrateWrappedBatch: %w", err)
	}

	calldata, err := EncodeMigrateWrappedBatch(req.From, req.Controller, req.Data)
	if err != nil {
		return nil, fmt.Errorf("unlockedmigrationcontroller: migrateWrappedBatch: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Token, calldata)
	if err != nil {
		return signed, fmt.Errorf("unlockedmigrationcontroller: migrateWrappedBatch: %w", MapRevertError(err))
	}

	return signed, nil
}
