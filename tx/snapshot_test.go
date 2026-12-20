package tx

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/rpc/mocks"
)

func TestLegacyBuildCopiesInputs(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
	require.NoError(t, err)
	from := core.PubkeyToAddress(key.PublicKey())
	to := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	value := big.NewInt(1)
	data := []byte{0x01, 0x02}
	chainID := big.NewInt(1)
	gasPrice := big.NewInt(10)

	cfg := NewLegacyTxConfigurator(from, to, value, data).WithChainID(chainID).WithNonce(1).WithGasPrice(gasPrice).WithGasLimit(21_000)
	txn, err := NewLegacyTxBuilder().Build(t.Context(), cfg, mocks.NewClient(t))
	require.NoError(t, err)
	require.NoError(t, txn.Sign(key))
	raw, err := txn.EncodeRLP()
	require.NoError(t, err)
	hash, err := txn.Hash()
	require.NoError(t, err)

	*to = *types.MustNewAddressFromHex("0x000000000000000000000000000000000000bEEF")
	value.SetUint64(2)
	data[0] = 0xff
	chainID.SetUint64(5)
	gasPrice.SetUint64(99)

	after, err := txn.EncodeRLP()
	require.NoError(t, err)
	require.Equal(t, raw, after)
	afterHash, err := txn.Hash()
	require.NoError(t, err)
	require.True(t, hash.Equal(afterHash))
	sender, err := txn.Sender()
	require.NoError(t, err)
	require.True(t, from.Equal(sender))
}

func TestDynamicFeeBuildCopiesInputs(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
	require.NoError(t, err)
	from := core.PubkeyToAddress(key.PublicKey())
	to := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	value := big.NewInt(1)
	data := []byte{0x01, 0x02}
	chainID := big.NewInt(1)
	tip := big.NewInt(1)
	feeCap := big.NewInt(10)
	slot := types.MustNewHashFromHex("0x0000000000000000000000000000000000000000000000000000000000000001")
	al := core.AccessList{{Address: types.MustNewAddressFromHex("0x000000000000000000000000000000000000c0DE"), StorageKeys: []types.Hash{*slot}}}

	cfg := NewDynamicFeeTxConfigurator(from, to, value, data).
		WithChainID(chainID).
		WithNonce(1).
		WithGasTipCap(tip).
		WithGasFeeCap(feeCap).
		WithGasLimit(30_000).
		WithAccessList(al)
	txn, err := NewDynamicFeeTxBuilder().Build(t.Context(), cfg, mocks.NewClient(t))
	require.NoError(t, err)
	require.NoError(t, txn.Sign(key))
	raw, err := txn.EncodeRLP()
	require.NoError(t, err)
	hash, err := txn.Hash()
	require.NoError(t, err)

	*to = *types.MustNewAddressFromHex("0x000000000000000000000000000000000000bEEF")
	value.SetUint64(2)
	data[0] = 0xff
	chainID.SetUint64(5)
	tip.SetUint64(7)
	feeCap.SetUint64(70)
	*al[0].Address = *types.MustNewAddressFromHex("0x000000000000000000000000000000000000bEEF")
	al[0].StorageKeys[0] = *types.MustNewHashFromHex("0x00000000000000000000000000000000000000000000000000000000000000ff")

	after, err := txn.EncodeRLP()
	require.NoError(t, err)
	require.Equal(t, raw, after)
	afterHash, err := txn.Hash()
	require.NoError(t, err)
	require.True(t, hash.Equal(afterHash))
	sender, err := txn.Sender()
	require.NoError(t, err)
	require.True(t, from.Equal(sender))
}

