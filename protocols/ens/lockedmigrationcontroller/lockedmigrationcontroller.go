// Package lockedmigrationcontroller is a client for ENS v2's LockedMigrationController, which moves locked (CANNOT_UNWRAP) v1 .eth names into the v2 registry when their NameWrapper token is sent to it.
package lockedmigrationcontroller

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

// ILockedMigrationController mirrors LockedMigrationController's views plus the NameWrapper transfers that drive its receiver hooks; requests and LibMigration.Data are shared with unlockedmigrationcontroller.
type ILockedMigrationController interface {
	erc165.IERC165

	NameWrapper(ctx context.Context, opts *bind.CallOptions, req *unlockedmigrationcontroller.ContractRequest) (*types.Address, error)
	Graveyard(ctx context.Context, opts *bind.CallOptions, req *unlockedmigrationcontroller.ContractRequest) (*types.Address, error)
	ETHRegistry(ctx context.Context, opts *bind.CallOptions, req *unlockedmigrationcontroller.ContractRequest) (*types.Address, error)
	VerifiableFactory(ctx context.Context, opts *bind.CallOptions, req *unlockedmigrationcontroller.ContractRequest) (*types.Address, error)
	WrapperRegistryImpl(ctx context.Context, opts *bind.CallOptions, req *unlockedmigrationcontroller.ContractRequest) (*types.Address, error)
	PublicResolverSet(ctx context.Context, opts *bind.CallOptions, req *unlockedmigrationcontroller.ContractRequest) (*types.Address, error)
	PublicResolver(ctx context.Context, opts *bind.CallOptions, req *unlockedmigrationcontroller.ContractRequest) (*types.Address, error)
	ContractNamer(ctx context.Context, opts *bind.CallOptions, req *unlockedmigrationcontroller.ContractRequest) (*types.Address, error)
	IsContractNamer(ctx context.Context, opts *bind.CallOptions, req *unlockedmigrationcontroller.NamerRequest) (bool, error)
	WrappedNode(ctx context.Context, opts *bind.CallOptions, req *unlockedmigrationcontroller.ContractRequest) (*types.Hash, error)
	WrappedName(ctx context.Context, opts *bind.CallOptions, req *unlockedmigrationcontroller.ContractRequest) ([]byte, error)
	CallMigrate(ctx context.Context, opts *bind.CallOptions, req *unlockedmigrationcontroller.MigrateRequest) error
	CallMigrateBatch(ctx context.Context, opts *bind.CallOptions, req *unlockedmigrationcontroller.MigrateBatchRequest) error

	Migrate(ctx context.Context, opts *bind.TransactOptions, req *unlockedmigrationcontroller.MigrateRequest) (core.Transaction, *types.Hash, error)
	MigrateBatch(ctx context.Context, opts *bind.TransactOptions, req *unlockedmigrationcontroller.MigrateBatchRequest) (core.Transaction, *types.Hash, error)
}

var _ ILockedMigrationController = (*LockedMigrationController)(nil)

// LockedMigrationController calls any LockedMigrationController over a Client; it holds no contract address.
type LockedMigrationController struct {
	*erc165.ERC165

	c rpc.Client
}

// New returns a LockedMigrationController calling deployments via cli.
func New(cli rpc.Client) *LockedMigrationController {
	return &LockedMigrationController{
		ERC165: erc165.New(cli),
		c:      cli,
	}
}

// NameWrapper returns the v1 NameWrapper whose ERC-1155 transfers the controller accepts.
func (m *LockedMigrationController) NameWrapper(ctx context.Context, opts *bind.CallOptions, req *unlockedmigrationcontroller.ContractRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("lockedmigrationcontroller: nameWrapper: %w", err)
	}

	raw, err := bind.Call(ctx, m.c, opts, req.Contract, EncodeNameWrapper())
	if err != nil {
		return nil, fmt.Errorf("lockedmigrationcontroller: nameWrapper: %w", MapRevertError(err))
	}

	return DecodeAddress(raw)
}

// Graveyard returns the address migrated v1 tokens are parked at.
func (m *LockedMigrationController) Graveyard(ctx context.Context, opts *bind.CallOptions, req *unlockedmigrationcontroller.ContractRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("lockedmigrationcontroller: graveyard: %w", err)
	}

	raw, err := bind.Call(ctx, m.c, opts, req.Contract, EncodeGraveyard())
	if err != nil {
		return nil, fmt.Errorf("lockedmigrationcontroller: graveyard: %w", MapRevertError(err))
	}

	return DecodeAddress(raw)
}

