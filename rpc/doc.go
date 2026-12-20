// Package rpc is a JSON-RPC 2.0 client over HTTP together with typed request builders for the eth_ methods.
//
// DefaultClient holds no connection state and needs no Close. Create one per endpoint and share it between goroutines.
// WithRetry resends the whole request on network errors and HTTP 429 or 5xx, never on a JSON-RPC error.
// A resent eth_sendRawTransaction may then come back as already known.
//
// Batch sends every Element in one request and fails as a whole when any element fails, leaving results unwritten.
// Only a result that fails to decode can leave the results before it written.
package rpc
