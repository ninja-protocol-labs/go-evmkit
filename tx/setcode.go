package tx

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

var (
	ErrAuthorizationChainID  = errors.New("authorization chain id does not match the tx chain id")
	ErrAuthorizationNonce    = core.ErrAuthorizationNonce
	ErrAuthorizationNonceMax = core.ErrAuthorizationNonceMax
)

// SetCodeTxConfigurator carries one type-4 (EIP-7702) call; to and a non-empty authorization list are required, and fields left nil are resolved by the Builder.
type SetCodeTxConfigurator struct {
	from              *types.Address
	to                *types.Address
	value             *big.Int
	data              []byte
	accessList        core.AccessList
	authorizationList core.AuthorizationList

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
	extraGas             uint64
}

// NewSetCodeTxConfigurator returns a SetCodeTxConfigurator sending value and data from from to to with authorizationList.
func NewSetCodeTxConfigurator(from, to *types.Address, value *big.Int, data []byte, az core.AuthorizationList) *SetCodeTxConfigurator {
	return &SetCodeTxConfigurator{
		from:              from,
		to:                to,
		value:             value,
		data:              data,
		authorizationList: az,
	}
}

// WithChainID sets ChainID explicitly, skipping eth_chainId.
func (c *SetCodeTxConfigurator) WithChainID(chainID *big.Int) *SetCodeTxConfigurator {
	c.chainID = chainID
	return c
}

// WithNonce sets Nonce explicitly, skipping eth_getTransactionCount.
func (c *SetCodeTxConfigurator) WithNonce(nonce uint64) *SetCodeTxConfigurator {
	c.nonce = &nonce
	return c
}

// WithGasLimit sets GasLimit explicitly, skipping eth_estimateGas.
func (c *SetCodeTxConfigurator) WithGasLimit(gasLimit uint64) *SetCodeTxConfigurator {
	c.gasLimit = &gasLimit
	return c
}

// WithGasTipCap sets GasTipCap explicitly, skipping eth_maxPriorityFeePerGas.
func (c *SetCodeTxConfigurator) WithGasTipCap(gasTipCap *big.Int) *SetCodeTxConfigurator {
	c.gasTipCap = gasTipCap
	return c
}

// WithGasFeeCap sets GasFeeCap explicitly, skipping the base fee lookup.
func (c *SetCodeTxConfigurator) WithGasFeeCap(gasFeeCap *big.Int) *SetCodeTxConfigurator {
	c.gasFeeCap = gasFeeCap
	return c
}

// WithAccessList sets AccessList (default empty).
func (c *SetCodeTxConfigurator) WithAccessList(accessList core.AccessList) *SetCodeTxConfigurator {
	c.accessList = accessList
	return c
}

// WithNonceBlockTag sets the block eth_getTransactionCount reads when Nonce is nil (default rpc.BlockTagPending).
func (c *SetCodeTxConfigurator) WithNonceBlockTag(tag string) *SetCodeTxConfigurator {
	c.nonceBlockTag = tag
	return c
}

// WithBaseFeeMultiplier sets a fetched GasFeeCap to nextBaseFee*percent/100 + GasTipCap (default 200); an explicit GasFeeCap is kept.
func (c *SetCodeTxConfigurator) WithBaseFeeMultiplier(percent uint64) *SetCodeTxConfigurator {
	c.baseFeeMultiplierPct = percent
	return c
}

// WithTipPercentile sets the eth_feeHistory window: GasTipCap is the median of the last blocks' tips at percentile, at least eth_maxPriorityFeePerGas; zero values default to 50 and 10.
func (c *SetCodeTxConfigurator) WithTipPercentile(percentile float64, blocks uint64) *SetCodeTxConfigurator {
	c.tipPercentile = percentile
	c.tipBlocks = blocks
	return c
}

// WithGasLimitBuffer scales an estimated GasLimit by percent/100 (0 = no buffer), capped at MaxTxGas when the estimate is at most MaxTxGas; an explicit GasLimit is not scaled.
func (c *SetCodeTxConfigurator) WithGasLimitBuffer(percent uint64) *SetCodeTxConfigurator {
	c.gasLimitBufferPct = percent
	return c
}