// ETHRegistry returns the v2 .eth PermissionedRegistry migrated names are registered in.
func (m *LockedMigrationController) ETHRegistry(ctx context.Context, opts *bind.CallOptions, req *unlockedmigrationcontroller.ContractRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("lockedmigrationcontroller: ethRegistry: %w", err)
	}

	raw, err := bind.Call(ctx, m.c, opts, req.Contract, EncodeETHRegistry())
	if err != nil {
		return nil, fmt.Errorf("lockedmigrationcontroller: ethRegistry: %w", MapRevertError(err))
	}

	return DecodeAddress(raw)
}

// VerifiableFactory returns the factory that deploys each migrated name's WrapperRegistry proxy, salted by its namehash.
func (m *LockedMigrationController) VerifiableFactory(ctx context.Context, opts *bind.CallOptions, req *unlockedmigrationcontroller.ContractRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("lockedmigrationcontroller: verifiableFactory: %w", err)
	}

	raw, err := bind.Call(ctx, m.c, opts, req.Contract, EncodeVerifiableFactory())
	if err != nil {
		return nil, fmt.Errorf("lockedmigrationcontroller: verifiableFactory: %w", MapRevertError(err))
	}

	return DecodeAddress(raw)
}

// WrapperRegistryImpl returns the WrapperRegistry implementation behind each deployed subregistry.
func (m *LockedMigrationController) WrapperRegistryImpl(ctx context.Context, opts *bind.CallOptions, req *unlockedmigrationcontroller.ContractRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("lockedmigrationcontroller: wrapperRegistryImpl: %w", err)
	}

	raw, err := bind.Call(ctx, m.c, opts, req.Contract, EncodeWrapperRegistryImpl())
	if err != nil {
		return nil, fmt.Errorf("lockedmigrationcontroller: wrapperRegistryImpl: %w", MapRevertError(err))
	}

	return DecodeAddress(raw)
}

// PublicResolverSet returns the set of v1 PublicResolvers swapped for PublicResolver when CANNOT_SET_RESOLVER is burned.
func (m *LockedMigrationController) PublicResolverSet(ctx context.Context, opts *bind.CallOptions, req *unlockedmigrationcontroller.ContractRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("lockedmigrationcontroller: publicResolverSet: %w", err)
	}

	raw, err := bind.Call(ctx, m.c, opts, req.Contract, EncodePublicResolverSet())
	if err != nil {
		return nil, fmt.Errorf("lockedmigrationcontroller: publicResolverSet: %w", MapRevertError(err))
	}

	return DecodeAddress(raw)
}

// PublicResolver returns the v2 PublicResolver that replaces a v1 one from PublicResolverSet.
func (m *LockedMigrationController) PublicResolver(ctx context.Context, opts *bind.CallOptions, req *unlockedmigrationcontroller.ContractRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("lockedmigrationcontroller: publicResolver: %w", err)
	}

	raw, err := bind.Call(ctx, m.c, opts, req.Contract, EncodePublicResolver())
	if err != nil {
		return nil, fmt.Errorf("lockedmigrationcontroller: publicResolver: %w", MapRevertError(err))
	}

	return DecodeAddress(raw)
}

// ContractNamer returns the namer isContractNamer delegates to.
func (m *LockedMigrationController) ContractNamer(ctx context.Context, opts *bind.CallOptions, req *unlockedmigrationcontroller.ContractRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("lockedmigrationcontroller: contractNamer: %w", err)
	}

	raw, err := bind.Call(ctx, m.c, opts, req.Contract, EncodeContractNamer())
	if err != nil {
		return nil, fmt.Errorf("lockedmigrationcontroller: contractNamer: %w", MapRevertError(err))
	}

	return DecodeAddress(raw)
}

// IsContractNamer reports whether req.Namer may name the controller itself, as decided by its ContractNamer.
func (m *LockedMigrationController) IsContractNamer(ctx context.Context, opts *bind.CallOptions, req *unlockedmigrationcontroller.NamerRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("lockedmigrationcontroller: isContractNamer: %w", err)
	}

	calldata, err := EncodeIsContractNamer(req.Namer)
	if err != nil {
		return false, fmt.Errorf("lockedmigrationcontroller: isContractNamer: %w", err)
	}

	raw, err := bind.Call(ctx, m.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("lockedmigrationcontroller: isContractNamer: %w", MapRevertError(err))
	}

	return DecodeIsContractNamer(raw)
}

