package lido

import (
	"errors"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip712"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc2612"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

// Function signatures from Lido and StETH.
var (
	submitFn                      = abi.NewFunction("submit", abi.NewTypes(abi.Address), abi.NewTypes(abi.Uint256))
	sharesOfFn                    = abi.NewFunction("sharesOf", abi.NewTypes(abi.Address), abi.NewTypes(abi.Uint256))
	getSharesByPooledEthFn        = abi.NewFunction("getSharesByPooledEth", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Uint256))
	getPooledEthBySharesFn        = abi.NewFunction("getPooledEthByShares", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Uint256))
	getPooledEthBySharesRoundUpFn = abi.NewFunction("getPooledEthBySharesRoundUp", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Uint256))
	transferSharesFn              = abi.NewFunction("transferShares", abi.NewTypes(abi.Address, abi.Uint256), abi.NewTypes(abi.Uint256))
	transferSharesFromFn          = abi.NewFunction("transferSharesFrom", abi.NewTypes(abi.Address, abi.Address, abi.Uint256), abi.NewTypes(abi.Uint256))
	getTotalPooledEtherFn         = abi.NewFunction("getTotalPooledEther", nil, abi.NewTypes(abi.Uint256))
	getTotalSharesFn              = abi.NewFunction("getTotalShares", nil, abi.NewTypes(abi.Uint256))
	getBufferedEtherFn            = abi.NewFunction("getBufferedEther", nil, abi.NewTypes(abi.Uint256))
	getCurrentStakeLimitFn        = abi.NewFunction("getCurrentStakeLimit", nil, abi.NewTypes(abi.Uint256))
	getStakeLimitFullInfoFn       = abi.NewFunction("getStakeLimitFullInfo", nil, abi.NewTypes(abi.Bool, abi.Bool, abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256))
	isStakingPausedFn             = abi.NewFunction("isStakingPaused", nil, abi.NewTypes(abi.Bool))
	getContractVersionFn          = abi.NewFunction("getContractVersion", nil, abi.NewTypes(abi.Uint256))
	getLidoLocatorFn              = abi.NewFunction("getLidoLocator", nil, abi.NewTypes(abi.Address))
	eip712DomainFn                = abi.NewFunction("eip712Domain", nil, abi.NewTypes(abi.String, abi.String, abi.Uint256, abi.Address))
)

// Event signatures from Lido and StETH.
var (
	submittedEvent = abi.NewEvent("Submitted", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint256},
		{Type: abi.Address},
	}, false)
	transferSharesEvent = abi.NewEvent("TransferShares", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint256},
	}, false)
	tokenRebasedEvent = abi.NewEvent("TokenRebased", []abi.EventParam{
		{Type: abi.Uint256, Indexed: true},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
	}, false)
)

// Sentinels for Lido and WstETH revert reasons without an erc20 or erc2612 equivalent.
var (
	ErrStakingPaused   = errors.New("staking paused")
	ErrStakeLimit      = errors.New("stake limit exceeded")
	ErrZeroDeposit     = errors.New("zero deposit")
	ErrContractStopped = errors.New("contract stopped")
	ErrAmountTooLarge  = errors.New("amount too large")
	ErrZeroAmount      = errors.New("zero amount")
	ErrUnknown         = errors.New("unknown revert")
)

