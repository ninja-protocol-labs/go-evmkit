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

// From returns a copy of the sender.
func (c *DynamicFeeTxConfigurator) From() *types.Address {
	if c == nil || c.from == nil {
		return nil
	}
	return c.from.Copy()
}

// To returns a copy of the recipient, nil for a contract creation.
func (c *DynamicFeeTxConfigurator) To() *types.Address {
	if c == nil || c.to == nil {
		return nil
	}
	return c.to.Copy()
}

// Value returns a copy of the value sent.
func (c *DynamicFeeTxConfigurator) Value() *big.Int {
	if c == nil {
		return nil
	}
	return ops.BigCopy(c.value)
}

// Data returns a copy of the calldata.
func (c *DynamicFeeTxConfigurator) Data() []byte {
	if c == nil {
		return nil
	}
	return bytes.Clone(c.data)
}

// ChainID returns a copy of the chain ID, nil when the Builder should fetch it.
func (c *DynamicFeeTxConfigurator) ChainID() *big.Int {
	if c == nil {
		return nil
	}
	return ops.BigCopy(c.chainID)
}

// Nonce returns a copy of the nonce, nil when the Builder should fetch it.
func (c *DynamicFeeTxConfigurator) Nonce() *uint64 {
	if c == nil || c.nonce == nil {
		return nil
	}
	return new(*c.nonce)
}

// GasLimit returns a copy of the gas limit, nil when the Builder should estimate it.
func (c *DynamicFeeTxConfigurator) GasLimit() *uint64 {
	if c == nil || c.gasLimit == nil {
		return nil
	}
	return new(*c.gasLimit)
}

// GasTipCap is nil when the Builder should fetch it.
func (c *DynamicFeeTxConfigurator) GasTipCap() *big.Int {
	if c == nil {
		return nil
	}
	return ops.BigCopy(c.gasTipCap)
}

// GasFeeCap is nil when the Builder should derive it from the next base fee.
func (c *DynamicFeeTxConfigurator) GasFeeCap() *big.Int {
	if c == nil {
		return nil
	}
	return ops.BigCopy(c.gasFeeCap)
}

// AccessList returns a copy of the access list.
func (c *DynamicFeeTxConfigurator) AccessList() core.AccessList {
	if c == nil {
		return nil
	}
	return c.accessList.Copy()
}

// Configure returns a deep copy of c carrying one call's from, to, value and data, so later changes to c or the inputs do not reach it.
func (c *DynamicFeeTxConfigurator) Configure(from, to *types.Address, value *big.Int, data []byte) (Configurator, error) {
	if c == nil {
		return nil, fmt.Errorf("dynamic fee tx configurator: template is nil")
	}
	if from == nil {
		return nil, fmt.Errorf("dynamic fee tx configurator: from is nil")
	}

	cp := *c
	cp.from, cp.to = from.Copy(), nil
	if to != nil {
		cp.to = to.Copy()
	}
	cp.value = ops.BigCopy(value)
	cp.data = bytes.Clone(data)
	cp.chainID = ops.BigCopy(c.chainID)
	cp.gasTipCap = ops.BigCopy(c.gasTipCap)
	cp.gasFeeCap = ops.BigCopy(c.gasFeeCap)
	cp.accessList = c.accessList.Copy()
	if c.stateOverride != nil {
		cp.stateOverride = c.stateOverride.Clone()
	}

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
	v, err := b.BuildDynamicFee(ctx, cfg, cli)
	if err != nil {
		return nil, err
	}
	return v, nil
}

// BuildDynamicFee is Build returning the concrete *core.DynamicFeeTx.
func (b *DynamicFeeTxBuilder) BuildDynamicFee(ctx context.Context, cfg Configurator, cli rpc.Client) (*core.DynamicFeeTx, error) {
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
		if dc.nonce != nil {
			args.WithNonce(encoding.Hex.EncodeUint64(*dc.nonce))
		}
		// A tip without a fee cap fails node checks, so fees are sent only with the cap.
		if dc.gasFeeCap != nil {
			fc, err := encoding.Hex.EncodeBig(dc.gasFeeCap)
			if err != nil {
				return nil, fmt.Errorf("tx: gasFeeCap: %w", err)
			}
			args.WithMaxFeePerGas(fc)
			if dc.gasTipCap != nil {
				tc, err := encoding.Hex.EncodeBig(dc.gasTipCap)
				if err != nil {
					return nil, fmt.Errorf("tx: gasTipCap: %w", err)
				}
				args.WithMaxPriorityFeePerGas(tc)
			}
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
			if ops.BigGt(historyTip, gasTipCap) {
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
				baseFee = ops.BigMulDiv(nextBaseFee, mult, 100)
			}
			gasFeeCap = ops.BigAdd(baseFee, gasTipCap)
		}
	}

	gasLimit := dc.gasLimit
	if gasLimit == nil {
		n, err := encoding.Hex.DecodeUint64(gasLimitHex)
		if err != nil {
			return nil, fmt.Errorf("tx: gasLimit: %w", err)
		}
		v, err := bufferGasLimit(n, dc.gasLimitBufferPct)
		if err != nil {
			return nil, err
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
