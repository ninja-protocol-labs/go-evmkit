package rpc

import (
	"bytes"
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
)

func TestClientSurfacesResponseErrorFromNon2xxBody(t *testing.T) {
	cases := []struct {
		status    int
		body      string
		retries   int
		wantCode  int
		wantHits  int32
		wantError string
	}{
		{
			status:    http.StatusBadRequest,
			body:      `{"jsonrpc":"2.0","id":"x","error":{"code":-32600,"message":"Unsupported method: evmkit_doesNotExist"}}`,
			retries:   3,
			wantCode:  -32600,
			wantHits:  1,
			wantError: "rpc: http status 400: rpc error -32600: Unsupported method: evmkit_doesNotExist",
		},
		{
			status:    http.StatusForbidden,
			body:      `{"jsonrpc":"2.0","id":"x","error":{"code":-32601,"message":"rpc method is not whitelisted"}}`,
			retries:   3,
			wantCode:  -32601,
			wantHits:  1,
			wantError: "rpc: http status 403: rpc error -32601: rpc method is not whitelisted",
		},
		{
			status:    http.StatusTooManyRequests,
			body:      `{"jsonrpc":"2.0","id":"x","error":{"code":429,"message":"rate limited","data":"slow down"}}`,
			retries:   2,
			wantCode:  429,
			wantHits:  3,
			wantError: `rpc: http status 429: rpc error 429: rate limited: "slow down"`,
		},
		{
			status:    http.StatusServiceUnavailable,
			body:      `{"jsonrpc":"2.0","id":"x","error":{"code":-32000,"message":"backend down"}}`,
			retries:   1,
			wantCode:  -32000,
			wantHits:  2,
			wantError: "rpc: http status 503: rpc error -32000: backend down",
		},
	}
	for i, c := range cases {
		var hits atomic.Int32
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			hits.Add(1)
			w.WriteHeader(c.status)
			_, _ = w.Write([]byte(c.body))
		}))
		cli := NewClient(srv.URL, WithRetry(c.retries, func(int) time.Duration { return 0 }))

		var result string
		callErr := cli.Call(t.Context(), ETHChainID("x", &result))
		re, ok := errors.AsType[*ResponseError](callErr)
		require.True(t, ok, "%d: %v", i, callErr)
		require.Equal(t, c.wantCode, re.Code, i)
		require.EqualError(t, callErr, c.wantError, i)
		require.Equal(t, c.wantHits, hits.Load(), i)

		hits.Store(0)
		batchErr := cli.Batch(t.Context(), Elements{ETHChainID("x", &result), ETHBlockNumber("y", &result)})
		re, ok = errors.AsType[*ResponseError](batchErr)
		require.True(t, ok, "%d: %v", i, batchErr)
		require.Equal(t, c.wantCode, re.Code, i)
		require.Equal(t, c.wantHits, hits.Load(), i)
		srv.Close()
	}
}

func TestClientKeepsRawBodyWhenNon2xxIsNotResponseError(t *testing.T) {
	bodies := []string{
		`upstream connect error`,
		`{"jsonrpc":"2.0","id":"x","result":"0x1"}`,
		`[{"jsonrpc":"2.0","id":"x","error":{"code":-32600,"message":"bad"}}]`,
		`{"error":"not an object"}`,
		``,
	}
	for i, body := range bodies {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(body))
		}))
		cli := NewClient(srv.URL)

		var result string
		err := cli.Call(t.Context(), ETHChainID("x", &result))
		require.EqualError(t, err, "rpc: http status 400: "+body, i)
		_, ok := errors.AsType[*ResponseError](err)
		require.False(t, ok, i)
		srv.Close()
	}
}

func TestClientRetriesWithoutWaitingWhenBackoffIsNilOrNonPositive(t *testing.T) {
	cases := []struct {
		backoff   func(int) time.Duration
		retries   int
		failures  int32
		wantHits  int32
		wantError string
	}{
		{nil, 2, 2, 3, ""},
		{nil, 1, 2, 2, "rpc: http status 503: upstream down"},
		{nil, 0, 1, 1, "rpc: http status 503: upstream down"},
		{func(int) time.Duration { return 0 }, 3, 3, 4, ""},
		{func(int) time.Duration { return -time.Second }, 2, 2, 3, ""},
	}
	for i, c := range cases {
		var hits atomic.Int32
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if hits.Add(1) <= c.failures {
				w.WriteHeader(http.StatusServiceUnavailable)
				_, _ = w.Write([]byte("upstream down"))
				return
			}
			_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":"x","result":"0x1"}`))
		}))
		cli := NewClient(srv.URL, WithRetry(c.retries, c.backoff))

		var result string
		var err error
		require.NotPanics(t, func() { err = cli.Call(t.Context(), ETHChainID("x", &result)) }, i)
		require.Equal(t, c.wantHits, hits.Load(), i)
		if c.wantError == "" {
			require.NoError(t, err, i)
			require.Equal(t, "0x1", result, i)
		} else {
			require.EqualError(t, err, c.wantError, i)
		}
		srv.Close()
	}
}

func TestClientStopsImmediateRetriesOnceContextIsDone(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		cancel()
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer srv.Close()

	cli := NewClient(srv.URL, WithRetry(1_000, nil))

	var result string
	err := cli.Call(ctx, ETHChainID("x", &result))
	require.ErrorIs(t, err, context.Canceled)
	require.Equal(t, int32(1), hits.Load())
}

func TestClientStopsRetryingWhenContextEndsDuringBackoff(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer srv.Close()

	cli := NewClient(srv.URL, WithRetry(5, func(int) time.Duration {
		cancel()
		return time.Hour
	}))

	start := time.Now()
	var result string
	err := cli.Call(ctx, ETHChainID("x", &result))
	require.ErrorIs(t, err, context.Canceled)
	require.Equal(t, int32(1), hits.Load())
	require.Less(t, time.Since(start), 5*time.Second)
}

func TestClientRetriesTooManyRequestsThenSucceeds(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if hits.Add(1) == 1 {
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":"x","result":"0x1"}`))
	}))
	defer srv.Close()

	cli := NewClient(srv.URL, WithRetry(3, ExponentialBackoff(time.Millisecond, 2*time.Millisecond)))

	var result string
	require.NoError(t, cli.Call(t.Context(), ETHChainID("x", &result)))
	require.Equal(t, "0x1", result)
	require.Equal(t, int32(2), hits.Load())
}

func TestClientStopsAtRetryLimitWithBackoff(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.WriteHeader(http.StatusBadGateway)
	}))
	defer srv.Close()

	cli := NewClient(srv.URL, WithRetry(3, ExponentialBackoff(time.Millisecond, 2*time.Millisecond)))

	var result string
	err := cli.Call(t.Context(), ETHChainID("x", &result))
	require.EqualError(t, err, "rpc: http status 502: ")
	require.Equal(t, int32(4), hits.Load())
}