// revertReasons maps the Lido, StETH and WstETH (OpenZeppelin 3.4) revert strings to sentinels, where the zero-address ones also hit simulations without a From.
var revertReasons = map[string]error{
	"STAKING_PAUSED":                           ErrStakingPaused,
	"STAKE_LIMIT":                              ErrStakeLimit,
	"ZERO_DEPOSIT":                             ErrZeroDeposit,
	"CONTRACT_IS_STOPPED":                      ErrContractStopped,
	"ETH_TOO_LARGE":                            ErrAmountTooLarge,
	"SHARES_TOO_LARGE":                         ErrAmountTooLarge,
	"BALANCE_EXCEEDED":                         erc20.ErrInsufficientBalance,
	"ALLOWANCE_EXCEEDED":                       erc20.ErrInsufficientAllowance,
	"ALLOWANCE_BELOW_ZERO":                     erc20.ErrInsufficientAllowance,
	"TRANSFER_FROM_ZERO_ADDR":                  erc20.ErrInvalidSender,
	"TRANSFER_TO_ZERO_ADDR":                    erc20.ErrInvalidReceiver,
	"TRANSFER_TO_STETH_CONTRACT":               erc20.ErrInvalidReceiver,
	"MINT_TO_ZERO_ADDR":                        erc20.ErrInvalidReceiver,
	"APPROVE_FROM_ZERO_ADDR":                   erc20.ErrInvalidApprover,
	"APPROVE_TO_ZERO_ADDR":                     erc20.ErrInvalidSpender,
	"DEADLINE_EXPIRED":                         erc2612.ErrExpiredSignature,
	"INVALID_SIGNATURE":                        erc2612.ErrInvalidSigner,
	"wstETH: can't wrap zero stETH":            ErrZeroAmount,
	"wstETH: zero amount unwrap not allowed":   ErrZeroAmount,
	"ERC20: transfer amount exceeds balance":   erc20.ErrInsufficientBalance,
	"ERC20: burn amount exceeds balance":       erc20.ErrInsufficientBalance,
	"ERC20: transfer amount exceeds allowance": erc20.ErrInsufficientAllowance,
	"ERC20: decreased allowance below zero":    erc20.ErrInsufficientAllowance,
	"ERC20: transfer from the zero address":    erc20.ErrInvalidSender,
	"ERC20: transfer to the zero address":      erc20.ErrInvalidReceiver,
	"ERC20: mint to the zero address":          erc20.ErrInvalidReceiver,
	"ERC20: burn from the zero address":        erc20.ErrInvalidSender,
	"ERC20: approve from the zero address":     erc20.ErrInvalidApprover,
	"ERC20: approve to the zero address":       erc20.ErrInvalidSpender,
	"ERC20Permit: expired deadline":            erc2612.ErrExpiredSignature,
	"ERC20Permit: invalid signature":           erc2612.ErrInvalidSigner,
}

// EncodeSubmit returns the calldata for submit(referral).
func EncodeSubmit(referral *types.Address) ([]byte, error) {
	data, err := submitFn.EncodeCall(referral)
	if err != nil {
		return nil, fmt.Errorf("lido: encodeSubmit: %w", err)
	}
	return data, nil
}

// DecodeSubmit decodes the return data of submit: the shares minted.
func DecodeSubmit(data []byte) (*big.Int, error) {
	out, err := submitFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("lido: decodeSubmit: %w", err)
	}
	return out, nil
}

// EncodeSharesOf returns the calldata for sharesOf(account).
func EncodeSharesOf(account *types.Address) ([]byte, error) {
	data, err := sharesOfFn.EncodeCall(account)
	if err != nil {
		return nil, fmt.Errorf("lido: encodeSharesOf: %w", err)
	}
	return data, nil
}

// DecodeSharesOf decodes the return data of sharesOf.
func DecodeSharesOf(data []byte) (*big.Int, error) {
	out, err := sharesOfFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("lido: decodeSharesOf: %w", err)
	}
	return out, nil
}

// EncodeGetSharesByPooledEth returns the calldata for getSharesByPooledEth(ethAmount).
func EncodeGetSharesByPooledEth(ethAmount *big.Int) ([]byte, error) {
	data, err := getSharesByPooledEthFn.EncodeCall(ethAmount)
	if err != nil {
		return nil, fmt.Errorf("lido: encodeGetSharesByPooledEth: %w", err)
	}
	return data, nil
}

// DecodeGetSharesByPooledEth decodes the return data of getSharesByPooledEth, rounded down.
func DecodeGetSharesByPooledEth(data []byte) (*big.Int, error) {
	out, err := getSharesByPooledEthFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("lido: decodeGetSharesByPooledEth: %w", err)
	}
	return out, nil
}

// EncodeGetPooledEthByShares returns the calldata for getPooledEthByShares(sharesAmount).
func EncodeGetPooledEthByShares(sharesAmount *big.Int) ([]byte, error) {
	data, err := getPooledEthBySharesFn.EncodeCall(sharesAmount)
	if err != nil {
		return nil, fmt.Errorf("lido: encodeGetPooledEthByShares: %w", err)
	}
	return data, nil
}

// DecodeGetPooledEthByShares decodes the return data of getPooledEthByShares, rounded down.
func DecodeGetPooledEthByShares(data []byte) (*big.Int, error) {
	out, err := getPooledEthBySharesFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("lido: decodeGetPooledEthByShares: %w", err)
	}
	return out, nil
}

// EncodeGetPooledEthBySharesRoundUp returns the calldata for getPooledEthBySharesRoundUp(sharesAmount).
func EncodeGetPooledEthBySharesRoundUp(sharesAmount *big.Int) ([]byte, error) {
	data, err := getPooledEthBySharesRoundUpFn.EncodeCall(sharesAmount)
	if err != nil {
		return nil, fmt.Errorf("lido: encodeGetPooledEthBySharesRoundUp: %w", err)
	}
	return data, nil
}

