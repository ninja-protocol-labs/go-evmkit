package eip3668

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/rpc/mocks"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestCallWithoutLookupIsAPlainCall(t *testing.T) {
	contract := types.MustNewAddressFromHex("0xC1735677a60884ABbCF72295E88d47764BeDa282")
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		require.Equal(t, rpc.MethodETHCall, e.Method)
		require.Equal(t, "0x3b3b57de", e.Params.([]any)[0].(map[string]any)["data"])
		*e.Result.(*string) = "0x01"
		return nil
	}).Once()

	var client IEIP3668 = New(c)
	result, err := client.Call(t.Context(), nil, NewCallRequest(contract, []byte{0x3b, 0x3b, 0x57, 0xde}))
	require.NoError(t, err)
	require.Equal(t, &CallResult{Return: []byte{0x01}, Calldata: []byte{0x3b, 0x3b, 0x57, 0xde}, Lookups: 0}, result)
}

func TestCallFollowsLookupsThroughTheGateway(t *testing.T) {
	contract := types.MustNewAddressFromHex("0xC1735677a60884ABbCF72295E88d47764BeDa282")
	var gatewayHits []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gatewayHits = append(gatewayHits, r.Method+" "+r.URL.Path)
		if r.URL.Path == "/first/0xc1735677a60884abbcf72295e88d47764beda282/0xaa.json" {
			_, _ = w.Write([]byte(`{"data":"0xbb"}`))
			return
		}
		_, _ = w.Write([]byte(`{"data":"0xdd"}`))
	}))
	defer server.Close()

	first, err := EncodeOffchainLookup(NewOffchainLookup(contract, []string{server.URL + "/first/{sender}/{data}.json"}, []byte{0xaa}, [4]byte{0x11, 0x11, 0x11, 0x11}, []byte{0x01}))
	require.NoError(t, err)
	second, err := EncodeOffchainLookup(NewOffchainLookup(contract, []string{server.URL + "/second"}, []byte{0xcc}, [4]byte{0x22, 0x22, 0x22, 0x22}, []byte{0x02}))
	require.NoError(t, err)
	firstCallback, err := EncodeCallback(NewOffchainLookup(nil, nil, nil, [4]byte{0x11, 0x11, 0x11, 0x11}, []byte{0x01}), []byte{0xbb})
	require.NoError(t, err)
	secondCallback, err := EncodeCallback(NewOffchainLookup(nil, nil, nil, [4]byte{0x22, 0x22, 0x22, 0x22}, []byte{0x02}), []byte{0xdd})
	require.NoError(t, err)

	block := "0x16c5f2a"
	var calls []string
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		require.Equal(t, block, e.Params.([]any)[1])
		call := e.Params.([]any)[0].(map[string]any)
		require.Equal(t, contract.String(), call["to"])
		calls = append(calls, call["data"].(string))
		switch call["data"] {
		case "0x9061b923":
			return &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: []byte(`"` + encoding.Hex.EncodePrefixed(first) + `"`)}
		case encoding.Hex.EncodePrefixed(firstCallback):
			return &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: []byte(`"` + encoding.Hex.EncodePrefixed(second) + `"`)}
		case encoding.Hex.EncodePrefixed(secondCallback):
			*e.Result.(*string) = "0xfeed"
			return nil
		}
		t.Fatalf("unexpected calldata %v", call["data"])
		return nil
	}).Times(3)

	result, err := New(c).Call(t.Context(), bind.NewCallOptions().WithBlock(block), NewCallRequest(contract, []byte{0x90, 0x61, 0xb9, 0x23}))
	require.NoError(t, err)
	require.Equal(t, []byte{0xfe, 0xed}, result.Return)
	require.Equal(t, secondCallback, result.Calldata)
	require.Equal(t, 2, result.Lookups)
	require.Equal(t, []string{"0x9061b923", encoding.Hex.EncodePrefixed(firstCallback), encoding.Hex.EncodePrefixed(secondCallback)}, calls)
	require.Equal(t, []string{"GET /first/0xc1735677a60884abbcf72295e88d47764beda282/0xaa.json", "POST /second"}, gatewayHits)
}

