package stakemanager

import (
	"errors"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
)

// Sentinels for the ValidatorShare and StakeManager delegator reverts, matched with errors.Is after MapRevertError.
var (
	ErrSlippage             = errors.New("shares outside the slippage bound")
	ErrDelegationDisabled   = errors.New("delegation is disabled")
	ErrOngoingExit          = errors.New("a legacy unbond is still open")
	ErrLocked               = errors.New("validator share is locked")
	ErrTooMuchRequested     = errors.New("claim amount exceeds the delegated stake")
	ErrWithdrawalPending    = errors.New("unbond is still in its withdrawal delay")
	ErrPayoutFailed         = errors.New("stake manager payout failed")
	ErrDepositFailed        = errors.New("stake manager deposit failed")
	ErrInvalidPermit        = errors.New("invalid permit")
	ErrPermitExpired        = errors.New("permit deadline expired")
	ErrExchangeRateNotOne   = errors.New("exchange rate is not one")
	ErrNotValidatorContract = errors.New("caller is not the validator's share contract")
	ErrUnknown              = errors.New("unknown revert")
)

// revertReasons maps the ValidatorShare and StakeManager require strings and the OpenZeppelin 4 POL token strings to sentinels.
var revertReasons = map[string]error{
	"Too much slippage":                      ErrSlippage,
	"too much slippage":                      ErrSlippage,
	"Delegation is disabled":                 ErrDelegationDisabled,
	"Ongoing exit":                           ErrOngoingExit,
	"locked":                                 ErrLocked,
	"Too much requested":                     ErrTooMuchRequested,
	"Incomplete withdrawal period":           ErrWithdrawalPending,
	"Insufficent rewards":                    ErrPayoutFailed,
	"deposit failed":                         ErrDepositFailed,
	"Invalid permit":                         ErrInvalidPermit,
	"ERC20Permit: invalid signature":         ErrInvalidPermit,
	"ERC20Permit: expired deadline":          ErrPermitExpired,
	"exchange rate not 1":                    ErrExchangeRateNotOne,
	"Invalid contract address":               ErrNotValidatorContract,
	"ERC20: transfer amount exceeds balance": erc20.ErrInsufficientBalance,
	"ERC20: insufficient allowance":          erc20.ErrInsufficientAllowance,
}

// DecodeError maps a ValidatorShare, StakeManager or POL revert string to its sentinel, else ErrUnknown with the reason or raw data.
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
