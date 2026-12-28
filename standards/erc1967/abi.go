package erc1967

import (
	"errors"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

// Storage slots from ERC-1967: keccak256("eip1967.proxy.<name>") - 1.
var (
	implementationSlot = [32]byte{0x36, 0x08, 0x94, 0xa1, 0x3b, 0xa1, 0xa3, 0x21, 0x06, 0x67, 0xc8, 0x28, 0x49, 0x2d, 0xb9, 0x8d, 0xca, 0x3e, 0x20, 0x76, 0xcc, 0x37, 0x35, 0xa9, 0x20, 0xa3, 0xca, 0x50, 0x5d, 0x38, 0x2b, 0xbc}
	adminSlot          = [32]byte{0xb5, 0x31, 0x27, 0x68, 0x4a, 0x56, 0x8b, 0x31, 0x73, 0xae, 0x13, 0xb9, 0xf8, 0xa6, 0x01, 0x6e, 0x24, 0x3e, 0x63, 0xb6, 0xe8, 0xee, 0x11, 0x78, 0xd6, 0xa7, 0x17, 0x85, 0x0b, 0x5d, 0x61, 0x03}
	beaconSlot         = [32]byte{0xa3, 0xf0, 0xad, 0x74, 0xe5, 0x42, 0x3a, 0xeb, 0xfd, 0x80, 0xd3, 0xef, 0x43, 0x46, 0x57, 0x83, 0x35, 0xa9, 0xa7, 0x2a, 0xea, 0xee, 0x59, 0xff, 0x6c, 0xb3, 0x58, 0x2b, 0x35, 0x13, 0x3d, 0x50}
)

// ImplementationSlot returns the ERC-1967 implementation slot, keccak256("eip1967.proxy.implementation") - 1.
func ImplementationSlot() [32]byte {
	return implementationSlot
}

// AdminSlot returns the ERC-1967 admin slot, keccak256("eip1967.proxy.admin") - 1.
func AdminSlot() [32]byte {
	return adminSlot
}

// BeaconSlot returns the ERC-1967 beacon slot, keccak256("eip1967.proxy.beacon") - 1.
func BeaconSlot() [32]byte {
	return beaconSlot
}

var (
	implementationFn          = abi.NewFunction("implementation", nil, abi.NewTypes(abi.Address))
	proxiableUUIDFn           = abi.NewFunction("proxiableUUID", nil, abi.NewTypes(abi.Bytes32))
	upgradeInterfaceVersionFn = abi.NewFunction("UPGRADE_INTERFACE_VERSION", nil, abi.NewTypes(abi.String))
	upgradeToAndCallFn        = abi.NewFunction("upgradeToAndCall", abi.NewTypes(abi.Address, abi.Bytes), nil)
	beaconUpgradeToFn         = abi.NewFunction("upgradeTo", abi.NewTypes(abi.Address), nil)
	proxyAdminUpgradeFn       = abi.NewFunction("upgradeAndCall", abi.NewTypes(abi.Address, abi.Address, abi.Bytes), nil)
)

// Events from IERC1967, for decoding logs via Event.Decode.
var (
	upgradedEvent = abi.NewEvent("Upgraded", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
	}, false)
	adminChangedEvent = abi.NewEvent("AdminChanged", []abi.EventParam{
		{Type: abi.Address},
		{Type: abi.Address},
	}, false)
	beaconUpgradedEvent = abi.NewEvent("BeaconUpgraded", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
	}, false)
)

