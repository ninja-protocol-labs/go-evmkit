// Package userregistry is a client for ENS v2's UserRegistry, the upgradeable PermissionedRegistry users deploy through a VerifiableFactory for their own subnames.
package userregistry

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/protocols/ens/permissionedregistry"
	"github.com/ninja-protocol-labs/go-evmkit/protocols/ens/verifiablefactory"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc1967"
)

// IUserRegistry mirrors UserRegistry: PermissionedRegistry plus IEACGrantInitializable, IProxyAuthorization and UUPSUpgradeable.
type IUserRegistry interface {
	permissionedregistry.IPermissionedRegistry

	URIRenderer(ctx context.Context, opts *bind.CallOptions, req *permissionedregistry.ContractRequest) (*types.Address, error)
	UpgradeSet(ctx context.Context, opts *bind.CallOptions, req *permissionedregistry.ContractRequest) (*types.Address, error)
	CanUpgradeFrom(ctx context.Context, opts *bind.CallOptions, req *UpgradeFromRequest) (bool, error)
	ProxiableUUID(ctx context.Context, opts *bind.CallOptions, req *permissionedregistry.ContractRequest) (*types.Hash, error)
	UpgradeInterfaceVersion(ctx context.Context, opts *bind.CallOptions, req *permissionedregistry.ContractRequest) (string, error)
	CallInitialize(ctx context.Context, opts *bind.CallOptions, req *InitializeRequest) error
	CallUpgradeToAndCall(ctx context.Context, opts *bind.CallOptions, req *erc1967.UpgradeToAndCallRequest) error

	Initialize(ctx context.Context, opts *bind.TransactOptions, req *InitializeRequest) (core.Transaction, *types.Hash, error)
	UpgradeToAndCall(ctx context.Context, opts *bind.TransactOptions, req *erc1967.UpgradeToAndCallRequest) (core.Transaction, *types.Hash, error)
}

var _ IUserRegistry = (*UserRegistry)(nil)

// UserRegistry calls any UserRegistry over a Client; it holds no contract address.
type UserRegistry struct {
	*permissionedregistry.PermissionedRegistry

	c rpc.Client
}

// New returns a UserRegistry calling deployments via cli.
func New(cli rpc.Client) *UserRegistry {
	return &UserRegistry{
		PermissionedRegistry: permissionedregistry.New(cli),
		c:                    cli,
	}
}

// URIRenderer returns the default token URI renderer initialize installs.
func (u *UserRegistry) URIRenderer(ctx context.Context, opts *bind.CallOptions, req *permissionedregistry.ContractRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("userregistry: uriRenderer: %w", err)
	}

	raw, err := bind.Call(ctx, u.c, opts, req.Contract, EncodeURIRenderer())
	if err != nil {
		return nil, fmt.Errorf("userregistry: uriRenderer: %w", MapRevertError(err))
	}

	return DecodeAddress(raw)
}

// UpgradeSet returns the address set an emancipated registry may upgrade into; zero allows any target.
func (u *UserRegistry) UpgradeSet(ctx context.Context, opts *bind.CallOptions, req *permissionedregistry.ContractRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("userregistry: upgradeSet: %w", err)
	}

	raw, err := bind.Call(ctx, u.c, opts, req.Contract, EncodeUpgradeSet())
	if err != nil {
		return nil, fmt.Errorf("userregistry: upgradeSet: %w", MapRevertError(err))
	}

	return DecodeAddress(raw)
}

// CanUpgradeFrom reports whether the implementation req.Contract accepts verifiable proxies currently on req.Previous.
func (u *UserRegistry) CanUpgradeFrom(ctx context.Context, opts *bind.CallOptions, req *UpgradeFromRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("userregistry: canUpgradeFrom: %w", err)
	}

	calldata, err := verifiablefactory.EncodeCanUpgradeFrom(req.Previous)
	if err != nil {
		return false, fmt.Errorf("userregistry: canUpgradeFrom: %w", err)
	}

	raw, err := bind.Call(ctx, u.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("userregistry: canUpgradeFrom: %w", MapRevertError(err))
	}

	return verifiablefactory.DecodeCanUpgradeFrom(raw)
}