// WithStateOverride passes override to eth_estimateGas when GasLimit is nil.
func (c *SetCodeTxConfigurator) WithStateOverride(override *rpc.StateOverride) *SetCodeTxConfigurator {
	c.stateOverride = override
	return c
}

// WithExtraGas adds gas to the eth_estimateGas result before the buffer, for costs the node's estimate misses; no effect with WithGasLimit.
func (c *SetCodeTxConfigurator) WithExtraGas(gas uint64) *SetCodeTxConfigurator {
	c.extraGas = gas
	return c
}

// From returns a copy of the sender.
func (c *SetCodeTxConfigurator) From() *types.Address {
	if c == nil || c.from == nil {
		return nil
	}
	return c.from.Copy()
}

// To returns a copy of the recipient, whose code runs under the delegations.
func (c *SetCodeTxConfigurator) To() *types.Address {
	if c == nil || c.to == nil {
		return nil
	}
	return c.to.Copy()
}

// Value returns a copy of the value sent.
func (c *SetCodeTxConfigurator) Value() *big.Int {
	if c == nil {
		return nil
	}
	return ops.BigCopy(c.value)
}

// Data returns a copy of the calldata.
func (c *SetCodeTxConfigurator) Data() []byte {
	if c == nil {
		return nil
	}
	return bytes.Clone(c.data)
}

// ChainID returns a copy of the chain ID, nil when the Builder should fetch it.
func (c *SetCodeTxConfigurator) ChainID() *big.Int {
	if c == nil {
		return nil
	}
	return ops.BigCopy(c.chainID)
}

// Nonce returns a copy of the nonce, nil when the Builder should fetch it.
func (c *SetCodeTxConfigurator) Nonce() *uint64 {
	if c == nil || c.nonce == nil {
		return nil
	}
	return new(*c.nonce)
}

// GasLimit returns a copy of the gas limit, nil when the Builder should estimate it.
func (c *SetCodeTxConfigurator) GasLimit() *uint64 {
	if c == nil || c.gasLimit == nil {
		return nil
	}
	return new(*c.gasLimit)
}

// GasTipCap is nil when the Builder should fetch it.
func (c *SetCodeTxConfigurator) GasTipCap() *big.Int {
	if c == nil {
		return nil
	}
	return ops.BigCopy(c.gasTipCap)
}

// GasFeeCap is nil when the Builder should derive it from the next base fee.
func (c *SetCodeTxConfigurator) GasFeeCap() *big.Int {
	if c == nil {
		return nil
	}
	return ops.BigCopy(c.gasFeeCap)
}

// AccessList returns a copy of the access list.
func (c *SetCodeTxConfigurator) AccessList() core.AccessList {
	if c == nil {
		return nil
	}
	return c.accessList.Copy()
}

// AuthorizationList returns a copy of the authorization list.
func (c *SetCodeTxConfigurator) AuthorizationList() core.AuthorizationList {
	if c == nil {
		return nil
	}
	return c.authorizationList.Copy()
}

// StateOverride returns a copy of the state override used for gas estimation.
func (c *SetCodeTxConfigurator) StateOverride() *rpc.StateOverride {
	if c == nil || c.stateOverride == nil {
		return nil
	}
	return c.stateOverride.Clone()
}

// ExtraGas returns the gas added to the estimate before the buffer.
func (c *SetCodeTxConfigurator) ExtraGas() uint64 {
	if c == nil {
		return 0
	}
	return c.extraGas
}

