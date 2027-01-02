package ethena

import (
	"errors"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc2612"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc4626"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

// Function signatures StakedUSDeV2 and StakedENA share beyond ERC-4626.
var (
	cooldownAssetsFn            = abi.NewFunction("cooldownAssets", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Uint256))
	cooldownSharesFn            = abi.NewFunction("cooldownShares", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Uint256))
	unstakeFn                   = abi.NewFunction("unstake", abi.NewTypes(abi.Address), nil)
	cooldownsFn                 = abi.NewFunction("cooldowns", abi.NewTypes(abi.Address), abi.NewTypes(abi.Uint104, abi.Uint152))
	cooldownDurationFn          = abi.NewFunction("cooldownDuration", nil, abi.NewTypes(abi.Uint24))
	maxCooldownDurationFn       = abi.NewFunction("MAX_COOLDOWN_DURATION", nil, abi.NewTypes(abi.Uint24))
	siloFn                      = abi.NewFunction("silo", nil, abi.NewTypes(abi.Address))
	getUnvestedAmountFn         = abi.NewFunction("getUnvestedAmount", nil, abi.NewTypes(abi.Uint256))
	vestingAmountFn             = abi.NewFunction("vestingAmount", nil, abi.NewTypes(abi.Uint256))
	lastDistributionTimestampFn = abi.NewFunction("lastDistributionTimestamp", nil, abi.NewTypes(abi.Uint256))
)

// Event signatures from IStakedUSDe and IStakedUSDeCooldown, which StakedENA also declares.
var (
	rewardsReceivedEvent = abi.NewEvent("RewardsReceived", []abi.EventParam{
		{Type: abi.Uint256},
	}, false)
	cooldownDurationUpdatedEvent = abi.NewEvent("CooldownDurationUpdated", []abi.EventParam{
		{Type: abi.Uint24},
		{Type: abi.Uint24},
	}, false)
)

// Custom errors from IStakedUSDe and IStakedUSDeCooldown, which StakedENA also declares.
var (
	errInvalidAmount           = abi.NewError("InvalidAmount", nil)
	errInvalidToken            = abi.NewError("InvalidToken", nil)
	errMinSharesViolation      = abi.NewError("MinSharesViolation", nil)
	errOperationNotAllowed     = abi.NewError("OperationNotAllowed", nil)
	errStillVesting            = abi.NewError("StillVesting", nil)
	errCantBlacklistOwner      = abi.NewError("CantBlacklistOwner", nil)
	errInvalidZeroAddress      = abi.NewError("InvalidZeroAddress", nil)
	errExcessiveRedeemAmount   = abi.NewError("ExcessiveRedeemAmount", nil)
	errExcessiveWithdrawAmount = abi.NewError("ExcessiveWithdrawAmount", nil)
	errInvalidCooldown         = abi.NewError("InvalidCooldown", nil)
)

// Sentinels for the StakedUSDeV2 and StakedENA custom errors, matched with errors.Is after MapRevertError.
var (
	ErrInvalidAmount           = errors.New("invalid amount")
	ErrInvalidToken            = errors.New("invalid token")
	ErrMinSharesViolation      = errors.New("min shares violation")
	ErrOperationNotAllowed     = errors.New("operation not allowed")
	ErrStillVesting            = errors.New("still vesting")
	ErrCantBlacklistOwner      = errors.New("cannot blacklist owner")
	ErrInvalidZeroAddress      = errors.New("invalid zero address")
	ErrExcessiveRedeemAmount   = errors.New("excessive redeem amount")
	ErrExcessiveWithdrawAmount = errors.New("excessive withdraw amount")
	ErrInvalidCooldown         = errors.New("invalid cooldown")
	ErrUnknown                 = errors.New("unknown revert")
)