func TestSetCodeBuildCopiesInputs(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
	require.NoError(t, err)
	authority, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	from := core.PubkeyToAddress(key.PublicKey())
	to := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	value := big.NewInt(1)
	data := []byte{0x01, 0x02}
	chainID := big.NewInt(1)
	tip := big.NewInt(1)
	feeCap := big.NewInt(10)
	slot := types.MustNewHashFromHex("0x0000000000000000000000000000000000000000000000000000000000000001")
	al := core.AccessList{{Address: types.MustNewAddressFromHex("0x000000000000000000000000000000000000c0DE"), StorageKeys: []types.Hash{*slot}}}
	auths := core.AuthorizationList{{ChainID: big.NewInt(1), Address: types.MustNewAddressFromHex("0x000000000000000000000000000000000000c0DE"), Nonce: 0}}
	require.NoError(t, auths[0].Sign(authority))

	cfg := NewSetCodeTxConfigurator(from, to, value, data, auths).
		WithChainID(chainID).
		WithNonce(1).
		WithGasTipCap(tip).
		WithGasFeeCap(feeCap).
		WithGasLimit(80_000).
		WithAccessList(al)
	txn, err := NewSetCodeTxBuilder().Build(t.Context(), cfg, mocks.NewClient(t))
	require.NoError(t, err)
	require.NoError(t, txn.Sign(key))
	raw, err := txn.EncodeRLP()
	require.NoError(t, err)
	hash, err := txn.Hash()
	require.NoError(t, err)

	*to = *types.MustNewAddressFromHex("0x000000000000000000000000000000000000bEEF")
	value.SetUint64(2)
	data[0] = 0xff
	chainID.SetUint64(5)
	tip.SetUint64(7)
	feeCap.SetUint64(70)
	*al[0].Address = *types.MustNewAddressFromHex("0x000000000000000000000000000000000000bEEF")
	al[0].StorageKeys[0] = *types.MustNewHashFromHex("0x00000000000000000000000000000000000000000000000000000000000000ff")
	auths[0].ChainID.SetUint64(5)
	*auths[0].Address = *types.MustNewAddressFromHex("0x000000000000000000000000000000000000bEEF")
	auths[0].Nonce = 9

	after, err := txn.EncodeRLP()
	require.NoError(t, err)
	require.Equal(t, raw, after)
	afterHash, err := txn.Hash()
	require.NoError(t, err)
	require.True(t, hash.Equal(afterHash))
	sender, err := txn.Sender()
	require.NoError(t, err)
	require.True(t, from.Equal(sender))
}

