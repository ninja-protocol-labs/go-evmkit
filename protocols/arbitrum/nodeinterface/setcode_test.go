package nodeinterface

import (
	"bytes"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/rpc/mocks"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestSetCodeBuilderAddsAuthorizationPosterGas(t *testing.T) {
	from := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	to := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	keyA, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
	require.NoError(t, err)
	keyB, err := types.NewPrivateKeyFromBig(big.NewInt(0xb0b))
	require.NoError(t, err)
	authA := core.Authorization{ChainID: big.NewInt(46630), Address: to, Nonce: 1}
	require.NoError(t, authA.Sign(keyA))
	authB := core.Authorization{ChainID: big.NewInt(46630), Address: types.NewAddressFromBytes(nil), Nonce: 2}
	require.NoError(t, authB.Sign(keyB))
	authBytes, err := core.EncodeAuthorizationList([]core.Authorization{authA, authB})
	require.NoError(t, err)
	data := []byte{0xde, 0xad}
	override := rpc.NewStateOverride().WithBalance(from, big.NewInt(1))

	for _, tc := range []struct {
		name     string
		estimate string
		base     uint64
		withAuth uint64
		extra    uint64
		buffer   uint64
		want     uint64
	}{
		{"teardown scale, no buffer", "0x1f4e0", 63_440, 135_440, 0, 0, 128_224 + 82_286},
		{"teardown scale with 130% buffer", "0x1f4e0", 63_440, 135_440, 0, 130, (128_224 + 82_286) * 130 / 100},
		{"caller extra stacks on poster gas", "0x186a0", 1_000, 8_000, 5_000, 0, 100_000 + 8_000 + 5_000},
		{"no difference", "0x186a0", 9_000, 9_000, 0, 0, 100_000},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var l1Calls []map[string]json.RawMessage
			var l1Blocks, l1Overrides []string
			var estimateCalls int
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
						result = "0xb626"
					case rpc.MethodETHGetTransactionCount:
						result = "0x5"
					case rpc.MethodETHMaxPriorityFeePerGas:
						result = "0x0"
					case rpc.MethodETHFeeHistory:
						result = map[string]any{"oldestBlock": "0x1", "baseFeePerGas": []any{"0x989680", "0x989680"}, "gasUsedRatio": []any{0.5}, "reward": []any{[]any{"0x0"}}}
					case rpc.MethodETHEstimateGas:
						estimateCalls++
						result = tc.estimate
					case rpc.MethodETHCall:
						var call map[string]json.RawMessage
						require.NoError(t, json.Unmarshal(req.Params[0], &call))
						l1Calls = append(l1Calls, call)
						l1Blocks = append(l1Blocks, string(req.Params[1]))
						l1Overrides = append(l1Overrides, string(req.Params[2]))
						gas := tc.base
						if len(l1Calls) == 2 {
							gas = tc.withAuth
						}
						word, err := abi.Pack(gasEstimateL1ComponentFn.Outputs(), gas, big.NewInt(10_000_000), big.NewInt(251_409_610))
						require.NoError(t, err)
						result = encoding.Hex.EncodePrefixed(word)
					}
					resps = append(resps, map[string]any{"jsonrpc": "2.0", "id": req.ID, "result": result})
				}
				require.NoError(t, json.NewEncoder(w).Encode(resps))
			}))
			defer srv.Close()

			cfg := tx.NewSetCodeTxConfigurator(from, to, big.NewInt(3), data, []core.Authorization{authA, authB}).
				WithGasLimitBuffer(tc.buffer).
				WithStateOverride(override).
				WithExtraGas(tc.extra)
			var builder tx.Builder = NewSetCodeTxBuilder(DefaultNodeInterfaceAddress())
			packed, err := builder.Build(t.Context(), cfg, rpc.NewClient(srv.URL))
			require.NoError(t, err)
			require.Equal(t, tc.want, packed.Gas())
			require.Equal(t, 1, estimateCalls)

			require.Len(t, l1Calls, 2)
			require.Equal(t, []string{`"latest"`, `"latest"`}, l1Blocks)
			require.JSONEq(t, l1Overrides[0], l1Overrides[1])
			var inputs [][]byte
			for _, call := range l1Calls {
				require.Equal(t, `"0x00000000000000000000000000000000000000c8"`, strings.ToLower(string(call["to"])))
				require.JSONEq(t, `"`+from.String()+`"`, string(call["from"]))
				require.JSONEq(t, `"0x3"`, string(call["value"]))
				var dataHex string
				require.NoError(t, json.Unmarshal(call["data"], &dataHex))
				raw, err := encoding.Hex.Decode(dataHex)
				require.NoError(t, err)
				vals, err := gasEstimateL1ComponentFn.DecodeCall(raw)
				require.NoError(t, err)
				require.True(t, vals[0].(*types.Address).Equal(to))
				require.False(t, vals[1].(bool))
				inputs = append(inputs, vals[2].([]byte))
			}
			require.Equal(t, data, inputs[0])
			require.Equal(t, append(append([]byte{}, data...), authBytes...), inputs[1])

			signer, err := types.NewPrivateKeyFromBig(big.NewInt(0xc0ffee))
			require.NoError(t, err)
			require.NoError(t, packed.Sign(signer))
			raw, err := packed.EncodeRLP()
			require.NoError(t, err)
			require.True(t, bytes.Contains(raw, authBytes))
			setCode, ok := packed.(*core.SetCodeTx)
			require.True(t, ok)
			require.Equal(t, data, setCode.Data)
			require.Len(t, setCode.AuthList, 2)
		})
	}
}

