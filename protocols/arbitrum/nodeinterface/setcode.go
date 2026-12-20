package nodeinterface

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
)

// SetCodeTxBuilder is tx.SetCodeTxBuilder for Nitro chains: it adds the authorization list's poster gas that Nitro's eth_estimateGas misses.
type SetCodeTxBuilder struct {
	nodeInterface *types.Address
}

var _ tx.Builder = (*SetCodeTxBuilder)(nil)

// NewSetCodeTxBuilder returns a SetCodeTxBuilder pricing authorizations on the NodeInterface at nodeInterface (usually DefaultNodeInterfaceAddress).
func NewSetCodeTxBuilder(nodeInterface *types.Address) *SetCodeTxBuilder {
	return &SetCodeTxBuilder{
		nodeInterface: nodeInterface,
	}
}

// Build prices the authorization list on NodeInterface and builds cfg with that poster gas added to its extra gas, unless an explicit GasLimit skips the pricing.
func (b *SetCodeTxBuilder) Build(ctx context.Context, cfg tx.Configurator, c rpc.Client) (core.Transaction, error) {
	sc, ok := cfg.(*tx.SetCodeTxConfigurator)
	if !ok {
		return nil, fmt.Errorf("nodeinterface: set code builder: %w: %T", tx.ErrConfiguratorMismatch, cfg)
	}
	if sc == nil {
		return nil, fmt.Errorf("nodeinterface: set code builder: configurator is nil")
	}
	if sc.GasLimit() != nil {
		return tx.NewSetCodeTxBuilder().Build(ctx, sc, c)
	}

	opts := bind.NewCallOptions().WithFrom(sc.From()).WithStateOverride(sc.StateOverride())
	if sc.Value() != nil {
		opts = opts.WithValue(sc.Value())
	}

	req := NewAuthorizationPosterGasRequest(b.nodeInterface, sc.To(), sc.Data(), sc.AuthorizationList())
	posterGas, err := NewNodeInterfaceReader(c).AuthorizationPosterGas(ctx, opts, req)
	if err != nil {
		return nil, fmt.Errorf("nodeinterface: set code builder: %w", err)
	}
	gas, overflow := ops.SafeAddUint64(posterGas, sc.ExtraGas())
	if overflow {
		return nil, fmt.Errorf("nodeinterface: set code builder: poster gas %d plus extra gas %d overflows uint64", posterGas, sc.ExtraGas())
	}

	cp := *sc
	cp.WithExtraGas(gas)
	return tx.NewSetCodeTxBuilder().Build(ctx, &cp, c)
}

// SetCodeTemplate serves a finished tx.SetCodeTxConfigurator to bind.TransactOptions on Nitro chains, building every call with SetCodeTxBuilder.
type SetCodeTemplate struct {
	cfg           *tx.SetCodeTxConfigurator
	nodeInterface *types.Address
}

var _ tx.Template = (*SetCodeTemplate)(nil)

// NewSetCodeTemplate wraps cfg, set up beforehand with its With methods, so bind builds its calls with NewSetCodeTxBuilder(nodeInterface).
// Later changes to cfg still apply.
func NewSetCodeTemplate(nodeInterface *types.Address, cfg *tx.SetCodeTxConfigurator) *SetCodeTemplate {
	return &SetCodeTemplate{
		cfg:           cfg,
		nodeInterface: nodeInterface,
	}
}

// Configure returns the wrapped configurator's copy for one call, see tx.SetCodeTxConfigurator.Configure.
func (t *SetCodeTemplate) Configure(from, to *types.Address, value *big.Int, data []byte) (tx.Configurator, error) {
	if t == nil {
		return nil, fmt.Errorf("nodeinterface: set code template is nil")
	}
	return t.cfg.Configure(from, to, value, data)
}

// Builder returns a SetCodeTxBuilder for the template's NodeInterface.
func (t *SetCodeTemplate) Builder() tx.Builder {
	return NewSetCodeTxBuilder(t.nodeInterface)
}
