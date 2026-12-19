package permissionedregistry

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc1155"
)

var _ IPermissionedRegistryWriter = (*PermissionedRegistryWriter)(nil)

// IPermissionedRegistryWriter is the write surface of IPermissionedRegistry.
type IPermissionedRegistryWriter interface {
	Register(ctx context.Context, opts *bind.TransactOptions, req *RegisterRequest) (core.Transaction, error)
	Renew(ctx context.Context, opts *bind.TransactOptions, req *RenewRequest) (core.Transaction, error)
	Unregister(ctx context.Context, opts *bind.TransactOptions, req *IDRequest) (core.Transaction, error)
	SetSubregistry(ctx context.Context, opts *bind.TransactOptions, req *SetSubregistryRequest) (core.Transaction, error)
	SetResolver(ctx context.Context, opts *bind.TransactOptions, req *SetResolverRequest) (core.Transaction, error)
	SetParent(ctx context.Context, opts *bind.TransactOptions, req *SetParentRequest) (core.Transaction, error)
	SetURI(ctx context.Context, opts *bind.TransactOptions, req *SetURIRequest) (core.Transaction, error)
	UnsafeTransfer(ctx context.Context, opts *bind.TransactOptions, req *UnsafeTransferRequest) (core.Transaction, error)
	UnsafeBatchTransfer(ctx context.Context, opts *bind.TransactOptions, req *UnsafeBatchTransferRequest) (core.Transaction, error)
	SafeTransferFrom(ctx context.Context, opts *bind.TransactOptions, req *erc1155.SafeTransferFromRequest) (core.Transaction, error)
	SafeBatchTransferFrom(ctx context.Context, opts *bind.TransactOptions, req *erc1155.SafeBatchTransferFromRequest) (core.Transaction, error)
}

// PermissionedRegistryWriter implements IPermissionedRegistryWriter over a Client.
type PermissionedRegistryWriter struct {
	c rpc.Client
}

// NewPermissionedRegistryWriter returns a PermissionedRegistryWriter calling contracts via c.
func NewPermissionedRegistryWriter(c rpc.Client) *PermissionedRegistryWriter {
	return &PermissionedRegistryWriter{
		c: c,
	}
}

// Register registers req.Label to req.Owner with req.RoleBitmap on its token, or reserves it when req.Owner is the zero address.
// The sender needs the root ROLE_REGISTRAR.
func (w *PermissionedRegistryWriter) Register(ctx context.Context, opts *bind.TransactOptions, req *RegisterRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("permissionedregistry: register: %w", err)
	}

	calldata, err := EncodeRegister(req.Label, req.Owner, req.Registry, req.Resolver, req.RoleBitmap, req.Expiry)
	if err != nil {
		return nil, fmt.Errorf("permissionedregistry: register: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("permissionedregistry: register: %w", MapRevertError(err))
	}

	return signed, nil
}

// Renew moves req.ID's expiry to req.NewExpiry, and the sender needs ROLE_RENEW.
func (w *PermissionedRegistryWriter) Renew(ctx context.Context, opts *bind.TransactOptions, req *RenewRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("permissionedregistry: renew: %w", err)
	}

	calldata, err := EncodeRenew(req.ID, req.NewExpiry)
	if err != nil {
		return nil, fmt.Errorf("permissionedregistry: renew: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("permissionedregistry: renew: %w", MapRevertError(err))
	}

	return signed, nil
}

// Unregister burns req.ID's token and expires the name now, and the sender needs ROLE_UNREGISTER.
func (w *PermissionedRegistryWriter) Unregister(ctx context.Context, opts *bind.TransactOptions, req *IDRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("permissionedregistry: unregister: %w", err)
	}

	calldata, err := EncodeUnregister(req.ID)
	if err != nil {
		return nil, fmt.Errorf("permissionedregistry: unregister: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("permissionedregistry: unregister: %w", MapRevertError(err))
	}

	return signed, nil
}

// SetSubregistry points req.ID at child registry req.Registry, and the sender needs ROLE_SET_SUBREGISTRY.
func (w *PermissionedRegistryWriter) SetSubregistry(ctx context.Context, opts *bind.TransactOptions, req *SetSubregistryRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("permissionedregistry: setSubregistry: %w", err)
	}

	calldata, err := EncodeSetSubregistry(req.ID, req.Registry)
	if err != nil {
		return nil, fmt.Errorf("permissionedregistry: setSubregistry: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("permissionedregistry: setSubregistry: %w", MapRevertError(err))
	}

	return signed, nil
}

