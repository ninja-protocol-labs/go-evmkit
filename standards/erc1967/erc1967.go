// Package erc1967 reads ERC-1967 proxy slots, beacons and ERC-1822 proxiableUUID, and upgrades UUPS proxies, beacons and transparent proxies, mirroring OpenZeppelin v5.4.0 in solidity/.
package erc1967

import (
	"context"
	"errors"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

// IERC1967 is implemented by *ERC1967.
type IERC1967 interface {
	GetImplementation(ctx context.Context, opts *bind.CallOptions, req *GetImplementationRequest) (*types.Address, error)
	GetAdmin(ctx context.Context, opts *bind.CallOptions, req *GetAdminRequest) (*types.Address, error)
	GetBeacon(ctx context.Context, opts *bind.CallOptions, req *GetBeaconRequest) (*types.Address, error)
	BeaconImplementation(ctx context.Context, opts *bind.CallOptions, req *BeaconImplementationRequest) (*types.Address, error)
	ProxiableUUID(ctx context.Context, opts *bind.CallOptions, req *ProxiableUUIDRequest) (*types.Hash, error)
	UpgradeInterfaceVersion(ctx context.Context, opts *bind.CallOptions, req *UpgradeInterfaceVersionRequest) (string, error)

	UpgradeToAndCall(ctx context.Context, opts *bind.TransactOptions, req *UpgradeToAndCallRequest) (core.Transaction, *types.Hash, error)
	CallUpgradeToAndCall(ctx context.Context, opts *bind.CallOptions, req *UpgradeToAndCallRequest) error
	UpgradeBeacon(ctx context.Context, opts *bind.TransactOptions, req *UpgradeBeaconRequest) (core.Transaction, *types.Hash, error)
	CallUpgradeBeacon(ctx context.Context, opts *bind.CallOptions, req *UpgradeBeaconRequest) error
	ProxyAdminUpgradeAndCall(ctx context.Context, opts *bind.TransactOptions, req *ProxyAdminUpgradeAndCallRequest) (core.Transaction, *types.Hash, error)
	CallProxyAdminUpgradeAndCall(ctx context.Context, opts *bind.CallOptions, req *ProxyAdminUpgradeAndCallRequest) error
}

var _ IERC1967 = (*ERC1967)(nil)

// ERC1967 reads proxies over a Client; it holds no address.
type ERC1967 struct {
	c rpc.Client
}

// New returns an ERC1967 reading via cli.
func New(cli rpc.Client) *ERC1967 {
	return &ERC1967{
		c: cli,
	}
}

// GetImplementation returns the address in req.Proxy's ImplementationSlot at opts.Block, or nil if the slot is empty; only Block is read from opts.
func (e *ERC1967) GetImplementation(ctx context.Context, opts *bind.CallOptions, req *GetImplementationRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc1967: getImplementation: %w", err)
	}
	addr, err := e.readSlotAddress(ctx, opts, req.Proxy, ImplementationSlot)
	if err != nil {
		return nil, fmt.Errorf("erc1967: getImplementation: %w", err)
	}
	return addr, nil
}

// GetAdmin returns the address in req.Proxy's AdminSlot, or nil if the slot is empty; see GetImplementation.
func (e *ERC1967) GetAdmin(ctx context.Context, opts *bind.CallOptions, req *GetAdminRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc1967: getAdmin: %w", err)
	}
	addr, err := e.readSlotAddress(ctx, opts, req.Proxy, AdminSlot)
	if err != nil {
		return nil, fmt.Errorf("erc1967: getAdmin: %w", err)
	}
	return addr, nil
}

// GetBeacon returns the address in req.Proxy's BeaconSlot, or nil if the slot is empty; see GetImplementation.
func (e *ERC1967) GetBeacon(ctx context.Context, opts *bind.CallOptions, req *GetBeaconRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc1967: getBeacon: %w", err)
	}
	addr, err := e.readSlotAddress(ctx, opts, req.Proxy, BeaconSlot)
	if err != nil {
		return nil, fmt.Errorf("erc1967: getBeacon: %w", err)
	}
	return addr, nil
}

