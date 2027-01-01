package etherfi

import (
	"errors"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc2612"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc721"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

// Sentinels for ether.fi custom errors without an erc20, erc2612 or erc721 equivalent.
var (
	ErrPaused                  = errors.New("contract paused")
	ErrBlacklisted             = errors.New("blacklisted user")
	ErrZeroAddress             = errors.New("zero address")
	ErrZeroAmount              = errors.New("zero amount")
	ErrIncorrectCaller         = errors.New("incorrect caller")
	ErrInvalidAmount           = errors.New("invalid amount")
	ErrInvalidWithdrawalAmount = errors.New("invalid withdrawal amount")
	ErrInvalidShareAmount      = errors.New("invalid share amount")
	ErrInsufficientLiquidity   = errors.New("insufficient liquidity")
	ErrSendFailed              = errors.New("eth transfer failed")
	ErrRateDeflation           = errors.New("eeth rate deflation")
	ErrUnderbacked             = errors.New("weeth underbacked")
	ErrRequestNotFound         = errors.New("request not found")
	ErrRequestNotValid         = errors.New("request not valid")
	ErrRequestNotFinalized     = errors.New("request not finalized")
	ErrInsufficientEscrow      = errors.New("insufficient escrow")
	ErrUnknown                 = errors.New("unknown revert")
)

// Custom errors from LiquidityPool, EETH, WeETH, WithdrawRequestNFT, Pausable, PausableUntil and Blacklister that a user call can hit.
var (
	errContractPaused                 = abi.NewError("ContractPaused", nil)
	errContractPausedUntil            = abi.NewError("ContractPausedUntil", abi.NewTypes(abi.Uint256))
	errBlacklistedUser                = abi.NewError("BlacklistedUser", abi.NewTypes(abi.Address))
	errInvalidUser                    = abi.NewError("InvalidUser", nil)
	errAddressZero                    = abi.NewError("AddressZero", nil)
	errZeroAddress                    = abi.NewError("ZeroAddress", nil)
	errZeroAmount                     = abi.NewError("ZeroAmount", nil)
	errIncorrectCaller                = abi.NewError("IncorrectCaller", nil)
	errInvalidAmount                  = abi.NewError("InvalidAmount", nil)
	errInvalidWithdrawalAmount        = abi.NewError("InvalidWithdrawalAmount", nil)
	errInvalidShareAmount             = abi.NewError("InvalidShareAmount", nil)
	errInsufficientLiquidity          = abi.NewError("InsufficientLiquidity", nil)
	errSendFail                       = abi.NewError("SendFail", nil)
	errEthTransferFailed              = abi.NewError("EthTransferFailed", nil)
	errEETHRateDeflation              = abi.NewError("EETHRateDeflation", nil)
	errWeETHUnderbacked               = abi.NewError("WeETHUnderbacked", abi.NewTypes(abi.Uint256, abi.Uint256))
	errRequestNotFound                = abi.NewError("RequestNotFound", nil)
	errRequestNotValid                = abi.NewError("RequestNotValid", nil)
	errRequestNotFinalized            = abi.NewError("RequestNotFinalized", nil)
	errInsufficientEscrow             = abi.NewError("InsufficientEscrow", nil)
	errBurnAmountExceedsBalance       = abi.NewError("BurnAmountExceedsBalance", nil)
	errTransferAmountExceedsBalance   = abi.NewError("TransferAmountExceedsBalance", nil)
	errAllowanceBelowZero             = abi.NewError("AllowanceBelowZero", nil)
	errTransferAmountExceedsAllowance = abi.NewError("TransferAmountExceedsAllowance", nil)
	errExpiredDeadline                = abi.NewError("ExpiredDeadline", nil)
	errInvalidSignature               = abi.NewError("InvalidSignature", nil)
)

// customErrors maps each ether.fi custom error selector to its sentinel, reusing erc20's and erc2612's for the eETH token ones.
var customErrors = map[abi.Selector]error{
	errContractPaused.Selector():                 ErrPaused,
	errContractPausedUntil.Selector():            ErrPaused,
	errBlacklistedUser.Selector():                ErrBlacklisted,
	errInvalidUser.Selector():                    ErrZeroAddress,
	errAddressZero.Selector():                    ErrZeroAddress,
	errZeroAddress.Selector():                    ErrZeroAddress,
	errZeroAmount.Selector():                     ErrZeroAmount,
	errIncorrectCaller.Selector():                ErrIncorrectCaller,
	errInvalidAmount.Selector():                  ErrInvalidAmount,
	errInvalidWithdrawalAmount.Selector():        ErrInvalidWithdrawalAmount,
	errInvalidShareAmount.Selector():             ErrInvalidShareAmount,
	errInsufficientLiquidity.Selector():          ErrInsufficientLiquidity,
	errSendFail.Selector():                       ErrSendFailed,
	errEthTransferFailed.Selector():              ErrSendFailed,
	errEETHRateDeflation.Selector():              ErrRateDeflation,
	errWeETHUnderbacked.Selector():               ErrUnderbacked,
	errRequestNotFound.Selector():                ErrRequestNotFound,
	errRequestNotValid.Selector():                ErrRequestNotValid,
	errRequestNotFinalized.Selector():            ErrRequestNotFinalized,
	errInsufficientEscrow.Selector():             ErrInsufficientEscrow,
	errBurnAmountExceedsBalance.Selector():       erc20.ErrInsufficientBalance,
	errTransferAmountExceedsBalance.Selector():   erc20.ErrInsufficientBalance,
	errAllowanceBelowZero.Selector():             erc20.ErrInsufficientAllowance,
	errTransferAmountExceedsAllowance.Selector(): erc20.ErrInsufficientAllowance,
	errExpiredDeadline.Selector():                erc2612.ErrExpiredSignature,
	errInvalidSignature.Selector():               erc2612.ErrInvalidSigner,
}

// revertReasons maps the OpenZeppelin 4 ERC20, ERC20Permit and ERC721 revert strings of weETH and WithdrawRequestNFT to sentinels.
var revertReasons = map[string]error{
	"ERC20: transfer amount exceeds balance":                        erc20.ErrInsufficientBalance,
	"ERC20: burn amount exceeds balance":                            erc20.ErrInsufficientBalance,
	"ERC20: insufficient allowance":                                 erc20.ErrInsufficientAllowance,
	"ERC20: decreased allowance below zero":                         erc20.ErrInsufficientAllowance,
	"ERC20: transfer from the zero address":                         erc20.ErrInvalidSender,
	"ERC20: burn from the zero address":                             erc20.ErrInvalidSender,
	"ERC20: transfer to the zero address":                           erc20.ErrInvalidReceiver,
	"ERC20: mint to the zero address":                               erc20.ErrInvalidReceiver,
	"ERC20: approve from the zero address":                          erc20.ErrInvalidApprover,
	"ERC20: approve to the zero address":                            erc20.ErrInvalidSpender,
	"ERC20Permit: expired deadline":                                 erc2612.ErrExpiredSignature,
	"ERC20Permit: invalid signature":                                erc2612.ErrInvalidSigner,
	"ERC721: address zero is not a valid owner":                     erc721.ErrInvalidOwner,
	"ERC721: invalid token ID":                                      erc721.ErrNonexistentToken,
	"ERC721: approval to current owner":                             erc721.ErrInvalidOperator,
	"ERC721: approve to caller":                                     erc721.ErrInvalidOperator,
	"ERC721: approve caller is not token owner or approved for all": erc721.ErrInvalidApprover,
	"ERC721: caller is not token owner or approved":                 erc721.ErrInsufficientApproval,
	"ERC721: transfer from incorrect owner":                         erc721.ErrIncorrectOwner,
	"ERC721: transfer to the zero address":                          erc721.ErrInvalidReceiver,
	"ERC721: transfer to non ERC721Receiver implementer":            erc721.ErrInvalidReceiver,
	"ERC721: mint to the zero address":                              erc721.ErrInvalidReceiver,
}

// DecodeError maps an ether.fi custom error or an OpenZeppelin revert string to its sentinel, else ErrUnknown with the reason or raw data.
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

// MapRevertError wraps a revert in err with DecodeError's result, keeping err in the chain, and returns other errors unchanged, so apply it to promoted token and NFT errors too.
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