// SetResolver points req.ID at req.Resolver, and the sender needs ROLE_SET_RESOLVER.
func (w *PermissionedRegistryWriter) SetResolver(ctx context.Context, opts *bind.TransactOptions, req *SetResolverRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("permissionedregistry: setResolver: %w", err)
	}

	calldata, err := EncodeSetResolver(req.ID, req.Resolver)
	if err != nil {
		return nil, fmt.Errorf("permissionedregistry: setResolver: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("permissionedregistry: setResolver: %w", MapRevertError(err))
	}

	return signed, nil
}

// SetParent records the parent registry and this registry's label in it, and the sender needs the root ROLE_SET_PARENT.
func (w *PermissionedRegistryWriter) SetParent(ctx context.Context, opts *bind.TransactOptions, req *SetParentRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("permissionedregistry: setParent: %w", err)
	}

	calldata, err := EncodeSetParent(req.Parent, req.Label)
	if err != nil {
		return nil, fmt.Errorf("permissionedregistry: setParent: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("permissionedregistry: setParent: %w", MapRevertError(err))
	}

	return signed, nil
}

// SetURI sets the token metadata URI and renderer, and the sender needs the root ROLE_SET_URI.
func (w *PermissionedRegistryWriter) SetURI(ctx context.Context, opts *bind.TransactOptions, req *SetURIRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("permissionedregistry: setURI: %w", err)
	}

	calldata, err := EncodeSetURI(req.URI, req.Renderer)
	if err != nil {
		return nil, fmt.Errorf("permissionedregistry: setURI: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("permissionedregistry: setURI: %w", MapRevertError(err))
	}

	return signed, nil
}

// UnsafeTransfer moves token req.TokenID and its owner roles to req.To, skipping the emancipation and single-assignee checks of a safe transfer.
func (w *PermissionedRegistryWriter) UnsafeTransfer(ctx context.Context, opts *bind.TransactOptions, req *UnsafeTransferRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("permissionedregistry: unsafeTransfer: %w", err)
	}

	calldata, err := EncodeUnsafeTransfer(req.To, req.TokenID, req.Data)
	if err != nil {
		return nil, fmt.Errorf("permissionedregistry: unsafeTransfer: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("permissionedregistry: unsafeTransfer: %w", MapRevertError(err))
	}

	return signed, nil
}

// UnsafeBatchTransfer moves tokens req.TokenIDs of one owner and their roles to req.To, as UnsafeTransfer does.
func (w *PermissionedRegistryWriter) UnsafeBatchTransfer(ctx context.Context, opts *bind.TransactOptions, req *UnsafeBatchTransferRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("permissionedregistry: unsafeBatchTransfer: %w", err)
	}

	calldata, err := EncodeUnsafeBatchTransfer(req.To, req.TokenIDs, req.Data)
	if err != nil {
		return nil, fmt.Errorf("permissionedregistry: unsafeBatchTransfer: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("permissionedregistry: unsafeBatchTransfer: %w", MapRevertError(err))
	}

	return signed, nil
}

// SafeTransferFrom sends safeTransferFrom, overriding the embedded ERC1155's to map the registry's transfer reverts.
func (w *PermissionedRegistryWriter) SafeTransferFrom(ctx context.Context, opts *bind.TransactOptions, req *erc1155.SafeTransferFromRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("permissionedregistry: safeTransferFrom: %w", err)
	}

	calldata, err := erc1155.EncodeSafeTransferFrom(req.From, req.To, req.ID, req.Amount, req.Data)
	if err != nil {
		return nil, fmt.Errorf("permissionedregistry: safeTransferFrom: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("permissionedregistry: safeTransferFrom: %w", MapRevertError(err))
	}

	return signed, nil
}

// SafeBatchTransferFrom sends safeBatchTransferFrom, overriding the embedded ERC1155's to map the registry's transfer reverts.
func (w *PermissionedRegistryWriter) SafeBatchTransferFrom(ctx context.Context, opts *bind.TransactOptions, req *erc1155.SafeBatchTransferFromRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("permissionedregistry: safeBatchTransferFrom: %w", err)
	}

	calldata, err := erc1155.EncodeSafeBatchTransferFrom(req.From, req.To, req.IDs, req.Amounts, req.Data)
	if err != nil {
		return nil, fmt.Errorf("permissionedregistry: safeBatchTransferFrom: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("permissionedregistry: safeBatchTransferFrom: %w", MapRevertError(err))
	}

	return signed, nil
}
