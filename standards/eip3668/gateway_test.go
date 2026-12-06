package eip3668

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestGatewayURL(t *testing.T) {
	sender := types.MustNewAddressFromHex("0xaabbCCDdeeaABBcCddeeaABbCCDdEeAabBccDDee")
	require.Equal(t, "https://example.com/gateway/0xaabbccddeeaabbccddeeaabbccddeeaabbccddee/0x00112233.json", GatewayURL("https://example.com/gateway/{sender}/{data}.json", sender, []byte{0x00, 0x11, 0x22, 0x33}))
	require.Equal(t, "https://example.com/gateway/0xaabbccddeeaabbccddeeaabbccddeeaabbccddee.json", GatewayURL("https://example.com/gateway/{sender}.json", sender, []byte{0x00}))
	require.Equal(t, "https://x/0x/0x?s=0xaabbccddeeaabbccddeeaabbccddeeaabbccddee&{other}", GatewayURL("https://x/{data}/{data}?s={sender}&{other}", sender, nil))
	require.Equal(t, "https://x/{sender", GatewayURL("https://x/{sender", sender, nil))
}

func TestHTTPGatewayGETAndPOST(t *testing.T) {
	sender := types.MustNewAddressFromHex("0xaabbCCDdeeaABBcCddeeaABbCCDdEeAabBccDDee")
	var requests []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		require.NoError(t, err)
		requests = append(requests, r.Method+" "+r.URL.Path+" "+r.Header.Get("Content-Type")+" "+string(body))
		w.Header().Set("Content-Type", "application/json; charset=UTF-8")
		_, err = w.Write([]byte(`{"status":200,"data":"0xdeadbeefdecafbad"}`))
		require.NoError(t, err)
	}))
	defer server.Close()
	gateway := NewHTTPGateway(server.Client())

	got, err := gateway.Query(t.Context(), NewOffchainLookup(sender, []string{server.URL + "/gateway/{sender}/{data}.json"}, []byte{0xd5, 0xfa, 0x2b, 0x00}, [4]byte{}, nil))
	require.NoError(t, err)
	require.Equal(t, []byte{0xde, 0xad, 0xbe, 0xef, 0xde, 0xca, 0xfb, 0xad}, got)
	got, err = gateway.Query(t.Context(), NewOffchainLookup(sender, []string{server.URL + "/gateway/{sender}.json"}, []byte{0xd5, 0xfa, 0x2b, 0x00}, [4]byte{}, nil))
	require.NoError(t, err)
	require.Len(t, got, 8)

	require.Equal(t, []string{
		"GET /gateway/0xaabbccddeeaabbccddeeaabbccddeeaabbccddee/0xd5fa2b00.json  ",
		`POST /gateway/0xaabbccddeeaabbccddeeaabbccddeeaabbccddee.json application/json {"data":"0xd5fa2b00","sender":"0xaabbccddeeaabbccddeeaabbccddeeaabbccddee"}`,
	}, requests)
}

