// Package cbor wraps fxamacker/cbor for RFC 8949 CBOR, adding the stringref extension and RFC 8949 §6.1 JSON conversion. It is the only package allowed to import fxamacker/cbor.
package cbor

import (
	"bytes"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"maps"
	"math"
	"slices"
	"strconv"

	fxcbor "github.com/fxamacker/cbor/v2"

	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
)

type (
	// Tag is a tagged data item: Decode yields it for tags without a Go type, and Encode writes it as tag Number around Content.
	Tag = fxcbor.Tag

	// SimpleValue is a simple value other than false, true, null and undefined.
	SimpleValue = fxcbor.SimpleValue

	// ByteString is a byte string used as a map key, since []byte cannot key a Go map.
	ByteString = fxcbor.ByteString
)

const (
	tagStringRef          = 25
	tagStringRefNamespace = 256
	maxNestingDepth       = 32
	// maxStringRefBytes caps the bytes stringrefs may add when resolved, so a few-byte reference cannot copy a long string without bound.
	maxStringRefBytes = 1 << 22
)

var (
	encMode fxcbor.EncMode
	decMode fxcbor.DecMode
)

func init() {
	var err error
	encOptions := fxcbor.CoreDetEncOptions()
	encOptions.Time, encOptions.TimeTag = fxcbor.TimeUnixDynamic, fxcbor.EncTagRequired
	if encMode, err = encOptions.EncMode(); err != nil {
		panic(fmt.Sprintf("cbor: encoder options: %v", err))
	}
	decOptions := fxcbor.DecOptions{
		DupMapKey:       fxcbor.DupMapKeyEnforcedAPF,
		MaxNestedLevels: maxNestingDepth,
		BigIntDec:       fxcbor.BigIntDecodePointer,
	}
	if decMode, err = decOptions.DecMode(); err != nil {
		panic(fmt.Sprintf("cbor: decoder options: %v", err))
	}
}

// Encode returns the core deterministic encoding (RFC 8949 §4.2.1) of v.
func Encode(v any) ([]byte, error) {
	data, err := encMode.Marshal(v)
	if err != nil {
		return nil, fmt.Errorf("cbor: encode: %w", err)
	}
	return data, nil
}

// Decode parses one data item into v after resolving stringrefs; duplicate map keys and trailing bytes are errors.
func Decode(data []byte, v any) error {
	resolved, err := ResolveStringRefs(data)
	if err != nil {
		return fmt.Errorf("cbor: decode: %w", err)
	}
	if err := decMode.Unmarshal(resolved, v); err != nil {
		return fmt.Errorf("cbor: decode: %w", err)
	}
	return nil
}

// ResolveStringRefs rewrites data without stringref tags: each namespace tag 256 is dropped and each tag 25 replaced by the string it references, adding at most 4 MiB.
func ResolveStringRefs(data []byte) ([]byte, error) {
	budget := maxStringRefBytes
	out, n, err := resolve(nil, data, nil, 0, &budget)
	if err != nil {
		return nil, err
	}
	if n != len(data) {
		return nil, fmt.Errorf("%d trailing bytes", len(data)-n)
	}
	return out, nil
}