// WrappedNode returns the parent namehash migrated tokens must sit under: namehash("eth").
func (m *LockedMigrationController) WrappedNode(ctx context.Context, opts *bind.CallOptions, req *unlockedmigrationcontroller.ContractRequest) (*types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("lockedmigrationcontroller: wrappedNode: %w", err)
	}

	raw, err := bind.Call(ctx, m.c, opts, req.Contract, EncodeWrappedNode())
	if err != nil {
		return nil, fmt.Errorf("lockedmigrationcontroller: wrappedNode: %w", MapRevertError(err))
	}

	return DecodeWrappedNode(raw)
}

// WrappedName returns the DNS-encoded parent name, read from the NameWrapper.
func (m *LockedMigrationController) WrappedName(ctx context.Context, opts *bind.CallOptions, req *unlockedmigrationcontroller.ContractRequest) ([]byte, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("lockedmigrationcontroller: wrappedName: %w", err)
	}

	raw, err := bind.Call(ctx, m.c, opts, req.Contract, EncodeWrappedName())
	if err != nil {
		return nil, fmt.Errorf("lockedmigrationcontroller: wrappedName: %w", MapRevertError(err))
	}

	return DecodeWrappedName(raw)
}

// CallMigrate simulates Migrate with eth_call; set opts.From to the token owner or an approved operator.
func (m *LockedMigrationController) CallMigrate(ctx context.Context, opts *bind.CallOptions, req *unlockedmigrationcontroller.MigrateRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("lockedmigrationcontroller: callMigrate: %w", err)
	}

	calldata, err := unlockedmigrationcontroller.EncodeMigrateWrapped(req.From, req.Controller, req.Data)
	if err != nil {
		return fmt.Errorf("lockedmigrationcontroller: callMigrate: %w", err)
	}

	if _, err := bind.Call(ctx, m.c, opts, req.Token, calldata); err != nil {
		return fmt.Errorf("lockedmigrationcontroller: callMigrate: %w", MapRevertError(err))
	}
	return nil
}

// CallMigrateBatch simulates MigrateBatch with eth_call; set opts.From to the token owner or an approved operator.
func (m *LockedMigrationController) CallMigrateBatch(ctx context.Context, opts *bind.CallOptions, req *unlockedmigrationcontroller.MigrateBatchRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("lockedmigrationcontroller: callMigrateBatch: %w", err)
	}

	calldata, err := unlockedmigrationcontroller.EncodeMigrateWrappedBatch(req.From, req.Controller, req.Data)
	if err != nil {
		return fmt.Errorf("lockedmigrationcontroller: callMigrateBatch: %w", err)
	}

	if _, err := bind.Call(ctx, m.c, opts, req.Token, calldata); err != nil {
		return fmt.Errorf("lockedmigrationcontroller: callMigrateBatch: %w", MapRevertError(err))
	}
	return nil
}

// Migrate sends the locked name's NameWrapper token to req.Controller; Data.Subregistry is ignored and Data.Resolver too once CANNOT_SET_RESOLVER is burned.
func (m *LockedMigrationController) Migrate(ctx context.Context, opts *bind.TransactOptions, req *unlockedmigrationcontroller.MigrateRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("lockedmigrationcontroller: migrate: %w", err)
	}

	calldata, err := unlockedmigrationcontroller.EncodeMigrateWrapped(req.From, req.Controller, req.Data)
	if err != nil {
		return nil, nil, fmt.Errorf("lockedmigrationcontroller: migrate: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, m.c, opts, req.Token, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("lockedmigrationcontroller: migrate: %w", MapRevertError(err))
	}

	return signed, hash, nil
}

// MigrateBatch sends every locked name's NameWrapper token to req.Controller in one safeBatchTransferFrom.
func (m *LockedMigrationController) MigrateBatch(ctx context.Context, opts *bind.TransactOptions, req *unlockedmigrationcontroller.MigrateBatchRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("lockedmigrationcontroller: migrateBatch: %w", err)
	}

	calldata, err := unlockedmigrationcontroller.EncodeMigrateWrappedBatch(req.From, req.Controller, req.Data)
	if err != nil {
		return nil, nil, fmt.Errorf("lockedmigrationcontroller: migrateBatch: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, m.c, opts, req.Token, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("lockedmigrationcontroller: migrateBatch: %w", MapRevertError(err))
	}

	return signed, hash, nil
}