func TestHTTPGatewayStatusHandling(t *testing.T) {
	sender := types.MustNewAddressFromHex("0xaabbCCDdeeaABBcCddeeaABbCCDdEeAabBccDDee")
	var hits []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits = append(hits, r.URL.Path)
		switch r.URL.Path {
		case "/500":
			w.WriteHeader(http.StatusInternalServerError)
		case "/503":
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(`{"message":"busy"}`))
		case "/404":
			w.Header().Set("Content-Type", "application/json; charset=UTF-8")
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"message":"Gateway address not supported."}`))
		case "/400html":
			w.Header().Set("Content-Type", "text/html")
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"message":"not to be parsed"}`))
		case "/302":
			http.Redirect(w, r, "/ok", http.StatusFound)
		case "/304":
			w.WriteHeader(http.StatusNotModified)
		default:
			_, _ = w.Write([]byte(`{"data":"0x01"}`))
		}
	}))
	defer server.Close()
	gateway := NewHTTPGateway(server.Client())

	got, err := gateway.Query(t.Context(), NewOffchainLookup(sender, []string{server.URL + "/500", server.URL + "/503", server.URL + "/304", server.URL + "/ok"}, nil, [4]byte{}, nil))
	require.NoError(t, err)
	require.Equal(t, []byte{0x01}, got)
	require.Equal(t, []string{"/500", "/503", "/304", "/ok"}, hits)

	hits = nil
	got, err = gateway.Query(t.Context(), NewOffchainLookup(sender, []string{server.URL + "/500", server.URL + "/404", server.URL + "/ok"}, nil, [4]byte{}, nil))
	require.ErrorIs(t, err, ErrGatewayRejected)
	require.EqualError(t, err, "eip3668: gateway rejected the request: "+server.URL+"/404 answered 404: Gateway address not supported.")
	rejected, ok := errors.AsType[*StatusError](err)
	require.True(t, ok)
	require.Equal(t, NewStatusError(server.URL+"/404", 404, "Gateway address not supported."), rejected)
	require.Nil(t, got)
	require.Equal(t, []string{"/500", "/404"}, hits)

	_, err = gateway.Query(t.Context(), NewOffchainLookup(sender, []string{server.URL + "/400html", server.URL + "/ok"}, nil, [4]byte{}, nil))
	require.ErrorIs(t, err, ErrGatewayRejected)
	require.EqualError(t, err, "eip3668: gateway rejected the request: "+server.URL+"/400html answered 400")

	got, err = gateway.Query(t.Context(), NewOffchainLookup(sender, []string{server.URL + "/302"}, nil, [4]byte{}, nil))
	require.NoError(t, err)
	require.Equal(t, []byte{0x01}, got)

	_, err = gateway.Query(t.Context(), NewOffchainLookup(sender, []string{server.URL + "/500", server.URL + "/503"}, nil, [4]byte{}, nil))
	require.ErrorIs(t, err, ErrGatewayUnavailable)
	require.ErrorContains(t, err, "/500 answered 500")
	require.ErrorContains(t, err, "/503 answered 503")
	unavailable, ok := errors.AsType[*StatusError](err)
	require.True(t, ok)
	require.Equal(t, NewStatusError(server.URL+"/500", 500, ""), unavailable)

	_, err = gateway.Query(t.Context(), NewOffchainLookup(sender, []string{server.URL + "/503"}, nil, [4]byte{}, nil))
	require.ErrorIs(t, err, ErrGatewayUnavailable)
	require.ErrorContains(t, err, "/503 answered 503: busy")
	busy, ok := errors.AsType[*StatusError](err)
	require.True(t, ok)
	require.Equal(t, NewStatusError(server.URL+"/503", 503, "busy"), busy)
}

