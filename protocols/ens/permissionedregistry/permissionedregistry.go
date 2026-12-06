// Package permissionedregistry is a client for ENSv2's PermissionedRegistry: an ERC-1155 registry of labels whose token owners and root accounts act through EnhancedAccessControl roles.
package permissionedregistry

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/protocols/ens/enhancedaccesscontrol"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc1155"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
)

// IPermissionedRegistry mirrors IPermissionedRegistry with its IStandardRegistry, ERC-1155, IEnhancedAccessControl, IUnsafeTransferable and IContractNamer parents.
type IPermissionedRegistry interface {
	erc1155.IERC1155MetadataURI
	enhancedaccesscontrol.IEnhancedAccessControl

	GetSubregistry(ctx context.Context, opts *bind.CallOptions, req *LabelRequest) (*types.Address, error)
	GetResolver(ctx context.Context, opts *bind.CallOptions, req *LabelRequest) (*types.Address, error)
	GetParent(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*Parent, error)
	FindExpiry(ctx context.Context, opts *bind.CallOptions, req *LabelRequest) (uint64, error)
	FindOwner(ctx context.Context, opts *bind.CallOptions, req *LabelRequest) (*types.Address, error)
	FindTokenID(ctx context.Context, opts *bind.CallOptions, req *LabelRequest) (*big.Int, error)
	GetExpiry(ctx context.Context, opts *bind.CallOptions, req *IDRequest) (uint64, error)
	GetResource(ctx context.Context, opts *bind.CallOptions, req *IDRequest) (*big.Int, error)
	GetTokenID(ctx context.Context, opts *bind.CallOptions, req *IDRequest) (*big.Int, error)
	GetOwner(ctx context.Context, opts *bind.CallOptions, req *IDRequest) (*types.Address, error)
	GetStatus(ctx context.Context, opts *bind.CallOptions, req *IDRequest) (Status, error)
	GetState(ctx context.Context, opts *bind.CallOptions, req *IDRequest) (*State, error)
	LatestOwnerOf(ctx context.Context, opts *bind.CallOptions, req *IDRequest) (*types.Address, error)
	OwnerOf(ctx context.Context, opts *bind.CallOptions, req *IDRequest) (*types.Address, error)
	GetURI(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*URIConfig, error)
	IsEmancipated(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (bool, error)
	IsContractNamer(ctx context.Context, opts *bind.CallOptions, req *NamerRequest) (bool, error)
	LabelStore(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Address, error)
	CallRegister(ctx context.Context, opts *bind.CallOptions, req *RegisterRequest) (*big.Int, error)

	Register(ctx context.Context, opts *bind.TransactOptions, req *RegisterRequest) (core.Transaction, *types.Hash, error)
	Renew(ctx context.Context, opts *bind.TransactOptions, req *RenewRequest) (core.Transaction, *types.Hash, error)
	Unregister(ctx context.Context, opts *bind.TransactOptions, req *IDRequest) (core.Transaction, *types.Hash, error)
	SetSubregistry(ctx context.Context, opts *bind.TransactOptions, req *SetSubregistryRequest) (core.Transaction, *types.Hash, error)
	SetResolver(ctx context.Context, opts *bind.TransactOptions, req *SetResolverRequest) (core.Transaction, *types.Hash, error)
	SetParent(ctx context.Context, opts *bind.TransactOptions, req *SetParentRequest) (core.Transaction, *types.Hash, error)
	SetURI(ctx context.Context, opts *bind.TransactOptions, req *SetURIRequest) (core.Transaction, *types.Hash, error)
	UnsafeTransfer(ctx context.Context, opts *bind.TransactOptions, req *UnsafeTransferRequest) (core.Transaction, *types.Hash, error)
	UnsafeBatchTransfer(ctx context.Context, opts *bind.TransactOptions, req *UnsafeBatchTransferRequest) (core.Transaction, *types.Hash, error)
	SafeTransferFrom(ctx context.Context, opts *bind.TransactOptions, req *erc1155.SafeTransferFromRequest) (core.Transaction, *types.Hash, error)
	SafeBatchTransferFrom(ctx context.Context, opts *bind.TransactOptions, req *erc1155.SafeBatchTransferFromRequest) (core.Transaction, *types.Hash, error)
}

var _ IPermissionedRegistry = (*PermissionedRegistry)(nil)

// PermissionedRegistry calls any PermissionedRegistry deployment over a Client; it holds no contract address.
type PermissionedRegistry struct {
	*erc165.ERC165
	*erc1155.ERC1155
	*enhancedaccesscontrol.EnhancedAccessControl

	c rpc.Client
}

// New returns a PermissionedRegistry calling deployments via cli.
func New(cli rpc.Client) *PermissionedRegistry {
	return &PermissionedRegistry{
		ERC165:                erc165.New(cli),
		ERC1155:               erc1155.New(cli),
		EnhancedAccessControl: enhancedaccesscontrol.New(cli),
		c:                     cli,
	}
}

// GetSubregistry returns req.Label's child registry, the zero address once the name has expired.
func (p *PermissionedRegistry) GetSubregistry(ctx context.Context, opts *bind.CallOptions, req *LabelRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("permissionedregistry: getSubregistry: %w", err)
	}

	calldata, err := EncodeGetSubregistry(req.Label)
	if err != nil {
		return nil, fmt.Errorf("permissionedregistry: getSubregistry: %w", err)
	}

	raw, err := bind.Call(ctx, p.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("permissionedregistry: getSubregistry: %w", MapRevertError(err))
	}

	return DecodeAddress(raw)
}

