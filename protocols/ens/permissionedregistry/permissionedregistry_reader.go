package permissionedregistry

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IPermissionedRegistryReader = (*PermissionedRegistryReader)(nil)

// IPermissionedRegistryReader is the read surface of IPermissionedRegistry.
type IPermissionedRegistryReader interface {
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
}

// PermissionedRegistryReader implements IPermissionedRegistryReader over a Client.
type PermissionedRegistryReader struct {
	c rpc.Client
}

// NewPermissionedRegistryReader returns a PermissionedRegistryReader calling contracts via c.
func NewPermissionedRegistryReader(c rpc.Client) *PermissionedRegistryReader {
	return &PermissionedRegistryReader{
		c: c,
	}
}

// GetSubregistry returns req.Label's child registry, the zero address once the name has expired.
func (r *PermissionedRegistryReader) GetSubregistry(ctx context.Context, opts *bind.CallOptions, req *LabelRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("permissionedregistry: getSubregistry: %w", err)
	}

	calldata, err := EncodeGetSubregistry(req.Label)
	if err != nil {
		return nil, fmt.Errorf("permissionedregistry: getSubregistry: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("permissionedregistry: getSubregistry: %w", MapRevertError(err))
	}

	return DecodeAddress(raw)
}

// GetResolver returns req.Label's resolver, the zero address once the name has expired.
func (r *PermissionedRegistryReader) GetResolver(ctx context.Context, opts *bind.CallOptions, req *LabelRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("permissionedregistry: getResolver: %w", err)
	}

	calldata, err := EncodeGetResolver(req.Label)
	if err != nil {
		return nil, fmt.Errorf("permissionedregistry: getResolver: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("permissionedregistry: getResolver: %w", MapRevertError(err))
	}

	return DecodeAddress(raw)
}

// GetParent returns the parent registry and this registry's label in it.
func (r *PermissionedRegistryReader) GetParent(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*Parent, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("permissionedregistry: getParent: %w", err)
	}

	calldata := EncodeGetParent()

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("permissionedregistry: getParent: %w", MapRevertError(err))
	}

	return DecodeGetParent(raw)
}

