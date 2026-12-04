package tx

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"time"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/rlp"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

// MinBumpPercent is the smallest fee raise geth's txpool accepts for a same-nonce replacement, applied to tip and fee cap alike.
const MinBumpPercent = 10

var (
	// ErrBumpTooSmall a replacement fee is below the original fee raised by the bump percent, so the pool would answer "replacement transaction underpriced".
	ErrBumpTooSmall = errors.New("tx: replacement fee below the minimum bump")
	// ErrNonceUsedElsewhere the nonce was consumed by a transaction other than the ones being waited for.
	ErrNonceUsedElsewhere = errors.New("tx: nonce used by another transaction")
)

var _ Packer = (*SpeedUpConfig)(nil)
var _ Packer = (*CancelConfig)(nil)

// SpeedUpConfig rebuilds original with the same type, nonce, to, value, data, gas, access and authorization lists and higher fees.
// Each fee is the larger of geth's replacement floor, max(original+1, original*(100+bump)/100) with bump defaulting to MinBumpPercent,
// and the current market fee (a fee cap built on the chosen tip); an original fee left nil is unknown and has no floor.
// A fee set explicitly must still clear the floor.
type SpeedUpConfig struct {
	original core.Transaction

	bumpPct              uint64
	gasPrice             *big.Int
	gasTipCap            *big.Int
	gasFeeCap            *big.Int
	baseFeeMultiplierPct uint64
	tipPercentile        float64
	tipBlocks            uint64
}

// NewSpeedUpConfig returns a SpeedUpConfig replacing original, which may come from core.DecodeTransaction or GetTransaction.
func NewSpeedUpConfig(original core.Transaction) *SpeedUpConfig {
	return &SpeedUpConfig{
		original: original,
	}
}

// WithBumpPercent sets how far each fee rises over the original (default MinBumpPercent); below MinBumpPercent Pack fails.
func (c *SpeedUpConfig) WithBumpPercent(percent uint64) *SpeedUpConfig {
	c.bumpPct = percent
	return c
}

// WithGasPrice sets a legacy replacement's gasPrice explicitly, skipping the market lookup.
func (c *SpeedUpConfig) WithGasPrice(gasPrice *big.Int) *SpeedUpConfig {
	c.gasPrice = gasPrice
	return c
}

// WithGasTipCap sets a type-2 or type-4 replacement's maxPriorityFeePerGas explicitly.
func (c *SpeedUpConfig) WithGasTipCap(gasTipCap *big.Int) *SpeedUpConfig {
	c.gasTipCap = gasTipCap
	return c
}

// WithGasFeeCap sets a type-2 or type-4 replacement's maxFeePerGas explicitly.
func (c *SpeedUpConfig) WithGasFeeCap(gasFeeCap *big.Int) *SpeedUpConfig {
	c.gasFeeCap = gasFeeCap
	return c
}

// WithBaseFeeMultiplier sets the market fee cap to nextBaseFee*percent/100 + tip, as in DynamicFeeTxConfig (default 200).
func (c *SpeedUpConfig) WithBaseFeeMultiplier(percent uint64) *SpeedUpConfig {
	c.baseFeeMultiplierPct = percent
	return c
}

// WithTipPercentile sets the eth_feeHistory window for the market tip, as in DynamicFeeTxConfig.
func (c *SpeedUpConfig) WithTipPercentile(percentile float64, blocks uint64) *SpeedUpConfig {
	c.tipPercentile = percentile
	c.tipBlocks = blocks
	return c
}

