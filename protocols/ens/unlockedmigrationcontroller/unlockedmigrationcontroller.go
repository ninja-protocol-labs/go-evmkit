// Package unlockedmigrationcontroller is a client for ENS v2's UnlockedMigrationController, which moves unlocked v1 .eth names into the v2 registry when their v1 token is sent to it.
package unlockedmigrationcontroller

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
)

var _ IUnlockedMigrationController = (*UnlockedMigrationController)(nil)

// IUnlockedMigrationController mirrors UnlockedMigrationController's views plus the v1 token transfers that drive its receiver hooks.
type IUnlockedMigrationController interface {
	erc165.IERC165
	IUnlockedMigrationControllerReader
	IUnlockedMigrationControllerWriter
}

// UnlockedMigrationController calls any UnlockedMigrationController over a Client and holds no contract address.
type UnlockedMigrationController struct {
	*erc165.ERC165
	*UnlockedMigrationControllerReader
	*UnlockedMigrationControllerWriter
}

// New returns an UnlockedMigrationController calling deployments via c.
func New(c rpc.Client) *UnlockedMigrationController {
	return &UnlockedMigrationController{
		ERC165:                            erc165.New(c),
		UnlockedMigrationControllerReader: NewUnlockedMigrationControllerReader(c),
		UnlockedMigrationControllerWriter: NewUnlockedMigrationControllerWriter(c),
	}
}
