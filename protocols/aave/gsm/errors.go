package gsm

import (
	"errors"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

// OpenZeppelin 5 custom errors the L2 GSMs and the stata tokens revert with on user calls.
var (
	errSafeCastOverflow         = abi.NewError("SafeCastOverflowedUintDowncast", abi.NewTypes(abi.Uint8, abi.Uint256))
	errERC20InsufficientBalance = abi.NewError("ERC20InsufficientBalance", abi.NewTypes(abi.Address, abi.Uint256, abi.Uint256))
	errERC20InsufficientAllow   = abi.NewError("ERC20InsufficientAllowance", abi.NewTypes(abi.Address, abi.Uint256, abi.Uint256))
	errERC20InvalidSender       = abi.NewError("ERC20InvalidSender", abi.NewTypes(abi.Address))
	errERC20InvalidReceiver     = abi.NewError("ERC20InvalidReceiver", abi.NewTypes(abi.Address))
)

// Sentinels for the GSM, GhoReserve and GsmRegistry reverts, matched with errors.Is after MapRevertError.
var (
	ErrFrozen                = errors.New("gsm frozen")
	ErrSeized                = errors.New("gsm seized")
	ErrZeroAddress           = errors.New("zero address")
	ErrSignatureExpired      = errors.New("signature deadline expired")
	ErrInvalidSignature      = errors.New("invalid signature")
	ErrInvalidAmount         = errors.New("invalid amount")
	ErrInsufficientLiquidity = errors.New("insufficient underlying liquidity")
	ErrExposureTooHigh       = errors.New("underlying exposure too high")
	ErrLimitExceeded         = errors.New("gho reserve limit exceeded")
	ErrTransferFailed        = errors.New("underlying transfer failed")
	ErrValueOutOfRange       = errors.New("value out of range")
	ErrInvalidIndex          = errors.New("invalid registry index")
	ErrUnknown               = errors.New("unknown revert")
)

var customErrors = map[abi.Selector]error{
	errSafeCastOverflow.Selector():         ErrValueOutOfRange,
	errERC20InsufficientBalance.Selector(): erc20.ErrInsufficientBalance,
	errERC20InsufficientAllow.Selector():   erc20.ErrInsufficientAllowance,
	errERC20InvalidSender.Selector():       erc20.ErrInvalidSender,
	errERC20InvalidReceiver.Selector():     erc20.ErrInvalidReceiver,
}

// revertReasons maps the GSM, GhoReserve, GsmRegistry, GPv2SafeERC20 and OpenZeppelin 4 SafeCast revert strings to sentinels.
var revertReasons = map[string]error{
	"GSM_FROZEN":                 ErrFrozen,
	"GSM_SEIZED":                 ErrSeized,
	"ZERO_ADDRESS_NOT_VALID":     ErrZeroAddress,
	"SIGNATURE_DEADLINE_EXPIRED": ErrSignatureExpired,
	"SIGNATURE_INVALID":          ErrInvalidSignature,
	"INVALID_AMOUNT":             ErrInvalidAmount,
	"INSUFFICIENT_AVAILABLE_EXOGENOUS_ASSET_LIQUIDITY": ErrInsufficientLiquidity,
	"EXOGENOUS_ASSET_EXPOSURE_TOO_HIGH":                ErrExposureTooHigh,
	"LIMIT_EXCEEDED":                                   ErrLimitExceeded,
	"INVALID_INDEX":                                    ErrInvalidIndex,
	"GPv2: failed transfer":                            ErrTransferFailed,
	"GPv2: failed transferFrom":                        ErrTransferFailed,
	"GPv2: not a contract":                             ErrTransferFailed,
	"GPv2: malformed transfer result":                  ErrTransferFailed,
	"SafeCast: value doesn't fit in 128 bits":          ErrValueOutOfRange,
}

// DecodeError maps a GSM revert string or an OpenZeppelin 5 custom error to its sentinel, else ErrUnknown with the reason or raw data.
func DecodeError(data []byte) error {
	if len(data) >= 4 {
		if sentinel, ok := customErrors[abi.Selector(data[:4])]; ok {
			return fmt.Errorf("%w: %s", sentinel, encoding.Hex.EncodePrefixed(data))
		}
	}
	reason, err := abi.DecodeRevert(data)
	if err != nil {
		return fmt.Errorf("%w: %s", ErrUnknown, abi.TruncateRevertData(data))
	}
	if sentinel, ok := revertReasons[reason]; ok {
		return sentinel
	}
	return fmt.Errorf("%w: %s", ErrUnknown, abi.TruncateRevertReason(reason))
}

// MapRevertError maps the revert data in an *rpc.ResponseError to its sentinel with DecodeError, keeping err in the chain.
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
		return err
	}

	return fmt.Errorf("%w: %w", DecodeError(data), err)
}
