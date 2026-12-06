package universalresolver

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip3668"
	eip3668mocks "github.com/ninja-protocol-labs/go-evmkit/standards/eip3668/mocks"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestBatchQueryEncoding(t *testing.T) {
	resolver := types.MustNewAddressFromHex("0x231b0Ee14048e9dCcD1d247744d114a4EB5E8E63")
	vitalik := types.MustNewAddressFromHex("0xd8dA6BF26964aF9D7eEd9e03E53415D37aA96045")
	requests := []*BatchRequest{
		NewBatchRequest(resolver, []string{"https://a.example/{sender}/{data}.json", "https://b.example"}, []byte{0x3b, 0x3b, 0x57, 0xde}),
		NewBatchRequest(vitalik, []string{}, []byte{}),
	}

	calldata, err := EncodeBatchQuery(requests)
	require.NoError(t, err)
	require.Equal(t, "0xa780bab600000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000004000000000000000000000000000000000000000000000000000000000000001e0000000000000000000000000231b0ee14048e9dccd1d247744d114a4eb5e8e63000000000000000000000000000000000000000000000000000000000000006000000000000000000000000000000000000000000000000000000000000001600000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000004000000000000000000000000000000000000000000000000000000000000000a0000000000000000000000000000000000000000000000000000000000000002668747470733a2f2f612e6578616d706c652f7b73656e6465727d2f7b646174617d2e6a736f6e0000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000001168747470733a2f2f622e6578616d706c6500000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000043b3b57de00000000000000000000000000000000000000000000000000000000000000000000000000000000d8da6bf26964af9d7eed9e03e53415d37aa960450000000000000000000000000000000000000000000000000000000000000060000000000000000000000000000000000000000000000000000000000000008000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(calldata))
	require.Equal(t, "0xa780bab6", encoding.Hex.EncodePrefixed(calldata[:4]))

	decoded, err := DecodeBatchQuery(calldata)
	require.NoError(t, err)
	require.Len(t, decoded, 2)
	require.Equal(t, resolver.String(), decoded[0].Sender.String())
	require.Equal(t, requests[0].URLs, decoded[0].URLs)
	require.Equal(t, requests[0].Data, decoded[0].Data)
	require.Equal(t, vitalik.String(), decoded[1].Sender.String())
	require.Empty(t, decoded[1].URLs)
	require.Empty(t, decoded[1].Data)

	empty, err := EncodeBatchQuery(nil)
	require.NoError(t, err)
	none, err := DecodeBatchQuery(empty)
	require.NoError(t, err)
	require.Empty(t, none)
}

func TestBatchQueryEncodingRejects(t *testing.T) {
	_, err := EncodeBatchQuery([]*BatchRequest{nil})
	require.EqualError(t, err, "universalresolver: encodeBatchQuery: requests[0] or its sender is nil")
	_, err = EncodeBatchQuery([]*BatchRequest{NewBatchRequest(types.MustNewAddressFromHex("0xd8dA6BF26964aF9D7eEd9e03E53415D37aA96045"), nil, nil), NewBatchRequest(nil, nil, nil)})
	require.EqualError(t, err, "universalresolver: encodeBatchQuery: requests[1] or its sender is nil")

	_, err = DecodeBatchQuery([]byte{0xa7, 0x80, 0xba})
	require.ErrorContains(t, err, "universalresolver: decodeBatchQuery: ")
	wrongSelector, err := EncodeResolve([]byte{0}, []byte{1})
	require.NoError(t, err)
	_, err = DecodeBatchQuery(wrongSelector)
	require.ErrorContains(t, err, "universalresolver: decodeBatchQuery: ")
	_, err = DecodeBatchQuery([]byte{0xa7, 0x80, 0xba, 0xb6, 0x01})
	require.ErrorContains(t, err, "universalresolver: decodeBatchQuery: ")
}

func TestBatchResponseEncoding(t *testing.T) {
	answer, err := encoding.Hex.Decode("0x0000000000000000000000001111111111111111111111111111111111111111")
	require.NoError(t, err)

	data, err := EncodeBatchResponse([]bool{false, true}, [][]byte{answer, {0x01, 0x80, 0x01, 0x52}})
	require.NoError(t, err)
	require.Equal(t, "0x000000000000000000000000000000000000000000000000000000000000004000000000000000000000000000000000000000000000000000000000000000a00000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000010000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000004000000000000000000000000000000000000000000000000000000000000000800000000000000000000000000000000000000000000000000000000000000020000000000000000000000000111111111111111111111111111111111111111100000000000000000000000000000000000000000000000000000000000000040180015200000000000000000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(data))

	failures, responses, err := DecodeBatchResponse(data)
	require.NoError(t, err)
	require.Equal(t, []bool{false, true}, failures)
	require.Equal(t, [][]byte{answer, {0x01, 0x80, 0x01, 0x52}}, responses)

	_, err = EncodeBatchResponse([]bool{true}, nil)
	require.EqualError(t, err, "universalresolver: encodeBatchResponse: 1 failures for 0 responses")

	uneven, err := abi.Pack(abi.NewTypes(abi.Slice(abi.Bool), abi.Slice(abi.Bytes)), []any{true, false}, []any{[]byte{0x01}})
	require.NoError(t, err)
	_, _, err = DecodeBatchResponse(uneven)
	require.EqualError(t, err, "universalresolver: decodeBatchResponse: 2 failures for 1 responses")

	_, _, err = DecodeBatchResponse([]byte{0x01})
	require.ErrorContains(t, err, "universalresolver: decodeBatchResponse: ")
}

func TestNewBatchGatewayDefaultsToHTTP(t *testing.T) {
	require.IsType(t, &eip3668.HTTPGateway{}, NewBatchGateway(nil).inner)
	inner := eip3668mocks.NewGateway(t)
	require.Same(t, inner, NewBatchGateway(inner).inner)
}

func TestBatchGatewayPassesOtherLookupsThrough(t *testing.T) {
	sender := types.MustNewAddressFromHex("0x231b0Ee14048e9dCcD1d247744d114a4EB5E8E63")
	lookup := eip3668.NewOffchainLookup(sender, []string{"https://ccip-v3.ens.xyz"}, []byte{0xa7, 0x80, 0xba, 0xb6}, [4]byte{}, nil)
	inner := eip3668mocks.NewGateway(t)
	inner.EXPECT().Query(mock.Anything, lookup).Return([]byte{0x01}, nil).Once()

	got, err := NewBatchGateway(inner).Query(t.Context(), lookup)
	require.NoError(t, err)
	require.Equal(t, []byte{0x01}, got)

	inner.EXPECT().Query(mock.Anything, lookup).Return(nil, eip3668.ErrGatewayUnavailable).Once()
	_, err = NewBatchGateway(inner).Query(t.Context(), lookup)
	require.ErrorIs(t, err, eip3668.ErrGatewayUnavailable)

	_, err = NewBatchGateway(inner).Query(t.Context(), nil)
	require.EqualError(t, err, "universalresolver: query: lookup or sender is nil")
	_, err = NewBatchGateway(inner).Query(t.Context(), eip3668.NewOffchainLookup(nil, []string{LocalBatchGatewayURL}, nil, [4]byte{}, nil))
	require.EqualError(t, err, "universalresolver: query: lookup or sender is nil")
}

func TestBatchGatewayAnswersLocalBatches(t *testing.T) {
	sender := types.MustNewAddressFromHex("0x231b0Ee14048e9dCcD1d247744d114a4EB5E8E63")
	var hits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		switch {
		case strings.HasSuffix(r.URL.Path, "/0x01.json"):
			_, _ = io.WriteString(w, `{"data":"0xaaaa"}`)
		case strings.HasSuffix(r.URL.Path, "/0x02.json"):
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusNotFound)
			_, _ = io.WriteString(w, `{"message":"no such record"}`)
		case strings.HasSuffix(r.URL.Path, "/0x03.json"):
			_, _ = io.WriteString(w, `{"nope":1}`)
		default:
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadGateway)
			_, _ = io.WriteString(w, `{"message":"upstream down"}`)
		}
	}))
	defer server.Close()
	template := server.URL + "/{sender}/{data}.json"

	nested, err := EncodeBatchQuery([]*BatchRequest{NewBatchRequest(sender, []string{template}, []byte{0x01})})
	require.NoError(t, err)
	query, err := EncodeBatchQuery([]*BatchRequest{
		NewBatchRequest(sender, []string{template}, []byte{0x01}),
		NewBatchRequest(sender, []string{template}, []byte{0x02}),
		NewBatchRequest(sender, []string{template}, []byte{0x03}),
		NewBatchRequest(sender, []string{server.URL + "/down"}, []byte{0x04}),
		NewBatchRequest(sender, []string{"https://ccip-v3.ens.xyz", LocalBatchGatewayURL}, nested),
	})
	require.NoError(t, err)

	gateway := NewBatchGateway(eip3668.NewHTTPGateway(server.Client()))
	answer, err := gateway.Query(t.Context(), eip3668.NewOffchainLookup(sender, []string{"https://ccip-v3.ens.xyz", LocalBatchGatewayURL}, query, [4]byte{}, nil))
	require.NoError(t, err)
	require.Equal(t, int32(5), hits.Load())

	failures, responses, err := DecodeBatchResponse(answer)
	require.NoError(t, err)
	require.Equal(t, []bool{false, true, true, true, false}, failures)
	require.Equal(t, []byte{0xaa, 0xaa}, responses[0])

	httpErr, ok := errors.AsType[*HTTPError](DecodeError(responses[1]))
	require.True(t, ok)
	require.Equal(t, NewHTTPError(404, "no such record"), httpErr)

	reason, err := abi.DecodeRevert(responses[2])
	require.NoError(t, err)
	require.Equal(t, "eip3668: invalid gateway response: "+template+": body is not {\"data\": \"0x...\"}", reason)

	down, ok := errors.AsType[*HTTPError](DecodeError(responses[3]))
	require.True(t, ok)
	require.Equal(t, NewHTTPError(502, "upstream down"), down)

	innerFailures, innerResponses, err := DecodeBatchResponse(responses[4])
	require.NoError(t, err)
	require.Equal(t, []bool{false}, innerFailures)
	require.Equal(t, [][]byte{{0xaa, 0xaa}}, innerResponses)
}

