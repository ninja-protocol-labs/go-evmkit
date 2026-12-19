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

// defaultBaseFeeMultiplierPct scales a fetched base fee when computing GasFeeCap, so the cap survives base fee rises before inclusion.
const defaultBaseFeeMultiplierPct = 200

// DynamicFeeTxConfigurator carries one type-2 (EIP-1559) call; ChainID, Nonce, GasLimit, GasTipCap and GasFeeCap left nil are resolved by the Builder.
type DynamicFeeTxConfigurator struct {
	from       *types.Address
	to         *types.Address
	value      *big.Int
	data       []byte
	accessList core.AccessList

	chainID   *big.Int
	nonce     *uint64
	gasLimit  *uint64
	gasTipCap *big.Int
	gasFeeCap *big.Int

	nonceBlockTag        string
	baseFeeMultiplierPct uint64
	tipPercentile        float64
	tipBlocks            uint64
	gasLimitBufferPct    uint64
	stateOverride        *rpc.StateOverride
}

// NewDynamicFeeTxConfigurator returns a DynamicFeeTxConfigurator sending value and data from from to to; a nil to deploys a contract.
func NewDynamicFeeTxConfigurator(from, to *types.Address, value *big.Int, data []byte) *DynamicFeeTxConfigurator {
	return &DynamicFeeTxConfigurator{
		from:  from,
		to:    to,
		value: value,
		data:  data,
	}
}

// WithChainID sets ChainID explicitly, skipping eth_chainId.
func (c *DynamicFeeTxConfigurator) WithChainID(chainID *big.Int) *DynamicFeeTxConfigurator {
	c.chainID = chainID
	return c
}

// WithNonce sets Nonce explicitly, skipping eth_getTransactionCount.
func (c *DynamicFeeTxConfigurator) WithNonce(nonce uint64) *DynamicFeeTxConfigurator {
	c.nonce = &nonce
	return c
}

// WithGasLimit sets GasLimit explicitly, skipping eth_estimateGas.
func (c *DynamicFeeTxConfigurator) WithGasLimit(gasLimit uint64) *DynamicFeeTxConfigurator {
	c.gasLimit = &gasLimit
	return c
}

// WithGasTipCap sets GasTipCap (maxPriorityFeePerGas) explicitly, skipping eth_maxPriorityFeePerGas.
func (c *DynamicFeeTxConfigurator) WithGasTipCap(gasTipCap *big.Int) *DynamicFeeTxConfigurator {
	c.gasTipCap = gasTipCap
	return c
}

// WithGasFeeCap sets GasFeeCap (maxFeePerGas) explicitly, skipping the base fee lookup.
func (c *DynamicFeeTxConfigurator) WithGasFeeCap(gasFeeCap *big.Int) *DynamicFeeTxConfigurator {
	c.gasFeeCap = gasFeeCap
	return c
}

// WithAccessList sets AccessList (default empty).
func (c *DynamicFeeTxConfigurator) WithAccessList(accessList core.AccessList) *DynamicFeeTxConfigurator {
	c.accessList = accessList
	return c
}

// WithNonceBlockTag sets the block eth_getTransactionCount reads when Nonce is nil (default rpc.BlockTagPending).
func (c *DynamicFeeTxConfigurator) WithNonceBlockTag(tag string) *DynamicFeeTxConfigurator {
	c.nonceBlockTag = tag
	return c
}

// WithBaseFeeMultiplier sets a fetched GasFeeCap to nextBaseFee*percent/100 + GasTipCap (default 200); an explicit GasFeeCap is kept.
func (c *DynamicFeeTxConfigurator) WithBaseFeeMultiplier(percent uint64) *DynamicFeeTxConfigurator {
	c.baseFeeMultiplierPct = percent
	return c
}

// WithTipPercentile sets the eth_feeHistory window: GasTipCap is the median of the last blocks' tips at percentile, at least eth_maxPriorityFeePerGas; zero values default to 50 and 10.
func (c *DynamicFeeTxConfigurator) WithTipPercentile(percentile float64, blocks uint64) *DynamicFeeTxConfigurator {
	c.tipPercentile = percentile
	c.tipBlocks = blocks
	return c
}

