package tx

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/rpc/mocks"
)

func TestParseReceiptStatus(t *testing.T) {
	cases := []struct {
		status  any
		want    bool
		wantErr string
	}{
		{"0x1", true, ""},
		{"0x0", false, ""},
		{"0x01", true, ""},
		{"0x00", false, ""},
		{"0x2", false, "tx: receipt: status 0x2 is neither 0x0 nor 0x1"},
		{"0xff", false, "tx: receipt: status 0xff is neither 0x0 nor 0x1"},
		{"0x100", false, "tx: receipt: status 0x100 is neither 0x0 nor 0x1"},
		{"0xffffffffffffffff", false, "tx: receipt: status 0xffffffffffffffff is neither 0x0 nor 0x1"},
		{"0x10000000000000001", false, "tx: receipt: status: "},
		{"", false, "tx: receipt: status: "},
		{"1", true, ""},
		{"0xg", false, "tx: receipt: status: "},
		{1, false, "tx: receipt: missing status"},
		{nil, false, "tx: receipt: missing status"},
	}
	for _, c := range cases {
		raw := map[string]any{
			"transactionHash": core.Keccak256([]byte("tx")).String(),
			"blockHash":       core.Keccak256([]byte("block")).String(),
			"blockNumber":     "0x10",
			"gasUsed":         "0x5208",
			"logs":            []any{},
		}
		if c.status != nil {
			raw["status"] = c.status
		}

		receipt, err := ParseReceipt(raw)
		if c.wantErr == "" {
			require.NoError(t, err, c.status)
			require.Equal(t, c.want, receipt.Status, c.status)
			continue
		}
		require.Nil(t, receipt, c.status)
		require.ErrorContains(t, err, c.wantErr, c.status)
	}
}

func TestParseReceiptEffectiveGasPrice(t *testing.T) {
	cases := []struct {
		price   any
		want    string
		wantErr string
	}{
		{"0x5b8d80", "6000000", ""},
		{"0x0", "0", ""},
		{"0xffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff", "115792089237316195423570985008687907853269984665640564039457584007913129639935", ""},
		{nil, "", ""},
		{"0xg", "", "tx: receipt: effectiveGasPrice: "},
		{"", "", "tx: receipt: effectiveGasPrice: "},
		{1, "", "tx: receipt: effectiveGasPrice: unexpected type int"},
	}
	for _, c := range cases {
		raw := map[string]any{
			"transactionHash": core.Keccak256([]byte("tx")).String(),
			"blockHash":       core.Keccak256([]byte("block")).String(),
			"blockNumber":     "0x10",
			"status":          "0x1",
			"gasUsed":         "0x5208",
			"logs":            []any{},
		}
		if c.price != nil {
			raw["effectiveGasPrice"] = c.price
		}

		receipt, err := ParseReceipt(raw)
		if c.wantErr != "" {
			require.Nil(t, receipt, c.price)
			require.ErrorContains(t, err, c.wantErr, c.price)
			continue
		}
		require.NoError(t, err, c.price)
		if c.want == "" {
			require.Nil(t, receipt.EffectiveGasPrice, c.price)
			continue
		}
		require.Equal(t, c.want, receipt.EffectiveGasPrice.String(), c.price)
	}
}

func TestWaitForReceiptRejectsReceiptForAnotherTx(t *testing.T) {
	want := core.Keccak256([]byte("requested"))
	other := core.Keccak256([]byte("other"))
	var params []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			ID     string   `json:"id"`
			Params []string `json:"params"`
		}
		require.NoError(t, json.NewDecoder(r.Body).Decode(&req))
		params = req.Params
		_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":"` + req.ID + `","result":{"transactionHash":"` + other.String() + `","blockHash":"` + core.Keccak256([]byte("block")).String() + `","blockNumber":"0x10","status":"0x1","gasUsed":"0x5208","logs":[]}}`))
	}))
	defer srv.Close()

	receipt, err := WaitForReceipt(t.Context(), rpc.NewClient(srv.URL), want, time.Millisecond, time.Second)
	require.Nil(t, receipt)
	require.ErrorIs(t, err, ErrReceiptHashMismatch)
	require.EqualError(t, err, "tx: receipt is for a different transaction: got "+other.String()+", want "+want.String())
	require.Equal(t, []string{want.String()}, params)
}

func TestWaitForReceiptPollsUntilTheMatchingReceipt(t *testing.T) {
	want := core.Keccak256([]byte("requested"))
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			ID string `json:"id"`
		}
		require.NoError(t, json.NewDecoder(r.Body).Decode(&req))
		if hits.Add(1) < 3 {
			_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":"` + req.ID + `","result":null}`))
			return
		}
		_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":"` + req.ID + `","result":{"transactionHash":"0x` + want.String()[2:] + `","blockHash":"` + core.Keccak256([]byte("block")).String() + `","blockNumber":"0x10","status":"0x0","gasUsed":"0x5208","logs":[]}}`))
	}))
	defer srv.Close()

	receipt, err := WaitForReceipt(t.Context(), rpc.NewClient(srv.URL), want, time.Millisecond, time.Second)
	require.NoError(t, err)
	require.True(t, receipt.TxHash.Equal(want))
	require.False(t, receipt.Status)
	require.Equal(t, uint64(0x10), receipt.BlockNumber)
	require.Equal(t, int32(3), hits.Load())
}

func TestWaitForReceiptRejectsInvalidStatus(t *testing.T) {
	want := core.Keccak256([]byte("requested"))
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			ID string `json:"id"`
		}
		require.NoError(t, json.NewDecoder(r.Body).Decode(&req))
		_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":"` + req.ID + `","result":{"transactionHash":"` + want.String() + `","blockHash":"` + core.Keccak256([]byte("block")).String() + `","blockNumber":"0x10","status":"0x2","gasUsed":"0x5208","logs":[]}}`))
	}))
	defer srv.Close()

	receipt, err := WaitForReceipt(t.Context(), rpc.NewClient(srv.URL), want, time.Millisecond, time.Second)
	require.Nil(t, receipt)
	require.EqualError(t, err, "tx: receipt: status 0x2 is neither 0x0 nor 0x1")
}

func TestWaitForReceiptRejectsNilHash(t *testing.T) {
	receipt, err := WaitForReceipt(t.Context(), mocks.NewClient(t), nil, time.Millisecond, time.Second)
	require.Nil(t, receipt)
	require.EqualError(t, err, "tx: wait for receipt: hash is nil")
}
