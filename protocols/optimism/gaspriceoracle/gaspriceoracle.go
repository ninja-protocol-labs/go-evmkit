// Package gaspriceoracle is a client for the OP Stack GasPriceOracle predeploy, which prices the L1 data and operator fees charged outside gas.
// It also provides quote, send-max and receipt settlement helpers built on it.
package gaspriceoracle

import (
	"errors"

	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IGasPriceOracle = (*GasPriceOracle)(nil)

var (
	// ErrInsufficientBalance the balance does not cover the transaction's fee budget, so there is nothing left to send.
	ErrInsufficientBalance = errors.New("gaspriceoracle: balance does not cover the fee budget")
	// ErrDepositTx the receipt is for a deposit transaction (type 0x7e), which pays no L2, L1 or operator fee.
	ErrDepositTx = errors.New("gaspriceoracle: deposit transactions pay no fees")
	// ErrMissingL1Fee the receipt has no l1Fee field, so it did not come from an OP Stack node.
	ErrMissingL1Fee = errors.New("gaspriceoracle: receipt has no l1Fee")
)

// IGasPriceOracle mirrors the GasPriceOracle functions a wallet needs in solidity/interfaces/IGasPriceOracle.sol, plus fee helpers.
type IGasPriceOracle interface {
	IGasPriceOracleReader
}

// GasPriceOracle calls the GasPriceOracle at each request's Contract over a Client.
type GasPriceOracle struct {
	*GasPriceOracleReader
}

// New returns a GasPriceOracle calling via c.
func New(c rpc.Client) *GasPriceOracle {
	return &GasPriceOracle{
		GasPriceOracleReader: NewGasPriceOracleReader(c),
	}
}