// Pack returns the unsigned replacement; only the market fees are read from client, and only for fees not set explicitly.
func (c *SpeedUpConfig) Pack(ctx context.Context, client rpc.Client) (core.Transaction, error) {
	if c.original == nil {
		return nil, fmt.Errorf("tx: speed up: original transaction is nil")
	}
	bump := c.bumpPct
	if bump == 0 {
		bump = MinBumpPercent
	}
	if bump < MinBumpPercent {
		return nil, fmt.Errorf("%w: bump %d%% is below %d%%", ErrBumpTooSmall, bump, MinBumpPercent)
	}
	raise := new(big.Int).Add(big.NewInt(100), new(big.Int).SetUint64(bump))

	switch orig := c.original.(type) {
	case *core.LegacyTx:
		if orig == nil {
			return nil, fmt.Errorf("tx: speed up: original transaction is nil")
		}
		minPrice := new(big.Int)
		if orig.GasPrice != nil {
			minPrice.Div(new(big.Int).Mul(orig.GasPrice, raise), big.NewInt(100))
			if floor := new(big.Int).Add(orig.GasPrice, big.NewInt(1)); minPrice.Cmp(floor) < 0 {
				minPrice = floor
			}
		}

		gasPrice := c.gasPrice
		if gasPrice != nil && gasPrice.Cmp(minPrice) < 0 {
			return nil, fmt.Errorf("%w: gasPrice %s, need at least %s", ErrBumpTooSmall, gasPrice, minPrice)
		}
		if gasPrice == nil {
			market, err := NewLegacyTxConfig(nil, orig.To, nil, nil).WithChainID(new(big.Int).Set(rlp.BigOrZero(orig.ChainID))).WithNonce(orig.Nonce).WithGasLimit(orig.GasLimit).Pack(ctx, client)
			if err != nil {
				return nil, fmt.Errorf("tx: speed up: market price: %w", err)
			}
			gasPrice = market.(*core.LegacyTx).GasPrice
			if gasPrice.Cmp(minPrice) < 0 {
				gasPrice = minPrice
			}
		}

		return &core.LegacyTx{
			ChainID:  new(big.Int).Set(rlp.BigOrZero(orig.ChainID)),
			Nonce:    orig.Nonce,
			GasPrice: gasPrice,
			GasLimit: orig.GasLimit,
			To:       orig.To,
			Value:    orig.Amount(),
			Data:     append([]byte(nil), orig.Data...),
		}, nil

	case *core.DynamicFeeTx, *core.SetCodeTx:
		var chainID, origTip, origFeeCap *big.Int
		var nonce, gasLimit uint64
		var to *types.Address
		switch t := orig.(type) {
		case *core.DynamicFeeTx:
			if t == nil {
				return nil, fmt.Errorf("tx: speed up: original transaction is nil")
			}
			chainID, nonce, origTip, origFeeCap, gasLimit, to = t.ChainID, t.Nonce, t.GasTipCap, t.GasFeeCap, t.GasLimit, t.To
		case *core.SetCodeTx:
			if t == nil {
				return nil, fmt.Errorf("tx: speed up: original transaction is nil")
			}
			chainID, nonce, origTip, origFeeCap, gasLimit, to = t.ChainID, t.Nonce, t.GasTipCap, t.GasFeeCap, t.GasLimit, t.To
		}
		if chainID == nil {
			return nil, fmt.Errorf("tx: speed up: original chainId is nil")
		}
		minTip := new(big.Int)
		if origTip != nil {
			minTip.Div(new(big.Int).Mul(origTip, raise), big.NewInt(100))
			if floor := new(big.Int).Add(origTip, big.NewInt(1)); minTip.Cmp(floor) < 0 {
				minTip = floor
			}
		}
		minFeeCap := new(big.Int)
		if origFeeCap != nil {
			minFeeCap.Div(new(big.Int).Mul(origFeeCap, raise), big.NewInt(100))
			if floor := new(big.Int).Add(origFeeCap, big.NewInt(1)); minFeeCap.Cmp(floor) < 0 {
				minFeeCap = floor
			}
		}

		tip, feeCap := c.gasTipCap, c.gasFeeCap
		if tip != nil && tip.Cmp(minTip) < 0 {
			return nil, fmt.Errorf("%w: maxPriorityFeePerGas %s, need at least %s", ErrBumpTooSmall, tip, minTip)
		}
		if feeCap != nil && feeCap.Cmp(minFeeCap) < 0 {
			return nil, fmt.Errorf("%w: maxFeePerGas %s, need at least %s", ErrBumpTooSmall, feeCap, minFeeCap)
		}
		if tip == nil || feeCap == nil {
			marketConfig := NewDynamicFeeTxConfig(nil, to, nil, nil).
				WithChainID(new(big.Int).Set(chainID)).
				WithNonce(nonce).
				WithGasLimit(gasLimit).
				WithBaseFeeMultiplier(c.baseFeeMultiplierPct).
				WithTipPercentile(c.tipPercentile, c.tipBlocks)
			if tip != nil {
				marketConfig = marketConfig.WithGasTipCap(tip)
			}
			market, err := marketConfig.Pack(ctx, client)
			if err != nil {
				return nil, fmt.Errorf("tx: speed up: market fees: %w", err)
			}
			marketTx := market.(*core.DynamicFeeTx)
			if tip == nil {
				tip = marketTx.GasTipCap
				if tip.Cmp(minTip) < 0 {
					tip = minTip
				}
				if feeCap != nil && tip.Cmp(feeCap) > 0 && minTip.Cmp(feeCap) <= 0 {
					tip = new(big.Int).Set(feeCap)
				}
			}
			if feeCap == nil {
				feeCap = new(big.Int).Add(new(big.Int).Sub(marketTx.GasFeeCap, marketTx.GasTipCap), tip)
				if feeCap.Cmp(minFeeCap) < 0 {
					feeCap = minFeeCap
				}
			}
		}
		if tip.Cmp(feeCap) > 0 {
			return nil, fmt.Errorf("tx: speed up: %w: tip %s, fee cap %s", core.ErrTipAboveFeeCap, tip, feeCap)
		}

		if t, ok := orig.(*core.SetCodeTx); ok {
			return &core.SetCodeTx{
				ChainID:    new(big.Int).Set(chainID),
				Nonce:      nonce,
				GasTipCap:  tip,
				GasFeeCap:  feeCap,
				GasLimit:   gasLimit,
				To:         to,
				Value:      t.Amount(),
				Data:       append([]byte(nil), t.Data...),
				AccessList: append(core.AccessList(nil), t.AccessList...),
				AuthList:   append([]core.Authorization(nil), t.AuthList...),
			}, nil
		}
		t := orig.(*core.DynamicFeeTx)
		return &core.DynamicFeeTx{
			ChainID:    new(big.Int).Set(chainID),
			Nonce:      nonce,
			GasTipCap:  tip,
			GasFeeCap:  feeCap,
			GasLimit:   gasLimit,
			To:         to,
			Value:      t.Amount(),
			Data:       append([]byte(nil), t.Data...),
			AccessList: append(core.AccessList(nil), t.AccessList...),
		}, nil

	default:
		return nil, fmt.Errorf("%w: %T", ErrUnsupportedTxType, c.original)
	}
}

