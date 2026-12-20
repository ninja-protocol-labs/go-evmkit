package erc5192

import (
	"errors"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc721"
)

var lockedFn = abi.NewFunction("locked", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Bool))

// InterfaceID is IERC5192's ERC-165 interface id, locked's selector.
var InterfaceID = erc165.InterfaceID{0xb4, 0x5a, 0x3c, 0x0e}

// Events from IERC5192, for decoding logs via Event.Decode.
var (
	lockedEvent = abi.NewEvent("Locked", []abi.EventParam{
		{Type: abi.Uint256},
	}, false)
	unlockedEvent = abi.NewEvent("Unlocked", []abi.EventParam{
		{Type: abi.Uint256},
	}, false)
)

// ErrUnknown marks a revert neither ERC-5192 nor ERC-721 defines, such as an implementation's own locked-transfer error.
var ErrUnknown = errors.New("unknown revert")

// EncodeLocked returns the calldata for locked(tokenId).
func EncodeLocked(tokenID *big.Int) ([]byte, error) {
	data, err := lockedFn.EncodeCall(tokenID)
	if err != nil {
		return nil, fmt.Errorf("erc5192: encodeLocked: %w", err)
	}
	return data, nil
}

// DecodeLocked decodes the bool locked returned.
func DecodeLocked(data []byte) (bool, error) {
	out, err := lockedFn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("erc5192: decodeLocked: %w", err)
	}
	return out, nil
}

// MapRevertError maps ERC-721 errors through erc721.MapRevertError, since ERC-5192 defines none, and any other revert to ErrUnknown.
func MapRevertError(err error) error {
	mapped := erc721.MapRevertError(err)
	if errors.Is(mapped, erc721.ErrUnknown) {
		return fmt.Errorf("%w: %w", ErrUnknown, err)
	}
	return mapped
}
