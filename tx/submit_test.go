package tx

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

func TestBroadcastConfirmsByHashAfterSendError(t *testing.T) {
	pendingJSON := `{"accessList":[],"blockNumber":null,"blockHash":null,"chainId":"0xaa37dc","gas":"0x5208","input":"0x","maxFeePerGas":"0xf4434","maxPriorityFeePerGas":"0xf4240","nonce":"0x0","r":"0xe91ef180de596ed9fcc2a8a85c93f8cc5ad2f4c3d202d5516c10c5f3bc89af8b","s":"0x49d12b570594b02dc72c494480fa23f1c0e205afafde1adfbfbb276aa56cb1fd","to":"0xdc18dc84d6414bfb712a631798c5cf014dab9afd","type":"0x2","v":"0x1","value":"0x3e8","yParity":"0x1"}`
	var sent core.TransactionInfo
	require.NoError(t, json.Unmarshal([]byte(pendingJSON), &sent))
	raw, err := sent.Tx.EncodeRLP()
	require.NoError(t, err)
	wantHash := core.Keccak256(raw)
	require.Equal(t, "0x1ebfb8e6f81a2919793072fc5edd7905f5e3eb9d8224623024b0ef8a1e9dc687", wantHash.String())

	cases := []struct {
		name        string
		send        string
		lookup      string
		wantErr     string
		wantLookup  string
		wantMethods []string
	}{
		{"sent", `"result":"` + wantHash.String() + `"`, "", "", "", []string{rpc.MethodETHSendRawTransaction}},
		{"send error but node knows the tx", `"error":{"code":-32000,"message":"nonce too low"}`, `"result":` + pendingJSON, "", "", []string{rpc.MethodETHSendRawTransaction, rpc.MethodETHGetTransactionByHash}},
		{"send error and tx unknown", `"error":{"code":-32000,"message":"nonce too low"}`, `"result":null`, "tx: broadcast: rpc error -32000: nonce too low", "tx: transaction not found: " + wantHash.String(), []string{rpc.MethodETHSendRawTransaction, rpc.MethodETHGetTransactionByHash}},
		{"send error and lookup error", `"error":{"code":-32000,"message":"insufficient funds"}`, `"error":{"code":-32601,"message":"method not found"}`, "tx: broadcast: rpc error -32000: insufficient funds", "tx: get transaction: rpc error -32601: method not found", []string{rpc.MethodETHSendRawTransaction, rpc.MethodETHGetTransactionByHash}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var methods []string
			var lookupParams []string
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var req struct {
					ID     string   `json:"id"`
					Method string   `json:"method"`
					Params []string `json:"params"`
				}
				require.NoError(t, json.NewDecoder(r.Body).Decode(&req))
				methods = append(methods, req.Method)
				body := tc.send
				if req.Method == rpc.MethodETHGetTransactionByHash {
					lookupParams = req.Params
					body = tc.lookup
				}
				_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":"` + req.ID + `",` + body + `}`))
			}))
			defer srv.Close()

			hash, err := Broadcast(t.Context(), rpc.NewClient(srv.URL), raw)
			require.Equal(t, tc.wantMethods, methods)
			if len(tc.wantMethods) == 2 {
				require.Equal(t, []string{wantHash.String()}, lookupParams)
			}
			if tc.wantErr == "" {
				require.NoError(t, err)
				require.True(t, hash.Equal(wantHash))
				return
			}
			require.Nil(t, hash)
			require.EqualError(t, err, tc.wantErr)
			rpcErr, ok := errors.AsType[*rpc.ResponseError](err)
			require.True(t, ok)
			require.Equal(t, -32000, rpcErr.Code)
			be, ok := errors.AsType[*BroadcastError](err)
			require.True(t, ok)
			require.True(t, be.Hash.Equal(wantHash))
			require.EqualError(t, be.LookupErr, tc.wantLookup)
			require.NotErrorIs(t, err, ErrTransactionNotFound)
		})
	}
}

func TestBroadcastKeepsHashWhenContextIsCancelled(t *testing.T) {
	raw := []byte{0x02, 0xf8, 0x6b, 0x01, 0x09}
	wantHash := core.Keccak256(raw)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatalf("request sent after cancel")
	}))
	defer srv.Close()

	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	hash, err := Broadcast(ctx, rpc.NewClient(srv.URL), raw)
	require.Nil(t, hash)
	require.ErrorIs(t, err, context.Canceled)
	be, ok := errors.AsType[*BroadcastError](err)
	require.True(t, ok)
	require.True(t, be.Hash.Equal(wantHash))
	require.ErrorIs(t, be.SendErr, context.Canceled)
	require.ErrorIs(t, be.LookupErr, context.Canceled)
}

