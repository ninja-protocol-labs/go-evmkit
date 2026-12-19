package permissionedresolver

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip137"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip1577"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip181"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip205"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip2304"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip634"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc1967"
)

var _ IPermissionedResolverReader = (*PermissionedResolverReader)(nil)

// IPermissionedResolverReader is the read surface of IPermissionedResolver.
type IPermissionedResolverReader interface {
	Resolve(ctx context.Context, opts *bind.CallOptions, req *ResolveRequest) ([]byte, error)
	ResolveMulticall(ctx context.Context, opts *bind.CallOptions, req *ResolveMulticallRequest) ([][]byte, error)
	Addr(ctx context.Context, opts *bind.CallOptions, req *NameRequest) (*types.Address, error)
	Address(ctx context.Context, opts *bind.CallOptions, req *CoinRequest) ([]byte, error)
	HasAddr(ctx context.Context, opts *bind.CallOptions, req *CoinRequest) (bool, error)
	Text(ctx context.Context, opts *bind.CallOptions, req *KeyRequest) (string, error)
	Data(ctx context.Context, opts *bind.CallOptions, req *KeyRequest) ([]byte, error)
	Name(ctx context.Context, opts *bind.CallOptions, req *NameRequest) (string, error)
	Contenthash(ctx context.Context, opts *bind.CallOptions, req *NameRequest) ([]byte, error)
	InterfaceImplementer(ctx context.Context, opts *bind.CallOptions, req *InterfaceRequest) (*types.Address, error)
	ABI(ctx context.Context, opts *bind.CallOptions, req *ContentTypesRequest) (*ABIRecord, error)
	GetRecordCount(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*big.Int, error)
	GetRecordID(ctx context.Context, opts *bind.CallOptions, req *NodeRequest) (*big.Int, error)
	DecodeSetter(ctx context.Context, opts *bind.CallOptions, req *SetterRequest) (*SetterRoles, error)
	IsContractNamer(ctx context.Context, opts *bind.CallOptions, req *NamerRequest) (bool, error)
	SupportsFeature(ctx context.Context, opts *bind.CallOptions, req *FeatureRequest) (bool, error)
	CanUpgradeFrom(ctx context.Context, opts *bind.CallOptions, req *UpgradeFromRequest) (bool, error)
	ProxiableUUID(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Hash, error)
	UpgradeInterfaceVersion(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (string, error)
	CallGrantSetterRoles(ctx context.Context, opts *bind.CallOptions, req *GrantSetterRolesRequest) (bool, error)
	CallMulticall(ctx context.Context, opts *bind.CallOptions, req *MulticallRequest) ([][]byte, error)
}

// PermissionedResolverReader implements IPermissionedResolverReader over a Client.
type PermissionedResolverReader struct {
	c rpc.Client
}

// NewPermissionedResolverReader returns a PermissionedResolverReader calling contracts via c.
func NewPermissionedResolverReader(c rpc.Client) *PermissionedResolverReader {
	return &PermissionedResolverReader{
		c: c,
	}
}

// Resolve calls resolve(req.Name, req.Data) and returns the profile's own ABI-encoded result.
func (r *PermissionedResolverReader) Resolve(ctx context.Context, opts *bind.CallOptions, req *ResolveRequest) ([]byte, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("permissionedresolver: resolve: %w", err)
	}

	result, err := r.resolve(ctx, opts, req.Contract, req.Name, req.Data)
	if err != nil {
		return nil, fmt.Errorf("permissionedresolver: resolve: %w", err)
	}
	return result, nil
}

// ResolveMulticall resolves req.Calls for req.Name in one call, returning per call its result or, if it failed, its revert data.
func (r *PermissionedResolverReader) ResolveMulticall(ctx context.Context, opts *bind.CallOptions, req *ResolveMulticallRequest) ([][]byte, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("permissionedresolver: resolveMulticall: %w", err)
	}

	inner, err := EncodeMulticall(req.Calls)
	if err != nil {
		return nil, fmt.Errorf("permissionedresolver: resolveMulticall: %w", err)
	}
	result, err := r.resolve(ctx, opts, req.Contract, req.Name, inner)
	if err != nil {
		return nil, fmt.Errorf("permissionedresolver: resolveMulticall: %w", err)
	}
	results, err := DecodeMulticall(result)
	if err != nil {
		return nil, fmt.Errorf("permissionedresolver: resolveMulticall: %w", err)
	}
	if len(results) != len(req.Calls) {
		return nil, fmt.Errorf("permissionedresolver: resolveMulticall: %w: %d results for %d calls", ErrResultCountMismatch, len(results), len(req.Calls))
	}
	return results, nil
}

