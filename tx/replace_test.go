package tx

import (
	"context"
	"encoding/json/v2"
	"fmt"
	"math/big"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/rpc/mocks"
)

func TestSpeedUpTakesTheLargerOfBumpAndMarket(t *testing.T) {
	to := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	for _, tc := range []struct {
		name       string
		bump       uint64
		origTip    int64
		origFeeCap int64
		marketTip  string
		marketBase string
		wantTip    string
		wantFeeCap string
	}{
		{"market below the bump", 0, 100, 1_000, "0x32", "0x64", "110", "1100"},
		{"market above the bump", 0, 100, 1_000, "0x1f4", "0x5dc", "500", "3500"},
		{"bump floors like geth", 0, 101, 1_001, "0x1", "0x1", "111", "1101"},
		{"tiny fees still rise by one wei", 0, 1, 2, "0x0", "0x0", "2", "3"},
		{"custom bump", 50, 100, 1_000, "0x1", "0x1", "150", "1500"},
		{"zero original fees take the market", 0, 0, 0, "0x7", "0x9", "7", "25"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			original := &core.DynamicFeeTx{ChainID: big.NewInt(10), Nonce: 7, GasTipCap: big.NewInt(tc.origTip), GasFeeCap: big.NewInt(tc.origFeeCap), GasLimit: 50_000, To: to, Value: big.NewInt(5), Data: []byte{0xde, 0xad}, AccessList: core.AccessList{{Address: to}}}

			c := mocks.NewClient(t)
			c.EXPECT().Batch(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, elems rpc.Elements) error {
				require.Equal(t, 2, elems.Len())
				for i := range elems.Len() {
					switch elems.GetMethod(i) {
					case rpc.MethodETHFeeHistory:
						require.NoError(t, json.Unmarshal([]byte(`{"oldestBlock":"0x1","baseFeePerGas":["`+tc.marketBase+`","`+tc.marketBase+`"],"gasUsedRatio":[0.5],"reward":[["0x0"]]}`), elems.GetResult(i)))
					case rpc.MethodETHMaxPriorityFeePerGas:
						*elems.GetResult(i).(*string) = tc.marketTip
					default:
						t.Fatalf("unexpected %s: chainId, nonce and gas must come from the original", elems.GetMethod(i))
					}
				}
				return nil
			}).Once()

			cfg := NewSpeedUpTxConfigurator(original)
			if tc.bump != 0 {
				cfg.WithBumpPercent(tc.bump)
			}
			packed, err := NewSpeedUpTxBuilder().Build(t.Context(), cfg, c)
			require.NoError(t, err)
			got := packed.(*core.DynamicFeeTx)
			require.Equal(t, tc.wantTip, got.GasTipCap.String())
			require.Equal(t, tc.wantFeeCap, got.GasFeeCap.String())
			require.Equal(t, uint64(7), got.Nonce)
			require.Equal(t, uint64(50_000), got.GasLimit)
			require.Equal(t, "10", got.ChainID.String())
			require.True(t, got.To.Equal(to))
			require.Equal(t, "5", got.Value.String())
			require.Equal(t, []byte{0xde, 0xad}, got.Data)
			require.Equal(t, original.AccessList, got.AccessList)
			require.Nil(t, got.Signature)

			got.Data[0] = 0x00
			got.Value.SetInt64(9)
			require.Equal(t, []byte{0xde, 0xad}, original.Data)
			require.Equal(t, "5", original.Value.String())
		})
	}
}