func TestBatchGatewayEncodesTransportFailuresAsErrorString(t *testing.T) {
	sender := types.MustNewAddressFromHex("0x231b0Ee14048e9dCcD1d247744d114a4EB5E8E63")
	query, err := EncodeBatchQuery([]*BatchRequest{NewBatchRequest(sender, []string{"ipfs://bafy/{data}"}, []byte{0x01})})
	require.NoError(t, err)

	answer, err := NewBatchGateway(nil).Query(t.Context(), eip3668.NewOffchainLookup(sender, []string{LocalBatchGatewayURL}, query, [4]byte{}, nil))
	require.NoError(t, err)
	failures, responses, err := DecodeBatchResponse(answer)
	require.NoError(t, err)
	require.Equal(t, []bool{true}, failures)
	require.Equal(t, "0x08c379a0", encoding.Hex.EncodePrefixed(responses[0][:4]))
	reason, err := abi.DecodeRevert(responses[0])
	require.NoError(t, err)
	require.Equal(t, "eip3668: no gateway answered: ipfs://bafy/{data}: not an HTTP(S) URL", reason)
}

func TestBatchGatewayRejectsInvalidQueries(t *testing.T) {
	sender := types.MustNewAddressFromHex("0x231b0Ee14048e9dCcD1d247744d114a4EB5E8E63")
	inner := eip3668mocks.NewGateway(t)

	_, err := NewBatchGateway(inner).Query(t.Context(), eip3668.NewOffchainLookup(sender, []string{LocalBatchGatewayURL}, []byte{0x90, 0x61, 0xb9, 0x23}, [4]byte{}, nil))
	require.ErrorIs(t, err, ErrInvalidBatchQuery)
	_, err = NewBatchGateway(inner).Query(t.Context(), eip3668.NewOffchainLookup(sender, []string{LocalBatchGatewayURL}, nil, [4]byte{}, nil))
	require.ErrorIs(t, err, ErrInvalidBatchQuery)
}

