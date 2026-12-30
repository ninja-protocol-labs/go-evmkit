package rpc

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"reflect"
	"time"

	"github.com/ninja-protocol-labs/go-evmkit/core"
)

// Option configures a DefaultClient.
type Option func(*DefaultClient)

// WithHTTPClient uses hc as is instead of the default http.Client; WithTimeout does not touch it.
func WithHTTPClient(hc *http.Client) Option {
	return func(c *DefaultClient) {
		c.cli = hc
	}
}

// WithTimeout sets the default http.Client's timeout; it is ignored when WithHTTPClient supplies the client.
func WithTimeout(d time.Duration) Option {
	return func(c *DefaultClient) {
		c.timeout = d
	}
}

// WithHeader sets a header sent with every request, replacing any earlier value for key.
func WithHeader(key, value string) Option {
	return func(c *DefaultClient) {
		c.headers.Set(key, value)
	}
}

// WithRetry retries network errors and HTTP 429/5xx up to maxRetries times, waiting backoff(attempt); a nil or non-positive backoff retries immediately.
func WithRetry(maxRetries int, backoff func(attempt int) time.Duration) Option {
	return func(c *DefaultClient) {
		c.maxRetries = maxRetries
		c.backoff = backoff
	}
}

// DefaultMaxResponseBytes caps a response body when WithMaxResponseBytes is not given; 128 MiB fits debug traces and large getLogs pages.
const DefaultMaxResponseBytes = 128 << 20

// WithMaxResponseBytes caps how many body bytes a response may carry; a larger body fails with ErrResponseTooLarge, and n <= 0 fails every call.
func WithMaxResponseBytes(n int64) Option {
	return func(c *DefaultClient) {
		c.maxResponse = n
	}
}

// ExponentialBackoff returns a WithRetry backoff doubling from base, every wait including the first capped at limit.
func ExponentialBackoff(base, limit time.Duration) func(attempt int) time.Duration {
	return func(attempt int) time.Duration {
		d := min(base, limit)
		for range attempt {
			if d >= limit-d {
				return limit
			}
			d *= 2
		}
		return d
	}
}

// Client is a JSON-RPC client; wrappers and test doubles can stand in for *DefaultClient.
type Client interface {
	Call(ctx context.Context, e Element) error
	Batch(ctx context.Context, es Elements) error
}

var _ Client = (*DefaultClient)(nil)

// DefaultClient is a stateless JSON-RPC client over HTTP, safe for concurrent use.
type DefaultClient struct {
	url         string
	cli         *http.Client
	timeout     time.Duration
	headers     http.Header
	maxRetries  int
	backoff     func(attempt int) time.Duration
	maxResponse int64
}

// NewClient returns a DefaultClient that sends requests to url.
func NewClient(url string, opts ...Option) *DefaultClient {
	c := &DefaultClient{
		url:         url,
		timeout:     15 * time.Second,
		headers:     make(http.Header),
		maxResponse: DefaultMaxResponseBytes,
	}
	c.headers.Set("Content-Type", "application/json")

	for _, opt := range opts {
		opt(c)
	}
	if c.cli == nil {
		c.cli = &http.Client{Timeout: c.timeout}
	}
	return c
}

func (c *DefaultClient) do(ctx context.Context, body []byte) ([]byte, error) {
	if c.maxResponse <= 0 {
		return nil, fmt.Errorf("rpc: %w: max response bytes %d is not positive", core.ErrInvalidRequest, c.maxResponse)
	}
	var lastErr error
	for attempt := 0; ; attempt++ {
		respBytes, retryable, err := c.doOnce(ctx, body)
		if err == nil {
			return respBytes, nil
		}
		lastErr = err
		if attempt >= c.maxRetries || !retryable {
			return nil, lastErr
		}

		var delay time.Duration
		if c.backoff != nil {
			delay = c.backoff(attempt)
		}

		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(delay):
		}
	}
}

