package tx

import (
	"context"
	"errors"
	"fmt"
	"math"
	"math/big"
	"math/bits"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/rlp"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

var (
	ErrAuthorizationChainID = errors.New("authorization chain id does not match the tx chain id")
	ErrAuthorizationNonce   = errors.New("self-sponsored authorization nonce must follow the tx nonce and earlier self authorizations")
)

type SetCodeBuilder struct {
	authorizationList    []core.Authorization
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
	extraGas             uint64
}

// NewSetCodeBuilder returns a Builder producing a SetCodeTxConfig with the given authorization list.
func NewSetCodeBuilder(authorizationList []core.Authorization) *SetCodeBuilder {
	return &SetCodeBuilder{
		authorizationList: authorizationList,
	}
}

// AccessList carries list onto every SetCodeTxConfig produced by Build (not part of the Builder interface).
func (b *SetCodeBuilder) AccessList(list core.AccessList) {
	b.accessList = list
}

// ChainID carries id onto every SetCodeTxConfig produced by Build.
func (b *SetCodeBuilder) ChainID(id *big.Int) {
	b.chainid = id
}

// Nonce carries nonce onto every SetCodeTxConfig produced by Build.
func (b *SetCodeBuilder) Nonce(nonce uint64) {
	b.nonce = &nonce
}

// NonceBlockTag carries tag onto every SetCodeTxConfig produced by Build.
func (b *SetCodeBuilder) NonceBlockTag(tag string) {
	b.nonceBlockTag = tag
}

// Limit carries limit onto every SetCodeTxConfig produced by Build.
func (b *SetCodeBuilder) Limit(limit uint64) {
	b.gasLimit = &limit
}

// Price carries feeCap and tipCap onto every SetCodeTxConfig produced by Build as GasFeeCap and GasTipCap.
func (b *SetCodeBuilder) Price(feeCap, tipCap *big.Int) {
	b.gasFeeCap = feeCap
	b.gasTipCap = tipCap
}

// LimitBuffer carries percent onto every SetCodeTxConfig produced by Build as its gas limit buffer.
func (b *SetCodeBuilder) LimitBuffer(percent uint64) {
	b.gasLimitBufferPct = percent
}

// StateOverride carries override onto every SetCodeTxConfig produced by Build as the eth_estimateGas state override.
func (b *SetCodeBuilder) StateOverride(override *rpc.StateOverride) {
	b.stateOverride = override
}

// PriceBuffer carries percent onto every SetCodeTxConfig produced by Build as its base fee multiplier.
func (b *SetCodeBuilder) PriceBuffer(percent uint64) {
	b.baseFeeMultiplierPct = percent
}

// TipPercentile sets the eth_feeHistory window Pack reads GasTipCap from: the median of the last blocks' tips at percentile (0 means 50 and 10).
func (b *SetCodeBuilder) TipPercentile(percentile float64, blocks uint64) {
	b.tipPercentile = percentile
	b.tipBlocks = blocks
}

// ExtraGas carries gas onto every SetCodeTxConfig produced by Build; see WithExtraGas.
func (b *SetCodeBuilder) ExtraGas(gas uint64) {
	b.extraGas = gas
}

func (b *SetCodeBuilder) Build(from, to *types.Address, value *big.Int, data []byte) Packer {
	c := NewSetCodeTxConfig(from, to, value, data, b.authorizationList).
		WithChainID(b.chainid).
		WithAccessList(b.accessList).
		WithGasLimitBuffer(b.gasLimitBufferPct).
		WithStateOverride(b.stateOverride).
		WithBaseFeeMultiplier(b.baseFeeMultiplierPct).
		WithTipPercentile(b.tipPercentile, b.tipBlocks).
		WithExtraGas(b.extraGas)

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

// SetCodeTxConfig builds a type-4 (EIP-7702) transaction; fields not set via With* are resolved by Pack.
type SetCodeTxConfig struct {
	from          *types.Address
	to            *types.Address
	value         *big.Int
	data          []byte
	accessList    core.AccessList
	authorization []core.Authorization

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
	extraGas             uint64
}

// NewSetCodeTxConfig returns a SetCodeTxConfig from from to to; to and a non-empty authorizationList are required.
func NewSetCodeTxConfig(from, to *types.Address, value *big.Int, data []byte, authorizationList []core.Authorization) *SetCodeTxConfig {
	return &SetCodeTxConfig{
		from:          from,
		to:            to,
		value:         value,
		data:          data,
		authorization: authorizationList,
	}
}

// WithAccessList sets AccessList. The default is nil (empty).
func (c *SetCodeTxConfig) WithAccessList(accessList core.AccessList) *SetCodeTxConfig {
	c.accessList = accessList
	return c
}

// WithChainID sets ChainID explicitly, skipping eth_chainId in Pack.
func (c *SetCodeTxConfig) WithChainID(chainID *big.Int) *SetCodeTxConfig {
	c.chainID = chainID
	return c
}

// WithNonce sets Nonce explicitly, skipping eth_getTransactionCount in Pack.
func (c *SetCodeTxConfig) WithNonce(nonce uint64) *SetCodeTxConfig {
	c.nonce = &nonce
	return c
}

// WithNonceBlockTag sets the eth_getTransactionCount block tag used when Nonce is unset (default pending).
func (c *SetCodeTxConfig) WithNonceBlockTag(tag string) *SetCodeTxConfig {
	c.nonceBlockTag = tag
	return c
}

// WithGasTipCap sets GasTipCap explicitly, skipping eth_maxPriorityFeePerGas in Pack.
func (c *SetCodeTxConfig) WithGasTipCap(gasTipCap *big.Int) *SetCodeTxConfig {
	c.gasTipCap = gasTipCap
	return c
}

// WithGasFeeCap sets GasFeeCap explicitly, skipping the base fee lookup in Pack.
func (c *SetCodeTxConfig) WithGasFeeCap(gasFeeCap *big.Int) *SetCodeTxConfig {
	c.gasFeeCap = gasFeeCap
	return c
}

// WithBaseFeeMultiplier sets a fetched GasFeeCap to nextBaseFee*percent/100 + GasTipCap (default 200); no effect with WithGasFeeCap.
func (c *SetCodeTxConfig) WithBaseFeeMultiplier(percent uint64) *SetCodeTxConfig {
	c.baseFeeMultiplierPct = percent
	return c
}

// WithTipPercentile sets the eth_feeHistory window: GasTipCap is the median of the last blocks' tips at percentile, at least eth_maxPriorityFeePerGas; zero values default to 50 and 10.
func (c *SetCodeTxConfig) WithTipPercentile(percentile float64, blocks uint64) *SetCodeTxConfig {
	c.tipPercentile = percentile
	c.tipBlocks = blocks
	return c
}

// WithGasLimit sets GasLimit explicitly, skipping eth_estimateGas in Pack.
func (c *SetCodeTxConfig) WithGasLimit(gasLimit uint64) *SetCodeTxConfig {
	c.gasLimit = &gasLimit
	return c
}

// WithGasLimitBuffer scales an estimated GasLimit by percent/100 (0 = no buffer), capped at MaxTxGas.
func (c *SetCodeTxConfig) WithGasLimitBuffer(percent uint64) *SetCodeTxConfig {
	c.gasLimitBufferPct = percent
	return c
}

// WithStateOverride passes override to eth_estimateGas when GasLimit isn't set explicitly.
func (c *SetCodeTxConfig) WithStateOverride(override *rpc.StateOverride) *SetCodeTxConfig {
	c.stateOverride = override
	return c
}

// WithExtraGas adds gas to the eth_estimateGas result before the buffer, for costs the node's estimate misses; no effect with WithGasLimit.
func (c *SetCodeTxConfig) WithExtraGas(gas uint64) *SetCodeTxConfig {
	c.extraGas = gas
	return c
}

// Pack resolves unset fields in one batch, estimating gas with the signed authorizationList, and returns the unsigned tx.
func (c *SetCodeTxConfig) Pack(ctx context.Context, client rpc.Client) (core.Transaction, error) {
	var authorizationList []map[string]any
	if c.gasLimit == nil {
		if err := c.stateOverride.Validate(); err != nil {
			return nil, fmt.Errorf("tx: gasLimit: %w", err)
		}
		authorizationList = make([]map[string]any, len(c.authorization))
		for i, auth := range c.authorization {
			if auth.Address == nil {
				return nil, fmt.Errorf("tx: gasLimit: authorization %d: address is required", i)
			}
			if auth.Signature.IsZero() {
				return nil, fmt.Errorf("tx: gasLimit: authorization %d: %w", i, core.ErrUnsigned)
			}
			yParity, err := rlp.RecoveryID(auth.Signature)
			if err != nil {
				return nil, fmt.Errorf("tx: gasLimit: authorization %d: %w", i, err)
			}
			if auth.ChainID == nil {
				return nil, fmt.Errorf("tx: gasLimit: authorization %d: %w: chainId is required", i, ErrAuthorizationChainID)
			}
			chainID, err := encoding.Hex.EncodeBig(auth.ChainID)
			if err != nil {
				return nil, fmt.Errorf("tx: gasLimit: authorization %d: chainId: %w", i, err)
			}
			r, err := encoding.Hex.EncodeBig(auth.Signature.R())
			if err != nil {
				return nil, fmt.Errorf("tx: gasLimit: authorization %d: r: %w", i, err)
			}
			sv, err := encoding.Hex.EncodeBig(auth.Signature.S())
			if err != nil {
				return nil, fmt.Errorf("tx: gasLimit: authorization %d: s: %w", i, err)
			}
			authorizationList[i] = map[string]any{
				"chainId": chainID,
				"address": auth.Address.String(),
				"nonce":   encoding.Hex.EncodeUint64(auth.Nonce),
				"yParity": encoding.Hex.EncodeUint64(uint64(yParity)),
				"r":       r,
				"s":       sv,
			}
		}
	}

	if c.to == nil {
		return nil, fmt.Errorf("tx: pack set code tx: to is required")
	}
	if len(c.authorization) == 0 {
		return nil, fmt.Errorf("tx: pack set code tx: authorizationList is required")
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
			"to":    c.to.String(),
			"data":  encoding.Hex.EncodePrefixed(c.data),
		}
		if len(c.accessList) > 0 {
			callParams["accessList"] = accessListToRPC(c.accessList)
		}
		callParams["authorizationList"] = authorizationList
		elems.With(rpc.ETHEstimateGas("gasLimit", callParams, rpc.BlockTagLatest, c.stateOverride, &gasLimitHex))
	}

	if elems.Len() > 0 {
		if err := client.Batch(ctx, elems); err != nil {
			return nil, fmt.Errorf("tx: pack set code tx: %w", err)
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

	selfNonce := *nonce + 1
	for i, auth := range c.authorization {
		if auth.ChainID == nil {
			return nil, fmt.Errorf("tx: pack set code tx: authorization %d: %w: chainId is required", i, ErrAuthorizationChainID)
		}
		if auth.ChainID.Sign() != 0 && auth.ChainID.Cmp(chainID) != 0 {
			return nil, fmt.Errorf("tx: pack set code tx: authorization %d: %w: %s, tx %s", i, ErrAuthorizationChainID, auth.ChainID, chainID)
		}
		if auth.Signature.IsZero() {
			continue
		}
		authority, err := auth.Authority()
		if err != nil {
			return nil, fmt.Errorf("tx: pack set code tx: authorization %d: %w", i, err)
		}
		if !authority.Equal(c.from) {
			continue
		}
		if auth.Nonce != selfNonce {
			return nil, fmt.Errorf("tx: pack set code tx: authorization %d: %w: nonce %d, want %d (tx nonce %d)", i, ErrAuthorizationNonce, auth.Nonce, selfNonce, *nonce)
		}
		selfNonce++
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
		if n > math.MaxUint64-c.extraGas {
			return nil, fmt.Errorf("tx: gasLimit: estimate %d plus extra gas %d overflows uint64", n, c.extraGas)
		}
		n += c.extraGas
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

	return &core.SetCodeTx{
		ChainID:    chainID,
		Nonce:      *nonce,
		GasTipCap:  gasTipCap,
		GasFeeCap:  gasFeeCap,
		GasLimit:   *gasLimit,
		To:         c.to,
		Value:      c.value,
		Data:       c.data,
		AccessList: c.accessList,
		AuthList:   c.authorization,
	}, nil
}
