package permissionedresolver

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc1967"
)

var _ IPermissionedResolverWriter = (*PermissionedResolverWriter)(nil)

// IPermissionedResolverWriter is the write surface of IPermissionedResolver.
type IPermissionedResolverWriter interface {
	Initialize(ctx context.Context, opts *bind.TransactOptions, req *InitializeRequest) (core.Transaction, error)
	SetABI(ctx context.Context, opts *bind.TransactOptions, req *SetABIRequest) (core.Transaction, error)
	SetAddress(ctx context.Context, opts *bind.TransactOptions, req *SetAddressRequest) (core.Transaction, error)
	SetContenthash(ctx context.Context, opts *bind.TransactOptions, req *SetContenthashRequest) (core.Transaction, error)
	SetData(ctx context.Context, opts *bind.TransactOptions, req *SetDataRequest) (core.Transaction, error)
	SetInterface(ctx context.Context, opts *bind.TransactOptions, req *SetInterfaceRequest) (core.Transaction, error)
	SetName(ctx context.Context, opts *bind.TransactOptions, req *SetNameRequest) (core.Transaction, error)
	SetText(ctx context.Context, opts *bind.TransactOptions, req *SetTextRequest) (core.Transaction, error)
	LinkToNode(ctx context.Context, opts *bind.TransactOptions, req *LinkToNodeRequest) (core.Transaction, error)
	LinkToRecord(ctx context.Context, opts *bind.TransactOptions, req *LinkToRecordRequest) (core.Transaction, error)
	GrantSetterRoles(ctx context.Context, opts *bind.TransactOptions, req *GrantSetterRolesRequest) (core.Transaction, error)
	Multicall(ctx context.Context, opts *bind.TransactOptions, req *MulticallRequest) (core.Transaction, error)
	MulticallWithNodeCheck(ctx context.Context, opts *bind.TransactOptions, req *MulticallWithNodeCheckRequest) (core.Transaction, error)
	UpgradeToAndCall(ctx context.Context, opts *bind.TransactOptions, req *erc1967.UpgradeToAndCallRequest) (core.Transaction, error)
}

// PermissionedResolverWriter implements IPermissionedResolverWriter over a Client.
type PermissionedResolverWriter struct {
	c rpc.Client
}

// NewPermissionedResolverWriter returns a PermissionedResolverWriter calling contracts via c.
func NewPermissionedResolverWriter(c rpc.Client) *PermissionedResolverWriter {
	return &PermissionedResolverWriter{
		c: c,
	}
}

// Initialize runs initialize on a proxy deployed without it, reverting once initialized, and its calls no-op if sent from the proxy constructor.
func (w *PermissionedResolverWriter) Initialize(ctx context.Context, opts *bind.TransactOptions, req *InitializeRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("permissionedresolver: initialize: %w", err)
	}

	calldata, err := EncodeInitialize(req.Grants, req.Calls)
	if err != nil {
		return nil, fmt.Errorf("permissionedresolver: initialize: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("permissionedresolver: initialize: %w", MapRevertError(err))
	}

	return signed, nil
}

// SetABI stores req.Data as req.Name's ABI of req.ContentType, and the sender needs ROLE_SET_ABI on root or that content type.
func (w *PermissionedResolverWriter) SetABI(ctx context.Context, opts *bind.TransactOptions, req *SetABIRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("permissionedresolver: setABI: %w", err)
	}

	calldata, err := EncodeSetABI(req.Name, req.ContentType, req.Data)
	if err != nil {
		return nil, fmt.Errorf("permissionedresolver: setABI: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("permissionedresolver: setABI: %w", MapRevertError(err))
	}

	return signed, nil
}

// SetAddress stores req.Name's req.CoinType address, and the sender needs ROLE_SET_ADDRESS on root or that coin type.
func (w *PermissionedResolverWriter) SetAddress(ctx context.Context, opts *bind.TransactOptions, req *SetAddressRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("permissionedresolver: setAddress: %w", err)
	}

	calldata, err := EncodeSetAddress(req.Name, req.CoinType, req.Address)
	if err != nil {
		return nil, fmt.Errorf("permissionedresolver: setAddress: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("permissionedresolver: setAddress: %w", MapRevertError(err))
	}

	return signed, nil
}

// SetContenthash stores req.Name's contenthash, and the sender needs the root ROLE_SET_CONTENTHASH.
func (w *PermissionedResolverWriter) SetContenthash(ctx context.Context, opts *bind.TransactOptions, req *SetContenthashRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("permissionedresolver: setContenthash: %w", err)
	}

	calldata, err := EncodeSetContenthash(req.Name, req.Hash)
	if err != nil {
		return nil, fmt.Errorf("permissionedresolver: setContenthash: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("permissionedresolver: setContenthash: %w", MapRevertError(err))
	}

	return signed, nil
}

// SetData stores req.Name's req.Key data record, and the sender needs ROLE_SET_DATA on root or that key.
func (w *PermissionedResolverWriter) SetData(ctx context.Context, opts *bind.TransactOptions, req *SetDataRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("permissionedresolver: setData: %w", err)
	}

	calldata, err := EncodeSetData(req.Name, req.Key, req.Value)
	if err != nil {
		return nil, fmt.Errorf("permissionedresolver: setData: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("permissionedresolver: setData: %w", MapRevertError(err))
	}

	return signed, nil
}