// DecodeGetPooledEthBySharesRoundUp decodes the return data of getPooledEthBySharesRoundUp, rounded up.
func DecodeGetPooledEthBySharesRoundUp(data []byte) (*big.Int, error) {
	out, err := getPooledEthBySharesRoundUpFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("lido: decodeGetPooledEthBySharesRoundUp: %w", err)
	}
	return out, nil
}

// EncodeTransferShares returns the calldata for transferShares(recipient, sharesAmount).
func EncodeTransferShares(recipient *types.Address, sharesAmount *big.Int) ([]byte, error) {
	data, err := transferSharesFn.EncodeCall(recipient, sharesAmount)
	if err != nil {
		return nil, fmt.Errorf("lido: encodeTransferShares: %w", err)
	}
	return data, nil
}

// DecodeTransferShares decodes the return data of transferShares: the stETH amount moved.
func DecodeTransferShares(data []byte) (*big.Int, error) {
	out, err := transferSharesFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("lido: decodeTransferShares: %w", err)
	}
	return out, nil
}

// EncodeTransferSharesFrom returns the calldata for transferSharesFrom(sender, recipient, sharesAmount).
func EncodeTransferSharesFrom(sender, recipient *types.Address, sharesAmount *big.Int) ([]byte, error) {
	data, err := transferSharesFromFn.EncodeCall(sender, recipient, sharesAmount)
	if err != nil {
		return nil, fmt.Errorf("lido: encodeTransferSharesFrom: %w", err)
	}
	return data, nil
}

// DecodeTransferSharesFrom decodes the return data of transferSharesFrom: the stETH amount moved.
func DecodeTransferSharesFrom(data []byte) (*big.Int, error) {
	out, err := transferSharesFromFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("lido: decodeTransferSharesFrom: %w", err)
	}
	return out, nil
}

// EncodeGetTotalPooledEther returns the calldata for getTotalPooledEther().
func EncodeGetTotalPooledEther() []byte {
	return getTotalPooledEtherFn.SelectorBytes()
}

// DecodeGetTotalPooledEther decodes the return data of getTotalPooledEther.
func DecodeGetTotalPooledEther(data []byte) (*big.Int, error) {
	out, err := getTotalPooledEtherFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("lido: decodeGetTotalPooledEther: %w", err)
	}
	return out, nil
}

// EncodeGetTotalShares returns the calldata for getTotalShares().
func EncodeGetTotalShares() []byte {
	return getTotalSharesFn.SelectorBytes()
}

// DecodeGetTotalShares decodes the return data of getTotalShares.
func DecodeGetTotalShares(data []byte) (*big.Int, error) {
	out, err := getTotalSharesFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("lido: decodeGetTotalShares: %w", err)
	}
	return out, nil
}

// EncodeGetBufferedEther returns the calldata for getBufferedEther().
func EncodeGetBufferedEther() []byte {
	return getBufferedEtherFn.SelectorBytes()
}

// DecodeGetBufferedEther decodes the return data of getBufferedEther.
func DecodeGetBufferedEther(data []byte) (*big.Int, error) {
	out, err := getBufferedEtherFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("lido: decodeGetBufferedEther: %w", err)
	}
	return out, nil
}

// EncodeGetCurrentStakeLimit returns the calldata for getCurrentStakeLimit().
func EncodeGetCurrentStakeLimit() []byte {
	return getCurrentStakeLimitFn.SelectorBytes()
}

// DecodeGetCurrentStakeLimit decodes the return data of getCurrentStakeLimit: 2^256 - 1 when unlimited, 0 when paused or exhausted.
func DecodeGetCurrentStakeLimit(data []byte) (*big.Int, error) {
	out, err := getCurrentStakeLimitFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("lido: decodeGetCurrentStakeLimit: %w", err)
	}
	return out, nil
}

// EncodeGetStakeLimitFullInfo returns the calldata for getStakeLimitFullInfo().
func EncodeGetStakeLimitFullInfo() []byte {
	return getStakeLimitFullInfoFn.SelectorBytes()
}