var revertErrors = map[abi.Selector]error{
	errInvalidAmount.Selector():           ErrInvalidAmount,
	errInvalidToken.Selector():            ErrInvalidToken,
	errMinSharesViolation.Selector():      ErrMinSharesViolation,
	errOperationNotAllowed.Selector():     ErrOperationNotAllowed,
	errStillVesting.Selector():            ErrStillVesting,
	errCantBlacklistOwner.Selector():      ErrCantBlacklistOwner,
	errInvalidZeroAddress.Selector():      ErrInvalidZeroAddress,
	errExcessiveRedeemAmount.Selector():   ErrExcessiveRedeemAmount,
	errExcessiveWithdrawAmount.Selector(): ErrExcessiveWithdrawAmount,
	errInvalidCooldown.Selector():         ErrInvalidCooldown,
}

// revertReasons maps the OpenZeppelin 4.9 ERC4626, ERC20 and ERC20Permit require strings of sUSDe and USDe to the erc4626, erc20 and erc2612 sentinels.
var revertReasons = map[string]error{
	"ERC4626: deposit more than max":             erc4626.ErrExceededMaxDeposit,
	"ERC4626: mint more than max":                erc4626.ErrExceededMaxMint,
	"ERC4626: withdraw more than max":            erc4626.ErrExceededMaxWithdraw,
	"ERC4626: redeem more than max":              erc4626.ErrExceededMaxRedeem,
	"SafeERC20: ERC20 operation did not succeed": erc4626.ErrAssetTransferFailed,
	"ERC20: transfer amount exceeds balance":     erc20.ErrInsufficientBalance,
	"ERC20: burn amount exceeds balance":         erc20.ErrInsufficientBalance,
	"ERC20: insufficient allowance":              erc20.ErrInsufficientAllowance,
	"ERC20: decreased allowance below zero":      erc20.ErrInsufficientAllowance,
	"ERC20: transfer from the zero address":      erc20.ErrInvalidSender,
	"ERC20: burn from the zero address":          erc20.ErrInvalidSender,
	"ERC20: transfer to the zero address":        erc20.ErrInvalidReceiver,
	"ERC20: mint to the zero address":            erc20.ErrInvalidReceiver,
	"ERC20: approve from the zero address":       erc20.ErrInvalidApprover,
	"ERC20: approve to the zero address":         erc20.ErrInvalidSpender,
	"ERC20Permit: expired deadline":              erc2612.ErrExpiredSignature,
	"ERC20Permit: invalid signature":             erc2612.ErrInvalidSigner,
}

// EncodeCooldownAssets returns the calldata for cooldownAssets(assets).
func EncodeCooldownAssets(assets *big.Int) ([]byte, error) {
	data, err := cooldownAssetsFn.EncodeCall(assets)
	if err != nil {
		return nil, fmt.Errorf("ethena: encodeCooldownAssets: %w", err)
	}
	return data, nil
}

// DecodeCooldownAssets decodes the return data of cooldownAssets: the shares burned.
func DecodeCooldownAssets(data []byte) (*big.Int, error) {
	out, err := cooldownAssetsFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("ethena: decodeCooldownAssets: %w", err)
	}
	return out, nil
}

// EncodeCooldownShares returns the calldata for cooldownShares(shares).
func EncodeCooldownShares(shares *big.Int) ([]byte, error) {
	data, err := cooldownSharesFn.EncodeCall(shares)
	if err != nil {
		return nil, fmt.Errorf("ethena: encodeCooldownShares: %w", err)
	}
	return data, nil
}

// DecodeCooldownShares decodes the return data of cooldownShares: the assets moved into the silo.
func DecodeCooldownShares(data []byte) (*big.Int, error) {
	out, err := cooldownSharesFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("ethena: decodeCooldownShares: %w", err)
	}
	return out, nil
}

// EncodeUnstake returns the calldata for unstake(receiver).
func EncodeUnstake(receiver *types.Address) ([]byte, error) {
	data, err := unstakeFn.EncodeCall(receiver)
	if err != nil {
		return nil, fmt.Errorf("ethena: encodeUnstake: %w", err)
	}
	return data, nil
}

// EncodeCooldowns returns the calldata for cooldowns(user).
func EncodeCooldowns(user *types.Address) ([]byte, error) {
	data, err := cooldownsFn.EncodeCall(user)
	if err != nil {
		return nil, fmt.Errorf("ethena: encodeCooldowns: %w", err)
	}
	return data, nil
}

