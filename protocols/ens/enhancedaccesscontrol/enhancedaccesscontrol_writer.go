package enhancedaccesscontrol

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IEnhancedAccessControlWriter = (*EnhancedAccessControlWriter)(nil)

// IEnhancedAccessControlWriter is the write surface of IEnhancedAccessControl.
type IEnhancedAccessControlWriter interface {
	GrantRoles(ctx context.Context, opts *bind.TransactOptions, req *RolesRequest) (core.Transaction, error)
	GrantRootRoles(ctx context.Context, opts *bind.TransactOptions, req *RootRolesRequest) (core.Transaction, error)
	RevokeRoles(ctx context.Context, opts *bind.TransactOptions, req *RolesRequest) (core.Transaction, error)
	RevokeRootRoles(ctx context.Context, opts *bind.TransactOptions, req *RootRolesRequest) (core.Transaction, error)
}

// EnhancedAccessControlWriter implements IEnhancedAccessControlWriter over a Client.
type EnhancedAccessControlWriter struct {
	c rpc.Client
}

// NewEnhancedAccessControlWriter returns an EnhancedAccessControlWriter calling contracts via c.
func NewEnhancedAccessControlWriter(c rpc.Client) *EnhancedAccessControlWriter {
	return &EnhancedAccessControlWriter{
		c: c,
	}
}

// GrantRoles grants req.RoleBitmap in req.Resource to req.Account, where the sender needs the matching admin roles and ROOT_RESOURCE is refused.
func (w *EnhancedAccessControlWriter) GrantRoles(ctx context.Context, opts *bind.TransactOptions, req *RolesRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("enhancedaccesscontrol: grantRoles: %w", err)
	}

	calldata, err := EncodeGrantRoles(req.Resource, req.RoleBitmap, req.Account)
	if err != nil {
		return nil, fmt.Errorf("enhancedaccesscontrol: grantRoles: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("enhancedaccesscontrol: grantRoles: %w", MapRevertError(err))
	}

	return signed, nil
}

// GrantRootRoles grants req.RoleBitmap in ROOT_RESOURCE to req.Account, and the sender needs the matching root admin roles.
func (w *EnhancedAccessControlWriter) GrantRootRoles(ctx context.Context, opts *bind.TransactOptions, req *RootRolesRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("enhancedaccesscontrol: grantRootRoles: %w", err)
	}

	calldata, err := EncodeGrantRootRoles(req.RoleBitmap, req.Account)
	if err != nil {
		return nil, fmt.Errorf("enhancedaccesscontrol: grantRootRoles: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("enhancedaccesscontrol: grantRootRoles: %w", MapRevertError(err))
	}

	return signed, nil
}

// RevokeRoles revokes req.RoleBitmap in req.Resource from req.Account, where the sender needs the matching admin roles and ROOT_RESOURCE is refused.
func (w *EnhancedAccessControlWriter) RevokeRoles(ctx context.Context, opts *bind.TransactOptions, req *RolesRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("enhancedaccesscontrol: revokeRoles: %w", err)
	}

	calldata, err := EncodeRevokeRoles(req.Resource, req.RoleBitmap, req.Account)
	if err != nil {
		return nil, fmt.Errorf("enhancedaccesscontrol: revokeRoles: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("enhancedaccesscontrol: revokeRoles: %w", MapRevertError(err))
	}

	return signed, nil
}

// RevokeRootRoles revokes req.RoleBitmap in ROOT_RESOURCE from req.Account, and the sender needs the matching root admin roles.
func (w *EnhancedAccessControlWriter) RevokeRootRoles(ctx context.Context, opts *bind.TransactOptions, req *RootRolesRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("enhancedaccesscontrol: revokeRootRoles: %w", err)
	}

	calldata, err := EncodeRevokeRootRoles(req.RoleBitmap, req.Account)
	if err != nil {
		return nil, fmt.Errorf("enhancedaccesscontrol: revokeRootRoles: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("enhancedaccesscontrol: revokeRootRoles: %w", MapRevertError(err))
	}

	return signed, nil
}
