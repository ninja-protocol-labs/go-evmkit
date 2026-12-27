package tx

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"math/big"
	"time"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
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
	// ErrReplacementNonceMismatch a mined hash passed to WaitForReplacement was sent at another nonce, so it is not a replacement of the awaited one.
	ErrReplacementNonceMismatch = errors.New("tx: hash was sent at another nonce")
)

// SpeedUpTxConfigurator rebuilds original with the same type, nonce, to, value, data, gas, access and authorization lists and higher fees.
// Each fee is the larger of geth's replacement floor, max(original+1, original*(100+bump)/100) with bump defaulting to MinBumpPercent,
// and the current market fee (a fee cap built on the chosen tip); an original fee left nil is unknown and has no floor.
// A fee set explicitly must still clear the floor.
type SpeedUpTxConfigurator struct {
	original core.Transaction
	from     *types.Address
	to       *types.Address
	value    *big.Int
	data     []byte
	chainID  *big.Int
	nonce    *uint64
	gasLimit *uint64

	bumpPct              uint64
	gasPrice             *big.Int
	gasTipCap            *big.Int
	gasFeeCap            *big.Int
	baseFeeMultiplierPct uint64
	tipPercentile        float64
	tipBlocks            uint64
}

// NewSpeedUpTxConfigurator returns a SpeedUpTxConfigurator replacing a copy of original taken now, so later changes to original are ignored;
// original may come from core.DecodeTransaction or GetTransaction, and a typed nil counts as nil.
func NewSpeedUpTxConfigurator(original core.Transaction) *SpeedUpTxConfigurator {
	c := &SpeedUpTxConfigurator{}
	switch t := original.(type) {
	case *core.LegacyTx:
		if t != nil {
			cp := t.Copy()
			c.original, c.to, c.data, c.chainID, c.nonce, c.gasLimit = cp, cp.To, cp.Data, cp.ChainID, new(cp.Nonce), new(cp.GasLimit)
		}
	case *core.DynamicFeeTx:
		if t != nil {
			cp := t.Copy()
			c.original, c.to, c.data, c.chainID, c.nonce, c.gasLimit = cp, cp.To, cp.Data, cp.ChainID, new(cp.Nonce), new(cp.GasLimit)
		}
	case *core.SetCodeTx:
		if t != nil {
			cp := t.Copy()
			c.original, c.to, c.data, c.chainID, c.nonce, c.gasLimit = cp, cp.To, cp.Data, cp.ChainID, new(cp.Nonce), new(cp.GasLimit)
		}
	default:
		c.original = original
	}
	if c.nonce != nil {
		c.value = c.original.Amount()
		if sender, err := c.original.Sender(); err == nil {
			c.from = sender
		}
	}
	return c
}

// WithBumpPercent sets how far each fee rises over the original (default MinBumpPercent); below MinBumpPercent Build fails.
func (c *SpeedUpTxConfigurator) WithBumpPercent(percent uint64) *SpeedUpTxConfigurator {
	c.bumpPct = percent
	return c
}

// WithGasPrice sets a legacy replacement's gasPrice explicitly, skipping the market lookup.
func (c *SpeedUpTxConfigurator) WithGasPrice(gasPrice *big.Int) *SpeedUpTxConfigurator {
	c.gasPrice = gasPrice
	return c
}

// WithGasTipCap sets a type-2 or type-4 replacement's maxPriorityFeePerGas explicitly.
func (c *SpeedUpTxConfigurator) WithGasTipCap(gasTipCap *big.Int) *SpeedUpTxConfigurator {
	c.gasTipCap = gasTipCap
	return c
}

// WithGasFeeCap sets a type-2 or type-4 replacement's maxFeePerGas explicitly.
func (c *SpeedUpTxConfigurator) WithGasFeeCap(gasFeeCap *big.Int) *SpeedUpTxConfigurator {
	c.gasFeeCap = gasFeeCap
	return c
}

