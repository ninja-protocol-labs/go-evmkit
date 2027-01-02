package kelp

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// Function signatures of the Kelp rsETH mint limit and transfer block views, with the ERC-20 surface left to erc20.
var (
	maxMintAmountPerDayFn     = abi.NewFunction("maxMintAmountPerDay", nil, abi.NewTypes(abi.Uint256))
	remainingDailyMintLimitFn = abi.NewFunction("remainingDailyMintLimit", nil, abi.NewTypes(abi.Uint256))
	transfersBlockedUntilFn   = abi.NewFunction("transfersBlockedUntil", abi.NewTypes(abi.Address), abi.NewTypes(abi.Uint256))
	isPermanentlyExemptFn     = abi.NewFunction("isPermanentlyExempt", abi.NewTypes(abi.Address), abi.NewTypes(abi.Bool))
)

// EncodeMaxMintAmountPerDay returns the calldata for maxMintAmountPerDay().
func EncodeMaxMintAmountPerDay() []byte {
	return maxMintAmountPerDayFn.SelectorBytes()
}

// DecodeMaxMintAmountPerDay decodes the return data of maxMintAmountPerDay, the daily cap on rsETH minting.
func DecodeMaxMintAmountPerDay(data []byte) (*big.Int, error) {
	out, err := maxMintAmountPerDayFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("kelp: decodeMaxMintAmountPerDay: %w", err)
	}
	return out, nil
}

// EncodeRemainingDailyMintLimit returns the calldata for remainingDailyMintLimit().
func EncodeRemainingDailyMintLimit() []byte {
	return remainingDailyMintLimitFn.SelectorBytes()
}

// DecodeRemainingDailyMintLimit decodes the return data of remainingDailyMintLimit, the rsETH that can still be minted in the current period.
func DecodeRemainingDailyMintLimit(data []byte) (*big.Int, error) {
	out, err := remainingDailyMintLimitFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("kelp: decodeRemainingDailyMintLimit: %w", err)
	}
	return out, nil
}

// EncodeTransfersBlockedUntil returns the calldata for transfersBlockedUntil(user).
func EncodeTransfersBlockedUntil(user *types.Address) ([]byte, error) {
	data, err := transfersBlockedUntilFn.EncodeCall(user)
	if err != nil {
		return nil, fmt.Errorf("kelp: encodeTransfersBlockedUntil: %w", err)
	}
	return data, nil
}

// DecodeTransfersBlockedUntil decodes the return data of transfersBlockedUntil, the timestamp until which the User cannot send or receive rsETH, 0 when free.
func DecodeTransfersBlockedUntil(data []byte) (*big.Int, error) {
	out, err := transfersBlockedUntilFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("kelp: decodeTransfersBlockedUntil: %w", err)
	}
	return out, nil
}

// EncodeIsPermanentlyExempt returns the calldata for isPermanentlyExempt(user).
func EncodeIsPermanentlyExempt(user *types.Address) ([]byte, error) {
	data, err := isPermanentlyExemptFn.EncodeCall(user)
	if err != nil {
		return nil, fmt.Errorf("kelp: encodeIsPermanentlyExempt: %w", err)
	}
	return data, nil
}

// DecodeIsPermanentlyExempt decodes the return data of isPermanentlyExempt, whether the User can never be transfer blocked.
func DecodeIsPermanentlyExempt(data []byte) (bool, error) {
	out, err := isPermanentlyExemptFn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("kelp: decodeIsPermanentlyExempt: %w", err)
	}
	return out, nil
}
