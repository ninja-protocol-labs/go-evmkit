package nodeinterface

import (
	"context"
	"fmt"
	"math"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
)

// SetCodeBuilder is tx.SetCodeBuilder for Nitro chains: Pack adds the authorization list's poster gas that Nitro's eth_estimateGas misses.
// Set Limit, StateOverride and ExtraGas through its own methods; setting them on the embedded tx.SetCodeBuilder bypasses the poster gas logic.
type SetCodeBuilder struct {
	*tx.SetCodeBuilder

	nodeInterface     *types.Address
	authorizationList []core.Authorization
	limited           bool
	stateOverride     *rpc.StateOverride
	extraGas          uint64
}

var _ tx.Builder = (*SetCodeBuilder)(nil)

// NewSetCodeBuilder returns a SetCodeBuilder pricing authorizationList on the NodeInterface at nodeInterface (usually DefaultNodeInterfaceAddress);
// use it in place of tx.NewSetCodeBuilder on Nitro chains.
func NewSetCodeBuilder(nodeInterface *types.Address, authorizationList []core.Authorization) *SetCodeBuilder {
	return &SetCodeBuilder{
		SetCodeBuilder:    tx.NewSetCodeBuilder(authorizationList),
		nodeInterface:     nodeInterface,
		authorizationList: authorizationList,
	}
}

// Limit sets an explicit gas limit, which skips estimation and the NodeInterface calls.
func (b *SetCodeBuilder) Limit(limit uint64) {
	b.limited = true
	b.SetCodeBuilder.Limit(limit)
}

// StateOverride sets the override for eth_estimateGas and the NodeInterface calls alike.
func (b *SetCodeBuilder) StateOverride(override *rpc.StateOverride) {
	b.stateOverride = override
	b.SetCodeBuilder.StateOverride(override)
}

// ExtraGas adds gas on top of the authorization poster gas; see tx.SetCodeTxConfig.WithExtraGas.
func (b *SetCodeBuilder) ExtraGas(gas uint64) {
	b.extraGas = gas
}

// Build returns a SetCodeTxConfig carrying every option set on b.
func (b *SetCodeBuilder) Build(from, to *types.Address, value *big.Int, data []byte) tx.Packer {
	return &SetCodeTxConfig{
		config:            b.SetCodeBuilder.Build(from, to, value, data).(*tx.SetCodeTxConfig),
		nodeInterface:     b.nodeInterface,
		from:              from,
		to:                to,
		value:             value,
		data:              data,
		authorizationList: b.authorizationList,
		limited:           b.limited,
		stateOverride:     b.stateOverride,
		extraGas:          b.extraGas,
	}
}

// SetCodeTxConfig is tx.SetCodeTxConfig for Nitro chains: Pack first prices the authorization list on NodeInterface and adds it as extra gas.
type SetCodeTxConfig struct {
	config            *tx.SetCodeTxConfig
	nodeInterface     *types.Address
	from              *types.Address
	to                *types.Address
	value             *big.Int
	data              []byte
	authorizationList []core.Authorization
	limited           bool
	stateOverride     *rpc.StateOverride
	extraGas          uint64
}

var _ tx.Packer = (*SetCodeTxConfig)(nil)

// NewSetCodeTxConfig returns a SetCodeTxConfig like tx.NewSetCodeTxConfig, pricing authorizationList on the NodeInterface at nodeInterface.
func NewSetCodeTxConfig(nodeInterface, from, to *types.Address, value *big.Int, data []byte, authorizationList []core.Authorization) *SetCodeTxConfig {
	return &SetCodeTxConfig{
		config:            tx.NewSetCodeTxConfig(from, to, value, data, authorizationList),
		nodeInterface:     nodeInterface,
		from:              from,
		to:                to,
		value:             value,
		data:              data,
		authorizationList: authorizationList,
	}
}

// WithAccessList sets AccessList; see tx.SetCodeTxConfig.WithAccessList.
func (c *SetCodeTxConfig) WithAccessList(accessList core.AccessList) *SetCodeTxConfig {
	c.config.WithAccessList(accessList)
	return c
}