// Addr returns the ETH address of req.Name via resolve, falling back to the default EVM address.
func (r *PermissionedResolverReader) Addr(ctx context.Context, opts *bind.CallOptions, req *NameRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("permissionedresolver: addr: %w", err)
	}

	node, err := Namehash(req.Name)
	if err != nil {
		return nil, fmt.Errorf("permissionedresolver: addr: %w", err)
	}
	inner, err := eip137.EncodeAddr(node)
	if err != nil {
		return nil, fmt.Errorf("permissionedresolver: addr: %w", err)
	}
	result, err := r.resolve(ctx, opts, req.Contract, req.Name, inner)
	if err != nil {
		return nil, fmt.Errorf("permissionedresolver: addr: %w", err)
	}

	return eip137.DecodeAddr(result)
}

// Address returns the req.CoinType address of req.Name via resolve, falling back to the default address on EVM chains.
func (r *PermissionedResolverReader) Address(ctx context.Context, opts *bind.CallOptions, req *CoinRequest) ([]byte, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("permissionedresolver: address: %w", err)
	}

	node, err := Namehash(req.Name)
	if err != nil {
		return nil, fmt.Errorf("permissionedresolver: address: %w", err)
	}
	inner, err := eip2304.EncodeAddr(node, req.CoinType)
	if err != nil {
		return nil, fmt.Errorf("permissionedresolver: address: %w", err)
	}
	result, err := r.resolve(ctx, opts, req.Contract, req.Name, inner)
	if err != nil {
		return nil, fmt.Errorf("permissionedresolver: address: %w", err)
	}

	return eip2304.DecodeAddr(result)
}

// HasAddr reports whether req.Name stores its own req.CoinType address, ignoring the default fallback.
func (r *PermissionedResolverReader) HasAddr(ctx context.Context, opts *bind.CallOptions, req *CoinRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("permissionedresolver: hasAddr: %w", err)
	}

	node, err := Namehash(req.Name)
	if err != nil {
		return false, fmt.Errorf("permissionedresolver: hasAddr: %w", err)
	}
	inner, err := EncodeHasAddr(node, req.CoinType)
	if err != nil {
		return false, fmt.Errorf("permissionedresolver: hasAddr: %w", err)
	}
	result, err := r.resolve(ctx, opts, req.Contract, req.Name, inner)
	if err != nil {
		return false, fmt.Errorf("permissionedresolver: hasAddr: %w", err)
	}

	return DecodeBool(result)
}

// Text returns the req.Key text record of req.Name via resolve.
func (r *PermissionedResolverReader) Text(ctx context.Context, opts *bind.CallOptions, req *KeyRequest) (string, error) {
	if err := req.Validate(); err != nil {
		return "", fmt.Errorf("permissionedresolver: text: %w", err)
	}

	node, err := Namehash(req.Name)
	if err != nil {
		return "", fmt.Errorf("permissionedresolver: text: %w", err)
	}
	inner, err := eip634.EncodeText(node, req.Key)
	if err != nil {
		return "", fmt.Errorf("permissionedresolver: text: %w", err)
	}
	result, err := r.resolve(ctx, opts, req.Contract, req.Name, inner)
	if err != nil {
		return "", fmt.Errorf("permissionedresolver: text: %w", err)
	}

	return eip634.DecodeText(result)
}

// Data returns the ENSIP-24 req.Key data record of req.Name via resolve.
func (r *PermissionedResolverReader) Data(ctx context.Context, opts *bind.CallOptions, req *KeyRequest) ([]byte, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("permissionedresolver: data: %w", err)
	}

	node, err := Namehash(req.Name)
	if err != nil {
		return nil, fmt.Errorf("permissionedresolver: data: %w", err)
	}
	inner, err := EncodeData(node, req.Key)
	if err != nil {
		return nil, fmt.Errorf("permissionedresolver: data: %w", err)
	}
	result, err := r.resolve(ctx, opts, req.Contract, req.Name, inner)
	if err != nil {
		return nil, fmt.Errorf("permissionedresolver: data: %w", err)
	}

	return DecodeData(result)
}

// Name returns the primary name stored for req.Name via resolve, as a reverse record would.
func (r *PermissionedResolverReader) Name(ctx context.Context, opts *bind.CallOptions, req *NameRequest) (string, error) {
	if err := req.Validate(); err != nil {
		return "", fmt.Errorf("permissionedresolver: name: %w", err)
	}

	node, err := Namehash(req.Name)
	if err != nil {
		return "", fmt.Errorf("permissionedresolver: name: %w", err)
	}
	inner, err := eip181.EncodeName(node)
	if err != nil {
		return "", fmt.Errorf("permissionedresolver: name: %w", err)
	}
	result, err := r.resolve(ctx, opts, req.Contract, req.Name, inner)
	if err != nil {
		return "", fmt.Errorf("permissionedresolver: name: %w", err)
	}

	return eip181.DecodeName(result)
}