func TestClientDoesNotRetryClientErrors(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer srv.Close()

	cli := NewClient(srv.URL, WithRetry(3, nil))

	var result string
	require.Error(t, cli.Call(t.Context(), ETHChainID("x", &result)))
	require.Equal(t, int32(1), hits.Load())
}

func TestCallValidatesResponseShape(t *testing.T) {
	cases := []struct {
		name       string
		body       string
		wantResult string
		wantRPC    int
		wantError  string
	}{
		{"result", `{"jsonrpc":"2.0","id":"x","result":"0x1"}`, "0x1", 0, ""},
		{"result null", `{"jsonrpc":"2.0","id":"x","result":null}`, "", 0, ""},
		{"error", `{"jsonrpc":"2.0","id":"x","error":{"code":-32000,"message":"boom"}}`, "unchanged", -32000, "rpc error -32000: boom"},
		{"error with null id", `{"jsonrpc":"2.0","id":null,"error":{"code":-32700,"message":"parse error"}}`, "unchanged", -32700, "rpc error -32700: parse error"},
		{"error with null result", `{"jsonrpc":"2.0","id":"x","result":null,"error":{"code":-32000,"message":"boom"}}`, "unchanged", -32000, "rpc error -32000: boom"},
		{"error and result", `{"jsonrpc":"2.0","id":"x","result":"0x1","error":{"code":-32000,"message":"boom"}}`, "unchanged", 0, `rpc: invalid response: eth_chainId: both result and error`},
		{"neither", `{"jsonrpc":"2.0","id":"x"}`, "unchanged", 0, `rpc: invalid response: eth_chainId: neither result nor error`},
		{"null error only", `{"jsonrpc":"2.0","id":"x","error":null}`, "unchanged", 0, `rpc: invalid response: eth_chainId: neither result nor error`},
		{"other id", `{"jsonrpc":"2.0","id":"y","result":"0x1"}`, "unchanged", 0, `rpc: invalid response: eth_chainId: id "y", not "x"`},
		{"other id on error", `{"jsonrpc":"2.0","id":"y","error":{"code":-32000,"message":"boom"}}`, "unchanged", 0, `rpc: invalid response: eth_chainId: id "y", not "x"`},
		{"null id on result", `{"jsonrpc":"2.0","id":null,"result":"0x1"}`, "unchanged", 0, `rpc: invalid response: eth_chainId: id null, not "x"`},
		{"missing id", `{"jsonrpc":"2.0","result":"0x1"}`, "unchanged", 0, `rpc: invalid response: eth_chainId: id missing, not "x"`},
		{"numeric id", `{"jsonrpc":"2.0","id":1,"result":"0x1"}`, "unchanged", 0, `rpc: invalid response: eth_chainId: id 1, not "x"`},
		{"numeric id on error", `{"jsonrpc":"2.0","id":1,"error":{"code":-32000,"message":"boom"}}`, "unchanged", 0, `rpc: invalid response: eth_chainId: id 1, not "x"`},
		{"missing id on error", `{"jsonrpc":"2.0","error":{"code":-32700,"message":"parse error"}}`, "unchanged", -32700, "rpc error -32700: parse error"},
		{"missing jsonrpc", `{"id":"x","result":"0x1"}`, "unchanged", 0, `rpc: invalid response: eth_chainId: jsonrpc ""`},
		{"jsonrpc 1.0", `{"jsonrpc":"1.0","id":"x","result":"0x1"}`, "unchanged", 0, `rpc: invalid response: eth_chainId: jsonrpc "1.0"`},
	}
	for _, c := range cases {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(c.body))
		}))
		cli := NewClient(srv.URL)

		result := "unchanged"
		err := cli.Call(t.Context(), ETHChainID("x", &result))
		srv.Close()

		require.Equal(t, c.wantResult, result, c.name)
		if c.wantError == "" {
			require.NoError(t, err, c.name)
			continue
		}
		require.EqualError(t, err, c.wantError, c.name)
		re, isRPC := errors.AsType[*ResponseError](err)
		require.Equal(t, c.wantRPC != 0, isRPC, c.name)
		if isRPC {
			require.Equal(t, c.wantRPC, re.Code, c.name)
		}
		require.Equal(t, c.wantRPC == 0, errors.Is(err, ErrInvalidResponse), c.name)
	}
}

func TestEmptyRequestIDKeepsResponseIDKind(t *testing.T) {
	for _, c := range []struct {
		name      string
		single    string
		batch     string
		wantError string
		batchErr  string
	}{
		{"string id", `{"jsonrpc":"2.0","id":"","result":"0x42"}`, `[{"jsonrpc":"2.0","id":"","result":"0x42"},{"jsonrpc":"2.0","id":"b","result":"0x1"}]`, "", ""},
		{"null id", `{"jsonrpc":"2.0","id":null,"result":"0x42"}`, `[{"jsonrpc":"2.0","id":null,"result":"0x42"},{"jsonrpc":"2.0","id":"b","result":"0x1"}]`, `rpc: invalid response: eth_chainId: id null, not ""`, `rpc: invalid response: batch: id null is not a string`},
		{"missing id", `{"jsonrpc":"2.0","result":"0x42"}`, `[{"jsonrpc":"2.0","result":"0x42"},{"jsonrpc":"2.0","id":"b","result":"0x1"}]`, `rpc: invalid response: eth_chainId: id missing, not ""`, `rpc: invalid response: batch: id missing is not a string`},
		{"other id", `{"jsonrpc":"2.0","id":"abc","result":"0x42"}`, `[{"jsonrpc":"2.0","id":"abc","result":"0x42"},{"jsonrpc":"2.0","id":"b","result":"0x1"}]`, `rpc: invalid response: eth_chainId: id "abc", not ""`, `rpc: invalid response: batch: unexpected id "abc"`},
	} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			body, _ := io.ReadAll(r.Body)
			if bytes.HasPrefix(bytes.TrimSpace(body), []byte("[")) {
				_, _ = w.Write([]byte(c.batch))
				return
			}
			_, _ = w.Write([]byte(c.single))
		}))
		cli := NewClient(srv.URL)

		one := "unchanged"
		err := cli.Call(t.Context(), ETHChainID("", &one))
		a, b := "unchanged", "unchanged"
		batchErr := cli.Batch(t.Context(), Elements{ETHChainID("", &a), ETHBlockNumber("b", &b)})
		srv.Close()

		if c.wantError == "" {
			require.NoError(t, err, c.name)
			require.Equal(t, "0x42", one, c.name)
			require.NoError(t, batchErr, c.name)
			require.Equal(t, "0x42", a, c.name)
			require.Equal(t, "0x1", b, c.name)
			continue
		}
		require.ErrorIs(t, err, ErrInvalidResponse, c.name)
		require.EqualError(t, err, c.wantError, c.name)
		require.Equal(t, "unchanged", one, c.name)
		require.ErrorIs(t, batchErr, ErrInvalidResponse, c.name)
		require.EqualError(t, batchErr, c.batchErr, c.name)
		require.Equal(t, "unchanged", a, c.name)
		require.Equal(t, "unchanged", b, c.name)
	}
}