// Configure returns a deep copy of c carrying one call's from, to, value and data, so later changes to c or the inputs do not reach it.
func (c *SetCodeTxConfigurator) Configure(from, to *types.Address, value *big.Int, data []byte) (Configurator, error) {
	if c == nil {
		return nil, fmt.Errorf("set code tx configurator: template is nil")
	}
	if from == nil {
		return nil, fmt.Errorf("set code tx configurator: from is nil")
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
	cp.authorizationList = c.authorizationList.Copy()
	if c.stateOverride != nil {
		cp.stateOverride = c.stateOverride.Clone()
	}

	return &cp, nil
}

// Builder returns a SetCodeTxBuilder.
func (c *SetCodeTxConfigurator) Builder() Builder {
	return NewSetCodeTxBuilder()
}

// SetCodeTxBuilder packs a SetCodeTxConfigurator into a type-4 transaction.
type SetCodeTxBuilder struct{}

func NewSetCodeTxBuilder() *SetCodeTxBuilder {
	return new(SetCodeTxBuilder)
}

// Build resolves every field cfg leaves nil in one batch, estimating gas with the signed authorization list, and returns the unsigned transaction.
func (b *SetCodeTxBuilder) Build(ctx context.Context, cfg Configurator, cli rpc.Client) (core.Transaction, error) {
	v, err := b.BuildSetCode(ctx, cfg, cli)
	if err != nil {
		return nil, err
	}
	return v, nil
}

// BuildSetCode is Build returning the concrete *core.SetCodeTx.
func (b *SetCodeTxBuilder) BuildSetCode(ctx context.Context, cfg Configurator, cli rpc.Client) (*core.SetCodeTx, error) {
	sc, ok := cfg.(*SetCodeTxConfigurator)
	if !ok {
		return nil, fmt.Errorf("tx: set code builder: %w: %T", ErrConfiguratorMismatch, cfg)
	}
	if sc == nil {
		return nil, fmt.Errorf("tx: set code builder: configurator is nil")
	}

	if sc.to == nil {
		return nil, fmt.Errorf("tx: set code builder: to is required")
	}
	if len(sc.authorizationList) == 0 {
		return nil, fmt.Errorf("tx: set code builder: authorizationList is required")
	}
	if sc.from == nil && (sc.nonce == nil || sc.gasLimit == nil) {
		return nil, fmt.Errorf("tx: set code builder: from is nil but nonce or gasLimit must be fetched")
	}

	if sc.gasLimit == nil {
		if err := sc.stateOverride.Validate(); err != nil {
			return nil, fmt.Errorf("tx: set code builder: %w", err)
		}
		for i, auth := range sc.authorizationList {
			if auth.Address == nil {
				return nil, fmt.Errorf("tx: gasLimit: authorization %d: address is required", i)
			}
			if auth.ChainID == nil {
				return nil, fmt.Errorf("tx: gasLimit: authorization %d: %w: chainId is required", i, ErrAuthorizationChainID)
			}
			if auth.Signature.IsZero() {
				return nil, fmt.Errorf("tx: gasLimit: authorization %d: %w", i, core.ErrUnsigned)
			}
		}
	}

	nonceBlockTag := sc.nonceBlockTag
	if nonceBlockTag == "" {
		nonceBlockTag = rpc.BlockTagPending
	}

	percentile, blocks, err := resolveTipPercentile(sc.tipPercentile, sc.tipBlocks)
	if err != nil {
		return nil, err
	}

	needsFeeHistory := sc.gasTipCap == nil || sc.gasFeeCap == nil

	var (
		chainIDHex  string
		nonceHex    string
		tipHex      string
		feeHistory  rpc.FeeHistory
		gasLimitHex string
	)
	elems := rpc.NewElements()
	if sc.chainID == nil {
		elems.With(rpc.ETHChainID("chainId", &chainIDHex))
	}
	if sc.nonce == nil {
		elems.With(rpc.ETHGetTransactionCount("nonce", sc.from.String(), nonceBlockTag, &nonceHex))
	}
	if needsFeeHistory {
		elems.With(rpc.ETHFeeHistory("feeHistory", encoding.Hex.EncodeUint64(blocks), rpc.BlockTagLatest, []float64{percentile}, &feeHistory))
	}
	if sc.gasTipCap == nil {
		elems.With(rpc.ETHMaxPriorityFeePerGas("gasTipCap", &tipHex))
	}
	if sc.gasLimit == nil {
		valueHex := encoding.Hex.EncodeUint64(0)
		if sc.value != nil {
			valueHex, err = encoding.Hex.EncodeBig(sc.value)
			if err != nil {
				return nil, fmt.Errorf("tx: value: %w", err)
			}
		}
		args := rpc.NewCallArgs(sc.from.String(), valueHex, encoding.Hex.EncodePrefixed(sc.data)).
			WithTo(sc.to.String()).
			WithAccessList(sc.accessList).
			WithAuthorizationList(sc.authorizationList)
		if sc.nonce != nil {
			args.WithNonce(encoding.Hex.EncodeUint64(*sc.nonce))
		}
		// A tip without a fee cap fails node checks, so fees are sent only with the cap.
		if sc.gasFeeCap != nil {
			fc, err := encoding.Hex.EncodeBig(sc.gasFeeCap)
			if err != nil {
				return nil, fmt.Errorf("tx: gasFeeCap: %w", err)
			}
			args.WithMaxFeePerGas(fc)
			if sc.gasTipCap != nil {
				tc, err := encoding.Hex.EncodeBig(sc.gasTipCap)
				if err != nil {
					return nil, fmt.Errorf("tx: gasTipCap: %w", err)
				}
				args.WithMaxPriorityFeePerGas(tc)
			}
		}
		elems.With(rpc.ETHEstimateGas("gasLimit", args, rpc.BlockTagLatest, sc.stateOverride, &gasLimitHex))
	}

	if elems.Len() > 0 {
		if err := cli.Batch(ctx, elems); err != nil {
			return nil, fmt.Errorf("tx: build set code tx: %w", err)
		}
	}

	chainID := sc.ChainID()
	if chainID == nil {
		chainID, err = encoding.Hex.DecodeBig(chainIDHex)
		if err != nil {
			return nil, fmt.Errorf("tx: chainId: %w", err)
		}
	}

	nonce := sc.nonce
	if nonce == nil {
		v, err := encoding.Hex.DecodeUint64(nonceHex)
		if err != nil {
			return nil, fmt.Errorf("tx: nonce: %w", err)
		}
		nonce = &v
	}

	for i, auth := range sc.authorizationList {
		if auth.ChainID == nil {
			return nil, fmt.Errorf("tx: build set code tx: authorization %d: %w: chainId is required", i, ErrAuthorizationChainID)
		}
		if !ops.BigIsZero(auth.ChainID) && !ops.BigEq(auth.ChainID, chainID) {
			return nil, fmt.Errorf("tx: build set code tx: authorization %d: %w: %s, tx %s", i, ErrAuthorizationChainID, auth.ChainID, chainID)
		}
	}

	gasTipCap, gasFeeCap := sc.GasTipCap(), sc.GasFeeCap()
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
			mult := sc.baseFeeMultiplierPct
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

	gasLimit := sc.gasLimit
	if gasLimit == nil {
		n, err := encoding.Hex.DecodeUint64(gasLimitHex)
		if err != nil {
			return nil, fmt.Errorf("tx: gasLimit: %w", err)
		}
		sum, overflow := ops.SafeAddUint64(n, sc.extraGas)
		if overflow {
			return nil, fmt.Errorf("tx: gasLimit: estimate %d plus extra gas %d overflows uint64", n, sc.extraGas)
		}
		v, err := bufferGasLimit(sum, sc.gasLimitBufferPct)
		if err != nil {
			return nil, err
		}
		gasLimit = &v
	}

	txn := &core.SetCodeTx{
		ChainID:    chainID,
		Nonce:      *nonce,
		GasTipCap:  gasTipCap,
		GasFeeCap:  gasFeeCap,
		GasLimit:   *gasLimit,
		To:         sc.To(),
		Value:      sc.Value(),
		Data:       sc.Data(),
		AccessList: sc.AccessList(),
		AuthList:   sc.AuthorizationList(),
	}
	if err := txn.Validate(sc.from); err != nil {
		return nil, fmt.Errorf("tx: build set code tx: %w", err)
	}
	return txn, nil
}