func TestSpeedUpExplicitFeesSkipTheMarketAndMustClearTheBump(t *testing.T) {
	to := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	original := &core.DynamicFeeTx{ChainID: big.NewInt(10), Nonce: 7, GasTipCap: big.NewInt(100), GasFeeCap: big.NewInt(1_000), GasLimit: 21_000, To: to}

	cfg := NewSpeedUpTxConfigurator(original).WithGasTipCap(big.NewInt(110)).WithGasFeeCap(big.NewInt(1_100))
	packed, err := NewSpeedUpTxBuilder().Build(t.Context(), cfg, mocks.NewClient(t))
	require.NoError(t, err)
	require.Equal(t, "110", packed.(*core.DynamicFeeTx).GasTipCap.String())
	require.Equal(t, "1100", packed.(*core.DynamicFeeTx).GasFeeCap.String())

	odd := &core.DynamicFeeTx{ChainID: big.NewInt(10), Nonce: 7, GasTipCap: big.NewInt(101), GasFeeCap: big.NewInt(1_001), GasLimit: 21_000, To: to}
	oddCfg := NewSpeedUpTxConfigurator(odd).WithGasTipCap(big.NewInt(111)).WithGasFeeCap(big.NewInt(1_101))
	packed, err = NewSpeedUpTxBuilder().Build(t.Context(), oddCfg, mocks.NewClient(t))
	require.NoError(t, err, "geth floors old*110/100, so 101 -> 111 is a valid replacement")
	require.Equal(t, "111", packed.(*core.DynamicFeeTx).GasTipCap.String())

	tipOnly := mocks.NewClient(t)
	tipOnly.EXPECT().Batch(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, elems rpc.Elements) error {
		require.Equal(t, 1, elems.Len())
		require.Equal(t, rpc.MethodETHFeeHistory, elems.GetMethod(0))
		require.NoError(t, json.Unmarshal([]byte(`{"oldestBlock":"0x1","baseFeePerGas":["0x1f4","0x1f4"],"gasUsedRatio":[0.5],"reward":[["0x0"]]}`), elems.GetResult(0)))
		return nil
	}).Once()
	packed, err = NewSpeedUpTxBuilder().Build(t.Context(), NewSpeedUpTxConfigurator(original).WithGasTipCap(big.NewInt(300)), tipOnly)
	require.NoError(t, err)
	require.Equal(t, "300", packed.(*core.DynamicFeeTx).GasTipCap.String())
	require.Equal(t, "1300", packed.(*core.DynamicFeeTx).GasFeeCap.String(), "the fee cap is built on the chosen tip, keeping the base fee headroom")

	capOnly := mocks.NewClient(t)
	capOnly.EXPECT().Batch(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, elems rpc.Elements) error {
		for i := range elems.Len() {
			switch elems.GetMethod(i) {
			case rpc.MethodETHFeeHistory:
				require.NoError(t, json.Unmarshal([]byte(`{"oldestBlock":"0x1","baseFeePerGas":["0x1","0x1"],"gasUsedRatio":[0.5],"reward":[["0x0"]]}`), elems.GetResult(i)))
			case rpc.MethodETHMaxPriorityFeePerGas:
				*elems.GetResult(i).(*string) = "0x7d0"
			}
		}
		return nil
	}).Once()
	packed, err = NewSpeedUpTxBuilder().Build(t.Context(), NewSpeedUpTxConfigurator(original).WithGasFeeCap(big.NewInt(1_500)), capOnly)
	require.NoError(t, err)
	require.Equal(t, "1500", packed.(*core.DynamicFeeTx).GasTipCap.String(), "a market tip above the explicit cap is lowered to it")
	require.Equal(t, "1500", packed.(*core.DynamicFeeTx).GasFeeCap.String())

	for _, tc := range []struct {
		name string
		cfg  *SpeedUpTxConfigurator
		want string
	}{
		{"tip one wei short", NewSpeedUpTxConfigurator(original).WithGasTipCap(big.NewInt(109)).WithGasFeeCap(big.NewInt(2_000)), "maxPriorityFeePerGas 109, need at least 110"},
		{"fee cap one wei short", NewSpeedUpTxConfigurator(original).WithGasTipCap(big.NewInt(200)).WithGasFeeCap(big.NewInt(1_099)), "maxFeePerGas 1099, need at least 1100"},
		{"higher bump raises the floor", NewSpeedUpTxConfigurator(original).WithBumpPercent(20).WithGasTipCap(big.NewInt(110)).WithGasFeeCap(big.NewInt(5_000)), "need at least 120"},
		{"bump below the pool minimum", NewSpeedUpTxConfigurator(original).WithBumpPercent(9), "bump 9% is below 10%"},
	} {
		got, err := NewSpeedUpTxBuilder().Build(t.Context(), tc.cfg, mocks.NewClient(t))
		require.ErrorIs(t, err, ErrBumpTooSmall, tc.name)
		require.ErrorContains(t, err, tc.want, tc.name)
		require.Nil(t, got, tc.name)
	}

	tipAboveCapCfg := NewSpeedUpTxConfigurator(original).WithGasTipCap(big.NewInt(5_000)).WithGasFeeCap(big.NewInt(1_100))
	got, err := NewSpeedUpTxBuilder().Build(t.Context(), tipAboveCapCfg, mocks.NewClient(t))
	require.ErrorIs(t, err, core.ErrTipAboveFeeCap)
	require.Nil(t, got)
}

