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
	require.EqualError(t, err, "tx: receipt is for a different transaction: receipt hash "+other.String()+", not "+want.String())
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
	require.ErrorContains(t, err, "tx: wait for receipt: ")
	require.ErrorContains(t, err, "core: receipt: status 0x2 is neither 0x0 nor 0x1")
}

func TestWaitForReceiptRejectsNilHash(t *testing.T) {
	receipt, err := WaitForReceipt(t.Context(), mocks.NewClient(t), nil, time.Millisecond, time.Second)
	require.Nil(t, receipt)
	require.EqualError(t, err, "tx: wait for receipt: hash is nil")
}
