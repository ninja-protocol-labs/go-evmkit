package erc173

import (
	"errors"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
)

// InterfaceID is IERC173's ERC-165 id, owner() XOR transferOwnership(address).
var InterfaceID = erc165.InterfaceID{0x7f, 0x58, 0x28, 0xd0}

var transferOwnershipFn = abi.NewFunction("transferOwnership", abi.NewTypes(abi.Address), nil)

// ownershipTransferredEvent is IERC173's OwnershipTransferred, with both owners indexed.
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

// EncodeTransferOwnership returns the calldata for transferOwnership(newOwner), allowing the zero address since ERC-173 renounces with it.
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

// MapRevertError maps OpenZeppelin Ownable's custom errors to their sentinels and any other revert to ErrUnknown, returning a transport failure unchanged.
func MapRevertError(err error) error {
	rpcErr, ok := errors.AsType[*rpc.ResponseError](err)
	if ok && rpcErr == nil {
		return nil
	}

	data, ok := rpcErr.RevertData()
	if !ok {
		return err
	}

	switch abi.Selector(data[:4]) {
	case errOwnableUnauthorizedAccount.Selector():
		return fmt.Errorf("%w: %w", ErrUnauthorizedAccount, err)
	case errOwnableInvalidOwner.Selector():
		return fmt.Errorf("%w: %w", ErrInvalidOwner, err)
	default:
		return fmt.Errorf("%w: %w", ErrUnknown, err)
	}
}