func TestSpeedUpLegacyAndSetCode(t *testing.T) {
	to := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")

	legacy := &core.LegacyTx{ChainID: big.NewInt(56), Nonce: 3, GasPrice: big.NewInt(50_000_000), GasLimit: 21_000, To: to, Value: big.NewInt(1)}
	c := mocks.NewClient(t)
	c.EXPECT().Batch(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, elems rpc.Elements) error {
		require.Equal(t, 1, elems.Len())
		require.Equal(t, rpc.MethodETHGasPrice, elems.GetMethod(0))
		*elems.GetResult(0).(*string) = "0x3b9aca00"
		return nil
	}).Once()
	packed, err := NewSpeedUpTxBuilder().Build(t.Context(), NewSpeedUpTxConfigurator(legacy), c)
	require.NoError(t, err)
	gotLegacy := packed.(*core.LegacyTx)
	require.Equal(t, "1000000000", gotLegacy.GasPrice.String())
	require.Equal(t, "56", gotLegacy.ChainID.String())
	require.Equal(t, uint64(3), gotLegacy.Nonce)

	explicit, err := NewSpeedUpTxBuilder().Build(t.Context(), NewSpeedUpTxConfigurator(legacy).WithGasPrice(big.NewInt(55_000_000)), mocks.NewClient(t))
	require.NoError(t, err)
	require.Equal(t, "55000000", explicit.(*core.LegacyTx).GasPrice.String())
	short, err := NewSpeedUpTxBuilder().Build(t.Context(), NewSpeedUpTxConfigurator(legacy).WithGasPrice(big.NewInt(54_999_999)), mocks.NewClient(t))
	require.ErrorIs(t, err, ErrBumpTooSmall)
	require.Nil(t, short)

	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
	require.NoError(t, err)
	auth := core.Authorization{ChainID: big.NewInt(10), Address: to, Nonce: 4}
	require.NoError(t, auth.Sign(key))
	setCode := &core.SetCodeTx{ChainID: big.NewInt(10), Nonce: 3, GasTipCap: big.NewInt(10), GasFeeCap: big.NewInt(20), GasLimit: 80_000, To: to, Data: []byte{0x01}, AuthList: []core.Authorization{auth}}
	cfg := NewSpeedUpTxConfigurator(setCode).WithGasTipCap(big.NewInt(11)).WithGasFeeCap(big.NewInt(22))
	packed, err = NewSpeedUpTxBuilder().Build(t.Context(), cfg, mocks.NewClient(t))
	require.NoError(t, err)
	gotSetCode := packed.(*core.SetCodeTx)
	require.Len(t, gotSetCode.AuthList, 1)
	require.True(t, gotSetCode.AuthList[0].Signature.Equal(auth.Signature), "the signed authorization is reused as is")
	require.Equal(t, uint64(80_000), gotSetCode.GasLimit)
	require.Equal(t, []byte{0x01}, gotSetCode.Data)
	require.NoError(t, gotSetCode.Sign(key))

	none, err := NewSpeedUpTxBuilder().Build(t.Context(), NewSpeedUpTxConfigurator(nil), mocks.NewClient(t))
	require.ErrorContains(t, err, "original transaction is nil")
	require.Nil(t, none)
}

func TestCancelReplacesWithASelfTransfer(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	sender := core.PubkeyToAddress(key.PublicKey())
	to := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	original := &core.DynamicFeeTx{ChainID: big.NewInt(10), Nonce: 9, GasTipCap: big.NewInt(100), GasFeeCap: big.NewInt(1_000), GasLimit: 90_000, To: to, Value: big.NewInt(5), Data: []byte{0x01}}
	require.NoError(t, original.Sign(key))

	for _, tc := range []struct {
		name   string
		code   string
		wantTo *types.Address
	}{
		{"plain account sends to itself", "0x", sender},
		{"delegated account sends to the zero address", "0xef0100ca11bde05977b3631167028862be2a173976ca11", types.ZeroAddress()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Batch(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, elems rpc.Elements) error {
				require.Equal(t, 1, elems.Len())
				require.Equal(t, rpc.MethodETHGetCode, elems.GetMethod(0))
				require.Equal(t, sender.String(), elems.GetParams(0).([]any)[0])
				*elems.GetResult(0).(*string) = tc.code
				return nil
			}).Once()

			cfg := NewCancelTxConfigurator(original).WithGasTipCap(big.NewInt(110)).WithGasFeeCap(big.NewInt(1_100))
			packed, err := NewCancelTxBuilder().Build(t.Context(), cfg, c)
			require.NoError(t, err)
			cancel := packed.(*core.DynamicFeeTx)
			require.Equal(t, uint64(9), cancel.Nonce)
			require.True(t, cancel.To.Equal(tc.wantTo))
			require.Zero(t, cancel.Amount().Sign())
			require.Empty(t, cancel.Data)
			require.Equal(t, uint64(21_000), cancel.GasLimit)
			require.Equal(t, "10", cancel.ChainID.String())
		})
	}

	plain := mocks.NewClient(t)
	plain.EXPECT().Batch(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, elems rpc.Elements) error {
		*elems.GetResult(0).(*string) = "0x"
		return nil
	}).Once()
	shortCfg := NewCancelTxConfigurator(original).WithGasLimit(30_000).WithGasTipCap(big.NewInt(109)).WithGasFeeCap(big.NewInt(1_100))
	short, err := NewCancelTxBuilder().Build(t.Context(), shortCfg, plain)
	require.ErrorIs(t, err, ErrBumpTooSmall)
	require.Nil(t, short)

	unsigned := &core.DynamicFeeTx{ChainID: big.NewInt(10), Nonce: 1, GasLimit: 21_000, To: to}
	none, err := NewCancelTxBuilder().Build(t.Context(), NewCancelTxConfigurator(unsigned), mocks.NewClient(t))
	require.ErrorContains(t, err, "original sender")
	require.Nil(t, none)
}