// Errors from OpenZeppelin ERC1967Utils, UUPSUpgradeable, TransparentUpgradeableProxy and Ownable.
var (
	errERC1967InvalidImplementation = abi.NewError("ERC1967InvalidImplementation", abi.NewTypes(abi.Address))
	errERC1967InvalidAdmin          = abi.NewError("ERC1967InvalidAdmin", abi.NewTypes(abi.Address))
	errERC1967InvalidBeacon         = abi.NewError("ERC1967InvalidBeacon", abi.NewTypes(abi.Address))
	errERC1967NonPayable            = abi.NewError("ERC1967NonPayable", nil)
	errUUPSUnauthorizedCallContext  = abi.NewError("UUPSUnauthorizedCallContext", nil)
	errUUPSUnsupportedProxiableUUID = abi.NewError("UUPSUnsupportedProxiableUUID", abi.NewTypes(abi.Bytes32))
	errProxyDeniedAdminAccess       = abi.NewError("ProxyDeniedAdminAccess", nil)
	errOwnableUnauthorizedAccount   = abi.NewError("OwnableUnauthorizedAccount", abi.NewTypes(abi.Address))
)

var (
	ErrUnknown                      = errors.New("unknown revert")
	ErrInvalidImplementation        = errors.New("invalid implementation")
	ErrInvalidAdmin                 = errors.New("invalid admin")
	ErrInvalidBeacon                = errors.New("invalid beacon")
	ErrNonPayable                   = errors.New("upgrade call is not payable")
	ErrUUPSUnauthorizedCallContext  = errors.New("uups call from an unauthorized context")
	ErrUUPSUnsupportedProxiableUUID = errors.New("uups proxiable uuid is not the implementation slot")
	ErrProxyDeniedAdminAccess       = errors.New("proxy admin may not call the implementation")
	ErrOwnableUnauthorizedAccount   = errors.New("caller is not the owner")

	// ErrInvalidSlotValue means a slot holds a word whose high 12 bytes are not zero, so it is not an address.
	ErrInvalidSlotValue = errors.New("slot value is not an address")
	// ErrNotBeacon means the contract reverted implementation() or returned data that doesn't decode as an address.
	ErrNotBeacon = errors.New("contract is not a beacon")
	// ErrNotImplementedERC1822 means the contract reverted proxiableUUID() or returned data that doesn't decode as bytes32, and a UUPS proxy itself reverts it.
	ErrNotImplementedERC1822 = errors.New("contract does not implement ERC-1822")
)

// DecodeSlotAddress reads an address from a storage word of at most 32 bytes, returning nil for an all-zero word.
func DecodeSlotAddress(word []byte) (*types.Address, error) {
	if len(word) > 32 {
		return nil, fmt.Errorf("erc1967: decodeSlotAddress: %w: %d bytes", ErrInvalidSlotValue, len(word))
	}
	padded := ops.PadLeft(word, 32)
	if !ops.AllBytesEqual(padded[:12], 0) {
		return nil, fmt.Errorf("erc1967: decodeSlotAddress: %w: 0x%x", ErrInvalidSlotValue, padded)
	}
	addr := types.NewAddressFromBytes(padded[12:])
	if addr.IsZero() {
		return nil, nil
	}
	return addr, nil
}

// EncodeImplementation returns the calldata for a beacon's implementation().
func EncodeImplementation() []byte {
	return implementationFn.SelectorBytes()
}

// DecodeImplementation decodes the address implementation() returned.
func DecodeImplementation(data []byte) (*types.Address, error) {
	addr, err := implementationFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("erc1967: decodeImplementation: %w", err)
	}
	return addr, nil
}

// EncodeProxiableUUID returns the calldata for proxiableUUID().
func EncodeProxiableUUID() []byte {
	return proxiableUUIDFn.SelectorBytes()
}

// DecodeProxiableUUID decodes the bytes32 proxiableUUID() returned.
func DecodeProxiableUUID(data []byte) (*types.Hash, error) {
	out, err := proxiableUUIDFn.DecodeSingleReturn[[]byte](data)
	if err != nil {
		return nil, fmt.Errorf("erc1967: decodeProxiableUUID: %w", err)
	}
	return types.NewHashFromBytes(out), nil
}

// EncodeUpgradeInterfaceVersion returns the calldata for UPGRADE_INTERFACE_VERSION().
func EncodeUpgradeInterfaceVersion() []byte {
	return upgradeInterfaceVersionFn.SelectorBytes()
}

