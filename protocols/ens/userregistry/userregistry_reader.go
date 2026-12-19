package userregistry

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/protocols/ens/permissionedregistry"
	"github.com/ninja-protocol-labs/go-evmkit/protocols/ens/verifiablefactory"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc1967"
)

var _ IUserRegistryReader = (*UserRegistryReader)(nil)

// IUserRegistryReader is the read surface of IUserRegistry.
type IUserRegistryReader interface {
	URIRenderer(ctx context.Context, opts *bind.CallOptions, req *permissionedregistry.ContractRequest) (*types.Address, error)
	UpgradeSet(ctx context.Context, opts *bind.CallOptions, req *permissionedregistry.ContractRequest) (*types.Address, error)
	CanUpgradeFrom(ctx context.Context, opts *bind.CallOptions, req *UpgradeFromRequest) (bool, error)
	ProxiableUUID(ctx context.Context, opts *bind.CallOptions, req *permissionedregistry.ContractRequest) (*types.Hash, error)
	UpgradeInterfaceVersion(ctx context.Context, opts *bind.CallOptions, req *permissionedregistry.ContractRequest) (string, error)
	CallInitialize(ctx context.Context, opts *bind.CallOptions, req *InitializeRequest) error
	CallUpgradeToAndCall(ctx context.Context, opts *bind.CallOptions, req *erc1967.UpgradeToAndCallRequest) error
}

// UserRegistryReader implements IUserRegistryReader over a Client.
type UserRegistryReader struct {
	c rpc.Client
}

// NewUserRegistryReader returns an UserRegistryReader calling contracts via c.
func NewUserRegistryReader(c rpc.Client) *UserRegistryReader {
	return &UserRegistryReader{
		c: c,
	}
}

// URIRenderer returns the default token URI renderer initialize installs.
func (r *UserRegistryReader) URIRenderer(ctx context.Context, opts *bind.CallOptions, req *permissionedregistry.ContractRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("userregistry: uriRenderer: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeURIRenderer())
	if err != nil {
		return nil, fmt.Errorf("userregistry: uriRenderer: %w", MapRevertError(err))
	}

	return DecodeAddress(raw)
}

// UpgradeSet returns the address set an emancipated registry may upgrade into, where zero allows any target.
func (r *UserRegistryReader) UpgradeSet(ctx context.Context, opts *bind.CallOptions, req *permissionedregistry.ContractRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("userregistry: upgradeSet: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeUpgradeSet())
	if err != nil {
		return nil, fmt.Errorf("userregistry: upgradeSet: %w", MapRevertError(err))
	}

	return DecodeAddress(raw)
}

// CanUpgradeFrom reports whether the implementation req.Contract accepts verifiable proxies currently on req.Previous.
func (r *UserRegistryReader) CanUpgradeFrom(ctx context.Context, opts *bind.CallOptions, req *UpgradeFromRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("userregistry: canUpgradeFrom: %w", err)
	}

	calldata, err := verifiablefactory.EncodeCanUpgradeFrom(req.Previous)
	if err != nil {
		return false, fmt.Errorf("userregistry: canUpgradeFrom: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("userregistry: canUpgradeFrom: %w", MapRevertError(err))
	}

	return verifiablefactory.DecodeCanUpgradeFrom(raw)
}

// ProxiableUUID returns the ERC-1822 slot from the implementation, and a proxy reverts it.
func (r *UserRegistryReader) ProxiableUUID(ctx context.Context, opts *bind.CallOptions, req *permissionedregistry.ContractRequest) (*types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("userregistry: proxiableUUID: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, erc1967.EncodeProxiableUUID())
	if err != nil {
		return nil, fmt.Errorf("userregistry: proxiableUUID: %w", MapRevertError(err))
	}

	return erc1967.DecodeProxiableUUID(raw)
}

// UpgradeInterfaceVersion returns UPGRADE_INTERFACE_VERSION.
func (r *UserRegistryReader) UpgradeInterfaceVersion(ctx context.Context, opts *bind.CallOptions, req *permissionedregistry.ContractRequest) (string, error) {
	if err := req.Validate(); err != nil {
		return "", fmt.Errorf("userregistry: upgradeInterfaceVersion: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, erc1967.EncodeUpgradeInterfaceVersion())
	if err != nil {
		return "", fmt.Errorf("userregistry: upgradeInterfaceVersion: %w", MapRevertError(err))
	}

	return erc1967.DecodeUpgradeInterfaceVersion(raw)
}

// CallInitialize simulates Initialize with eth_call.
func (r *UserRegistryReader) CallInitialize(ctx context.Context, opts *bind.CallOptions, req *InitializeRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("userregistry: callInitialize: %w", err)
	}

	calldata, err := EncodeInitialize(req.Grants)
	if err != nil {
		return fmt.Errorf("userregistry: callInitialize: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("userregistry: callInitialize: %w", MapRevertError(err))
	}
	return nil
}

// CallUpgradeToAndCall simulates UpgradeToAndCall with eth_call.
func (r *UserRegistryReader) CallUpgradeToAndCall(ctx context.Context, opts *bind.CallOptions, req *erc1967.UpgradeToAndCallRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("userregistry: callUpgradeToAndCall: %w", err)
	}

	calldata, err := erc1967.EncodeUpgradeToAndCall(req.Implementation, req.Data)
	if err != nil {
		return fmt.Errorf("userregistry: callUpgradeToAndCall: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Proxy, calldata); err != nil {
		return fmt.Errorf("userregistry: callUpgradeToAndCall: %w", MapRevertError(err))
	}
	return nil
}
