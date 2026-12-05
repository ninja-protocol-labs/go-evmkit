package erc1363

import (
	"encoding/json"
	"errors"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

var (
	transferAndCallFn             = abi.NewFunction("transferAndCall", abi.NewTypes(abi.Address, abi.Uint256), abi.NewTypes(abi.Bool))
	transferAndCallWithDataFn     = abi.NewFunction("transferAndCall", abi.NewTypes(abi.Address, abi.Uint256, abi.Bytes), abi.NewTypes(abi.Bool))
	transferFromAndCallFn         = abi.NewFunction("transferFromAndCall", abi.NewTypes(abi.Address, abi.Address, abi.Uint256), abi.NewTypes(abi.Bool))
	transferFromAndCallWithDataFn = abi.NewFunction("transferFromAndCall", abi.NewTypes(abi.Address, abi.Address, abi.Uint256, abi.Bytes), abi.NewTypes(abi.Bool))
	approveAndCallFn              = abi.NewFunction("approveAndCall", abi.NewTypes(abi.Address, abi.Uint256), abi.NewTypes(abi.Bool))
	approveAndCallWithDataFn      = abi.NewFunction("approveAndCall", abi.NewTypes(abi.Address, abi.Uint256, abi.Bytes), abi.NewTypes(abi.Bool))
	onTransferReceivedFn          = abi.NewFunction("onTransferReceived", abi.NewTypes(abi.Address, abi.Address, abi.Uint256, abi.Bytes), abi.NewTypes(abi.Bytes4))
	onApprovalReceivedFn          = abi.NewFunction("onApprovalReceived", abi.NewTypes(abi.Address, abi.Uint256, abi.Bytes), abi.NewTypes(abi.Bytes4))
)

// InterfaceID is the ERC-165 id an ERC-1363 token reports: the XOR of its six selectors.
var InterfaceID = [4]byte{0xb0, 0x20, 0x2a, 0x11}

// ReceiverInterfaceID is IERC1363Receiver's id and the magic value onTransferReceived returns to accept a transfer.
var ReceiverInterfaceID = [4]byte{0x88, 0xa7, 0xca, 0x5c}

// SpenderInterfaceID is IERC1363Spender's id and the magic value onApprovalReceived returns to accept an approval.
var SpenderInterfaceID = [4]byte{0x7b, 0x04, 0xa2, 0xd0}

// OpenZeppelin ERC1363 and ERC1363Utils custom errors, for decoding reverts.
var (
	errTransferFailed     = abi.NewError("ERC1363TransferFailed", abi.NewTypes(abi.Address, abi.Uint256))
	errTransferFromFailed = abi.NewError("ERC1363TransferFromFailed", abi.NewTypes(abi.Address, abi.Address, abi.Uint256))
	errApproveFailed      = abi.NewError("ERC1363ApproveFailed", abi.NewTypes(abi.Address, abi.Uint256))
	errInvalidReceiver    = abi.NewError("ERC1363InvalidReceiver", abi.NewTypes(abi.Address))
	errInvalidSpender     = abi.NewError("ERC1363InvalidSpender", abi.NewTypes(abi.Address))
)

// ErrTransferFailed, etc. mirror OpenZeppelin ERC1363's custom errors, for errors.Is.
var (
	ErrTransferFailed     = errors.New("token transfer returned false")
	ErrTransferFromFailed = errors.New("token transferFrom returned false")
	ErrApproveFailed      = errors.New("token approve returned false")
	ErrInvalidReceiver    = errors.New("receiver has no code, reverted without data, or did not return the onTransferReceived magic value")
	ErrInvalidSpender     = errors.New("spender has no code, reverted without data, or did not return the onApprovalReceived magic value")
	ErrUnknown            = errors.New("unknown revert")
)

// EncodeTransferAndCall returns the calldata for transferAndCall(to, amount).
func EncodeTransferAndCall(to *types.Address, amount *big.Int) ([]byte, error) {
	data, err := transferAndCallFn.EncodeCall(to, amount)
	if err != nil {
		return nil, fmt.Errorf("erc1363: encodeTransferAndCall: %w", err)
	}
	return data, nil
}

// DecodeTransferAndCall decodes the bool transferAndCall(to, amount) returned.
func DecodeTransferAndCall(data []byte) (bool, error) {
	out, err := transferAndCallFn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("erc1363: decodeTransferAndCall: %w", err)
	}
	return out, nil
}

// EncodeTransferAndCallWithData returns the calldata for transferAndCall(to, amount, data).
func EncodeTransferAndCallWithData(to *types.Address, amount *big.Int, data []byte) ([]byte, error) {
	data, err := transferAndCallWithDataFn.EncodeCall(to, amount, data)
	if err != nil {
		return nil, fmt.Errorf("erc1363: encodeTransferAndCallWithData: %w", err)
	}
	return data, nil
}

// DecodeTransferAndCallWithData decodes the bool transferAndCall(to, amount, data) returned.
func DecodeTransferAndCallWithData(data []byte) (bool, error) {
	out, err := transferAndCallWithDataFn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("erc1363: decodeTransferAndCallWithData: %w", err)
	}
	return out, nil
}

// EncodeTransferFromAndCall returns the calldata for transferFromAndCall(from, to, amount).
func EncodeTransferFromAndCall(from *types.Address, to *types.Address, amount *big.Int) ([]byte, error) {
	data, err := transferFromAndCallFn.EncodeCall(from, to, amount)
	if err != nil {
		return nil, fmt.Errorf("erc1363: encodeTransferFromAndCall: %w", err)
	}
	return data, nil
}

