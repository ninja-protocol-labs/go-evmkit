// Package tx builds ready-to-sign transactions, resolving whatever fields the caller did not supply from the chain through an rpc.Client.
//
// A Configurator carries one call (from, to, value, data and any fields set explicitly) together with its type's gas and fee policy;
// LegacyTxConfigurator, DynamicFeeTxConfigurator and SetCodeTxConfigurator each have a matching Builder whose Build fills the rest
// in one batch and returns the unsigned core.Transaction. A configurator also works as a Template: Configure copies it per call,
// which is how bind and the contract packages build transactions without hardcoding a type.
// Configurators borrow the pointers and slices given to New* and With*, while Configure returns a deep copy.
package tx

import (
	"bytes"
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

// LegacyTxConfigurator carries one type-0 call; Nonce, GasLimit and GasPrice left nil are resolved by the Builder.
type LegacyTxConfigurator struct {
	from  *types.Address
	to    *types.Address
	value *big.Int
	data  []byte

	chainID  *big.Int
	nonce    *uint64
	gasLimit *uint64
	gasPrice *big.Int

	nonceBlockTag     string
	gasPriceBufferPct uint64
	gasLimitBufferPct uint64
	stateOverride     *rpc.StateOverride
}

// NewLegacyTxConfigurator returns a LegacyTxConfigurator sending value and data from from to to; a nil to deploys a contract.
func NewLegacyTxConfigurator(from, to *types.Address, value *big.Int, data []byte) *LegacyTxConfigurator {
	return &LegacyTxConfigurator{
		from:  from,
		to:    to,
		value: value,
		data:  data,
	}
}

// WithChainID sets ChainID explicitly, skipping eth_chainId.
func (c *LegacyTxConfigurator) WithChainID(chainID *big.Int) *LegacyTxConfigurator {
	c.chainID = chainID
	return c
}

// WithNonce sets Nonce explicitly, skipping eth_getTransactionCount.
func (c *LegacyTxConfigurator) WithNonce(nonce uint64) *LegacyTxConfigurator {
	c.nonce = &nonce
	return c
}

// WithGasLimit sets GasLimit explicitly, skipping eth_estimateGas.
func (c *LegacyTxConfigurator) WithGasLimit(gasLimit uint64) *LegacyTxConfigurator {
	c.gasLimit = &gasLimit
	return c
}

// WithGasPrice sets GasPrice explicitly, skipping eth_gasPrice.
func (c *LegacyTxConfigurator) WithGasPrice(gasPrice *big.Int) *LegacyTxConfigurator {
	c.gasPrice = gasPrice
	return c
}

// WithNonceBlockTag sets the block eth_getTransactionCount reads when Nonce is nil (default rpc.BlockTagPending).
func (c *LegacyTxConfigurator) WithNonceBlockTag(tag string) *LegacyTxConfigurator {
	c.nonceBlockTag = tag
	return c
}

// WithGasPriceBuffer scales a fetched GasPrice by percent/100 (0 = no buffer); an explicit GasPrice is not scaled.
func (c *LegacyTxConfigurator) WithGasPriceBuffer(percent uint64) *LegacyTxConfigurator {
	c.gasPriceBufferPct = percent
	return c
}

// WithGasLimitBuffer scales an estimated GasLimit by percent/100 (0 = no buffer), capped at MaxTxGas when the estimate is at most MaxTxGas; an explicit GasLimit is not scaled.
func (c *LegacyTxConfigurator) WithGasLimitBuffer(percent uint64) *LegacyTxConfigurator {
	c.gasLimitBufferPct = percent
	return c
}

// WithStateOverride passes override to eth_estimateGas when GasLimit is nil.
func (c *LegacyTxConfigurator) WithStateOverride(override *rpc.StateOverride) *LegacyTxConfigurator {
	c.stateOverride = override
	return c
}

// From returns a copy of the sender.
func (c *LegacyTxConfigurator) From() *types.Address {
	if c == nil || c.from == nil {
		return nil
	}
	return c.from.Copy()
}

// To returns a copy of the recipient, nil for a contract creation.
func (c *LegacyTxConfigurator) To() *types.Address {
	if c == nil || c.to == nil {
		return nil
	}
	return c.to.Copy()
}

// Value returns a copy of the value sent.
func (c *LegacyTxConfigurator) Value() *big.Int {
	if c == nil {
		return nil
	}
	return ops.BigCopy(c.value)
}

// Data returns a copy of the calldata.
func (c *LegacyTxConfigurator) Data() []byte {
	if c == nil {
		return nil
	}
	return bytes.Clone(c.data)
}

// ChainID returns a copy of the chain ID, nil when the Builder should fetch it.
func (c *LegacyTxConfigurator) ChainID() *big.Int {
	if c == nil {
		return nil
	}
	return ops.BigCopy(c.chainID)
}

// Nonce returns a copy of the nonce, nil when the Builder should fetch it.
func (c *LegacyTxConfigurator) Nonce() *uint64 {
	if c == nil || c.nonce == nil {
		return nil
	}
	return new(*c.nonce)
}

// GasLimit returns a copy of the gas limit, nil when the Builder should estimate it.
func (c *LegacyTxConfigurator) GasLimit() *uint64 {
	if c == nil || c.gasLimit == nil {
		return nil
	}
	return new(*c.gasLimit)
}

// GasPrice is nil when the Builder should fetch eth_gasPrice.
func (c *LegacyTxConfigurator) GasPrice() *big.Int {
	if c == nil {
		return nil
	}
	return ops.BigCopy(c.gasPrice)
}

// Configure returns a deep copy of c carrying one call's from, to, value and data, so later changes to c or the inputs do not reach it.
func (c *LegacyTxConfigurator) Configure(from, to *types.Address, value *big.Int, data []byte) (Configurator, error) {
	if c == nil {
		return nil, fmt.Errorf("legacy tx configurator: template is nil")
	}
	if from == nil {
		return nil, fmt.Errorf("legacy tx configurator: from is nil")
	}

	cp := *c
	cp.from, cp.to = from.Copy(), nil
	if to != nil {
		cp.to = to.Copy()
	}
	cp.value = ops.BigCopy(value)
	cp.data = bytes.Clone(data)
	cp.chainID = ops.BigCopy(c.chainID)
	cp.gasPrice = ops.BigCopy(c.gasPrice)
	if c.stateOverride != nil {
		cp.stateOverride = c.stateOverride.Clone()
	}

	return &cp, nil
}

// Builder returns a LegacyTxBuilder.
func (c *LegacyTxConfigurator) Builder() Builder {
	return NewLegacyTxBuilder()
}

// LegacyTxBuilder packs a LegacyTxConfigurator into a type-0 transaction.
type LegacyTxBuilder struct{}

func NewLegacyTxBuilder() *LegacyTxBuilder {
	return new(LegacyTxBuilder)
}

// Build resolves every field cfg leaves nil in one batch and returns the unsigned transaction.
func (b *LegacyTxBuilder) Build(ctx context.Context, cfg Configurator, cli rpc.Client) (core.Transaction, error) {
	v, err := b.BuildLegacy(ctx, cfg, cli)
	if err != nil {
		return nil, err
	}
	return v, nil
}

// BuildLegacy is Build returning the concrete *core.LegacyTx.
func (b *LegacyTxBuilder) BuildLegacy(ctx context.Context, cfg Configurator, cli rpc.Client) (*core.LegacyTx, error) {
	lc, ok := cfg.(*LegacyTxConfigurator)
	if !ok {
		return nil, fmt.Errorf("tx: legacy builder: %w: %T", ErrConfiguratorMismatch, cfg)
	}
	if lc == nil {
		return nil, fmt.Errorf("tx: legacy builder: configurator is nil")
	}

	if lc.from == nil && (lc.nonce == nil || lc.gasLimit == nil) {
		return nil, fmt.Errorf("tx: legacy builder: from is nil but nonce or gasLimit must be fetched")
	}
	if lc.gasLimit == nil {
		if err := lc.stateOverride.Validate(); err != nil {
			return nil, fmt.Errorf("tx: legacy builder: %w", err)
		}
	}

	nonceBlockTag := lc.nonceBlockTag
	if nonceBlockTag == "" {
		nonceBlockTag = rpc.BlockTagPending
	}

	var (
		chainIDHex  string
		nonceHex    string
		gasPriceHex string
		gasLimitHex string
		err         error
	)
	elems := rpc.NewElements()
	if lc.chainID == nil {
		elems.With(rpc.ETHChainID("chainId", &chainIDHex))
	}
	if lc.nonce == nil {
		elems.With(rpc.ETHGetTransactionCount("nonce", lc.from.String(), nonceBlockTag, &nonceHex))
	}
	if lc.gasPrice == nil {
		elems.With(rpc.ETHGasPrice("gasPrice", &gasPriceHex))
	}
	if lc.gasLimit == nil {
		valueHex := encoding.Hex.EncodeUint64(0)
		if lc.value != nil {
			valueHex, err = encoding.Hex.EncodeBig(lc.value)
			if err != nil {
				return nil, fmt.Errorf("tx: value: %w", err)
			}
		}
		args := rpc.NewCallArgs(lc.from.String(), valueHex, encoding.Hex.EncodePrefixed(lc.data))
		if lc.to != nil {
			args.WithTo(lc.to.String())
		}
		if lc.nonce != nil {
			args.WithNonce(encoding.Hex.EncodeUint64(*lc.nonce))
		}
		if lc.gasPrice != nil {
			p, err := encoding.Hex.EncodeBig(lc.gasPrice)
			if err != nil {
				return nil, fmt.Errorf("tx: gasPrice: %w", err)
			}
			args.WithGasPrice(p)
		}
		elems.With(rpc.ETHEstimateGas("gasLimit", args, rpc.BlockTagLatest, lc.stateOverride, &gasLimitHex))
	}

	if elems.Len() > 0 {
		if err := cli.Batch(ctx, elems); err != nil {
			return nil, fmt.Errorf("tx: build legacy tx: %w", err)
		}
	}

	chainID := lc.ChainID()
	if chainID == nil {
		chainID, err = encoding.Hex.DecodeBig(chainIDHex)
		if err != nil {
			return nil, fmt.Errorf("tx: chainId: %w", err)
		}
	}

	nonce := lc.nonce
	if nonce == nil {
		v, err := encoding.Hex.DecodeUint64(nonceHex)
		if err != nil {
			return nil, fmt.Errorf("tx: nonce: %w", err)
		}
		nonce = &v
	}

	gasPrice := lc.GasPrice()
	if gasPrice == nil {
		gasPrice, err = encoding.Hex.DecodeBig(gasPriceHex)
		if err != nil {
			return nil, fmt.Errorf("tx: gasPrice: %w", err)
		}
		if pct := lc.gasPriceBufferPct; pct != 0 && pct != 100 {
			gasPrice = ops.BigMulDiv(gasPrice, pct, 100)
		}
	}

	gasLimit := lc.gasLimit
	if gasLimit == nil {
		n, err := encoding.Hex.DecodeUint64(gasLimitHex)
		if err != nil {
			return nil, fmt.Errorf("tx: gasLimit: %w", err)
		}
		v, err := bufferGasLimit(n, lc.gasLimitBufferPct)
		if err != nil {
			return nil, err
		}
		gasLimit = &v
	}

	return &core.LegacyTx{
		ChainID:  chainID,
		Nonce:    *nonce,
		GasPrice: gasPrice,
		GasLimit: *gasLimit,
		To:       lc.To(),
		Value:    lc.Value(),
		Data:     lc.Data(),
	}, nil
}