func TestCancelLegacyAndByNonce(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	sender := core.PubkeyToAddress(key.PublicKey())
	legacy := &core.LegacyTx{ChainID: big.NewInt(56), Nonce: 4, GasPrice: big.NewInt(50_000_000), GasLimit: 60_000, To: types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD"), Value: big.NewInt(1)}
	require.NoError(t, legacy.Sign(key))

	codeless := mocks.NewClient(t)
	codeless.EXPECT().Batch(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, elems rpc.Elements) error {
		require.Equal(t, 1, elems.Len())
		require.Equal(t, rpc.MethodETHGetCode, elems.GetMethod(0))
		*elems.GetResult(0).(*string) = "0x"
		return nil
	}).Once()
	cfg := NewCancelTxConfigurator(legacy).WithGasLimit(25_000).WithGasPrice(big.NewInt(55_000_000))
	packed, err := NewCancelTxBuilder().Build(t.Context(), cfg, codeless)
	require.NoError(t, err)
	cancel := packed.(*core.LegacyTx)
	require.True(t, cancel.To.Equal(sender))
	require.Equal(t, uint64(4), cancel.Nonce)
	require.Equal(t, "55000000", cancel.GasPrice.String())
	require.Equal(t, uint64(25_000), cancel.GasLimit)

	c := mocks.NewClient(t)
	c.EXPECT().Batch(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, elems rpc.Elements) error {
		require.Equal(t, 2, elems.Len())
		require.Equal(t, rpc.MethodETHChainID, elems.GetMethod(0))
		require.Equal(t, rpc.MethodETHGetCode, elems.GetMethod(1))
		*elems.GetResult(0).(*string) = "0x2105"
		*elems.GetResult(1).(*string) = "0x"
		return nil
	}).Once()
	c.EXPECT().Batch(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, elems rpc.Elements) error {
		require.Equal(t, 2, elems.Len())
		for i := range elems.Len() {
			switch elems.GetMethod(i) {
			case rpc.MethodETHFeeHistory:
				require.NoError(t, json.Unmarshal([]byte(`{"oldestBlock":"0x1","baseFeePerGas":["0x64","0x64"],"gasUsedRatio":[0.5],"reward":[["0x0"]]}`), elems.GetResult(i)))
			case rpc.MethodETHMaxPriorityFeePerGas:
				*elems.GetResult(i).(*string) = "0xa"
			}
		}
		return nil
	}).Once()
	packed, err = NewCancelTxBuilder().Build(t.Context(), NewNonceCancelTxConfigurator(sender, 12), c)
	require.NoError(t, err)
	byNonce := packed.(*core.DynamicFeeTx)
	require.Equal(t, "8453", byNonce.ChainID.String())
	require.Equal(t, uint64(12), byNonce.Nonce)
	require.Equal(t, uint64(21_000), byNonce.GasLimit)
	require.Equal(t, "10", byNonce.GasTipCap.String())
	require.Equal(t, "210", byNonce.GasFeeCap.String())

	none, err := NewCancelTxBuilder().Build(t.Context(), NewNonceCancelTxConfigurator(nil, 1), mocks.NewClient(t))
	require.ErrorContains(t, err, "from is nil")
	require.Nil(t, none)
}