// FindExpiry returns req.Label's expiry, 0 if it was never registered.
func (r *PermissionedRegistryReader) FindExpiry(ctx context.Context, opts *bind.CallOptions, req *LabelRequest) (uint64, error) {
	if err := req.Validate(); err != nil {
		return 0, fmt.Errorf("permissionedregistry: findExpiry: %w", err)
	}

	calldata, err := EncodeFindExpiry(req.Label)
	if err != nil {
		return 0, fmt.Errorf("permissionedregistry: findExpiry: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return 0, fmt.Errorf("permissionedregistry: findExpiry: %w", MapRevertError(err))
	}

	return DecodeUint64(raw)
}

// FindOwner returns req.Label's owner, the zero address if expired or reserved.
func (r *PermissionedRegistryReader) FindOwner(ctx context.Context, opts *bind.CallOptions, req *LabelRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("permissionedregistry: findOwner: %w", err)
	}

	calldata, err := EncodeFindOwner(req.Label)
	if err != nil {
		return nil, fmt.Errorf("permissionedregistry: findOwner: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("permissionedregistry: findOwner: %w", MapRevertError(err))
	}

	return DecodeAddress(raw)
}

// FindTokenID returns req.Label's current token id.
func (r *PermissionedRegistryReader) FindTokenID(ctx context.Context, opts *bind.CallOptions, req *LabelRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("permissionedregistry: findTokenID: %w", err)
	}

	calldata, err := EncodeFindTokenID(req.Label)
	if err != nil {
		return nil, fmt.Errorf("permissionedregistry: findTokenID: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("permissionedregistry: findTokenID: %w", MapRevertError(err))
	}

	return DecodeUint256(raw)
}

// GetExpiry returns the expiry of req.ID, any label id, token id or resource of the name.
func (r *PermissionedRegistryReader) GetExpiry(ctx context.Context, opts *bind.CallOptions, req *IDRequest) (uint64, error) {
	if err := req.Validate(); err != nil {
		return 0, fmt.Errorf("permissionedregistry: getExpiry: %w", err)
	}

	calldata, err := EncodeGetExpiry(req.ID)
	if err != nil {
		return 0, fmt.Errorf("permissionedregistry: getExpiry: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return 0, fmt.Errorf("permissionedregistry: getExpiry: %w", MapRevertError(err))
	}

	return DecodeUint64(raw)
}

// GetResource returns the EAC resource of req.ID, which is stable across token regenerations and changes once the name expires.
func (r *PermissionedRegistryReader) GetResource(ctx context.Context, opts *bind.CallOptions, req *IDRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("permissionedregistry: getResource: %w", err)
	}

	calldata, err := EncodeGetResource(req.ID)
	if err != nil {
		return nil, fmt.Errorf("permissionedregistry: getResource: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("permissionedregistry: getResource: %w", MapRevertError(err))
	}

	return DecodeUint256(raw)
}

// GetTokenID returns the current token id of req.ID.
func (r *PermissionedRegistryReader) GetTokenID(ctx context.Context, opts *bind.CallOptions, req *IDRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("permissionedregistry: getTokenID: %w", err)
	}

	calldata, err := EncodeGetTokenID(req.ID)
	if err != nil {
		return nil, fmt.Errorf("permissionedregistry: getTokenID: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("permissionedregistry: getTokenID: %w", MapRevertError(err))
	}

	return DecodeUint256(raw)
}

// GetOwner returns the owner of req.ID, the zero address if expired or reserved.
func (r *PermissionedRegistryReader) GetOwner(ctx context.Context, opts *bind.CallOptions, req *IDRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("permissionedregistry: getOwner: %w", err)
	}

	calldata, err := EncodeGetOwner(req.ID)
	if err != nil {
		return nil, fmt.Errorf("permissionedregistry: getOwner: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("permissionedregistry: getOwner: %w", MapRevertError(err))
	}

	return DecodeAddress(raw)
}

// GetStatus returns whether req.ID is AVAILABLE, RESERVED or REGISTERED.
func (r *PermissionedRegistryReader) GetStatus(ctx context.Context, opts *bind.CallOptions, req *IDRequest) (Status, error) {
	if err := req.Validate(); err != nil {
		return 0, fmt.Errorf("permissionedregistry: getStatus: %w", err)
	}

	calldata, err := EncodeGetStatus(req.ID)
	if err != nil {
		return 0, fmt.Errorf("permissionedregistry: getStatus: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return 0, fmt.Errorf("permissionedregistry: getStatus: %w", MapRevertError(err))
	}

	return DecodeGetStatus(raw)
}

// GetState returns the status, expiry, latest owner, token id and resource of req.ID in one call.
func (r *PermissionedRegistryReader) GetState(ctx context.Context, opts *bind.CallOptions, req *IDRequest) (*State, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("permissionedregistry: getState: %w", err)
	}

	calldata, err := EncodeGetState(req.ID)
	if err != nil {
		return nil, fmt.Errorf("permissionedregistry: getState: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("permissionedregistry: getState: %w", MapRevertError(err))
	}

	return DecodeGetState(raw)
}

// LatestOwnerOf returns the holder of token req.ID even if the name has expired.
func (r *PermissionedRegistryReader) LatestOwnerOf(ctx context.Context, opts *bind.CallOptions, req *IDRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("permissionedregistry: latestOwnerOf: %w", err)
	}

	calldata, err := EncodeLatestOwnerOf(req.ID)
	if err != nil {
		return nil, fmt.Errorf("permissionedregistry: latestOwnerOf: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("permissionedregistry: latestOwnerOf: %w", MapRevertError(err))
	}

	return DecodeAddress(raw)
}

// OwnerOf returns the holder of token req.ID, the zero address if the id is stale or the name has expired.
func (r *PermissionedRegistryReader) OwnerOf(ctx context.Context, opts *bind.CallOptions, req *IDRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("permissionedregistry: ownerOf: %w", err)
	}

	calldata, err := EncodeOwnerOf(req.ID)
	if err != nil {
		return nil, fmt.Errorf("permissionedregistry: ownerOf: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("permissionedregistry: ownerOf: %w", MapRevertError(err))
	}

	return DecodeAddress(raw)
}

// GetURI returns the token metadata URI and its optional renderer.
func (r *PermissionedRegistryReader) GetURI(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*URIConfig, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("permissionedregistry: getURI: %w", err)
	}

	calldata := EncodeGetURI()

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("permissionedregistry: getURI: %w", MapRevertError(err))
	}

	return DecodeGetURI(raw)
}

// IsEmancipated reports whether no root account holds a role that overrides token owners, which safe transfers require.
func (r *PermissionedRegistryReader) IsEmancipated(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("permissionedregistry: isEmancipated: %w", err)
	}

	calldata := EncodeIsEmancipated()

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("permissionedregistry: isEmancipated: %w", MapRevertError(err))
	}

	return DecodeBool(raw)
}

// IsContractNamer reports whether req.Namer holds the root ROLE_CAN_NAME.
func (r *PermissionedRegistryReader) IsContractNamer(ctx context.Context, opts *bind.CallOptions, req *NamerRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("permissionedregistry: isContractNamer: %w", err)
	}

	calldata, err := EncodeIsContractNamer(req.Namer)
	if err != nil {
		return false, fmt.Errorf("permissionedregistry: isContractNamer: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("permissionedregistry: isContractNamer: %w", MapRevertError(err))
	}

	return DecodeBool(raw)
}

// LabelStore returns LABEL_STORE, where register records every label.
func (r *PermissionedRegistryReader) LabelStore(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("permissionedregistry: labelStore: %w", err)
	}

	calldata := EncodeLabelStore()

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("permissionedregistry: labelStore: %w", MapRevertError(err))
	}

	return DecodeAddress(raw)
}

// CallRegister simulates Register with eth_call and returns the token id it would mint.
func (r *PermissionedRegistryReader) CallRegister(ctx context.Context, opts *bind.CallOptions, req *RegisterRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("permissionedregistry: callRegister: %w", err)
	}

	calldata, err := EncodeRegister(req.Label, req.Owner, req.Registry, req.Resolver, req.RoleBitmap, req.Expiry)
	if err != nil {
		return nil, fmt.Errorf("permissionedregistry: callRegister: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("permissionedregistry: callRegister: %w", MapRevertError(err))
	}

	return DecodeUint256(raw)
}