func TestSpeedUpBuildCopiesOriginalAndFees(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
	require.NoError(t, err)
	from := core.PubkeyToAddress(key.PublicKey())

	legacy := &core.LegacyTx{ChainID: big.NewInt(1), Nonce: 3, GasPrice: big.NewInt(100), GasLimit: 21_000, To: types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD"), Value: big.NewInt(1), Data: []byte{0x01}}
	gasPrice := big.NewInt(200)
	replacement, err := NewSpeedUpTxBuilder().Build(t.Context(), NewSpeedUpTxConfigurator(legacy).WithGasPrice(gasPrice), mocks.NewClient(t))
	require.NoError(t, err)
	require.NoError(t, replacement.Sign(key))
	raw, err := replacement.EncodeRLP()
	require.NoError(t, err)

	*legacy.To = *types.MustNewAddressFromHex("0x000000000000000000000000000000000000bEEF")
	legacy.Value.SetUint64(2)
	legacy.Data[0] = 0xff
	legacy.ChainID.SetUint64(5)
	gasPrice.SetUint64(999)

	after, err := replacement.EncodeRLP()
	require.NoError(t, err)
	require.Equal(t, raw, after)
	sender, err := replacement.Sender()
	require.NoError(t, err)
	require.True(t, from.Equal(sender))

	slot := types.MustNewHashFromHex("0x0000000000000000000000000000000000000000000000000000000000000001")
	dynamic := &core.DynamicFeeTx{
		ChainID:    big.NewInt(1),
		Nonce:      4,
		GasTipCap:  big.NewInt(10),
		GasFeeCap:  big.NewInt(20),
		GasLimit:   30_000,
		To:         types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD"),
		Value:      big.NewInt(1),
		Data:       []byte{0x01},
		AccessList: core.AccessList{{Address: types.MustNewAddressFromHex("0x000000000000000000000000000000000000c0DE"), StorageKeys: []types.Hash{*slot}}},
	}
	tip, feeCap := big.NewInt(11), big.NewInt(22)
	replacement, err = NewSpeedUpTxBuilder().Build(t.Context(), NewSpeedUpTxConfigurator(dynamic).WithGasTipCap(tip).WithGasFeeCap(feeCap), mocks.NewClient(t))
	require.NoError(t, err)
	require.NoError(t, replacement.Sign(key))
	raw, err = replacement.EncodeRLP()
	require.NoError(t, err)

	*dynamic.To = *types.MustNewAddressFromHex("0x000000000000000000000000000000000000bEEF")
	dynamic.Value.SetUint64(2)
	dynamic.Data[0] = 0xff
	dynamic.ChainID.SetUint64(5)
	*dynamic.AccessList[0].Address = *types.MustNewAddressFromHex("0x000000000000000000000000000000000000bEEF")
	dynamic.AccessList[0].StorageKeys[0] = *types.MustNewHashFromHex("0x00000000000000000000000000000000000000000000000000000000000000ff")
	tip.SetUint64(999)
	feeCap.SetUint64(999)

	after, err = replacement.EncodeRLP()
	require.NoError(t, err)
	require.Equal(t, raw, after)
	sender, err = replacement.Sender()
	require.NoError(t, err)
	require.True(t, from.Equal(sender))
}

func TestLegacyConfigureCopiesTemplateAndInputs(t *testing.T) {
	from := types.MustNewAddressFromHex("0x000000000000000000000000000000000000a11c")
	to := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	value := big.NewInt(3)
	data := []byte{0x01, 0x02}
	chainID := big.NewInt(1)
	gasPrice := big.NewInt(10)
	so := rpc.NewStateOverride().WithNonce(from, 1)
	tmpl := NewLegacyTxConfigurator(nil, nil, nil, nil).WithChainID(chainID).WithGasPrice(gasPrice).WithStateOverride(so)

	c, err := tmpl.Configure(from, to, value, data)
	require.NoError(t, err)
	cfg := c.(*LegacyTxConfigurator)
	so1, err := cfg.stateOverride.MarshalJSON()
	require.NoError(t, err)

	*from = *types.MustNewAddressFromHex("0x000000000000000000000000000000000000bEEF")
	*to = *types.MustNewAddressFromHex("0x000000000000000000000000000000000000bEEF")
	value.SetUint64(1)
	data[0] = 0xff
	chainID.SetUint64(5)
	gasPrice.SetUint64(70)
	so.WithNonce(to, 9)

	require.True(t, cfg.From().Equal(types.MustNewAddressFromHex("0x000000000000000000000000000000000000a11c")))
	require.True(t, cfg.To().Equal(types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")))
	require.Equal(t, int64(3), cfg.Value().Int64())
	require.Equal(t, []byte{0x01, 0x02}, cfg.Data())
	require.Equal(t, int64(1), cfg.ChainID().Int64())
	require.Equal(t, int64(10), cfg.GasPrice().Int64())
	so2, err := cfg.stateOverride.MarshalJSON()
	require.NoError(t, err)
	require.Equal(t, so1, so2)
}

func TestDynamicFeeConfigureCopiesTemplateAndInputs(t *testing.T) {
	from := types.MustNewAddressFromHex("0x000000000000000000000000000000000000a11c")
	to := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	value := big.NewInt(3)
	data := []byte{0x01, 0x02}
	chainID := big.NewInt(1)
	tip := big.NewInt(1)
	feeCap := big.NewInt(10)
	slot := types.MustNewHashFromHex("0x0000000000000000000000000000000000000000000000000000000000000001")
	al := core.AccessList{{Address: types.MustNewAddressFromHex("0x000000000000000000000000000000000000c0DE"), StorageKeys: []types.Hash{*slot}}}
	so := rpc.NewStateOverride().WithNonce(from, 1)
	tmpl := NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(chainID).
		WithGasTipCap(tip).
		WithGasFeeCap(feeCap).
		WithAccessList(al).
		WithStateOverride(so)

	c, err := tmpl.Configure(from, nil, value, data)
	require.NoError(t, err)
	cfg := c.(*DynamicFeeTxConfigurator)
	require.Nil(t, cfg.To())
	c, err = tmpl.Configure(from, to, value, data)
	require.NoError(t, err)
	cfg = c.(*DynamicFeeTxConfigurator)
	so1, err := cfg.stateOverride.MarshalJSON()
	require.NoError(t, err)

	*from = *types.MustNewAddressFromHex("0x000000000000000000000000000000000000bEEF")
	*to = *types.MustNewAddressFromHex("0x000000000000000000000000000000000000bEEF")
	value.SetUint64(1)
	data[0] = 0xff
	chainID.SetUint64(5)
	tip.SetUint64(7)
	feeCap.SetUint64(70)
	*al[0].Address = *types.MustNewAddressFromHex("0x000000000000000000000000000000000000bEEF")
	al[0].StorageKeys[0] = *types.MustNewHashFromHex("0x00000000000000000000000000000000000000000000000000000000000000ff")
	so.WithNonce(to, 9)

	require.True(t, cfg.From().Equal(types.MustNewAddressFromHex("0x000000000000000000000000000000000000a11c")))
	require.True(t, cfg.To().Equal(types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")))
	require.Equal(t, int64(3), cfg.Value().Int64())
	require.Equal(t, []byte{0x01, 0x02}, cfg.Data())
	require.Equal(t, int64(1), cfg.ChainID().Int64())
	require.Equal(t, int64(1), cfg.GasTipCap().Int64())
	require.Equal(t, int64(10), cfg.GasFeeCap().Int64())
	require.True(t, cfg.AccessList()[0].Address.Equal(types.MustNewAddressFromHex("0x000000000000000000000000000000000000c0DE")))
	require.True(t, cfg.AccessList()[0].StorageKeys[0].Equal(slot))
	so2, err := cfg.stateOverride.MarshalJSON()
	require.NoError(t, err)
	require.Equal(t, so1, so2)
}

func TestSetCodeConfigureCopiesTemplateAndInputs(t *testing.T) {
	authority, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	from := types.MustNewAddressFromHex("0x000000000000000000000000000000000000a11c")
	to := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	value := big.NewInt(3)
	data := []byte{0x01, 0x02}
	chainID := big.NewInt(1)
	tip := big.NewInt(1)
	feeCap := big.NewInt(10)
	slot := types.MustNewHashFromHex("0x0000000000000000000000000000000000000000000000000000000000000001")
	al := core.AccessList{{Address: types.MustNewAddressFromHex("0x000000000000000000000000000000000000c0DE"), StorageKeys: []types.Hash{*slot}}}
	auths := core.AuthorizationList{{ChainID: big.NewInt(1), Address: types.MustNewAddressFromHex("0x000000000000000000000000000000000000c0DE"), Nonce: 0}}
	require.NoError(t, auths[0].Sign(authority))
	so := rpc.NewStateOverride().WithNonce(from, 1)
	tmpl := NewSetCodeTxConfigurator(nil, nil, nil, nil, auths).
		WithChainID(chainID).
		WithGasTipCap(tip).
		WithGasFeeCap(feeCap).
		WithAccessList(al).
		WithStateOverride(so)

	c, err := tmpl.Configure(from, to, value, data)
	require.NoError(t, err)
	cfg := c.(*SetCodeTxConfigurator)
	so1, err := cfg.stateOverride.MarshalJSON()
	require.NoError(t, err)

	*from = *types.MustNewAddressFromHex("0x000000000000000000000000000000000000bEEF")
	*to = *types.MustNewAddressFromHex("0x000000000000000000000000000000000000bEEF")
	value.SetUint64(1)
	data[0] = 0xff
	chainID.SetUint64(5)
	tip.SetUint64(7)
	feeCap.SetUint64(70)
	*al[0].Address = *types.MustNewAddressFromHex("0x000000000000000000000000000000000000bEEF")
	al[0].StorageKeys[0] = *types.MustNewHashFromHex("0x00000000000000000000000000000000000000000000000000000000000000ff")
	auths[0].ChainID.SetUint64(5)
	*auths[0].Address = *types.MustNewAddressFromHex("0x000000000000000000000000000000000000bEEF")
	auths[0].Nonce = 9
	so.WithNonce(to, 9)

	require.True(t, cfg.From().Equal(types.MustNewAddressFromHex("0x000000000000000000000000000000000000a11c")))
	require.True(t, cfg.To().Equal(types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")))
	require.Equal(t, int64(3), cfg.Value().Int64())
	require.Equal(t, []byte{0x01, 0x02}, cfg.Data())
	require.Equal(t, int64(1), cfg.ChainID().Int64())
	require.Equal(t, int64(1), cfg.GasTipCap().Int64())
	require.Equal(t, int64(10), cfg.GasFeeCap().Int64())
	require.True(t, cfg.AccessList()[0].Address.Equal(types.MustNewAddressFromHex("0x000000000000000000000000000000000000c0DE")))
	require.True(t, cfg.AccessList()[0].StorageKeys[0].Equal(slot))
	az := cfg.AuthorizationList()
	require.Equal(t, int64(1), az[0].ChainID.Int64())
	require.True(t, az[0].Address.Equal(types.MustNewAddressFromHex("0x000000000000000000000000000000000000c0DE")))
	require.Equal(t, uint64(0), az[0].Nonce)
	so2, err := cfg.stateOverride.MarshalJSON()
	require.NoError(t, err)
	require.Equal(t, so1, so2)
}

func TestNilConfiguratorGettersReturnZero(t *testing.T) {
	var lc *LegacyTxConfigurator
	require.Nil(t, lc.From())
	require.Nil(t, lc.To())
	require.Nil(t, lc.Value())
	require.Nil(t, lc.Data())
	require.Nil(t, lc.ChainID())
	require.Nil(t, lc.Nonce())
	require.Nil(t, lc.GasLimit())
	require.Nil(t, lc.GasPrice())

	var dc *DynamicFeeTxConfigurator
	require.Nil(t, dc.From())
	require.Nil(t, dc.To())
	require.Nil(t, dc.Value())
	require.Nil(t, dc.Data())
	require.Nil(t, dc.ChainID())
	require.Nil(t, dc.Nonce())
	require.Nil(t, dc.GasLimit())
	require.Nil(t, dc.GasTipCap())
	require.Nil(t, dc.GasFeeCap())
	require.Nil(t, dc.AccessList())

	var sc *SetCodeTxConfigurator
	require.Nil(t, sc.From())
	require.Nil(t, sc.To())
	require.Nil(t, sc.Value())
	require.Nil(t, sc.Data())
	require.Nil(t, sc.ChainID())
	require.Nil(t, sc.Nonce())
	require.Nil(t, sc.GasLimit())
	require.Nil(t, sc.GasTipCap())
	require.Nil(t, sc.GasFeeCap())
	require.Nil(t, sc.AccessList())
	require.Nil(t, sc.AuthorizationList())
	require.Nil(t, sc.StateOverride())
	require.Zero(t, sc.ExtraGas())

	var su *SpeedUpTxConfigurator
	require.Nil(t, su.From())
	require.Nil(t, su.To())
	require.Nil(t, su.Value())
	require.Nil(t, su.Data())
	require.Nil(t, su.ChainID())
	require.Nil(t, su.Nonce())
	require.Nil(t, su.GasLimit())

	var cc *CancelTxConfigurator
	require.Nil(t, cc.From())
	require.Nil(t, cc.To())
	require.Nil(t, cc.Data())
	require.Nil(t, cc.ChainID())
	require.Nil(t, cc.Nonce())
	require.Nil(t, cc.GasLimit())
}
