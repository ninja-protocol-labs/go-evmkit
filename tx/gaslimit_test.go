package tx

import (
	"context"
	"encoding/json"
	"errors"
	"math/big"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/rpc/mocks"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestMaxTxGasIsEIP7825Cap(t *testing.T) {
	require.Equal(t, uint64(16_777_216), MaxTxGas)
}

func TestBuildCapsBufferedGasLimit(t *testing.T) {
	from, err := types.NewAddressFromHex("0x1111111111111111111111111111111111111111")
	require.NoError(t, err)
	to, err := types.NewAddressFromHex("0x2222222222222222222222222222222222222222")
	require.NoError(t, err)

	var estimate string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var reqs []struct {
			ID     string            `json:"id"`
			Method string            `json:"method"`
			Params []json.RawMessage `json:"params"`
		}
		require.NoError(t, json.NewDecoder(r.Body).Decode(&reqs))
		resps := make([]map[string]any, 0, len(reqs))
		for _, req := range reqs {
			var result any
			switch req.Method {
			case rpc.MethodETHChainID:
				result = "0x1"
			case rpc.MethodETHGetTransactionCount:
				result = "0x5"
			case rpc.MethodETHGasPrice:
				result = "0x3b9aca00"
			case rpc.MethodETHMaxPriorityFeePerGas:
				result = "0x1"
			case rpc.MethodETHFeeHistory:
				result = map[string]any{"oldestBlock": "0x1", "baseFeePerGas": []any{"0x7", "0x7"}, "gasUsedRatio": []any{0.5}, "reward": []any{[]any{"0x1"}}}
			case rpc.MethodETHEstimateGas:
				result = estimate
			}
			resps = append(resps, map[string]any{"jsonrpc": "2.0", "id": req.ID, "result": result})
		}
		require.NoError(t, json.NewEncoder(w).Encode(resps))
	}))
	defer srv.Close()
	cli := rpc.NewClient(srv.URL)
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
	require.NoError(t, err)
	authorization := core.Authorization{ChainID: big.NewInt(1), Address: to}
	require.NoError(t, authorization.Sign(key))

	for kind := range 3 {
		for _, tc := range []struct {
			name     string
			estimate string
			buffer   uint64
			limit    uint64
			want     uint64
			wantErr  string
		}{
			{"no buffer", "0x5208", 0, 0, 21_000, ""},
			{"100 percent", "0x5208", 100, 0, 21_000, ""},
			{"buffered under the cap", "0x186a0", 130, 0, 130_000, ""},
			{"buffered exactly to the cap", "0x800000", 200, 0, MaxTxGas, ""},
			{"16M x 1.3 is capped", "0xf42400", 130, 0, MaxTxGas, ""},
			{"estimate at the cap stays", "0x1000000", 130, 0, MaxTxGas, ""},
			{"20M x 1.3 is left to the node", "0x1312d00", 130, 0, 26_000_000, ""},
			{"estimate above the cap without buffer", "0x1312d00", 0, 0, 20_000_000, ""},
			{"shrinking buffer", "0x1312d00", 50, 0, 10_000_000, ""},
			{"explicit limit above the cap is kept", "0x5208", 130, 30_000_000, 30_000_000, ""},
			{"huge buffer on a small estimate is capped", "0x5208", ^uint64(0), 0, MaxTxGas, ""},
			{"buffer whose product passes 2^64 on a capped estimate", "0x1000000", uint64(1) << 60, 0, MaxTxGas, ""},
			{"max estimate halved without overflow", "0xffffffffffffffff", 50, 0, 9_223_372_036_854_775_807, ""},
			{"max estimate at 101 percent overflows", "0xffffffffffffffff", 101, 0, 0, "tx: gasLimit: estimate 18446744073709551615 buffered by 101% overflows uint64"},
			{"above-cap estimate whose buffer overflows", "0x100000000000000", ^uint64(0), 0, 0, "tx: gasLimit: estimate 72057594037927936 buffered by 18446744073709551615% overflows uint64"},
			{"largest estimate that fits at 200 percent", "0x7fffffffffffffff", 200, 0, 18_446_744_073_709_551_614, ""},
			{"explicit limit ignores an overflowing buffer", "0xffffffffffffffff", 130, 21_000, 21_000, ""},
		} {
			var b Builder
			var cfg Configurator
			switch kind {
			case 0:
				lc := NewLegacyTxConfigurator(from, to, big.NewInt(0), []byte{0x01}).WithGasLimitBuffer(tc.buffer)
				if tc.limit != 0 {
					lc.WithGasLimit(tc.limit)
				}
				b, cfg = NewLegacyTxBuilder(), lc
			case 1:
				dc := NewDynamicFeeTxConfigurator(from, to, big.NewInt(0), []byte{0x01}).WithGasLimitBuffer(tc.buffer)
				if tc.limit != 0 {
					dc.WithGasLimit(tc.limit)
				}
				b, cfg = NewDynamicFeeTxBuilder(), dc
			case 2:
				sc := NewSetCodeTxConfigurator(from, to, big.NewInt(0), []byte{0x01}, []core.Authorization{authorization}).WithGasLimitBuffer(tc.buffer)
				if tc.limit != 0 {
					sc.WithGasLimit(tc.limit)
				}
				b, cfg = NewSetCodeTxBuilder(), sc
			}

			estimate = tc.estimate
			packed, err := b.Build(t.Context(), cfg, cli)
			if tc.wantErr != "" {
				require.EqualError(t, err, tc.wantErr, "kind %d %s", kind, tc.name)
				continue
			}
			require.NoError(t, err, "kind %d %s", kind, tc.name)
			require.Equal(t, tc.want, packed.Gas(), "kind %d %s", kind, tc.name)
		}
	}
}

