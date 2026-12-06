package erc173

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

// InterfaceID is IERC173's ERC-165 id, owner() XOR transferOwnership(address).
var InterfaceID = [4]byte{0x7f, 0x58, 0x28, 0xd0}

var transferOwnershipFn = abi.NewFunction("transferOwnership", abi.NewTypes(abi.Address), nil)

// ownershipTransferredEvent is IERC173's OwnershipTransferred; both owners are indexed.
var ownershipTransferredEvent = abi.NewEvent("OwnershipTransferred", []abi.EventParam{
	{Type: abi.Address, Indexed: true},
	{Type: abi.Address, Indexed: true},
}, false)

// OpenZeppelin Ownable custom errors, for decoding reverts.
var (
	errOwnableUnauthorizedAccount = abi.NewError("OwnableUnauthorizedAccount", abi.NewTypes(abi.Address))
	errOwnableInvalidOwner        = abi.NewError("OwnableInvalidOwner", abi.NewTypes(abi.Address))
)

// ErrUnauthorizedAccount, etc. mirror OpenZeppelin Ownable's custom errors, for errors.Is.
var (
	ErrUnauthorizedAccount = errors.New("caller is not the owner")
	ErrInvalidOwner        = errors.New("invalid owner")
	ErrUnknown             = errors.New("unknown revert")
)

// EncodeTransferOwnership returns the calldata for transferOwnership(newOwner); the zero address is allowed since ERC-173 renounces with it.
func EncodeTransferOwnership(newOwner *types.Address) ([]byte, error) {
	if newOwner == nil {
		return nil, fmt.Errorf("erc173: encodeTransferOwnership: newOwner is nil")
	}
	data, err := transferOwnershipFn.EncodeCall(newOwner)
	if err != nil {
		return nil, fmt.Errorf("erc173: encodeTransferOwnership: %w", err)
	}
	return data, nil
}

// MapRevertError maps OpenZeppelin Ownable's custom errors to their sentinels and any other revert to ErrUnknown; a transport failure is returned unchanged.
func MapRevertError(err error) error {
	if rpcErr, ok := errors.AsType[*rpc.ResponseError](err); ok && rpcErr == nil {
		return nil
	}

	rpcErr, ok := errors.AsType[*rpc.ResponseError](err)
	if !ok || len(rpcErr.Data) == 0 {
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
	case errOwnableUnauthorizedAccount.Selector():
		return fmt.Errorf("%w: %w", ErrUnauthorizedAccount, err)
	case errOwnableInvalidOwner.Selector():
		return fmt.Errorf("%w: %w", ErrInvalidOwner, err)
	default:
		return fmt.Errorf("%w: %w", ErrUnknown, err)
	}
}
