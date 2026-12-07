// Package permissionedresolver is a client for ENSv2's PermissionedResolver: a UUPS resolver whose records are keyed by DNS-encoded name, read through resolve and written under EnhancedAccessControl roles.
package permissionedresolver

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/protocols/ens/enhancedaccesscontrol"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip137"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip1577"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip181"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip205"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip2304"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip634"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc1967"
)

// IPermissionedResolver mirrors IPermissionedResolver with its record setters, IExtendedResolver, IMulticallable and IEnhancedAccessControl parents, plus the UUPS surface.
type IPermissionedResolver interface {
	enhancedaccesscontrol.IEnhancedAccessControl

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

	Initialize(ctx context.Context, opts *bind.TransactOptions, req *InitializeRequest) (core.Transaction, *types.Hash, error)
	SetABI(ctx context.Context, opts *bind.TransactOptions, req *SetABIRequest) (core.Transaction, *types.Hash, error)
	SetAddress(ctx context.Context, opts *bind.TransactOptions, req *SetAddressRequest) (core.Transaction, *types.Hash, error)
	SetContenthash(ctx context.Context, opts *bind.TransactOptions, req *SetContenthashRequest) (core.Transaction, *types.Hash, error)
	SetData(ctx context.Context, opts *bind.TransactOptions, req *SetDataRequest) (core.Transaction, *types.Hash, error)
	SetInterface(ctx context.Context, opts *bind.TransactOptions, req *SetInterfaceRequest) (core.Transaction, *types.Hash, error)
	SetName(ctx context.Context, opts *bind.TransactOptions, req *SetNameRequest) (core.Transaction, *types.Hash, error)
	SetText(ctx context.Context, opts *bind.TransactOptions, req *SetTextRequest) (core.Transaction, *types.Hash, error)
	LinkToNode(ctx context.Context, opts *bind.TransactOptions, req *LinkToNodeRequest) (core.Transaction, *types.Hash, error)
	LinkToRecord(ctx context.Context, opts *bind.TransactOptions, req *LinkToRecordRequest) (core.Transaction, *types.Hash, error)
	GrantSetterRoles(ctx context.Context, opts *bind.TransactOptions, req *GrantSetterRolesRequest) (core.Transaction, *types.Hash, error)
	Multicall(ctx context.Context, opts *bind.TransactOptions, req *MulticallRequest) (core.Transaction, *types.Hash, error)
	MulticallWithNodeCheck(ctx context.Context, opts *bind.TransactOptions, req *MulticallWithNodeCheckRequest) (core.Transaction, *types.Hash, error)
	UpgradeToAndCall(ctx context.Context, opts *bind.TransactOptions, req *erc1967.UpgradeToAndCallRequest) (core.Transaction, *types.Hash, error)
}

var _ IPermissionedResolver = (*PermissionedResolver)(nil)

// PermissionedResolver calls any PermissionedResolver proxy over a Client; it holds no contract address. grantRoles always reverts there: use GrantSetterRoles or GrantRootRoles.
type PermissionedResolver struct {
	*erc165.ERC165
	*enhancedaccesscontrol.EnhancedAccessControl

	c rpc.Client
}

// New returns a PermissionedResolver calling deployments via cli.
func New(cli rpc.Client) *PermissionedResolver {
	return &PermissionedResolver{
		ERC165:                erc165.New(cli),
		EnhancedAccessControl: enhancedaccesscontrol.New(cli),
		c:                     cli,
	}
}

// Resolve calls resolve(req.Name, req.Data) and returns the profile's own ABI-encoded result.
func (p *PermissionedResolver) Resolve(ctx context.Context, opts *bind.CallOptions, req *ResolveRequest) ([]byte, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("permissionedresolver: resolve: %w", err)
	}

	result, err := p.resolve(ctx, opts, req.Contract, req.Name, req.Data)
	if err != nil {
		return nil, fmt.Errorf("permissionedresolver: resolve: %w", err)
	}
	return result, nil
}