func TestCallWithoutResultTargetStillValidates(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":"other","result":"0x1"}`))
	}))
	defer srv.Close()

	err := NewClient(srv.URL).Call(t.Context(), NewElement("x", "evm_mine", nil, nil))
	require.ErrorIs(t, err, ErrInvalidResponse)
	require.EqualError(t, err, `rpc: invalid response: evm_mine: id "other", not "x"`)
}

func TestBatchRejectsDuplicateRequestIDsWithoutSending(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		_, _ = w.Write([]byte(`[]`))
	}))
	defer srv.Close()

	var a, b, c string
	err := NewClient(srv.URL).Batch(t.Context(), Elements{ETHChainID("x", &a), ETHBlockNumber("y", &b), ETHGasPrice("x", &c)})
	require.ErrorIs(t, err, ErrDuplicateID)
	require.EqualError(t, err, `rpc: duplicate element id: "x"`)
	require.Zero(t, hits.Load())
}

func TestBatchAcceptsResponsesInAnyOrder(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`[{"jsonrpc":"2.0","id":"c","result":null},{"jsonrpc":"2.0","id":"b","result":"0x2"},{"jsonrpc":"2.0","id":"a","result":"0x1"}]`))
	}))
	defer srv.Close()

	var a, b string
	receipt := core.Receipt{TxHash: core.Keccak256([]byte("stale"))}
	err := NewClient(srv.URL).Batch(t.Context(), Elements{ETHChainID("a", &a), ETHBlockNumber("b", &b), ETHGetTransactionReceipt("c", "0x01", &receipt)})
	require.NoError(t, err)
	require.Equal(t, "0x1", a)
	require.Equal(t, "0x2", b)
	require.False(t, receipt.Mined())
}

func TestBatchValidatesResponses(t *testing.T) {
	cases := []struct {
		name      string
		body      string
		wantRPC   int
		wantError string
	}{
		{"duplicate response id", `[{"jsonrpc":"2.0","id":"a","result":"0x1"},{"jsonrpc":"2.0","id":"a","result":"0x9"},{"jsonrpc":"2.0","id":"b","result":"0x2"}]`, 0, `rpc: invalid response: batch: duplicate id "a"`},
		{"unexpected id", `[{"jsonrpc":"2.0","id":"a","result":"0x1"},{"jsonrpc":"2.0","id":"b","result":"0x2"},{"jsonrpc":"2.0","id":"z","result":"0x3"}]`, 0, `rpc: invalid response: batch: unexpected id "z"`},
		{"missing response", `[{"jsonrpc":"2.0","id":"a","result":"0x1"}]`, 0, `rpc: invalid response: batch: missing response for eth_blockNumber (id "b")`},
		{"neither result nor error", `[{"jsonrpc":"2.0","id":"a","result":"0x1"},{"jsonrpc":"2.0","id":"b"}]`, 0, "rpc: invalid response: eth_blockNumber: neither result nor error"},
		{"both result and error", `[{"jsonrpc":"2.0","id":"a","result":"0x1","error":{"code":1,"message":"x"}},{"jsonrpc":"2.0","id":"b","result":"0x2"}]`, 0, "rpc: invalid response: eth_chainId: both result and error"},
		{"wrong jsonrpc", `[{"jsonrpc":"2.0","id":"a","result":"0x1"},{"jsonrpc":"1.0","id":"b","result":"0x2"}]`, 0, `rpc: invalid response: eth_blockNumber: jsonrpc "1.0"`},
		{"null result id", `[{"jsonrpc":"2.0","id":"a","result":"0x1"},{"jsonrpc":"2.0","id":null,"result":"0x2"}]`, 0, `rpc: invalid response: batch: id null is not a string`},
		{"missing result id", `[{"jsonrpc":"2.0","id":"a","result":"0x1"},{"jsonrpc":"2.0","result":"0x2"}]`, 0, `rpc: invalid response: batch: id missing is not a string`},
		{"numeric result id", `[{"jsonrpc":"2.0","id":"a","result":"0x1"},{"jsonrpc":"2.0","id":2,"result":"0x2"}]`, 0, `rpc: invalid response: batch: id 2 is not a string`},
		{"numeric id error item", `[{"jsonrpc":"2.0","id":"a","result":"0x1"},{"jsonrpc":"2.0","id":2,"error":{"code":-32600,"message":"invalid request"}}]`, 0, `rpc: invalid response: batch: id 2 is not a string`},
		{"null id error item", `[{"jsonrpc":"2.0","id":"a","result":"0x1"},{"jsonrpc":"2.0","id":null,"error":{"code":-32600,"message":"invalid request"}}]`, -32600, "rpc: batch: rpc error -32600: invalid request"},
		{"single error object", `{"jsonrpc":"2.0","id":null,"error":{"code":-32600,"message":"batch too large"}}`, -32600, "rpc: batch: rpc error -32600: batch too large"},
		{"single error object with wrong jsonrpc", `{"jsonrpc":"1.0","id":null,"error":{"code":-32602,"message":"invalid params"}}`, 0, `rpc: invalid response: batch: jsonrpc "1.0"`},
		{"single error object with result", `{"jsonrpc":"2.0","id":null,"result":"0x1","error":{"code":-32602,"message":"invalid params"}}`, 0, "rpc: invalid response: batch: both result and error"},
		{"single error object with null result", `{"jsonrpc":"2.0","id":null,"result":null,"error":{"code":-32600,"message":"batch too large"}}`, -32600, "rpc: batch: rpc error -32600: batch too large"},
		{"null id error item with wrong jsonrpc", `[{"jsonrpc":"2.0","id":"a","result":"0x1"},{"jsonrpc":"1.0","id":null,"error":{"code":-32602,"message":"invalid params"}}]`, 0, `rpc: invalid response: batch: jsonrpc "1.0"`},
		{"null id error item with result", `[{"jsonrpc":"2.0","id":"a","result":"0x1"},{"jsonrpc":"2.0","id":null,"result":"0x1","error":{"code":-32602,"message":"invalid params"}}]`, 0, "rpc: invalid response: batch: both result and error"},
		{"item error", `[{"jsonrpc":"2.0","id":"a","result":"0x1"},{"jsonrpc":"2.0","id":"b","error":{"code":-32000,"message":"boom"}}]`, -32000, "rpc: eth_blockNumber: rpc error -32000: boom"},
		{"single result object", `{"jsonrpc":"2.0","id":"a","result":"0x1"}`, 0, ""},
		{"empty array", `[]`, 0, `rpc: invalid response: batch: missing response for eth_chainId (id "a")`},
	}
	for _, c := range cases {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(c.body))
		}))
		cli := NewClient(srv.URL)

		a, b := "unchanged", "unchanged"
		err := cli.Batch(t.Context(), Elements{ETHChainID("a", &a), ETHBlockNumber("b", &b)})
		srv.Close()

		require.Error(t, err, c.name)
		require.Equal(t, "unchanged", a, c.name)
		require.Equal(t, "unchanged", b, c.name)
		if c.wantError == "" {
			require.ErrorContains(t, err, "rpc: decode batch response", c.name)
			continue
		}
		require.EqualError(t, err, c.wantError, c.name)
		re, isRPC := errors.AsType[*ResponseError](err)
		require.Equal(t, c.wantRPC != 0, isRPC, c.name)
		if isRPC {
			require.Equal(t, c.wantRPC, re.Code, c.name)
		}
	}
}