func TestBatchGatewayCapsConcurrency(t *testing.T) {
	sender := types.MustNewAddressFromHex("0x231b0Ee14048e9dCcD1d247744d114a4EB5E8E63")
	requests := make([]*BatchRequest, 20)
	for i := range requests {
		requests[i] = NewBatchRequest(sender, []string{"https://gateway.example"}, []byte{byte(i)})
	}
	query, err := EncodeBatchQuery(requests)
	require.NoError(t, err)

	var inFlight, peak atomic.Int32
	inner := eip3668mocks.NewGateway(t)
	inner.EXPECT().Query(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, lookup *eip3668.OffchainLookup) ([]byte, error) {
		now := inFlight.Add(1)
		for {
			old := peak.Load()
			if now <= old || peak.CompareAndSwap(old, now) {
				break
			}
		}
		time.Sleep(20 * time.Millisecond)
		inFlight.Add(-1)
		return lookup.CallData, nil
	}).Times(20)

	answer, err := NewBatchGateway(inner).Query(t.Context(), eip3668.NewOffchainLookup(sender, []string{LocalBatchGatewayURL}, query, [4]byte{}, nil))
	require.NoError(t, err)
	require.LessOrEqual(t, peak.Load(), int32(maxConcurrentRequests))
	require.Greater(t, peak.Load(), int32(1))

	failures, responses, err := DecodeBatchResponse(answer)
	require.NoError(t, err)
	require.Len(t, failures, 20)
	for i := range responses {
		require.False(t, failures[i])
		require.Equal(t, []byte{byte(i)}, responses[i])
	}
}