// ResolveMulticall resolves req.Calls for req.Name in one call; each entry is a result or, for a failed call, its revert data, one per call.
func (p *PermissionedResolver) ResolveMulticall(ctx context.Context, opts *bind.CallOptions, req *ResolveMulticallRequest) ([][]byte, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("permissionedresolver: resolveMulticall: %w", err)
	}

	inner, err := EncodeMulticall(req.Calls)
	if err != nil {
		return nil, fmt.Errorf("permissionedresolver: resolveMulticall: %w", err)
	}
	result, err := p.resolve(ctx, opts, req.Contract, req.Name, inner)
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
func (p *PermissionedResolver) Addr(ctx context.Context, opts *bind.CallOptions, req *NameRequest) (*types.Address, error) {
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
	result, err := p.resolve(ctx, opts, req.Contract, req.Name, inner)
	if err != nil {
		return nil, fmt.Errorf("permissionedresolver: addr: %w", err)
	}

	return eip137.DecodeAddr(result)
}

// Address returns the req.CoinType address of req.Name via resolve; EVM chains fall back to the default address.
func (p *PermissionedResolver) Address(ctx context.Context, opts *bind.CallOptions, req *CoinRequest) ([]byte, error) {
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
	result, err := p.resolve(ctx, opts, req.Contract, req.Name, inner)
	if err != nil {
		return nil, fmt.Errorf("permissionedresolver: address: %w", err)
	}

	return eip2304.DecodeAddr(result)
}

// HasAddr reports whether req.Name stores its own req.CoinType address, ignoring the default fallback.
func (p *PermissionedResolver) HasAddr(ctx context.Context, opts *bind.CallOptions, req *CoinRequest) (bool, error) {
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
	result, err := p.resolve(ctx, opts, req.Contract, req.Name, inner)
	if err != nil {
		return false, fmt.Errorf("permissionedresolver: hasAddr: %w", err)
	}

	return DecodeBool(result)
}

// Text returns the req.Key text record of req.Name via resolve.
func (p *PermissionedResolver) Text(ctx context.Context, opts *bind.CallOptions, req *KeyRequest) (string, error) {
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
	result, err := p.resolve(ctx, opts, req.Contract, req.Name, inner)
	if err != nil {
		return "", fmt.Errorf("permissionedresolver: text: %w", err)
	}

	return eip634.DecodeText(result)
}

// Data returns the ENSIP-24 req.Key data record of req.Name via resolve.
func (p *PermissionedResolver) Data(ctx context.Context, opts *bind.CallOptions, req *KeyRequest) ([]byte, error) {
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
	result, err := p.resolve(ctx, opts, req.Contract, req.Name, inner)
	if err != nil {
		return nil, fmt.Errorf("permissionedresolver: data: %w", err)
	}

	return DecodeData(result)
}

// Name returns the primary name stored for req.Name via resolve, as a reverse record would.
func (p *PermissionedResolver) Name(ctx context.Context, opts *bind.CallOptions, req *NameRequest) (string, error) {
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
	result, err := p.resolve(ctx, opts, req.Contract, req.Name, inner)
	if err != nil {
		return "", fmt.Errorf("permissionedresolver: name: %w", err)
	}

	return eip181.DecodeName(result)
}

// Contenthash returns the contenthash of req.Name via resolve.
func (p *PermissionedResolver) Contenthash(ctx context.Context, opts *bind.CallOptions, req *NameRequest) ([]byte, error) {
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
	result, err := p.resolve(ctx, opts, req.Contract, req.Name, inner)
	if err != nil {
		return nil, fmt.Errorf("permissionedresolver: contenthash: %w", err)
	}

	return eip1577.DecodeContenthash(result)
}

