package rpc

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"strings"

	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

// maxErrorBody caps how much of a response body an error message quotes.
const maxErrorBody = 256

var (
	// ErrInvalidResponse wraps a response that breaks JSON-RPC 2.0: wrong version or id, or not exactly one of result and error.
	ErrInvalidResponse = errors.New("rpc: invalid response")

	// ErrResponseTooLarge marks a 2xx body over the client's WithMaxResponseBytes limit; it is never retried.
	ErrResponseTooLarge = errors.New("rpc: response too large")
	// ErrDuplicateID is returned by Batch, before sending, when two elements share an ID.
	ErrDuplicateID = errors.New("rpc: duplicate element id")
)

// JSON-RPC 2.0 error codes (jsonrpc.org section 5.1), plus the execution-apis revert code.
const (
	CodeParseError     = -32700
	CodeInvalidRequest = -32600
	CodeMethodNotFound = -32601
	CodeInvalidParams  = -32602
	CodeInternalError  = -32603
	// CodeExecutionReverted is execution-apis' "Execution reverted" (ExecutionErrors group), not a JSON-RPC 2.0 code.
	CodeExecutionReverted = 3
)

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
// The JSON-RPC parse, request, method and params errors never count, whatever their message says.
func (e *ResponseError) Reverted() bool {
	if e == nil {
		return false
	}
	switch e.Code {
	case CodeParseError, CodeInvalidRequest, CodeMethodNotFound, CodeInvalidParams:
		return false
	}
	return e.Code == CodeExecutionReverted || strings.Contains(strings.ToLower(e.Message), "revert")
}

// statusError is a non-2xx HTTP response, kept whole so Call and Batch check a JSON-RPC error in its body like any other response.
type statusError struct {
	code int
	body []byte
}

// Error quotes at most maxErrorBody bytes of the body.
func (e *statusError) Error() string {
	if len(e.body) > maxErrorBody {
		return fmt.Sprintf("rpc: http status %d: %s... (%d bytes)", e.code, e.body[:maxErrorBody], len(e.body))
	}
	return fmt.Sprintf("rpc: http status %d: %s", e.code, e.body)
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