func TestWaitForReplacementReturnsWhicheverIsMined(t *testing.T) {
	from := types.MustNewAddressFromHex("0x7983Ed80830284Aa7915D8d88567AbdAc08F3828")
	original := types.MustNewHashFromHex("0x3309648f6bc5bd69ef09e674bb34596516eea51e30613c6e3773a0fb2f312143")
	replacement := types.MustNewHashFromHex("0x1ebfb8e6f81a2919793072fc5edd7905f5e3eb9d8224623024b0ef8a1e9dc687")
	block := core.Keccak256([]byte("block"))
	minedJSON := fmt.Sprintf(`{"accessList":[],"blockNumber":"0x10","blockHash":%q,"chainId":"0xaa37dc","gas":"0x5208","input":"0x","maxFeePerGas":"0xf4434","maxPriorityFeePerGas":"0xf4240","nonce":"0x0","r":"0xe91ef180de596ed9fcc2a8a85c93f8cc5ad2f4c3d202d5516c10c5f3bc89af8b","s":"0x49d12b570594b02dc72c494480fa23f1c0e205afafde1adfbfbb276aa56cb1fd","to":"0xdc18dc84d6414bfb712a631798c5cf014dab9afd","type":"0x2","v":"0x1","value":"0x3e8","yParity":"0x1"}`, block)
	receiptJSON := fmt.Sprintf(`{"transactionHash":%q,"from":%q,"blockHash":%q,"blockNumber":"0x10","status":"0x1","gasUsed":"0x5208","logs":[]}`, replacement, from, block)

	polls := 0
	c := mocks.NewClient(t)
	c.EXPECT().Batch(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, elems rpc.Elements) error {
		polls++
		require.Equal(t, 3, elems.Len())
		require.Equal(t, rpc.MethodETHGetTransactionReceipt, elems.GetMethod(0))
		require.Equal(t, rpc.MethodETHGetTransactionReceipt, elems.GetMethod(1))
		require.Equal(t, rpc.MethodETHGetTransactionCount, elems.GetMethod(2))
		*elems.GetResult(2).(*string) = "0x0"
		if polls == 2 {
			require.NoError(t, json.Unmarshal([]byte(receiptJSON), elems.GetResult(1)))
		}
		return nil
	}).Twice()
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		require.Equal(t, rpc.MethodETHGetTransactionByHash, e.Method)
		require.Equal(t, []any{replacement.String()}, e.Params)
		return json.Unmarshal([]byte(minedJSON), e.Result)
	}).Once()

	receipt, err := WaitForReplacement(t.Context(), c, from, 0, []types.Hash{*original, *replacement}, time.Millisecond, time.Second)
	require.NoError(t, err)
	require.True(t, receipt.TxHash.Equal(replacement))
	require.Equal(t, 2, polls)

	wrongNonce := mocks.NewClient(t)
	wrongNonce.EXPECT().Batch(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, elems rpc.Elements) error {
		require.NoError(t, json.Unmarshal([]byte(receiptJSON), elems.GetResult(0)))
		*elems.GetResult(1).(*string) = "0x6"
		return nil
	}).Once()
	wrongNonce.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		return json.Unmarshal([]byte(minedJSON), e.Result)
	}).Once()
	receipt, err = WaitForReplacement(t.Context(), wrongNonce, from, 5, []types.Hash{*replacement}, time.Millisecond, time.Second)
	require.ErrorIs(t, err, ErrReplacementNonceMismatch)
	require.ErrorContains(t, err, "nonce 0, not 5")
	require.Nil(t, receipt)

	lookups := []string{`null`, strings.Replace(minedJSON, block.String(), core.Keccak256([]byte("orphan")).String(), 1), minedJSON}
	lagging := mocks.NewClient(t)
	lagging.EXPECT().Batch(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, elems rpc.Elements) error {
		require.NoError(t, json.Unmarshal([]byte(receiptJSON), elems.GetResult(0)))
		*elems.GetResult(1).(*string) = "0x1"
		return nil
	}).Times(3)
	calls := 0
	lagging.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		calls++
		return json.Unmarshal([]byte(lookups[calls-1]), e.Result)
	}).Times(3)
	receipt, err = WaitForReplacement(t.Context(), lagging, from, 0, []types.Hash{*replacement}, time.Millisecond, time.Second)
	require.NoError(t, err)
	require.True(t, receipt.TxHash.Equal(replacement))
	require.Equal(t, 3, calls)

	missing := mocks.NewClient(t)
	missing.EXPECT().Batch(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, elems rpc.Elements) error {
		require.NoError(t, json.Unmarshal([]byte(receiptJSON), elems.GetResult(0)))
		*elems.GetResult(1).(*string) = "0x1"
		return nil
	}).Times(3)
	missing.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		return json.Unmarshal([]byte(`null`), e.Result)
	}).Times(3)
	receipt, err = WaitForReplacement(t.Context(), missing, from, 0, []types.Hash{*replacement}, time.Millisecond, time.Second)
	require.ErrorIs(t, err, rpc.ErrInvalidResponse)
	require.ErrorContains(t, err, "after 3 lookups")
	require.Nil(t, receipt)

	broken := mocks.NewClient(t)
	broken.EXPECT().Batch(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, elems rpc.Elements) error {
		require.NoError(t, json.Unmarshal([]byte(receiptJSON), elems.GetResult(0)))
		*elems.GetResult(1).(*string) = "0x1"
		return nil
	}).Once()
	broken.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		return json.Unmarshal([]byte(strings.Replace(minedJSON, `"value":"0x3e8"`, `"value":"0x3e9"`, 1)), e.Result)
	}).Once()
	receipt, err = WaitForReplacement(t.Context(), broken, from, 0, []types.Hash{*replacement}, time.Millisecond, time.Second)
	require.ErrorIs(t, err, ErrTransactionHashMismatch)
	require.Nil(t, receipt)
}

func TestWaitForReplacementDetectsAForeignTransaction(t *testing.T) {
	from := types.MustNewAddressFromHex("0x833e1d0b8bc979d49d57b65dcf18364694b16d52")
	original := types.MustNewHashFromHex("0x1ebfb8e6f81a2919793072fc5edd7905f5e3eb9d8224623024b0ef8a1e9dc687")

	c := mocks.NewClient(t)
	c.EXPECT().Batch(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, elems rpc.Elements) error {
		*elems.GetResult(1).(*string) = "0xa"
		return nil
	}).Times(3)

	receipt, err := WaitForReplacement(t.Context(), c, from, 9, []types.Hash{*original}, time.Millisecond, time.Second)
	require.ErrorIs(t, err, ErrNonceUsedElsewhere)
	require.Nil(t, receipt)

	nonces := []string{"0xa", "0x9", "0xa", "0xa", "0xa"}
	polls := 0
	flaky := mocks.NewClient(t)
	flaky.EXPECT().Batch(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, elems rpc.Elements) error {
		*elems.GetResult(1).(*string) = nonces[polls]
		polls++
		return nil
	}).Times(5)
	receipt, err = WaitForReplacement(t.Context(), flaky, from, 9, []types.Hash{*original}, time.Millisecond, time.Second)
	require.ErrorIs(t, err, ErrNonceUsedElsewhere)
	require.Nil(t, receipt)
	require.Equal(t, 5, polls, "a poll that sees the nonce unmined again restarts the three-poll count")

	mismatched := mocks.NewClient(t)
	mismatched.EXPECT().Batch(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, elems rpc.Elements) error {
		data := fmt.Sprintf(`{"transactionHash":%q,"blockHash":%q,"blockNumber":"0x10","status":"0x1","gasUsed":"0x5208","logs":[]}`, core.Keccak256([]byte("other")), core.Keccak256([]byte("block")))
		require.NoError(t, json.Unmarshal([]byte(data), elems.GetResult(0)))
		*elems.GetResult(1).(*string) = "0x9"
		return nil
	}).Once()
	receipt, err = WaitForReplacement(t.Context(), mismatched, from, 9, []types.Hash{*original}, time.Millisecond, time.Second)
	require.ErrorIs(t, err, ErrReceiptHashMismatch)
	require.Nil(t, receipt)

	for _, tc := range []struct {
		name   string
		from   *types.Address
		hashes []types.Hash
		want   string
	}{
		{"nil from", nil, []types.Hash{*original}, "from is nil"},
		{"no hashes", from, nil, "no hashes"},
	} {
		receipt, err := WaitForReplacement(t.Context(), mocks.NewClient(t), tc.from, 9, tc.hashes, time.Millisecond, time.Second)
		require.ErrorContains(t, err, tc.want, tc.name)
		require.Nil(t, receipt, tc.name)
	}
}