func TestResponseErrorReverted(t *testing.T) {
	tests := []struct {
		name string
		err  *ResponseError
		want bool
	}{
		{"nil", nil, false},
		{"geth revert with data", &ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x08c379a0"`)}, true},
		{"code 3 without revert message", &ResponseError{Code: 3, Message: "custom"}, true},
		{"data-less revert", &ResponseError{Code: -32000, Message: "execution reverted"}, true},
		{"revert with reason", &ResponseError{Code: -32000, Message: "execution reverted: !UNKNOWN_TOKEN!"}, true},
		{"openethereum revert", &ResponseError{Code: -32015, Message: "VM execution error: Reverted"}, true},
		{"internal error", &ResponseError{Code: -32603, Message: "internal error"}, false},
		{"limit exceeded", &ResponseError{Code: -32005, Message: "limit exceeded"}, false},
		{"header not found", &ResponseError{Code: -32000, Message: "header not found"}, false},
		{"nonce too low", &ResponseError{Code: -32000, Message: "nonce too low"}, false},
		{"rate limited", &ResponseError{Code: 429, Message: "Too Many Requests"}, false},
		{"params error naming a revert field", &ResponseError{Code: -32602, Message: "invalid params: revertReason is not a valid field", Data: jsontext.Value(`"0x2c5211c6"`)}, false},
		{"unsupported revert method", &ResponseError{Code: -32601, Message: "method trace_revert is not supported", Data: jsontext.Value(`"0x2c5211c6"`)}, false},
		{"invalid request mentioning revert", &ResponseError{Code: -32600, Message: "revert not allowed"}, false},
		{"parse error mentioning revert", &ResponseError{Code: -32700, Message: "cannot parse revert"}, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, tc.err.Reverted())
		})
	}
}

func TestResponseErrorRevertData(t *testing.T) {
	data, ok := (&ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x2c5211c6aa"`)}).RevertData()
	require.True(t, ok)
	require.Equal(t, []byte{0x2c, 0x52, 0x11, 0xc6, 0xaa}, data)
	data, ok = (&ResponseError{Code: -32015, Message: "VM execution error: Reverted", Data: jsontext.Value(`"0x2c5211c6"`)}).RevertData()
	require.True(t, ok)
	require.Equal(t, []byte{0x2c, 0x52, 0x11, 0xc6}, data)

	for _, e := range []*ResponseError{
		nil,
		{Code: -32602, Message: "invalid params", Data: jsontext.Value(`"0x2c5211c6"`)},
		{Code: -32603, Message: "internal error", Data: jsontext.Value(`"0x2c5211c6"`)},
		{Code: 3, Message: "execution reverted"},
		{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x"`)},
		{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x2c5211"`)},
		{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0xzz"`)},
		{Code: 3, Message: "execution reverted", Data: jsontext.Value(`{"x":1}`)},
	} {
		data, ok := e.RevertData()
		require.False(t, ok, "%v", e)
		require.Nil(t, data, "%v", e)
	}
}

func TestBlockRefMarshalsEIP1898Object(t *testing.T) {
	hash := "0x88e96d4537bea4d9c05d12549907b32561d3bf31f45aae734cdc119f13406cb6"
	out, err := json.Marshal(NewCanonicalBlockRef(hash))
	require.NoError(t, err)
	require.JSONEq(t, `{"blockHash":"`+hash+`","requireCanonical":true}`, string(out))

	out, err = json.Marshal(&BlockRef{BlockHash: hash})
	require.NoError(t, err)
	require.JSONEq(t, `{"blockHash":"`+hash+`"}`, string(out))

	out, err = json.Marshal(&BlockRef{BlockNumber: "0x1b4"})
	require.NoError(t, err)
	require.JSONEq(t, `{"blockNumber":"0x1b4"}`, string(out))

	out, err = json.Marshal(ETHCall("call", NewCallArgs("", "", "0x01").WithTo("0x1111111111111111111111111111111111111111"), NewCanonicalBlockRef(hash), nil, nil).Params)
	require.NoError(t, err)
	require.JSONEq(t, `[{"to":"0x1111111111111111111111111111111111111111","data":"0x01"},{"blockHash":"`+hash+`","requireCanonical":true}]`, string(out))

	out, err = json.Marshal(ETHGetBalance("balance", "0x1111111111111111111111111111111111111111", hash, nil).Params)
	require.NoError(t, err)
	require.JSONEq(t, `["0x1111111111111111111111111111111111111111","`+hash+`"]`, string(out))
}

func TestBlockRefValidateRejects(t *testing.T) {
	hash := "0x88e96d4537bea4d9c05d12549907b32561d3bf31f45aae734cdc119f13406cb6"
	tests := []struct {
		ref *BlockRef
		msg string
	}{
		{&BlockRef{}, "sets neither blockNumber nor blockHash"},
		{&BlockRef{BlockNumber: "0x1", BlockHash: hash}, "sets both blockNumber and blockHash"},
		{&BlockRef{BlockHash: "0x1234"}, `blockHash "0x1234" is not a 32-byte hex hash`},
		{&BlockRef{BlockNumber: "Latest"}, `blockNumber "Latest" is neither a block tag nor a hex number`},
		{&BlockRef{BlockNumber: "0x1", RequireCanonical: true}, "requireCanonical needs blockHash"},
		{&BlockRef{BlockNumber: BlockTagLatest, RequireCanonical: true}, "requireCanonical needs blockHash"},
	}
	for _, tc := range tests {
		err := tc.ref.Validate()
		require.ErrorIs(t, err, core.ErrInvalidRequest, tc.msg)
		require.ErrorContains(t, err, tc.msg)
	}
	var ref *BlockRef
	require.ErrorIs(t, ref.Validate(), core.ErrInvalidRequest)
	require.ErrorContains(t, ref.Validate(), "block ref is nil")
	require.NoError(t, (&BlockRef{BlockNumber: BlockTagSafe}).Validate())
	require.NoError(t, (&BlockRef{BlockNumber: "0x0"}).Validate())
}

func TestClientErrorsHideURLPathAndQuery(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	host := strings.TrimPrefix(srv.URL, "http://")
	srv.Close()

	var result string
	err := NewClient(srv.URL+"/v2/FAKE_KEY?token=FAKE_TOKEN").Call(t.Context(), ETHChainID("x", &result))
	require.ErrorContains(t, err, "rpc: send http request: Post "+host+": ")
	require.NotContains(t, err.Error(), "FAKE_KEY")
	require.NotContains(t, err.Error(), "FAKE_TOKEN")

	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	err = NewClient("http://"+host+"/v2/FAKE_KEY?token=FAKE_TOKEN").Call(ctx, ETHChainID("x", &result))
	require.Error(t, err)
	require.ErrorIs(t, err, context.Canceled)
	require.NotContains(t, err.Error(), "FAKE_KEY")
	require.NotContains(t, err.Error(), "FAKE_TOKEN")

	err = NewClient("http://"+host+"/v2/FAKE_KEY?token=FAKE_TOKEN\x7f").Call(t.Context(), ETHChainID("x", &result))
	require.ErrorContains(t, err, "rpc: create http request: ")
	require.NotContains(t, err.Error(), "FAKE_KEY")
	require.NotContains(t, err.Error(), "FAKE_TOKEN")
}

func TestClientTruncatesLongErrorBodies(t *testing.T) {
	body := strings.Repeat("x", 1000)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
		_, _ = w.Write([]byte(body))
	}))
	defer srv.Close()

	var result string
	err := NewClient(srv.URL).Call(t.Context(), ETHChainID("x", &result))
	require.EqualError(t, err, "rpc: http status 502: "+body[:maxErrorBody]+"... (1000 bytes)")

	ok := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(body))
	}))
	defer ok.Close()

	err = NewClient(ok.URL).Call(t.Context(), ETHChainID("x", &result))
	require.ErrorContains(t, err, "rpc: decode response: ")
	require.True(t, strings.HasSuffix(err.Error(), " (1000 bytes)"))
	require.NotContains(t, err.Error(), "xxx")
	elems := NewElements(ETHChainID("x", &result))
	err = NewClient(ok.URL).Batch(t.Context(), elems)
	require.ErrorContains(t, err, "rpc: decode batch response: ")
	require.True(t, strings.HasSuffix(err.Error(), " (1000 bytes)"))
	require.NotContains(t, err.Error(), "xxx")
}