func TestSetCodeBuilderExplicitLimitSkipsNodeInterface(t *testing.T) {
	from := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	to := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
	require.NoError(t, err)
	auth := core.Authorization{ChainID: big.NewInt(1), Address: to, Nonce: 0}
	require.NoError(t, auth.Sign(key))

	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
	}))
	defer srv.Close()

	cfg := tx.NewSetCodeTxConfigurator(from, to, nil, nil, []core.Authorization{auth}).
		WithChainID(big.NewInt(1)).
		WithNonce(1).
		WithGasFeeCap(big.NewInt(2)).
		WithGasTipCap(big.NewInt(1)).
		WithGasLimit(77_000).
		WithExtraGas(10_000)
	packed, err := NewSetCodeTxBuilder(DefaultNodeInterfaceAddress()).Build(t.Context(), cfg, rpc.NewClient(srv.URL))
	require.NoError(t, err)
	require.Equal(t, uint64(77_000), packed.Gas())
	require.Zero(t, hits.Load())
}

func TestSetCodeBuilderFailsWhenNodeInterfaceFails(t *testing.T) {
	from := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	to := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
	require.NoError(t, err)
	auth := core.Authorization{ChainID: big.NewInt(1), Address: to, Nonce: 0}
	require.NoError(t, auth.Sign(key))

	for _, tc := range []struct {
		name     string
		response string
		contains string
	}{
		{"not a nitro chain", `"error":{"code":3,"message":"execution reverted"}`, "nodeinterface: set code builder: nodeinterface: authorizationPosterGas: rpc: eth_call: "},
		{"short result", `"result":"0x01"`, "nodeinterface: set code builder: nodeinterface: authorizationPosterGas: "},
		{"not hex", `"result":"0xzz"`, "nodeinterface: set code builder: nodeinterface: authorizationPosterGas: "},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var sawEstimate atomic.Bool
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var reqs []struct {
					ID     string `json:"id"`
					Method string `json:"method"`
				}
				require.NoError(t, json.NewDecoder(r.Body).Decode(&reqs))
				resps := make([]json.RawMessage, 0, len(reqs))
				for _, req := range reqs {
					if req.Method == rpc.MethodETHEstimateGas {
						sawEstimate.Store(true)
					}
					resps = append(resps, json.RawMessage(`{"jsonrpc":"2.0","id":"`+req.ID+`",`+tc.response+`}`))
				}
				require.NoError(t, json.NewEncoder(w).Encode(resps))
			}))
			defer srv.Close()

			cfg := tx.NewSetCodeTxConfigurator(from, to, nil, nil, []core.Authorization{auth})
			packed, err := NewSetCodeTxBuilder(DefaultNodeInterfaceAddress()).Build(t.Context(), cfg, rpc.NewClient(srv.URL))
			require.ErrorContains(t, err, tc.contains)
			require.Nil(t, packed)
			require.False(t, sawEstimate.Load())
		})
	}
}

func TestSetCodeBuilderRejectsUnsignedAuthorizationBeforeRPC(t *testing.T) {
	from := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	to := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")

	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
	}))
	defer srv.Close()

	cfg := tx.NewSetCodeTxConfigurator(from, to, nil, nil, []core.Authorization{{ChainID: big.NewInt(1), Address: to}})
	packed, err := NewSetCodeTxBuilder(DefaultNodeInterfaceAddress()).Build(t.Context(), cfg, rpc.NewClient(srv.URL))
	require.ErrorIs(t, err, core.ErrUnsigned)
	require.Nil(t, packed)
	require.Zero(t, hits.Load())
}

