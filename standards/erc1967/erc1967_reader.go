package erc1967

import (
	"context"
	"errors"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

var _ IERC1967Reader = (*ERC1967Reader)(nil)

// IERC1967Reader is the read surface of IERC1967.
type IERC1967Reader interface {
	GetImplementation(ctx context.Context, opts *bind.CallOptions, req *GetImplementationRequest) (*types.Address, error)
	GetAdmin(ctx context.Context, opts *bind.CallOptions, req *GetAdminRequest) (*types.Address, error)
	GetBeacon(ctx context.Context, opts *bind.CallOptions, req *GetBeaconRequest) (*types.Address, error)
	BeaconImplementation(ctx context.Context, opts *bind.CallOptions, req *BeaconImplementationRequest) (*types.Address, error)
	ProxiableUUID(ctx context.Context, opts *bind.CallOptions, req *ProxiableUUIDRequest) (*types.Hash, error)
	UpgradeInterfaceVersion(ctx context.Context, opts *bind.CallOptions, req *UpgradeInterfaceVersionRequest) (string, error)
	CallUpgradeToAndCall(ctx context.Context, opts *bind.CallOptions, req *UpgradeToAndCallRequest) error
	CallUpgradeBeacon(ctx context.Context, opts *bind.CallOptions, req *UpgradeBeaconRequest) error
	CallProxyAdminUpgradeAndCall(ctx context.Context, opts *bind.CallOptions, req *ProxyAdminUpgradeAndCallRequest) error
}

// ERC1967Reader implements IERC1967Reader over a Client.
type ERC1967Reader struct {
	c rpc.Client
}

// NewERC1967Reader returns an ERC1967Reader calling contracts via c.
func NewERC1967Reader(c rpc.Client) *ERC1967Reader {
	return &ERC1967Reader{
		c: c,
	}
}

// GetImplementation returns the address in req.Proxy's ImplementationSlot at opts.Block, or nil if the slot is empty, reading only Block from opts.
func (r *ERC1967Reader) GetImplementation(ctx context.Context, opts *bind.CallOptions, req *GetImplementationRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc1967: getImplementation: %w", err)
	}
	addr, err := r.readSlotAddress(ctx, opts, req.Proxy, ImplementationSlot)
	if err != nil {
		return nil, fmt.Errorf("erc1967: getImplementation: %w", err)
	}
	return addr, nil
}

// GetAdmin returns the address in req.Proxy's AdminSlot, or nil if the slot is empty, like GetImplementation.
func (r *ERC1967Reader) GetAdmin(ctx context.Context, opts *bind.CallOptions, req *GetAdminRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc1967: getAdmin: %w", err)
	}
	addr, err := r.readSlotAddress(ctx, opts, req.Proxy, AdminSlot)
	if err != nil {
		return nil, fmt.Errorf("erc1967: getAdmin: %w", err)
	}
	return addr, nil
}

// GetBeacon returns the address in req.Proxy's BeaconSlot, or nil if the slot is empty, like GetImplementation.
func (r *ERC1967Reader) GetBeacon(ctx context.Context, opts *bind.CallOptions, req *GetBeaconRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc1967: getBeacon: %w", err)
	}
	addr, err := r.readSlotAddress(ctx, opts, req.Proxy, BeaconSlot)
	if err != nil {
		return nil, fmt.Errorf("erc1967: getBeacon: %w", err)
	}
	return addr, nil
}

// BeaconImplementation calls implementation() on req.Beacon and returns ErrNotBeacon on a revert or a reply that doesn't decode.
func (r *ERC1967Reader) BeaconImplementation(ctx context.Context, opts *bind.CallOptions, req *BeaconImplementationRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc1967: beaconImplementation: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Beacon, EncodeImplementation())
	if err != nil {
		if rpcErr, ok := errors.AsType[*rpc.ResponseError](err); ok && rpcErr.Reverted() {
			return nil, fmt.Errorf("erc1967: beaconImplementation: %w: %w", ErrNotBeacon, MapRevertError(err))
		}
		return nil, fmt.Errorf("erc1967: beaconImplementation: %w", err)
	}

	addr, err := DecodeImplementation(data)
	if err != nil {
		return nil, fmt.Errorf("erc1967: beaconImplementation: %w: %w", ErrNotBeacon, err)
	}
	return addr, nil
}

