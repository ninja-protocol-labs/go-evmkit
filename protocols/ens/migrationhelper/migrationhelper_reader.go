package migrationhelper

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/protocols/ens/unlockedmigrationcontroller"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IMigrationHelperReader = (*MigrationHelperReader)(nil)

// IMigrationHelperReader is the read surface of IMigrationHelper.
type IMigrationHelperReader interface {
	RootRegistry(ctx context.Context, opts *bind.CallOptions, req *unlockedmigrationcontroller.ContractRequest) (*types.Address, error)
	UnlockedController(ctx context.Context, opts *bind.CallOptions, req *unlockedmigrationcontroller.ContractRequest) (*types.Address, error)
	LockedController(ctx context.Context, opts *bind.CallOptions, req *unlockedmigrationcontroller.ContractRequest) (*types.Address, error)
	NameWrapper(ctx context.Context, opts *bind.CallOptions, req *unlockedmigrationcontroller.ContractRequest) (*types.Address, error)
	ContractNamer(ctx context.Context, opts *bind.CallOptions, req *unlockedmigrationcontroller.ContractRequest) (*types.Address, error)
	IsContractNamer(ctx context.Context, opts *bind.CallOptions, req *unlockedmigrationcontroller.NamerRequest) (bool, error)
	CallMigrate(ctx context.Context, opts *bind.CallOptions, req *MigrateRequest) error
}

// MigrationHelperReader implements IMigrationHelperReader over a Client.
type MigrationHelperReader struct {
	c rpc.Client
}

// NewMigrationHelperReader returns a MigrationHelperReader calling contracts via c.
func NewMigrationHelperReader(c rpc.Client) *MigrationHelperReader {
	return &MigrationHelperReader{
		c: c,
	}
}

// RootRegistry returns the v2 root registry the helper searches for a locked parent's registry.
func (r *MigrationHelperReader) RootRegistry(ctx context.Context, opts *bind.CallOptions, req *unlockedmigrationcontroller.ContractRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("migrationhelper: rootRegistry: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeRootRegistry())
	if err != nil {
		return nil, fmt.Errorf("migrationhelper: rootRegistry: %w", MapRevertError(err))
	}

	return DecodeAddress(raw)
}

// UnlockedController returns the UnlockedMigrationController unwrapped and unlocked names go to.
func (r *MigrationHelperReader) UnlockedController(ctx context.Context, opts *bind.CallOptions, req *unlockedmigrationcontroller.ContractRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("migrationhelper: unlockedController: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeUnlockedController())
	if err != nil {
		return nil, fmt.Errorf("migrationhelper: unlockedController: %w", MapRevertError(err))
	}

	return DecodeAddress(raw)
}

// LockedController returns the LockedMigrationController locked 2LDs go to.
func (r *MigrationHelperReader) LockedController(ctx context.Context, opts *bind.CallOptions, req *unlockedmigrationcontroller.ContractRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("migrationhelper: lockedController: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeLockedController())
	if err != nil {
		return nil, fmt.Errorf("migrationhelper: lockedController: %w", MapRevertError(err))
	}

	return DecodeAddress(raw)
}

// NameWrapper returns the v1 NameWrapper the helper moves wrapped names from.
func (r *MigrationHelperReader) NameWrapper(ctx context.Context, opts *bind.CallOptions, req *unlockedmigrationcontroller.ContractRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("migrationhelper: nameWrapper: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeNameWrapper())
	if err != nil {
		return nil, fmt.Errorf("migrationhelper: nameWrapper: %w", MapRevertError(err))
	}

	return DecodeAddress(raw)
}

// ContractNamer returns the namer isContractNamer delegates to.
func (r *MigrationHelperReader) ContractNamer(ctx context.Context, opts *bind.CallOptions, req *unlockedmigrationcontroller.ContractRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("migrationhelper: contractNamer: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeContractNamer())
	if err != nil {
		return nil, fmt.Errorf("migrationhelper: contractNamer: %w", MapRevertError(err))
	}

	return DecodeAddress(raw)
}

// IsContractNamer reports whether req.Namer may name the helper itself, as decided by its ContractNamer.
func (r *MigrationHelperReader) IsContractNamer(ctx context.Context, opts *bind.CallOptions, req *unlockedmigrationcontroller.NamerRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("migrationhelper: isContractNamer: %w", err)
	}

	calldata, err := EncodeIsContractNamer(req.Namer)
	if err != nil {
		return false, fmt.Errorf("migrationhelper: isContractNamer: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("migrationhelper: isContractNamer: %w", MapRevertError(err))
	}

	return DecodeIsContractNamer(raw)
}

// CallMigrate simulates Migrate with eth_call from opts.From, which should be the owner or an operator it approved.
func (r *MigrationHelperReader) CallMigrate(ctx context.Context, opts *bind.CallOptions, req *MigrateRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("migrationhelper: callMigrate: %w", err)
	}

	calldata, err := EncodeMigrate(req.Unwrapped, req.UnlockedGroups, req.LockedGroups, req.LockedChildren)
	if err != nil {
		return fmt.Errorf("migrationhelper: callMigrate: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("migrationhelper: callMigrate: %w", MapRevertError(err))
	}
	return nil
}
