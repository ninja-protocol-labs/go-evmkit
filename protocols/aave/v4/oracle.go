package v4

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IAaveOracle = (*AaveOracle)(nil)

// IAaveOracle mirrors IAaveOracle's read surface, since source updates are Spoke-only.
type IAaveOracle interface {
	IAaveOracleReader
}

// AaveOracle calls any Aave V4 AaveOracle over a Client, so build it with NewAaveOracle and do not replace its embedded client.
type AaveOracle struct {
	*AaveOracleReader
}

// NewAaveOracle returns an AaveOracle calling contracts via c.
func NewAaveOracle(c rpc.Client) *AaveOracle {
	return &AaveOracle{
		AaveOracleReader: NewAaveOracleReader(c),
	}
}