func TestBatchGatewayCapsNestedAndConcurrentBatchesTogether(t *testing.T) {
	sender := types.MustNewAddressFromHex("0x231b0Ee14048e9dCcD1d247744d114a4EB5E8E63")
	leaves := make([]*BatchRequest, 10)
	for i := range leaves {
		leaves[i] = NewBatchRequest(sender, []string{"https://gateway.example"}, []byte{byte(i)})
	}
	inner, err := EncodeBatchQuery(leaves)
	require.NoError(t, err)
	query, err := EncodeBatchQuery([]*BatchRequest{
		NewBatchRequest(sender, []string{LocalBatchGatewayURL}, inner),
		NewBatchRequest(sender, []string{LocalBatchGatewayURL}, inner),
	})
	require.NoError(t, err)

	var inFlight, peak atomic.Int32
	leaf := eip3668mocks.NewGateway(t)
	leaf.EXPECT().Query(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, lookup *eip3668.OffchainLookup) ([]byte, error) {
		now := inFlight.Add(1)
		for {
			old := peak.Load()
			if now <= old || peak.CompareAndSwap(old, now) {
				break
			}
		}
		time.Sleep(20 * time.Millisecond)
		inFlight.Add(-1)
		return lookup.CallData, nil
	}).Times(40)

	gateway := NewBatchGateway(leaf)
	answers := make(chan []byte, 2)
	errs := make(chan error, 2)
	for range 2 {
		go func() {
			answer, err := gateway.Query(t.Context(), eip3668.NewOffchainLookup(sender, []string{LocalBatchGatewayURL}, query, [4]byte{}, nil))
			answers <- answer
			errs <- err
		}()
	}
	for range 2 {
		require.NoError(t, <-errs)
		failures, responses, err := DecodeBatchResponse(<-answers)
		require.NoError(t, err)
		require.Equal(t, []bool{false, false}, failures)
		for _, response := range responses {
			nestedFailures, nestedResponses, err := DecodeBatchResponse(response)
			require.NoError(t, err)
			require.Len(t, nestedFailures, 10)
			for i := range nestedResponses {
				require.False(t, nestedFailures[i])
				require.Equal(t, []byte{byte(i)}, nestedResponses[i])
			}
		}
	}
	require.LessOrEqual(t, peak.Load(), int32(maxConcurrentRequests))
	require.Greater(t, peak.Load(), int32(1))
}

