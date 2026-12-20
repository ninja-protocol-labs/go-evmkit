package abi

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/ninja-protocol-labs/go-lib-cryptography/keccak"
)

// errorSelector and panicSelector are Solidity's Error(string) and Panic(uint256) selectors, computed rather than hardcoded.
var (
	errorSelector = NewFunction("Error", NewTypes(String), nil).Selector()
	panicSelector = NewFunction("Panic", NewTypes(Uint256), nil).Selector()
)

// maxRevertText caps how many bytes of revert data or reason TruncateRevertData and TruncateRevertReason quote.
const maxRevertText = 256

// TruncateRevertData formats data as 0x hex for an error message, quoting at most maxRevertText bytes and the full length when cut.
func TruncateRevertData(data []byte) string {
	if len(data) <= maxRevertText {
		return fmt.Sprintf("0x%x", data)
	}
	return fmt.Sprintf("0x%x... (%d bytes)", data[:maxRevertText], len(data))
}

// TruncateRevertReason cuts a revert reason to at most maxRevertText bytes on a UTF-8 boundary for an error message, adding the full length when cut.
func TruncateRevertReason(s string) string {
	if len(s) <= maxRevertText {
		return s
	}
	n := maxRevertText
	for n > 0 && !utf8.RuneStart(s[n]) {
		n--
	}
	return fmt.Sprintf("%s... (%d bytes)", s[:n], len(s))
}

// DecodeRevert decodes data as an Error(string) reason or a Panic(uint256) message, else ErrSelectorMismatch, so parse custom errors with ParseError.
func DecodeRevert(data []byte) (string, error) {
	if len(data) < 4 {
		return "", fmt.Errorf("%w: revert data must be at least 4 bytes, got %d", ErrByteLengthMismatch, len(data))
	}

	var sel Selector
	copy(sel[:], data[:4])

	switch sel {
	case errorSelector:
		vals, err := Unpack(NewTypes(String), data[4:])
		if err != nil {
			return "", fmt.Errorf("abi: decode revert reason: %w", err)
		}
		reason, _ := vals[0].(string)
		return reason, nil

	case panicSelector:
		vals, err := Unpack(NewTypes(Uint256), data[4:])
		if err != nil {
			return "", fmt.Errorf("abi: decode panic code: %w", err)
		}
		return fmt.Sprintf("panic code 0x%x", vals[0]), nil

	default:
		return "", fmt.Errorf("%w: %x is neither Error(string) nor Panic(uint256)", ErrSelectorMismatch, sel)
	}
}

// Error describes a Solidity custom error declaration (e.g. "error
// InsufficientBalance(uint256 available, uint256 required)"): a selector
// and argument list, the same shape as a function call but with no
// return values.
type Error struct {
	Name   string
	Inputs Types

	// set once by NewError and never written afterwards, so concurrent reads are safe
	s *Selector
}

// NewError builds an Error from its name and a deep copy of its argument types.
func NewError(name string, inputs Types) *Error {
	e := &Error{
		Name:   name,
		Inputs: inputs.Clone(),
	}
	sel := e.computeSelector()
	e.s = &sel
	return e
}

// ParseError parses a Solidity custom error signature, with or without a
// leading "error" keyword, e.g. "InsufficientBalance(uint256,uint256)" or
// "error InsufficientBalance(uint256 available, uint256 required)".
func ParseError(signature string) (*Error, error) {
	sig := strings.TrimSpace(signature)
	if rest, ok := stripPrefix(sig, "error"); ok && len(rest) > 0 && (rest[0] == ' ' || rest[0] == '\t') {
		sig = strings.TrimSpace(rest)
	}

	idx := strings.IndexByte(sig, '(')
	if idx < 0 {
		return nil, fmt.Errorf("%w: missing '(' in %q", ErrInvalidTypeString, signature)
	}
	name := strings.TrimSpace(sig[:idx])
	if name == "" {
		return nil, fmt.Errorf("%w: missing error name in %q", ErrInvalidTypeString, signature)
	}

	inputs, pos, err := parseParamList(sig, idx)
	if err != nil {
		return nil, err
	}
	if pos = skipSpace(sig, pos); pos != len(sig) {
		return nil, fmt.Errorf("%w: unexpected trailing characters in %q", ErrInvalidTypeString, signature)
	}

	return NewError(name, inputs), nil
}

// Signature returns the error's canonical signature, e.g.
// "InsufficientBalance(uint256,uint256)".
func (e *Error) Signature() string {
	names := make([]string, len(e.Inputs))
	for i := range e.Inputs {
		names[i] = e.Inputs[i].String()
	}
	return e.Name + "(" + strings.Join(names, ",") + ")"
}

// Selector returns the 4-byte ABI selector: the first 4 bytes of
// keccak256(Signature()).
func (e *Error) Selector() Selector {
	if e.s != nil {
		return *e.s
	}
	return e.computeSelector()
}

// Decode decodes a revert payload (e.g. the Data field of a JSON-RPC
// "execution reverted" error): its leading 4-byte selector must match
// e.Selector(), and the remaining bytes are decoded according to Inputs.
func (e *Error) Decode(data []byte) ([]any, error) {
	if len(data) < 4 {
		return nil, fmt.Errorf("%w: revert data must be at least 4 bytes, got %d", ErrByteLengthMismatch, len(data))
	}
	var got Selector
	copy(got[:], data[:4])
	if want := e.Selector(); got != want {
		return nil, fmt.Errorf("%w: expected %x, got %x", ErrSelectorMismatch, want, got)
	}

	vals, err := Unpack(e.Inputs, data[4:])
	if err != nil {
		return nil, fmt.Errorf("abi: decode error %s: %w", e.Name, err)
	}
	return vals, nil
}

func (e *Error) computeSelector() Selector {
	digest := keccak.Hash256([]byte(e.Signature())).Bytes()
	var sel Selector
	copy(sel[:], digest[:4])
	return sel
}
