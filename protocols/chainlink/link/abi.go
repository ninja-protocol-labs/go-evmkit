package link

import (
	"errors"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
)

// Function signatures from IERC677 and IERC677Receiver.
var (
	transferAndCallFn = abi.NewFunction("transferAndCall", abi.NewTypes(abi.Address, abi.Uint256, abi.Bytes), abi.NewTypes(abi.Bool))
	onTokenTransferFn = abi.NewFunction("onTokenTransfer", abi.NewTypes(abi.Address, abi.Uint256, abi.Bytes), nil)
)

// transferEvent is IERC677's Transfer, emitted next to the ERC-20 Transfer and told apart from it by its data argument.
var transferEvent = abi.NewEvent("Transfer", []abi.EventParam{
	{Type: abi.Address, Indexed: true},
	{Type: abi.Address, Indexed: true},
	{Type: abi.Uint256},
	{Type: abi.Bytes},
}, false)

// revertReasons maps the revert strings of the v0.8 and bridged LINK tokens to the erc20 sentinels.
// Old v0.4 tokens (Ethereum, BSC, Polygon) give no reason and fall back to ErrReverted.
var revertReasons = map[string]error{
	"ERC20: transfer amount exceeds balance":               erc20.ErrInsufficientBalance,
	"ERC20: transfer to the zero address":                  erc20.ErrInvalidReceiver,
	"LinkToken: transfer/approve to this contract address": erc20.ErrInvalidReceiver,
}

// ErrReverted marks a revert without data: a receiver without onTokenTransfer, a transfer to the token itself, or a failure of an old v0.4 token.
var ErrReverted = errors.New("reverted without reason")

// EncodeTransferAndCall returns the calldata for transferAndCall(to, amount, data).
func EncodeTransferAndCall(to *types.Address, amount *big.Int, data []byte) ([]byte, error) {
	calldata, err := transferAndCallFn.EncodeCall(to, amount, data)
	if err != nil {
		return nil, fmt.Errorf("link: encodeTransferAndCall: %w", err)
	}
	return calldata, nil
}

// DecodeTransferAndCall decodes the return data of transferAndCall.
func DecodeTransferAndCall(data []byte) (bool, error) {
	ok, err := transferAndCallFn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("link: decodeTransferAndCall: %w", err)
	}
	return ok, nil
}

// EncodeOnTokenTransfer returns the calldata the token sends a receiving contract: onTokenTransfer(sender, amount, data).
func EncodeOnTokenTransfer(sender *types.Address, amount *big.Int, data []byte) ([]byte, error) {
	calldata, err := onTokenTransferFn.EncodeCall(sender, amount, data)
	if err != nil {
		return nil, fmt.Errorf("link: encodeOnTokenTransfer: %w", err)
	}
	return calldata, nil
}

// MapRevertError wraps err with an erc20 sentinel for ERC-6093 errors and the revert strings LINK gives, ErrReverted for a revert without data, or erc20.ErrUnknown for other revert data.
// Old v0.4 tokens fail an over-balance transfer with an invalid opcode or out of gas, which is not a revert and comes back unchanged.
func MapRevertError(err error) error {
	rpcErr, ok := errors.AsType[*rpc.ResponseError](err)
	if ok && rpcErr == nil {
		return nil
	}
	if !ok {
		return err
	}

	data, hasData := rpcErr.RevertData()
	if !hasData {
		if rpcErr.Reverted() {
			return fmt.Errorf("%w: %w", ErrReverted, err)
		}
		return err
	}

	if reason, decodeErr := abi.DecodeRevert(data); decodeErr == nil {
		if sentinel, ok := revertReasons[reason]; ok {
			return fmt.Errorf("%w: %w", sentinel, err)
		}
	}
	return erc20.MapRevertError(err)
}