func TestBatchGatewaySharedAcrossGoroutinesKeepsEveryAnswerInPlace(t *testing.T) {
	sender := types.MustNewAddressFromHex("0x231b0Ee14048e9dCcD1d247744d114a4EB5E8E63")
	inner := eip3668mocks.NewGateway(t)
	inner.EXPECT().Query(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, lookup *eip3668.OffchainLookup) ([]byte, error) {
		time.Sleep(time.Millisecond)
		switch lookup.CallData[1] % 3 {
		case 1:
			return nil, fmt.Errorf("%w: %w", eip3668.ErrGatewayUnavailable, eip3668.NewStatusError(lookup.URLs[0], 503, fmt.Sprintf("busy %d/%d", lookup.CallData[0], lookup.CallData[1])))
		case 2:
			return nil, fmt.Errorf("boom %d/%d", lookup.CallData[0], lookup.CallData[1])
		}
		return lookup.CallData, nil
	}).Times(16 * 16)

	gateway := NewBatchGateway(inner)
	var wg sync.WaitGroup
	for caller := range 16 {
		wg.Go(func() {
			leaves := make([]*BatchRequest, 4)
			for i := range leaves {
				leaves[i] = NewBatchRequest(sender, []string{"https://gateway.example"}, []byte{byte(caller), byte(12 + i)})
			}
			nested, err := EncodeBatchQuery(leaves)
			if !assert.NoError(t, err) {
				return
			}
			requests := make([]*BatchRequest, 13)
			for i := range 12 {
				requests[i] = NewBatchRequest(sender, []string{"https://gateway.example"}, []byte{byte(caller), byte(i)})
			}
			requests[12] = NewBatchRequest(sender, []string{LocalBatchGatewayURL}, nested)
			query, err := EncodeBatchQuery(requests)
			if !assert.NoError(t, err) {
				return
			}

			answer, err := gateway.Query(t.Context(), eip3668.NewOffchainLookup(sender, []string{LocalBatchGatewayURL}, query, [4]byte{}, nil))
			if !assert.NoError(t, err) {
				return
			}
			failures, responses, err := DecodeBatchResponse(answer)
			if !assert.NoError(t, err) || !assert.Len(t, failures, 13) {
				return
			}
			nestedFailures, nestedResponses, err := DecodeBatchResponse(responses[12])
			if !assert.NoError(t, err) || !assert.Len(t, nestedFailures, 4) {
				return
			}
			assert.False(t, failures[12])
			failures = append(failures[:12], nestedFailures...)
			responses = append(responses[:12], nestedResponses...)
			for i := range 16 {
				switch i % 3 {
				case 0:
					assert.False(t, failures[i])
					assert.Equal(t, []byte{byte(caller), byte(i)}, responses[i])
				case 1:
					assert.True(t, failures[i])
					want, err := EncodeHTTPError(503, fmt.Sprintf("busy %d/%d", caller, i))
					assert.NoError(t, err)
					assert.Equal(t, want, responses[i])
				case 2:
					assert.True(t, failures[i])
					reason, err := abi.DecodeRevert(responses[i])
					assert.NoError(t, err)
					assert.Equal(t, fmt.Sprintf("boom %d/%d", caller, i), reason)
				}
			}
		})
	}
	wg.Wait()
}

func TestBatchGatewayDefaultLimits(t *testing.T) {
	gateway := NewBatchGateway(eip3668mocks.NewGateway(t))
	require.Equal(t, int64(256), gateway.maxRequests)
	require.Equal(t, 4, gateway.maxDepth)
	require.Equal(t, 8, cap(gateway.slots))
}