func TestWithTimeoutLeavesASuppliedHTTPClientAlone(t *testing.T) {
	hc := &http.Client{Timeout: 30 * time.Second}

	c := NewClient("http://localhost", WithHTTPClient(hc), WithTimeout(time.Second))
	require.Same(t, hc, c.cli)
	require.Equal(t, 30*time.Second, hc.Timeout)

	c = NewClient("http://localhost", WithTimeout(time.Second), WithHTTPClient(hc))
	require.Same(t, hc, c.cli)
	require.Equal(t, 30*time.Second, hc.Timeout)

	c = NewClient("http://localhost", WithTimeout(time.Second))
	require.Equal(t, time.Second, c.cli.Timeout)
	require.Equal(t, 15*time.Second, NewClient("http://localhost").cli.Timeout)
}

func TestClientTruncatesLongResultsAndErrorData(t *testing.T) {
	long := strings.Repeat("a", 4096) + "_END"
	for _, tc := range []struct {
		name   string
		status int
		body   string
		batch  bool
		prefix string
		data   bool
	}{
		{"result of another type", http.StatusOK, `{"jsonrpc":"2.0","id":"x","result":{"v":"` + long + `"}}`, false, "rpc: decode result for eth_chainId: ", false},
		{"batch result of another type", http.StatusOK, `[{"jsonrpc":"2.0","id":"x","result":{"v":"` + long + `"}}]`, true, "rpc: decode result for eth_chainId: ", false},
		{"error data with 200", http.StatusOK, `{"jsonrpc":"2.0","id":"x","error":{"code":3,"message":"execution reverted","data":"` + long + `"}}`, false, "rpc error 3: execution reverted: ", true},
		{"error data with 429", http.StatusTooManyRequests, `{"jsonrpc":"2.0","id":"x","error":{"code":-32005,"message":"limit","data":"` + long + `"}}`, false, "rpc: http status 429: rpc error -32005: limit: ", true},
		{"long error message", http.StatusOK, `{"jsonrpc":"2.0","id":"x","error":{"code":-32000,"message":"` + long + `"}}`, false, "rpc error -32000: ", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			}))
			defer srv.Close()

			var result string
			var err error
			if tc.batch {
				elems := NewElements(ETHChainID("x", &result))
				err = NewClient(srv.URL, WithRetry(0, nil)).Batch(t.Context(), elems)
			} else {
				err = NewClient(srv.URL, WithRetry(0, nil)).Call(t.Context(), ETHChainID("x", &result))
			}
			require.ErrorContains(t, err, tc.prefix)
			require.NotContains(t, err.Error(), "_END")
			require.Less(t, len(err.Error()), 2*maxErrorBody+300)
			require.Contains(t, err.Error(), " bytes)")
			if tc.data {
				rpcErr, ok := errors.AsType[*ResponseError](err)
				require.True(t, ok)
				require.Equal(t, `"`+long+`"`, string(rpcErr.Data))
			}
		})
	}
}

func TestExponentialBackoffCapsEveryWait(t *testing.T) {
	for _, tc := range []struct {
		name        string
		base, limit time.Duration
		want        []time.Duration
	}{
		{"doubles up to max", 500 * time.Millisecond, 10 * time.Second, []time.Duration{
			500 * time.Millisecond, time.Second, 2 * time.Second, 4 * time.Second, 8 * time.Second, 10 * time.Second, 10 * time.Second,
		}},
		{"base above max", 5 * time.Second, time.Second, []time.Duration{time.Second, time.Second, time.Second}},
		{"base equals max", time.Second, time.Second, []time.Duration{time.Second, time.Second}},
		{"max near overflow", time.Duration(1) << 61, time.Duration(1<<63 - 1), []time.Duration{
			time.Duration(1) << 61, time.Duration(1) << 62, time.Duration(1<<63 - 1), time.Duration(1<<63 - 1),
		}},
	} {
		backoff := ExponentialBackoff(tc.base, tc.limit)
		for attempt, want := range tc.want {
			require.Equal(t, want, backoff(attempt), "%s attempt %d", tc.name, attempt)
		}
	}
	require.Equal(t, time.Duration(1<<63-1), ExponentialBackoff(time.Second, time.Duration(1<<63-1))(100))
}