// WithBaseFeeMultiplier sets the market fee cap to nextBaseFee*percent/100 + tip, as in DynamicFeeTxConfigurator (default 200).
func (c *SpeedUpTxConfigurator) WithBaseFeeMultiplier(percent uint64) *SpeedUpTxConfigurator {
	c.baseFeeMultiplierPct = percent
	return c
}

// WithTipPercentile sets the eth_feeHistory window for the market tip, as in DynamicFeeTxConfigurator.
func (c *SpeedUpTxConfigurator) WithTipPercentile(percentile float64, blocks uint64) *SpeedUpTxConfigurator {
	c.tipPercentile = percentile
	c.tipBlocks = blocks
	return c
}

// From returns the original's recovered sender, or nil when it is unsigned.
func (c *SpeedUpTxConfigurator) From() *types.Address {
	if c == nil || c.from == nil {
		return nil
	}
	return c.from.Copy()
}

// To returns a copy of the original's recipient, nil for a contract creation.
func (c *SpeedUpTxConfigurator) To() *types.Address {
	if c == nil || c.to == nil {
		return nil
	}
	return c.to.Copy()
}

// Value returns a copy of the original's value.
func (c *SpeedUpTxConfigurator) Value() *big.Int {
	if c == nil {
		return nil
	}
	return ops.BigCopy(c.value)
}

// Data returns a copy of the original's calldata.
func (c *SpeedUpTxConfigurator) Data() []byte {
	if c == nil {
		return nil
	}
	return bytes.Clone(c.data)
}

// ChainID returns a copy of the original's chain ID.
func (c *SpeedUpTxConfigurator) ChainID() *big.Int {
	if c == nil {
		return nil
	}
	return ops.BigCopy(c.chainID)
}

// Nonce returns a copy of the original's nonce.
func (c *SpeedUpTxConfigurator) Nonce() *uint64 {
	if c == nil || c.nonce == nil {
		return nil
	}
	return new(*c.nonce)
}

// GasLimit returns a copy of the original's gas limit, which the speed-up keeps.
func (c *SpeedUpTxConfigurator) GasLimit() *uint64 {
	if c == nil || c.gasLimit == nil {
		return nil
	}
	return new(*c.gasLimit)
}

// SpeedUpTxBuilder packs a SpeedUpTxConfigurator; only the market fees are read from cli, and only for fees not set explicitly.
type SpeedUpTxBuilder struct{}

// NewSpeedUpTxBuilder returns a SpeedUpTxBuilder.
func NewSpeedUpTxBuilder() *SpeedUpTxBuilder {
	return &SpeedUpTxBuilder{}
}

