package savax

import (
	"errors"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
)

// Sentinels for the StakedAvax staker reverts, matched with errors.Is after MapRevertError.
var (
	ErrPaused                 = errors.New("contract is paused")
	ErrMintingPaused          = errors.New("minting is paused")
	ErrZeroDeposit            = errors.New("zero deposit")
	ErrCapExceeded            = errors.New("total pooled AVAX cap exceeded")
	ErrInvalidShareCount      = errors.New("amount rounds to zero shares")
	ErrInvalidUnlockAmount    = errors.New("invalid unlock amount")
	ErrUnlockAmountTooLarge   = errors.New("unlock amount exceeds the shares held")
	ErrInvalidUnlockIndex     = errors.New("invalid unlock request index")
	ErrNotExpired             = errors.New("unlock request is not an expired legacy request")
	ErrNotRedeemable          = errors.New("unlock request is still in its cooldown")
	ErrNoWithdrawalAvax       = errors.New("unlock request has no withdrawal AVAX")
	ErrZeroWithdrawalAvax     = errors.New("unlock amount is worth zero AVAX")
	ErrExceedsOutstanding     = errors.New("withdrawal exceeds the outstanding withdrawal AVAX")
	ErrNotFunded              = errors.New("withdrawal is not funded yet")
	ErrTransferFailed         = errors.New("AVAX transfer failed")
	ErrInvalidWithdrawalRange = errors.New("invalid withdrawal range")
	ErrTransferToSelf         = errors.New("transfer to self")
	ErrZeroValue              = errors.New("zero share amount")
	ErrUnknown                = errors.New("unknown revert")
)

// revertReasons maps the StakedAvax require strings, including its ERC-20 ones, to sentinels.
var revertReasons = map[string]error{
	"Pausable: paused":                  ErrPaused,
	"Minting paused":                    ErrMintingPaused,
	"ZERO_DEPOSIT":                      ErrZeroDeposit,
	"TOTAL_POOLED_AVAX_CAP_EXCEEDED":    ErrCapExceeded,
	"Invalid share count":               ErrInvalidShareCount,
	"Invalid unlock amount":             ErrInvalidUnlockAmount,
	"Unlock amount too large":           ErrUnlockAmountTooLarge,
	"Invalid unlock request index":      ErrInvalidUnlockIndex,
	"Invalid unlock index":              ErrInvalidUnlockIndex,
	"Unlock request is not expired":     ErrNotExpired,
	"Unlock request is not redeemable":  ErrNotRedeemable,
	"NO_WITHDRAWAL_AVAX":                ErrNoWithdrawalAvax,
	"ZERO_WITHDRAWAL_AVAX":              ErrZeroWithdrawalAvax,
	"WITHDRAWAL_EXCEEDS_OUTSTANDING":    ErrExceedsOutstanding,
	"WITHDRAWAL_NOT_FUNDED":             ErrNotFunded,
	"AVAX transfer failed":              ErrTransferFailed,
	"Invalid withdrawal range":          ErrInvalidWithdrawalRange,
	"TRANSFER_TO_SELF":                  ErrTransferToSelf,
	"TRANSFER_ZERO_VALUE":               ErrZeroValue,
	"MINT_ZERO_VALUE":                   ErrZeroValue,
	"BURN_ZERO_VALUE":                   ErrZeroValue,
	"TRANSFER_AMOUNT_EXCEEDS_ALLOWANCE": erc20.ErrInsufficientAllowance,
	"TRANSFER_AMOUNT_EXCEEDS_BALANCE":   erc20.ErrInsufficientBalance,
	"BURN_AMOUNT_EXCEEDS_BALANCE":       erc20.ErrInsufficientBalance,
	"TRANSFER_FROM_THE_ZERO_ADDRESS":    erc20.ErrInvalidSender,
	"TRANSFER_TO_THE_ZERO_ADDRESS":      erc20.ErrInvalidReceiver,
	"APPROVE_FROM_ZERO_ADDRESS":         erc20.ErrInvalidApprover,
	"APPROVE_TO_ZERO_ADDRESS":           erc20.ErrInvalidSpender,
}

// DecodeError maps a StakedAvax revert string to its sentinel, else ErrUnknown with the reason or raw data.
func DecodeError(data []byte) error {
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