func TestElementsSendSpecRequests(t *testing.T) {
	const (
		addr  = "0x6667c8dc9fbfec411e7c1ee2b24de960149f930f"
		hash  = "0x2f0a1e7d1f1d6c7f1a5b7c1d0e9f8a7b6c5d4e3f2a1b0c9d8e7f6a5b4c3d2e1f"
		args  = `{"from":"0x6667c8dc9fbfec411e7c1ee2b24de960149f930f","to":"0x6667c8dc9fbfec411e7c1ee2b24de960149f930f","gas":"0x5208","value":"0x0","data":"0x"}`
		block = "0x10"
	)
	var (
		s        string
		ss       []string
		a        any
		ms       []map[string]any
		blk      core.Block
		info     core.TransactionInfo
		receipts []core.Receipt
		al       AccessListResult
	)
	trace := map[string]any{"tracer": "callTracer"}
	call := NewCallArgs(addr, "0x0", "0x").WithTo(addr).WithGas("0x5208")
	for _, tc := range []struct {
		e      Element
		method string
		params string
		result string
	}{
		{ETHGetBalance("1", addr, block, &s), "eth_getBalance", `["` + addr + `","0x10"]`, `"0x1"`},
		{ETHGetBlockByHash("1", hash, true, &blk), "eth_getBlockByHash", `["` + hash + `",true]`, `null`},
		{ETHGetTransactionByBlockHashAndIndex("1", hash, "0x0", &info), "eth_getTransactionByBlockHashAndIndex", `["` + hash + `","0x0"]`, `null`},
		{ETHGetTransactionByBlockNumberAndIndex("1", block, "0x1", &info), "eth_getTransactionByBlockNumberAndIndex", `["0x10","0x1"]`, `null`},
		{ETHGetBlockReceipts("1", block, &receipts), "eth_getBlockReceipts", `["0x10"]`, `[]`},
		{ETHGetBlockTransactionCountByHash("1", hash, &s), "eth_getBlockTransactionCountByHash", `["` + hash + `"]`, `"0x2"`},
		{ETHGetBlockTransactionCountByNumber("1", block, &s), "eth_getBlockTransactionCountByNumber", `["0x10"]`, `"0x2"`},
		{ETHCreateAccessList("1", call, block, &al), "eth_createAccessList", `[` + args + `,"0x10"]`, `{"accessList":[],"gasUsed":"0x5208"}`},
		{ETHSyncing("1", &a), "eth_syncing", ``, `false`},
		{NetVersion("1", &s), "net_version", ``, `"1"`},
		{Web3ClientVersion("1", &s), "web3_clientVersion", ``, `"Geth/v1"`},
		{TxpoolStatus("1", new(map[string]any)), "txpool_status", ``, `{"pending":"0x0","queued":"0x0"}`},
		{TxpoolContent("1", new(map[string]any)), "txpool_content", ``, `{"pending":{},"queued":{}}`},
		{TxpoolContentFrom("1", addr, new(map[string]any)), "txpool_contentFrom", `["` + addr + `"]`, `{"pending":{},"queued":{}}`},
		{TxpoolInspect("1", new(map[string]any)), "txpool_inspect", ``, `{"pending":{},"queued":{}}`},
		{DebugTraceTransaction("1", hash, trace, new(any)), "debug_traceTransaction", `["` + hash + `",{"tracer":"callTracer"}]`, `{}`},
		{DebugTraceTransaction("1", hash, nil, new(any)), "debug_traceTransaction", `["` + hash + `",null]`, `{}`},
		{DebugTraceCall("1", call, block, trace, new(any)), "debug_traceCall", `[` + args + `,"0x10",{"tracer":"callTracer"}]`, `{}`},
		{DebugTraceBlockByNumber("1", block, trace, &ms), "debug_traceBlockByNumber", `["0x10",{"tracer":"callTracer"}]`, `[]`},
		{DebugTraceBlockByHash("1", hash, trace, &ms), "debug_traceBlockByHash", `["` + hash + `",{"tracer":"callTracer"}]`, `[]`},
		{DebugGetRawTransaction("1", hash, &s), "debug_getRawTransaction", `["` + hash + `"]`, `"0x02"`},
		{DebugGetRawReceipts("1", block, &ss), "debug_getRawReceipts", `["0x10"]`, `["0x02"]`},
		{DebugGetRawHeader("1", block, &s), "debug_getRawHeader", `["0x10"]`, `"0xf9"`},
		{DebugGetRawBlock("1", block, &s), "debug_getRawBlock", `["0x10"]`, `"0xf9"`},
		{DebugGetBadBlocks("1", &ms), "debug_getBadBlocks", ``, `[]`},
		{DebugStorageRangeAt("1", hash, 2, addr, "0x00", 10, new(map[string]any)), "debug_storageRangeAt", `["` + hash + `",2,"` + addr + `","0x00",10]`, `{"storage":{},"nextKey":null}`},
		{TraceTransaction("1", hash, &ms), "trace_transaction", `["` + hash + `"]`, `[]`},
		{TraceBlock("1", block, &ms), "trace_block", `["0x10"]`, `[]`},
		{TraceFilter("1", map[string]any{"fromBlock": block}, &ms), "trace_filter", `[{"fromBlock":"0x10"}]`, `[]`},
		{TraceCall("1", call, []string{"trace"}, block, new(map[string]any)), "trace_call", `[` + args + `,["trace"],"0x10"]`, `{}`},
		{TraceReplayTransaction("1", hash, []string{"trace", "stateDiff"}, new(map[string]any)), "trace_replayTransaction", `["` + hash + `",["trace","stateDiff"]]`, `{}`},
		{TraceReplayBlockTransactions("1", block, []string{"trace"}, &ms), "trace_replayBlockTransactions", `["0x10",["trace"]]`, `[]`},
	} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var req struct {
				Method string         `json:"method"`
				Params jsontext.Value `json:"params"`
			}
			require.NoError(t, json.UnmarshalRead(r.Body, &req))
			require.Equal(t, tc.method, req.Method)
			if tc.params == "" {
				require.Empty(t, req.Params, tc.method)
			} else {
				require.JSONEq(t, tc.params, string(req.Params), tc.method)
			}
			_, _ = io.WriteString(w, `{"jsonrpc":"2.0","id":"1","result":`+tc.result+`}`)
		}))
		require.NoError(t, NewClient(srv.URL).Call(t.Context(), tc.e), tc.method)
		srv.Close()
	}
	require.Equal(t, uint64(0x5208), al.GasUsed)
	require.Equal(t, false, a)
	require.Equal(t, []string{"0x02"}, ss)
}

