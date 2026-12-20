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
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

// maxErrorBody caps how much of a response body an error message quotes.
const maxErrorBody = 256

var (
	// ErrInvalidResponse wraps a response that breaks JSON-RPC 2.0: wrong version or id, or not exactly one of result and error.
	ErrInvalidResponse = errors.New("rpc: invalid response")

	// ErrDuplicateID is returned by Batch, before sending, when two elements share an ID.
	ErrDuplicateID = errors.New("rpc: duplicate element id")
)

// Client is a JSON-RPC client; wrappers and test doubles can stand in for *DefaultClient.
type Client interface {
	Call(ctx context.Context, e Element) error
	Batch(ctx context.Context, elems Elements) error
}

var _ Client = (*DefaultClient)(nil)

// DefaultClient is a stateless JSON-RPC client over HTTP, safe for concurrent use.
type DefaultClient struct {
	url        string
	cli        *http.Client
	timeout    time.Duration
	headers    http.Header
	maxRetries int
	backoff    func(attempt int) time.Duration
}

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

// NewClient returns a DefaultClient that sends requests to url.
func NewClient(url string, opts ...Option) *DefaultClient {
	c := &DefaultClient{
		url:     url,
		timeout: 15 * time.Second,
		headers: make(http.Header),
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

// check runs envelope and matches the id, allowing a null or missing id only on an error, as the spec permits when the request id was unreadable.
func (r *response) check(method, id string) error {
	if err := r.envelope(); err != nil {
		return fmt.Errorf("%w: %s: %w", ErrInvalidResponse, method, err)
	}
	got, ok := r.id()
	if ok && got != id {
		return fmt.Errorf("%w: %s: id %q, want %q", ErrInvalidResponse, method, got, id)
	}
	if !ok && (r.Error == nil || (len(r.ID) != 0 && string(r.ID) != "null")) {
		return fmt.Errorf("%w: %s: id %s, want %q", ErrInvalidResponse, method, cmp.Or(string(r.ID), "missing"), id)
	}
	return nil
}

// ResponseError is a JSON-RPC error object.
type ResponseError struct {
	Code    int            `json:"code"`
	Message string         `json:"message"`
	Data    jsontext.Value `json:"data,omitempty"`
}

// Error implements the error interface, quoting at most maxErrorBody bytes of Message and of Data; Data itself stays whole.
func (e *ResponseError) Error() string {
	msg := e.Message
	if len(msg) > maxErrorBody {
		msg = fmt.Sprintf("%s... (%d bytes)", msg[:maxErrorBody], len(e.Message))
	}
	if len(e.Data) == 0 {
		return fmt.Sprintf("rpc error %d: %s", e.Code, msg)
	}
	data := string(e.Data)
	if len(data) > maxErrorBody {
		data = fmt.Sprintf("%s... (%d bytes)", data[:maxErrorBody], len(e.Data))
	}
	return fmt.Sprintf("rpc error %d: %s: %s", e.Code, msg, data)
}

// Reverted reports whether e is an EVM execution revert: geth's code 3, or a message containing "revert" (data-less -32000 "execution reverted", -32015 "Reverted").
func (e *ResponseError) Reverted() bool {
	return e != nil && (e.Code == 3 || strings.Contains(strings.ToLower(e.Message), "revert"))
}

// RevertData returns e's revert bytes when e is Reverted and its data is a hex string of at least a 4-byte selector.
func (e *ResponseError) RevertData() ([]byte, bool) {
	if !e.Reverted() || len(e.Data) == 0 {
		return nil, false
	}
	var s string
	if json.Unmarshal(e.Data, &s) != nil {
		return nil, false
	}
	data, err := encoding.Hex.Decode(s)
	if err != nil || len(data) < 4 {
		return nil, false
	}
	return data, true
}

func (c *DefaultClient) do(ctx context.Context, body []byte) ([]byte, error) {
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

	respBytes, err := io.ReadAll(httpResp.Body)
	if err != nil {
		return nil, true, fmt.Errorf("rpc: read http response: %w", err)
	}
	if c.isError(httpResp.StatusCode) {
		retryable := c.isRetryable(httpResp.StatusCode)
		var resp response
		if err = json.Unmarshal(respBytes, &resp); err == nil && resp.Error != nil {
			return nil, retryable, fmt.Errorf("rpc: http status %d: %w", httpResp.StatusCode, resp.Error)
		}

		msg := string(respBytes)
		if len(msg) > maxErrorBody {
			msg = fmt.Sprintf("%s... (%d bytes)", msg[:maxErrorBody], len(respBytes))
		}
		return nil, retryable, fmt.Errorf("rpc: http status %d: %s", httpResp.StatusCode, msg)
	}
	return respBytes, false, nil
}

// Call sends a single JSON-RPC request and decodes the result into e.Result.
func (c *DefaultClient) Call(ctx context.Context, e Element) error {
	req, err := json.Marshal(e.toRequest())
	if err != nil {
		return fmt.Errorf("rpc: marshal request: %w", err)
	}

	b, err := c.do(ctx, req)
	if err != nil {
		return err
	}

	var resp response
	if err = json.Unmarshal(b, &resp); err != nil {
		msg := string(b)
		if len(msg) > maxErrorBody {
			msg = fmt.Sprintf("%s... (%d bytes)", msg[:maxErrorBody], len(b))
		}
		return fmt.Errorf("rpc: decode response: %w: %s", err, msg)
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
		msg := string(resp.Result)
		if len(msg) > maxErrorBody {
			msg = fmt.Sprintf("%s... (%d bytes)", msg[:maxErrorBody], len(resp.Result))
		}
		return fmt.Errorf("rpc: decode result for %s: %w: %s", e.Method, err, msg)
	}
	return nil
}

// Batch sends elems as one JSON-RPC batch and decodes each result into its Element by ID; IDs must be unique.
// Every response is checked before any result is written, but a later decode error can leave earlier results written.
func (c *DefaultClient) Batch(ctx context.Context, elems Elements) error {
	n := elems.Len()
	if n == 0 {
		return nil
	}

	reqs := make([]request, n)
	seen := make(map[string]struct{}, n)
	for i := range n {
		if _, dup := seen[elems[i].ID]; dup {
			return fmt.Errorf("%w: %q", ErrDuplicateID, elems[i].ID)
		}
		seen[elems[i].ID] = struct{}{}
		reqs[i] = elems[i].toRequest()
	}

	reqBody, err := json.Marshal(reqs)
	if err != nil {
		return fmt.Errorf("rpc: marshal batch request: %w", err)
	}

	respBytes, err := c.do(ctx, reqBody)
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
		msg := string(respBytes)
		if len(msg) > maxErrorBody {
			msg = fmt.Sprintf("%s... (%d bytes)", msg[:maxErrorBody], len(respBytes))
		}
		return fmt.Errorf("rpc: decode batch response: %w: %s", err, msg)
	}

	methods := make(map[string]string, n)
	for i := range n {
		methods[elems.GetID(i)] = elems.GetMethod(i)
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
		id := elems.GetID(i)
		resp, ok := byID[id]
		if !ok {
			return fmt.Errorf("%w: batch: missing response for %s (id %q)", ErrInvalidResponse, elems.GetMethod(i), id)
		}
		if resp.Error != nil {
			return fmt.Errorf("rpc: %s: %w", elems.GetMethod(i), resp.Error)
		}
	}

	for i := range n {
		resp := byID[elems.GetID(i)]
		if elems.GetResult(i) == nil {
			continue
		}
		if err = json.Unmarshal(resp.Result, elems.GetResult(i)); err != nil {
			msg := string(resp.Result)
			if len(msg) > maxErrorBody {
				msg = fmt.Sprintf("%s... (%d bytes)", msg[:maxErrorBody], len(resp.Result))
			}
			return fmt.Errorf("rpc: decode result for %s: %w: %s", elems.GetMethod(i), err, msg)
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
