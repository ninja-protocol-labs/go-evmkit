package erc2981

import (
	"encoding/json"
	"errors"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

var royaltyInfoFn = abi.NewFunction("royaltyInfo", abi.NewTypes(abi.Uint256, abi.Uint256), abi.NewTypes(abi.Address, abi.Uint256))

// InterfaceID is IERC2981's ERC-165 interface id, royaltyInfo's selector.
var InterfaceID = [4]byte{0x2a, 0x55, 0x20, 0x5a}

// OpenZeppelin ERC2981 custom errors raised by its royalty setters, for decoding reverts.
var (
	errInvalidDefaultRoyalty         = abi.NewError("ERC2981InvalidDefaultRoyalty", abi.NewTypes(abi.Uint256, abi.Uint256))
	errInvalidDefaultRoyaltyReceiver = abi.NewError("ERC2981InvalidDefaultRoyaltyReceiver", abi.NewTypes(abi.Address))
	errInvalidTokenRoyalty           = abi.NewError("ERC2981InvalidTokenRoyalty", abi.NewTypes(abi.Uint256, abi.Uint256, abi.Uint256))
	errInvalidTokenRoyaltyReceiver   = abi.NewError("ERC2981InvalidTokenRoyaltyReceiver", abi.NewTypes(abi.Uint256, abi.Address))
)

// ErrInvalidDefaultRoyalty, etc. mirror OpenZeppelin's ERC2981 custom errors, for errors.Is.
var (
	ErrInvalidDefaultRoyalty         = errors.New("default royalty exceeds the fee denominator")
	ErrInvalidDefaultRoyaltyReceiver = errors.New("default royalty receiver is the zero address")
	ErrInvalidTokenRoyalty           = errors.New("token royalty exceeds the fee denominator")
	ErrInvalidTokenRoyaltyReceiver   = errors.New("token royalty receiver is the zero address")
	ErrUnknown                       = errors.New("unknown revert")
)

// EncodeRoyaltyInfo returns the calldata for royaltyInfo(tokenId, salePrice).
func EncodeRoyaltyInfo(tokenID, salePrice *big.Int) ([]byte, error) {
	data, err := royaltyInfoFn.EncodeCall(tokenID, salePrice)
	if err != nil {
		return nil, fmt.Errorf("erc2981: encodeRoyaltyInfo: %w", err)
	}
	return data, nil
}

// DecodeRoyaltyInfo decodes the (receiver, royaltyAmount) royaltyInfo returned.
func DecodeRoyaltyInfo(data []byte) (*RoyaltyInfo, error) {
	vals, err := royaltyInfoFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("erc2981: decodeRoyaltyInfo: %w", err)
	}
	receiver, ok := vals[0].(*types.Address)
	if !ok {
		return nil, fmt.Errorf("erc2981: decodeRoyaltyInfo: unexpected decoded type for receiver: %T", vals[0])
	}
	amount, ok := vals[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("erc2981: decodeRoyaltyInfo: unexpected decoded type for royaltyAmount: %T", vals[1])
	}
	return &RoyaltyInfo{
		Receiver: receiver,
		Amount:   amount,
	}, nil
}

// MapRevertError maps OpenZeppelin's ERC2981 setter errors to their sentinels and any other revert to ErrUnknown; a transport failure is returned unchanged.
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
	case errInvalidDefaultRoyalty.Selector():
		return fmt.Errorf("%w: %w", ErrInvalidDefaultRoyalty, err)
	case errInvalidDefaultRoyaltyReceiver.Selector():
		return fmt.Errorf("%w: %w", ErrInvalidDefaultRoyaltyReceiver, err)
	case errInvalidTokenRoyalty.Selector():
		return fmt.Errorf("%w: %w", ErrInvalidTokenRoyalty, err)
	case errInvalidTokenRoyaltyReceiver.Selector():
		return fmt.Errorf("%w: %w", ErrInvalidTokenRoyaltyReceiver, err)
	default:
		return fmt.Errorf("%w: %w", ErrUnknown, err)
	}
}