func TestSetCodeBuilderWorksThroughBindTransact(t *testing.T) {
	relayerKey, err := types.NewPrivateKeyFromBig(big.NewInt(0xc0ffee))
	require.NoError(t, err)
	authorityKey, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
	require.NoError(t, err)
	to := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	auth := core.Authorization{ChainID: big.NewInt(46630), Address: types.NewAddressFromBytes(nil), Nonce: 1}
	require.NoError(t, auth.Sign(authorityKey))

	var raw []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body := new(bytes.Buffer)
		_, err := body.ReadFrom(r.Body)
		require.NoError(t, err)
		if bytes.HasPrefix(bytes.TrimSpace(body.Bytes()), []byte("{")) {
			var req struct {
				ID     json.RawMessage   `json:"id"`
				Method string            `json:"method"`
				Params []json.RawMessage `json:"params"`
			}
			require.NoError(t, json.Unmarshal(body.Bytes(), &req))
			require.Equal(t, rpc.MethodETHSendRawTransaction, req.Method)
			var rawHex string
			require.NoError(t, json.Unmarshal(req.Params[0], &rawHex))
			raw, err = encoding.Hex.Decode(rawHex)
			require.NoError(t, err)
			require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": req.ID, "result": core.Keccak256(raw).String()}))
			return
		}
		var reqs []struct {
			ID     string `json:"id"`
			Method string `json:"method"`
		}
		require.NoError(t, json.Unmarshal(body.Bytes(), &reqs))
		resps := make([]map[string]any, 0, len(reqs))
		calls := 0
		for _, req := range reqs {
			var result any
			switch req.Method {
			case rpc.MethodETHChainID:
				result = "0xb626"
			case rpc.MethodETHGetTransactionCount:
				result = "0x0"
			case rpc.MethodETHMaxPriorityFeePerGas:
				result = "0x0"
			case rpc.MethodETHFeeHistory:
				result = map[string]any{"oldestBlock": "0x1", "baseFeePerGas": []any{"0x989680", "0x989680"}, "gasUsedRatio": []any{0.5}, "reward": []any{[]any{"0x0"}}}
			case rpc.MethodETHEstimateGas:
				result = "0x1af2e"
			case rpc.MethodETHCall:
				calls++
				gas := uint64(63_440)
				if calls == 2 {
					gas = 99_440
				}
				word, err := abi.Pack(gasEstimateL1ComponentFn.Outputs(), gas, big.NewInt(10_000_000), big.NewInt(251_409_610))
				require.NoError(t, err)
				result = encoding.Hex.EncodePrefixed(word)
			}
			resps = append(resps, map[string]any{"jsonrpc": "2.0", "id": req.ID, "result": result})
		}
		require.NoError(t, json.NewEncoder(w).Encode(resps))
	}))
	defer srv.Close()

	tmpl := NewSetCodeTemplate(DefaultNodeInterfaceAddress(), tx.NewSetCodeTxConfigurator(nil, nil, nil, nil, []core.Authorization{auth}))
	signed, err := bind.Transact(t.Context(), rpc.NewClient(srv.URL), bind.NewTransactOptions(relayerKey, tmpl), to, nil)
	require.NoError(t, err)
	hash, err := signed.Hash()
	require.NoError(t, err)
	require.True(t, hash.Equal(core.Keccak256(raw)))
	require.Equal(t, uint64(110_382+41_143), signed.Gas())
	decoded, err := core.DecodeTransaction(raw)
	require.NoError(t, err)
	setCode, ok := decoded.(*core.SetCodeTx)
	require.True(t, ok)
	require.Equal(t, uint64(151_525), setCode.GasLimit)
	require.Len(t, setCode.AuthList, 1)

	buffered := NewSetCodeTemplate(DefaultNodeInterfaceAddress(), tx.NewSetCodeTxConfigurator(nil, nil, nil, nil, []core.Authorization{auth}).WithGasLimitBuffer(100))
	signed, err = bind.Transact(t.Context(), rpc.NewClient(srv.URL), bind.NewTransactOptions(relayerKey, buffered), to, nil)
	require.NoError(t, err)
	hash, err = signed.Hash()
	require.NoError(t, err)
	require.True(t, hash.Equal(core.Keccak256(raw)))
	require.Equal(t, uint64(151_525), signed.Gas())
}

