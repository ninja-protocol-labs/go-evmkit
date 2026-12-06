// Package migrationhelper is a client for ENS v2's MigrationHelper, which migrates unwrapped, unlocked, locked and locked-child v1 names in one call using the owners' approvals.
package migrationhelper

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/protocols/ens/unlockedmigrationcontroller"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
)

// IMigrationHelper mirrors MigrationHelper: its views, the DelegatedContractNamer surface and migrate.
type IMigrationHelper interface {
	erc165.IERC165

	RootRegistry(ctx context.Context, opts *bind.CallOptions, req *unlockedmigrationcontroller.ContractRequest) (*types.Address, error)
	UnlockedController(ctx context.Context, opts *bind.CallOptions, req *unlockedmigrationcontroller.ContractRequest) (*types.Address, error)
	LockedController(ctx context.Context, opts *bind.CallOptions, req *unlockedmigrationcontroller.ContractRequest) (*types.Address, error)
	NameWrapper(ctx context.Context, opts *bind.CallOptions, req *unlockedmigrationcontroller.ContractRequest) (*types.Address, error)
	ContractNamer(ctx context.Context, opts *bind.CallOptions, req *unlockedmigrationcontroller.ContractRequest) (*types.Address, error)
	IsContractNamer(ctx context.Context, opts *bind.CallOptions, req *unlockedmigrationcontroller.NamerRequest) (bool, error)
	CallMigrate(ctx context.Context, opts *bind.CallOptions, req *MigrateRequest) error

	Migrate(ctx context.Context, opts *bind.TransactOptions, req *MigrateRequest) (core.Transaction, *types.Hash, error)
}

var _ IMigrationHelper = (*MigrationHelper)(nil)

// MigrationHelper calls any MigrationHelper over a Client; it holds no contract address.
type MigrationHelper struct {
	*erc165.ERC165

	c rpc.Client
}

// New returns a MigrationHelper calling deployments via cli.
func New(cli rpc.Client) *MigrationHelper {
	return &MigrationHelper{
		ERC165: erc165.New(cli),
		c:      cli,
	}
}

// RootRegistry returns the v2 root registry the helper searches for a locked parent's registry.
func (h *MigrationHelper) RootRegistry(ctx context.Context, opts *bind.CallOptions, req *unlockedmigrationcontroller.ContractRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("migrationhelper: rootRegistry: %w", err)
	}

	raw, err := bind.Call(ctx, h.c, opts, req.Contract, EncodeRootRegistry())
	if err != nil {
		return nil, fmt.Errorf("migrationhelper: rootRegistry: %w", MapRevertError(err))
	}

	return DecodeAddress(raw)
}

// UnlockedController returns the UnlockedMigrationController unwrapped and unlocked names go to.
func (h *MigrationHelper) UnlockedController(ctx context.Context, opts *bind.CallOptions, req *unlockedmigrationcontroller.ContractRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("migrationhelper: unlockedController: %w", err)
	}

	raw, err := bind.Call(ctx, h.c, opts, req.Contract, EncodeUnlockedController())
	if err != nil {
		return nil, fmt.Errorf("migrationhelper: unlockedController: %w", MapRevertError(err))
	}

	return DecodeAddress(raw)
}

// LockedController returns the LockedMigrationController locked 2LDs go to.
func (h *MigrationHelper) LockedController(ctx context.Context, opts *bind.CallOptions, req *unlockedmigrationcontroller.ContractRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("migrationhelper: lockedController: %w", err)
	}

	raw, err := bind.Call(ctx, h.c, opts, req.Contract, EncodeLockedController())
	if err != nil {
		return nil, fmt.Errorf("migrationhelper: lockedController: %w", MapRevertError(err))
	}

	return DecodeAddress(raw)
}

// NameWrapper returns the v1 NameWrapper the helper moves wrapped names from.
func (h *MigrationHelper) NameWrapper(ctx context.Context, opts *bind.CallOptions, req *unlockedmigrationcontroller.ContractRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("migrationhelper: nameWrapper: %w", err)
	}

	raw, err := bind.Call(ctx, h.c, opts, req.Contract, EncodeNameWrapper())
	if err != nil {
		return nil, fmt.Errorf("migrationhelper: nameWrapper: %w", MapRevertError(err))
	}

	return DecodeAddress(raw)
}

// ContractNamer returns the namer isContractNamer delegates to.
func (h *MigrationHelper) ContractNamer(ctx context.Context, opts *bind.CallOptions, req *unlockedmigrationcontroller.ContractRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("migrationhelper: contractNamer: %w", err)
	}

	raw, err := bind.Call(ctx, h.c, opts, req.Contract, EncodeContractNamer())
	if err != nil {
		return nil, fmt.Errorf("migrationhelper: contractNamer: %w", MapRevertError(err))
	}

	return DecodeAddress(raw)
}

// IsContractNamer reports whether req.Namer may name the helper itself, as decided by its ContractNamer.
func (h *MigrationHelper) IsContractNamer(ctx context.Context, opts *bind.CallOptions, req *unlockedmigrationcontroller.NamerRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("migrationhelper: isContractNamer: %w", err)
	}

	calldata, err := EncodeIsContractNamer(req.Namer)
	if err != nil {
		return false, fmt.Errorf("migrationhelper: isContractNamer: %w", err)
	}

	raw, err := bind.Call(ctx, h.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("migrationhelper: isContractNamer: %w", MapRevertError(err))
	}

	return DecodeIsContractNamer(raw)
}

// CallMigrate simulates Migrate with eth_call; set opts.From to the owner or an operator it approved.
func (h *MigrationHelper) CallMigrate(ctx context.Context, opts *bind.CallOptions, req *MigrateRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("migrationhelper: callMigrate: %w", err)
	}

	calldata, err := EncodeMigrate(req.Unwrapped, req.UnlockedGroups, req.LockedGroups, req.LockedChildren)
	if err != nil {
		return fmt.Errorf("migrationhelper: callMigrate: %w", err)
	}

	if _, err := bind.Call(ctx, h.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("migrationhelper: callMigrate: %w", MapRevertError(err))
	}
	return nil
}

// Migrate moves every listed name to its controller or parent registry; locked children follow their parent, which must already be in v2 or earlier in the same call.
func (h *MigrationHelper) Migrate(ctx context.Context, opts *bind.TransactOptions, req *MigrateRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("migrationhelper: migrate: %w", err)
	}

	calldata, err := EncodeMigrate(req.Unwrapped, req.UnlockedGroups, req.LockedGroups, req.LockedChildren)
	if err != nil {
		return nil, nil, fmt.Errorf("migrationhelper: migrate: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, h.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("migrationhelper: migrate: %w", MapRevertError(err))
	}

	return signed, hash, nil
}