// Contenthash returns the contenthash of req.Name via resolve.
func (r *PermissionedResolverReader) Contenthash(ctx context.Context, opts *bind.CallOptions, req *NameRequest) ([]byte, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("permissionedresolver: contenthash: %w", err)
	}

	node, err := Namehash(req.Name)
	if err != nil {
		return nil, fmt.Errorf("permissionedresolver: contenthash: %w", err)
	}
	inner, err := eip1577.EncodeContenthash(node)
	if err != nil {
		return nil, fmt.Errorf("permissionedresolver: contenthash: %w", err)
	}
	result, err := r.resolve(ctx, opts, req.Contract, req.Name, inner)
	if err != nil {
		return nil, fmt.Errorf("permissionedresolver: contenthash: %w", err)
	}

	return eip1577.DecodeContenthash(result)
}

// InterfaceImplementer returns the req.InterfaceID implementer of req.Name via resolve, falling back to its addr when that supports the interface.
func (r *PermissionedResolverReader) InterfaceImplementer(ctx context.Context, opts *bind.CallOptions, req *InterfaceRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("permissionedresolver: interfaceImplementer: %w", err)
	}

	node, err := Namehash(req.Name)
	if err != nil {
		return nil, fmt.Errorf("permissionedresolver: interfaceImplementer: %w", err)
	}
	inner, err := EncodeInterfaceImplementer(node, req.InterfaceID)
	if err != nil {
		return nil, fmt.Errorf("permissionedresolver: interfaceImplementer: %w", err)
	}
	result, err := r.resolve(ctx, opts, req.Contract, req.Name, inner)
	if err != nil {
		return nil, fmt.Errorf("permissionedresolver: interfaceImplementer: %w", err)
	}

	return DecodeAddress(result)
}

// ABI returns the first ABI of req.Name whose content type is in the req.ContentTypes bitmask via resolve, and any other answer is eip205.ErrUnexpectedContentType.
func (r *PermissionedResolverReader) ABI(ctx context.Context, opts *bind.CallOptions, req *ContentTypesRequest) (*ABIRecord, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("permissionedresolver: abi: %w", err)
	}

	node, err := Namehash(req.Name)
	if err != nil {
		return nil, fmt.Errorf("permissionedresolver: abi: %w", err)
	}
	inner, err := eip205.EncodeABI(node, req.ContentTypes)
	if err != nil {
		return nil, fmt.Errorf("permissionedresolver: abi: %w", err)
	}
	result, err := r.resolve(ctx, opts, req.Contract, req.Name, inner)
	if err != nil {
		return nil, fmt.Errorf("permissionedresolver: abi: %w", err)
	}

	contentType, data, err := eip205.DecodeABI(result)
	if err != nil {
		return nil, fmt.Errorf("permissionedresolver: abi: %w", err)
	}
	if err := eip205.CheckContentType(req.ContentTypes, contentType, data); err != nil {
		return nil, fmt.Errorf("permissionedresolver: abi: %w", err)
	}
	return NewABIRecord(contentType, data), nil
}

// GetRecordCount returns how many records the resolver has created, with record ids starting at 1.
func (r *PermissionedResolverReader) GetRecordCount(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("permissionedresolver: getRecordCount: %w", err)
	}

	calldata := EncodeGetRecordCount()

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("permissionedresolver: getRecordCount: %w", MapRevertError(err))
	}

	return DecodeUint256(raw)
}

// GetRecordID returns the record linked to req.Node, 0 if the node falls back to the default record.
func (r *PermissionedResolverReader) GetRecordID(ctx context.Context, opts *bind.CallOptions, req *NodeRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("permissionedresolver: getRecordID: %w", err)
	}

	calldata, err := EncodeGetRecordID(req.Node)
	if err != nil {
		return nil, fmt.Errorf("permissionedresolver: getRecordID: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("permissionedresolver: getRecordID: %w", MapRevertError(err))
	}

	return DecodeUint256(raw)
}

// DecodeSetter returns the argument, EAC resource and role that grantSetterRoles derives from setter calldata.
func (r *PermissionedResolverReader) DecodeSetter(ctx context.Context, opts *bind.CallOptions, req *SetterRequest) (*SetterRoles, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("permissionedresolver: decodeSetter: %w", err)
	}

	calldata, err := EncodeDecodeSetter(req.Setter)
	if err != nil {
		return nil, fmt.Errorf("permissionedresolver: decodeSetter: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("permissionedresolver: decodeSetter: %w", MapRevertError(err))
	}

	return DecodeDecodeSetter(raw)
}