// ProxiableUUID calls proxiableUUID() on req.Contract, which a UUPS implementation answers with ImplementationSlot, and a revert (as from a UUPS proxy) or undecodable reply is ErrNotImplementedERC1822.
func (r *ERC1967Reader) ProxiableUUID(ctx context.Context, opts *bind.CallOptions, req *ProxiableUUIDRequest) (*types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc1967: proxiableUUID: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeProxiableUUID())
	if err != nil {
		if rpcErr, ok := errors.AsType[*rpc.ResponseError](err); ok && rpcErr.Reverted() {
			return nil, fmt.Errorf("erc1967: proxiableUUID: %w: %w", ErrNotImplementedERC1822, MapRevertError(err))
		}
		return nil, fmt.Errorf("erc1967: proxiableUUID: %w", err)
	}

	uuid, err := DecodeProxiableUUID(data)
	if err != nil {
		return nil, fmt.Errorf("erc1967: proxiableUUID: %w: %w", ErrNotImplementedERC1822, err)
	}
	return uuid, nil
}

// UpgradeInterfaceVersion calls UPGRADE_INTERFACE_VERSION(), where "5.0.0" means only upgradeToAndCall exists (no upgradeTo).
func (r *ERC1967Reader) UpgradeInterfaceVersion(ctx context.Context, opts *bind.CallOptions, req *UpgradeInterfaceVersionRequest) (string, error) {
	if err := req.Validate(); err != nil {
		return "", fmt.Errorf("erc1967: upgradeInterfaceVersion: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeUpgradeInterfaceVersion())
	if err != nil {
		return "", fmt.Errorf("erc1967: upgradeInterfaceVersion: %w", MapRevertError(err))
	}

	version, err := DecodeUpgradeInterfaceVersion(data)
	if err != nil {
		return "", fmt.Errorf("erc1967: upgradeInterfaceVersion: %w", err)
	}
	return version, nil
}

// CallUpgradeToAndCall runs upgradeToAndCall via eth_call, and opts.From must be the account _authorizeUpgrade allows.
func (r *ERC1967Reader) CallUpgradeToAndCall(ctx context.Context, opts *bind.CallOptions, req *UpgradeToAndCallRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("erc1967: callUpgradeToAndCall: %w", err)
	}

	calldata, err := EncodeUpgradeToAndCall(req.Implementation, req.Data)
	if err != nil {
		return fmt.Errorf("erc1967: callUpgradeToAndCall: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Proxy, calldata); err != nil {
		return fmt.Errorf("erc1967: callUpgradeToAndCall: %w", MapRevertError(err))
	}
	return nil
}

// CallUpgradeBeacon runs upgradeTo via eth_call, and opts.From must be the beacon's owner.
func (r *ERC1967Reader) CallUpgradeBeacon(ctx context.Context, opts *bind.CallOptions, req *UpgradeBeaconRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("erc1967: callUpgradeBeacon: %w", err)
	}

	calldata, err := EncodeBeaconUpgradeTo(req.Implementation)
	if err != nil {
		return fmt.Errorf("erc1967: callUpgradeBeacon: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Beacon, calldata); err != nil {
		return fmt.Errorf("erc1967: callUpgradeBeacon: %w", MapRevertError(err))
	}
	return nil
}

// CallProxyAdminUpgradeAndCall runs upgradeAndCall via eth_call, and opts.From must be the ProxyAdmin's owner.
func (r *ERC1967Reader) CallProxyAdminUpgradeAndCall(ctx context.Context, opts *bind.CallOptions, req *ProxyAdminUpgradeAndCallRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("erc1967: callProxyAdminUpgradeAndCall: %w", err)
	}

	calldata, err := EncodeProxyAdminUpgradeAndCall(req.Proxy, req.Implementation, req.Data)
	if err != nil {
		return fmt.Errorf("erc1967: callProxyAdminUpgradeAndCall: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.ProxyAdmin, calldata); err != nil {
		return fmt.Errorf("erc1967: callProxyAdminUpgradeAndCall: %w", MapRevertError(err))
	}
	return nil
}

func (r *ERC1967Reader) readSlotAddress(ctx context.Context, opts *bind.CallOptions, proxy *types.Address, slot [32]byte) (*types.Address, error) {
	if opts == nil {
		opts = bind.NewCallOptions()
	}
	if opts.StateOverride != nil {
		return nil, fmt.Errorf("%w: eth_getStorageAt takes no state override", bind.ErrInvalidOptions)
	}
	block := opts.Block
	if block == "" {
		block = rpc.BlockTagLatest
	}

	var raw string
	if err := r.c.Call(ctx, rpc.ETHGetStorageAt("slot", proxy.String(), encoding.Hex.EncodePrefixed(slot[:]), block, &raw)); err != nil {
		return nil, err
	}
	word, err := encoding.Hex.Decode(raw)
	if err != nil {
		return nil, fmt.Errorf("storage word: %w", err)
	}
	return DecodeSlotAddress(word)
}
