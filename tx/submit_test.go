package tx

import (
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
	raw := []byte{0x02, 0xf8, 0x6b, 0x01, 0x09}
	wantHash := core.Keccak256(raw)

	cases := []struct {
		name        string
		send        string
		lookup      string
		wantErr     string
		wantMethods []string
	}{
		{"sent", `"result":"` + wantHash.String() + `"`, "", "", []string{rpc.MethodETHSendRawTransaction}},
		{"send error but node knows the tx", `"error":{"code":-32000,"message":"nonce too low"}`, `"result":{"type":"0x2","chainId":"0x1","nonce":"0x11","gas":"0x5208","maxFeePerGas":"0x2","maxPriorityFeePerGas":"0x1","value":"0x0","input":"0x","r":"0x1","s":"0x1","yParity":"0x0","hash":"` + wantHash.String() + `"}`, "", []string{rpc.MethodETHSendRawTransaction, rpc.MethodETHGetTransactionByHash}},
		{"send error and tx unknown", `"error":{"code":-32000,"message":"nonce too low"}`, `"result":null`, "tx: broadcast: rpc error -32000: nonce too low", []string{rpc.MethodETHSendRawTransaction, rpc.MethodETHGetTransactionByHash}},
		{"send error and lookup error", `"error":{"code":-32000,"message":"insufficient funds"}`, `"error":{"code":-32601,"message":"method not found"}`, "tx: broadcast: rpc error -32000: insufficient funds", []string{rpc.MethodETHSendRawTransaction, rpc.MethodETHGetTransactionByHash}},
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
		})
	}
}

func TestBroadcastRejectsHashTheNodeDidNotComputeFromRaw(t *testing.T) {
	raw := []byte{0x02, 0xf8, 0x6b, 0x01, 0x09}
	wantHash := core.Keccak256(raw)
	otherHash := core.Keccak256([]byte("other tx"))

	cases := []struct {
		name    string
		send    string
		wantErr string
	}{
		{"different hash", `"result":"` + otherHash.String() + `"`, "tx: broadcast: node returned a different tx hash: got " + otherHash.String() + ", want " + wantHash.String()},
		{"uppercase same hash", `"result":"0x` + strings.ToUpper(wantHash.String()[2:]) + `"`, ""},
		{"no prefix same hash", `"result":"` + wantHash.String()[2:] + `"`, ""},
		{"short hash", `"result":"0x1234"`, `tx: broadcast: node returned a different tx hash: got "0x1234", want ` + wantHash.String()},
		{"empty string", `"result":""`, `tx: broadcast: node returned a different tx hash: got "", want ` + wantHash.String()},
		{"null result", `"result":null`, `tx: broadcast: node returned a different tx hash: got "", want ` + wantHash.String()},
		{"not hex", `"result":"0x` + strings.Repeat("zz", 32) + `"`, `tx: broadcast: node returned a different tx hash: got "0x` + strings.Repeat("zz", 32) + `", want ` + wantHash.String()},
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
	}
}

func TestBroadcastFallbackRequiresTheSameHash(t *testing.T) {
	raw := []byte{0x02, 0xf8, 0x6b, 0x01, 0x09}
	wantHash := core.Keccak256(raw)
	otherHash := core.Keccak256([]byte("other tx"))

	cases := []struct {
		name   string
		lookup string
		known  bool
	}{
		{"same hash", `"result":{"type":"0x2","chainId":"0x1","nonce":"0x11","gas":"0x5208","maxFeePerGas":"0x2","maxPriorityFeePerGas":"0x1","value":"0x0","input":"0x","r":"0x1","s":"0x1","yParity":"0x0","hash":"` + wantHash.String() + `"}`, true},
		{"same hash uppercase", `"result":{"type":"0x2","chainId":"0x1","nonce":"0x11","gas":"0x5208","maxFeePerGas":"0x2","maxPriorityFeePerGas":"0x1","value":"0x0","input":"0x","r":"0x1","s":"0x1","yParity":"0x0","hash":"0x` + strings.ToUpper(wantHash.String()[2:]) + `"}`, true},
		{"different hash", `"result":{"type":"0x2","chainId":"0x1","nonce":"0x11","gas":"0x5208","maxFeePerGas":"0x2","maxPriorityFeePerGas":"0x1","value":"0x0","input":"0x","r":"0x1","s":"0x1","yParity":"0x0","hash":"` + otherHash.String() + `"}`, false},
		{"no hash field", `"result":{"type":"0x2","chainId":"0x1","nonce":"0x11","gas":"0x5208","maxFeePerGas":"0x2","maxPriorityFeePerGas":"0x1","value":"0x0","input":"0x","r":"0x1","s":"0x1","yParity":"0x0"}`, false},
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
