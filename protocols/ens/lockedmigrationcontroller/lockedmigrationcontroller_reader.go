package lockedmigrationcontroller

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/protocols/ens/unlockedmigrationcontroller"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ ILockedMigrationControllerReader = (*LockedMigrationControllerReader)(nil)

// ILockedMigrationControllerReader is the read surface of ILockedMigrationController.
type ILockedMigrationControllerReader interface {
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
}

// LockedMigrationControllerReader implements ILockedMigrationControllerReader over a Client.
type LockedMigrationControllerReader struct {
	c rpc.Client
}

// NewLockedMigrationControllerReader returns a LockedMigrationControllerReader calling contracts via c.
func NewLockedMigrationControllerReader(c rpc.Client) *LockedMigrationControllerReader {
	return &LockedMigrationControllerReader{
		c: c,
	}
}

// NameWrapper returns the v1 NameWrapper whose ERC-1155 transfers the controller accepts.
func (r *LockedMigrationControllerReader) NameWrapper(ctx context.Context, opts *bind.CallOptions, req *unlockedmigrationcontroller.ContractRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("lockedmigrationcontroller: nameWrapper: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeNameWrapper())
	if err != nil {
		return nil, fmt.Errorf("lockedmigrationcontroller: nameWrapper: %w", MapRevertError(err))
	}

	return DecodeAddress(raw)
}

// Graveyard returns the address migrated v1 tokens are parked at.
func (r *LockedMigrationControllerReader) Graveyard(ctx context.Context, opts *bind.CallOptions, req *unlockedmigrationcontroller.ContractRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("lockedmigrationcontroller: graveyard: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeGraveyard())
	if err != nil {
		return nil, fmt.Errorf("lockedmigrationcontroller: graveyard: %w", MapRevertError(err))
	}

	return DecodeAddress(raw)
}

// ETHRegistry returns the v2 .eth PermissionedRegistry migrated names are registered in.
func (r *LockedMigrationControllerReader) ETHRegistry(ctx context.Context, opts *bind.CallOptions, req *unlockedmigrationcontroller.ContractRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("lockedmigrationcontroller: ethRegistry: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeETHRegistry())
	if err != nil {
		return nil, fmt.Errorf("lockedmigrationcontroller: ethRegistry: %w", MapRevertError(err))
	}

	return DecodeAddress(raw)
}

// VerifiableFactory returns the factory that deploys each migrated name's WrapperRegistry proxy, salted by its namehash.
func (r *LockedMigrationControllerReader) VerifiableFactory(ctx context.Context, opts *bind.CallOptions, req *unlockedmigrationcontroller.ContractRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("lockedmigrationcontroller: verifiableFactory: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeVerifiableFactory())
	if err != nil {
		return nil, fmt.Errorf("lockedmigrationcontroller: verifiableFactory: %w", MapRevertError(err))
	}

	return DecodeAddress(raw)
}

// WrapperRegistryImpl returns the WrapperRegistry implementation behind each deployed subregistry.
func (r *LockedMigrationControllerReader) WrapperRegistryImpl(ctx context.Context, opts *bind.CallOptions, req *unlockedmigrationcontroller.ContractRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("lockedmigrationcontroller: wrapperRegistryImpl: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeWrapperRegistryImpl())
	if err != nil {
		return nil, fmt.Errorf("lockedmigrationcontroller: wrapperRegistryImpl: %w", MapRevertError(err))
	}

	return DecodeAddress(raw)
}

// PublicResolverSet returns the set of v1 PublicResolvers swapped for PublicResolver when CANNOT_SET_RESOLVER is burned.
func (r *LockedMigrationControllerReader) PublicResolverSet(ctx context.Context, opts *bind.CallOptions, req *unlockedmigrationcontroller.ContractRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("lockedmigrationcontroller: publicResolverSet: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, EncodePublicResolverSet())
	if err != nil {
		return nil, fmt.Errorf("lockedmigrationcontroller: publicResolverSet: %w", MapRevertError(err))
	}

	return DecodeAddress(raw)
}

// PublicResolver returns the v2 PublicResolver that replaces a v1 one from PublicResolverSet.
func (r *LockedMigrationControllerReader) PublicResolver(ctx context.Context, opts *bind.CallOptions, req *unlockedmigrationcontroller.ContractRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("lockedmigrationcontroller: publicResolver: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, EncodePublicResolver())
	if err != nil {
		return nil, fmt.Errorf("lockedmigrationcontroller: publicResolver: %w", MapRevertError(err))
	}

	return DecodeAddress(raw)
}

// ContractNamer returns the namer isContractNamer delegates to.
func (r *LockedMigrationControllerReader) ContractNamer(ctx context.Context, opts *bind.CallOptions, req *unlockedmigrationcontroller.ContractRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("lockedmigrationcontroller: contractNamer: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeContractNamer())
	if err != nil {
		return nil, fmt.Errorf("lockedmigrationcontroller: contractNamer: %w", MapRevertError(err))
	}

	return DecodeAddress(raw)
}

// IsContractNamer reports whether req.Namer may name the controller itself, as decided by its ContractNamer.
func (r *LockedMigrationControllerReader) IsContractNamer(ctx context.Context, opts *bind.CallOptions, req *unlockedmigrationcontroller.NamerRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("lockedmigrationcontroller: isContractNamer: %w", err)
	}

	calldata, err := EncodeIsContractNamer(req.Namer)
	if err != nil {
		return false, fmt.Errorf("lockedmigrationcontroller: isContractNamer: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("lockedmigrationcontroller: isContractNamer: %w", MapRevertError(err))
	}

	return DecodeIsContractNamer(raw)
}

// WrappedNode returns the parent namehash migrated tokens must sit under: namehash("eth").
func (r *LockedMigrationControllerReader) WrappedNode(ctx context.Context, opts *bind.CallOptions, req *unlockedmigrationcontroller.ContractRequest) (*types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("lockedmigrationcontroller: wrappedNode: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeWrappedNode())
	if err != nil {
		return nil, fmt.Errorf("lockedmigrationcontroller: wrappedNode: %w", MapRevertError(err))
	}

	return DecodeWrappedNode(raw)
}

// WrappedName returns the DNS-encoded parent name, read from the NameWrapper.
func (r *LockedMigrationControllerReader) WrappedName(ctx context.Context, opts *bind.CallOptions, req *unlockedmigrationcontroller.ContractRequest) ([]byte, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("lockedmigrationcontroller: wrappedName: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeWrappedName())
	if err != nil {
		return nil, fmt.Errorf("lockedmigrationcontroller: wrappedName: %w", MapRevertError(err))
	}

	return DecodeWrappedName(raw)
}

// CallMigrate simulates Migrate with eth_call from opts.From, which should be the token owner or an approved operator.
func (r *LockedMigrationControllerReader) CallMigrate(ctx context.Context, opts *bind.CallOptions, req *unlockedmigrationcontroller.MigrateRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("lockedmigrationcontroller: callMigrate: %w", err)
	}

	calldata, err := unlockedmigrationcontroller.EncodeMigrateWrapped(req.From, req.Controller, req.Data)
	if err != nil {
		return fmt.Errorf("lockedmigrationcontroller: callMigrate: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Token, calldata); err != nil {
		return fmt.Errorf("lockedmigrationcontroller: callMigrate: %w", MapRevertError(err))
	}
	return nil
}

// CallMigrateBatch simulates MigrateBatch with eth_call from opts.From, which should be the token owner or an approved operator.
func (r *LockedMigrationControllerReader) CallMigrateBatch(ctx context.Context, opts *bind.CallOptions, req *unlockedmigrationcontroller.MigrateBatchRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("lockedmigrationcontroller: callMigrateBatch: %w", err)
	}

	calldata, err := unlockedmigrationcontroller.EncodeMigrateWrappedBatch(req.From, req.Controller, req.Data)
	if err != nil {
		return fmt.Errorf("lockedmigrationcontroller: callMigrateBatch: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Token, calldata); err != nil {
		return fmt.Errorf("lockedmigrationcontroller: callMigrateBatch: %w", MapRevertError(err))
	}
	return nil
}