// WithGasLimitBuffer scales an estimated GasLimit by percent/100 (0 = no buffer), capped at MaxTxGas when the estimate is at most MaxTxGas; an explicit GasLimit is not scaled.
func (c *DynamicFeeTxConfigurator) WithGasLimitBuffer(percent uint64) *DynamicFeeTxConfigurator {
	c.gasLimitBufferPct = percent
	return c
}

// WithStateOverride passes override to eth_estimateGas when GasLimit is nil.
func (c *DynamicFeeTxConfigurator) WithStateOverride(override *rpc.StateOverride) *DynamicFeeTxConfigurator {
	c.stateOverride = override
	return c
}

func (c *DynamicFeeTxConfigurator) From() *types.Address {
	if c == nil || c.from == nil {
		return nil
	}
	return c.from.Copy()
}

func (c *DynamicFeeTxConfigurator) To() *types.Address {
	if c.to == nil {
		return nil
	}
	return c.to.Copy()
}

func (c *DynamicFeeTxConfigurator) Value() *big.Int {
	if c.value == nil {
		return nil
	}
	return new(big.Int).Set(c.value)
}

func (c *DynamicFeeTxConfigurator) Data() []byte {
	return bytes.Clone(c.data)
}

func (c *DynamicFeeTxConfigurator) ChainID() *big.Int {
	if c.chainID == nil {
		return nil
	}
	return new(big.Int).Set(c.chainID)
}

func (c *DynamicFeeTxConfigurator) Nonce() *uint64 {
	if c.nonce == nil {
		return nil
	}
	return new(*c.nonce)
}

func (c *DynamicFeeTxConfigurator) GasLimit() *uint64 {
	if c.gasLimit == nil {
		return nil
	}
	return new(*c.gasLimit)
}

// GasTipCap is nil when the Builder should fetch it.
func (c *DynamicFeeTxConfigurator) GasTipCap() *big.Int {
	if c.gasTipCap == nil {
		return nil
	}
	return new(big.Int).Set(c.gasTipCap)
}

// GasFeeCap is nil when the Builder should derive it from the next base fee.
func (c *DynamicFeeTxConfigurator) GasFeeCap() *big.Int {
	if c.gasFeeCap == nil {
		return nil
	}
	return new(big.Int).Set(c.gasFeeCap)
}

func (c *DynamicFeeTxConfigurator) AccessList() core.AccessList {
	return c.accessList.Copy()
}

// Configure returns a copy of c carrying one call's from, to, value and data; from is required.
func (c *DynamicFeeTxConfigurator) Configure(from, to *types.Address, value *big.Int, data []byte) (Configurator, error) {
	if c == nil {
		return nil, fmt.Errorf("dynamic fee tx configurator: template is nil")
	}
	if from == nil {
		return nil, fmt.Errorf("dynamic fee tx configurator: from is nil")
	}

	cp := *c
	cp.from = from
	cp.to = to
	cp.value = value
	cp.data = data

	return &cp, nil
}

// Builder returns a DynamicFeeTxBuilder.
func (c *DynamicFeeTxConfigurator) Builder() Builder {
	return NewDynamicFeeTxBuilder()
}

// DynamicFeeTxBuilder packs a DynamicFeeTxConfigurator into a type-2 transaction.
type DynamicFeeTxBuilder struct{}

func NewDynamicFeeTxBuilder() *DynamicFeeTxBuilder {
	return new(DynamicFeeTxBuilder)
}

