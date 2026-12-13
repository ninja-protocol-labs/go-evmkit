package nodeinterface

import (
	"context"
	"fmt"
	"math"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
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

// Build prices the authorization list on NodeInterface and builds cfg with that poster gas added to its extra gas; an explicit GasLimit skips the pricing.
func (b *SetCodeTxBuilder) Build(ctx context.Context, cfg tx.Configurator, cli rpc.Client) (core.Transaction, error) {
	sc, ok := cfg.(*tx.SetCodeTxConfigurator)
	if !ok {
		return nil, fmt.Errorf("nodeinterface: set code builder: %w: %T", tx.ErrConfiguratorMismatch, cfg)
	}
	if sc == nil {
		return nil, fmt.Errorf("nodeinterface: set code builder: configurator is nil")
	}
	if sc.GasLimit() != nil {
		return tx.NewSetCodeTxBuilder().Build(ctx, sc, cli)
	}

	opts := bind.NewCallOptions().WithFrom(sc.From()).WithStateOverride(sc.StateOverride())
	if sc.Value() != nil {
		opts = opts.WithValue(sc.Value())
	}

	req := NewAuthorizationPosterGasRequest(b.nodeInterface, sc.To(), sc.Data(), sc.AuthorizationList())
	posterGas, err := New(cli).AuthorizationPosterGas(ctx, opts, req)
	if err != nil {
		return nil, fmt.Errorf("nodeinterface: set code builder: %w", err)
	}
	if posterGas > math.MaxUint64-sc.ExtraGas() {
		return nil, fmt.Errorf("nodeinterface: set code builder: poster gas %d plus extra gas %d overflows uint64", posterGas, sc.ExtraGas())
	}

	cp := *sc
	cp.WithExtraGas(posterGas + sc.ExtraGas())
	return tx.NewSetCodeTxBuilder().Build(ctx, &cp, cli)
}

// SetCodeTemplate is a tx.SetCodeTxConfigurator whose Builder is SetCodeTxBuilder, for bind.TransactOptions on Nitro chains.
type SetCodeTemplate struct {
	*tx.SetCodeTxConfigurator

	nodeInterface *types.Address
}

var _ tx.Template = (*SetCodeTemplate)(nil)

// NewSetCodeTemplate wraps cfg so bind builds its calls with NewSetCodeTxBuilder(nodeInterface).
func NewSetCodeTemplate(nodeInterface *types.Address, cfg *tx.SetCodeTxConfigurator) *SetCodeTemplate {
	return &SetCodeTemplate{
		SetCodeTxConfigurator: cfg,
		nodeInterface:         nodeInterface,
	}
}

// Builder returns a SetCodeTxBuilder for the template's NodeInterface.
func (t *SetCodeTemplate) Builder() tx.Builder {
	return NewSetCodeTxBuilder(t.nodeInterface)
}