// GetResolver returns req.Label's resolver, the zero address once the name has expired.
func (p *PermissionedRegistry) GetResolver(ctx context.Context, opts *bind.CallOptions, req *LabelRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("permissionedregistry: getResolver: %w", err)
	}

	calldata, err := EncodeGetResolver(req.Label)
	if err != nil {
		return nil, fmt.Errorf("permissionedregistry: getResolver: %w", err)
	}

	raw, err := bind.Call(ctx, p.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("permissionedregistry: getResolver: %w", MapRevertError(err))
	}

	return DecodeAddress(raw)
}

// GetParent returns the parent registry and this registry's label in it.
func (p *PermissionedRegistry) GetParent(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*Parent, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("permissionedregistry: getParent: %w", err)
	}

	calldata := EncodeGetParent()

	raw, err := bind.Call(ctx, p.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("permissionedregistry: getParent: %w", MapRevertError(err))
	}

	return DecodeGetParent(raw)
}

// FindExpiry returns req.Label's expiry, 0 if it was never registered.
func (p *PermissionedRegistry) FindExpiry(ctx context.Context, opts *bind.CallOptions, req *LabelRequest) (uint64, error) {
	if err := req.Validate(); err != nil {
		return 0, fmt.Errorf("permissionedregistry: findExpiry: %w", err)
	}

	calldata, err := EncodeFindExpiry(req.Label)
	if err != nil {
		return 0, fmt.Errorf("permissionedregistry: findExpiry: %w", err)
	}

	raw, err := bind.Call(ctx, p.c, opts, req.Contract, calldata)
	if err != nil {
		return 0, fmt.Errorf("permissionedregistry: findExpiry: %w", MapRevertError(err))
	}

	return DecodeUint64(raw)
}

// FindOwner returns req.Label's owner, the zero address if expired or reserved.
func (p *PermissionedRegistry) FindOwner(ctx context.Context, opts *bind.CallOptions, req *LabelRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("permissionedregistry: findOwner: %w", err)
	}

	calldata, err := EncodeFindOwner(req.Label)
	if err != nil {
		return nil, fmt.Errorf("permissionedregistry: findOwner: %w", err)
	}

	raw, err := bind.Call(ctx, p.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("permissionedregistry: findOwner: %w", MapRevertError(err))
	}

	return DecodeAddress(raw)
}

// FindTokenID returns req.Label's current token id.
func (p *PermissionedRegistry) FindTokenID(ctx context.Context, opts *bind.CallOptions, req *LabelRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("permissionedregistry: findTokenID: %w", err)
	}

	calldata, err := EncodeFindTokenID(req.Label)
	if err != nil {
		return nil, fmt.Errorf("permissionedregistry: findTokenID: %w", err)
	}

	raw, err := bind.Call(ctx, p.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("permissionedregistry: findTokenID: %w", MapRevertError(err))
	}

	return DecodeUint256(raw)
}

// GetExpiry returns the expiry of req.ID, any label id, token id or resource of the name.
func (p *PermissionedRegistry) GetExpiry(ctx context.Context, opts *bind.CallOptions, req *IDRequest) (uint64, error) {
	if err := req.Validate(); err != nil {
		return 0, fmt.Errorf("permissionedregistry: getExpiry: %w", err)
	}

	calldata, err := EncodeGetExpiry(req.ID)
	if err != nil {
		return 0, fmt.Errorf("permissionedregistry: getExpiry: %w", err)
	}

	raw, err := bind.Call(ctx, p.c, opts, req.Contract, calldata)
	if err != nil {
		return 0, fmt.Errorf("permissionedregistry: getExpiry: %w", MapRevertError(err))
	}

	return DecodeUint64(raw)
}