func TestSpeedUpIgnoresChangesToTheOriginalAfterConfiguring(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
	require.NoError(t, err)
	other, err := types.NewPrivateKeyFromBig(big.NewInt(0xb0b))
	require.NoError(t, err)
	to := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	otherTo := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	storage := types.MustNewHashFromHex("0x0000000000000000000000000000000000000000000000000000000000000001")
	original := &core.DynamicFeeTx{ChainID: big.NewInt(1), Nonce: 7, GasTipCap: big.NewInt(100), GasFeeCap: big.NewInt(1_000), GasLimit: 50_000, To: to, Value: big.NewInt(1), Data: []byte{0x01}, AccessList: core.AccessList{{Address: to, StorageKeys: []types.Hash{*storage}}}}
	require.NoError(t, original.Sign(key))
	replaced := &core.DynamicFeeTx{ChainID: big.NewInt(1), Nonce: 9, GasTipCap: big.NewInt(100), GasFeeCap: big.NewInt(1_000), GasLimit: 50_000, To: otherTo, Value: big.NewInt(99), Data: []byte{0x02}}
	require.NoError(t, replaced.Sign(other))

	cfg := NewSpeedUpTxConfigurator(original).WithGasTipCap(big.NewInt(200)).WithGasFeeCap(big.NewInt(2_000))
	original.Value.SetInt64(99)
	original.ChainID.SetInt64(5)
	original.Data[0] = 0xff
	original.AccessList[0].StorageKeys[0] = *types.MustNewHashFromHex("0x00000000000000000000000000000000000000000000000000000000000000ff")
	*original = *replaced

	require.Equal(t, uint64(7), *cfg.Nonce())
	require.True(t, cfg.To().Equal(to))
	require.Equal(t, "1", cfg.Value().String())
	require.Equal(t, []byte{0x01}, cfg.Data())
	require.True(t, cfg.From().Equal(core.PubkeyToAddress(key.PublicKey())))

	packed, err := NewSpeedUpTxBuilder().Build(t.Context(), cfg, mocks.NewClient(t))
	require.NoError(t, err)
	speedUp := packed.(*core.DynamicFeeTx)
	require.Equal(t, uint64(7), speedUp.Nonce)
	require.Equal(t, "1", speedUp.ChainID.String())
	require.True(t, speedUp.To.Equal(to))
	require.Equal(t, "1", speedUp.Value.String())
	require.Equal(t, []byte{0x01}, speedUp.Data)
	require.True(t, speedUp.AccessList[0].StorageKeys[0].Equal(storage))
}

func TestSpeedUpSetCodeIgnoresChangesToTheOriginalAuthorizations(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
	require.NoError(t, err)
	other, err := types.NewPrivateKeyFromBig(big.NewInt(0xb0b))
	require.NoError(t, err)
	to := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	delegate := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	auth := core.Authorization{ChainID: big.NewInt(1), Address: delegate, Nonce: 8}
	require.NoError(t, auth.Sign(key))
	original := &core.SetCodeTx{ChainID: big.NewInt(1), Nonce: 7, GasTipCap: big.NewInt(100), GasFeeCap: big.NewInt(1_000), GasLimit: 80_000, To: to, Value: big.NewInt(0), AuthList: core.AuthorizationList{auth}}
	require.NoError(t, original.Sign(key))
	otherAuth := core.Authorization{ChainID: big.NewInt(1), Address: delegate, Nonce: 3}
	require.NoError(t, otherAuth.Sign(other))

	cfg := NewSpeedUpTxConfigurator(original).WithGasTipCap(big.NewInt(200)).WithGasFeeCap(big.NewInt(2_000))
	original.AuthList[0].Nonce = 3
	*original.AuthList[0].Signature = *otherAuth.Signature

	packed, err := NewSpeedUpTxBuilder().Build(t.Context(), cfg, mocks.NewClient(t))
	require.NoError(t, err)
	speedUp := packed.(*core.SetCodeTx)
	require.Equal(t, uint64(8), speedUp.AuthList[0].Nonce)
	authority, err := speedUp.AuthList[0].Authority()
	require.NoError(t, err)
	require.True(t, authority.Equal(core.PubkeyToAddress(key.PublicKey())))
}