// Build resolves every field cfg leaves nil in one batch and returns the unsigned transaction.
func (b *DynamicFeeTxBuilder) Build(ctx context.Context, cfg Configurator, cli rpc.Client) (core.Transaction, error) {
	dc, ok := cfg.(*DynamicFeeTxConfigurator)
	if !ok {
		return nil, fmt.Errorf("tx: dynamic fee builder: %w: %T", ErrConfiguratorMismatch, cfg)
	}
	if dc == nil {
		return nil, fmt.Errorf("tx: dynamic fee builder: configurator is nil")
	}

	if dc.from == nil && (dc.nonce == nil || dc.gasLimit == nil) {
		return nil, fmt.Errorf("tx: dynamic fee builder: from is nil but nonce or gasLimit must be fetched")
	}
	if dc.gasLimit == nil {
		if err := dc.stateOverride.Validate(); err != nil {
			return nil, fmt.Errorf("tx: dynamic fee builder: %w", err)
		}
	}

	nonceBlockTag := dc.nonceBlockTag
	if nonceBlockTag == "" {
		nonceBlockTag = rpc.BlockTagPending
	}

	percentile, blocks, err := resolveTipPercentile(dc.tipPercentile, dc.tipBlocks)
	if err != nil {
		return nil, err
	}

	var (
		chainIDHex  string
		nonceHex    string
		tipHex      string
		feeHistory  rpc.FeeHistory
		gasLimitHex string
	)
	needsFeeHistory := dc.gasTipCap == nil || dc.gasFeeCap == nil
	elems := rpc.NewElements()
	if dc.chainID == nil {
		elems.With(rpc.ETHChainID("chainId", &chainIDHex))
	}
	if dc.nonce == nil {
		elems.With(rpc.ETHGetTransactionCount("nonce", dc.from.String(), nonceBlockTag, &nonceHex))
	}
	if needsFeeHistory {
		elems.With(rpc.ETHFeeHistory("feeHistory", encoding.Hex.EncodeUint64(blocks), rpc.BlockTagLatest, []float64{percentile}, &feeHistory))
	}
	if dc.gasTipCap == nil {
		elems.With(rpc.ETHMaxPriorityFeePerGas("gasTipCap", &tipHex))
	}
	if dc.gasLimit == nil {
		valueHex := encoding.Hex.EncodeUint64(0)
		if dc.value != nil {
			valueHex, err = encoding.Hex.EncodeBig(dc.value)
			if err != nil {
				return nil, fmt.Errorf("tx: value: %w", err)
			}
		}
		args := rpc.NewCallArgs(dc.from.String(), valueHex, encoding.Hex.EncodePrefixed(dc.data)).WithAccessList(dc.accessList)
		if dc.to != nil {
			args.WithTo(dc.to.String())
		}
		elems.With(rpc.ETHEstimateGas("gasLimit", args, rpc.BlockTagLatest, dc.stateOverride, &gasLimitHex))
	}

	if elems.Len() > 0 {
		if err := cli.Batch(ctx, elems); err != nil {
			return nil, fmt.Errorf("tx: build dynamic fee tx: %w", err)
		}
	}

	chainID := dc.ChainID()
	if chainID == nil {
		chainID, err = encoding.Hex.DecodeBig(chainIDHex)
		if err != nil {
			return nil, fmt.Errorf("tx: chainId: %w", err)
		}
	}

	nonce := dc.nonce
	if nonce == nil {
		v, err := encoding.Hex.DecodeUint64(nonceHex)
		if err != nil {
			return nil, fmt.Errorf("tx: nonce: %w", err)
		}
		nonce = &v
	}

	gasTipCap, gasFeeCap := dc.GasTipCap(), dc.GasFeeCap()
	if needsFeeHistory {
		historyTip, nextBaseFee, err := feeHistoryTips(&feeHistory)
		if err != nil {
			return nil, err
		}

		if gasTipCap == nil {
			gasTipCap, err = encoding.Hex.DecodeBig(tipHex)
			if err != nil {
				return nil, fmt.Errorf("tx: gasTipCap: %w", err)
			}
			if historyTip != nil && historyTip.Cmp(gasTipCap) > 0 {
				gasTipCap = historyTip
			}
		}

		if gasFeeCap == nil {
			mult := dc.baseFeeMultiplierPct
			if mult == 0 {
				mult = defaultBaseFeeMultiplierPct
			}
			baseFee := nextBaseFee
			if mult != 100 {
				baseFee = new(big.Int).Div(new(big.Int).Mul(nextBaseFee, new(big.Int).SetUint64(mult)), big.NewInt(100))
			}
			gasFeeCap = new(big.Int).Add(baseFee, gasTipCap)
		}
	}

	gasLimit := dc.gasLimit
	if gasLimit == nil {
		n, err := encoding.Hex.DecodeUint64(gasLimitHex)
		if err != nil {
			return nil, fmt.Errorf("tx: gasLimit: %w", err)
		}
		v := n
		if pct := dc.gasLimitBufferPct; pct != 0 && pct != 100 {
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

	return &core.DynamicFeeTx{
		ChainID:    chainID,
		Nonce:      *nonce,
		GasTipCap:  gasTipCap,
		GasFeeCap:  gasFeeCap,
		GasLimit:   *gasLimit,
		To:         dc.To(),
		Value:      dc.Value(),
		Data:       dc.Data(),
		AccessList: dc.AccessList(),
	}, nil
}