// GetResource returns the EAC resource of req.ID; it is stable across token regenerations and changes once the name expires.
func (p *PermissionedRegistry) GetResource(ctx context.Context, opts *bind.CallOptions, req *IDRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("permissionedregistry: getResource: %w", err)
	}

	calldata, err := EncodeGetResource(req.ID)
	if err != nil {
		return nil, fmt.Errorf("permissionedregistry: getResource: %w", err)
	}

	raw, err := bind.Call(ctx, p.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("permissionedregistry: getResource: %w", MapRevertError(err))
	}

	return DecodeUint256(raw)
}

// GetTokenID returns the current token id of req.ID.
func (p *PermissionedRegistry) GetTokenID(ctx context.Context, opts *bind.CallOptions, req *IDRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("permissionedregistry: getTokenID: %w", err)
	}

	calldata, err := EncodeGetTokenID(req.ID)
	if err != nil {
		return nil, fmt.Errorf("permissionedregistry: getTokenID: %w", err)
	}

	raw, err := bind.Call(ctx, p.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("permissionedregistry: getTokenID: %w", MapRevertError(err))
	}

	return DecodeUint256(raw)
}

// GetOwner returns the owner of req.ID, the zero address if expired or reserved.
func (p *PermissionedRegistry) GetOwner(ctx context.Context, opts *bind.CallOptions, req *IDRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("permissionedregistry: getOwner: %w", err)
	}

	calldata, err := EncodeGetOwner(req.ID)
	if err != nil {
		return nil, fmt.Errorf("permissionedregistry: getOwner: %w", err)
	}

	raw, err := bind.Call(ctx, p.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("permissionedregistry: getOwner: %w", MapRevertError(err))
	}

	return DecodeAddress(raw)
}

// GetStatus returns whether req.ID is AVAILABLE, RESERVED or REGISTERED.
func (p *PermissionedRegistry) GetStatus(ctx context.Context, opts *bind.CallOptions, req *IDRequest) (Status, error) {
	if err := req.Validate(); err != nil {
		return 0, fmt.Errorf("permissionedregistry: getStatus: %w", err)
	}

	calldata, err := EncodeGetStatus(req.ID)
	if err != nil {
		return 0, fmt.Errorf("permissionedregistry: getStatus: %w", err)
	}

	raw, err := bind.Call(ctx, p.c, opts, req.Contract, calldata)
	if err != nil {
		return 0, fmt.Errorf("permissionedregistry: getStatus: %w", MapRevertError(err))
	}

	return DecodeGetStatus(raw)
}

// GetState returns the status, expiry, latest owner, token id and resource of req.ID in one call.
func (p *PermissionedRegistry) GetState(ctx context.Context, opts *bind.CallOptions, req *IDRequest) (*State, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("permissionedregistry: getState: %w", err)
	}

	calldata, err := EncodeGetState(req.ID)
	if err != nil {
		return nil, fmt.Errorf("permissionedregistry: getState: %w", err)
	}

	raw, err := bind.Call(ctx, p.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("permissionedregistry: getState: %w", MapRevertError(err))
	}

	return DecodeGetState(raw)
}

// LatestOwnerOf returns the holder of token req.ID even if the name has expired.
func (p *PermissionedRegistry) LatestOwnerOf(ctx context.Context, opts *bind.CallOptions, req *IDRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("permissionedregistry: latestOwnerOf: %w", err)
	}

	calldata, err := EncodeLatestOwnerOf(req.ID)
	if err != nil {
		return nil, fmt.Errorf("permissionedregistry: latestOwnerOf: %w", err)
	}

	raw, err := bind.Call(ctx, p.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("permissionedregistry: latestOwnerOf: %w", MapRevertError(err))
	}

	return DecodeAddress(raw)
}

// OwnerOf returns the holder of token req.ID, the zero address if the id is stale or the name has expired.
func (p *PermissionedRegistry) OwnerOf(ctx context.Context, opts *bind.CallOptions, req *IDRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("permissionedregistry: ownerOf: %w", err)
	}

	calldata, err := EncodeOwnerOf(req.ID)
	if err != nil {
		return nil, fmt.Errorf("permissionedregistry: ownerOf: %w", err)
	}

	raw, err := bind.Call(ctx, p.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("permissionedregistry: ownerOf: %w", MapRevertError(err))
	}

	return DecodeAddress(raw)
}

// GetURI returns the token metadata URI and its optional renderer.
func (p *PermissionedRegistry) GetURI(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*URIConfig, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("permissionedregistry: getURI: %w", err)
	}

	calldata := EncodeGetURI()

	raw, err := bind.Call(ctx, p.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("permissionedregistry: getURI: %w", MapRevertError(err))
	}

	return DecodeGetURI(raw)
}

