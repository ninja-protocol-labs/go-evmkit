package erc1967

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IERC1967Writer = (*ERC1967Writer)(nil)

// IERC1967Writer is the write surface of IERC1967.
type IERC1967Writer interface {
	UpgradeToAndCall(ctx context.Context, opts *bind.TransactOptions, req *UpgradeToAndCallRequest) (core.Transaction, error)
	UpgradeBeacon(ctx context.Context, opts *bind.TransactOptions, req *UpgradeBeaconRequest) (core.Transaction, error)
	ProxyAdminUpgradeAndCall(ctx context.Context, opts *bind.TransactOptions, req *ProxyAdminUpgradeAndCallRequest) (core.Transaction, error)
}

// ERC1967Writer implements IERC1967Writer over a Client.
type ERC1967Writer struct {
	c rpc.Client
}

// NewERC1967Writer returns an ERC1967Writer calling contracts via c.
func NewERC1967Writer(c rpc.Client) *ERC1967Writer {
	return &ERC1967Writer{
		c: c,
	}
}

// UpgradeToAndCall sends upgradeToAndCall(implementation, data) to req.Proxy, a UUPS proxy, forwarding opts.Value (needed only when data is payable).
func (w *ERC1967Writer) UpgradeToAndCall(ctx context.Context, opts *bind.TransactOptions, req *UpgradeToAndCallRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc1967: upgradeToAndCall: %w", err)
	}

	calldata, err := EncodeUpgradeToAndCall(req.Implementation, req.Data)
	if err != nil {
		return nil, fmt.Errorf("erc1967: upgradeToAndCall: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Proxy, calldata)
	if err != nil {
		return signed, fmt.Errorf("erc1967: upgradeToAndCall: %w", MapRevertError(err))
	}
	return signed, nil
}

// UpgradeBeacon sends upgradeTo(implementation) to req.Beacon, which only the beacon's owner may do.
func (w *ERC1967Writer) UpgradeBeacon(ctx context.Context, opts *bind.TransactOptions, req *UpgradeBeaconRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc1967: upgradeBeacon: %w", err)
	}

	calldata, err := EncodeBeaconUpgradeTo(req.Implementation)
	if err != nil {
		return nil, fmt.Errorf("erc1967: upgradeBeacon: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Beacon, calldata)
	if err != nil {
		return signed, fmt.Errorf("erc1967: upgradeBeacon: %w", MapRevertError(err))
	}
	return signed, nil
}

// ProxyAdminUpgradeAndCall sends upgradeAndCall(proxy, implementation, data) to req.ProxyAdmin (read it with GetAdmin), which only its owner may do, forwarding opts.Value.
func (w *ERC1967Writer) ProxyAdminUpgradeAndCall(ctx context.Context, opts *bind.TransactOptions, req *ProxyAdminUpgradeAndCallRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc1967: proxyAdminUpgradeAndCall: %w", err)
	}

	calldata, err := EncodeProxyAdminUpgradeAndCall(req.Proxy, req.Implementation, req.Data)
	if err != nil {
		return nil, fmt.Errorf("erc1967: proxyAdminUpgradeAndCall: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.ProxyAdmin, calldata)
	if err != nil {
		return signed, fmt.Errorf("erc1967: proxyAdminUpgradeAndCall: %w", MapRevertError(err))
	}
	return signed, nil
}