// InterfaceImplementer returns the req.InterfaceID implementer of req.Name via resolve, falling back to its addr when that supports the interface.
func (p *PermissionedResolver) InterfaceImplementer(ctx context.Context, opts *bind.CallOptions, req *InterfaceRequest) (*types.Address, error) {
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
	result, err := p.resolve(ctx, opts, req.Contract, req.Name, inner)
	if err != nil {
		return nil, fmt.Errorf("permissionedresolver: interfaceImplementer: %w", err)
	}

	return DecodeAddress(result)
}

// ABI returns the first ABI of req.Name whose content type is in the req.ContentTypes bitmask, via resolve; any other answer is eip205.ErrUnexpectedContentType.
func (p *PermissionedResolver) ABI(ctx context.Context, opts *bind.CallOptions, req *ContentTypesRequest) (*ABIRecord, error) {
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
	result, err := p.resolve(ctx, opts, req.Contract, req.Name, inner)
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

// GetRecordCount returns how many records the resolver has created; record ids start at 1.
func (p *PermissionedResolver) GetRecordCount(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("permissionedresolver: getRecordCount: %w", err)
	}

	calldata := EncodeGetRecordCount()

	raw, err := bind.Call(ctx, p.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("permissionedresolver: getRecordCount: %w", MapRevertError(err))
	}

	return DecodeUint256(raw)
}

// GetRecordID returns the record linked to req.Node, 0 if the node falls back to the default record.
func (p *PermissionedResolver) GetRecordID(ctx context.Context, opts *bind.CallOptions, req *NodeRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("permissionedresolver: getRecordID: %w", err)
	}

	calldata, err := EncodeGetRecordID(req.Node)
	if err != nil {
		return nil, fmt.Errorf("permissionedresolver: getRecordID: %w", err)
	}

	raw, err := bind.Call(ctx, p.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("permissionedresolver: getRecordID: %w", MapRevertError(err))
	}

	return DecodeUint256(raw)
}

// DecodeSetter returns the argument, EAC resource and role that grantSetterRoles derives from setter calldata.
func (p *PermissionedResolver) DecodeSetter(ctx context.Context, opts *bind.CallOptions, req *SetterRequest) (*SetterRoles, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("permissionedresolver: decodeSetter: %w", err)
	}

	calldata, err := EncodeDecodeSetter(req.Setter)
	if err != nil {
		return nil, fmt.Errorf("permissionedresolver: decodeSetter: %w", err)
	}

	raw, err := bind.Call(ctx, p.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("permissionedresolver: decodeSetter: %w", MapRevertError(err))
	}

	return DecodeDecodeSetter(raw)
}

// IsContractNamer reports whether req.Namer holds the root ROLE_CAN_NAME.
func (p *PermissionedResolver) IsContractNamer(ctx context.Context, opts *bind.CallOptions, req *NamerRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("permissionedresolver: isContractNamer: %w", err)
	}

	calldata, err := EncodeIsContractNamer(req.Namer)
	if err != nil {
		return false, fmt.Errorf("permissionedresolver: isContractNamer: %w", err)
	}

	raw, err := bind.Call(ctx, p.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("permissionedresolver: isContractNamer: %w", MapRevertError(err))
	}

	return DecodeBool(raw)
}

// SupportsFeature reports an ERC-7996 feature; only ResolveMulticallFeature is supported.
func (p *PermissionedResolver) SupportsFeature(ctx context.Context, opts *bind.CallOptions, req *FeatureRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("permissionedresolver: supportsFeature: %w", err)
	}

	calldata, err := EncodeSupportsFeature(req.Feature)
	if err != nil {
		return false, fmt.Errorf("permissionedresolver: supportsFeature: %w", err)
	}

	raw, err := bind.Call(ctx, p.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("permissionedresolver: supportsFeature: %w", MapRevertError(err))
	}

	return DecodeBool(raw)
}