func TestWithHeaderSendsAndReplacesHeader(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, []string{"Bearer b"}, r.Header.Values("Authorization"))
		require.Equal(t, "application/json", r.Header.Get("Content-Type"))
		_, _ = io.WriteString(w, `{"jsonrpc":"2.0","id":"1","result":"0x1"}`)
	}))
	defer srv.Close()

	var s string
	c := NewClient(srv.URL, WithHeader("Authorization", "Bearer a"), WithHeader("Authorization", "Bearer b"))
	require.NoError(t, c.Call(t.Context(), NetVersion("1", &s)))
	require.Equal(t, "0x1", s)
}

func TestHTTPErrorBodiesAreCheckedLikeOKBodies(t *testing.T) {
	for _, tc := range []struct {
		name    string
		body    string
		batch   bool
		invalid bool
	}{
		{"wrong version", `{"jsonrpc":"1.0","id":"x","error":{"code":3,"message":"execution reverted","data":"0x2c5211c6"}}`, false, true},
		{"another id", `{"jsonrpc":"2.0","id":"other","error":{"code":3,"message":"execution reverted","data":"0x2c5211c6"}}`, false, true},
		{"numeric id", `{"jsonrpc":"2.0","id":1,"error":{"code":3,"message":"execution reverted","data":"0x2c5211c6"}}`, false, true},
		{"matching id", `{"jsonrpc":"2.0","id":"x","error":{"code":3,"message":"execution reverted","data":"0x2c5211c6"}}`, false, false},
		{"null id", `{"jsonrpc":"2.0","id":null,"error":{"code":3,"message":"execution reverted","data":"0x2c5211c6"}}`, false, false},
		{"batch wrong version", `{"jsonrpc":"1.0","id":null,"error":{"code":-32600,"message":"bad batch"}}`, true, true},
		{"batch error object", `{"jsonrpc":"2.0","id":null,"error":{"code":-32600,"message":"bad batch"}}`, true, false},
	} {
		for _, status := range []int{http.StatusOK, http.StatusBadRequest, http.StatusInternalServerError} {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(status)
				_, _ = io.WriteString(w, tc.body)
			}))
			var result string
			var err error
			if tc.batch {
				elems := NewElements(ETHChainID("x", &result))
				err = NewClient(srv.URL, WithRetry(0, nil)).Batch(t.Context(), elems)
			} else {
				err = NewClient(srv.URL, WithRetry(0, nil)).Call(t.Context(), ETHChainID("x", &result))
			}
			srv.Close()

			require.Error(t, err, "%s %d", tc.name, status)
			_, isRPC := errors.AsType[*ResponseError](err)
			require.Equal(t, tc.invalid, errors.Is(err, ErrInvalidResponse), "%s %d: %v", tc.name, status, err)
			require.Equal(t, !tc.invalid, isRPC, "%s %d: %v", tc.name, status, err)
			if status != http.StatusOK {
				require.ErrorContains(t, err, fmt.Sprintf("rpc: http status %d: ", status))
			}
		}
	}
}

func TestClientLimitsResponseBytes(t *testing.T) {
	body := `{"jsonrpc":"2.0","id":"x","result":"0x1"}`
	n := int64(len(body))
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		_, _ = w.Write([]byte(body))
	}))
	defer srv.Close()

	var result string
	require.NoError(t, NewClient(srv.URL, WithMaxResponseBytes(n)).Call(t.Context(), ETHChainID("x", &result)))
	require.Equal(t, "0x1", result)

	result = "unchanged"
	hits.Store(0)
	err := NewClient(srv.URL, WithMaxResponseBytes(n-1), WithRetry(3, nil)).Call(t.Context(), ETHChainID("x", &result))
	require.ErrorIs(t, err, ErrResponseTooLarge)
	require.EqualError(t, err, fmt.Sprintf("rpc: response too large: http status 200: over %d bytes", n-1))
	require.Equal(t, int32(1), hits.Load())
	require.Equal(t, "unchanged", result)

	hits.Store(0)
	err = NewClient(srv.URL, WithMaxResponseBytes(0)).Call(t.Context(), ETHChainID("x", &result))
	require.ErrorIs(t, err, core.ErrInvalidRequest)
	require.EqualError(t, err, "rpc: invalid request: max response bytes 0 is not positive")
	err = NewClient(srv.URL, WithMaxResponseBytes(-1)).Batch(t.Context(), Elements{ETHChainID("x", &result)})
	require.ErrorIs(t, err, core.ErrInvalidRequest)
	require.Zero(t, hits.Load())
}

func TestClientLimitsResponseBytesWithoutContentLength(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f, ok := w.(http.Flusher)
		require.True(t, ok)
		for range 64 {
			_, _ = w.Write([]byte(strings.Repeat("a", 1024)))
			f.Flush()
		}
	}))
	defer srv.Close()

	var result string
	err := NewClient(srv.URL, WithMaxResponseBytes(4096)).Call(t.Context(), ETHChainID("x", &result))
	require.ErrorIs(t, err, ErrResponseTooLarge)
	require.EqualError(t, err, "rpc: response too large: http status 200: over 4096 bytes")
}

func TestClientKeepsRetryingStatusErrorsWithOversizedBodies(t *testing.T) {
	for _, status := range []int{http.StatusTooManyRequests, http.StatusBadGateway} {
		var hits atomic.Int32
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			hits.Add(1)
			w.WriteHeader(status)
			_, _ = w.Write([]byte(strings.Repeat("x", 10000)))
		}))

		var result string
		err := NewClient(srv.URL, WithMaxResponseBytes(1000), WithRetry(2, nil)).Call(t.Context(), ETHChainID("x", &result))
		srv.Close()

		require.ErrorIs(t, err, ErrResponseTooLarge)
		se, ok := errors.AsType[*statusError](err)
		require.True(t, ok)
		require.Equal(t, status, se.code)
		require.True(t, se.truncated)
		require.Len(t, se.body, 1000)
		require.EqualError(t, err, fmt.Sprintf("rpc: http status %d: %s... (truncated at 1000 bytes)", status, strings.Repeat("x", maxErrorBody)))
		require.Equal(t, int32(3), hits.Load())
	}
}