// SetInterface stores req.Name's req.InterfaceID implementer, and the sender needs ROLE_SET_INTERFACE on root or that interface.
func (w *PermissionedResolverWriter) SetInterface(ctx context.Context, opts *bind.TransactOptions, req *SetInterfaceRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("permissionedresolver: setInterface: %w", err)
	}

	calldata, err := EncodeSetInterface(req.Name, req.InterfaceID, req.Implementer)
	if err != nil {
		return nil, fmt.Errorf("permissionedresolver: setInterface: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("permissionedresolver: setInterface: %w", MapRevertError(err))
	}

	return signed, nil
}

// SetName stores req.PrimaryName as req.Name's name record, and the sender needs the root ROLE_SET_NAME.
func (w *PermissionedResolverWriter) SetName(ctx context.Context, opts *bind.TransactOptions, req *SetNameRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("permissionedresolver: setName: %w", err)
	}

	calldata, err := EncodeSetName(req.Name, req.PrimaryName)
	if err != nil {
		return nil, fmt.Errorf("permissionedresolver: setName: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("permissionedresolver: setName: %w", MapRevertError(err))
	}

	return signed, nil
}

// SetText stores req.Name's req.Key text record, and the sender needs ROLE_SET_TEXT on root or that key.
func (w *PermissionedResolverWriter) SetText(ctx context.Context, opts *bind.TransactOptions, req *SetTextRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("permissionedresolver: setText: %w", err)
	}

	calldata, err := EncodeSetText(req.Name, req.Key, req.Value)
	if err != nil {
		return nil, fmt.Errorf("permissionedresolver: setText: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("permissionedresolver: setText: %w", MapRevertError(err))
	}

	return signed, nil
}

// LinkToNode points req.Name at the record req.Node uses, and the sender needs the root ROLE_LINK.
func (w *PermissionedResolverWriter) LinkToNode(ctx context.Context, opts *bind.TransactOptions, req *LinkToNodeRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("permissionedresolver: linkToNode: %w", err)
	}

	calldata, err := EncodeLinkToNode(req.Name, req.Node)
	if err != nil {
		return nil, fmt.Errorf("permissionedresolver: linkToNode: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("permissionedresolver: linkToNode: %w", MapRevertError(err))
	}

	return signed, nil
}

// LinkToRecord points req.Name at record req.RecordID, or unlinks it with 0, and the sender needs the root ROLE_LINK.
func (w *PermissionedResolverWriter) LinkToRecord(ctx context.Context, opts *bind.TransactOptions, req *LinkToRecordRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("permissionedresolver: linkToRecord: %w", err)
	}

	calldata, err := EncodeLinkToRecord(req.Name, req.RecordID)
	if err != nil {
		return nil, fmt.Errorf("permissionedresolver: linkToRecord: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("permissionedresolver: linkToRecord: %w", MapRevertError(err))
	}

	return signed, nil
}

// GrantSetterRoles grants req.Account the setter's role scoped to its argument, like one text key, and the sender needs the matching admin role.
func (w *PermissionedResolverWriter) GrantSetterRoles(ctx context.Context, opts *bind.TransactOptions, req *GrantSetterRolesRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("permissionedresolver: grantSetterRoles: %w", err)
	}

	calldata, err := EncodeGrantSetterRoles(req.Setter, req.Account)
	if err != nil {
		return nil, fmt.Errorf("permissionedresolver: grantSetterRoles: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("permissionedresolver: grantSetterRoles: %w", MapRevertError(err))
	}

	return signed, nil
}

// Multicall runs req.Calls on the resolver in one transaction, where the first revert aborts all.
func (w *PermissionedResolverWriter) Multicall(ctx context.Context, opts *bind.TransactOptions, req *MulticallRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("permissionedresolver: multicall: %w", err)
	}

	calldata, err := EncodeMulticall(req.Calls)
	if err != nil {
		return nil, fmt.Errorf("permissionedresolver: multicall: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("permissionedresolver: multicall: %w", MapRevertError(err))
	}

	return signed, nil
}

// MulticallWithNodeCheck runs req.Calls like Multicall, but the resolver does not check req.Node.
func (w *PermissionedResolverWriter) MulticallWithNodeCheck(ctx context.Context, opts *bind.TransactOptions, req *MulticallWithNodeCheckRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("permissionedresolver: multicallWithNodeCheck: %w", err)
	}

	calldata, err := EncodeMulticallWithNodeCheck(req.Node, req.Calls)
	if err != nil {
		return nil, fmt.Errorf("permissionedresolver: multicallWithNodeCheck: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("permissionedresolver: multicallWithNodeCheck: %w", MapRevertError(err))
	}

	return signed, nil
}

// UpgradeToAndCall upgrades the req.Proxy resolver to req.Implementation, and the sender needs the root ROLE_UPGRADE.
func (w *PermissionedResolverWriter) UpgradeToAndCall(ctx context.Context, opts *bind.TransactOptions, req *erc1967.UpgradeToAndCallRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("permissionedresolver: upgradeToAndCall: %w", err)
	}

	calldata, err := erc1967.EncodeUpgradeToAndCall(req.Implementation, req.Data)
	if err != nil {
		return nil, fmt.Errorf("permissionedresolver: upgradeToAndCall: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Proxy, calldata)
	if err != nil {
		return signed, fmt.Errorf("permissionedresolver: upgradeToAndCall: %w", MapRevertError(err))
	}

	return signed, nil
}