func TestCallStopsAtTheLookupLimit(t *testing.T) {
	contract := types.MustNewAddressFromHex("0xC1735677a60884ABbCF72295E88d47764BeDa282")
	gatewayHits := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gatewayHits++
		_, _ = w.Write([]byte(`{"data":"0x"}`))
	}))
	defer server.Close()
	loop, err := EncodeOffchainLookup(NewOffchainLookup(contract, []string{server.URL}, nil, [4]byte{0x11, 0x11, 0x11, 0x11}, nil))
	require.NoError(t, err)

	calls := 0
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		calls++
		return &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: []byte(`"` + encoding.Hex.EncodePrefixed(loop) + `"`)}
	})

	result, err := New(c).Call(t.Context(), nil, NewCallRequest(contract, nil))
	require.ErrorIs(t, err, ErrTooManyLookups)
	require.EqualError(t, err, "eip3668: call: eip3668: too many lookups: limit 4")
	require.Nil(t, result)
	require.Equal(t, 5, calls)
	require.Equal(t, 4, gatewayHits)

	calls, gatewayHits = 0, 0
	_, err = New(c, WithMaxLookups(1)).Call(t.Context(), nil, NewCallRequest(contract, nil))
	require.EqualError(t, err, "eip3668: call: eip3668: too many lookups: limit 1")
	require.Equal(t, 2, calls)
	require.Equal(t, 1, gatewayHits)

	calls, gatewayHits = 0, 0
	_, err = New(c, WithMaxLookups(0), WithMaxLookups(-3)).Call(t.Context(), nil, NewCallRequest(contract, nil))
	require.ErrorIs(t, err, ErrTooManyLookups)
	require.Equal(t, 5, calls)
	require.Equal(t, 4, gatewayHits)
}

func TestCallRejectsLookupsFromNestedCalls(t *testing.T) {
	contract := types.MustNewAddressFromHex("0xC1735677a60884ABbCF72295E88d47764BeDa282")
	inner := types.MustNewAddressFromHex("0xaabbCCDdeeaABBcCddeeaABbCCDdEeAabBccDDee")
	bubbled, err := EncodeOffchainLookup(NewOffchainLookup(inner, []string{"http://127.0.0.1:1/never"}, nil, [4]byte{}, nil))
	require.NoError(t, err)
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{Code: 3, Message: "execution reverted", Data: []byte(`"` + encoding.Hex.EncodePrefixed(bubbled) + `"`)}).Once()

	result, err := New(c).Call(t.Context(), nil, NewCallRequest(contract, nil))
	require.ErrorIs(t, err, ErrSenderMismatch)
	require.EqualError(t, err, "eip3668: call: eip3668: OffchainLookup sender is not the called contract: 0xC1735677a60884ABbCF72295E88d47764BeDa282 called, 0xaabbCCDdeeaABBcCddeeaABbCCDdEeAabBccDDee raised it")
	require.Nil(t, result)
}

func TestCallErrors(t *testing.T) {
	contract := types.MustNewAddressFromHex("0xC1735677a60884ABbCF72295E88d47764BeDa282")

	transport := errors.New("dial tcp: connection refused")
	broken := mocks.NewClient(t)
	broken.EXPECT().Call(mock.Anything, mock.Anything).Return(transport).Once()
	result, err := New(broken).Call(t.Context(), nil, NewCallRequest(contract, nil))
	require.ErrorIs(t, err, transport)
	require.Nil(t, result)

	reverting := mocks.NewClient(t)
	reverting.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{Code: 3, Message: "execution reverted", Data: []byte(`"0x08c379a000000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000002686900000000000000000000000000000000000000000000000000000000000000"`)}).Once()
	_, err = New(reverting).Call(t.Context(), nil, NewCallRequest(contract, nil))
	var rpcErr *rpc.ResponseError
	require.ErrorAs(t, err, &rpcErr)
	require.ErrorContains(t, err, "eip3668: call: ")

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()
	lookup, err := EncodeOffchainLookup(NewOffchainLookup(contract, []string{server.URL}, nil, [4]byte{}, nil))
	require.NoError(t, err)
	rejected := mocks.NewClient(t)
	rejected.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{Code: 3, Message: "execution reverted", Data: []byte(`"` + encoding.Hex.EncodePrefixed(lookup) + `"`)}).Once()
	_, err = New(rejected, WithGateway(NewHTTPGateway(server.Client()))).Call(t.Context(), nil, NewCallRequest(contract, nil))
	require.ErrorIs(t, err, ErrGatewayRejected)
	require.ErrorContains(t, err, "eip3668: call: ")

	client := New(mocks.NewClient(t))
	for _, req := range []*CallRequest{nil, NewCallRequest(nil, []byte{0x01})} {
		_, err = client.Call(t.Context(), nil, req)
		require.ErrorIs(t, err, bind.ErrInvalidRequest)
		require.ErrorContains(t, err, "eip3668: call: ")
	}
}