// CanUpgradeFrom reports whether the implementation accepts an upgrade from req.Previous; always true for this family.
func (p *PermissionedResolver) CanUpgradeFrom(ctx context.Context, opts *bind.CallOptions, req *UpgradeFromRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("permissionedresolver: canUpgradeFrom: %w", err)
	}

	calldata, err := EncodeCanUpgradeFrom(req.Previous)
	if err != nil {
		return false, fmt.Errorf("permissionedresolver: canUpgradeFrom: %w", err)
	}

	raw, err := bind.Call(ctx, p.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("permissionedresolver: canUpgradeFrom: %w", MapRevertError(err))
	}

	return DecodeBool(raw)
}

// ProxiableUUID returns the ERC-1822 slot, which reverts through a proxy; ask the implementation.
func (p *PermissionedResolver) ProxiableUUID(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("permissionedresolver: proxiableUUID: %w", err)
	}

	calldata := erc1967.EncodeProxiableUUID()

	raw, err := bind.Call(ctx, p.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("permissionedresolver: proxiableUUID: %w", MapRevertError(err))
	}

	return erc1967.DecodeProxiableUUID(raw)
}

// UpgradeInterfaceVersion returns UPGRADE_INTERFACE_VERSION.
func (p *PermissionedResolver) UpgradeInterfaceVersion(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (string, error) {
	if err := req.Validate(); err != nil {
		return "", fmt.Errorf("permissionedresolver: upgradeInterfaceVersion: %w", err)
	}

	calldata := erc1967.EncodeUpgradeInterfaceVersion()

	raw, err := bind.Call(ctx, p.c, opts, req.Contract, calldata)
	if err != nil {
		return "", fmt.Errorf("permissionedresolver: upgradeInterfaceVersion: %w", MapRevertError(err))
	}

	return erc1967.DecodeUpgradeInterfaceVersion(raw)
}

// CallGrantSetterRoles simulates GrantSetterRoles with eth_call and reports whether any role would change.
func (p *PermissionedResolver) CallGrantSetterRoles(ctx context.Context, opts *bind.CallOptions, req *GrantSetterRolesRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("permissionedresolver: callGrantSetterRoles: %w", err)
	}

	calldata, err := EncodeGrantSetterRoles(req.Setter, req.Account)
	if err != nil {
		return false, fmt.Errorf("permissionedresolver: callGrantSetterRoles: %w", err)
	}

	raw, err := bind.Call(ctx, p.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("permissionedresolver: callGrantSetterRoles: %w", MapRevertError(err))
	}

	return DecodeBool(raw)
}

// CallMulticall simulates Multicall with eth_call and returns each call's return data.
func (p *PermissionedResolver) CallMulticall(ctx context.Context, opts *bind.CallOptions, req *MulticallRequest) ([][]byte, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("permissionedresolver: callMulticall: %w", err)
	}

	calldata, err := EncodeMulticall(req.Calls)
	if err != nil {
		return nil, fmt.Errorf("permissionedresolver: callMulticall: %w", err)
	}

	raw, err := bind.Call(ctx, p.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("permissionedresolver: callMulticall: %w", MapRevertError(err))
	}

	return DecodeMulticall(raw)
}

// Initialize runs initialize on a proxy deployed without it; it reverts once initialized and its calls no-op if sent from the proxy constructor.
func (p *PermissionedResolver) Initialize(ctx context.Context, opts *bind.TransactOptions, req *InitializeRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("permissionedresolver: initialize: %w", err)
	}

	calldata, err := EncodeInitialize(req.Grants, req.Calls)
	if err != nil {
		return nil, nil, fmt.Errorf("permissionedresolver: initialize: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, p.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("permissionedresolver: initialize: %w", MapRevertError(err))
	}

	return signed, hash, nil
}

// SetABI stores req.Data as req.Name's ABI of req.ContentType; the sender needs ROLE_SET_ABI on root or that content type.
func (p *PermissionedResolver) SetABI(ctx context.Context, opts *bind.TransactOptions, req *SetABIRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("permissionedresolver: setABI: %w", err)
	}

	calldata, err := EncodeSetABI(req.Name, req.ContentType, req.Data)
	if err != nil {
		return nil, nil, fmt.Errorf("permissionedresolver: setABI: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, p.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("permissionedresolver: setABI: %w", MapRevertError(err))
	}

	return signed, hash, nil
}