// IsContractNamer reports whether req.Namer holds the root ROLE_CAN_NAME.
func (r *PermissionedResolverReader) IsContractNamer(ctx context.Context, opts *bind.CallOptions, req *NamerRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("permissionedresolver: isContractNamer: %w", err)
	}

	calldata, err := EncodeIsContractNamer(req.Namer)
	if err != nil {
		return false, fmt.Errorf("permissionedresolver: isContractNamer: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("permissionedresolver: isContractNamer: %w", MapRevertError(err))
	}

	return DecodeBool(raw)
}

// SupportsFeature reports an ERC-7996 feature, of which only ResolveMulticallFeature is supported.
func (r *PermissionedResolverReader) SupportsFeature(ctx context.Context, opts *bind.CallOptions, req *FeatureRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("permissionedresolver: supportsFeature: %w", err)
	}

	calldata, err := EncodeSupportsFeature(req.Feature)
	if err != nil {
		return false, fmt.Errorf("permissionedresolver: supportsFeature: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("permissionedresolver: supportsFeature: %w", MapRevertError(err))
	}

	return DecodeBool(raw)
}

// CanUpgradeFrom reports whether the implementation accepts an upgrade from req.Previous, which is always true for this family.
func (r *PermissionedResolverReader) CanUpgradeFrom(ctx context.Context, opts *bind.CallOptions, req *UpgradeFromRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("permissionedresolver: canUpgradeFrom: %w", err)
	}

	calldata, err := EncodeCanUpgradeFrom(req.Previous)
	if err != nil {
		return false, fmt.Errorf("permissionedresolver: canUpgradeFrom: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("permissionedresolver: canUpgradeFrom: %w", MapRevertError(err))
	}

	return DecodeBool(raw)
}

// ProxiableUUID returns the ERC-1822 slot from the implementation, because it reverts through a proxy.
func (r *PermissionedResolverReader) ProxiableUUID(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("permissionedresolver: proxiableUUID: %w", err)
	}

	calldata := erc1967.EncodeProxiableUUID()

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("permissionedresolver: proxiableUUID: %w", MapRevertError(err))
	}

	return erc1967.DecodeProxiableUUID(raw)
}

// UpgradeInterfaceVersion returns UPGRADE_INTERFACE_VERSION.
func (r *PermissionedResolverReader) UpgradeInterfaceVersion(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (string, error) {
	if err := req.Validate(); err != nil {
		return "", fmt.Errorf("permissionedresolver: upgradeInterfaceVersion: %w", err)
	}

	calldata := erc1967.EncodeUpgradeInterfaceVersion()

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return "", fmt.Errorf("permissionedresolver: upgradeInterfaceVersion: %w", MapRevertError(err))
	}

	return erc1967.DecodeUpgradeInterfaceVersion(raw)
}

// CallGrantSetterRoles simulates GrantSetterRoles with eth_call and reports whether any role would change.
func (r *PermissionedResolverReader) CallGrantSetterRoles(ctx context.Context, opts *bind.CallOptions, req *GrantSetterRolesRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("permissionedresolver: callGrantSetterRoles: %w", err)
	}

	calldata, err := EncodeGrantSetterRoles(req.Setter, req.Account)
	if err != nil {
		return false, fmt.Errorf("permissionedresolver: callGrantSetterRoles: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("permissionedresolver: callGrantSetterRoles: %w", MapRevertError(err))
	}

	return DecodeBool(raw)
}

// CallMulticall simulates Multicall with eth_call and returns each call's return data.
func (r *PermissionedResolverReader) CallMulticall(ctx context.Context, opts *bind.CallOptions, req *MulticallRequest) ([][]byte, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("permissionedresolver: callMulticall: %w", err)
	}

	calldata, err := EncodeMulticall(req.Calls)
	if err != nil {
		return nil, fmt.Errorf("permissionedresolver: callMulticall: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("permissionedresolver: callMulticall: %w", MapRevertError(err))
	}

	return DecodeMulticall(raw)
}

func (r *PermissionedResolverReader) resolve(ctx context.Context, opts *bind.CallOptions, contract *types.Address, name, data []byte) ([]byte, error) {
	calldata, err := EncodeResolve(name, data)
	if err != nil {
		return nil, err
	}
	raw, err := bind.Call(ctx, r.c, opts, contract, calldata)
	if err != nil {
		return nil, MapRevertError(err)
	}
	return DecodeResolve(raw)
}
