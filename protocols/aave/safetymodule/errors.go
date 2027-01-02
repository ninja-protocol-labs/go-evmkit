package safetymodule

import (
	"errors"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc2612"
)

// Sentinels for Safety Module revert reasons without an erc20 or erc2612 equivalent.
var (
	ErrInvalidZeroAmount           = errors.New("invalid zero amount")
	ErrInsufficientCooldown        = errors.New("insufficient cooldown")
	ErrUnstakeWindowFinished       = errors.New("unstake window finished")
	ErrInvalidBalanceOnCooldown    = errors.New("invalid balance on cooldown")
	ErrInvalidZeroMaxRedeemable    = errors.New("invalid zero max redeemable")
	ErrSlashingOngoing             = errors.New("slashing ongoing")
	ErrRewardTokenIsNotStakedToken = errors.New("reward token is not the staked token")
	ErrInvalidOwner                = errors.New("invalid owner")
	ErrValueOutOfRange             = errors.New("value out of range")
	ErrUnknown                     = errors.New("unknown revert")
)

// revertReasons maps the StakedTokenV2/V3, aave-token-v3 and SafeCast revert strings to sentinels; AAVE itself shares the aave-token-v3 ERC20 strings.
var revertReasons = map[string]error{
	"INVALID_ZERO_AMOUNT":                     ErrInvalidZeroAmount,
	"INSUFFICIENT_COOLDOWN":                   ErrInsufficientCooldown,
	"UNSTAKE_WINDOW_FINISHED":                 ErrUnstakeWindowFinished,
	"INVALID_BALANCE_ON_COOLDOWN":             ErrInvalidBalanceOnCooldown,
	"INVALID_ZERO_MAX_REDEEMABLE":             ErrInvalidZeroMaxRedeemable,
	"SLASHING_ONGOING":                        ErrSlashingOngoing,
	"REWARD_TOKEN_IS_NOT_STAKED_TOKEN":        ErrRewardTokenIsNotStakedToken,
	"INVALID_OWNER":                           ErrInvalidOwner,
	"INVALID_EXPIRATION":                      erc2612.ErrExpiredSignature,
	"INVALID_SIGNATURE":                       erc2612.ErrInvalidSigner,
	"SafeCast: value doesn't fit in 104 bits": ErrValueOutOfRange,
	"SafeCast: value doesn't fit in 184 bits": ErrValueOutOfRange,
	"SafeCast: value doesn't fit in 216 bits": ErrValueOutOfRange,
	"ERC20: transfer amount exceeds balance":  erc20.ErrInsufficientBalance,
	"ERC20: burn amount exceeds balance":      erc20.ErrInsufficientBalance,
	"ERC20: insufficient allowance":           erc20.ErrInsufficientAllowance,
	"ERC20: decreased allowance below zero":   erc20.ErrInsufficientAllowance,
	"ERC20: transfer from the zero address":   erc20.ErrInvalidSender,
	"ERC20: burn from the zero address":       erc20.ErrInvalidSender,
	"ERC20: transfer to the zero address":     erc20.ErrInvalidReceiver,
	"ERC20: mint to the zero address":         erc20.ErrInvalidReceiver,
	"ERC20: approve from the zero address":    erc20.ErrInvalidApprover,
	"ERC20: approve to the zero address":      erc20.ErrInvalidSpender,
}

// DecodeError maps a Safety Module or AAVE revert string to its sentinel, else ErrUnknown with the reason or raw data.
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

// MapRevertError wraps a revert in err with DecodeError's result, keeping err in the chain, and returns other errors unchanged, so apply it to promoted ERC-20 and permit errors too.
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
