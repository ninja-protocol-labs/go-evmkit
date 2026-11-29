package tx

import (
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

func TestMaxTxGasIsEIP7825Cap(t *testing.T) {
	require.Equal(t, uint64(16_777_216), MaxTxGas)
}

func TestBufferGasLimit(t *testing.T) {
	for _, tc := range []struct {
		name     string
		estimate uint64
		percent  uint64
		want     uint64
	}{
		{"no buffer", 21_000, 0, 21_000},
		{"100 percent", 21_000, 100, 21_000},
		{"buffered under the cap", 100_000, 130, 130_000},
		{"buffered exactly to the cap", 8_388_608, 200, MaxTxGas},
		{"buffered past the cap is capped", 16_000_000, 130, MaxTxGas},
		{"estimate at the cap stays", MaxTxGas, 130, MaxTxGas},
		{"estimate above the cap is left to the node", 20_000_000, 130, 26_000_000},
		{"estimate above the cap without buffer", 20_000_000, 0, 20_000_000},
		{"shrinking buffer", 20_000_000, 50, 10_000_000},
	} {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, bufferGasLimit(tc.estimate, tc.percent))
		})
	}
}

func TestPackCapsBufferedGasLimit(t *testing.T) {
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
				result = map[string]any{"baseFeePerGas": []any{"0x7", "0x7"}, "reward": []any{[]any{"0x1"}}}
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
			limit    uint64
			want     uint64
		}{
			{"16M x 1.3 is capped", "0xf42400", 0, MaxTxGas},
			{"20M x 1.3 is left to the node", "0x1312d00", 0, 26_000_000},
			{"explicit limit above the cap is kept", "0x5208", 30_000_000, 30_000_000},
		} {
			var b Builder
			switch kind {
			case 0:
				b = NewLegacyBuilder()
			case 1:
				b = NewDynamicFeeBuilder()
			case 2:
				b = NewSetCodeBuilder([]core.Authorization{authorization})
			}
			b.LimitBuffer(130)
			if tc.limit != 0 {
				b.Limit(tc.limit)
			}

			estimate = tc.estimate
			packed, err := b.Build(from, to, big.NewInt(0), []byte{0x01}).Pack(t.Context(), cli)
			require.NoError(t, err, "kind %d %s", kind, tc.name)
			require.Equal(t, tc.want, packed.Gas(), "kind %d %s", kind, tc.name)
		}
	}
}