// WithChainID sets ChainID; see tx.SetCodeTxConfig.WithChainID.
func (c *SetCodeTxConfig) WithChainID(chainID *big.Int) *SetCodeTxConfig {
	c.config.WithChainID(chainID)
	return c
}

// WithNonce sets Nonce; see tx.SetCodeTxConfig.WithNonce.
func (c *SetCodeTxConfig) WithNonce(nonce uint64) *SetCodeTxConfig {
	c.config.WithNonce(nonce)
	return c
}

// WithNonceBlockTag sets the nonce block tag; see tx.SetCodeTxConfig.WithNonceBlockTag.
func (c *SetCodeTxConfig) WithNonceBlockTag(tag string) *SetCodeTxConfig {
	c.config.WithNonceBlockTag(tag)
	return c
}

// WithGasTipCap sets GasTipCap; see tx.SetCodeTxConfig.WithGasTipCap.
func (c *SetCodeTxConfig) WithGasTipCap(gasTipCap *big.Int) *SetCodeTxConfig {
	c.config.WithGasTipCap(gasTipCap)
	return c
}

// WithGasFeeCap sets GasFeeCap; see tx.SetCodeTxConfig.WithGasFeeCap.
func (c *SetCodeTxConfig) WithGasFeeCap(gasFeeCap *big.Int) *SetCodeTxConfig {
	c.config.WithGasFeeCap(gasFeeCap)
	return c
}

// WithBaseFeeMultiplier sets the base fee multiplier; see tx.SetCodeTxConfig.WithBaseFeeMultiplier.
func (c *SetCodeTxConfig) WithBaseFeeMultiplier(percent uint64) *SetCodeTxConfig {
	c.config.WithBaseFeeMultiplier(percent)
	return c
}

// WithTipPercentile sets the fee history window; see tx.SetCodeTxConfig.WithTipPercentile.
func (c *SetCodeTxConfig) WithTipPercentile(percentile float64, blocks uint64) *SetCodeTxConfig {
	c.config.WithTipPercentile(percentile, blocks)
	return c
}

// WithGasLimit sets GasLimit explicitly, skipping eth_estimateGas and the NodeInterface calls.
func (c *SetCodeTxConfig) WithGasLimit(gasLimit uint64) *SetCodeTxConfig {
	c.limited = true
	c.config.WithGasLimit(gasLimit)
	return c
}

// WithGasLimitBuffer scales the estimate plus poster gas; see tx.SetCodeTxConfig.WithGasLimitBuffer.
func (c *SetCodeTxConfig) WithGasLimitBuffer(percent uint64) *SetCodeTxConfig {
	c.config.WithGasLimitBuffer(percent)
	return c
}

// WithStateOverride passes override to eth_estimateGas and the NodeInterface calls alike.
func (c *SetCodeTxConfig) WithStateOverride(override *rpc.StateOverride) *SetCodeTxConfig {
	c.stateOverride = override
	c.config.WithStateOverride(override)
	return c
}

// WithExtraGas adds gas on top of the authorization poster gas.
func (c *SetCodeTxConfig) WithExtraGas(gas uint64) *SetCodeTxConfig {
	c.extraGas = gas
	return c
}

// Pack prices the authorization list on NodeInterface, then packs the tx with that poster gas (plus WithExtraGas) added before the buffer.
func (c *SetCodeTxConfig) Pack(ctx context.Context, client rpc.Client) (core.Transaction, error) {
	if c.limited {
		return c.config.Pack(ctx, client)
	}

	opts := bind.NewCallOptions().WithFrom(c.from).WithStateOverride(c.stateOverride)
	if c.value != nil {
		opts = opts.WithValue(c.value)
	}

	posterReq := NewAuthorizationPosterGasRequest(c.nodeInterface, c.to, c.data, c.authorizationList)
	posterGas, err := New(client).AuthorizationPosterGas(ctx, opts, posterReq)
	if err != nil {
		return nil, fmt.Errorf("nodeinterface: pack set code tx: %w", err)
	}
	if posterGas > math.MaxUint64-c.extraGas {
		return nil, fmt.Errorf("nodeinterface: pack set code tx: poster gas %d plus extra gas %d overflows uint64", posterGas, c.extraGas)
	}

	return c.config.WithExtraGas(posterGas+c.extraGas).Pack(ctx, client)
}