func TestBatchGatewayCapsRequestsPerLookup(t *testing.T) {
	sender := types.MustNewAddressFromHex("0x231b0Ee14048e9dCcD1d247744d114a4EB5E8E63")
	five := make([]*BatchRequest, 5)
	for i := range five {
		five[i] = NewBatchRequest(sender, []string{"https://gateway.example"}, []byte{byte(i)})
	}
	atLimit, err := EncodeBatchQuery(five)
	require.NoError(t, err)
	overLimit, err := EncodeBatchQuery(append(five, NewBatchRequest(sender, []string{"https://gateway.example"}, []byte{0x05})))
	require.NoError(t, err)
	inner := eip3668mocks.NewGateway(t)
	inner.EXPECT().Query(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, lookup *eip3668.OffchainLookup) ([]byte, error) {
		return lookup.CallData, nil
	}).Times(5)
	gateway := NewBatchGateway(inner)
	gateway.maxRequests = 5

	_, err = gateway.Query(t.Context(), eip3668.NewOffchainLookup(sender, []string{LocalBatchGatewayURL}, overLimit, [4]byte{}, nil))
	require.ErrorIs(t, err, ErrBatchLimitExceeded)
	require.EqualError(t, err, "universalresolver: batch gateway limit exceeded: more than 5 requests in one lookup")

	answer, err := gateway.Query(t.Context(), eip3668.NewOffchainLookup(sender, []string{LocalBatchGatewayURL}, atLimit, [4]byte{}, nil))
	require.NoError(t, err)
	failures, responses, err := DecodeBatchResponse(answer)
	require.NoError(t, err)
	require.Equal(t, []bool{false, false, false, false, false}, failures)
	require.Equal(t, [][]byte{{0x00}, {0x01}, {0x02}, {0x03}, {0x04}}, responses)
}

func TestBatchGatewayNestedBatchesShareTheRequestBudget(t *testing.T) {
	sender := types.MustNewAddressFromHex("0x231b0Ee14048e9dCcD1d247744d114a4EB5E8E63")
	nested, err := EncodeBatchQuery([]*BatchRequest{
		NewBatchRequest(sender, []string{"https://gateway.example"}, []byte{0x01}),
		NewBatchRequest(sender, []string{"https://gateway.example"}, []byte{0x02}),
		NewBatchRequest(sender, []string{"https://gateway.example"}, []byte{0x03}),
	})
	require.NoError(t, err)
	query, err := EncodeBatchQuery([]*BatchRequest{
		NewBatchRequest(sender, []string{LocalBatchGatewayURL}, nested),
		NewBatchRequest(sender, []string{LocalBatchGatewayURL}, nested),
	})
	require.NoError(t, err)
	inner := eip3668mocks.NewGateway(t)
	inner.EXPECT().Query(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, lookup *eip3668.OffchainLookup) ([]byte, error) {
		return lookup.CallData, nil
	}).Times(3)
	gateway := NewBatchGateway(inner)
	gateway.maxRequests = 7

	answer, err := gateway.Query(t.Context(), eip3668.NewOffchainLookup(sender, []string{LocalBatchGatewayURL}, query, [4]byte{}, nil))
	require.NoError(t, err)
	failures, responses, err := DecodeBatchResponse(answer)
	require.NoError(t, err)
	require.Len(t, failures, 2)
	require.NotEqual(t, failures[0], failures[1])
	for i := range failures {
		if failures[i] {
			reason, err := abi.DecodeRevert(responses[i])
			require.NoError(t, err)
			require.Equal(t, "universalresolver: batch gateway limit exceeded: more than 7 requests in one lookup", reason)
			continue
		}
		nestedFailures, nestedResponses, err := DecodeBatchResponse(responses[i])
		require.NoError(t, err)
		require.Equal(t, []bool{false, false, false}, nestedFailures)
		require.Equal(t, [][]byte{{0x01}, {0x02}, {0x03}}, nestedResponses)
	}

	gateway.maxRequests = 8
	inner.EXPECT().Query(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, lookup *eip3668.OffchainLookup) ([]byte, error) {
		return lookup.CallData, nil
	}).Times(6)
	answer, err = gateway.Query(t.Context(), eip3668.NewOffchainLookup(sender, []string{LocalBatchGatewayURL}, query, [4]byte{}, nil))
	require.NoError(t, err)
	failures, _, err = DecodeBatchResponse(answer)
	require.NoError(t, err)
	require.Equal(t, []bool{false, false}, failures)
}