// CancelConfig replaces the transaction at a nonce with a zero-value self-transfer under the same fee rules as SpeedUpConfig.
type CancelConfig struct {
	original core.Transaction
	from     *types.Address
	nonce    uint64

	speedUp  *SpeedUpConfig
	gasLimit *uint64
}

// NewCancelConfig cancels original: same sender and nonce, fees raised over original's.
func NewCancelConfig(original core.Transaction) *CancelConfig {
	return &CancelConfig{
		original: original,
		speedUp:  NewSpeedUpConfig(nil),
	}
}

// NewNonceCancelConfig cancels whatever from sent at nonce without knowing its fees: the market fees are used, so a stuck
// transaction that paid more than the market makes the pool reject the cancel as underpriced; raise it with WithGasFeeCap/WithGasTipCap.
func NewNonceCancelConfig(from *types.Address, nonce uint64) *CancelConfig {
	return &CancelConfig{
		from:    from,
		nonce:   nonce,
		speedUp: NewSpeedUpConfig(nil),
	}
}

// WithBumpPercent see SpeedUpConfig.WithBumpPercent.
func (c *CancelConfig) WithBumpPercent(percent uint64) *CancelConfig {
	c.speedUp.WithBumpPercent(percent)
	return c
}

// WithGasPric: see SpeedUpConfig.WithGasPrice; only for cancelling a legacy original.
func (c *CancelConfig) WithGasPrice(gasPrice *big.Int) *CancelConfig {
	c.speedUp.WithGasPrice(gasPrice)
	return c
}

