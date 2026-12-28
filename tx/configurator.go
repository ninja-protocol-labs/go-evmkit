package tx

import (
	"context"
	"errors"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

// ErrConfiguratorMismatch is returned when a Builder is given another transaction type's configurator.
var ErrConfiguratorMismatch = errors.New("tx: configurator is for another transaction type")

// Configurator carries the fields every transaction has; each type's configurator adds its own (fees, access list, authorizations).
type Configurator interface {
	From() *types.Address
	To() *types.Address // nil deploys a contract.
	Value() *big.Int
	Data() []byte
	ChainID() *big.Int
	Nonce() *uint64
	GasLimit() *uint64
}

var (
	_ Configurator = (*LegacyTxConfigurator)(nil)
	_ Configurator = (*DynamicFeeTxConfigurator)(nil)
	_ Configurator = (*SetCodeTxConfigurator)(nil)
	_ Configurator = (*SpeedUpTxConfigurator)(nil)
	_ Configurator = (*CancelTxConfigurator)(nil)
)

// Builder packs its own type's configurator into an unsigned transaction, resolving unset fields over cli, and returns a non-nil transaction whenever its error is nil; any other configurator is ErrConfiguratorMismatch.
type Builder interface {
	Build(ctx context.Context, cfg Configurator, cli rpc.Client) (core.Transaction, error)
}

var (
	_ Builder = (*LegacyTxBuilder)(nil)
	_ Builder = (*DynamicFeeTxBuilder)(nil)
	_ Builder = (*SetCodeTxBuilder)(nil)
	_ Builder = (*SpeedUpTxBuilder)(nil)
	_ Builder = (*CancelTxBuilder)(nil)
)

// Template is a configurator holding policy (chain id, fees, buffers, ...) that bind fills per call.
type Template interface {
	// Configure returns a deep copy of the template carrying one call's from, to, value and data; from is required.
	Configure(from, to *types.Address, value *big.Int, data []byte) (Configurator, error)
	// Builder returns the Builder that packs the template's configurators.
	Builder() Builder
}

var (
	_ Template = (*LegacyTxConfigurator)(nil)
	_ Template = (*DynamicFeeTxConfigurator)(nil)
	_ Template = (*SetCodeTxConfigurator)(nil)
)
