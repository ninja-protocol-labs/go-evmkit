package v3

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IAaveOracle = (*Oracle)(nil)

// IAaveOracle mirrors IAaveOracle's read surface.
type IAaveOracle interface {
	IAaveOracleReader
}

// Oracle calls any Aave V3 AaveOracle over a Client, found by GetPriceOracle on the market's provider.
type Oracle struct {
	*AaveOracleReader
}

// NewOracle returns an Oracle calling contracts via c.
func NewOracle(c rpc.Client) *Oracle {
	return &Oracle{
		AaveOracleReader: NewAaveOracleReader(c),
	}
}