// SetAddress stores req.Name's req.CoinType address; the sender needs ROLE_SET_ADDRESS on root or that coin type.
func (p *PermissionedResolver) SetAddress(ctx context.Context, opts *bind.TransactOptions, req *SetAddressRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("permissionedresolver: setAddress: %w", err)
	}

	calldata, err := EncodeSetAddress(req.Name, req.CoinType, req.Address)
	if err != nil {
		return nil, nil, fmt.Errorf("permissionedresolver: setAddress: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, p.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("permissionedresolver: setAddress: %w", MapRevertError(err))
	}

	return signed, hash, nil
}

// SetContenthash stores req.Name's contenthash; the sender needs the root ROLE_SET_CONTENTHASH.
func (p *PermissionedResolver) SetContenthash(ctx context.Context, opts *bind.TransactOptions, req *SetContenthashRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("permissionedresolver: setContenthash: %w", err)
	}

	calldata, err := EncodeSetContenthash(req.Name, req.Hash)
	if err != nil {
		return nil, nil, fmt.Errorf("permissionedresolver: setContenthash: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, p.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("permissionedresolver: setContenthash: %w", MapRevertError(err))
	}

	return signed, hash, nil
}

// SetData stores req.Name's req.Key data record; the sender needs ROLE_SET_DATA on root or that key.
func (p *PermissionedResolver) SetData(ctx context.Context, opts *bind.TransactOptions, req *SetDataRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("permissionedresolver: setData: %w", err)
	}

	calldata, err := EncodeSetData(req.Name, req.Key, req.Value)
	if err != nil {
		return nil, nil, fmt.Errorf("permissionedresolver: setData: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, p.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("permissionedresolver: setData: %w", MapRevertError(err))
	}

	return signed, hash, nil
}

// SetInterface stores req.Name's req.InterfaceID implementer; the sender needs ROLE_SET_INTERFACE on root or that interface.
func (p *PermissionedResolver) SetInterface(ctx context.Context, opts *bind.TransactOptions, req *SetInterfaceRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("permissionedresolver: setInterface: %w", err)
	}

	calldata, err := EncodeSetInterface(req.Name, req.InterfaceID, req.Implementer)
	if err != nil {
		return nil, nil, fmt.Errorf("permissionedresolver: setInterface: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, p.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("permissionedresolver: setInterface: %w", MapRevertError(err))
	}

	return signed, hash, nil
}

// SetName stores req.PrimaryName as req.Name's name record; the sender needs the root ROLE_SET_NAME.
func (p *PermissionedResolver) SetName(ctx context.Context, opts *bind.TransactOptions, req *SetNameRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("permissionedresolver: setName: %w", err)
	}

	calldata, err := EncodeSetName(req.Name, req.PrimaryName)
	if err != nil {
		return nil, nil, fmt.Errorf("permissionedresolver: setName: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, p.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("permissionedresolver: setName: %w", MapRevertError(err))
	}

	return signed, hash, nil
}

// SetText stores req.Name's req.Key text record; the sender needs ROLE_SET_TEXT on root or that key.
func (p *PermissionedResolver) SetText(ctx context.Context, opts *bind.TransactOptions, req *SetTextRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("permissionedresolver: setText: %w", err)
	}

	calldata, err := EncodeSetText(req.Name, req.Key, req.Value)
	if err != nil {
		return nil, nil, fmt.Errorf("permissionedresolver: setText: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, p.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("permissionedresolver: setText: %w", MapRevertError(err))
	}

	return signed, hash, nil
}