func TestBufferGasLimit(t *testing.T) {
	mx := ^uint64(0)
	for _, c := range []struct {
		n, pct, v uint64
		err       bool
	}{
		{21000, 0, 21000, false},
		{21000, 100, 21000, false},
		{21000, 120, 25200, false},
		{21000, 50, 10500, false},
		{MaxTxGas, 120, MaxTxGas, false},
		{MaxTxGas - 1, 200, MaxTxGas, false},
		{MaxTxGas + 1, 120, (MaxTxGas + 1) * 120 / 100, false},
		{MaxTxGas + 1, 50, (MaxTxGas + 1) / 2, false},
		{MaxTxGas, mx, MaxTxGas, false},
		{MaxTxGas + 1, mx, 0, true},
		{mx, 101, 0, true},
		{mx, 100, mx, false},
		{mx, 99, mx/100*99 + mx%100*99/100, false},
	} {
		v, err := bufferGasLimit(c.n, c.pct)
		if c.err {
			require.Error(t, err, "n %d pct %d", c.n, c.pct)
			continue
		}
		require.NoError(t, err, "n %d pct %d", c.n, c.pct)
		require.Equal(t, c.v, v, "n %d pct %d", c.n, c.pct)
	}
}

func TestBufferGasLimitMatchesBigMath(t *testing.T) {
	mx := ^uint64(0)
	for _, n := range []uint64{0, 1, 21000, MaxTxGas / 2, MaxTxGas - 1, MaxTxGas, MaxTxGas + 1, 1 << 40, mx / 2, mx - 1, mx} {
		for _, pct := range []uint64{0, 1, 50, 99, 100, 101, 120, 200, 1000, mx} {
			v, err := bufferGasLimit(n, pct)
			e := new(big.Int).SetUint64(n)
			if pct != 0 && pct != 100 {
				e.Mul(e, new(big.Int).SetUint64(pct)).Quo(e, big.NewInt(100))
			}
			switch {
			case n <= MaxTxGas && e.Cmp(new(big.Int).SetUint64(MaxTxGas)) > 0:
				require.NoError(t, err, "n %d pct %d", n, pct)
				require.Equal(t, MaxTxGas, v, "n %d pct %d", n, pct)
			case !e.IsUint64():
				require.Error(t, err, "n %d pct %d", n, pct)
			default:
				require.NoError(t, err, "n %d pct %d", n, pct)
				require.Equal(t, e.Uint64(), v, "n %d pct %d", n, pct)
			}
		}
	}
}