// WithGasTipCap see SpeedUpConfig.WithGasTipCap.
func (c *CancelConfig) WithGasTipCap(gasTipCap *big.Int) *CancelConfig {
	c.speedUp.WithGasTipCap(gasTipCap)
	return c
}

// WithGasFeeCap see SpeedUpConfig.WithGasFeeCap.
func (c *CancelConfig) WithGasFeeCap(gasFeeCap *big.Int) *CancelConfig {
	c.speedUp.WithGasFeeCap(gasFeeCap)
	return c
}

// WithBaseFeeMultiplier see SpeedUpConfig.WithBaseFeeMultiplier.
func (c *CancelConfig) WithBaseFeeMultiplier(percent uint64) *CancelConfig {
	c.speedUp.WithBaseFeeMultiplier(percent)
	return c
}

// WithTipPercentile see SpeedUpConfig.WithTipPercentile.
func (c *CancelConfig) WithTipPercentile(percentile float64, blocks uint64) *CancelConfig {
	c.speedUp.WithTipPercentile(percentile, blocks)
	return c
}

// WithGasLimit sets the cancel's gas (default 21,000), e.g. for chains whose transfers cost more.
func (c *CancelConfig) WithGasLimit(gasLimit uint64) *CancelConfig {
	c.gasLimit = &gasLimit
	return c
}

// Pack returns the unsigned cancel: a 21,000-gas, zero-value transfer to the sender itself, or to the zero address when the sender has code
// (an EIP-7702 delegated account would run its delegate on a self-transfer). A legacy original is cancelled with a legacy transaction, any other with type 2.
func (c *CancelConfig) Pack(ctx context.Context, client rpc.Client) (core.Transaction, error) {
	from, nonce := c.from, c.nonce
	var chainID *big.Int
	legacy := false
	if c.original != nil {
		sender, err := c.original.Sender()
		if err != nil {
			return nil, fmt.Errorf("tx: cancel: original sender: %w", err)
		}
		from, nonce = sender, c.original.AddressNonce()
		switch t := c.original.(type) {
		case *core.LegacyTx:
			chainID, legacy = t.ChainID, true
		case *core.DynamicFeeTx:
			chainID = t.ChainID
		case *core.SetCodeTx:
			chainID = t.ChainID
		default:
			return nil, fmt.Errorf("%w: %T", ErrUnsupportedTxType, c.original)
		}
	}
	if from == nil {
		return nil, fmt.Errorf("tx: cancel: from is nil")
	}

	var chainIDHex, codeHex string
	elems := rpc.Elements{}
	if chainID == nil {
		elems.With(rpc.ETHChainID("chainId", &chainIDHex))
	}
	elems.With(rpc.ETHGetCode("code", from.String(), rpc.BlockTagLatest, &codeHex))
	if err := client.Batch(ctx, elems); err != nil {
		return nil, fmt.Errorf("tx: cancel: %w", err)
	}
	if chainID == nil {
		id, err := encoding.Hex.DecodeBig(chainIDHex)
		if err != nil {
			return nil, fmt.Errorf("tx: cancel: chainId: %w", err)
		}
		chainID = id
	}

	to := from
	if codeHex != "0x" && codeHex != "" {
		to = types.ZeroAddress()
	}
	gasLimit := uint64(21_000)
	if c.gasLimit != nil {
		gasLimit = *c.gasLimit
	}

	var base core.Transaction
	switch {
	case legacy:
		base = &core.LegacyTx{ChainID: chainID, Nonce: nonce, GasPrice: c.original.(*core.LegacyTx).GasPrice, GasLimit: gasLimit, To: to}
	case c.original != nil:
		var tip, feeCap *big.Int
		switch t := c.original.(type) {
		case *core.DynamicFeeTx:
			tip, feeCap = t.GasTipCap, t.GasFeeCap
		case *core.SetCodeTx:
			tip, feeCap = t.GasTipCap, t.GasFeeCap
		}
		base = &core.DynamicFeeTx{ChainID: chainID, Nonce: nonce, GasTipCap: tip, GasFeeCap: feeCap, GasLimit: gasLimit, To: to}
	default:
		base = &core.DynamicFeeTx{ChainID: chainID, Nonce: nonce, GasLimit: gasLimit, To: to}
	}

	speedUp := *c.speedUp
	speedUp.original = base
	cancel, err := speedUp.Pack(ctx, client)
	if err != nil {
		return nil, fmt.Errorf("tx: cancel: %w", err)
	}
	return cancel, nil
}