// LinkToNode points req.Name at the record req.Node uses; the sender needs the root ROLE_LINK.
func (p *PermissionedResolver) LinkToNode(ctx context.Context, opts *bind.TransactOptions, req *LinkToNodeRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("permissionedresolver: linkToNode: %w", err)
	}

	calldata, err := EncodeLinkToNode(req.Name, req.Node)
	if err != nil {
		return nil, nil, fmt.Errorf("permissionedresolver: linkToNode: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, p.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("permissionedresolver: linkToNode: %w", MapRevertError(err))
	}

	return signed, hash, nil
}

// LinkToRecord points req.Name at record req.RecordID, or unlinks it with 0; the sender needs the root ROLE_LINK.
func (p *PermissionedResolver) LinkToRecord(ctx context.Context, opts *bind.TransactOptions, req *LinkToRecordRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("permissionedresolver: linkToRecord: %w", err)
	}

	calldata, err := EncodeLinkToRecord(req.Name, req.RecordID)
	if err != nil {
		return nil, nil, fmt.Errorf("permissionedresolver: linkToRecord: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, p.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("permissionedresolver: linkToRecord: %w", MapRevertError(err))
	}

	return signed, hash, nil
}

// GrantSetterRoles grants req.Account the setter's role scoped to its argument, like one text key; the sender needs the matching admin role.
func (p *PermissionedResolver) GrantSetterRoles(ctx context.Context, opts *bind.TransactOptions, req *GrantSetterRolesRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("permissionedresolver: grantSetterRoles: %w", err)
	}

	calldata, err := EncodeGrantSetterRoles(req.Setter, req.Account)
	if err != nil {
		return nil, nil, fmt.Errorf("permissionedresolver: grantSetterRoles: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, p.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("permissionedresolver: grantSetterRoles: %w", MapRevertError(err))
	}

	return signed, hash, nil
}

// Multicall runs req.Calls on the resolver in one transaction; the first revert aborts all.
func (p *PermissionedResolver) Multicall(ctx context.Context, opts *bind.TransactOptions, req *MulticallRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("permissionedresolver: multicall: %w", err)
	}

	calldata, err := EncodeMulticall(req.Calls)
	if err != nil {
		return nil, nil, fmt.Errorf("permissionedresolver: multicall: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, p.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("permissionedresolver: multicall: %w", MapRevertError(err))
	}

	return signed, hash, nil
}

// MulticallWithNodeCheck runs req.Calls like Multicall; the resolver does not check req.Node.
func (p *PermissionedResolver) MulticallWithNodeCheck(ctx context.Context, opts *bind.TransactOptions, req *MulticallWithNodeCheckRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("permissionedresolver: multicallWithNodeCheck: %w", err)
	}

	calldata, err := EncodeMulticallWithNodeCheck(req.Node, req.Calls)
	if err != nil {
		return nil, nil, fmt.Errorf("permissionedresolver: multicallWithNodeCheck: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, p.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("permissionedresolver: multicallWithNodeCheck: %w", MapRevertError(err))
	}

	return signed, hash, nil
}

// UpgradeToAndCall upgrades the req.Proxy resolver to req.Implementation; the sender needs the root ROLE_UPGRADE.
func (p *PermissionedResolver) UpgradeToAndCall(ctx context.Context, opts *bind.TransactOptions, req *erc1967.UpgradeToAndCallRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("permissionedresolver: upgradeToAndCall: %w", err)
	}

	calldata, err := erc1967.EncodeUpgradeToAndCall(req.Implementation, req.Data)
	if err != nil {
		return nil, nil, fmt.Errorf("permissionedresolver: upgradeToAndCall: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, p.c, opts, req.Proxy, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("permissionedresolver: upgradeToAndCall: %w", MapRevertError(err))
	}

	return signed, hash, nil
}

func (p *PermissionedResolver) resolve(ctx context.Context, opts *bind.CallOptions, contract *types.Address, name, data []byte) ([]byte, error) {
	calldata, err := EncodeResolve(name, data)
	if err != nil {
		return nil, err
	}
	raw, err := bind.Call(ctx, p.c, opts, contract, calldata)
	if err != nil {
		return nil, MapRevertError(err)
	}
	return DecodeResolve(raw)
}