func TestBroadcastRejectsHashTheNodeDidNotComputeFromRaw(t *testing.T) {
	raw := []byte{0x02, 0xf8, 0x6b, 0x01, 0x09}
	wantHash := core.Keccak256(raw)
	otherHash := core.Keccak256([]byte("other tx"))

	cases := []struct {
		name     string
		send     string
		reported string
		wantErr  string
	}{
		{"different hash", `"result":"` + otherHash.String() + `"`, otherHash.String(), `tx: broadcast: node returned a different tx hash: got "` + otherHash.String() + `", want ` + wantHash.String()},
		{"uppercase same hash", `"result":"0x` + strings.ToUpper(wantHash.String()[2:]) + `"`, "", ""},
		{"no prefix same hash", `"result":"` + wantHash.String()[2:] + `"`, "", ""},
		{"short hash", `"result":"0x1234"`, "0x1234", `tx: broadcast: node returned a different tx hash: got "0x1234", want ` + wantHash.String()},
		{"empty string", `"result":""`, "", `tx: broadcast: node returned a different tx hash: got "", want ` + wantHash.String()},
		{"null result", `"result":null`, "", `tx: broadcast: node returned a different tx hash: got "", want ` + wantHash.String()},
		{"not hex", `"result":"0x` + strings.Repeat("zz", 32) + `"`, "0x" + strings.Repeat("zz", 32), `tx: broadcast: node returned a different tx hash: got "0x` + strings.Repeat("zz", 32) + `", want ` + wantHash.String()},
	}
	for _, tc := range cases {
		var methods []string
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var req struct {
				ID     string `json:"id"`
				Method string `json:"method"`
			}
			require.NoError(t, json.NewDecoder(r.Body).Decode(&req))
			methods = append(methods, req.Method)
			_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":"` + req.ID + `",` + tc.send + `}`))
		}))

		hash, err := Broadcast(t.Context(), rpc.NewClient(srv.URL), raw)
		srv.Close()

		require.Equal(t, []string{rpc.MethodETHSendRawTransaction}, methods, tc.name)
		if tc.wantErr == "" {
			require.NoError(t, err, tc.name)
			require.True(t, hash.Equal(wantHash), tc.name)
			continue
		}
		require.Nil(t, hash, tc.name)
		require.ErrorIs(t, err, ErrBroadcastHashMismatch, tc.name)
		require.EqualError(t, err, tc.wantErr, tc.name)
		var me *HashMismatchError
		require.ErrorAs(t, err, &me, tc.name)
		require.True(t, me.Expected.Equal(wantHash), tc.name)
		require.Equal(t, tc.reported, me.Reported, tc.name)
	}
}

func TestBroadcastFallbackRequiresTheSentTransaction(t *testing.T) {
	pendingJSON := `{"accessList":[],"blockNumber":null,"blockHash":null,"chainId":"0xaa37dc","gas":"0x5208","input":"0x","maxFeePerGas":"0xf4434","maxPriorityFeePerGas":"0xf4240","nonce":"0x0","r":"0xe91ef180de596ed9fcc2a8a85c93f8cc5ad2f4c3d202d5516c10c5f3bc89af8b","s":"0x49d12b570594b02dc72c494480fa23f1c0e205afafde1adfbfbb276aa56cb1fd","to":"0xdc18dc84d6414bfb712a631798c5cf014dab9afd","type":"0x2","v":"0x1","value":"0x3e8","yParity":"0x1"}`
	var sent core.TransactionInfo
	require.NoError(t, json.Unmarshal([]byte(pendingJSON), &sent))
	raw, err := sent.Tx.EncodeRLP()
	require.NoError(t, err)
	wantHash := core.Keccak256(raw)
	otherHash := core.Keccak256([]byte("other tx"))
	sender, err := sent.Tx.Sender()
	require.NoError(t, err)
	withFields := strings.TrimSuffix(pendingJSON, "}")

	cases := []struct {
		name   string
		lookup string
		known  bool
	}{
		{"same tx without hash or from", `"result":` + pendingJSON, true},
		{"same tx with its hash", `"result":` + withFields + `,"hash":"` + wantHash.String() + `"}`, true},
		{"same tx with uppercase hash", `"result":` + withFields + `,"hash":"0x` + strings.ToUpper(wantHash.String()[2:]) + `"}`, true},
		{"same tx with its sender", `"result":` + withFields + `,"from":"` + sender.String() + `"}`, true},
		{"same tx with another hash field", `"result":` + withFields + `,"hash":"` + otherHash.String() + `"}`, false},
		{"same tx with another from", `"result":` + withFields + `,"from":"0x00000000000000000000000000000000000000aa"}`, false},
		{"other value under the same hash", `"result":` + strings.Replace(withFields, `"value":"0x3e8"`, `"value":"0x3e9"`, 1) + `,"hash":"` + wantHash.String() + `"}`, false},
		{"unsupported type under the same hash", `"result":` + strings.Replace(withFields, `"type":"0x2"`, `"type":"0x3"`, 1) + `,"hash":"` + wantHash.String() + `"}`, false},
		{"hash not a string", `"result":{"hash":17}`, false},
		{"hash not hex", `"result":{"hash":"0xnothex"}`, false},
		{"empty object", `"result":{}`, false},
	}
	for _, tc := range cases {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var req struct {
				ID     string `json:"id"`
				Method string `json:"method"`
			}
			require.NoError(t, json.NewDecoder(r.Body).Decode(&req))
			body := `"error":{"code":-32000,"message":"already known"}`
			if req.Method == rpc.MethodETHGetTransactionByHash {
				body = tc.lookup
			}
			_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":"` + req.ID + `",` + body + `}`))
		}))

		hash, err := Broadcast(t.Context(), rpc.NewClient(srv.URL), raw)
		srv.Close()

		if tc.known {
			require.NoError(t, err, tc.name)
			require.True(t, hash.Equal(wantHash), tc.name)
			continue
		}
		require.Nil(t, hash, tc.name)
		require.EqualError(t, err, "tx: broadcast: rpc error -32000: already known", tc.name)
		require.NotErrorIs(t, err, ErrBroadcastHashMismatch, tc.name)
	}
}