func TestCancelIgnoresChangesToTheOriginalAfterConfiguring(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
	require.NoError(t, err)
	other, err := types.NewPrivateKeyFromBig(big.NewInt(0xb0b))
	require.NoError(t, err)
	sender := core.PubkeyToAddress(key.PublicKey())
	to := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	original := &core.DynamicFeeTx{ChainID: big.NewInt(1), Nonce: 7, GasTipCap: big.NewInt(100), GasFeeCap: big.NewInt(1_000), GasLimit: 50_000, To: to, Value: big.NewInt(1)}
	require.NoError(t, original.Sign(key))
	replaced := &core.DynamicFeeTx{ChainID: big.NewInt(1), Nonce: 9, GasTipCap: big.NewInt(100), GasFeeCap: big.NewInt(1_000), GasLimit: 50_000, To: to, Value: big.NewInt(99)}
	require.NoError(t, replaced.Sign(other))

	cfg := NewCancelTxConfigurator(original).WithGasTipCap(big.NewInt(200)).WithGasFeeCap(big.NewInt(2_000))
	*original = *replaced

	c := mocks.NewClient(t)
	c.EXPECT().Batch(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, elems rpc.Elements) error {
		require.Equal(t, 1, elems.Len())
		require.Equal(t, sender.String(), elems.GetParams(0).([]any)[0])
		*elems.GetResult(0).(*string) = "0x"
		return nil
	}).Once()
	packed, err := NewCancelTxBuilder().Build(t.Context(), cfg, c)
	require.NoError(t, err)
	cancel := packed.(*core.DynamicFeeTx)
	require.Equal(t, uint64(7), cancel.Nonce)
	require.True(t, cancel.To.Equal(sender))
	require.True(t, cfg.From().Equal(sender))
}

func TestReplacementRejectsTypedNilOriginals(t *testing.T) {
	for _, original := range []core.Transaction{nil, (*core.LegacyTx)(nil), (*core.DynamicFeeTx)(nil), (*core.SetCodeTx)(nil)} {
		speedUp, err := NewSpeedUpTxBuilder().Build(t.Context(), NewSpeedUpTxConfigurator(original), mocks.NewClient(t))
		require.EqualError(t, err, "tx: speed up: original transaction is nil", "%T", original)
		require.Nil(t, speedUp)

		cfg := NewCancelTxConfigurator(original)
		require.Nil(t, cfg.From(), "%T", original)
		cancel, err := NewCancelTxBuilder().Build(t.Context(), cfg, mocks.NewClient(t))
		require.EqualError(t, err, "tx: cancel: neither original nor nonce is set", "%T", original)
		require.Nil(t, cancel)
	}
}

func TestNonceCancelIgnoresChangesToFrom(t *testing.T) {
	from := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	cfg := NewNonceCancelTxConfigurator(from, 4)
	from.SetBytes(types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222").Bytes())
	require.True(t, cfg.From().Equal(types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")))
}

func TestMinBump(t *testing.T) {
	require.Zero(t, minBump(nil, 10).Sign())
	for _, c := range []struct {
		orig, bump, min int64
	}{
		{0, 10, 1},
		{1, 10, 2},
		{9, 10, 10},
		{10, 10, 11},
		{100, 10, 110},
		{1_000_000_000, 10, 1_100_000_000},
		{1_000_000_000, 12, 1_120_000_000},
		{19, 10, 20},
		{21, 10, 23},
	} {
		require.Equal(t, c.min, minBump(big.NewInt(c.orig), uint64(c.bump)).Int64(), "orig %d bump %d", c.orig, c.bump)
	}

	huge := new(big.Int).Lsh(big.NewInt(1), 200)
	e := new(big.Int).Mul(huge, big.NewInt(110))
	e.Quo(e, big.NewInt(100))
	require.Zero(t, minBump(huge, 10).Cmp(e))

	maxBump := ^uint64(0)
	e = new(big.Int).Mul(big.NewInt(1000), new(big.Int).Add(new(big.Int).SetUint64(maxBump), big.NewInt(100)))
	e.Quo(e, big.NewInt(100))
	require.Zero(t, minBump(big.NewInt(1000), maxBump).Cmp(e), "bump near uint64 max must not wrap")

	orig := big.NewInt(100)
	m := minBump(orig, 10)
	require.NotSame(t, orig, m)
	require.Equal(t, int64(100), orig.Int64())
}

func TestMinBumpMatchesBigMath(t *testing.T) {
	for orig := int64(0); orig <= 300; orig++ {
		for _, bump := range []uint64{10, 11, 12, 25, 50, 100, 1000} {
			e := new(big.Int).Mul(big.NewInt(orig), new(big.Int).SetUint64(100+bump))
			e.Quo(e, big.NewInt(100))
			if e.Cmp(big.NewInt(orig+1)) < 0 {
				e.SetInt64(orig + 1)
			}
			require.Zero(t, minBump(big.NewInt(orig), bump).Cmp(e), "orig %d bump %d", orig, bump)
		}
	}
}

func TestReplacementMarketOptionsReachFeeHistory(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	to := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	original := &core.DynamicFeeTx{ChainID: big.NewInt(10), Nonce: 9, GasTipCap: big.NewInt(1), GasFeeCap: big.NewInt(2), GasLimit: 21_000, To: to}
	require.NoError(t, original.Sign(key))

	c := mocks.NewClient(t)
	c.EXPECT().Batch(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, elems rpc.Elements) error {
		require.Equal(t, 2, elems.Len())
		for i := range elems.Len() {
			switch elems.GetMethod(i) {
			case rpc.MethodETHFeeHistory:
				require.Equal(t, []any{"0x5", rpc.BlockTagLatest, []float64{25}}, elems.GetParams(i))
				require.NoError(t, json.Unmarshal([]byte(`{"oldestBlock":"0x1","baseFeePerGas":["0x50","0x64"],"gasUsedRatio":[0.5],"reward":[["0x3"]]}`), elems.GetResult(i)))
			case rpc.MethodETHMaxPriorityFeePerGas:
				*elems.GetResult(i).(*string) = "0x7"
			default:
				t.Fatalf("unexpected %s", elems.GetMethod(i))
			}
		}
		return nil
	}).Once()
	sped, err := NewSpeedUpTxBuilder().Build(t.Context(), NewSpeedUpTxConfigurator(original).WithBaseFeeMultiplier(150).WithTipPercentile(25, 5), c)
	require.NoError(t, err)
	require.Equal(t, "7", sped.(*core.DynamicFeeTx).GasTipCap.String())
	require.Equal(t, "157", sped.(*core.DynamicFeeTx).GasFeeCap.String())

	c = mocks.NewClient(t)
	c.EXPECT().Batch(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, elems rpc.Elements) error {
		*elems.GetResult(0).(*string) = "0x"
		return nil
	}).Once()
	c.EXPECT().Batch(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, elems rpc.Elements) error {
		require.Equal(t, 2, elems.Len())
		for i := range elems.Len() {
			switch elems.GetMethod(i) {
			case rpc.MethodETHFeeHistory:
				require.Equal(t, []any{"0x5", rpc.BlockTagLatest, []float64{25}}, elems.GetParams(i))
				require.NoError(t, json.Unmarshal([]byte(`{"oldestBlock":"0x1","baseFeePerGas":["0x50","0x64"],"gasUsedRatio":[0.5],"reward":[["0x3"]]}`), elems.GetResult(i)))
			case rpc.MethodETHMaxPriorityFeePerGas:
				*elems.GetResult(i).(*string) = "0x7"
			default:
				t.Fatalf("unexpected %s", elems.GetMethod(i))
			}
		}
		return nil
	}).Once()
	cfg := NewCancelTxConfigurator(original).WithBaseFeeMultiplier(150).WithTipPercentile(25, 5)
	require.Zero(t, cfg.Value().Sign())
	cancelled, err := NewCancelTxBuilder().Build(t.Context(), cfg, c)
	require.NoError(t, err)
	require.Equal(t, "7", cancelled.(*core.DynamicFeeTx).GasTipCap.String())
	require.Equal(t, "157", cancelled.(*core.DynamicFeeTx).GasFeeCap.String())
}

