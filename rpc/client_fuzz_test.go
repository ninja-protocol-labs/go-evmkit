package rpc

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

// go test -run '^$' -fuzz '^FuzzCallAcceptsOnlyMatchingResponses$' -fuzztime=20s ./rpc
func FuzzCallAcceptsOnlyMatchingResponses(f *testing.F) {
	f.Add(`{"jsonrpc":"2.0","id":"x","result":"0x1"}`)
	f.Add(`{"jsonrpc":"2.0","id":"x","result":null}`)
	f.Add(`{"jsonrpc":"2.0","id":"y","result":"0x1"}`)
	f.Add(`{"jsonrpc":"2.0","id":null,"error":{"code":-32700,"message":"parse"}}`)
	f.Add(`{"jsonrpc":"2.0","id":"x","result":"0x1","error":{"code":1,"message":"m"}}`)
	f.Add(`{"jsonrpc":"2.0","id":"x"}`)
	f.Add(`{"id":"x","result":"0x1"}`)
	f.Add(`{"jsonrpc":"2.0","id":"x","result":17}`)
	f.Add(`[{"jsonrpc":"2.0","id":"x","result":"0x1"}]`)
	var body atomic.Pointer[string]
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(*body.Load()))
	}))
	f.Cleanup(srv.Close)
	cli := NewClient(srv.URL)

	f.Fuzz(func(t *testing.T, reply string) {
		body.Store(&reply)
		result := "unchanged"
		err := cli.Call(t.Context(), ETHChainID("x", &result))
		if err != nil {
			if result != "unchanged" {
				t.Fatalf("result written to %q despite error %v", result, err)
			}
			return
		}

		var m map[string]json.RawMessage
		if json.Unmarshal([]byte(reply), &m) != nil {
			t.Fatalf("accepted a reply that is not a JSON object: %q", reply)
		}
		var version, id string
		if json.Unmarshal(m["jsonrpc"], &version) != nil || version != "2.0" {
			t.Fatalf("accepted jsonrpc %s in %q", m["jsonrpc"], reply)
		}
		if json.Unmarshal(m["id"], &id) != nil || id != "x" {
			t.Fatalf("accepted id %s in %q", m["id"], reply)
		}
		raw, hasResult := m["result"]
		if !hasResult {
			t.Fatalf("accepted a reply without result: %q", reply)
		}
		if e, hasError := m["error"]; hasError && string(e) != "null" {
			t.Fatalf("accepted a reply carrying an error: %q", reply)
		}
		var want *string
		if json.Unmarshal(raw, &want) != nil {
			t.Fatalf("accepted non-string result %s", raw)
		}
		if want == nil && result != "" || want != nil && result != *want {
			t.Fatalf("result = %q for %s", result, raw)
		}
	})
}

// go test -run '^$' -fuzz '^FuzzBatchAcceptsOnlyMatchingResponses$' -fuzztime=20s ./rpc
func FuzzBatchAcceptsOnlyMatchingResponses(f *testing.F) {
	f.Add(`[{"jsonrpc":"2.0","id":"b","result":"0x2"},{"jsonrpc":"2.0","id":"a","result":"0x1"}]`)
	f.Add(`[{"jsonrpc":"2.0","id":"a","result":"0x1"},{"jsonrpc":"2.0","id":"a","result":"0x1"},{"jsonrpc":"2.0","id":"b","result":"0x2"}]`)
	f.Add(`[{"jsonrpc":"2.0","id":"a","result":"0x1"},{"jsonrpc":"2.0","id":"c","result":"0x2"}]`)
	f.Add(`[{"jsonrpc":"2.0","id":"a","result":"0x1"},{"jsonrpc":"2.0","id":"b","error":{"code":1,"message":"m"}}]`)
	f.Add(`[{"jsonrpc":"2.0","id":"a","result":"0x1"},{"jsonrpc":"2.0","id":null,"error":{"code":1,"message":"m"}}]`)
	f.Add(`{"jsonrpc":"2.0","id":null,"error":{"code":-32600,"message":"too large"}}`)
	f.Add(`[{"jsonrpc":"2.0","id":"a","result":"0x1"},{"jsonrpc":"2.0","id":"b","result":2}]`)
	f.Add(`[]`)
	var body atomic.Pointer[string]
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(*body.Load()))
	}))
	f.Cleanup(srv.Close)
	cli := NewClient(srv.URL)

	f.Fuzz(func(t *testing.T, reply string) {
		body.Store(&reply)
		a, b := "unchanged", "unchanged"
		err := cli.Batch(t.Context(), Elements{ETHChainID("a", &a), ETHBlockNumber("b", &b)})
		if err != nil {
			return
		}

		var items []map[string]json.RawMessage
		if json.Unmarshal([]byte(reply), &items) != nil {
			t.Fatalf("accepted a reply that is not a JSON array of objects: %q", reply)
		}
		results := map[string]*string{}
		for _, item := range items {
			var version, id string
			if json.Unmarshal(item["jsonrpc"], &version) != nil || version != "2.0" {
				t.Fatalf("accepted jsonrpc %s in %q", item["jsonrpc"], reply)
			}
			if json.Unmarshal(item["id"], &id) != nil || (id != "a" && id != "b") {
				t.Fatalf("accepted id %s in %q", item["id"], reply)
			}
			if _, dup := results[id]; dup {
				t.Fatalf("accepted duplicate id %q in %q", id, reply)
			}
			raw, hasResult := item["result"]
			if !hasResult {
				t.Fatalf("accepted an item without result: %q", reply)
			}
			if e, hasError := item["error"]; hasError && string(e) != "null" {
				t.Fatalf("accepted an item carrying an error: %q", reply)
			}
			var v *string
			if json.Unmarshal(raw, &v) != nil {
				t.Fatalf("accepted non-string result %s", raw)
			}
			results[id] = v
		}
		if len(results) != 2 {
			t.Fatalf("accepted %d responses for 2 requests: %q", len(results), reply)
		}
		for id, got := range map[string]string{"a": a, "b": b} {
			want := results[id]
			if want == nil && got != "" || want != nil && got != *want {
				t.Fatalf("result %s = %q, reply %q", id, got, reply)
			}
		}
	})
}

// go test -run '^$' -fuzz '^FuzzResponseErrorTextIsBounded$' -fuzztime=10s ./rpc
func FuzzResponseErrorTextIsBounded(f *testing.F) {
	f.Add(3, "execution reverted", []byte(`"0x08c379a0"`))
	f.Add(-32000, strings.Repeat("m", 1000), []byte(nil))
	f.Add(-32005, "limit", []byte(`"`+strings.Repeat("a", 4096)+`"`))
	f.Fuzz(func(t *testing.T, code int, message string, data []byte) {
		e := &ResponseError{Code: code, Message: message, Data: data}
		text := e.Error()
		if len(text) > 2*maxErrorBody+100 {
			t.Fatalf("error text is %d bytes for message %d and data %d bytes", len(text), len(message), len(data))
		}
		if len(message) <= maxErrorBody && !strings.Contains(text, message) {
			t.Fatalf("short message %q missing from %q", message, text)
		}
		if len(data) > 0 && len(data) <= maxErrorBody && !strings.Contains(text, string(data)) {
			t.Fatalf("short data %q missing from %q", data, text)
		}
		if !bytes.Equal(e.Data, data) {
			t.Fatal("Error changed Data")
		}
	})
}