func TestSetCodeTemplateSeesLaterConfiguratorChanges(t *testing.T) {
	authorityKey, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
	require.NoError(t, err)
	from := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	to := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	auth := core.Authorization{ChainID: big.NewInt(46630), Address: types.NewAddressFromBytes(nil), Nonce: 1}
	require.NoError(t, auth.Sign(authorityKey))

	cfg := tx.NewSetCodeTxConfigurator(nil, nil, nil, nil, []core.Authorization{auth})
	tmpl := NewSetCodeTemplate(DefaultNodeInterfaceAddress(), cfg)
	cfg.WithChainID(big.NewInt(46630)).WithNonce(3).WithGasLimit(90_000).WithGasTipCap(big.NewInt(1)).WithGasFeeCap(big.NewInt(2))

	call, err := tmpl.Configure(from, to, big.NewInt(0), nil)
	require.NoError(t, err)
	require.IsType(t, &SetCodeTxBuilder{}, tmpl.Builder())
	built, err := tmpl.Builder().Build(t.Context(), call, mocks.NewClient(t))
	require.NoError(t, err)
	require.Equal(t, uint64(90_000), built.Gas())
	require.Equal(t, uint64(3), built.AddressNonce())
}

func TestSetCodeTemplateRejectsNil(t *testing.T) {
	from := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")

	call, err := (*SetCodeTemplate)(nil).Configure(from, nil, nil, nil)
	require.EqualError(t, err, "nodeinterface: set code template is nil")
	require.Nil(t, call)

	call, err = NewSetCodeTemplate(DefaultNodeInterfaceAddress(), nil).Configure(from, nil, nil, nil)
	require.EqualError(t, err, "set code tx configurator: template is nil")
	require.Nil(t, call)
}

func TestSetCodeTxConfigChainsAndAddsPosterGas(t *testing.T) {
	from := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	to := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	custom := types.MustNewAddressFromHex("0x00000000000000000000000000000000000000Ca")
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
	require.NoError(t, err)
	auth := core.Authorization{ChainID: big.NewInt(1), Address: to, Nonce: 0}
	require.NoError(t, auth.Sign(key))

	var l1Targets []string
	var methods []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var reqs []struct {
			ID     string            `json:"id"`
			Method string            `json:"method"`
			Params []json.RawMessage `json:"params"`
		}
		require.NoError(t, json.NewDecoder(r.Body).Decode(&reqs))
		resps := make([]map[string]any, 0, len(reqs))
		for _, req := range reqs {
			methods = append(methods, req.Method)
			var result any
			switch req.Method {
			case rpc.MethodETHEstimateGas:
				result = "0x186a0"
			case rpc.MethodETHCall:
				var call map[string]json.RawMessage
				require.NoError(t, json.Unmarshal(req.Params[0], &call))
				l1Targets = append(l1Targets, strings.ToLower(string(call["to"])))
				gas := uint64(1_000)
				if len(l1Targets) == 2 {
					gas = 8_000
				}
				word, err := abi.Pack(gasEstimateL1ComponentFn.Outputs(), gas, big.NewInt(1), big.NewInt(1))
				require.NoError(t, err)
				result = encoding.Hex.EncodePrefixed(word)
			}
			resps = append(resps, map[string]any{"jsonrpc": "2.0", "id": req.ID, "result": result})
		}
		require.NoError(t, json.NewEncoder(w).Encode(resps))
	}))
	defer srv.Close()

	cfg := tx.NewSetCodeTxConfigurator(from, to, nil, nil, []core.Authorization{auth}).
		WithChainID(big.NewInt(1)).
		WithNonce(3).
		WithNonceBlockTag(rpc.BlockTagLatest).
		WithGasTipCap(big.NewInt(1)).
		WithGasFeeCap(big.NewInt(2)).
		WithBaseFeeMultiplier(150).
		WithTipPercentile(50, 10).
		WithAccessList(nil).
		WithGasLimitBuffer(130).
		WithExtraGas(2_000)
	packed, err := NewSetCodeTxBuilder(custom).Build(t.Context(), cfg, rpc.NewClient(srv.URL))
	require.NoError(t, err)
	require.Equal(t, uint64((100_000+8_000+2_000)*130/100), packed.Gas())
	require.Equal(t, uint64(3), packed.AddressNonce())
	require.Equal(t, []string{`"0x00000000000000000000000000000000000000ca"`, `"0x00000000000000000000000000000000000000ca"`}, l1Targets)
	require.ElementsMatch(t, []string{rpc.MethodETHCall, rpc.MethodETHCall, rpc.MethodETHEstimateGas}, methods)

	methods = nil
	limitedCfg := tx.NewSetCodeTxConfigurator(from, to, nil, nil, []core.Authorization{auth}).
		WithChainID(big.NewInt(1)).
		WithNonce(3).
		WithGasTipCap(big.NewInt(1)).
		WithGasFeeCap(big.NewInt(2)).
		WithGasLimit(60_000).
		WithExtraGas(9_999)
	limited, err := NewSetCodeTxBuilder(custom).Build(t.Context(), limitedCfg, rpc.NewClient(srv.URL))
	require.NoError(t, err)
	require.Equal(t, uint64(60_000), limited.Gas())
	require.Empty(t, methods)
}
