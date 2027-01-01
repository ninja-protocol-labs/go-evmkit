package rocketpool

import (
	"errors"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
)

// Sentinels for Rocket Pool revert reasons without an erc20 equivalent.
var (
	ErrDepositsDisabled       = errors.New("deposits disabled")
	ErrBelowMinimumDeposit    = errors.New("below minimum deposit")
	ErrDepositPoolFull        = errors.New("deposit pool full")
	ErrOutdatedContract       = errors.New("invalid or outdated contract")
	ErrContractNotFound       = errors.New("contract not found")
	ErrInvalidMintAmount      = errors.New("invalid mint amount")
	ErrInvalidBurnAmount      = errors.New("invalid burn amount")
	ErrInsufficientCollateral = errors.New("insufficient collateral")
	ErrDepositDelay           = errors.New("deposit delay not passed")
	ErrZeroNetworkBalance     = errors.New("zero network balance")
	ErrUnknown                = errors.New("unknown revert")
)

// revertReasons maps the RocketDepositPool, RocketTokenRETH, RocketBase and OpenZeppelin 3.4 ERC20 revert strings to sentinels.
var revertReasons = map[string]error{
	"Deposits into Rocket Pool are currently disabled":                       ErrDepositsDisabled,
	"The deposited amount is less than the minimum deposit size":             ErrBelowMinimumDeposit,
	"The deposit pool size after depositing exceeds the maximum size":        ErrDepositPoolFull,
	"Invalid or outdated contract":                                           ErrOutdatedContract,
	"Contract not found":                                                     ErrContractNotFound,
	"Invalid token mint amount":                                              ErrInvalidMintAmount,
	"Invalid token burn amount":                                              ErrInvalidBurnAmount,
	"Insufficient ETH balance for exchange":                                  ErrInsufficientCollateral,
	"Insufficient excess balance for withdrawal":                             ErrInsufficientCollateral,
	"Not enough time has passed since deposit":                               ErrDepositDelay,
	"Cannot calculate rETH token amount while total network balance is zero": ErrZeroNetworkBalance,
	"Insufficient rETH balance":                                              erc20.ErrInsufficientBalance,
	"ERC20: transfer amount exceeds balance":                                 erc20.ErrInsufficientBalance,
	"ERC20: burn amount exceeds balance":                                     erc20.ErrInsufficientBalance,
	"ERC20: transfer amount exceeds allowance":                               erc20.ErrInsufficientAllowance,
	"ERC20: decreased allowance below zero":                                  erc20.ErrInsufficientAllowance,
	"ERC20: transfer from the zero address":                                  erc20.ErrInvalidSender,
	"ERC20: burn from the zero address":                                      erc20.ErrInvalidSender,
	"ERC20: transfer to the zero address":                                    erc20.ErrInvalidReceiver,
	"ERC20: mint to the zero address":                                        erc20.ErrInvalidReceiver,
	"ERC20: approve from the zero address":                                   erc20.ErrInvalidApprover,
	"ERC20: approve to the zero address":                                     erc20.ErrInvalidSpender,
}

// DecodeError maps a Rocket Pool or rETH revert string to its sentinel, else ErrUnknown with the reason or raw data.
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

// MapRevertError wraps a revert in err with DecodeError's result, keeping err in the chain, and returns other errors unchanged, so apply it to promoted rETH ERC-20 errors too.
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
