// Package migrationhelper is a client for ENS v2's MigrationHelper, which migrates unwrapped, unlocked, locked and locked-child v1 names in one call using the owners' approvals.
package migrationhelper

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
)

var _ IMigrationHelper = (*MigrationHelper)(nil)

// IMigrationHelper mirrors MigrationHelper: its views, the DelegatedContractNamer surface and migrate.
type IMigrationHelper interface {
	erc165.IERC165
	IMigrationHelperReader
	IMigrationHelperWriter
}

// MigrationHelper calls any MigrationHelper over a Client and holds no contract address.
type MigrationHelper struct {
	*erc165.ERC165
	*MigrationHelperReader
	*MigrationHelperWriter
}

// New returns a MigrationHelper calling deployments via c.
func New(c rpc.Client) *MigrationHelper {
	return &MigrationHelper{
		ERC165:                erc165.New(c),
		MigrationHelperReader: NewMigrationHelperReader(c),
		MigrationHelperWriter: NewMigrationHelperWriter(c),
	}
}
