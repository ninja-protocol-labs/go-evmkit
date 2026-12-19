// Package lockedmigrationcontroller is a client for ENS v2's LockedMigrationController, which moves locked (CANNOT_UNWRAP) v1 .eth names into the v2 registry when their NameWrapper token is sent to it.
package lockedmigrationcontroller

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
)

var _ ILockedMigrationController = (*LockedMigrationController)(nil)

// ILockedMigrationController mirrors LockedMigrationController's views plus the NameWrapper transfers that drive its receiver hooks, sharing requests and LibMigration.Data with unlockedmigrationcontroller.
type ILockedMigrationController interface {
	erc165.IERC165
	ILockedMigrationControllerReader
	ILockedMigrationControllerWriter
}

// LockedMigrationController calls any LockedMigrationController over a Client and holds no contract address.
type LockedMigrationController struct {
	*erc165.ERC165
	*LockedMigrationControllerReader
	*LockedMigrationControllerWriter
}

// New returns a LockedMigrationController calling deployments via c.
func New(c rpc.Client) *LockedMigrationController {
	return &LockedMigrationController{
		ERC165:                          erc165.New(c),
		LockedMigrationControllerReader: NewLockedMigrationControllerReader(c),
		LockedMigrationControllerWriter: NewLockedMigrationControllerWriter(c),
	}
}