// WaitForReplacement polls the receipts of every hash sent at from's nonce (the original and its replacements) until one is mined,
// returning that receipt (reverted or not). If from's mined nonce passes nonce while none of hashes has a receipt for three polls in a row,
// it fails with ErrNonceUsedElsewhere: another transaction, or an EIP-7702 authorization, used the nonce.
func WaitForReplacement(ctx context.Context, client rpc.Client, from *types.Address, nonce uint64, hashes []*types.Hash, pollInterval, timeout time.Duration) (*Receipt, error) {
	if from == nil {
		return nil, fmt.Errorf("tx: wait for replacement: from is nil")
	}
	if len(hashes) == 0 {
		return nil, fmt.Errorf("tx: wait for replacement: no hashes")
	}
	for i, h := range hashes {
		if h == nil {
			return nil, fmt.Errorf("tx: wait for replacement: hashes[%d] is nil", i)
		}
	}
	if pollInterval <= 0 {
		pollInterval = defaultReceiptPollInterval
	}
	if timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, timeout)
		defer cancel()
	}

	passed := 0
	for {
		receipts := make([]map[string]any, len(hashes))
		var nonceHex string
		elems := rpc.Elements{}
		for i, h := range hashes {
			elems.With(rpc.ETHGetTransactionReceipt(fmt.Sprintf("receipt%d", i), h.String(), &receipts[i]))
		}
		elems.With(rpc.ETHGetTransactionCount("nonce", from.String(), rpc.BlockTagLatest, &nonceHex))
		if err := client.Batch(ctx, elems); err != nil {
			return nil, fmt.Errorf("tx: wait for replacement: %w", err)
		}

		for i, raw := range receipts {
			if raw == nil {
				continue
			}
			receipt, err := ParseReceipt(raw)
			if err != nil {
				return nil, err
			}
			if !receipt.TxHash.Equal(hashes[i]) {
				return nil, fmt.Errorf("%w: got %s, want %s", ErrReceiptHashMismatch, receipt.TxHash, hashes[i])
			}
			return receipt, nil
		}

		mined, err := encoding.Hex.DecodeUint64(nonceHex)
		if err != nil {
			return nil, fmt.Errorf("tx: wait for replacement: nonce: %w", err)
		}
		if mined <= nonce {
			passed = 0
		} else {
			passed++
			if passed >= 3 {
				return nil, fmt.Errorf("%w: %s nonce %d is mined but none of %d hashes has a receipt", ErrNonceUsedElsewhere, from, nonce, len(hashes))
			}
		}

		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(pollInterval):
		}
	}
}