// resolve copies one data item from data to dst, tracking strings in namespace and charging referenced strings to budget; it returns the bytes consumed.
func resolve(dst, data []byte, namespace *[][]byte, depth int, budget *int) ([]byte, int, error) {
	if depth > maxNestingDepth {
		return nil, 0, fmt.Errorf("nesting exceeds %d levels", maxNestingDepth)
	}
	major, indefinite, arg, n, err := readHead(data)
	if err != nil {
		return nil, 0, err
	}

	switch major {
	case 0, 1:
		if indefinite {
			return nil, 0, fmt.Errorf("indefinite-length integer")
		}
		return append(dst, data[:n]...), n, nil

	case 2, 3:
		if indefinite {
			dst = append(dst, data[0])
			for i := 1; ; {
				if i >= len(data) {
					return nil, 0, fmt.Errorf("unterminated indefinite-length string")
				}
				if data[i] == 0xff {
					return append(dst, 0xff), i + 1, nil
				}
				chunkMajor, chunkIndefinite, chunkLen, chunkHead, err := readHead(data[i:])
				if err != nil {
					return nil, 0, err
				}
				if chunkMajor != major || chunkIndefinite || chunkLen > uint64(len(data)-i-chunkHead) {
					return nil, 0, fmt.Errorf("bad chunk in indefinite-length string")
				}
				end := i + chunkHead + int(chunkLen)
				dst = append(dst, data[i:end]...)
				i = end
			}
		}
		if arg > uint64(len(data)-n) {
			return nil, 0, fmt.Errorf("string of %d bytes is truncated", arg)
		}
		item := data[:n+int(arg)]
		if namespace != nil {
			index := len(*namespace)
			minLen := uint64(11)
			switch {
			case index < 24:
				minLen = 3
			case index < 256:
				minLen = 4
			case index < 65536:
				minLen = 5
			case uint64(index) < 1<<32:
				minLen = 7
			}
			if arg >= minLen {
				*namespace = append(*namespace, item)
			}
		}
		return append(dst, item...), len(item), nil

	case 4, 5:
		dst = append(dst, data[:n]...)
		i := n
		if indefinite {
			for {
				if i >= len(data) {
					return nil, 0, fmt.Errorf("unterminated indefinite-length container")
				}
				if data[i] == 0xff {
					return append(dst, 0xff), i + 1, nil
				}
				var m int
				dst, m, err = resolve(dst, data[i:], namespace, depth+1, budget)
				if err != nil {
					return nil, 0, err
				}
				i += m
			}
		}
		count := arg
		if major == 5 {
			var overflow bool
			if count, overflow = ops.SafeMulUint64(count, 2); overflow {
				return nil, 0, fmt.Errorf("map of %d pairs is truncated", arg)
			}
		}
		if count > uint64(len(data)-i) {
			return nil, 0, fmt.Errorf("container of %d items is truncated", arg)
		}
		for range count {
			var m int
			dst, m, err = resolve(dst, data[i:], namespace, depth+1, budget)
			if err != nil {
				return nil, 0, err
			}
			i += m
		}
		return dst, i, nil

	case 6:
		if indefinite {
			return nil, 0, fmt.Errorf("indefinite-length tag")
		}
		switch arg {
		case tagStringRefNamespace:
			var inner [][]byte
			var m int
			dst, m, err = resolve(dst, data[n:], &inner, depth+1, budget)
			if err != nil {
				return nil, 0, err
			}
			return dst, n + m, nil
		case tagStringRef:
			if namespace == nil {
				return nil, 0, fmt.Errorf("stringref outside a stringref namespace")
			}
			indexMajor, indexIndefinite, index, indexHead, err := readHead(data[n:])
			if err != nil {
				return nil, 0, err
			}
			if indexMajor != 0 || indexIndefinite {
				return nil, 0, fmt.Errorf("stringref index is not an unsigned integer")
			}
			if index >= uint64(len(*namespace)) {
				return nil, 0, fmt.Errorf("stringref %d out of %d strings", index, len(*namespace))
			}
			ref := (*namespace)[index]
			if len(ref) > *budget {
				return nil, 0, fmt.Errorf("stringrefs expand past %d bytes", maxStringRefBytes)
			}
			*budget -= len(ref)
			return append(dst, ref...), n + indexHead, nil
		}
		var m int
		dst, m, err = resolve(append(dst, data[:n]...), data[n:], namespace, depth+1, budget)
		if err != nil {
			return nil, 0, err
		}
		return dst, n + m, nil
	}

	if indefinite {
		return nil, 0, fmt.Errorf("unexpected break")
	}
	return append(dst, data[:n]...), n, nil
}

// readHead reads an initial byte and its argument; indefinite reports additional information 31.
func readHead(data []byte) (byte, bool, uint64, int, error) {
	if len(data) == 0 {
		return 0, false, 0, 0, fmt.Errorf("unexpected end of data")
	}
	major, info := data[0]>>5, data[0]&0x1f
	switch {
	case info < 24:
		return major, false, uint64(info), 1, nil
	case info == 31:
		if major == 0 || major == 1 || major == 6 {
			return 0, false, 0, 0, fmt.Errorf("additional information 31 on major type %d", major)
		}
		return major, true, 0, 1, nil
	case info > 27:
		return 0, false, 0, 0, fmt.Errorf("reserved additional information %d", info)
	}
	size := 1 << (info - 24)
	if len(data) < 1+size {
		return 0, false, 0, 0, fmt.Errorf("unexpected end of data")
	}
	arg, _ := ops.Uint64FromBytes(data[1 : 1+size])
	return major, false, arg, 1 + size, nil
}

