package umbrella

import (
	"errors"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc2612"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc4626"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

// Custom errors the stake token, rewards controller and batch helper revert with on user calls.
var (
	errNotApprovedForCooldown   = abi.NewError("NotApprovedForCooldown", abi.NewTypes(abi.Address, abi.Address))
	errZeroBalanceInStaking     = abi.NewError("ZeroBalanceInStaking", nil)
	errZeroAddress              = abi.NewError("ZeroAddress", nil)
	errEnforcedPause            = abi.NewError("EnforcedPause", nil)
	errInvalidAccountNonce      = abi.NewError("InvalidAccountNonce", abi.NewTypes(abi.Address, abi.Uint256))
	errSafeCastOverflow         = abi.NewError("SafeCastOverflowedUintDowncast", abi.NewTypes(abi.Uint8, abi.Uint256))
	errECDSAInvalidSignature    = abi.NewError("ECDSAInvalidSignature", nil)
	errECDSAInvalidSignatureLen = abi.NewError("ECDSAInvalidSignatureLength", abi.NewTypes(abi.Uint256))
	errECDSAInvalidSignatureS   = abi.NewError("ECDSAInvalidSignatureS", abi.NewTypes(abi.Bytes32))
	errClaimerNotAuthorized     = abi.NewError("ClaimerNotAuthorized", abi.NewTypes(abi.Address, abi.Address))
	errExpiredSignature         = abi.NewError("ExpiredSignature", abi.NewTypes(abi.Uint256))
	errInvalidSigner            = abi.NewError("InvalidSigner", abi.NewTypes(abi.Address, abi.Address))
	errAssetNotInitialized      = abi.NewError("AssetNotInitialized", abi.NewTypes(abi.Address))
	errRewardNotInitialized     = abi.NewError("RewardNotInitialized", abi.NewTypes(abi.Address))
	errLengthsDontMatch         = abi.NewError("LengthsDontMatch", nil)
	errInvalidEdgeToken         = abi.NewError("InvalidEdgeToken", nil)
	errNotInitializedStake      = abi.NewError("NotInitializedStake", nil)
	errZeroAmount               = abi.NewError("ZeroAmount", nil)
	errFailedCall               = abi.NewError("FailedCall", nil)
	errAddressEmptyCode         = abi.NewError("AddressEmptyCode", abi.NewTypes(abi.Address))
	errERC20InsufficientBalance = abi.NewError("ERC20InsufficientBalance", abi.NewTypes(abi.Address, abi.Uint256, abi.Uint256))
	errERC20InsufficientAllow   = abi.NewError("ERC20InsufficientAllowance", abi.NewTypes(abi.Address, abi.Uint256, abi.Uint256))
	errERC20InvalidSender       = abi.NewError("ERC20InvalidSender", abi.NewTypes(abi.Address))
	errERC20InvalidReceiver     = abi.NewError("ERC20InvalidReceiver", abi.NewTypes(abi.Address))
	errERC20InvalidApprover     = abi.NewError("ERC20InvalidApprover", abi.NewTypes(abi.Address))
	errERC20InvalidSpender      = abi.NewError("ERC20InvalidSpender", abi.NewTypes(abi.Address))
	errERC2612ExpiredSignature  = abi.NewError("ERC2612ExpiredSignature", abi.NewTypes(abi.Uint256))
	errERC2612InvalidSigner     = abi.NewError("ERC2612InvalidSigner", abi.NewTypes(abi.Address, abi.Address))
	errExceededMaxDeposit       = abi.NewError("ERC4626ExceededMaxDeposit", abi.NewTypes(abi.Address, abi.Uint256, abi.Uint256))
	errExceededMaxMint          = abi.NewError("ERC4626ExceededMaxMint", abi.NewTypes(abi.Address, abi.Uint256, abi.Uint256))
	errExceededMaxWithdraw      = abi.NewError("ERC4626ExceededMaxWithdraw", abi.NewTypes(abi.Address, abi.Uint256, abi.Uint256))
	errExceededMaxRedeem        = abi.NewError("ERC4626ExceededMaxRedeem", abi.NewTypes(abi.Address, abi.Uint256, abi.Uint256))
	errSafeERC20FailedOperation = abi.NewError("SafeERC20FailedOperation", abi.NewTypes(abi.Address))
)

// Sentinels for the Umbrella custom errors, matched with errors.Is after MapRevertError.
var (
	ErrNotApprovedForCooldown = errors.New("not approved for cooldown")
	ErrZeroBalanceInStaking   = errors.New("zero balance in staking")
	ErrZeroAddress            = errors.New("zero address")
	ErrEnforcedPause          = errors.New("paused")
	ErrInvalidAccountNonce    = errors.New("invalid account nonce")
	ErrValueOutOfRange        = errors.New("value out of range")
	ErrInvalidSignature       = errors.New("invalid signature")
	ErrClaimerNotAuthorized   = errors.New("claimer not authorized")
	ErrExpiredSignature       = errors.New("expired signature")
	ErrInvalidSigner          = errors.New("invalid signer")
	ErrAssetNotInitialized    = errors.New("asset not initialized")
	ErrRewardNotInitialized   = errors.New("reward not initialized")
	ErrLengthsDontMatch       = errors.New("lengths do not match")
	ErrInvalidEdgeToken       = errors.New("invalid edge token")
	ErrNotInitializedStake    = errors.New("stake token not initialized")
	ErrZeroAmount             = errors.New("zero amount")
	ErrFailedCall             = errors.New("failed call")
	ErrUnknown                = errors.New("unknown revert")
)

var revertErrors = map[abi.Selector]error{
	errNotApprovedForCooldown.Selector():   ErrNotApprovedForCooldown,
	errZeroBalanceInStaking.Selector():     ErrZeroBalanceInStaking,
	errZeroAddress.Selector():              ErrZeroAddress,
	errEnforcedPause.Selector():            ErrEnforcedPause,
	errInvalidAccountNonce.Selector():      ErrInvalidAccountNonce,
	errSafeCastOverflow.Selector():         ErrValueOutOfRange,
	errECDSAInvalidSignature.Selector():    ErrInvalidSignature,
	errECDSAInvalidSignatureLen.Selector(): ErrInvalidSignature,
	errECDSAInvalidSignatureS.Selector():   ErrInvalidSignature,
	errClaimerNotAuthorized.Selector():     ErrClaimerNotAuthorized,
	errExpiredSignature.Selector():         ErrExpiredSignature,
	errInvalidSigner.Selector():            ErrInvalidSigner,
	errAssetNotInitialized.Selector():      ErrAssetNotInitialized,
	errRewardNotInitialized.Selector():     ErrRewardNotInitialized,
	errLengthsDontMatch.Selector():         ErrLengthsDontMatch,
	errInvalidEdgeToken.Selector():         ErrInvalidEdgeToken,
	errNotInitializedStake.Selector():      ErrNotInitializedStake,
	errZeroAmount.Selector():               ErrZeroAmount,
	errFailedCall.Selector():               ErrFailedCall,
	errAddressEmptyCode.Selector():         ErrFailedCall,
	errERC20InsufficientBalance.Selector(): erc20.ErrInsufficientBalance,
	errERC20InsufficientAllow.Selector():   erc20.ErrInsufficientAllowance,
	errERC20InvalidSender.Selector():       erc20.ErrInvalidSender,
	errERC20InvalidReceiver.Selector():     erc20.ErrInvalidReceiver,
	errERC20InvalidApprover.Selector():     erc20.ErrInvalidApprover,
	errERC20InvalidSpender.Selector():      erc20.ErrInvalidSpender,
	errERC2612ExpiredSignature.Selector():  erc2612.ErrExpiredSignature,
	errERC2612InvalidSigner.Selector():     erc2612.ErrInvalidSigner,
	errExceededMaxDeposit.Selector():       erc4626.ErrExceededMaxDeposit,
	errExceededMaxMint.Selector():          erc4626.ErrExceededMaxMint,
	errExceededMaxWithdraw.Selector():      erc4626.ErrExceededMaxWithdraw,
	errExceededMaxRedeem.Selector():        erc4626.ErrExceededMaxRedeem,
	errSafeERC20FailedOperation.Selector(): erc4626.ErrAssetTransferFailed,
}

// DecodeError maps Umbrella revert data to its sentinel, wrapping ErrUnknown for anything else.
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