func TestCancelBumpPercentRaisesTheFloor(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	to := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	original := &core.DynamicFeeTx{ChainID: big.NewInt(10), Nonce: 9, GasTipCap: big.NewInt(100), GasFeeCap: big.NewInt(1_000), GasLimit: 21_000, To: to}
	require.NoError(t, original.Sign(key))

	for _, tc := range []struct {
		bump uint64
		ok   bool
	}{
		{0, true},
		{40, true},
		{50, false},
	} {
		c := mocks.NewClient(t)
		c.EXPECT().Batch(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, elems rpc.Elements) error {
			*elems.GetResult(0).(*string) = "0x"
			return nil
		}).Once()
		cfg := NewCancelTxConfigurator(original).WithGasTipCap(big.NewInt(140)).WithGasFeeCap(big.NewInt(1_500)).WithBumpPercent(tc.bump)
		cancelled, err := NewCancelTxBuilder().Build(t.Context(), cfg, c)
		if tc.ok {
			require.NoError(t, err, "bump %d", tc.bump)
			require.Equal(t, "140", cancelled.(*core.DynamicFeeTx).GasTipCap.String())
			continue
		}
		require.ErrorIs(t, err, ErrBumpTooSmall, "bump %d", tc.bump)
		require.ErrorContains(t, err, "need at least 150")
	}
}

func TestWaitForReplacementRejectsAReceiptFromAnotherSender(t *testing.T) {
	from := types.MustNewAddressFromHex("0x833e1d0b8bc979d49d57b65dcf18364694b16d52")
	other := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	original := types.MustNewHashFromHex("0x1ebfb8e6f81a2919793072fc5edd7905f5e3eb9d8224623024b0ef8a1e9dc687")

	for _, sender := range []string{fmt.Sprintf(`"from":%q,`, other), ""} {
		c := mocks.NewClient(t)
		c.EXPECT().Batch(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, elems rpc.Elements) error {
			data := fmt.Sprintf(`{"transactionHash":%q,%s"blockHash":%q,"blockNumber":"0x10","status":"0x1","gasUsed":"0x5208","logs":[]}`, original, sender, core.Keccak256([]byte("block")))
			require.NoError(t, json.Unmarshal([]byte(data), elems.GetResult(0)))
			*elems.GetResult(1).(*string) = "0x9"
			return nil
		}).Once()

		receipt, err := WaitForReplacement(t.Context(), c, from, 9, []types.Hash{*original}, time.Millisecond, time.Second)
		require.ErrorIs(t, err, rpc.ErrInvalidResponse, sender)
		require.Nil(t, receipt, sender)
	}
}
