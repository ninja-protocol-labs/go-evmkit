// Package tx builds ready-to-sign transactions, resolving whatever fields the caller did not supply from the chain through an rpc.Client.
//
// A Configurator carries one call (from, to, value, data and any fields set explicitly) together with its type's gas and fee policy;
// LegacyTxConfigurator, DynamicFeeTxConfigurator and SetCodeTxConfigurator each have a matching Builder whose Build fills the rest
// in one batch and returns the unsigned core.Transaction. A configurator also works as a Template: Configure copies it per call,
// which is how bind and the contract packages build transactions without hardcoding a type.
package tx

import (
	"bytes"
	"context"
	"fmt"
	"math/big"
	"math/bits"

	"github.com/ninja-protocol-labs/go-evmkit/core"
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

func (c *LegacyTxConfigurator) From() *types.Address {
	if c == nil || c.from == nil {
		return nil
	}
	return c.from.Copy()
}

func (c *LegacyTxConfigurator) To() *types.Address {
	if c.to == nil {
		return nil
	}
	return c.to.Copy()
}

func (c *LegacyTxConfigurator) Value() *big.Int {
	if c.value == nil {
		return nil
	}
	return new(big.Int).Set(c.value)
}

func (c *LegacyTxConfigurator) Data() []byte {
	return bytes.Clone(c.data)
}

func (c *LegacyTxConfigurator) ChainID() *big.Int {
	if c.chainID == nil {
		return nil
	}
	return new(big.Int).Set(c.chainID)
}

func (c *LegacyTxConfigurator) Nonce() *uint64 {
	if c.nonce == nil {
		return nil
	}
	return new(*c.nonce)
}

func (c *LegacyTxConfigurator) GasLimit() *uint64 {
	if c.gasLimit == nil {
		return nil
	}
	return new(*c.gasLimit)
}

// GasPrice is nil when the Builder should fetch eth_gasPrice.
func (c *LegacyTxConfigurator) GasPrice() *big.Int {
	if c.gasPrice == nil {
		return nil
	}
	return new(big.Int).Set(c.gasPrice)
}

// Configure returns a copy of c carrying one call's from, to, value and data; from is required.
func (c *LegacyTxConfigurator) Configure(from, to *types.Address, value *big.Int, data []byte) (Configurator, error) {
	if c == nil {
		return nil, fmt.Errorf("legacy tx configurator: template is nil")
	}
	if from == nil {
		return nil, fmt.Errorf("legacy tx configurator: from is nil")
	}

	cp := *c
	cp.from = from
	cp.to = to
	cp.value = value
	cp.data = data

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
			gasPrice = new(big.Int).Div(new(big.Int).Mul(gasPrice, new(big.Int).SetUint64(pct)), big.NewInt(100))
		}
	}

	gasLimit := lc.gasLimit
	if gasLimit == nil {
		n, err := encoding.Hex.DecodeUint64(gasLimitHex)
		if err != nil {
			return nil, fmt.Errorf("tx: gasLimit: %w", err)
		}
		v := n
		if pct := lc.gasLimitBufferPct; pct != 0 && pct != 100 {
			hi, lo := bits.Mul64(n, pct)
			switch {
			case hi >= 100 && n <= MaxTxGas:
				v = MaxTxGas
			case hi >= 100:
				return nil, fmt.Errorf("tx: gasLimit: estimate %d buffered by %d%% overflows uint64", n, pct)
			default:
				v, _ = bits.Div64(hi, lo, 100)
				if n <= MaxTxGas && v > MaxTxGas {
					v = MaxTxGas
				}
			}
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