func TestBatchGatewayCapsNestingDepth(t *testing.T) {
	sender := types.MustNewAddressFromHex("0x231b0Ee14048e9dCcD1d247744d114a4EB5E8E63")
	leaf, err := EncodeBatchQuery([]*BatchRequest{NewBatchRequest(sender, []string{"https://gateway.example"}, []byte{0x01})})
	require.NoError(t, err)
	depthTwo, err := EncodeBatchQuery([]*BatchRequest{NewBatchRequest(sender, []string{LocalBatchGatewayURL}, leaf)})
	require.NoError(t, err)
	depthThree, err := EncodeBatchQuery([]*BatchRequest{NewBatchRequest(sender, []string{LocalBatchGatewayURL}, depthTwo)})
	require.NoError(t, err)
	inner := eip3668mocks.NewGateway(t)
	inner.EXPECT().Query(mock.Anything, mock.Anything).Return([]byte{0xaa}, nil).Once()
	gateway := NewBatchGateway(inner)
	gateway.maxDepth = 2

	answer, err := gateway.Query(t.Context(), eip3668.NewOffchainLookup(sender, []string{LocalBatchGatewayURL}, depthTwo, [4]byte{}, nil))
	require.NoError(t, err)
	failures, responses, err := DecodeBatchResponse(answer)
	require.NoError(t, err)
	require.Equal(t, []bool{false}, failures)
	innerFailures, innerResponses, err := DecodeBatchResponse(responses[0])
	require.NoError(t, err)
	require.Equal(t, []bool{false}, innerFailures)
	require.Equal(t, [][]byte{{0xaa}}, innerResponses)

	answer, err = gateway.Query(t.Context(), eip3668.NewOffchainLookup(sender, []string{LocalBatchGatewayURL}, depthThree, [4]byte{}, nil))
	require.NoError(t, err)
	failures, responses, err = DecodeBatchResponse(answer)
	require.NoError(t, err)
	require.Equal(t, []bool{false}, failures)
	innerFailures, innerResponses, err = DecodeBatchResponse(responses[0])
	require.NoError(t, err)
	require.Equal(t, []bool{true}, innerFailures)
	reason, err := abi.DecodeRevert(innerResponses[0])
	require.NoError(t, err)
	require.Equal(t, "universalresolver: batch gateway limit exceeded: batches nest deeper than 2", reason)
}

func TestBatchGatewayStartsNothingOnACanceledContext(t *testing.T) {
	sender := types.MustNewAddressFromHex("0x231b0Ee14048e9dCcD1d247744d114a4EB5E8E63")
	query, err := EncodeBatchQuery([]*BatchRequest{NewBatchRequest(sender, []string{"https://gateway.example"}, []byte{0x01})})
	require.NoError(t, err)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	answer, err := NewBatchGateway(eip3668mocks.NewGateway(t)).Query(ctx, eip3668.NewOffchainLookup(sender, []string{LocalBatchGatewayURL}, query, [4]byte{}, nil))
	require.ErrorIs(t, err, context.Canceled)
	require.EqualError(t, err, "universalresolver: query: context canceled")
	require.Nil(t, answer)
}

func TestBatchGatewayStopsOnCancel(t *testing.T) {
	sender := types.MustNewAddressFromHex("0x231b0Ee14048e9dCcD1d247744d114a4EB5E8E63")
	requests := make([]*BatchRequest, 40)
	for i := range requests {
		requests[i] = NewBatchRequest(sender, []string{"https://gateway.example"}, []byte{byte(i)})
	}
	query, err := EncodeBatchQuery(requests)
	require.NoError(t, err)
	ctx, cancel := context.WithCancel(t.Context())
	var calls atomic.Int32
	inner := eip3668mocks.NewGateway(t)
	inner.EXPECT().Query(mock.Anything, mock.Anything).RunAndReturn(func(ctx context.Context, _ *eip3668.OffchainLookup) ([]byte, error) {
		calls.Add(1)
		cancel()
		time.Sleep(10 * time.Millisecond)
		return nil, ctx.Err()
	}).Maybe()

	answer, err := NewBatchGateway(inner).Query(ctx, eip3668.NewOffchainLookup(sender, []string{LocalBatchGatewayURL}, query, [4]byte{}, nil))
	require.ErrorIs(t, err, context.Canceled)
	require.EqualError(t, err, "universalresolver: query: context canceled")
	require.Nil(t, answer)
	require.GreaterOrEqual(t, calls.Load(), int32(1))
	require.LessOrEqual(t, calls.Load(), int32(maxConcurrentRequests))
}