// DecodeTransferFromAndCall decodes the bool transferFromAndCall(from, to, amount) returned.
func DecodeTransferFromAndCall(data []byte) (bool, error) {
	out, err := transferFromAndCallFn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("erc1363: decodeTransferFromAndCall: %w", err)
	}
	return out, nil
}

// EncodeTransferFromAndCallWithData returns the calldata for transferFromAndCall(from, to, amount, data).
func EncodeTransferFromAndCallWithData(from *types.Address, to *types.Address, amount *big.Int, data []byte) ([]byte, error) {
	data, err := transferFromAndCallWithDataFn.EncodeCall(from, to, amount, data)
	if err != nil {
		return nil, fmt.Errorf("erc1363: encodeTransferFromAndCallWithData: %w", err)
	}
	return data, nil
}

// DecodeTransferFromAndCallWithData decodes the bool transferFromAndCall(from, to, amount, data) returned.
func DecodeTransferFromAndCallWithData(data []byte) (bool, error) {
	out, err := transferFromAndCallWithDataFn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("erc1363: decodeTransferFromAndCallWithData: %w", err)
	}
	return out, nil
}

// EncodeApproveAndCall returns the calldata for approveAndCall(spender, amount).
func EncodeApproveAndCall(spender *types.Address, amount *big.Int) ([]byte, error) {
	data, err := approveAndCallFn.EncodeCall(spender, amount)
	if err != nil {
		return nil, fmt.Errorf("erc1363: encodeApproveAndCall: %w", err)
	}
	return data, nil
}

// DecodeApproveAndCall decodes the bool approveAndCall(spender, amount) returned.
func DecodeApproveAndCall(data []byte) (bool, error) {
	out, err := approveAndCallFn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("erc1363: decodeApproveAndCall: %w", err)
	}
	return out, nil
}

// EncodeApproveAndCallWithData returns the calldata for approveAndCall(spender, amount, data).
func EncodeApproveAndCallWithData(spender *types.Address, amount *big.Int, data []byte) ([]byte, error) {
	data, err := approveAndCallWithDataFn.EncodeCall(spender, amount, data)
	if err != nil {
		return nil, fmt.Errorf("erc1363: encodeApproveAndCallWithData: %w", err)
	}
	return data, nil
}

// DecodeApproveAndCallWithData decodes the bool approveAndCall(spender, amount, data) returned.
func DecodeApproveAndCallWithData(data []byte) (bool, error) {
	out, err := approveAndCallWithDataFn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("erc1363: decodeApproveAndCallWithData: %w", err)
	}
	return out, nil
}

// EncodeOnTransferReceived returns the calldata a token sends to a receiver: onTransferReceived(operator, from, value, data).
func EncodeOnTransferReceived(operator, from *types.Address, value *big.Int, data []byte) ([]byte, error) {
	out, err := onTransferReceivedFn.EncodeCall(operator, from, value, data)
	if err != nil {
		return nil, fmt.Errorf("erc1363: encodeOnTransferReceived: %w", err)
	}
	return out, nil
}

// DecodeOnTransferReceived decodes the bytes4 a receiver returned; it accepts only if that equals ReceiverInterfaceID.
func DecodeOnTransferReceived(data []byte) ([4]byte, error) {
	out, err := onTransferReceivedFn.DecodeSingleReturn[[]byte](data)
	if err != nil {
		return [4]byte{}, fmt.Errorf("erc1363: decodeOnTransferReceived: %w", err)
	}
	return [4]byte(out), nil
}

// EncodeOnApprovalReceived returns the calldata a token sends to a spender: onApprovalReceived(owner, value, data).
func EncodeOnApprovalReceived(owner *types.Address, value *big.Int, data []byte) ([]byte, error) {
	out, err := onApprovalReceivedFn.EncodeCall(owner, value, data)
	if err != nil {
		return nil, fmt.Errorf("erc1363: encodeOnApprovalReceived: %w", err)
	}
	return out, nil
}

// DecodeOnApprovalReceived decodes the bytes4 a spender returned; it accepts only if that equals SpenderInterfaceID.
func DecodeOnApprovalReceived(data []byte) ([4]byte, error) {
	out, err := onApprovalReceivedFn.DecodeSingleReturn[[]byte](data)
	if err != nil {
		return [4]byte{}, fmt.Errorf("erc1363: decodeOnApprovalReceived: %w", err)
	}
	return [4]byte(out), nil
}

// MapRevertError maps OpenZeppelin ERC1363's custom errors to sentinels, falling through to erc20.MapRevertError; a receiver's own revert data bubbles up as ErrUnknown.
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
	case errTransferFailed.Selector():
		return fmt.Errorf("%w: %w", ErrTransferFailed, err)
	case errTransferFromFailed.Selector():
		return fmt.Errorf("%w: %w", ErrTransferFromFailed, err)
	case errApproveFailed.Selector():
		return fmt.Errorf("%w: %w", ErrApproveFailed, err)
	case errInvalidReceiver.Selector():
		return fmt.Errorf("%w: %w", ErrInvalidReceiver, err)
	case errInvalidSpender.Selector():
		return fmt.Errorf("%w: %w", ErrInvalidSpender, err)
	}

	mapped := erc20.MapRevertError(err)
	if errors.Is(mapped, erc20.ErrUnknown) {
		return fmt.Errorf("%w: %w", ErrUnknown, err)
	}
	return mapped
}