func TestBuildSendsPresetNonceAndFeesToEstimateGas(t *testing.T) {
	from := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	to := types.MustNewAddressFromHex("0xe05fcC23807536bEe418f142D19fa0d21BB0cfF7")
	sig, err := encoding.Hex.Decode("0xd03b6ab951642993417a43589dfa1f3bc3c68b8181841298553e8ccdcd8eaac7" + "56f6f045cd96573286df6049415d0692cd61f3e8d5a016d89373d85f436f07d0" + "01")
	require.NoError(t, err)
	signature, err := types.NewSignatureFromBytes(sig)
	require.NoError(t, err)
	az := core.AuthorizationList{{ChainID: big.NewInt(1), Address: from, Nonce: 7, Signature: signature}}

	for _, tc := range []struct {
		name string
		b    Builder
		cfg  Configurator
		want rpc.CallArgs
	}{
		{"legacy unset", NewLegacyTxBuilder(), NewLegacyTxConfigurator(from, to, nil, nil).WithChainID(big.NewInt(1)),
			rpc.CallArgs{From: from.String(), To: to.String(), Value: "0x0", Data: "0x"}},
		{"legacy preset", NewLegacyTxBuilder(), NewLegacyTxConfigurator(from, to, big.NewInt(5), []byte{0xab}).WithChainID(big.NewInt(1)).WithNonce(9).WithGasPrice(big.NewInt(300)),
			rpc.CallArgs{From: from.String(), To: to.String(), Value: "0x5", Data: "0xab", Nonce: "0x9", GasPrice: "0x12c"}},
		{"dynamic preset", NewDynamicFeeTxBuilder(), NewDynamicFeeTxConfigurator(from, to, nil, nil).WithChainID(big.NewInt(1)).WithNonce(9).WithGasFeeCap(big.NewInt(300)).WithGasTipCap(big.NewInt(2)),
			rpc.CallArgs{From: from.String(), To: to.String(), Value: "0x0", Data: "0x", Nonce: "0x9", MaxFeePerGas: "0x12c", MaxPriorityFeePerGas: "0x2"}},
		{"dynamic fee cap only", NewDynamicFeeTxBuilder(), NewDynamicFeeTxConfigurator(from, to, nil, nil).WithChainID(big.NewInt(1)).WithGasFeeCap(big.NewInt(300)),
			rpc.CallArgs{From: from.String(), To: to.String(), Value: "0x0", Data: "0x", MaxFeePerGas: "0x12c"}},
		{"dynamic tip only", NewDynamicFeeTxBuilder(), NewDynamicFeeTxConfigurator(from, to, nil, nil).WithChainID(big.NewInt(1)).WithGasTipCap(big.NewInt(2)),
			rpc.CallArgs{From: from.String(), To: to.String(), Value: "0x0", Data: "0x"}},
		{"set code preset", NewSetCodeTxBuilder(), NewSetCodeTxConfigurator(from, to, nil, nil, az).WithChainID(big.NewInt(1)).WithNonce(9).WithGasFeeCap(big.NewInt(300)).WithGasTipCap(big.NewInt(2)),
			rpc.CallArgs{From: from.String(), To: to.String(), Value: "0x0", Data: "0x", Nonce: "0x9", MaxFeePerGas: "0x12c", MaxPriorityFeePerGas: "0x2", AuthorizationList: az}},
	} {
		var args *rpc.CallArgs
		c := mocks.NewClient(t)
		c.EXPECT().Batch(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, elems rpc.Elements) error {
			for i := range elems.Len() {
				if elems.GetMethod(i) == rpc.MethodETHEstimateGas {
					args = elems.GetParams(i).([]any)[0].(*rpc.CallArgs)
				}
			}
			return errors.New("stop")
		}).Once()

		_, err := tc.b.Build(t.Context(), tc.cfg, c)
		require.ErrorContains(t, err, "stop", tc.name)
		require.NotNil(t, args, tc.name)
		require.Equal(t, tc.want, *args, tc.name)
	}
}

func TestBuildSendsNonceBlockTag(t *testing.T) {
	from := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	to := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	for _, tc := range []struct {
		name string
		b    Builder
		cfg  Configurator
		want string
	}{
		{"legacy default", NewLegacyTxBuilder(), NewLegacyTxConfigurator(from, to, nil, nil).WithChainID(big.NewInt(1)).WithGasPrice(big.NewInt(1)).WithGasLimit(21_000), rpc.BlockTagPending},
		{"legacy latest", NewLegacyTxBuilder(), NewLegacyTxConfigurator(from, to, nil, nil).WithChainID(big.NewInt(1)).WithGasPrice(big.NewInt(1)).WithGasLimit(21_000).WithNonceBlockTag(rpc.BlockTagLatest), rpc.BlockTagLatest},
		{"dynamic default", NewDynamicFeeTxBuilder(), NewDynamicFeeTxConfigurator(from, to, nil, nil).WithChainID(big.NewInt(1)).WithGasTipCap(big.NewInt(1)).WithGasFeeCap(big.NewInt(2)).WithGasLimit(21_000), rpc.BlockTagPending},
		{"dynamic latest", NewDynamicFeeTxBuilder(), NewDynamicFeeTxConfigurator(from, to, nil, nil).WithChainID(big.NewInt(1)).WithGasTipCap(big.NewInt(1)).WithGasFeeCap(big.NewInt(2)).WithGasLimit(21_000).WithNonceBlockTag(rpc.BlockTagLatest), rpc.BlockTagLatest},
	} {
		c := mocks.NewClient(t)
		c.EXPECT().Batch(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, elems rpc.Elements) error {
			require.Equal(t, 1, elems.Len(), tc.name)
			require.Equal(t, rpc.MethodETHGetTransactionCount, elems.GetMethod(0), tc.name)
			require.Equal(t, []any{from.String(), tc.want}, elems.GetParams(0), tc.name)
			*elems.GetResult(0).(*string) = "0x7"
			return nil
		}).Once()

		txn, err := tc.b.Build(t.Context(), tc.cfg, c)
		require.NoError(t, err, tc.name)
		require.Equal(t, uint64(7), txn.AddressNonce(), tc.name)
	}
}

