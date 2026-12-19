package enhancedaccesscontrol

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IEnhancedAccessControlReader = (*EnhancedAccessControlReader)(nil)

// IEnhancedAccessControlReader is the read surface of IEnhancedAccessControl.
type IEnhancedAccessControlReader interface {
	RootResource(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*big.Int, error)
	Roles(ctx context.Context, opts *bind.CallOptions, req *AccountRequest) (*big.Int, error)
	RoleCount(ctx context.Context, opts *bind.CallOptions, req *ResourceRequest) (*big.Int, error)
	HasRootRoles(ctx context.Context, opts *bind.CallOptions, req *RootRolesRequest) (bool, error)
	HasRoles(ctx context.Context, opts *bind.CallOptions, req *RolesRequest) (bool, error)
	GetAssigneeCount(ctx context.Context, opts *bind.CallOptions, req *AssigneeRequest) (*AssigneeCount, error)
	HasAssignees(ctx context.Context, opts *bind.CallOptions, req *AssigneeRequest) (bool, error)
	IsOnlyAssignee(ctx context.Context, opts *bind.CallOptions, req *RolesRequest) (bool, error)
	CallGrantRoles(ctx context.Context, opts *bind.CallOptions, req *RolesRequest) (bool, error)
	CallGrantRootRoles(ctx context.Context, opts *bind.CallOptions, req *RootRolesRequest) (bool, error)
	CallRevokeRoles(ctx context.Context, opts *bind.CallOptions, req *RolesRequest) (bool, error)
	CallRevokeRootRoles(ctx context.Context, opts *bind.CallOptions, req *RootRolesRequest) (bool, error)
}

// EnhancedAccessControlReader implements IEnhancedAccessControlReader over a Client.
type EnhancedAccessControlReader struct {
	c rpc.Client
}

// NewEnhancedAccessControlReader returns an EnhancedAccessControlReader calling contracts via c.
func NewEnhancedAccessControlReader(c rpc.Client) *EnhancedAccessControlReader {
	return &EnhancedAccessControlReader{
		c: c,
	}
}

// RootResource returns ROOT_RESOURCE, the resource whose roles apply everywhere (0).
func (r *EnhancedAccessControlReader) RootResource(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("enhancedaccesscontrol: rootResource: %w", err)
	}

	calldata := EncodeRootResource()

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("enhancedaccesscontrol: rootResource: %w", MapRevertError(err))
	}

	return DecodeUint256(raw)
}

// Roles returns req.Account's own role bitmap in req.Resource, without root roles.
func (r *EnhancedAccessControlReader) Roles(ctx context.Context, opts *bind.CallOptions, req *AccountRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("enhancedaccesscontrol: roles: %w", err)
	}

	calldata, err := EncodeRoles(req.Resource, req.Account)
	if err != nil {
		return nil, fmt.Errorf("enhancedaccesscontrol: roles: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("enhancedaccesscontrol: roles: %w", MapRevertError(err))
	}

	return DecodeUint256(raw)
}

// RoleCount returns req.Resource's packed 4-bit assignee count per role nybble.
func (r *EnhancedAccessControlReader) RoleCount(ctx context.Context, opts *bind.CallOptions, req *ResourceRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("enhancedaccesscontrol: roleCount: %w", err)
	}

	calldata, err := EncodeRoleCount(req.Resource)
	if err != nil {
		return nil, fmt.Errorf("enhancedaccesscontrol: roleCount: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("enhancedaccesscontrol: roleCount: %w", MapRevertError(err))
	}

	return DecodeUint256(raw)
}

// HasRootRoles reports whether req.Account holds every role of req.RoleBitmap in ROOT_RESOURCE.
func (r *EnhancedAccessControlReader) HasRootRoles(ctx context.Context, opts *bind.CallOptions, req *RootRolesRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("enhancedaccesscontrol: hasRootRoles: %w", err)
	}

	calldata, err := EncodeHasRootRoles(req.RoleBitmap, req.Account)
	if err != nil {
		return false, fmt.Errorf("enhancedaccesscontrol: hasRootRoles: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("enhancedaccesscontrol: hasRootRoles: %w", MapRevertError(err))
	}

	return DecodeBool(raw)
}

// HasRoles reports whether req.Account holds every role of req.RoleBitmap in req.Resource or ROOT_RESOURCE.
func (r *EnhancedAccessControlReader) HasRoles(ctx context.Context, opts *bind.CallOptions, req *RolesRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("enhancedaccesscontrol: hasRoles: %w", err)
	}

	calldata, err := EncodeHasRoles(req.Resource, req.RoleBitmap, req.Account)
	if err != nil {
		return false, fmt.Errorf("enhancedaccesscontrol: hasRoles: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("enhancedaccesscontrol: hasRoles: %w", MapRevertError(err))
	}

	return DecodeBool(raw)
}

