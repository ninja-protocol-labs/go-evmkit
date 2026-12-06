package eip3668

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"strings"

	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

// maxGatewayResponse bounds a gateway body; proofs for L2 lookups stay far below it.
const maxGatewayResponse = 1 << 22

var (
	// ErrGatewayRejected is returned when a gateway answers 4xx, which stops the lookup.
	ErrGatewayRejected = errors.New("eip3668: gateway rejected the request")
	// ErrGatewayUnavailable is returned when no URL gave a 2xx or 4xx answer.
	ErrGatewayUnavailable = errors.New("eip3668: no gateway answered")
	// ErrInvalidGatewayResponse is returned for a 2xx body that is not {"data": "0x..."}.
	ErrInvalidGatewayResponse = errors.New("eip3668: invalid gateway response")
)

// StatusError is a gateway's non-2xx answer; errors.AsType finds it in Query errors.
type StatusError struct {
	URL     string
	Status  int
	Message string
}

func NewStatusError(gatewayURL string, status int, message string) *StatusError {
	return &StatusError{
		URL:     gatewayURL,
		Status:  status,
		Message: message,
	}
}

func (e *StatusError) Error() string {
	if e.Message == "" {
		return fmt.Sprintf("%s answered %d", e.URL, e.Status)
	}
	return fmt.Sprintf("%s answered %d: %s", e.URL, e.Status, e.Message)
}

// Gateway answers an OffchainLookup; replace HTTPGateway to proxy, allowlist or deny lookups.
type Gateway interface {
	Query(ctx context.Context, lookup *OffchainLookup) ([]byte, error)
}

var _ Gateway = (*HTTPGateway)(nil)

// HTTPGateway queries lookup URLs over HTTP(S) as the spec's client lookup protocol describes.
type HTTPGateway struct {
	client       *http.Client
	fallbackURLs []string
}

// NewHTTPGateway returns a gateway using client (http.DefaultClient if nil); fallbackURLs serve lookups whose urls are empty.
func NewHTTPGateway(client *http.Client, fallbackURLs ...string) *HTTPGateway {
	if client == nil {
		client = http.DefaultClient
	}
	return &HTTPGateway{
		client:       client,
		fallbackURLs: fallbackURLs,
	}
}

// GatewayURL fills {sender} with the lower-case sender and {data} with callData, both 0x-prefixed hex.
func GatewayURL(template string, sender *types.Address, callData []byte) string {
	return strings.NewReplacer("{sender}", encoding.Hex.EncodePrefixed(sender.Bytes()), "{data}", encoding.Hex.EncodePrefixed(callData)).Replace(template)
}

// Query tries lookup.URLs in order: GET when the template has {data}, else POST; a 4xx stops, anything but 2xx moves on.
func (g *HTTPGateway) Query(ctx context.Context, lookup *OffchainLookup) ([]byte, error) {
	if lookup == nil || lookup.Sender == nil {
		return nil, fmt.Errorf("eip3668: query: lookup or sender is nil")
	}
	templates := lookup.URLs
	if len(templates) == 0 {
		templates = g.fallbackURLs
	}
	if len(templates) == 0 {
		return nil, fmt.Errorf("%w: the lookup has no urls and no fallback is set", ErrGatewayUnavailable)
	}

	var failures []error
	for _, template := range templates {
		target := GatewayURL(template, lookup.Sender, lookup.CallData)
		parsed, err := url.Parse(target)
		if err != nil || (parsed.Scheme != "https" && parsed.Scheme != "http") {
			failures = append(failures, fmt.Errorf("%s: not an HTTP(S) URL", template))
			continue
		}

		method, body := http.MethodGet, io.Reader(nil)
		if !strings.Contains(template, "{data}") {
			payload, err := json.Marshal(map[string]string{
				"data":   encoding.Hex.EncodePrefixed(lookup.CallData),
				"sender": encoding.Hex.EncodePrefixed(lookup.Sender.Bytes()),
			})
			if err != nil {
				return nil, fmt.Errorf("eip3668: query: %w", err)
			}
			method, body = http.MethodPost, bytes.NewReader(payload)
		}
		req, err := http.NewRequestWithContext(ctx, method, target, body)
		if err != nil {
			failures = append(failures, fmt.Errorf("%s: %w", template, err))
			continue
		}
		if method == http.MethodPost {
			req.Header.Set("Content-Type", "application/json")
		}

		resp, err := g.client.Do(req)
		if err != nil {
			if ctx.Err() != nil {
				return nil, fmt.Errorf("eip3668: query: %w", ctx.Err())
			}
			failures = append(failures, fmt.Errorf("%s: %w", template, err))
			continue
		}
		raw, readErr := io.ReadAll(io.LimitReader(resp.Body, maxGatewayResponse+1))
		closeErr := resp.Body.Close()

		if resp.StatusCode < 200 || resp.StatusCode > 299 {
			message := ""
			if mediaType, _, err := mime.ParseMediaType(resp.Header.Get("Content-Type")); err == nil && mediaType == "application/json" {
				var gatewayErr struct {
					Message string `json:"message"`
				}
				if json.Unmarshal(raw, &gatewayErr) == nil {
					message = gatewayErr.Message
				}
			}
			if resp.StatusCode >= 400 && resp.StatusCode <= 499 {
				return nil, fmt.Errorf("%w: %w", ErrGatewayRejected, NewStatusError(template, resp.StatusCode, message))
			}
			failures = append(failures, NewStatusError(template, resp.StatusCode, message))
			continue
		}

		if readErr != nil {
			failures = append(failures, fmt.Errorf("%s: %w", template, readErr))
			continue
		}
		if closeErr != nil {
			failures = append(failures, fmt.Errorf("%s: %w", template, closeErr))
			continue
		}
		if len(raw) > maxGatewayResponse {
			return nil, fmt.Errorf("%w: %s sent more than %d bytes", ErrInvalidGatewayResponse, template, maxGatewayResponse)
		}
		var answer struct {
			Data *string `json:"data"`
		}
		if err := json.Unmarshal(raw, &answer); err != nil || answer.Data == nil {
			return nil, fmt.Errorf("%w: %s: body is not {\"data\": \"0x...\"}", ErrInvalidGatewayResponse, template)
		}
		if !strings.HasPrefix(*answer.Data, "0x") {
			return nil, fmt.Errorf("%w: %s: data is not 0x-prefixed", ErrInvalidGatewayResponse, template)
		}
		data, err := encoding.Hex.Decode(*answer.Data)
		if err != nil {
			return nil, fmt.Errorf("%w: %s: %w", ErrInvalidGatewayResponse, template, err)
		}
		return data, nil
	}
	return nil, fmt.Errorf("%w: %w", ErrGatewayUnavailable, errors.Join(failures...))
}