func TestLegacyGasPriceBufferScalesOnlyTheMarketPrice(t *testing.T) {
	from := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	to := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	for _, tc := range []struct {
		pct  uint64
		want string
	}{
		{0, "1000"},
		{100, "1000"},
		{150, "1500"},
		{90, "900"},
	} {
		c := mocks.NewClient(t)
		c.EXPECT().Batch(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, elems rpc.Elements) error {
			require.Equal(t, 1, elems.Len())
			require.Equal(t, rpc.MethodETHGasPrice, elems.GetMethod(0))
			*elems.GetResult(0).(*string) = "0x3e8"
			return nil
		}).Once()

		cfg := NewLegacyTxConfigurator(from, to, nil, nil).WithChainID(big.NewInt(1)).WithNonce(0).WithGasLimit(21_000).WithGasPriceBuffer(tc.pct)
		txn, err := NewLegacyTxBuilder().Build(t.Context(), cfg, c)
		require.NoError(t, err, "pct %d", tc.pct)
		require.Equal(t, tc.want, txn.(*core.LegacyTx).GasPrice.String(), "pct %d", tc.pct)
	}

	explicit := NewLegacyTxConfigurator(from, to, nil, nil).WithChainID(big.NewInt(1)).WithNonce(0).WithGasLimit(21_000).WithGasPrice(big.NewInt(1000)).WithGasPriceBuffer(150)
	txn, err := NewLegacyTxBuilder().Build(t.Context(), explicit, mocks.NewClient(t))
	require.NoError(t, err)
	require.Equal(t, "1000", txn.(*core.LegacyTx).GasPrice.String())
}

func TestBuildDynamicFeeReturnsConcreteTx(t *testing.T) {
	from := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	to := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	cfg := NewDynamicFeeTxConfigurator(from, to, big.NewInt(3), []byte{0xab}).
		WithChainID(big.NewInt(8453)).WithNonce(5).WithGasLimit(21_000).WithGasTipCap(big.NewInt(7)).WithGasFeeCap(big.NewInt(1000))

	dyn, err := NewDynamicFeeTxBuilder().BuildDynamicFee(t.Context(), cfg, mocks.NewClient(t))
	require.NoError(t, err)
	require.Zero(t, big.NewInt(8453).Cmp(dyn.ChainID))
	require.Equal(t, uint64(5), dyn.Nonce)
	require.Equal(t, uint64(21_000), dyn.GasLimit)
	require.Zero(t, big.NewInt(7).Cmp(dyn.GasTipCap))
	require.Zero(t, big.NewInt(1000).Cmp(dyn.GasFeeCap))
	require.True(t, dyn.To.Equal(to))
	require.Zero(t, big.NewInt(3).Cmp(dyn.Value))
	require.Equal(t, []byte{0xab}, dyn.Data)

	packed, err := NewDynamicFeeTxBuilder().Build(t.Context(), cfg, mocks.NewClient(t))
	require.NoError(t, err)
	require.Equal(t, dyn, packed)

	packed, err = NewDynamicFeeTxBuilder().Build(t.Context(), NewLegacyTxConfigurator(from, to, nil, nil), mocks.NewClient(t))
	require.ErrorIs(t, err, ErrConfiguratorMismatch)
	require.Nil(t, packed)
}

func TestBuildLegacyReturnsConcreteTx(t *testing.T) {
	from := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	to := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	cfg := NewLegacyTxConfigurator(from, to, big.NewInt(3), []byte{0xab}).
		WithChainID(big.NewInt(56)).WithNonce(9).WithGasLimit(21_000).WithGasPrice(big.NewInt(300))

	lg, err := NewLegacyTxBuilder().BuildLegacy(t.Context(), cfg, mocks.NewClient(t))
	require.NoError(t, err)
	require.Zero(t, big.NewInt(56).Cmp(lg.ChainID))
	require.Equal(t, uint64(9), lg.Nonce)
	require.Equal(t, uint64(21_000), lg.GasLimit)
	require.Zero(t, big.NewInt(300).Cmp(lg.GasPrice))
	require.True(t, lg.To.Equal(to))
	require.Zero(t, big.NewInt(3).Cmp(lg.Value))
	require.Equal(t, []byte{0xab}, lg.Data)

	packed, err := NewLegacyTxBuilder().Build(t.Context(), cfg, mocks.NewClient(t))
	require.NoError(t, err)
	require.Equal(t, lg, packed)

	packed, err = NewLegacyTxBuilder().Build(t.Context(), NewDynamicFeeTxConfigurator(from, to, nil, nil), mocks.NewClient(t))
	require.ErrorIs(t, err, ErrConfiguratorMismatch)
	require.Nil(t, packed)
}
