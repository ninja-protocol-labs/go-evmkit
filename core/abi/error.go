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
	sel, err := ParseSelector(data)
	if err != nil {
		return "", fmt.Errorf("revert data: %w", err)
	}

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

// Error describes a Solidity custom error by its selector and inputs, and is read-only after NewError since the selector is cached.
type Error struct {
	name   string
	inputs Types

	// set once by NewError and never written afterwards, so concurrent reads are safe
	s *Selector
}

// NewError builds an Error from its name and a deep copy of its argument types.
func NewError(name string, inputs Types) *Error {
	e := &Error{
		name:   name,
		inputs: inputs.Clone(),
	}
	sel := e.computeSelector()
	e.s = &sel
	return e
}

// ParseError parses a custom error signature with or without the "error" keyword, e.g. "error InsufficientBalance(uint256 available, uint256 required)".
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

// Name returns the error's name.
func (e *Error) Name() string {
	return e.name
}

// Inputs returns a deep copy of the argument types, so editing it leaves e unchanged.
func (e *Error) Inputs() Types {
	return e.inputs.Clone()
}

// Signature returns the error's canonical signature, e.g.
// "InsufficientBalance(uint256,uint256)".
func (e *Error) Signature() string {
	names := make([]string, len(e.inputs))
	for i := range e.inputs {
		names[i] = e.inputs[i].String()
	}
	return e.name + "(" + strings.Join(names, ",") + ")"
}

// Selector returns the 4-byte ABI selector: the first 4 bytes of
// keccak256(Signature()).
func (e *Error) Selector() Selector {
	if e.s != nil {
		return *e.s
	}
	return e.computeSelector()
}

// Encode encodes revert data for e: the selector followed by args packed by the argument types, the inverse of Decode.
func (e *Error) Encode(args ...any) ([]byte, error) {
	packed, err := Pack(e.inputs, args...)
	if err != nil {
		return nil, fmt.Errorf("abi: encode error %s: %w", e.name, err)
	}
	sel := e.Selector()
	return append(sel[:], packed...), nil
}

// Decode decodes revert data such as a JSON-RPC error's Data, requiring e.Selector() first and decoding the rest by the argument types.
func (e *Error) Decode(data []byte) ([]any, error) {
	sel, err := ParseSelector(data)
	if err != nil {
		return nil, fmt.Errorf("revert data: %w", err)
	}
	if !sel.Equal(e.Selector()) {
		return nil, fmt.Errorf("%w: %x, not %x", ErrSelectorMismatch, sel, e.Selector())
	}

	vals, err := Unpack(e.inputs, data[4:])
	if err != nil {
		return nil, fmt.Errorf("abi: decode error %s: %w", e.name, err)
	}
	return vals, nil
}

func (e *Error) computeSelector() Selector {
	digest := keccak.Hash256([]byte(e.Signature())).Bytes()
	return MustParseSelector(digest[:])
}
