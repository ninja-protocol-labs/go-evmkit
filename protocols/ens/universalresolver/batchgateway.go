package universalresolver

import (
	"context"
	"errors"
	"fmt"
	"math"
	"slices"
	"sync"
	"sync/atomic"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip3668"
)

// LocalBatchGatewayURL is ENSIP-21's marker URL: a client that sees it answers the batch itself and ignores the other URLs.
const LocalBatchGatewayURL = "x-batch-gateway:true"

const (
	// maxConcurrentRequests caps the leaf lookups a BatchGateway runs at once, nested batches included, as ENSIP-21 asks.
	maxConcurrentRequests = 8
	// maxBatchRequests caps the requests one lookup may expand to, nested batches included.
	maxBatchRequests = 256
	// maxBatchDepth caps how deep local batches may nest inside one lookup.
	maxBatchDepth = 4
)

var (
	// ErrInvalidBatchQuery is returned when a lookup naming the local batch gateway does not carry query(Request[]) calldata.
	ErrInvalidBatchQuery = errors.New("universalresolver: invalid batch gateway query")
	// ErrBatchLimitExceeded is returned when a lookup's batches hold more requests or nest deeper than a BatchGateway allows.
	ErrBatchLimitExceeded = errors.New("universalresolver: batch gateway limit exceeded")
)

// BatchRequest is IBatchGateway.Request: one OffchainLookup's sender, urls and callData.
type BatchRequest struct {
	Sender *types.Address
	URLs   []string
	Data   []byte
}

func NewBatchRequest(sender *types.Address, urls []string, data []byte) *BatchRequest {
	return &BatchRequest{
		Sender: sender,
		URLs:   urls,
		Data:   data,
	}
}

// EncodeBatchQuery returns the calldata for IBatchGateway.query(requests).
func EncodeBatchQuery(requests []*BatchRequest) ([]byte, error) {
	items := make([]any, len(requests))
	for i, request := range requests {
		if request == nil || request.Sender == nil {
			return nil, fmt.Errorf("universalresolver: encodeBatchQuery: requests[%d] or its sender is nil", i)
		}
		urls := make([]any, len(request.URLs))
		for j, url := range request.URLs {
			urls[j] = url
		}
		items[i] = []any{request.Sender, urls, request.Data}
	}
	calldata, err := queryFn.EncodeCall(items)
	if err != nil {
		return nil, fmt.Errorf("universalresolver: encodeBatchQuery: %w", err)
	}
	return calldata, nil
}

// DecodeBatchQuery decodes IBatchGateway.query(requests) calldata.
func DecodeBatchQuery(calldata []byte) ([]*BatchRequest, error) {
	vals, err := queryFn.DecodeCall(calldata)
	if err != nil {
		return nil, fmt.Errorf("universalresolver: decodeBatchQuery: %w", err)
	}
	items, ok := vals[0].([]any)
	if !ok {
		return nil, fmt.Errorf("universalresolver: decodeBatchQuery: unexpected decoded type for requests: %T", vals[0])
	}
	requests := make([]*BatchRequest, len(items))
	for i, item := range items {
		fields, ok := item.([]any)
		if !ok || len(fields) != 3 {
			return nil, fmt.Errorf("universalresolver: decodeBatchQuery: unexpected decoded type for requests[%d]: %T", i, item)
		}
		sender, ok := fields[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("universalresolver: decodeBatchQuery: unexpected decoded type for requests[%d].sender: %T", i, fields[0])
		}
		rawURLs, ok := fields[1].([]any)
		if !ok {
			return nil, fmt.Errorf("universalresolver: decodeBatchQuery: unexpected decoded type for requests[%d].urls: %T", i, fields[1])
		}
		urls := make([]string, len(rawURLs))
		for j, raw := range rawURLs {
			if urls[j], ok = raw.(string); !ok {
				return nil, fmt.Errorf("universalresolver: decodeBatchQuery: unexpected decoded type for requests[%d].urls[%d]: %T", i, j, raw)
			}
		}
		data, ok := fields[2].([]byte)
		if !ok {
			return nil, fmt.Errorf("universalresolver: decodeBatchQuery: unexpected decoded type for requests[%d].data: %T", i, fields[2])
		}
		requests[i] = NewBatchRequest(sender, urls, data)
	}
	return requests, nil
}

// EncodeBatchResponse returns query's ABI-encoded (failures, responses), the body a batch gateway answers with.
func EncodeBatchResponse(failures []bool, responses [][]byte) ([]byte, error) {
	if len(failures) != len(responses) {
		return nil, fmt.Errorf("universalresolver: encodeBatchResponse: %d failures for %d responses", len(failures), len(responses))
	}
	flags := make([]any, len(failures))
	for i, failure := range failures {
		flags[i] = failure
	}
	answers := make([]any, len(responses))
	for i, response := range responses {
		answers[i] = response
	}
	data, err := queryFn.EncodeReturn(flags, answers)
	if err != nil {
		return nil, fmt.Errorf("universalresolver: encodeBatchResponse: %w", err)
	}
	return data, nil
}