// DecodeCooldowns decodes the return data of cooldowns into a UserCooldown.
func DecodeCooldowns(data []byte) (*UserCooldown, error) {
	vals, err := cooldownsFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("ethena: decodeCooldowns: %w", err)
	}
	cooldownEnd, ok := vals[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("ethena: decodeCooldowns: unexpected decoded type for cooldownEnd: %T", vals[0])
	}
	underlyingAmount, ok := vals[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("ethena: decodeCooldowns: unexpected decoded type for underlyingAmount: %T", vals[1])
	}
	return NewUserCooldown(cooldownEnd, underlyingAmount), nil
}

// EncodeCooldownDuration returns the calldata for cooldownDuration().
func EncodeCooldownDuration() []byte {
	return cooldownDurationFn.SelectorBytes()
}

// DecodeCooldownDuration decodes the return data of cooldownDuration: seconds, zero when withdraw and redeem are open.
func DecodeCooldownDuration(data []byte) (*big.Int, error) {
	out, err := cooldownDurationFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("ethena: decodeCooldownDuration: %w", err)
	}
	return out, nil
}

// EncodeMaxCooldownDuration returns the calldata for MAX_COOLDOWN_DURATION().
func EncodeMaxCooldownDuration() []byte {
	return maxCooldownDurationFn.SelectorBytes()
}

// DecodeMaxCooldownDuration decodes the return data of MAX_COOLDOWN_DURATION: the seconds the admin may set at most.
func DecodeMaxCooldownDuration(data []byte) (*big.Int, error) {
	out, err := maxCooldownDurationFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("ethena: decodeMaxCooldownDuration: %w", err)
	}
	return out, nil
}

// EncodeSilo returns the calldata for silo().
func EncodeSilo() []byte {
	return siloFn.SelectorBytes()
}

// DecodeSilo decodes the return data of silo: the silo holding the cooled-down asset.
func DecodeSilo(data []byte) (*types.Address, error) {
	out, err := siloFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("ethena: decodeSilo: %w", err)
	}
	return out, nil
}

// EncodeGetUnvestedAmount returns the calldata for getUnvestedAmount().
func EncodeGetUnvestedAmount() []byte {
	return getUnvestedAmountFn.SelectorBytes()
}

// DecodeGetUnvestedAmount decodes the return data of getUnvestedAmount: rewards held but not yet in totalAssets.
func DecodeGetUnvestedAmount(data []byte) (*big.Int, error) {
	out, err := getUnvestedAmountFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("ethena: decodeGetUnvestedAmount: %w", err)
	}
	return out, nil
}

// EncodeVestingAmount returns the calldata for vestingAmount().
func EncodeVestingAmount() []byte {
	return vestingAmountFn.SelectorBytes()
}

// DecodeVestingAmount decodes the return data of vestingAmount: the last reward plus the unvested rest at that time.
func DecodeVestingAmount(data []byte) (*big.Int, error) {
	out, err := vestingAmountFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("ethena: decodeVestingAmount: %w", err)
	}
	return out, nil
}

// EncodeLastDistributionTimestamp returns the calldata for lastDistributionTimestamp().
func EncodeLastDistributionTimestamp() []byte {
	return lastDistributionTimestampFn.SelectorBytes()
}

// DecodeLastDistributionTimestamp decodes the return data of lastDistributionTimestamp: the Unix second the last reward started vesting.
func DecodeLastDistributionTimestamp(data []byte) (*big.Int, error) {
	out, err := lastDistributionTimestampFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("ethena: decodeLastDistributionTimestamp: %w", err)
	}
	return out, nil
}

// DecodeError maps a StakedUSDeV2 or StakedENA custom error or an OpenZeppelin 4.9 ERC4626, ERC20 or ERC20Permit reason to its sentinel, else ErrUnknown with the reason or raw data.
func DecodeError(data []byte) error {
	if len(data) >= 4 {
		if sentinel, ok := revertErrors[abi.Selector(data[:4])]; ok {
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

// MapRevertError wraps a revert in err with DecodeError's result and returns other errors unchanged; apply it to the promoted erc2612 Permit errors too.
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
