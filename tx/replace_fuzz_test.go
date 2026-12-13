package tx

import (
	"context"
	"encoding/json/v2"
	"math/big"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/rpc/mocks"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

// go test -run '^$' -fuzz '^FuzzSpeedUpClearsBumpAndMarket$' -fuzztime=10s ./tx
func FuzzSpeedUpClearsBumpAndMarket(f *testing.F) {
	f.Add(uint64(100), uint64(1_000), uint64(50), uint64(100), uint64(0))
	f.Add(uint64(101), uint64(1_001), uint64(1), uint64(1), uint64(25))
	f.Add(uint64(0), uint64(0), uint64(7), uint64(9), uint64(10))
	f.Add(^uint64(0), ^uint64(0), ^uint64(0), ^uint64(0), uint64(1_000))
	to := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	f.Fuzz(func(t *testing.T, origTip, origFeeCap, marketTip, marketBase, bump uint64) {
		if origTip > origFeeCap || (bump != 0 && bump < MinBumpPercent) {
			t.Skip()
		}
		original := &core.DynamicFeeTx{ChainID: big.NewInt(10), Nonce: 7, GasTipCap: new(big.Int).SetUint64(origTip), GasFeeCap: new(big.Int).SetUint64(origFeeCap), GasLimit: 21_000, To: to}

		c := mocks.NewClient(t)
		c.EXPECT().Batch(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, elems rpc.Elements) error {
			for i := range elems.Len() {
				switch elems.GetMethod(i) {
				case rpc.MethodETHFeeHistory:
					require.NoError(t, json.Unmarshal([]byte(`{"oldestBlock":"0x1","baseFeePerGas":["`+encoding.Hex.EncodeUint64(marketBase)+`","`+encoding.Hex.EncodeUint64(marketBase)+`"],"gasUsedRatio":[0.5],"reward":[["0x0"]]}`), elems.GetResult(i)))
				case rpc.MethodETHMaxPriorityFeePerGas:
					*elems.GetResult(i).(*string) = encoding.Hex.EncodeUint64(marketTip)
				}
			}
			return nil
		}).Once()

		cfg := NewSpeedUpTxConfigurator(original)
		if bump != 0 {
			cfg.WithBumpPercent(bump)
		}
		packed, err := NewSpeedUpTxBuilder().Build(t.Context(), cfg, c)
		require.NoError(t, err)
		got := packed.(*core.DynamicFeeTx)

		effective := bump
		if effective == 0 {
			effective = MinBumpPercent
		}
		raise := new(big.Int).SetUint64(100 + effective)
		minTip := new(big.Int).Div(new(big.Int).Mul(new(big.Int).SetUint64(origTip), raise), big.NewInt(100))
		if plusOne := new(big.Int).Add(new(big.Int).SetUint64(origTip), big.NewInt(1)); minTip.Cmp(plusOne) < 0 {
			minTip = plusOne
		}
		minFeeCap := new(big.Int).Div(new(big.Int).Mul(new(big.Int).SetUint64(origFeeCap), raise), big.NewInt(100))
		if plusOne := new(big.Int).Add(new(big.Int).SetUint64(origFeeCap), big.NewInt(1)); minFeeCap.Cmp(plusOne) < 0 {
			minFeeCap = plusOne
		}
		marketFeeCap := new(big.Int).Add(new(big.Int).Mul(new(big.Int).SetUint64(marketBase), big.NewInt(2)), new(big.Int).SetUint64(marketTip))

		require.GreaterOrEqual(t, got.GasTipCap.Cmp(minTip), 0, "tip %s below bumped %s", got.GasTipCap, minTip)
		require.GreaterOrEqual(t, got.GasFeeCap.Cmp(minFeeCap), 0, "fee cap %s below bumped %s", got.GasFeeCap, minFeeCap)
		require.GreaterOrEqual(t, got.GasTipCap.Cmp(new(big.Int).SetUint64(marketTip)), 0)
		require.GreaterOrEqual(t, got.GasFeeCap.Cmp(new(big.Int).Add(new(big.Int).Sub(marketFeeCap, new(big.Int).SetUint64(marketTip)), got.GasTipCap)), 0, "the fee cap keeps the base fee headroom above the chosen tip")
		require.LessOrEqual(t, got.GasTipCap.Cmp(got.GasFeeCap), 0)
		require.True(t, got.GasTipCap.Cmp(minTip) == 0 || got.GasTipCap.Uint64() == marketTip, "tip is exactly one of the two candidates")

		require.Positive(t, got.GasTipCap.Cmp(new(big.Int).SetUint64(origTip)), "geth requires a strict tip increase")
		require.Positive(t, got.GasFeeCap.Cmp(new(big.Int).SetUint64(origFeeCap)), "geth requires a strict fee cap increase")
	})
}

