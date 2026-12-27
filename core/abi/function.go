package abi

import (
	"fmt"
	"strings"

	"github.com/ninja-protocol-labs/go-lib-cryptography/keccak"
)

// Function describes a Solidity function by its input and output types, and is read-only after NewFunction since the selector is cached.
type Function struct {
	name    string
	inputs  Types
	outputs Types

	// set once by NewFunction and never written afterwards, so concurrent reads are safe
	s *Selector
}

// NewFunction builds a Function from its name and deep copies of its input and output types, so later edits to the arguments leave the selector and encoding in step.
func NewFunction(name string, inputs, outputs Types) *Function {
	f := &Function{
		name:    name,
		inputs:  inputs.Clone(),
		outputs: outputs.Clone(),
	}
	sel := f.computeSelector()
	f.s = &sel
	return f
}

// Name returns the function's name.
func (f *Function) Name() string {
	return f.name
}

// Inputs returns a deep copy of the input types, so editing it leaves f unchanged.
func (f *Function) Inputs() Types {
	return f.inputs.Clone()
}

// Outputs returns a deep copy of the output types, so editing it leaves f unchanged.
func (f *Function) Outputs() Types {
	return f.outputs.Clone()
}

// Signature returns the function's canonical signature, e.g.
// "transfer(address,uint256)".
func (f *Function) Signature() string {
	names := make([]string, len(f.inputs))
	for i := range f.inputs {
		names[i] = f.inputs[i].String()
	}
	return f.name + "(" + strings.Join(names, ",") + ")"
}

// Selector returns the 4-byte ABI selector: the first 4 bytes of
// keccak256(Signature()).
func (f *Function) Selector() Selector {
	if f.s != nil {
		return *f.s
	}
	return f.computeSelector()
}

// SelectorBytes returns the 4-byte ABI selector as a []byte, i.e. the
// calldata for a call with no arguments.
func (f *Function) SelectorBytes() []byte {
	sel := f.Selector()
	return sel[:]
}

func (f *Function) computeSelector() Selector {
	digest := keccak.Hash256([]byte(f.Signature())).Bytes()
	return MustParseSelector(digest[:])
}

// EncodeCall encodes a full function call: the 4-byte selector followed by
// args ABI-encoded by the input types.
func (f *Function) EncodeCall(args ...any) ([]byte, error) {
	packed, err := Pack(f.inputs, args...)
	if err != nil {
		return nil, fmt.Errorf("abi: encode call to %s: %w", f.name, err)
	}
	sel := f.Selector()
	return append(sel[:], packed...), nil
}

// EncodeReturn encodes return values by the output types, the inverse of DecodeReturn, e.g. for mocked eth_call results.
func (f *Function) EncodeReturn(args ...any) ([]byte, error) {
	packed, err := Pack(f.outputs, args...)
	if err != nil {
		return nil, fmt.Errorf("abi: encode return from %s: %w", f.name, err)
	}
	return packed, nil
}

// DecodeCall decodes calldata from EncodeCall, requiring f.Selector() first and decoding the rest by the input types.
func (f *Function) DecodeCall(calldata []byte) ([]any, error) {
	sel, err := ParseSelector(calldata)
	if err != nil {
		return nil, fmt.Errorf("calldata: %w", err)
	}
	if !sel.Equal(f.Selector()) {
		return nil, fmt.Errorf("%w: %x, not %x", ErrSelectorMismatch, sel, f.Selector())
	}

	vals, err := Unpack(f.inputs, calldata[4:])
	if err != nil {
		return nil, fmt.Errorf("abi: decode call to %s: %w", f.name, err)
	}
	return vals, nil
}

// DecodeReturn decodes a function's return data by the output types.
func (f *Function) DecodeReturn(data []byte) ([]any, error) {
	vals, err := Unpack(f.outputs, data)
	if err != nil {
		return nil, fmt.Errorf("abi: decode return from %s: %w", f.name, err)
	}
	return vals, nil
}

// DecodeSingleReturn decodes data as f's return values, expecting exactly
// one (e.g. a single-value getter like balanceOf), and type-asserts it as T.
func (f *Function) DecodeSingleReturn[T any](data []byte) (T, error) {
	var z T
	vals, err := f.DecodeReturn(data)
	if err != nil {
		return z, err
	}
	if len(vals) == 0 {
		return z, fmt.Errorf("%w: %s has no return values", ErrArgCountMismatch, f.name)
	}
	v, ok := vals[0].(T)
	if !ok {
		return z, fmt.Errorf("%w: %T, not %T", ErrInvalidGoType, vals[0], z)
	}
	return v, nil
}

// DecodeSingleReturnAs is DecodeSingleReturn followed by convert, e.g. wrapping []byte into a *types.Hash, with T and R inferred from convert.
func (f *Function) DecodeSingleReturnAs[T, R any](data []byte, convert func(T) R) (R, error) {
	var zero R
	v, err := f.DecodeSingleReturn[T](data)
	if err != nil {
		return zero, err
	}
	return convert(v), nil
}
