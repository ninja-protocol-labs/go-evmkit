package kinetiq

import (
	"errors"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

// Custom errors the StakingManager facets, the router and the InstantUnstakePool revert with on staker calls.
var (
	errContractPaused              = abi.NewError("ContractPaused", nil)
	errInvalidAddress              = abi.NewError("InvalidAddress", nil)
	errInvalidAmount               = abi.NewError("InvalidAmount", nil)
	errStakingIsPaused             = abi.NewError("StakingIsPaused", nil)
	errBelowMinimum                = abi.NewError("BelowMinimum", nil)
	errAboveMaximum                = abi.NewError("AboveMaximum", nil)
	errMustBeDivisibleBy1e10       = abi.NewError("MustBeDivisibleBy1e10", nil)
	errWithdrawalIsPaused          = abi.NewError("WithdrawalIsPaused", nil)
	errInvalidWithdrawal           = abi.NewError("InvalidWithdrawal", nil)
	errValidatorNotActive          = abi.NewError("ValidatorNotActive", nil)
	errInsufficientNativeBalance   = abi.NewError("InsufficientNativeBalance", nil)
	errInsufficientTokenBalance    = abi.NewError("InsufficientTokenBalance", nil)
	errTransferFailed              = abi.NewError("TransferFailed", nil)
	errNotWhitelisted              = abi.NewError("NotWhitelisted", nil)
	errInstantUnstakeNotEnabled    = abi.NewError("InstantUnstakeNotEnabled", nil)
	errAmountExceedsUint64         = abi.NewError("AmountExceedsUint64", nil)
	errQueueOverflow               = abi.NewError("QueueOverflow", nil)
	errOutputBelowMinimum          = abi.NewError("OutputBelowMinimum", nil)
	errInsufficientBufferLiquidity = abi.NewError("InsufficientBufferLiquidity", nil)
	errSelectorNotFound            = abi.NewError("SelectorNotFound", abi.NewTypes(abi.Bytes4))
	errReentrantCall               = abi.NewError("ReentrancyGuardReentrantCall", nil)
	errUnauthorizedAccount         = abi.NewError("AccessControlUnauthorizedAccount", abi.NewTypes(abi.Address, abi.Bytes32))
	errERC20InsufficientBalance    = abi.NewError("ERC20InsufficientBalance", abi.NewTypes(abi.Address, abi.Uint256, abi.Uint256))
	errERC20InsufficientAllowance  = abi.NewError("ERC20InsufficientAllowance", abi.NewTypes(abi.Address, abi.Uint256, abi.Uint256))
	errERC20InvalidSender          = abi.NewError("ERC20InvalidSender", abi.NewTypes(abi.Address))
	errERC20InvalidReceiver        = abi.NewError("ERC20InvalidReceiver", abi.NewTypes(abi.Address))
)

// Sentinels for the Kinetiq staker reverts, matched with errors.Is after MapRevertError.
var (
	ErrContractPaused              = errors.New("staking manager is paused")
	ErrInvalidAddress              = errors.New("invalid address or no current delegation")
	ErrInvalidAmount               = errors.New("invalid amount")
	ErrStakingPaused               = errors.New("staking is paused")
	ErrBelowMinimum                = errors.New("amount below the minimum")
	ErrAboveMaximum                = errors.New("amount above the maximum or staking limit")
	ErrNotDivisibleBy1e10          = errors.New("stake amount is not a multiple of 1e10 wei")
	ErrWithdrawalPaused            = errors.New("withdrawals are paused")
	ErrInvalidWithdrawal           = errors.New("withdrawal is unknown or still in its delay")
	ErrValidatorNotActive          = errors.New("validator is not active")
	ErrInsufficientNativeBalance   = errors.New("manager holds too little HYPE to pay out")
	ErrInsufficientTokenBalance    = errors.New("insufficient kHYPE balance")
	ErrTransferFailed              = errors.New("HYPE transfer failed")
	ErrNotWhitelisted              = errors.New("address is not whitelisted")
	ErrInstantUnstakeNotEnabled    = errors.New("instant unstake is not enabled")
	ErrAmountExceedsUint64         = errors.New("amount exceeds the HyperCore uint64 range")
	ErrQueueOverflow               = errors.New("L1 operation queue is full")
	ErrOutputBelowMinimum          = errors.New("instant unstake output below the minimum")
	ErrInsufficientBufferLiquidity = errors.New("instant unstake buffer is too small")
	ErrSelectorNotFound            = errors.New("no facet serves the selector")
	ErrReentrantCall               = errors.New("reentrant call")
	ErrUnauthorized                = errors.New("caller lacks the role")
	ErrUnknown                     = errors.New("unknown revert")
)

var revertErrors = map[abi.Selector]error{
	errContractPaused.Selector():              ErrContractPaused,
	errInvalidAddress.Selector():              ErrInvalidAddress,
	errInvalidAmount.Selector():               ErrInvalidAmount,
	errStakingIsPaused.Selector():             ErrStakingPaused,
	errBelowMinimum.Selector():                ErrBelowMinimum,
	errAboveMaximum.Selector():                ErrAboveMaximum,
	errMustBeDivisibleBy1e10.Selector():       ErrNotDivisibleBy1e10,
	errWithdrawalIsPaused.Selector():          ErrWithdrawalPaused,
	errInvalidWithdrawal.Selector():           ErrInvalidWithdrawal,
	errValidatorNotActive.Selector():          ErrValidatorNotActive,
	errInsufficientNativeBalance.Selector():   ErrInsufficientNativeBalance,
	errInsufficientTokenBalance.Selector():    ErrInsufficientTokenBalance,
	errTransferFailed.Selector():              ErrTransferFailed,
	errNotWhitelisted.Selector():              ErrNotWhitelisted,
	errInstantUnstakeNotEnabled.Selector():    ErrInstantUnstakeNotEnabled,
	errAmountExceedsUint64.Selector():         ErrAmountExceedsUint64,
	errQueueOverflow.Selector():               ErrQueueOverflow,
	errOutputBelowMinimum.Selector():          ErrOutputBelowMinimum,
	errInsufficientBufferLiquidity.Selector(): ErrInsufficientBufferLiquidity,
	errSelectorNotFound.Selector():            ErrSelectorNotFound,
	errReentrantCall.Selector():               ErrReentrantCall,
	errUnauthorizedAccount.Selector():         ErrUnauthorized,
	errERC20InsufficientBalance.Selector():    erc20.ErrInsufficientBalance,
	errERC20InsufficientAllowance.Selector():  erc20.ErrInsufficientAllowance,
	errERC20InvalidSender.Selector():          erc20.ErrInvalidSender,
	errERC20InvalidReceiver.Selector():        erc20.ErrInvalidReceiver,
}

// DecodeError maps Kinetiq revert data to its sentinel, wrapping ErrUnknown for anything else.
func DecodeError(data []byte) error {
	if len(data) >= 4 {
		if sentinel, ok := revertErrors[abi.Selector(data[:4])]; ok {
			return fmt.Errorf("%w: %s", sentinel, encoding.Hex.EncodePrefixed(data))
		}
	}
	if reason, err := abi.DecodeRevert(data); err == nil {
		return fmt.Errorf("%w: %q", ErrUnknown, abi.TruncateRevertReason(reason))
	}
	return fmt.Errorf("%w: %s", ErrUnknown, abi.TruncateRevertData(data))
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
