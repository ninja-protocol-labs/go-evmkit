package erc6372

import (
	"encoding/json"
	"errors"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

var (
	clockFn     = abi.NewFunction("clock", nil, abi.NewTypes(abi.Uint48))
	clockModeFn = abi.NewFunction("CLOCK_MODE", nil, abi.NewTypes(abi.String))
)

// OpenZeppelin ERC6372Utils custom error, for decoding reverts.
var errInconsistentClock = abi.NewError("ERC6372InconsistentClock", nil)

// ErrInconsistentClock, etc. mirror OpenZeppelin's ERC-6372 custom errors, for errors.Is.
var (
	ErrInconsistentClock = errors.New("clock does not match the mode CLOCK_MODE reports")
	ErrUnknown           = errors.New("unknown revert")
)

// EncodeClock returns the calldata for clock().
func EncodeClock() []byte {
	return clockFn.SelectorBytes()
}

// DecodeClock decodes the uint48 timepoint clock returned.
func DecodeClock(data []byte) (uint64, error) {
	out, err := clockFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return 0, fmt.Errorf("erc6372: decodeClock: %w", err)
	}
	return out.Uint64(), nil
}

// EncodeClockMode returns the calldata for CLOCK_MODE().
func EncodeClockMode() []byte {
	return clockModeFn.SelectorBytes()
}

// DecodeClockMode decodes the string CLOCK_MODE returned.
func DecodeClockMode(data []byte) (string, error) {
	out, err := clockModeFn.DecodeSingleReturn[string](data)
	if err != nil {
		return "", fmt.Errorf("erc6372: decodeClockMode: %w", err)
	}
	return out, nil
}

// MapRevertError maps OpenZeppelin's ERC6372InconsistentClock to its sentinel and any other revert to ErrUnknown; a transport failure is returned unchanged.
func MapRevertError(err error) error {
	if rpcErr, ok := errors.AsType[*rpc.ResponseError](err); ok && rpcErr == nil {
		return nil
	}

	var rpcErr *rpc.ResponseError
	if !errors.As(err, &rpcErr) || len(rpcErr.Data) == 0 {
		return err
	}

	var hexData string
	if jsonErr := json.Unmarshal(rpcErr.Data, &hexData); jsonErr != nil {
		return err
	}

	data, decErr := encoding.Hex.Decode(hexData)
	if decErr != nil || len(data) < 4 {
		return err
	}

	var sel abi.Selector
	copy(sel[:], data[:4])

	switch sel {
	case errInconsistentClock.Selector():
		return fmt.Errorf("%w: %w", ErrInconsistentClock, err)
	default:
		return fmt.Errorf("%w: %w", ErrUnknown, err)
	}
}