// DecodeUpgradeInterfaceVersion decodes the string UPGRADE_INTERFACE_VERSION() returned.
func DecodeUpgradeInterfaceVersion(data []byte) (string, error) {
	version, err := upgradeInterfaceVersionFn.DecodeSingleReturn[string](data)
	if err != nil {
		return "", fmt.Errorf("erc1967: decodeUpgradeInterfaceVersion: %w", err)
	}
	return version, nil
}

// EncodeUpgradeToAndCall returns the calldata for a UUPS proxy's upgradeToAndCall(implementation, data), encoding nil data as empty.
func EncodeUpgradeToAndCall(implementation *types.Address, data []byte) ([]byte, error) {
	if data == nil {
		data = []byte{}
	}
	calldata, err := upgradeToAndCallFn.EncodeCall(implementation, data)
	if err != nil {
		return nil, fmt.Errorf("erc1967: encodeUpgradeToAndCall: %w", err)
	}
	return calldata, nil
}

// EncodeBeaconUpgradeTo returns the calldata for an UpgradeableBeacon's upgradeTo(implementation).
func EncodeBeaconUpgradeTo(implementation *types.Address) ([]byte, error) {
	calldata, err := beaconUpgradeToFn.EncodeCall(implementation)
	if err != nil {
		return nil, fmt.Errorf("erc1967: encodeBeaconUpgradeTo: %w", err)
	}
	return calldata, nil
}

// EncodeProxyAdminUpgradeAndCall returns the calldata for a ProxyAdmin's upgradeAndCall(proxy, implementation, data), encoding nil data as empty.
func EncodeProxyAdminUpgradeAndCall(proxy, implementation *types.Address, data []byte) ([]byte, error) {
	if data == nil {
		data = []byte{}
	}
	calldata, err := proxyAdminUpgradeFn.EncodeCall(proxy, implementation, data)
	if err != nil {
		return nil, fmt.Errorf("erc1967: encodeProxyAdminUpgradeAndCall: %w", err)
	}
	return calldata, nil
}

// MapRevertError maps OpenZeppelin proxy, UUPS and Ownable custom errors to sentinels and other reverts to ErrUnknown, returning a transport failure unchanged.
func MapRevertError(err error) error {
	rpcErr, ok := errors.AsType[*rpc.ResponseError](err)
	if ok && rpcErr == nil {
		return nil
	}
	if !ok || !rpcErr.Reverted() {
		return err
	}

	data, ok := rpcErr.RevertData()
	if !ok {
		return fmt.Errorf("%w: %w", ErrUnknown, err)
	}

	switch abi.Selector(data[:4]) {
	case errERC1967InvalidImplementation.Selector():
		return fmt.Errorf("%w: %w", ErrInvalidImplementation, err)
	case errERC1967InvalidAdmin.Selector():
		return fmt.Errorf("%w: %w", ErrInvalidAdmin, err)
	case errERC1967InvalidBeacon.Selector():
		return fmt.Errorf("%w: %w", ErrInvalidBeacon, err)
	case errERC1967NonPayable.Selector():
		return fmt.Errorf("%w: %w", ErrNonPayable, err)
	case errUUPSUnauthorizedCallContext.Selector():
		return fmt.Errorf("%w: %w", ErrUUPSUnauthorizedCallContext, err)
	case errUUPSUnsupportedProxiableUUID.Selector():
		return fmt.Errorf("%w: %w", ErrUUPSUnsupportedProxiableUUID, err)
	case errProxyDeniedAdminAccess.Selector():
		return fmt.Errorf("%w: %w", ErrProxyDeniedAdminAccess, err)
	case errOwnableUnauthorizedAccount.Selector():
		return fmt.Errorf("%w: %w", ErrOwnableUnauthorizedAccount, err)
	default:
		return fmt.Errorf("%w: %w", ErrUnknown, err)
	}
}