// ProxiableUUID returns the ERC-1822 slot from the implementation; a proxy reverts it.
func (u *UserRegistry) ProxiableUUID(ctx context.Context, opts *bind.CallOptions, req *permissionedregistry.ContractRequest) (*types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("userregistry: proxiableUUID: %w", err)
	}

	raw, err := bind.Call(ctx, u.c, opts, req.Contract, erc1967.EncodeProxiableUUID())
	if err != nil {
		return nil, fmt.Errorf("userregistry: proxiableUUID: %w", MapRevertError(err))
	}

	return erc1967.DecodeProxiableUUID(raw)
}

// UpgradeInterfaceVersion returns UPGRADE_INTERFACE_VERSION.
func (u *UserRegistry) UpgradeInterfaceVersion(ctx context.Context, opts *bind.CallOptions, req *permissionedregistry.ContractRequest) (string, error) {
	if err := req.Validate(); err != nil {
		return "", fmt.Errorf("userregistry: upgradeInterfaceVersion: %w", err)
	}

	raw, err := bind.Call(ctx, u.c, opts, req.Contract, erc1967.EncodeUpgradeInterfaceVersion())
	if err != nil {
		return "", fmt.Errorf("userregistry: upgradeInterfaceVersion: %w", MapRevertError(err))
	}

	return erc1967.DecodeUpgradeInterfaceVersion(raw)
}

// CallInitialize simulates Initialize with eth_call.
func (u *UserRegistry) CallInitialize(ctx context.Context, opts *bind.CallOptions, req *InitializeRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("userregistry: callInitialize: %w", err)
	}

	calldata, err := EncodeInitialize(req.Grants)
	if err != nil {
		return fmt.Errorf("userregistry: callInitialize: %w", err)
	}

	if _, err := bind.Call(ctx, u.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("userregistry: callInitialize: %w", MapRevertError(err))
	}
	return nil
}

// CallUpgradeToAndCall simulates UpgradeToAndCall with eth_call.
func (u *UserRegistry) CallUpgradeToAndCall(ctx context.Context, opts *bind.CallOptions, req *erc1967.UpgradeToAndCallRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("userregistry: callUpgradeToAndCall: %w", err)
	}

	calldata, err := erc1967.EncodeUpgradeToAndCall(req.Implementation, req.Data)
	if err != nil {
		return fmt.Errorf("userregistry: callUpgradeToAndCall: %w", err)
	}

	if _, err := bind.Call(ctx, u.c, opts, req.Proxy, calldata); err != nil {
		return fmt.Errorf("userregistry: callUpgradeToAndCall: %w", MapRevertError(err))
	}
	return nil
}

// Initialize grants the root roles of a proxy deployed without initializer data; anyone can call it first, so deploy with EncodeInitialize instead.
func (u *UserRegistry) Initialize(ctx context.Context, opts *bind.TransactOptions, req *InitializeRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("userregistry: initialize: %w", err)
	}

	calldata, err := EncodeInitialize(req.Grants)
	if err != nil {
		return nil, nil, fmt.Errorf("userregistry: initialize: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, u.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("userregistry: initialize: %w", MapRevertError(err))
	}

	return signed, hash, nil
}

// UpgradeToAndCall moves the req.Proxy registry to req.Implementation; the sender needs root ROLE_UPGRADE, and an emancipated registry only accepts UPGRADE_SET members.
func (u *UserRegistry) UpgradeToAndCall(ctx context.Context, opts *bind.TransactOptions, req *erc1967.UpgradeToAndCallRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("userregistry: upgradeToAndCall: %w", err)
	}

	calldata, err := erc1967.EncodeUpgradeToAndCall(req.Implementation, req.Data)
	if err != nil {
		return nil, nil, fmt.Errorf("userregistry: upgradeToAndCall: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, u.c, opts, req.Proxy, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("userregistry: upgradeToAndCall: %w", MapRevertError(err))
	}

	return signed, hash, nil
}