func TestHTTPGatewaySkipsWhatItCannotFetch(t *testing.T) {
	sender := types.MustNewAddressFromHex("0xaabbCCDdeeaABBcCddeeaABbCCDdEeAabBccDDee")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"data":"0x02"}`))
	}))
	defer server.Close()
	closed := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	closed.Close()
	gateway := NewHTTPGateway(server.Client())

	got, err := gateway.Query(t.Context(), NewOffchainLookup(sender, []string{"ipfs://bafy/{data}", "://bad", closed.URL + "/{data}", server.URL + "/{data}"}, nil, [4]byte{}, nil))
	require.NoError(t, err)
	require.Equal(t, []byte{0x02}, got)

	_, err = gateway.Query(t.Context(), NewOffchainLookup(sender, []string{"ipfs://bafy/{data}", closed.URL}, nil, [4]byte{}, nil))
	require.ErrorIs(t, err, ErrGatewayUnavailable)
	require.ErrorContains(t, err, "ipfs://bafy/{data}: not an HTTP(S) URL")

	_, err = gateway.Query(t.Context(), NewOffchainLookup(sender, nil, nil, [4]byte{}, nil))
	require.ErrorIs(t, err, ErrGatewayUnavailable)
	require.ErrorContains(t, err, "no urls and no fallback")
	got, err = NewHTTPGateway(server.Client(), server.URL+"/{sender}").Query(t.Context(), NewOffchainLookup(sender, []string{}, nil, [4]byte{}, nil))
	require.NoError(t, err)
	require.Equal(t, []byte{0x02}, got)
	got, err = NewHTTPGateway(server.Client(), "ipfs://unused").Query(t.Context(), NewOffchainLookup(sender, []string{server.URL}, nil, [4]byte{}, nil))
	require.NoError(t, err)
	require.Equal(t, []byte{0x02}, got)

	_, err = gateway.Query(t.Context(), nil)
	require.EqualError(t, err, "eip3668: query: lookup or sender is nil")
	_, err = gateway.Query(t.Context(), NewOffchainLookup(nil, []string{server.URL}, nil, [4]byte{}, nil))
	require.EqualError(t, err, "eip3668: query: lookup or sender is nil")
	require.Equal(t, http.DefaultClient, NewHTTPGateway(nil).client)
}

func TestHTTPGatewayRejectsMalformedAnswers(t *testing.T) {
	sender := types.MustNewAddressFromHex("0xaabbCCDdeeaABBcCddeeaABbCCDdEeAabBccDDee")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/huge" {
			_, _ = w.Write([]byte(`{"data":"0x` + strings.Repeat("00", maxGatewayResponse/2) + `"}`))
			return
		}
		_, _ = w.Write([]byte(r.URL.Query().Get("body")))
	}))
	defer server.Close()
	gateway := NewHTTPGateway(server.Client())

	for _, target := range []string{
		server.URL + "/?body=",
		server.URL + "/?body=" + url.QueryEscape("null"),
		server.URL + "/?body=" + url.QueryEscape("[]"),
		server.URL + "/?body=" + url.QueryEscape(`{}`),
		server.URL + "/?body=" + url.QueryEscape(`{"data":null}`),
		server.URL + "/?body=" + url.QueryEscape(`{"data":1}`),
		server.URL + "/?body=" + url.QueryEscape(`{"data":"deadbeef"}`),
		server.URL + "/?body=" + url.QueryEscape(`{"data":"0xabc"}`),
		server.URL + "/?body=" + url.QueryEscape(`{"data":"0xzz"}`),
		server.URL + "/?body=" + url.QueryEscape(`{"result":"0x00"}`),
		server.URL + "/huge",
	} {
		got, err := gateway.Query(t.Context(), NewOffchainLookup(sender, []string{target, server.URL + "/?body=" + url.QueryEscape(`{"data":"0x01"}`)}, nil, [4]byte{}, nil))
		require.ErrorIs(t, err, ErrInvalidGatewayResponse, target)
		require.Nil(t, got)
	}

	got, err := gateway.Query(t.Context(), NewOffchainLookup(sender, []string{server.URL + "/?body=" + url.QueryEscape(`{"data":"0x"}`)}, nil, [4]byte{}, nil))
	require.NoError(t, err)
	require.Empty(t, got)
}

func TestHTTPGatewayStopsOnCancel(t *testing.T) {
	sender := types.MustNewAddressFromHex("0xaabbCCDdeeaABBcCddeeaABbCCDdEeAabBccDDee")
	ctx, cancel := context.WithCancel(t.Context())
	release := make(chan struct{})
	var hits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		cancel()
		<-release
	}))
	defer server.Close()
	defer close(release)

	got, err := NewHTTPGateway(server.Client()).Query(ctx, NewOffchainLookup(sender, []string{server.URL, server.URL}, nil, [4]byte{}, nil))
	require.ErrorIs(t, err, context.Canceled)
	require.Nil(t, got)
	require.Equal(t, int32(1), hits.Load())
}