// BeaconImplementation calls implementation() on req.Beacon; a revert or a reply that doesn't decode is ErrNotBeacon.
func (e *ERC1967) BeaconImplementation(ctx context.Context, opts *bind.CallOptions, req *BeaconImplementationRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc1967: beaconImplementation: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Beacon, EncodeImplementation())
	if err != nil {
		if _, ok := errors.AsType[*rpc.ResponseError](err); ok {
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

// ProxiableUUID calls proxiableUUID() on req.Contract; a UUPS implementation returns ImplementationSlot. A revert (a UUPS proxy reverts it) or an undecodable reply is ErrNotImplementedERC1822.
func (e *ERC1967) ProxiableUUID(ctx context.Context, opts *bind.CallOptions, req *ProxiableUUIDRequest) (*types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc1967: proxiableUUID: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, EncodeProxiableUUID())
	if err != nil {
		if _, ok := errors.AsType[*rpc.ResponseError](err); ok {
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

// UpgradeInterfaceVersion calls UPGRADE_INTERFACE_VERSION(); "5.0.0" means only upgradeToAndCall exists (no upgradeTo).
func (e *ERC1967) UpgradeInterfaceVersion(ctx context.Context, opts *bind.CallOptions, req *UpgradeInterfaceVersionRequest) (string, error) {
	if err := req.Validate(); err != nil {
		return "", fmt.Errorf("erc1967: upgradeInterfaceVersion: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, EncodeUpgradeInterfaceVersion())
	if err != nil {
		return "", fmt.Errorf("erc1967: upgradeInterfaceVersion: %w", MapRevertError(err))
	}

	version, err := DecodeUpgradeInterfaceVersion(data)
	if err != nil {
		return "", fmt.Errorf("erc1967: upgradeInterfaceVersion: %w", err)
	}
	return version, nil
}

// UpgradeToAndCall sends upgradeToAndCall(implementation, data) to req.Proxy, a UUPS proxy; opts.Value is forwarded (needed only when data is payable).
func (e *ERC1967) UpgradeToAndCall(ctx context.Context, opts *bind.TransactOptions, req *UpgradeToAndCallRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("erc1967: upgradeToAndCall: %w", err)
	}

	calldata, err := EncodeUpgradeToAndCall(req.Implementation, req.Data)
	if err != nil {
		return nil, nil, fmt.Errorf("erc1967: upgradeToAndCall: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, e.c, opts, req.Proxy, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("erc1967: upgradeToAndCall: %w", MapRevertError(err))
	}
	return signed, hash, nil
}

// CallUpgradeToAndCall runs upgradeToAndCall via eth_call; set opts.From to the account _authorizeUpgrade allows.
func (e *ERC1967) CallUpgradeToAndCall(ctx context.Context, opts *bind.CallOptions, req *UpgradeToAndCallRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("erc1967: callUpgradeToAndCall: %w", err)
	}

	calldata, err := EncodeUpgradeToAndCall(req.Implementation, req.Data)
	if err != nil {
		return fmt.Errorf("erc1967: callUpgradeToAndCall: %w", err)
	}

	if _, err := bind.Call(ctx, e.c, opts, req.Proxy, calldata); err != nil {
		return fmt.Errorf("erc1967: callUpgradeToAndCall: %w", MapRevertError(err))
	}
	return nil
}

// UpgradeBeacon sends upgradeTo(implementation) to req.Beacon; only the beacon's owner may.
func (e *ERC1967) UpgradeBeacon(ctx context.Context, opts *bind.TransactOptions, req *UpgradeBeaconRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("erc1967: upgradeBeacon: %w", err)
	}

	calldata, err := EncodeBeaconUpgradeTo(req.Implementation)
	if err != nil {
		return nil, nil, fmt.Errorf("erc1967: upgradeBeacon: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, e.c, opts, req.Beacon, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("erc1967: upgradeBeacon: %w", MapRevertError(err))
	}
	return signed, hash, nil
}

// CallUpgradeBeacon runs upgradeTo via eth_call; set opts.From to the beacon's owner.
func (e *ERC1967) CallUpgradeBeacon(ctx context.Context, opts *bind.CallOptions, req *UpgradeBeaconRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("erc1967: callUpgradeBeacon: %w", err)
	}

	calldata, err := EncodeBeaconUpgradeTo(req.Implementation)
	if err != nil {
		return fmt.Errorf("erc1967: callUpgradeBeacon: %w", err)
	}

	if _, err := bind.Call(ctx, e.c, opts, req.Beacon, calldata); err != nil {
		return fmt.Errorf("erc1967: callUpgradeBeacon: %w", MapRevertError(err))
	}
	return nil
}

// ProxyAdminUpgradeAndCall sends upgradeAndCall(proxy, implementation, data) to req.ProxyAdmin (read it with GetAdmin); only its owner may, and opts.Value is forwarded.
func (e *ERC1967) ProxyAdminUpgradeAndCall(ctx context.Context, opts *bind.TransactOptions, req *ProxyAdminUpgradeAndCallRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("erc1967: proxyAdminUpgradeAndCall: %w", err)
	}

	calldata, err := EncodeProxyAdminUpgradeAndCall(req.Proxy, req.Implementation, req.Data)
	if err != nil {
		return nil, nil, fmt.Errorf("erc1967: proxyAdminUpgradeAndCall: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, e.c, opts, req.ProxyAdmin, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("erc1967: proxyAdminUpgradeAndCall: %w", MapRevertError(err))
	}
	return signed, hash, nil
}

// CallProxyAdminUpgradeAndCall runs upgradeAndCall via eth_call; set opts.From to the ProxyAdmin's owner.
func (e *ERC1967) CallProxyAdminUpgradeAndCall(ctx context.Context, opts *bind.CallOptions, req *ProxyAdminUpgradeAndCallRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("erc1967: callProxyAdminUpgradeAndCall: %w", err)
	}

	calldata, err := EncodeProxyAdminUpgradeAndCall(req.Proxy, req.Implementation, req.Data)
	if err != nil {
		return fmt.Errorf("erc1967: callProxyAdminUpgradeAndCall: %w", err)
	}

	if _, err := bind.Call(ctx, e.c, opts, req.ProxyAdmin, calldata); err != nil {
		return fmt.Errorf("erc1967: callProxyAdminUpgradeAndCall: %w", MapRevertError(err))
	}
	return nil
}

func (e *ERC1967) readSlotAddress(ctx context.Context, opts *bind.CallOptions, proxy *types.Address, slot [32]byte) (*types.Address, error) {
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
	if err := e.c.Call(ctx, rpc.ETHGetStorageAt("slot", proxy.String(), encoding.Hex.EncodePrefixed(slot[:]), block, &raw)); err != nil {
		return nil, err
	}
	word, err := encoding.Hex.Decode(raw)
	if err != nil {
		return nil, fmt.Errorf("storage word: %w", err)
	}
	return DecodeSlotAddress(word)
}