// IsEmancipated reports whether no root account holds a role that overrides token owners, which safe transfers require.
func (p *PermissionedRegistry) IsEmancipated(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("permissionedregistry: isEmancipated: %w", err)
	}

	calldata := EncodeIsEmancipated()

	raw, err := bind.Call(ctx, p.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("permissionedregistry: isEmancipated: %w", MapRevertError(err))
	}

	return DecodeBool(raw)
}

// IsContractNamer reports whether req.Namer holds the root ROLE_CAN_NAME.
func (p *PermissionedRegistry) IsContractNamer(ctx context.Context, opts *bind.CallOptions, req *NamerRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("permissionedregistry: isContractNamer: %w", err)
	}

	calldata, err := EncodeIsContractNamer(req.Namer)
	if err != nil {
		return false, fmt.Errorf("permissionedregistry: isContractNamer: %w", err)
	}

	raw, err := bind.Call(ctx, p.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("permissionedregistry: isContractNamer: %w", MapRevertError(err))
	}

	return DecodeBool(raw)
}

// LabelStore returns LABEL_STORE, where register records every label.
func (p *PermissionedRegistry) LabelStore(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("permissionedregistry: labelStore: %w", err)
	}

	calldata := EncodeLabelStore()

	raw, err := bind.Call(ctx, p.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("permissionedregistry: labelStore: %w", MapRevertError(err))
	}

	return DecodeAddress(raw)
}

// CallRegister simulates Register with eth_call and returns the token id it would mint.
func (p *PermissionedRegistry) CallRegister(ctx context.Context, opts *bind.CallOptions, req *RegisterRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("permissionedregistry: callRegister: %w", err)
	}

	calldata, err := EncodeRegister(req.Label, req.Owner, req.Registry, req.Resolver, req.RoleBitmap, req.Expiry)
	if err != nil {
		return nil, fmt.Errorf("permissionedregistry: callRegister: %w", err)
	}

	raw, err := bind.Call(ctx, p.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("permissionedregistry: callRegister: %w", MapRevertError(err))
	}

	return DecodeUint256(raw)
}

// Register registers req.Label to req.Owner with req.RoleBitmap on its token, or reserves it when req.Owner is the zero address; the sender needs the root ROLE_REGISTRAR.
func (p *PermissionedRegistry) Register(ctx context.Context, opts *bind.TransactOptions, req *RegisterRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("permissionedregistry: register: %w", err)
	}

	calldata, err := EncodeRegister(req.Label, req.Owner, req.Registry, req.Resolver, req.RoleBitmap, req.Expiry)
	if err != nil {
		return nil, nil, fmt.Errorf("permissionedregistry: register: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, p.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("permissionedregistry: register: %w", MapRevertError(err))
	}

	return signed, hash, nil
}

// Renew moves req.ID's expiry to req.NewExpiry; the sender needs ROLE_RENEW.
func (p *PermissionedRegistry) Renew(ctx context.Context, opts *bind.TransactOptions, req *RenewRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("permissionedregistry: renew: %w", err)
	}

	calldata, err := EncodeRenew(req.ID, req.NewExpiry)
	if err != nil {
		return nil, nil, fmt.Errorf("permissionedregistry: renew: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, p.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("permissionedregistry: renew: %w", MapRevertError(err))
	}

	return signed, hash, nil
}

// Unregister burns req.ID's token and expires the name now; the sender needs ROLE_UNREGISTER.
func (p *PermissionedRegistry) Unregister(ctx context.Context, opts *bind.TransactOptions, req *IDRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("permissionedregistry: unregister: %w", err)
	}

	calldata, err := EncodeUnregister(req.ID)
	if err != nil {
		return nil, nil, fmt.Errorf("permissionedregistry: unregister: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, p.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("permissionedregistry: unregister: %w", MapRevertError(err))
	}

	return signed, hash, nil
}

// SetSubregistry points req.ID at child registry req.Registry; the sender needs ROLE_SET_SUBREGISTRY.
func (p *PermissionedRegistry) SetSubregistry(ctx context.Context, opts *bind.TransactOptions, req *SetSubregistryRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("permissionedregistry: setSubregistry: %w", err)
	}

	calldata, err := EncodeSetSubregistry(req.ID, req.Registry)
	if err != nil {
		return nil, nil, fmt.Errorf("permissionedregistry: setSubregistry: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, p.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("permissionedregistry: setSubregistry: %w", MapRevertError(err))
	}

	return signed, hash, nil
}