// go test -run '^$' -fuzz '^FuzzTransactionInfoRoundTrip$' -fuzztime=10s ./tx
func FuzzTransactionInfoRoundTrip(f *testing.F) {
	f.Add(uint8(2), uint64(0), uint64(21_000), []byte{0x01}, []byte{}, uint64(10), true)
	f.Add(uint8(0), uint64(7), uint64(60_000), []byte{0xff, 0xee}, []byte{0xde, 0xad}, uint64(56), false)
	f.Add(uint8(4), ^uint64(0), ^uint64(0), make([]byte, 32), make([]byte, 100), uint64(11155420), true)
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	if err != nil {
		f.Fatal(err)
	}
	authKey, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
	if err != nil {
		f.Fatal(err)
	}
	to := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	f.Fuzz(func(t *testing.T, kind uint8, nonce, gas uint64, valueBytes, data []byte, chainID uint64, withAccessList bool) {
		if len(valueBytes) > 32 || chainID == 0 {
			t.Skip()
		}
		value := new(big.Int).SetBytes(valueBytes)
		var accessList core.AccessList
		if withAccessList {
			accessList = core.NewAccessList().With(to, *types.NewHashFromBytes(valueBytes))
		}

		var txn core.Transaction
		switch kind % 3 {
		case 0:
			txn = &core.LegacyTx{ChainID: new(big.Int).SetUint64(chainID), Nonce: nonce, GasPrice: big.NewInt(3), GasLimit: gas, To: to, Value: value, Data: data}
		case 1:
			txn = &core.DynamicFeeTx{ChainID: new(big.Int).SetUint64(chainID), Nonce: nonce, GasTipCap: big.NewInt(1), GasFeeCap: big.NewInt(2), GasLimit: gas, To: to, Value: value, Data: data, AccessList: accessList}
		default:
			auth := core.Authorization{ChainID: new(big.Int).SetUint64(chainID), Address: to, Nonce: nonce}
			require.NoError(t, auth.Sign(authKey))
			txn = &core.SetCodeTx{ChainID: new(big.Int).SetUint64(chainID), Nonce: nonce, GasTipCap: big.NewInt(1), GasFeeCap: big.NewInt(2), GasLimit: gas, To: to, Value: value, Data: data, AccessList: accessList, AuthList: []core.Authorization{auth}}
		}
		require.NoError(t, txn.Sign(key))
		want, err := txn.Hash()
		require.NoError(t, err)
		raw, err := txn.EncodeRLP()
		require.NoError(t, err)

		decoded, err := core.DecodeTransaction(raw)
		require.NoError(t, err)
		answer := map[string]any{
			"nonce": encoding.Hex.EncodeUint64(nonce),
			"gas":   encoding.Hex.EncodeUint64(gas),
			"input": encoding.Hex.EncodePrefixed(data),
			"to":    to.String(),
		}
		answer["value"], err = encoding.Hex.EncodeBig(value)
		require.NoError(t, err)
		switch d := decoded.(type) {
		case *core.LegacyTx:
			answer["type"] = "0x0"
			answer["gasPrice"] = "0x3"
			v := new(big.Int).Add(new(big.Int).Mul(new(big.Int).SetUint64(chainID), big.NewInt(2)), big.NewInt(35+int64(d.Signature.V().Uint64())))
			answer["v"], err = encoding.Hex.EncodeBig(v)
			require.NoError(t, err)
			answer["r"], err = encoding.Hex.EncodeBig(d.Signature.R())
			require.NoError(t, err)
			answer["s"], err = encoding.Hex.EncodeBig(d.Signature.S())
			require.NoError(t, err)
		case *core.DynamicFeeTx, *core.SetCodeTx:
			var sig *types.Signature
			var list core.AccessList
			if dyn, ok := d.(*core.DynamicFeeTx); ok {
				answer["type"] = "0x2"
				sig, list = dyn.Signature, dyn.AccessList
			} else {
				setCode := d.(*core.SetCodeTx)
				answer["type"] = "0x4"
				sig, list = setCode.Signature, setCode.AccessList
				auths := make([]any, len(setCode.AuthList))
				for i, a := range setCode.AuthList {
					entry := map[string]any{
						"chainId": encoding.Hex.EncodeUint64(chainID),
						"address": a.Address.String(),
						"nonce":   encoding.Hex.EncodeUint64(a.Nonce),
						"yParity": encoding.Hex.EncodeUint64(a.Signature.V().Uint64()),
					}
					entry["r"], err = encoding.Hex.EncodeBig(a.Signature.R())
					require.NoError(t, err)
					entry["s"], err = encoding.Hex.EncodeBig(a.Signature.S())
					require.NoError(t, err)
					auths[i] = entry
				}
				answer["authorizationList"] = auths
			}
			answer["chainId"] = encoding.Hex.EncodeUint64(chainID)
			answer["maxPriorityFeePerGas"] = "0x1"
			answer["maxFeePerGas"] = "0x2"
			answer["yParity"] = encoding.Hex.EncodeUint64(sig.V().Uint64())
			answer["r"], err = encoding.Hex.EncodeBig(sig.R())
			require.NoError(t, err)
			answer["s"], err = encoding.Hex.EncodeBig(sig.S())
			require.NoError(t, err)
			entries := make([]any, len(list))
			for i, tuple := range list {
				keys := make([]any, len(tuple.StorageKeys))
				for j, k := range tuple.StorageKeys {
					keys[j] = k.String()
				}
				entries[i] = map[string]any{"address": tuple.Address.String(), "storageKeys": keys}
			}
			answer["accessList"] = entries
		}

		encoded, err := json.Marshal(answer)
		require.NoError(t, err)
		var info core.TransactionInfo
		require.NoError(t, json.Unmarshal(encoded, &info))
		require.NotNil(t, info.Tx)
		got, err := info.Tx.Hash()
		require.NoError(t, err)
		require.True(t, got.Equal(want), "parsed %s, signed %s", got, want)
	})
}
