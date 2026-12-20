package eip205

import (
	"bytes"
	"compress/zlib"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"math/big"
	"strconv"
	"strings"

	"github.com/ninja-protocol-labs/go-evmkit/core/cbor"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
)

// ABI encodings EIP-205 defines, one bit each.
const (
	ContentTypeJSON     uint64 = 1
	ContentTypeZlibJSON uint64 = 2
	ContentTypeCBOR     uint64 = 4
	ContentTypeURI      uint64 = 8
)

// maxABISize bounds zlib JSON on both sides, far above the 9450-byte DAO ABI the spec calls the largest.
const maxABISize = 1 << 22

var (
	// ErrUnexpectedContentType is returned when a resolver answers with a content type that is not one of the requested bits.
	ErrUnexpectedContentType = errors.New("eip205: unexpected content type")
	// ErrUnsupportedContentType is returned by ABIToJSON and ABIFromJSON for URI and unknown encodings.
	ErrUnsupportedContentType = errors.New("eip205: unsupported content type")
	// ErrInvalidABI is returned for data that is not valid in its encoding.
	ErrInvalidABI = errors.New("eip205: invalid ABI")
)

// ABIToJSON decodes data stored in contentType to JSON, where CBOR may use the stringref extension and URI data is the URI itself.
func ABIToJSON(contentType uint64, data []byte) ([]byte, error) {
	switch contentType {
	case ContentTypeJSON:
		if !json.Valid(data) {
			return nil, fmt.Errorf("%w: JSON is malformed", ErrInvalidABI)
		}
		return bytes.Clone(data), nil

	case ContentTypeZlibJSON:
		compressed := bytes.NewReader(data)
		inflater, err := zlib.NewReader(compressed)
		if err != nil {
			return nil, fmt.Errorf("%w: zlib: %w", ErrInvalidABI, err)
		}
		out, err := io.ReadAll(io.LimitReader(inflater, maxABISize+1))
		closeErr := inflater.Close()
		if err != nil {
			return nil, fmt.Errorf("%w: zlib: %w", ErrInvalidABI, err)
		}
		if closeErr != nil {
			return nil, fmt.Errorf("%w: zlib: %w", ErrInvalidABI, closeErr)
		}
		if len(out) > maxABISize {
			return nil, fmt.Errorf("%w: zlib: inflates past %d bytes", ErrInvalidABI, maxABISize)
		}
		if compressed.Len() != 0 {
			return nil, fmt.Errorf("%w: zlib: %d bytes after the stream", ErrInvalidABI, compressed.Len())
		}
		if !json.Valid(out) {
			return nil, fmt.Errorf("%w: inflated JSON is malformed", ErrInvalidABI)
		}
		return out, nil

	case ContentTypeCBOR:
		out, err := cbor.ToJSON(data)
		if err != nil {
			return nil, fmt.Errorf("%w: %w", ErrInvalidABI, err)
		}
		return out, nil
	}
	return nil, fmt.Errorf("%w: %#x", ErrUnsupportedContentType, contentType)
}

// ABIFromJSON encodes a JSON ABI for storage as contentType, using core deterministic CBOR without stringrefs.
func ABIFromJSON(contentType uint64, data []byte) ([]byte, error) {
	if contentType != ContentTypeJSON && contentType != ContentTypeZlibJSON && contentType != ContentTypeCBOR {
		return nil, fmt.Errorf("%w: %#x", ErrUnsupportedContentType, contentType)
	}
	if !json.Valid(data) {
		return nil, fmt.Errorf("%w: JSON is malformed", ErrInvalidABI)
	}

	switch contentType {
	case ContentTypeJSON:
		return bytes.Clone(data), nil

	case ContentTypeZlibJSON:
		if len(data) > maxABISize {
			return nil, fmt.Errorf("%w: zlib: JSON is %d bytes, past %d", ErrInvalidABI, len(data), maxABISize)
		}
		var out bytes.Buffer
		deflater, err := zlib.NewWriterLevel(&out, zlib.BestCompression)
		if err != nil {
			return nil, fmt.Errorf("eip205: abiFromJSON: %w", err)
		}
		_, err = deflater.Write(data)
		closeErr := deflater.Close()
		if err != nil {
			return nil, fmt.Errorf("eip205: abiFromJSON: %w", err)
		}
		if closeErr != nil {
			return nil, fmt.Errorf("eip205: abiFromJSON: %w", closeErr)
		}
		return out.Bytes(), nil
	}

	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidABI, err)
	}
	value, err := jsonNumbersToCBOR(value)
	if err != nil {
		return nil, err
	}
	out, err := cbor.Encode(value)
	if err != nil {
		return nil, fmt.Errorf("eip205: abiFromJSON: %w", err)
	}
	return out, nil
}

// jsonNumbersToCBOR replaces json.Numbers with integers where exact, else float64, so they encode as CBOR numbers.
func jsonNumbersToCBOR(value any) (any, error) {
	switch v := value.(type) {
	case json.Number:
		if n, ok := new(big.Int).SetString(v.String(), 10); ok {
			if ops.BigIsZero(n) && strings.HasPrefix(v.String(), "-") {
				return math.Copysign(0, -1), nil
			}
			return n, nil
		}
		f, err := strconv.ParseFloat(v.String(), 64)
		if err != nil {
			return nil, fmt.Errorf("%w: number %s: %w", ErrInvalidABI, v, err)
		}
		return f, nil
	case []any:
		for i := range v {
			converted, err := jsonNumbersToCBOR(v[i])
			if err != nil {
				return nil, err
			}
			v[i] = converted
		}
	case map[string]any:
		for key, member := range v {
			converted, err := jsonNumbersToCBOR(member)
			if err != nil {
				return nil, err
			}
			v[key] = converted
		}
	}
	return value, nil
}