// SetResolver points req.ID at req.Resolver; the sender needs ROLE_SET_RESOLVER.
func (p *PermissionedRegistry) SetResolver(ctx context.Context, opts *bind.TransactOptions, req *SetResolverRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("permissionedregistry: setResolver: %w", err)
	}

	calldata, err := EncodeSetResolver(req.ID, req.Resolver)
	if err != nil {
		return nil, nil, fmt.Errorf("permissionedregistry: setResolver: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, p.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("permissionedregistry: setResolver: %w", MapRevertError(err))
	}

	return signed, hash, nil
}

// SetParent records the parent registry and this registry's label in it; the sender needs the root ROLE_SET_PARENT.
func (p *PermissionedRegistry) SetParent(ctx context.Context, opts *bind.TransactOptions, req *SetParentRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("permissionedregistry: setParent: %w", err)
	}

	calldata, err := EncodeSetParent(req.Parent, req.Label)
	if err != nil {
		return nil, nil, fmt.Errorf("permissionedregistry: setParent: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, p.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("permissionedregistry: setParent: %w", MapRevertError(err))
	}

	return signed, hash, nil
}

// SetURI sets the token metadata URI and renderer; the sender needs the root ROLE_SET_URI.
func (p *PermissionedRegistry) SetURI(ctx context.Context, opts *bind.TransactOptions, req *SetURIRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("permissionedregistry: setURI: %w", err)
	}

	calldata, err := EncodeSetURI(req.URI, req.Renderer)
	if err != nil {
		return nil, nil, fmt.Errorf("permissionedregistry: setURI: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, p.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("permissionedregistry: setURI: %w", MapRevertError(err))
	}

	return signed, hash, nil
}

// UnsafeTransfer moves token req.TokenID and its owner roles to req.To, skipping the emancipation and single-assignee checks of a safe transfer.
func (p *PermissionedRegistry) UnsafeTransfer(ctx context.Context, opts *bind.TransactOptions, req *UnsafeTransferRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("permissionedregistry: unsafeTransfer: %w", err)
	}

	calldata, err := EncodeUnsafeTransfer(req.To, req.TokenID, req.Data)
	if err != nil {
		return nil, nil, fmt.Errorf("permissionedregistry: unsafeTransfer: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, p.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("permissionedregistry: unsafeTransfer: %w", MapRevertError(err))
	}

	return signed, hash, nil
}

// UnsafeBatchTransfer moves tokens req.TokenIDs of one owner and their roles to req.To, as UnsafeTransfer does.
func (p *PermissionedRegistry) UnsafeBatchTransfer(ctx context.Context, opts *bind.TransactOptions, req *UnsafeBatchTransferRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("permissionedregistry: unsafeBatchTransfer: %w", err)
	}

	calldata, err := EncodeUnsafeBatchTransfer(req.To, req.TokenIDs, req.Data)
	if err != nil {
		return nil, nil, fmt.Errorf("permissionedregistry: unsafeBatchTransfer: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, p.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("permissionedregistry: unsafeBatchTransfer: %w", MapRevertError(err))
	}

	return signed, hash, nil
}

// SafeTransferFrom sends safeTransferFrom; it overrides the embedded ERC1155's to map the registry's transfer reverts.
func (p *PermissionedRegistry) SafeTransferFrom(ctx context.Context, opts *bind.TransactOptions, req *erc1155.SafeTransferFromRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("permissionedregistry: safeTransferFrom: %w", err)
	}

	calldata, err := erc1155.EncodeSafeTransferFrom(req.From, req.To, req.ID, req.Amount, req.Data)
	if err != nil {
		return nil, nil, fmt.Errorf("permissionedregistry: safeTransferFrom: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, p.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("permissionedregistry: safeTransferFrom: %w", MapRevertError(err))
	}

	return signed, hash, nil
}

// SafeBatchTransferFrom sends safeBatchTransferFrom; it overrides the embedded ERC1155's to map the registry's transfer reverts.
func (p *PermissionedRegistry) SafeBatchTransferFrom(ctx context.Context, opts *bind.TransactOptions, req *erc1155.SafeBatchTransferFromRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("permissionedregistry: safeBatchTransferFrom: %w", err)
	}

	calldata, err := erc1155.EncodeSafeBatchTransferFrom(req.From, req.To, req.IDs, req.Amounts, req.Data)
	if err != nil {
		return nil, nil, fmt.Errorf("permissionedregistry: safeBatchTransferFrom: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, p.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("permissionedregistry: safeBatchTransferFrom: %w", MapRevertError(err))
	}

	return signed, hash, nil
}