// DecodeGetStakeLimitFullInfo decodes the return data of getStakeLimitFullInfo.
func DecodeGetStakeLimitFullInfo(data []byte) (*StakeLimitInfo, error) {
	vals, err := getStakeLimitFullInfoFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("lido: decodeGetStakeLimitFullInfo: %w", err)
	}
	isStakingPaused, ok := vals[0].(bool)
	if !ok {
		return nil, fmt.Errorf("lido: decodeGetStakeLimitFullInfo: unexpected decoded type for isStakingPaused: %T", vals[0])
	}
	isStakingLimitSet, ok := vals[1].(bool)
	if !ok {
		return nil, fmt.Errorf("lido: decodeGetStakeLimitFullInfo: unexpected decoded type for isStakingLimitSet: %T", vals[1])
	}
	currentStakeLimit, ok := vals[2].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("lido: decodeGetStakeLimitFullInfo: unexpected decoded type for currentStakeLimit: %T", vals[2])
	}
	maxStakeLimit, ok := vals[3].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("lido: decodeGetStakeLimitFullInfo: unexpected decoded type for maxStakeLimit: %T", vals[3])
	}
	maxStakeLimitGrowthBlocks, ok := vals[4].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("lido: decodeGetStakeLimitFullInfo: unexpected decoded type for maxStakeLimitGrowthBlocks: %T", vals[4])
	}
	prevStakeLimit, ok := vals[5].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("lido: decodeGetStakeLimitFullInfo: unexpected decoded type for prevStakeLimit: %T", vals[5])
	}
	prevStakeBlockNumber, ok := vals[6].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("lido: decodeGetStakeLimitFullInfo: unexpected decoded type for prevStakeBlockNumber: %T", vals[6])
	}
	return NewStakeLimitInfo(isStakingPaused, isStakingLimitSet, currentStakeLimit, maxStakeLimit, maxStakeLimitGrowthBlocks, prevStakeLimit, prevStakeBlockNumber), nil
}

// EncodeIsStakingPaused returns the calldata for isStakingPaused().
func EncodeIsStakingPaused() []byte {
	return isStakingPausedFn.SelectorBytes()
}

// DecodeIsStakingPaused decodes the return data of isStakingPaused.
func DecodeIsStakingPaused(data []byte) (bool, error) {
	out, err := isStakingPausedFn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("lido: decodeIsStakingPaused: %w", err)
	}
	return out, nil
}

// EncodeGetContractVersion returns the calldata for getContractVersion().
func EncodeGetContractVersion() []byte {
	return getContractVersionFn.SelectorBytes()
}

// DecodeGetContractVersion decodes the return data of getContractVersion.
func DecodeGetContractVersion(data []byte) (*big.Int, error) {
	out, err := getContractVersionFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("lido: decodeGetContractVersion: %w", err)
	}
	return out, nil
}

// EncodeGetLidoLocator returns the calldata for getLidoLocator().
func EncodeGetLidoLocator() []byte {
	return getLidoLocatorFn.SelectorBytes()
}

// DecodeGetLidoLocator decodes the return data of getLidoLocator.
func DecodeGetLidoLocator(data []byte) (*types.Address, error) {
	out, err := getLidoLocatorFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("lido: decodeGetLidoLocator: %w", err)
	}
	return out, nil
}

// EncodeEIP712Domain returns the calldata for eip712Domain().
func EncodeEIP712Domain() []byte {
	return eip712DomainFn.SelectorBytes()
}

// DecodeEIP712Domain decodes stETH's shortened eip712Domain return (name, version, chainId, verifyingContract) into the permit domain.
func DecodeEIP712Domain(data []byte) (*eip712.Domain, error) {
	vals, err := eip712DomainFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("lido: decodeEIP712Domain: %w", err)
	}
	name, ok := vals[0].(string)
	if !ok {
		return nil, fmt.Errorf("lido: decodeEIP712Domain: unexpected decoded type for name: %T", vals[0])
	}
	version, ok := vals[1].(string)
	if !ok {
		return nil, fmt.Errorf("lido: decodeEIP712Domain: unexpected decoded type for version: %T", vals[1])
	}
	chainID, ok := vals[2].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("lido: decodeEIP712Domain: unexpected decoded type for chainId: %T", vals[2])
	}
	verifyingContract, ok := vals[3].(*types.Address)
	if !ok {
		return nil, fmt.Errorf("lido: decodeEIP712Domain: unexpected decoded type for verifyingContract: %T", vals[3])
	}
	return eip712.NewDomain(name, version, chainID, verifyingContract, nil), nil
}

// DecodeError maps a WithdrawalQueue custom error or a Lido, StETH or WstETH revert string to its sentinel, else ErrUnknown with the reason or raw data.
func DecodeError(data []byte) error {
	if len(data) >= 4 {
		if sentinel, ok := withdrawalQueueErrors[abi.Selector(data[:4])]; ok {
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

// MapRevertError wraps a revert in err with DecodeError's result, keeping err in the chain, and returns other errors unchanged.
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
