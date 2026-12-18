package tx

import (
	"bytes"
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
	ErrAuthorizationChainID  = errors.New("authorization chain id does not match the tx chain id")
	ErrAuthorizationNonce    = errors.New("self-sponsored authorization nonce must follow the tx nonce and earlier self authorizations")
	ErrAuthorizationNonceMax = errors.New("authorization nonce 2^64-1 is never applied")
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

// WithGasLimitBuffer scales an estimated GasLimit by percent/100 (0 = no buffer), capped at MaxTxGas; an explicit GasLimit is not scaled.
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

func (c *SetCodeTxConfigurator) From() *types.Address {
	if c == nil || c.from == nil {
		return nil
	}
	return c.from.Copy()
}

func (c *SetCodeTxConfigurator) To() *types.Address {
	if c.to == nil {
		return nil
	}
	return c.to.Copy()
}

func (c *SetCodeTxConfigurator) Value() *big.Int {
	if c.value == nil {
		return nil
	}
	return new(big.Int).Set(c.value)
}

func (c *SetCodeTxConfigurator) Data() []byte {
	return bytes.Clone(c.data)
}

func (c *SetCodeTxConfigurator) ChainID() *big.Int {
	if c.chainID == nil {
		return nil
	}
	return new(big.Int).Set(c.chainID)
}

func (c *SetCodeTxConfigurator) Nonce() *uint64 {
	if c.nonce == nil {
		return nil
	}
	return new(*c.nonce)
}

func (c *SetCodeTxConfigurator) GasLimit() *uint64 {
	if c.gasLimit == nil {
		return nil
	}
	return new(*c.gasLimit)
}

// GasTipCap is nil when the Builder should fetch it.
func (c *SetCodeTxConfigurator) GasTipCap() *big.Int {
	if c.gasTipCap == nil {
		return nil
	}
	return new(big.Int).Set(c.gasTipCap)
}

// GasFeeCap is nil when the Builder should derive it from the next base fee.
func (c *SetCodeTxConfigurator) GasFeeCap() *big.Int {
	if c.gasFeeCap == nil {
		return nil
	}
	return new(big.Int).Set(c.gasFeeCap)
}

func (c *SetCodeTxConfigurator) AccessList() core.AccessList {
	return c.accessList.Copy()
}

func (c *SetCodeTxConfigurator) AuthorizationList() core.AuthorizationList {
	return c.authorizationList.Copy()
}

func (c *SetCodeTxConfigurator) StateOverride() *rpc.StateOverride {
	if c.stateOverride == nil {
		return nil
	}
	return c.stateOverride.Clone()
}

func (c *SetCodeTxConfigurator) ExtraGas() uint64 {
	return c.extraGas
}

// Configure returns a copy of c carrying one call's from, to, value and data; from is required and the authorization list is kept.
func (c *SetCodeTxConfigurator) Configure(from, to *types.Address, value *big.Int, data []byte) (Configurator, error) {
	if c == nil {
		return nil, fmt.Errorf("set code tx configurator: template is nil")
	}
	if from == nil {
		return nil, fmt.Errorf("set code tx configurator: from is nil")
	}

	cp := *c
	cp.from = from
	cp.to = to
	cp.value = value
	cp.data = data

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
			if _, err := rlp.RecoveryID(auth.Signature); err != nil {
				return nil, fmt.Errorf("tx: gasLimit: authorization %d: %w", i, err)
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
		if auth.ChainID.Sign() != 0 && auth.ChainID.Cmp(chainID) != 0 {
			return nil, fmt.Errorf("tx: build set code tx: authorization %d: %w: %s, tx %s", i, ErrAuthorizationChainID, auth.ChainID, chainID)
		}
		if auth.Nonce == math.MaxUint64 {
			return nil, fmt.Errorf("tx: build set code tx: authorization %d: %w", i, ErrAuthorizationNonceMax)
		}
	}
	if sc.from != nil {
		if err := checkSelfAuthorizations(sc.authorizationList, sc.from, *nonce); err != nil {
			return nil, fmt.Errorf("tx: build set code tx: %w", err)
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
			if historyTip != nil && historyTip.Cmp(gasTipCap) > 0 {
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
				baseFee = new(big.Int).Div(new(big.Int).Mul(nextBaseFee, new(big.Int).SetUint64(mult)), big.NewInt(100))
			}
			gasFeeCap = new(big.Int).Add(baseFee, gasTipCap)
		}
	}

	gasLimit := sc.gasLimit
	if gasLimit == nil {
		n, err := encoding.Hex.DecodeUint64(gasLimitHex)
		if err != nil {
			return nil, fmt.Errorf("tx: gasLimit: %w", err)
		}
		if n > math.MaxUint64-sc.extraGas {
			return nil, fmt.Errorf("tx: gasLimit: estimate %d plus extra gas %d overflows uint64", n, sc.extraGas)
		}
		n += sc.extraGas
		v := n
		if pct := sc.gasLimitBufferPct; pct != 0 && pct != 100 {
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
		To:         sc.To(),
		Value:      sc.Value(),
		Data:       sc.Data(),
		AccessList: sc.AccessList(),
		AuthList:   sc.AuthorizationList(),
	}, nil
}

// checkSelfAuthorizations fails with ErrAuthorizationNonce unless sender's own signed authorizations carry nonce+1, nonce+2, … below 2^64-1 in list order (EIP-7702 bumps the sender nonce first).
func checkSelfAuthorizations(list core.AuthorizationList, sender *types.Address, nonce uint64) error {
	selfNonce := nonce + 1
	for i := range list {
		if list[i].Signature.IsZero() {
			continue
		}
		authority, err := list[i].Authority()
		if err != nil {
			return fmt.Errorf("authorization %d: %w", i, err)
		}
		if !authority.Equal(sender) {
			continue
		}
		if nonce == math.MaxUint64 || selfNonce == math.MaxUint64 {
			return fmt.Errorf("authorization %d: %w: nonce %d, no nonce below 2^64-1 follows (tx nonce %d)", i, ErrAuthorizationNonce, list[i].Nonce, nonce)
		}
		if list[i].Nonce != selfNonce {
			return fmt.Errorf("authorization %d: %w: nonce %d, want %d (tx nonce %d)", i, ErrAuthorizationNonce, list[i].Nonce, selfNonce, nonce)
		}
		selfNonce++
	}
	return nil
}