// doOnce sends body once and reports whether a failure is retryable (network errors, HTTP 429/5xx); errors name only the URL's host, never its path or query.
// It reads at most maxResponse bytes: an oversized 2xx body fails with ErrResponseTooLarge, and an oversized error body is kept truncated and its error also matches ErrResponseTooLarge.
func (c *DefaultClient) doOnce(ctx context.Context, body []byte) ([]byte, bool, error) {
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.url, bytes.NewReader(body))
	if err != nil {
		if ue, ok := errors.AsType[*url.Error](err); ok {
			err = ue.Err
		}
		return nil, false, fmt.Errorf("rpc: create http request: %w", err)
	}
	httpReq.Header = c.headers.Clone()

	httpResp, err := c.cli.Do(httpReq)
	if err != nil {
		if ue, ok := errors.AsType[*url.Error](err); ok {
			return nil, true, fmt.Errorf("rpc: send http request: %s %s: %w", ue.Op, httpReq.URL.Host, ue.Err)
		}
		return nil, true, fmt.Errorf("rpc: send http request: %w", err)
	}
	defer func() {
		_ = httpResp.Body.Close()
	}()

	limit := c.maxResponse
	if limit < math.MaxInt64 {
		limit++
	}
	respBytes, err := io.ReadAll(io.LimitReader(httpResp.Body, limit))
	if err != nil {
		return nil, true, fmt.Errorf("rpc: read http response: %w", err)
	}
	over := int64(len(respBytes)) > c.maxResponse
	if over {
		respBytes = respBytes[:c.maxResponse]
	}
	if c.isError(httpResp.StatusCode) {
		return nil, c.isRetryable(httpResp.StatusCode), &statusError{code: httpResp.StatusCode, body: respBytes, truncated: over}
	}
	if over {
		return nil, false, fmt.Errorf("%w: http status %d: over %d bytes", ErrResponseTooLarge, httpResp.StatusCode, c.maxResponse)
	}
	return respBytes, false, nil
}

// Call sends a single JSON-RPC request and decodes the result into e.Result, which must be nil or a non-nil pointer, checked before sending; decoding merges into the existing value like encoding/json.
func (c *DefaultClient) Call(ctx context.Context, e Element) error {
	if v := reflect.ValueOf(e.Result); e.Result != nil && (v.Kind() != reflect.Pointer || v.IsNil()) {
		return fmt.Errorf("rpc: %s: %w: result is %T, not a non-nil pointer", e.Method, core.ErrInvalidRequest, e.Result)
	}
	req, err := json.Marshal(e.toRequest())
	if err != nil {
		return fmt.Errorf("rpc: marshal request: %w", err)
	}

	b, err := c.do(ctx, req)
	if se, ok := errors.AsType[*statusError](err); ok {
		var resp response
		if se.truncated || json.Unmarshal(se.body, &resp) != nil || resp.Error == nil {
			return err
		}
		if err := resp.check(e.Method, e.ID); err != nil {
			return fmt.Errorf("rpc: http status %d: %w", se.code, err)
		}
		return fmt.Errorf("rpc: http status %d: %w", se.code, resp.Error)
	}
	if err != nil {
		return err
	}

	var resp response
	if err = json.Unmarshal(b, &resp); err != nil {
		return fmt.Errorf("rpc: decode response: %w (%d bytes)", err, len(b))
	}
	if err = resp.check(e.Method, e.ID); err != nil {
		return err
	}
	if resp.Error != nil {
		return resp.Error
	}
	if e.Result == nil {
		return nil
	}
	if err = json.Unmarshal(resp.Result, e.Result); err != nil {
		return fmt.Errorf("rpc: decode result for %s: %w (%d bytes)", e.Method, err, len(resp.Result))
	}
	return nil
}