// Build returns the unsigned replacement, of the original's type.
func (b *SpeedUpTxBuilder) Build(ctx context.Context, cfg Configurator, client rpc.Client) (core.Transaction, error) {
	sc, ok := cfg.(*SpeedUpTxConfigurator)
	if !ok {
		return nil, fmt.Errorf("tx: speed up builder: %w: %T", ErrConfiguratorMismatch, cfg)
	}
	if sc == nil || sc.original == nil {
		return nil, fmt.Errorf("tx: speed up: original transaction is nil")
	}
	bump := sc.bumpPct
	if bump == 0 {
		bump = MinBumpPercent
	}
	if bump < MinBumpPercent {
		return nil, fmt.Errorf("%w: bump %d%% is below %d%%", ErrBumpTooSmall, bump, MinBumpPercent)
	}

	switch orig := sc.original.(type) {
	case *core.LegacyTx:
		if orig == nil {
			return nil, fmt.Errorf("tx: speed up: original transaction is nil")
		}
		minPrice := minBump(orig.GasPrice, bump)
		gasPrice := ops.BigCopy(sc.gasPrice)
		if gasPrice != nil && ops.BigLt(gasPrice, minPrice) {
			return nil, fmt.Errorf("%w: gasPrice %s, need at least %s", ErrBumpTooSmall, gasPrice, minPrice)
		}
		if gasPrice == nil {
			cfg := NewLegacyTxConfigurator(nil, orig.To, nil, nil).WithChainID(orig.Chain()).WithNonce(orig.Nonce).WithGasLimit(orig.GasLimit)
			market, err := NewLegacyTxBuilder().Build(ctx, cfg, client)
			if err != nil {
				return nil, fmt.Errorf("tx: speed up: market price: %w", err)
			}
			gasPrice = market.(*core.LegacyTx).GasPrice
			if ops.BigLt(gasPrice, minPrice) {
				gasPrice = minPrice
			}
		}

		var to *types.Address
		if orig.To != nil {
			to = orig.To.Copy()
		}
		return &core.LegacyTx{
			ChainID:  orig.Chain(),
			Nonce:    orig.Nonce,
			GasPrice: gasPrice,
			GasLimit: orig.GasLimit,
			To:       to,
			Value:    orig.Amount(),
			Data:     bytes.Clone(orig.Data),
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
		if to != nil {
			to = to.Copy()
		}
		minTip, minFeeCap := minBump(origTip, bump), minBump(origFeeCap, bump)
		tip, feeCap := ops.BigCopy(sc.gasTipCap), ops.BigCopy(sc.gasFeeCap)
		if tip != nil && ops.BigLt(tip, minTip) {
			return nil, fmt.Errorf("%w: maxPriorityFeePerGas %s, need at least %s", ErrBumpTooSmall, tip, minTip)
		}
		if feeCap != nil && ops.BigLt(feeCap, minFeeCap) {
			return nil, fmt.Errorf("%w: maxFeePerGas %s, need at least %s", ErrBumpTooSmall, feeCap, minFeeCap)
		}
		if tip == nil || feeCap == nil {
			cfg := NewDynamicFeeTxConfigurator(nil, to, nil, nil).
				WithChainID(ops.BigCopy(chainID)).
				WithNonce(nonce).
				WithGasLimit(gasLimit).
				WithBaseFeeMultiplier(sc.baseFeeMultiplierPct).
				WithTipPercentile(sc.tipPercentile, sc.tipBlocks)
			if tip != nil {
				cfg.WithGasTipCap(tip)
			}
			market, err := NewDynamicFeeTxBuilder().Build(ctx, cfg, client)
			if err != nil {
				return nil, fmt.Errorf("tx: speed up: market fees: %w", err)
			}
			marketTx := market.(*core.DynamicFeeTx)
			if tip == nil {
				tip = marketTx.GasTipCap
				if ops.BigLt(tip, minTip) {
					tip = minTip
				}
				if feeCap != nil && ops.BigGt(tip, feeCap) && ops.BigLte(minTip, feeCap) {
					tip = ops.BigCopy(feeCap)
				}
			}
			if feeCap == nil {
				feeCap = ops.BigAdd(ops.BigSub(marketTx.GasFeeCap, marketTx.GasTipCap), tip)
				if ops.BigLt(feeCap, minFeeCap) {
					feeCap = minFeeCap
				}
			}
		}
		if ops.BigGt(tip, feeCap) {
			return nil, fmt.Errorf("tx: speed up: %w: tip %s, fee cap %s", core.ErrTipAboveFeeCap, tip, feeCap)
		}

		if t, ok := orig.(*core.SetCodeTx); ok {
			return &core.SetCodeTx{
				ChainID:    ops.BigCopy(chainID),
				Nonce:      nonce,
				GasTipCap:  tip,
				GasFeeCap:  feeCap,
				GasLimit:   gasLimit,
				To:         to,
				Value:      t.Amount(),
				Data:       bytes.Clone(t.Data),
				AccessList: t.AccessList.Copy(),
				AuthList:   t.AuthList.Copy(),
			}, nil
		}
		t := orig.(*core.DynamicFeeTx)
		return &core.DynamicFeeTx{
			ChainID:    ops.BigCopy(chainID),
			Nonce:      nonce,
			GasTipCap:  tip,
			GasFeeCap:  feeCap,
			GasLimit:   gasLimit,
			To:         to,
			Value:      t.Amount(),
			Data:       bytes.Clone(t.Data),
			AccessList: t.AccessList.Copy(),
		}, nil

	default:
		return nil, fmt.Errorf("%w: %T", ErrUnsupportedTxType, sc.original)
	}
}

// CancelTxConfigurator replaces the transaction at a nonce with a zero-value self-transfer under the same fee rules as SpeedUpTxConfigurator.
type CancelTxConfigurator struct {
	original core.Transaction
	from     *types.Address
	chainID  *big.Int
	nonce    *uint64
	gasLimit *uint64

	speedUp *SpeedUpTxConfigurator
}

// NewCancelTxConfigurator cancels a copy of original taken now: same sender and nonce, fees raised over original's; a typed nil counts as nil.
func NewCancelTxConfigurator(original core.Transaction) *CancelTxConfigurator {
	su := NewSpeedUpTxConfigurator(original)
	return &CancelTxConfigurator{
		original: su.original,
		from:     su.from,
		chainID:  su.chainID,
		nonce:    su.nonce,
		speedUp:  NewSpeedUpTxConfigurator(nil),
	}
}

// NewNonceCancelTxConfigurator cancels whatever from sent at nonce without knowing its fees: the market fees are used, so a stuck
// transaction that paid more than the market makes the pool reject the cancel as underpriced; raise it with WithGasFeeCap/WithGasTipCap.
func NewNonceCancelTxConfigurator(from *types.Address, nonce uint64) *CancelTxConfigurator {
	var sender *types.Address
	if from != nil {
		sender = from.Copy()
	}
	return &CancelTxConfigurator{
		from:    sender,
		nonce:   &nonce,
		speedUp: NewSpeedUpTxConfigurator(nil),
	}
}

// WithBumpPercent see SpeedUpTxConfigurator.WithBumpPercent.
func (c *CancelTxConfigurator) WithBumpPercent(percent uint64) *CancelTxConfigurator {
	c.speedUp.WithBumpPercent(percent)
	return c
}

// WithGasPrice see SpeedUpTxConfigurator.WithGasPrice; only for cancelling a legacy original.
func (c *CancelTxConfigurator) WithGasPrice(gasPrice *big.Int) *CancelTxConfigurator {
	c.speedUp.WithGasPrice(gasPrice)
	return c
}

// WithGasTipCap see SpeedUpTxConfigurator.WithGasTipCap.
func (c *CancelTxConfigurator) WithGasTipCap(gasTipCap *big.Int) *CancelTxConfigurator {
	c.speedUp.WithGasTipCap(gasTipCap)
	return c
}

// WithGasFeeCap see SpeedUpTxConfigurator.WithGasFeeCap.
func (c *CancelTxConfigurator) WithGasFeeCap(gasFeeCap *big.Int) *CancelTxConfigurator {
	c.speedUp.WithGasFeeCap(gasFeeCap)
	return c
}

// WithBaseFeeMultiplier see SpeedUpTxConfigurator.WithBaseFeeMultiplier.
func (c *CancelTxConfigurator) WithBaseFeeMultiplier(percent uint64) *CancelTxConfigurator {
	c.speedUp.WithBaseFeeMultiplier(percent)
	return c
}

// WithTipPercentile see SpeedUpTxConfigurator.WithTipPercentile.
func (c *CancelTxConfigurator) WithTipPercentile(percentile float64, blocks uint64) *CancelTxConfigurator {
	c.speedUp.WithTipPercentile(percentile, blocks)
	return c
}

// WithGasLimit sets the cancel's gas (default 21,000), e.g. for chains whose transfers cost more.
func (c *CancelTxConfigurator) WithGasLimit(gasLimit uint64) *CancelTxConfigurator {
	c.gasLimit = &gasLimit
	return c
}

// From returns a copy of the sender whose nonce is cancelled.
func (c *CancelTxConfigurator) From() *types.Address {
	if c == nil || c.from == nil {
		return nil
	}
	return c.from.Copy()
}

// To returns nil: the cancel goes to the sender or the zero address, decided at Build from the sender's code.
func (c *CancelTxConfigurator) To() *types.Address {
	return nil
}

// Value returns zero, since a cancel moves no value.
func (c *CancelTxConfigurator) Value() *big.Int {
	return new(big.Int)
}

// Data returns nil, since a cancel carries no calldata.
func (c *CancelTxConfigurator) Data() []byte {
	return nil
}

// ChainID returns a copy of the chain ID, nil when the Builder should fetch it.
func (c *CancelTxConfigurator) ChainID() *big.Int {
	if c == nil {
		return nil
	}
	return ops.BigCopy(c.chainID)
}

// Nonce returns a copy of the nonce being cancelled.
func (c *CancelTxConfigurator) Nonce() *uint64 {
	if c == nil || c.nonce == nil {
		return nil
	}
	return new(*c.nonce)
}

// GasLimit returns a copy of the gas limit, nil for the default 21,000.
func (c *CancelTxConfigurator) GasLimit() *uint64 {
	if c == nil || c.gasLimit == nil {
		return nil
	}
	return new(*c.gasLimit)
}

// CancelTxBuilder packs a CancelTxConfigurator.
type CancelTxBuilder struct{}

// NewCancelTxBuilder returns a CancelTxBuilder.
func NewCancelTxBuilder() *CancelTxBuilder {
	return &CancelTxBuilder{}
}

// Build returns the unsigned cancel: a 21,000-gas, zero-value transfer to the sender itself, or to the zero address when the sender has code
// (an EIP-7702 delegated account would run its delegate on a self-transfer). A legacy original is cancelled with a legacy transaction, any other with type 2.
func (b *CancelTxBuilder) Build(ctx context.Context, cfg Configurator, client rpc.Client) (core.Transaction, error) {
	cc, ok := cfg.(*CancelTxConfigurator)
	if !ok {
		return nil, fmt.Errorf("tx: cancel builder: %w: %T", ErrConfiguratorMismatch, cfg)
	}
	if cc == nil || (cc.original == nil && cc.nonce == nil) {
		return nil, fmt.Errorf("tx: cancel: neither original nor nonce is set")
	}
	var from *types.Address
	var nonce uint64
	var chainID *big.Int
	legacy := false
	if cc.original == nil {
		from, nonce = cc.from, *cc.nonce
	} else {
		switch t := cc.original.(type) {
		case *core.LegacyTx:
			chainID, legacy = t.ChainID, true
		case *core.DynamicFeeTx:
			chainID = t.ChainID
		case *core.SetCodeTx:
			chainID = t.ChainID
		default:
			return nil, fmt.Errorf("%w: %T", ErrUnsupportedTxType, cc.original)
		}
		sender, err := cc.original.Sender()
		if err != nil {
			return nil, fmt.Errorf("tx: cancel: original sender: %w", err)
		}
		from, nonce = sender, cc.original.AddressNonce()
	}
	if from == nil {
		return nil, fmt.Errorf("tx: cancel: from is nil")
	}

	var chainIDHex, codeHex string
	elems := rpc.NewElements()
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
	if cc.gasLimit != nil {
		gasLimit = *cc.gasLimit
	}

	var base core.Transaction
	switch {
	case legacy:
		base = &core.LegacyTx{ChainID: chainID, Nonce: nonce, GasPrice: cc.original.(*core.LegacyTx).GasPrice, GasLimit: gasLimit, To: to}
	case cc.original != nil:
		var tip, feeCap *big.Int
		switch t := cc.original.(type) {
		case *core.DynamicFeeTx:
			tip, feeCap = t.GasTipCap, t.GasFeeCap
		case *core.SetCodeTx:
			tip, feeCap = t.GasTipCap, t.GasFeeCap
		}
		base = &core.DynamicFeeTx{ChainID: chainID, Nonce: nonce, GasTipCap: tip, GasFeeCap: feeCap, GasLimit: gasLimit, To: to}
	default:
		base = &core.DynamicFeeTx{ChainID: chainID, Nonce: nonce, GasLimit: gasLimit, To: to}
	}

	speedUp := *cc.speedUp
	speedUp.original = base
	cancel, err := NewSpeedUpTxBuilder().Build(ctx, &speedUp, client)
	if err != nil {
		return nil, fmt.Errorf("tx: cancel: %w", err)
	}
	return cancel, nil
}

// WaitForReplacement polls the receipts of every hash sent at from's nonce until one is mined, returning it (reverted or not) once its transaction is confirmed to be from "from" at nonce in the receipt's block.
// A mined hash at another nonce fails with ErrReplacementNonceMismatch; if the nonce is mined with none of hashes having a receipt for three polls in a row, it fails with ErrNonceUsedElsewhere.
func WaitForReplacement(ctx context.Context, client rpc.Client, from *types.Address, nonce uint64, hashes []types.Hash, pollInterval, timeout time.Duration) (*core.Receipt, error) {
	if from == nil {
		return nil, fmt.Errorf("tx: wait for replacement: from is nil")
	}
	if len(hashes) == 0 {
		return nil, fmt.Errorf("tx: wait for replacement: no hashes")
	}
	if pollInterval <= 0 {
		pollInterval = defaultReceiptPollInterval
	}
	if timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, timeout)
		defer cancel()
	}

	passed, lookups := 0, 0
	for {
		receipts := make([]core.Receipt, len(hashes))
		var nonceHex string
		elems := rpc.NewElements()
		for i := range hashes {
			elems.With(rpc.ETHGetTransactionReceipt(fmt.Sprintf("receipt%d", i), hashes[i].String(), &receipts[i]))
		}
		elems.With(rpc.ETHGetTransactionCount("nonce", from.String(), rpc.BlockTagLatest, &nonceHex))
		if err := client.Batch(ctx, elems); err != nil {
			return nil, fmt.Errorf("tx: wait for replacement: %w", err)
		}

		retry := false
		for i := range receipts {
			if !receipts[i].Mined() {
				continue
			}
			if !receipts[i].TxHash.Equal(&hashes[i]) {
				return nil, fmt.Errorf("%w: receipt for %s, asked for %s", ErrReceiptHashMismatch, receipts[i].TxHash, &hashes[i])
			}
			if !from.Equal(receipts[i].From) {
				return nil, fmt.Errorf("tx: wait for replacement: %w: receipt %s is from %v, not %s", rpc.ErrInvalidResponse, &hashes[i], receipts[i].From, from)
			}
			info, err := GetTransaction(ctx, client, &hashes[i])
			if err != nil && !errors.Is(err, ErrTransactionNotFound) {
				return nil, fmt.Errorf("tx: wait for replacement: %w", err)
			}
			if err == nil && info.Nonce != nonce {
				return nil, fmt.Errorf("%w: %s has nonce %d, not %d", ErrReplacementNonceMismatch, &hashes[i], info.Nonce, nonce)
			}
			if err == nil && info.BlockHash != nil && info.BlockHash.Equal(receipts[i].BlockHash) {
				return &receipts[i], nil
			}
			lookups++
			if lookups >= 3 {
				return nil, fmt.Errorf("tx: wait for replacement: %w: %s has a receipt in block %v but its transaction is not found in that block after %d lookups", rpc.ErrInvalidResponse, &hashes[i], receipts[i].BlockHash, lookups)
			}
			retry = true
			break
		}
		if retry {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(pollInterval):
			}
			continue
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

// minBump returns the least fee replacing orig raised by bump percent, orig + orig*bump/100 and at least orig+1.
// A nil orig needs no minimum and returns 0.
func minBump(orig *big.Int, bump uint64) *big.Int {
	if orig == nil {
		return new(big.Int)
	}
	m := ops.BigAdd(orig, ops.BigMulDiv(orig, bump, 100))
	if floor := ops.BigAdd(orig, big.NewInt(1)); ops.BigLt(m, floor) {
		return floor
	}
	return m
}