func TestClientClassifiesStatusAndSizeAtTheLimit(t *testing.T) {
	cases := []struct {
		status    int
		size      int
		hits      int32
		tooLarge  bool
		statusErr bool
	}{
		{http.StatusOK, 7, 1, false, false},
		{http.StatusOK, 8, 1, false, false},
		{http.StatusOK, 9, 1, true, false},
		{http.StatusTooManyRequests, 7, 2, false, true},
		{http.StatusTooManyRequests, 8, 2, false, true},
		{http.StatusTooManyRequests, 9, 2, true, true},
		{http.StatusServiceUnavailable, 7, 2, false, true},
		{http.StatusServiceUnavailable, 8, 2, false, true},
		{http.StatusServiceUnavailable, 9, 2, true, true},
	}
	for _, tc := range cases {
		t.Run(fmt.Sprintf("%d/%d", tc.status, tc.size), func(t *testing.T) {
			var hits atomic.Int32
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				hits.Add(1)
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(strings.Repeat("z", tc.size)))
			}))
			defer srv.Close()

			var result string
			err := NewClient(srv.URL, WithMaxResponseBytes(8), WithRetry(1, nil)).Call(t.Context(), ETHChainID("x", &result))
			require.Error(t, err)
			require.Equal(t, tc.hits, hits.Load())
			require.Equal(t, tc.tooLarge, errors.Is(err, ErrResponseTooLarge))
			se, ok := errors.AsType[*statusError](err)
			require.Equal(t, tc.statusErr, ok)
			if ok {
				require.Equal(t, tc.status, se.code)
				require.Equal(t, tc.tooLarge, se.truncated)
			}
		})
	}
}

func TestBatchFailureLeavesReferencedValuesUnchanged(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`[{"jsonrpc":"2.0","id":"m","result":{"new":3}},{"jsonrpc":"2.0","id":"s","result":[7]},{"jsonrpc":"2.0","id":"p","result":{"v":4}},{"jsonrpc":"2.0","id":"n","result":"not an int"}]`))
	}))
	defer srv.Close()

	type holder struct {
		V *int `json:"v"`
	}
	m := map[string]int{"prior": 5}
	sl := make([]int, 2, 8)
	sl[0], sl[1] = 8, 9
	inner := 6
	p := holder{V: &inner}
	n := 10
	err := NewClient(srv.URL).Batch(t.Context(), Elements{
		{ID: "m", Method: "a", Result: &m},
		{ID: "s", Method: "b", Result: &sl},
		{ID: "p", Method: "c", Result: &p},
		{ID: "n", Method: "d", Result: &n},
	})
	require.ErrorContains(t, err, "rpc: decode result for d: ")
	require.Equal(t, map[string]int{"prior": 5}, m)
	require.Equal(t, []int{8, 9}, sl)
	require.Zero(t, sl[:3][2])
	require.Equal(t, 6, inner)
	require.Same(t, &inner, p.V)
	require.Equal(t, 10, n)
}

func TestBatchReplacesDestinationsOnSuccess(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`[{"jsonrpc":"2.0","id":"m","result":{"new":3}},{"jsonrpc":"2.0","id":"s","result":[7]}]`))
	}))
	defer srv.Close()

	m := map[string]int{"prior": 5}
	sl := []int{8, 9}
	require.NoError(t, NewClient(srv.URL).Batch(t.Context(), Elements{{ID: "m", Method: "a", Result: &m}, {ID: "s", Method: "b", Result: &sl}}))
	require.Equal(t, map[string]int{"new": 3}, m)
	require.Equal(t, []int{7}, sl)
}

func TestClientRejectsInvalidResultsBeforeSending(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":"x","result":"0x1"}`))
	}))
	defer srv.Close()

	c := NewClient(srv.URL)
	var nilPtr *string
	for _, result := range []any{nilPtr, "value", 7} {
		err := c.Call(t.Context(), Element{ID: "x", Method: "eth_chainId", Result: result})
		require.ErrorIs(t, err, core.ErrInvalidRequest)
		err = c.Batch(t.Context(), Elements{ETHChainID("a", new(string)), {ID: "x", Method: "eth_chainId", Result: result}})
		require.ErrorIs(t, err, core.ErrInvalidRequest)
	}
	require.Zero(t, hits.Load())

	var s string
	require.NoError(t, c.Call(t.Context(), Element{ID: "x", Method: "eth_chainId", Result: &s}))
	require.NoError(t, c.Call(t.Context(), Element{ID: "x", Method: "eth_chainId"}))
	require.Equal(t, int32(2), hits.Load())
}

func TestBatchWritesNoResultUnlessEveryElementDecodes(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`[{"jsonrpc":"2.0","id":"b","result":{"not":"a string"}},{"jsonrpc":"2.0","id":"a","result":"0x1"}]`))
	}))
	defer srv.Close()

	a, b := "unchanged", "unchanged"
	err := NewClient(srv.URL).Batch(t.Context(), Elements{ETHChainID("a", &a), ETHBlockNumber("b", &b)})
	require.ErrorContains(t, err, "rpc: decode result for eth_blockNumber: ")
	require.Equal(t, "unchanged", a)
	require.Equal(t, "unchanged", b)
}

func TestBatchRejectsNonPointerResultWithoutWriting(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`[{"jsonrpc":"2.0","id":"a","result":"0x1"},{"jsonrpc":"2.0","id":"b","result":"0x2"}]`))
	}))
	defer srv.Close()

	a := "unchanged"
	var nilPtr *string
	err := NewClient(srv.URL).Batch(t.Context(), Elements{ETHChainID("a", &a), {ID: "b", Method: "eth_blockNumber", Result: nilPtr}})
	require.ErrorIs(t, err, core.ErrInvalidRequest)
	require.EqualError(t, err, "rpc: eth_blockNumber: invalid request: result is *string, not a non-nil pointer")
	require.Equal(t, "unchanged", a)

	err = NewClient(srv.URL).Batch(t.Context(), Elements{ETHChainID("a", &a), {ID: "b", Method: "eth_blockNumber", Result: "value"}})
	require.EqualError(t, err, "rpc: eth_blockNumber: invalid request: result is string, not a non-nil pointer")
	require.Equal(t, "unchanged", a)
}

func TestNewElementsHoldsCopyInOrder(t *testing.T) {
	var a, b, c string
	src := []Element{ETHChainID("a", &a), ETHBlockNumber("b", &b)}
	elems := NewElements(src...)
	elems.With(ETHGasPrice("c", &c))

	require.Equal(t, 3, elems.Len())
	require.Equal(t, "a", elems.GetID(0))
	require.Equal(t, MethodETHBlockNumber, elems.GetMethod(1))
	require.Equal(t, "c", elems.GetID(2))
	src[0].ID = "changed"
	require.Equal(t, "a", elems.GetID(0))

	empty := NewElements()
	require.NotNil(t, empty)
	require.Zero(t, empty.Len())
}
