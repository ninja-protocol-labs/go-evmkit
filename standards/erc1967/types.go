package erc1967

import (
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// GetImplementationRequest reads ImplementationSlot of Proxy.
type GetImplementationRequest struct {
	Proxy *types.Address
}

func NewGetImplementationRequest(proxy *types.Address) *GetImplementationRequest {
	return &GetImplementationRequest{
		Proxy: proxy,
	}
}

func (r *GetImplementationRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Proxy == nil {
		return fmt.Errorf("%w: proxy is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// GetAdminRequest reads AdminSlot of Proxy.
type GetAdminRequest struct {
	Proxy *types.Address
}

func NewGetAdminRequest(proxy *types.Address) *GetAdminRequest {
	return &GetAdminRequest{
		Proxy: proxy,
	}
}

func (r *GetAdminRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Proxy == nil {
		return fmt.Errorf("%w: proxy is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// GetBeaconRequest reads BeaconSlot of Proxy.
type GetBeaconRequest struct {
	Proxy *types.Address
}

func NewGetBeaconRequest(proxy *types.Address) *GetBeaconRequest {
	return &GetBeaconRequest{
		Proxy: proxy,
	}
}

func (r *GetBeaconRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Proxy == nil {
		return fmt.Errorf("%w: proxy is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// BeaconImplementationRequest is implementation()'s input on Beacon.
type BeaconImplementationRequest struct {
	Beacon *types.Address
}

func NewBeaconImplementationRequest(beacon *types.Address) *BeaconImplementationRequest {
	return &BeaconImplementationRequest{
		Beacon: beacon,
	}
}

func (r *BeaconImplementationRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Beacon == nil {
		return fmt.Errorf("%w: beacon is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// ProxiableUUIDRequest is proxiableUUID()'s input on Contract, a UUPS implementation.
type ProxiableUUIDRequest struct {
	Contract *types.Address
}

func NewProxiableUUIDRequest(contract *types.Address) *ProxiableUUIDRequest {
	return &ProxiableUUIDRequest{
		Contract: contract,
	}
}

func (r *ProxiableUUIDRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// UpgradeInterfaceVersionRequest is UPGRADE_INTERFACE_VERSION()'s input on Contract, a UUPS implementation or a ProxyAdmin.
type UpgradeInterfaceVersionRequest struct {
	Contract *types.Address
}

func NewUpgradeInterfaceVersionRequest(contract *types.Address) *UpgradeInterfaceVersionRequest {
	return &UpgradeInterfaceVersionRequest{
		Contract: contract,
	}
}

func (r *UpgradeInterfaceVersionRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// UpgradeToAndCallRequest is upgradeToAndCall(Implementation, Data)'s input on Proxy, a UUPS proxy, where empty Data skips the call.
type UpgradeToAndCallRequest struct {
	Proxy          *types.Address
	Implementation *types.Address
	Data           []byte
}

func NewUpgradeToAndCallRequest(proxy, implementation *types.Address, data []byte) *UpgradeToAndCallRequest {
	return &UpgradeToAndCallRequest{
		Proxy:          proxy,
		Implementation: implementation,
		Data:           data,
	}
}

func (r *UpgradeToAndCallRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Proxy == nil {
		return fmt.Errorf("%w: proxy is nil", bind.ErrInvalidRequest)
	}

	if r.Implementation == nil {
		return fmt.Errorf("%w: implementation is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// UpgradeBeaconRequest is upgradeTo(Implementation)'s input on Beacon, an UpgradeableBeacon.
type UpgradeBeaconRequest struct {
	Beacon         *types.Address
	Implementation *types.Address
}

func NewUpgradeBeaconRequest(beacon, implementation *types.Address) *UpgradeBeaconRequest {
	return &UpgradeBeaconRequest{
		Beacon:         beacon,
		Implementation: implementation,
	}
}

func (r *UpgradeBeaconRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Beacon == nil {
		return fmt.Errorf("%w: beacon is nil", bind.ErrInvalidRequest)
	}

	if r.Implementation == nil {
		return fmt.Errorf("%w: implementation is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// ProxyAdminUpgradeAndCallRequest is upgradeAndCall(Proxy, Implementation, Data)'s input on ProxyAdmin, the admin of a transparent proxy.
type ProxyAdminUpgradeAndCallRequest struct {
	ProxyAdmin     *types.Address
	Proxy          *types.Address
	Implementation *types.Address
	Data           []byte
}

func NewProxyAdminUpgradeAndCallRequest(proxyAdmin, proxy, implementation *types.Address, data []byte) *ProxyAdminUpgradeAndCallRequest {
	return &ProxyAdminUpgradeAndCallRequest{
		ProxyAdmin:     proxyAdmin,
		Proxy:          proxy,
		Implementation: implementation,
		Data:           data,
	}
}

func (r *ProxyAdminUpgradeAndCallRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.ProxyAdmin == nil {
		return fmt.Errorf("%w: proxyAdmin is nil", bind.ErrInvalidRequest)
	}

	if r.Proxy == nil {
		return fmt.Errorf("%w: proxy is nil", bind.ErrInvalidRequest)
	}

	if r.Implementation == nil {
		return fmt.Errorf("%w: implementation is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// UpgradedEvent is an Upgraded(implementation) log from a proxy or a beacon.
type UpgradedEvent struct {
	Contract       *types.Address
	Implementation *types.Address
}

func NewUpgradedEvent(contract, implementation *types.Address) *UpgradedEvent {
	return &UpgradedEvent{
		Contract:       contract,
		Implementation: implementation,
	}
}

// AdminChangedEvent is an AdminChanged(previousAdmin, newAdmin) log.
type AdminChangedEvent struct {
	Contract      *types.Address
	PreviousAdmin *types.Address
	NewAdmin      *types.Address
}

func NewAdminChangedEvent(contract, previousAdmin, newAdmin *types.Address) *AdminChangedEvent {
	return &AdminChangedEvent{
		Contract:      contract,
		PreviousAdmin: previousAdmin,
		NewAdmin:      newAdmin,
	}
}

// BeaconUpgradedEvent is a BeaconUpgraded(beacon) log.
type BeaconUpgradedEvent struct {
	Contract *types.Address
	Beacon   *types.Address
}

func NewBeaconUpgradedEvent(contract, beacon *types.Address) *BeaconUpgradedEvent {
	return &BeaconUpgradedEvent{
		Contract: contract,
		Beacon:   beacon,
	}
}
