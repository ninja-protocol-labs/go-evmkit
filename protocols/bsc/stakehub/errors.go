package stakehub

import (
	"errors"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

// StakeHub, StakeCredit and DoubleEndedQueue custom errors a delegator call can revert with.
var (
	errAlreadyPaused            = abi.NewError("AlreadyPaused", nil)
	errInBlackList              = abi.NewError("InBlackList", nil)
	errDelegationAmountTooSmall = abi.NewError("DelegationAmountTooSmall", nil)
	errOnlySelfDelegation       = abi.NewError("OnlySelfDelegation", nil)
	errValidatorNotExisted      = abi.NewError("ValidatorNotExisted", nil)
	errZeroShares               = abi.NewError("ZeroShares", nil)
	errSameValidator            = abi.NewError("SameValidator", nil)
	errSelfDelegationNotEnough  = abi.NewError("SelfDelegationNotEnough", nil)
	errTransferFailed           = abi.NewError("TransferFailed", nil)
	errInvalidRequest           = abi.NewError("InvalidRequest", nil)
	errInsufficientBalance      = abi.NewError("InsufficientBalance", nil)
	errNoUnbondRequest          = abi.NewError("NoUnbondRequest", nil)
	errNoClaimableUnbondRequest = abi.NewError("NoClaimableUnbondRequest", nil)
	errZeroAmount               = abi.NewError("ZeroAmount", nil)
	errZeroTotalShares          = abi.NewError("ZeroTotalShares", nil)
	errZeroTotalPooledBNB       = abi.NewError("ZeroTotalPooledBNB", nil)
	errTransferNotAllowed       = abi.NewError("TransferNotAllowed", nil)
	errApproveNotAllowed        = abi.NewError("ApproveNotAllowed", nil)
	errOutOfBounds              = abi.NewError("OutOfBounds", nil)
	errEmpty                    = abi.NewError("Empty", nil)
)

// Sentinels for the StakeHub and StakeCredit reverts, matched with errors.Is after MapRevertError.
var (
	ErrPaused                   = errors.New("stakehub paused")
	ErrBlackListed              = errors.New("sender is blacklisted")
	ErrDelegationAmountTooSmall = errors.New("delegation amount below minDelegationBNBChange")
	ErrValidatorJailed          = errors.New("validator is jailed, only self-delegation is allowed")
	ErrValidatorNotExisted      = errors.New("validator does not exist")
	ErrZeroShares               = errors.New("zero shares")
	ErrSameValidator            = errors.New("source and destination validator are the same")
	ErrSelfDelegationNotEnough  = errors.New("self-delegation below minSelfDelegationBNB")
	ErrTransferFailed           = errors.New("bnb transfer failed")
	ErrInvalidRequest           = errors.New("invalid request")
	ErrInsufficientBalance      = errors.New("insufficient shares")
	ErrNoUnbondRequest          = errors.New("no unbond request")
	ErrNoClaimableUnbondRequest = errors.New("no claimable unbond request")
	ErrZeroAmount               = errors.New("zero amount")
	ErrEmptyPool                = errors.New("stake credit has no shares or pooled bnb")
	ErrNotTransferable          = errors.New("stake credit shares are not transferable")
	ErrIndexOutOfRange          = errors.New("unbond queue index out of range")
	ErrUnknown                  = errors.New("unknown revert")
)

var customErrors = map[abi.Selector]error{
	errAlreadyPaused.Selector():            ErrPaused,
	errInBlackList.Selector():              ErrBlackListed,
	errDelegationAmountTooSmall.Selector(): ErrDelegationAmountTooSmall,
	errOnlySelfDelegation.Selector():       ErrValidatorJailed,
	errValidatorNotExisted.Selector():      ErrValidatorNotExisted,
	errZeroShares.Selector():               ErrZeroShares,
	errSameValidator.Selector():            ErrSameValidator,
	errSelfDelegationNotEnough.Selector():  ErrSelfDelegationNotEnough,
	errTransferFailed.Selector():           ErrTransferFailed,
	errInvalidRequest.Selector():           ErrInvalidRequest,
	errInsufficientBalance.Selector():      ErrInsufficientBalance,
	errNoUnbondRequest.Selector():          ErrNoUnbondRequest,
	errNoClaimableUnbondRequest.Selector(): ErrNoClaimableUnbondRequest,
	errZeroAmount.Selector():               ErrZeroAmount,
	errZeroTotalShares.Selector():          ErrEmptyPool,
	errZeroTotalPooledBNB.Selector():       ErrEmptyPool,
	errTransferNotAllowed.Selector():       ErrNotTransferable,
	errApproveNotAllowed.Selector():        ErrNotTransferable,
	errOutOfBounds.Selector():              ErrIndexOutOfRange,
	errEmpty.Selector():                    ErrIndexOutOfRange,
}

// DecodeError maps a StakeHub or StakeCredit custom error to its sentinel, else ErrUnknown with the reason or raw data.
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