// ToJSON converts one data item to JSON following RFC 8949 §6.1: byte strings and bignums become base64url, non-finite floats and other simple values null, and tags are dropped.
func ToJSON(data []byte) ([]byte, error) {
	resolved, err := ResolveStringRefs(data)
	if err != nil {
		return nil, fmt.Errorf("cbor: toJSON: %w", err)
	}
	var valid any
	if err := decMode.Unmarshal(resolved, &valid); err != nil {
		return nil, fmt.Errorf("cbor: toJSON: %w", err)
	}
	var out bytes.Buffer
	if err := writeJSON(&out, resolved, -1); err != nil {
		return nil, fmt.Errorf("cbor: toJSON: %w", err)
	}
	return out.Bytes(), nil
}

// writeJSON writes item as JSON; hint is the expected-later encoding tag (21-23) in effect for byte strings, or -1.
func writeJSON(out *bytes.Buffer, item fxcbor.RawMessage, hint int) error {
	switch item[0] >> 5 {
	case 0, 1:
		var n any
		if err := decMode.Unmarshal(item, &n); err != nil {
			return err
		}
		_, _ = fmt.Fprint(out, n)
		return nil

	case 2:
		var b []byte
		if err := decMode.Unmarshal(item, &b); err != nil {
			return err
		}
		encoded := base64.RawURLEncoding.EncodeToString(b)
		switch hint {
		case 22:
			encoded = base64.StdEncoding.EncodeToString(b)
		case 23:
			encoded = hex.EncodeToString(b)
		}
		return writeJSONString(out, encoded)

	case 3:
		var s string
		if err := decMode.Unmarshal(item, &s); err != nil {
			return err
		}
		return writeJSONString(out, s)

	case 4:
		var elements []fxcbor.RawMessage
		if err := decMode.Unmarshal(item, &elements); err != nil {
			return err
		}
		out.WriteByte('[')
		for i, element := range elements {
			if i > 0 {
				out.WriteByte(',')
			}
			if err := writeJSON(out, element, hint); err != nil {
				return err
			}
		}
		out.WriteByte(']')
		return nil

	case 5:
		var members map[string]fxcbor.RawMessage
		if err := decMode.Unmarshal(item, &members); err != nil {
			return fmt.Errorf("map: %w", err)
		}
		out.WriteByte('{')
		for i, key := range slices.Sorted(maps.Keys(members)) {
			if i > 0 {
				out.WriteByte(',')
			}
			if err := writeJSONString(out, key); err != nil {
				return err
			}
			out.WriteByte(':')
			if err := writeJSON(out, members[key], hint); err != nil {
				return err
			}
		}
		out.WriteByte('}')
		return nil

	case 6:
		_, _, number, n, err := readHead(item)
		if err != nil {
			return err
		}
		content := item[n:]
		switch number {
		case 2, 3:
			var magnitude []byte
			if err := decMode.Unmarshal(content, &magnitude); err != nil {
				return fmt.Errorf("bignum content: %w", err)
			}
			prefix := ""
			if number == 3 {
				prefix = "~"
			}
			return writeJSONString(out, prefix+base64.RawURLEncoding.EncodeToString(magnitude))
		case 21, 22, 23:
			return writeJSON(out, content, int(number))
		}
		return writeJSON(out, content, hint)
	}

	var simple any
	if err := decMode.Unmarshal(item, &simple); err != nil {
		return err
	}
	switch value := simple.(type) {
	case bool:
		out.WriteString(strconv.FormatBool(value))
	case float64:
		if math.IsNaN(value) || math.IsInf(value, 0) {
			out.WriteString("null")
		} else {
			out.WriteString(strconv.FormatFloat(value, 'g', -1, 64))
		}
	default:
		out.WriteString("null")
	}
	return nil
}

// writeJSONString writes s as a JSON string, escaping only what RFC 8259 requires.
func writeJSONString(out *bytes.Buffer, s string) error {
	encoder := json.NewEncoder(out)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(s); err != nil {
		return err
	}
	out.Truncate(out.Len() - 1)
	return nil
}
