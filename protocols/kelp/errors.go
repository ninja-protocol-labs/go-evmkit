package kelp

import (
	"errors"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

// Custom errors the deposit pool, withdrawal manager, oracle, config and rsETH revert with on user calls.
var (
	errAssetNotSupported                  = abi.NewError("AssetNotSupported", nil)
	errStrategyNotSupported               = abi.NewError("StrategyNotSupported", nil)
	errInvalidAmountToDeposit             = abi.NewError("InvalidAmountToDeposit", nil)
	errMaximumDepositLimitReached         = abi.NewError("MaximumDepositLimitReached", nil)
	errMinimumAmountToReceiveNotMet       = abi.NewError("MinimumAmountToReceiveNotMet", nil)
	errInvalidAmountToWithdraw            = abi.NewError("InvalidAmountToWithdraw", nil)
	errExceedAmountToWithdraw             = abi.NewError("ExceedAmountToWithdraw", nil)
	errNoWithdrawalRequests               = abi.NewError("NoWithdrawalRequests", abi.NewTypes(abi.Address, abi.Address))
	errWithdrawalLocked                   = abi.NewError("WithdrawalLocked", nil)
	errWithdrawalDelayNotPassed           = abi.NewError("WithdrawalDelayNotPassed", nil)
	errInsufficientLiquidityForWithdrawal = abi.NewError("InsufficientLiquidityForWithdrawal", nil)
	errInstantWithdrawalNotEnabled        = abi.NewError("InstantWithdrawalNotEnabled", nil)
	errCantInstantWithdrawMoreThanAvail   = abi.NewError("CantInstantWithdrawMoreThanAvailable", nil)
	errNotEnoughRsETH                     = abi.NewError("NotEnoughRsETH", nil)
	errEthTransferFailed                  = abi.NewError("EthTransferFailed", nil)
	errAssetOracleNotSupported            = abi.NewError("AssetOracleNotSupported", nil)
	errZeroAddressNotAllowed              = abi.NewError("ZeroAddressNotAllowed", nil)
	errDailyMintLimitExceeded             = abi.NewError("DailyMintLimitExceeded", abi.NewTypes(abi.Uint256, abi.Uint256))
	errTransfersBlocked                   = abi.NewError("TransfersBlocked", abi.NewTypes(abi.Address, abi.Uint256))
	errCallerNotAdmin                     = abi.NewError("CallerNotLRTConfigAdmin", nil)
	errCallerNotManager                   = abi.NewError("CallerNotLRTConfigManager", nil)
	errCallerNotOperator                  = abi.NewError("CallerNotLRTConfigOperator", nil)
	errCallerNotAllowedRole               = abi.NewError("CallerNotLRTConfigAllowedRole", abi.NewTypes(abi.String))
)

// Sentinels for the Kelp reverts, matched with errors.Is after MapRevertError.
var (
	ErrAssetNotSupported             = errors.New("asset is not supported")
	ErrStrategyNotSupported          = errors.New("asset has no EigenLayer strategy")
	ErrInvalidAmountToDeposit        = errors.New("deposit is zero or below the minimum")
	ErrDepositLimitReached           = errors.New("asset deposit limit reached")
	ErrMinimumAmountToReceiveNotMet  = errors.New("rsETH minted below the minimum expected")
	ErrInvalidAmountToWithdraw       = errors.New("withdrawal is zero or below the minimum")
	ErrExceedAmountToWithdraw        = errors.New("withdrawal exceeds the asset available")
	ErrNoWithdrawalRequests          = errors.New("no open withdrawal for this asset")
	ErrWithdrawalLocked              = errors.New("withdrawal not unlocked yet")
	ErrWithdrawalDelayNotPassed      = errors.New("withdrawal delay not passed")
	ErrInsufficientLiquidity         = errors.New("not enough liquidity to pay the withdrawal")
	ErrInstantWithdrawalNotEnabled   = errors.New("instant withdrawal is not enabled for this asset")
	ErrInstantWithdrawalExceedsVault = errors.New("instant withdrawal exceeds the unstaking vault")
	ErrNotEnoughRSETH                = errors.New("insufficient rsETH balance")
	ErrEthTransferFailed             = errors.New("ETH transfer failed")
	ErrAssetOracleNotSupported       = errors.New("asset has no price oracle")
	ErrZeroAddressNotAllowed         = errors.New("zero address")
	ErrDailyMintLimitExceeded        = errors.New("rsETH daily mint limit exceeded")
	ErrTransfersBlocked              = errors.New("rsETH transfers are blocked for the account")
	ErrUnauthorized                  = errors.New("caller lacks the role")
	ErrPaused                        = errors.New("paused")
	ErrReentrantCall                 = errors.New("reentrant call")
	ErrTokenTransferFailed           = errors.New("token transfer failed")
	ErrUnknown                       = errors.New("unknown revert")
)

var customErrors = map[abi.Selector]error{
	errAssetNotSupported.Selector():                  ErrAssetNotSupported,
	errStrategyNotSupported.Selector():               ErrStrategyNotSupported,
	errInvalidAmountToDeposit.Selector():             ErrInvalidAmountToDeposit,
	errMaximumDepositLimitReached.Selector():         ErrDepositLimitReached,
	errMinimumAmountToReceiveNotMet.Selector():       ErrMinimumAmountToReceiveNotMet,
	errInvalidAmountToWithdraw.Selector():            ErrInvalidAmountToWithdraw,
	errExceedAmountToWithdraw.Selector():             ErrExceedAmountToWithdraw,
	errNoWithdrawalRequests.Selector():               ErrNoWithdrawalRequests,
	errWithdrawalLocked.Selector():                   ErrWithdrawalLocked,
	errWithdrawalDelayNotPassed.Selector():           ErrWithdrawalDelayNotPassed,
	errInsufficientLiquidityForWithdrawal.Selector(): ErrInsufficientLiquidity,
	errInstantWithdrawalNotEnabled.Selector():        ErrInstantWithdrawalNotEnabled,
	errCantInstantWithdrawMoreThanAvail.Selector():   ErrInstantWithdrawalExceedsVault,
	errNotEnoughRsETH.Selector():                     ErrNotEnoughRSETH,
	errEthTransferFailed.Selector():                  ErrEthTransferFailed,
	errAssetOracleNotSupported.Selector():            ErrAssetOracleNotSupported,
	errZeroAddressNotAllowed.Selector():              ErrZeroAddressNotAllowed,
	errDailyMintLimitExceeded.Selector():             ErrDailyMintLimitExceeded,
	errTransfersBlocked.Selector():                   ErrTransfersBlocked,
	errCallerNotAdmin.Selector():                     ErrUnauthorized,
	errCallerNotManager.Selector():                   ErrUnauthorized,
	errCallerNotOperator.Selector():                  ErrUnauthorized,
	errCallerNotAllowedRole.Selector():               ErrUnauthorized,
}

// revertReasons maps the OpenZeppelin 4 revert strings of rsETH, Pausable, ReentrancyGuard and SafeERC20 to sentinels.
var revertReasons = map[string]error{
	"ERC20: transfer amount exceeds balance":                     erc20.ErrInsufficientBalance,
	"ERC20: burn amount exceeds balance":                         erc20.ErrInsufficientBalance,
	"ERC20: insufficient allowance":                              erc20.ErrInsufficientAllowance,
	"ERC20: decreased allowance below zero":                      erc20.ErrInsufficientAllowance,
	"ERC20: transfer from the zero address":                      erc20.ErrInvalidSender,
	"ERC20: burn from the zero address":                          erc20.ErrInvalidSender,
	"ERC20: transfer to the zero address":                        erc20.ErrInvalidReceiver,
	"ERC20: mint to the zero address":                            erc20.ErrInvalidReceiver,
	"ERC20: approve from the zero address":                       erc20.ErrInvalidApprover,
	"ERC20: approve to the zero address":                         erc20.ErrInvalidSpender,
	"Pausable: paused":                                           ErrPaused,
	"ReentrancyGuard: reentrant call":                            ErrReentrantCall,
	"SafeERC20: ERC20 operation did not succeed":                 ErrTokenTransferFailed,
	"Address: unable to send value, recipient may have reverted": ErrEthTransferFailed,
}

// DecodeError maps a Kelp custom error or an OpenZeppelin revert string to its sentinel, else ErrUnknown with the reason or raw data.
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