// GetAssigneeCount returns the assignee counts of req.RoleBitmap's roles in req.Resource and the nybble mask they were read under.
func (r *EnhancedAccessControlReader) GetAssigneeCount(ctx context.Context, opts *bind.CallOptions, req *AssigneeRequest) (*AssigneeCount, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("enhancedaccesscontrol: getAssigneeCount: %w", err)
	}

	calldata, err := EncodeGetAssigneeCount(req.Resource, req.RoleBitmap)
	if err != nil {
		return nil, fmt.Errorf("enhancedaccesscontrol: getAssigneeCount: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("enhancedaccesscontrol: getAssigneeCount: %w", MapRevertError(err))
	}

	return DecodeGetAssigneeCount(raw)
}

// HasAssignees reports whether any role of req.RoleBitmap has an assignee in req.Resource.
func (r *EnhancedAccessControlReader) HasAssignees(ctx context.Context, opts *bind.CallOptions, req *AssigneeRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("enhancedaccesscontrol: hasAssignees: %w", err)
	}

	calldata, err := EncodeHasAssignees(req.Resource, req.RoleBitmap)
	if err != nil {
		return false, fmt.Errorf("enhancedaccesscontrol: hasAssignees: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("enhancedaccesscontrol: hasAssignees: %w", MapRevertError(err))
	}

	return DecodeBool(raw)
}

// IsOnlyAssignee reports whether req.Account is the sole assignee of every assigned role of req.RoleBitmap in req.Resource.
func (r *EnhancedAccessControlReader) IsOnlyAssignee(ctx context.Context, opts *bind.CallOptions, req *RolesRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("enhancedaccesscontrol: isOnlyAssignee: %w", err)
	}

	calldata, err := EncodeIsOnlyAssignee(req.Resource, req.RoleBitmap, req.Account)
	if err != nil {
		return false, fmt.Errorf("enhancedaccesscontrol: isOnlyAssignee: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("enhancedaccesscontrol: isOnlyAssignee: %w", MapRevertError(err))
	}

	return DecodeBool(raw)
}

// CallGrantRoles simulates GrantRoles with eth_call and reports whether any role would be added.
func (r *EnhancedAccessControlReader) CallGrantRoles(ctx context.Context, opts *bind.CallOptions, req *RolesRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("enhancedaccesscontrol: callGrantRoles: %w", err)
	}

	calldata, err := EncodeGrantRoles(req.Resource, req.RoleBitmap, req.Account)
	if err != nil {
		return false, fmt.Errorf("enhancedaccesscontrol: callGrantRoles: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("enhancedaccesscontrol: callGrantRoles: %w", MapRevertError(err))
	}

	return DecodeBool(raw)
}

// CallGrantRootRoles simulates GrantRootRoles with eth_call and reports whether any role would be added.
func (r *EnhancedAccessControlReader) CallGrantRootRoles(ctx context.Context, opts *bind.CallOptions, req *RootRolesRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("enhancedaccesscontrol: callGrantRootRoles: %w", err)
	}

	calldata, err := EncodeGrantRootRoles(req.RoleBitmap, req.Account)
	if err != nil {
		return false, fmt.Errorf("enhancedaccesscontrol: callGrantRootRoles: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("enhancedaccesscontrol: callGrantRootRoles: %w", MapRevertError(err))
	}

	return DecodeBool(raw)
}

// CallRevokeRoles simulates RevokeRoles with eth_call and reports whether any role would be removed.
func (r *EnhancedAccessControlReader) CallRevokeRoles(ctx context.Context, opts *bind.CallOptions, req *RolesRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("enhancedaccesscontrol: callRevokeRoles: %w", err)
	}

	calldata, err := EncodeRevokeRoles(req.Resource, req.RoleBitmap, req.Account)
	if err != nil {
		return false, fmt.Errorf("enhancedaccesscontrol: callRevokeRoles: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("enhancedaccesscontrol: callRevokeRoles: %w", MapRevertError(err))
	}

	return DecodeBool(raw)
}

// CallRevokeRootRoles simulates RevokeRootRoles with eth_call and reports whether any role would be removed.
func (r *EnhancedAccessControlReader) CallRevokeRootRoles(ctx context.Context, opts *bind.CallOptions, req *RootRolesRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("enhancedaccesscontrol: callRevokeRootRoles: %w", err)
	}

	calldata, err := EncodeRevokeRootRoles(req.RoleBitmap, req.Account)
	if err != nil {
		return false, fmt.Errorf("enhancedaccesscontrol: callRevokeRootRoles: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("enhancedaccesscontrol: callRevokeRootRoles: %w", MapRevertError(err))
	}

	return DecodeBool(raw)
}