// DecodeBatchResponse decodes query's (failures, responses), rejecting lists of different lengths.
func DecodeBatchResponse(data []byte) ([]bool, [][]byte, error) {
	vals, err := queryFn.DecodeReturn(data)
	if err != nil {
		return nil, nil, fmt.Errorf("universalresolver: decodeBatchResponse: %w", err)
	}
	rawFailures, ok := vals[0].([]any)
	if !ok {
		return nil, nil, fmt.Errorf("universalresolver: decodeBatchResponse: unexpected decoded type for failures: %T", vals[0])
	}
	rawResponses, ok := vals[1].([]any)
	if !ok {
		return nil, nil, fmt.Errorf("universalresolver: decodeBatchResponse: unexpected decoded type for responses: %T", vals[1])
	}
	if len(rawFailures) != len(rawResponses) {
		return nil, nil, fmt.Errorf("universalresolver: decodeBatchResponse: %d failures for %d responses", len(rawFailures), len(rawResponses))
	}
	failures := make([]bool, len(rawFailures))
	responses := make([][]byte, len(rawResponses))
	for i := range rawFailures {
		if failures[i], ok = rawFailures[i].(bool); !ok {
			return nil, nil, fmt.Errorf("universalresolver: decodeBatchResponse: unexpected decoded type for failures[%d]: %T", i, rawFailures[i])
		}
		if responses[i], ok = rawResponses[i].([]byte); !ok {
			return nil, nil, fmt.Errorf("universalresolver: decodeBatchResponse: unexpected decoded type for responses[%d]: %T", i, rawResponses[i])
		}
	}
	return failures, responses, nil
}

var _ eip3668.Gateway = (*BatchGateway)(nil)

// BatchGateway is an ENSIP-21 local batch gateway: it answers lookups naming LocalBatchGatewayURL itself and passes the rest to its inner gateway.
type BatchGateway struct {
	inner       eip3668.Gateway
	slots       chan struct{}
	maxRequests int64
	maxDepth    int
}

// NewBatchGateway returns a BatchGateway fetching each request through inner (an eip3668.HTTPGateway on http.DefaultClient if nil).
func NewBatchGateway(inner eip3668.Gateway) *BatchGateway {
	if inner == nil {
		inner = eip3668.NewHTTPGateway(nil)
	}
	return &BatchGateway{
		inner:       inner,
		slots:       make(chan struct{}, maxConcurrentRequests),
		maxRequests: maxBatchRequests,
		maxDepth:    maxBatchDepth,
	}
}

// Query runs a local batch in parallel within the request and depth limits, reporting failed requests as HttpError(status, message) or Error(string) the way ENSIP-21 encodes them.
func (g *BatchGateway) Query(ctx context.Context, lookup *eip3668.OffchainLookup) ([]byte, error) {
	if lookup == nil || lookup.Sender == nil {
		return nil, fmt.Errorf("universalresolver: query: lookup or sender is nil")
	}
	if !slices.Contains(lookup.URLs, LocalBatchGatewayURL) {
		return g.inner.Query(ctx, lookup)
	}

	budget := new(atomic.Int64)
	budget.Store(g.maxRequests)
	return g.batch(ctx, lookup.CallData, 1, budget)
}

// batch answers one query(Request[]) at depth, drawing its requests from the lookup-wide budget before starting any.
func (g *BatchGateway) batch(ctx context.Context, calldata []byte, depth int, budget *atomic.Int64) ([]byte, error) {
	if depth > g.maxDepth {
		return nil, fmt.Errorf("%w: batches nest deeper than %d", ErrBatchLimitExceeded, g.maxDepth)
	}
	requests, err := DecodeBatchQuery(calldata)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidBatchQuery, err)
	}
	if budget.Add(-int64(len(requests))) < 0 {
		return nil, fmt.Errorf("%w: more than %d requests in one lookup", ErrBatchLimitExceeded, g.maxRequests)
	}
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("universalresolver: query: %w", err)
	}

	failures := make([]bool, len(requests))
	responses := make([][]byte, len(requests))
	var wg sync.WaitGroup
	for i, request := range requests {
		wg.Go(func() {
			var answer []byte
			var err error
			if slices.Contains(request.URLs, LocalBatchGatewayURL) {
				answer, err = g.batch(ctx, request.Data, depth+1, budget)
			} else {
				select {
				case g.slots <- struct{}{}:
					if err = ctx.Err(); err == nil {
						answer, err = g.inner.Query(ctx, eip3668.NewOffchainLookup(request.Sender, request.URLs, request.Data, [4]byte{}, nil))
					}
					<-g.slots
				case <-ctx.Done():
					err = ctx.Err()
				}
			}
			if err == nil {
				responses[i] = answer
				return
			}
			failures[i] = true
			if status, ok := errors.AsType[*eip3668.StatusError](err); ok && status.Status >= 0 && status.Status <= math.MaxUint16 {
				if responses[i], err = EncodeHTTPError(uint16(status.Status), status.Message); err == nil {
					return
				}
			}
			args, packErr := abi.Pack(errReason.Inputs, err.Error())
			if packErr != nil {
				return
			}
			selector := errReason.Selector()
			responses[i] = append(selector[:], args...)
		})
	}
	wg.Wait()

	if ctx.Err() != nil {
		return nil, fmt.Errorf("universalresolver: query: %w", ctx.Err())
	}
	data, err := EncodeBatchResponse(failures, responses)
	if err != nil {
		return nil, fmt.Errorf("universalresolver: query: %w", err)
	}
	return data, nil
}
