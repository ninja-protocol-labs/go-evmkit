package tx

import (
	"context"
	"fmt"
	"math/big"
	"math/bits"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type DynamicFeeBuilder struct {
	chainid              *big.Int
	accessList           core.AccessList
	nonce                *uint64
	nonceBlockTag        string
	gasLimit             *uint64
	gasFeeCap            *big.Int
	gasTipCap            *big.Int
	gasLimitBufferPct    uint64
	stateOverride        *rpc.StateOverride
	baseFeeMultiplierPct uint64
	tipPercentile        float64
	tipBlocks            uint64
}

// NewDynamicFeeBuilder returns a Builder producing a DynamicFeeTxConfig.
func NewDynamicFeeBuilder() *DynamicFeeBuilder {
	return &DynamicFeeBuilder{}
}

// AccessList carries list onto every DynamicFeeTxConfig produced by Build.
// Not part of the Builder interface: LegacyTxConfig has no equivalent, so
// this is only reachable while holding a *DynamicFeeBuilder directly.
func (b *DynamicFeeBuilder) AccessList(list core.AccessList) {
	b.accessList = list
}

// ChainID carries id onto every DynamicFeeTxConfig produced by Build.
func (b *DynamicFeeBuilder) ChainID(id *big.Int) {
	b.chainid = id
}

// Nonce carries nonce onto every DynamicFeeTxConfig produced by Build.
func (b *DynamicFeeBuilder) Nonce(nonce uint64) {
	b.nonce = &nonce
}

// NonceBlockTag carries tag onto every DynamicFeeTxConfig produced by Build.
func (b *DynamicFeeBuilder) NonceBlockTag(tag string) {
	b.nonceBlockTag = tag
}

// Limit carries limit onto every DynamicFeeTxConfig produced by Build.
func (b *DynamicFeeBuilder) Limit(limit uint64) {
	b.gasLimit = &limit
}

// Price carries feeCap and tipCap onto every DynamicFeeTxConfig produced by
// Build as GasFeeCap and GasTipCap.
func (b *DynamicFeeBuilder) Price(feeCap, tipCap *big.Int) {
	b.gasFeeCap = feeCap
	b.gasTipCap = tipCap
}

// LimitBuffer carries percent onto every DynamicFeeTxConfig produced by
// Build as its gas limit buffer (see DynamicFeeTxConfig.WithGasLimitBuffer).
func (b *DynamicFeeBuilder) LimitBuffer(percent uint64) {
	b.gasLimitBufferPct = percent
}

// StateOverride carries override onto every DynamicFeeTxConfig produced by Build as the eth_estimateGas state override.
func (b *DynamicFeeBuilder) StateOverride(override *rpc.StateOverride) {
	b.stateOverride = override
}

// PriceBuffer carries percent onto every DynamicFeeTxConfig produced by
// Build as its base fee multiplier (see DynamicFeeTxConfig.WithBaseFeeMultiplier).
func (b *DynamicFeeBuilder) PriceBuffer(percent uint64) {
	b.baseFeeMultiplierPct = percent
}

// TipPercentile sets the eth_feeHistory window Pack reads GasTipCap from: the median of the last blocks' tips at percentile (0 means 50 and 10).
func (b *DynamicFeeBuilder) TipPercentile(percentile float64, blocks uint64) {
	b.tipPercentile = percentile
	b.tipBlocks = blocks
}

func (b *DynamicFeeBuilder) Build(from, to *types.Address, value *big.Int, data []byte) Packer {
	c := NewDynamicFeeTxConfig(from, to, value, data).
		WithChainID(b.chainid).
		WithAccessList(b.accessList).
		WithGasLimitBuffer(b.gasLimitBufferPct).
		WithStateOverride(b.stateOverride).
		WithBaseFeeMultiplier(b.baseFeeMultiplierPct).
		WithTipPercentile(b.tipPercentile, b.tipBlocks)

	if b.nonce != nil {
		c = c.WithNonce(*b.nonce)
	}

	if b.nonceBlockTag != "" {
		c = c.WithNonceBlockTag(b.nonceBlockTag)
	}

	if b.gasLimit != nil {
		c = c.WithGasLimit(*b.gasLimit)
	}

	if b.gasFeeCap != nil {
		c = c.WithGasFeeCap(b.gasFeeCap)
	}

	if b.gasTipCap != nil {
		c = c.WithGasTipCap(b.gasTipCap)
	}

	return c
}

// defaultBaseFeeMultiplierPct is applied to a fetched base fee when
// computing GasFeeCap, so the cap stays valid as the base fee rises across
// several blocks before inclusion.
const defaultBaseFeeMultiplierPct = 200

// DynamicFeeTxConfig builds a type-2 (EIP-1559) transaction. From, To,
// Value and Data are fixed at construction; AccessList, ChainID, Nonce,
// GasTipCap, GasFeeCap and GasLimit are resolved by Pack unless set
// explicitly via the With* methods.
type DynamicFeeTxConfig struct {
	from       *types.Address
	to         *types.Address
	value      *big.Int
	data       []byte
	accessList core.AccessList

	chainID   *big.Int
	nonce     *uint64
	gasTipCap *big.Int
	gasFeeCap *big.Int
	gasLimit  *uint64

	nonceBlockTag        string
	baseFeeMultiplierPct uint64
	tipPercentile        float64
	tipBlocks            uint64
	gasLimitBufferPct    uint64
	stateOverride        *rpc.StateOverride
}

// NewDynamicFeeTxConfig returns a DynamicFeeTxConfig sending value and data
// from from to to. to may be nil for a contract creation.
func NewDynamicFeeTxConfig(from, to *types.Address, value *big.Int, data []byte) *DynamicFeeTxConfig {
	return &DynamicFeeTxConfig{
		from:  from,
		to:    to,
		value: value,
		data:  data,
	}
}

// WithAccessList sets AccessList. The default is nil (empty).
func (c *DynamicFeeTxConfig) WithAccessList(accessList core.AccessList) *DynamicFeeTxConfig {
	c.accessList = accessList
	return c
}

// WithChainID sets ChainID explicitly, skipping eth_chainId in Pack.
func (c *DynamicFeeTxConfig) WithChainID(chainID *big.Int) *DynamicFeeTxConfig {
	c.chainID = chainID
	return c
}

// WithNonce sets Nonce explicitly, skipping eth_getTransactionCount in Pack.
func (c *DynamicFeeTxConfig) WithNonce(nonce uint64) *DynamicFeeTxConfig {
	c.nonce = &nonce
	return c
}

// WithNonceBlockTag sets the block parameter Pack passes to
// eth_getTransactionCount when Nonce is not set explicitly (default
// rpc.BlockTagPending).
func (c *DynamicFeeTxConfig) WithNonceBlockTag(tag string) *DynamicFeeTxConfig {
	c.nonceBlockTag = tag
	return c
}

// WithGasTipCap sets GasTipCap (maxPriorityFeePerGas) explicitly, skipping
// eth_maxPriorityFeePerGas in Pack.
func (c *DynamicFeeTxConfig) WithGasTipCap(gasTipCap *big.Int) *DynamicFeeTxConfig {
	c.gasTipCap = gasTipCap
	return c
}

// WithGasFeeCap sets GasFeeCap (maxFeePerGas) explicitly, skipping the base
// fee lookup in Pack.
func (c *DynamicFeeTxConfig) WithGasFeeCap(gasFeeCap *big.Int) *DynamicFeeTxConfig {
	c.gasFeeCap = gasFeeCap
	return c
}

// WithBaseFeeMultiplier sets a fetched GasFeeCap to nextBaseFee*percent/100 + GasTipCap (default 200); no effect with WithGasFeeCap.
func (c *DynamicFeeTxConfig) WithBaseFeeMultiplier(percent uint64) *DynamicFeeTxConfig {
	c.baseFeeMultiplierPct = percent
	return c
}

// WithTipPercentile sets the eth_feeHistory window: GasTipCap is the median of the last blocks' tips at percentile, at least eth_maxPriorityFeePerGas; zero values default to 50 and 10.
func (c *DynamicFeeTxConfig) WithTipPercentile(percentile float64, blocks uint64) *DynamicFeeTxConfig {
	c.tipPercentile = percentile
	c.tipBlocks = blocks
	return c
}

// WithGasLimit sets GasLimit explicitly, skipping eth_estimateGas in Pack.
func (c *DynamicFeeTxConfig) WithGasLimit(gasLimit uint64) *DynamicFeeTxConfig {
	c.gasLimit = &gasLimit
	return c
}

// WithGasLimitBuffer scales an estimated GasLimit by percent/100 (0 = no buffer), capped at MaxTxGas; WithGasLimit is not scaled.
func (c *DynamicFeeTxConfig) WithGasLimitBuffer(percent uint64) *DynamicFeeTxConfig {
	c.gasLimitBufferPct = percent
	return c
}

// WithStateOverride passes override to eth_estimateGas when GasLimit isn't set explicitly.
func (c *DynamicFeeTxConfig) WithStateOverride(override *rpc.StateOverride) *DynamicFeeTxConfig {
	c.stateOverride = override
	return c
}

// Pack resolves every field not already set via a With* method against
// client, in a single batch, and returns the unsigned transaction.
func (c *DynamicFeeTxConfig) Pack(ctx context.Context, client rpc.Client) (core.Transaction, error) {
	if c.gasLimit == nil {
		if err := c.stateOverride.Validate(); err != nil {
			return nil, fmt.Errorf("tx: gasLimit: %w", err)
		}
	}

	nonceBlockTag := c.nonceBlockTag
	if nonceBlockTag == "" {
		nonceBlockTag = rpc.BlockTagPending
	}

	percentile, blocks, err := resolveTipPercentile(c.tipPercentile, c.tipBlocks)
	if err != nil {
		return nil, err
	}

	needsFeeHistory := c.gasTipCap == nil || c.gasFeeCap == nil

	var (
		chainIDHex  string
		nonceHex    string
		tipHex      string
		feeHistory  map[string]any
		gasLimitHex string
	)

	elems := rpc.Elements{}
	if c.chainID == nil {
		elems.With(rpc.ETHChainID("chainId", &chainIDHex))
	}
	if c.nonce == nil {
		elems.With(rpc.ETHGetTransactionCount("nonce", c.from.String(), nonceBlockTag, &nonceHex))
	}
	if needsFeeHistory {
		elems.With(rpc.ETHFeeHistory("feeHistory", encoding.Hex.EncodeUint64(blocks), rpc.BlockTagLatest, []float64{percentile}, &feeHistory))
	}
	if c.gasTipCap == nil {
		elems.With(rpc.ETHMaxPriorityFeePerGas("gasTipCap", &tipHex))
	}
	if c.gasLimit == nil {
		valueHex := encoding.Hex.EncodeUint64(0)
		if c.value != nil {
			valueHex, err = encoding.Hex.EncodeBig(c.value)
			if err != nil {
				return nil, fmt.Errorf("tx: value: %w", err)
			}
		}
		callParams := map[string]any{
			"from":  c.from.String(),
			"value": valueHex,
			"data":  encoding.Hex.EncodePrefixed(c.data),
		}
		if c.to != nil {
			callParams["to"] = c.to.String()
		}
		if len(c.accessList) > 0 {
			callParams["accessList"] = accessListToRPC(c.accessList)
		}
		elems.With(rpc.ETHEstimateGas("gasLimit", callParams, rpc.BlockTagLatest, c.stateOverride, &gasLimitHex))
	}

	if elems.Len() > 0 {
		if err := client.Batch(ctx, elems); err != nil {
			return nil, fmt.Errorf("tx: pack dynamic fee tx: %w", err)
		}
	}

	chainID := c.chainID
	if chainID == nil {
		chainID, err = encoding.Hex.DecodeBig(chainIDHex)
		if err != nil {
			return nil, fmt.Errorf("tx: chainId: %w", err)
		}
	}

	nonce := c.nonce
	if nonce == nil {
		v, err := encoding.Hex.DecodeUint64(nonceHex)
		if err != nil {
			return nil, fmt.Errorf("tx: nonce: %w", err)
		}
		nonce = &v
	}

	gasTipCap, gasFeeCap := c.gasTipCap, c.gasFeeCap
	if needsFeeHistory {
		historyTip, nextBaseFee, err := parseFeeHistory(feeHistory)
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
			mult := c.baseFeeMultiplierPct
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

	gasLimit := c.gasLimit
	if gasLimit == nil {
		n, err := encoding.Hex.DecodeUint64(gasLimitHex)
		if err != nil {
			return nil, fmt.Errorf("tx: gasLimit: %w", err)
		}
		v := n
		if pct := c.gasLimitBufferPct; pct != 0 && pct != 100 {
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
		To:         c.to,
		Value:      c.value,
		Data:       c.data,
		AccessList: c.accessList,
	}, nil
}

// accessListToRPC converts al to the JSON-RPC accessList shape:
// [{"address": "0x...", "storageKeys": ["0x...", ...]}, ...].
func accessListToRPC(al core.AccessList) []map[string]any {
	out := make([]map[string]any, len(al))
	for i, tuple := range al {
		keys := make([]string, len(tuple.StorageKeys))
		for j, k := range tuple.StorageKeys {
			keys[j] = k.String()
		}
		out[i] = map[string]any{
			"address":     tuple.Address.String(),
			"storageKeys": keys,
		}
	}
	return out
}