// Batch sends es as one JSON-RPC batch and decodes each result into its Element by ID; IDs must be unique and every Result a non-nil pointer or nil, checked before sending.
// Each result is decoded into a fresh zero value and stored over its destination only when every element succeeded, so a failed Batch leaves destinations and everything they reference unchanged, and a successful one replaces rather than merges.
func (c *DefaultClient) Batch(ctx context.Context, es Elements) error {
	n := es.Len()
	if n == 0 {
		return nil
	}

	reqs := make([]request, n)
	seen := make(map[string]struct{}, n)
	for i := range n {
		if _, dup := seen[es[i].ID]; dup {
			return fmt.Errorf("%w: %q", ErrDuplicateID, es[i].ID)
		}
		seen[es[i].ID] = struct{}{}
		if v := reflect.ValueOf(es[i].Result); es[i].Result != nil && (v.Kind() != reflect.Pointer || v.IsNil()) {
			return fmt.Errorf("rpc: %s: %w: result is %T, not a non-nil pointer", es[i].Method, core.ErrInvalidRequest, es[i].Result)
		}
		reqs[i] = es[i].toRequest()
	}

	reqBody, err := json.Marshal(reqs)
	if err != nil {
		return fmt.Errorf("rpc: marshal batch request: %w", err)
	}

	respBytes, err := c.do(ctx, reqBody)
	if se, ok := errors.AsType[*statusError](err); ok {
		var single response
		if se.truncated || json.Unmarshal(se.body, &single) != nil || single.Error == nil {
			return err
		}
		if err := single.envelope(); err != nil {
			return fmt.Errorf("rpc: http status %d: %w: batch: %w", se.code, ErrInvalidResponse, err)
		}
		return fmt.Errorf("rpc: http status %d: %w", se.code, single.Error)
	}
	if err != nil {
		return err
	}

	var resps []response
	if err = json.Unmarshal(respBytes, &resps); err != nil {
		var single response
		if json.Unmarshal(respBytes, &single) == nil && single.Error != nil {
			if err := single.envelope(); err != nil {
				return fmt.Errorf("%w: batch: %w", ErrInvalidResponse, err)
			}
			return fmt.Errorf("rpc: batch: %w", single.Error)
		}
		return fmt.Errorf("rpc: decode batch response: %w (%d bytes)", err, len(respBytes))
	}

	methods := make(map[string]string, n)
	for i := range n {
		methods[es.GetID(i)] = es.GetMethod(i)
	}
	byID := make(map[string]response, len(resps))
	for _, resp := range resps {
		id, ok := resp.id()
		if !ok {
			if resp.Error != nil && (len(resp.ID) == 0 || string(resp.ID) == "null") {
				if err := resp.envelope(); err != nil {
					return fmt.Errorf("%w: batch: %w", ErrInvalidResponse, err)
				}
				return fmt.Errorf("rpc: batch: %w", resp.Error)
			}
			return fmt.Errorf("%w: batch: id %s is not a string", ErrInvalidResponse, cmp.Or(string(resp.ID), "missing"))
		}
		method, known := methods[id]
		if !known {
			return fmt.Errorf("%w: batch: unexpected id %q", ErrInvalidResponse, id)
		}
		if _, dup := byID[id]; dup {
			return fmt.Errorf("%w: batch: duplicate id %q", ErrInvalidResponse, id)
		}
		if err = resp.check(method, id); err != nil {
			return err
		}
		byID[id] = resp
	}

	for i := range n {
		id := es.GetID(i)
		resp, ok := byID[id]
		if !ok {
			return fmt.Errorf("%w: batch: missing response for %s (id %q)", ErrInvalidResponse, es.GetMethod(i), id)
		}
		if resp.Error != nil {
			return fmt.Errorf("rpc: %s: %w", es.GetMethod(i), resp.Error)
		}
	}

	vals := make([]reflect.Value, n)
	for i := range n {
		dst := es.GetResult(i)
		if dst == nil {
			continue
		}
		vals[i] = reflect.New(reflect.TypeOf(dst).Elem())
		if err = json.Unmarshal(byID[es.GetID(i)].Result, vals[i].Interface()); err != nil {
			return fmt.Errorf("rpc: decode result for %s: %w (%d bytes)", es.GetMethod(i), err, len(byID[es.GetID(i)].Result))
		}
	}
	for i := range n {
		if vals[i].IsValid() {
			reflect.ValueOf(es.GetResult(i)).Elem().Set(vals[i].Elem())
		}
	}
	return nil
}

// isError reports whether statusCode is outside the 2xx range.
func (*DefaultClient) isError(statusCode int) bool {
	return statusCode < http.StatusOK || statusCode >= http.StatusMultipleChoices
}

// isRetryable reports whether a failed status is worth retrying: 429 and 5xx.
func (*DefaultClient) isRetryable(statusCode int) bool {
	return statusCode == http.StatusTooManyRequests || statusCode >= http.StatusInternalServerError
}

type response struct {
	JSONRPC string         `json:"jsonrpc"`
	ID      jsontext.Value `json:"id"`
	Result  jsontext.Value `json:"result"`
	Error   *ResponseError `json:"error,omitempty"`
}

// id returns the response id when it is a JSON string; a missing, null or non-string id reports false.
func (r *response) id() (string, bool) {
	var s string
	if len(r.ID) == 0 || r.ID[0] != '"' || json.Unmarshal(r.ID, &s) != nil {
		return "", false
	}
	return s, true
}

// envelope checks the JSON-RPC 2.0 version and that exactly one of result and error is set, where an error may carry "result":null as some proxies add.
func (r *response) envelope() error {
	if r.JSONRPC != "2.0" {
		return fmt.Errorf("jsonrpc %q", r.JSONRPC)
	}
	if r.Error != nil && len(r.Result) != 0 && string(r.Result) != "null" {
		return errors.New("both result and error")
	}
	if r.Error == nil && len(r.Result) == 0 {
		return errors.New("neither result nor error")
	}
	return nil
}

// check runs envelope and matches the id, allowing on an error the null id the spec gives an unreadable request, or a missing one as some providers send.
func (r *response) check(method, id string) error {
	if err := r.envelope(); err != nil {
		return fmt.Errorf("%w: %s: %w", ErrInvalidResponse, method, err)
	}
	rid, ok := r.id()
	if ok && rid != id {
		return fmt.Errorf("%w: %s: id %q, not %q", ErrInvalidResponse, method, rid, id)
	}
	if !ok && (r.Error == nil || (len(r.ID) != 0 && string(r.ID) != "null")) {
		return fmt.Errorf("%w: %s: id %s, not %q", ErrInvalidResponse, method, cmp.Or(string(r.ID), "missing"), id)
	}
	return nil
}
