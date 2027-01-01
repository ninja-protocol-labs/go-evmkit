package etherfi

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// permitInputType mirrors ILiquidityPool.PermitInput (value, deadline, v, r, s).
var permitInputType = abi.Tuple(abi.Uint256, abi.Uint256, abi.Uint8, abi.Bytes32, abi.Bytes32)

// Function signatures from LiquidityPool.
var (
	depositFn                   = abi.NewFunction("deposit", nil, abi.NewTypes(abi.Uint256))
	depositWithReferralFn       = abi.NewFunction("deposit", abi.NewTypes(abi.Address), abi.NewTypes(abi.Uint256))
	requestWithdrawFn           = abi.NewFunction("requestWithdraw", abi.NewTypes(abi.Address, abi.Uint256), abi.NewTypes(abi.Uint256))
	getTotalPooledEtherFn       = abi.NewFunction("getTotalPooledEther", nil, abi.NewTypes(abi.Uint256))
	amountForShareFn            = abi.NewFunction("amountForShare", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Uint256))
	sharesForAmountFn           = abi.NewFunction("sharesForAmount", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Uint256))
	sharesForWithdrawalAmountFn = abi.NewFunction("sharesForWithdrawalAmount", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Uint256))
	getTotalEtherClaimOfFn      = abi.NewFunction("getTotalEtherClaimOf", abi.NewTypes(abi.Address), abi.NewTypes(abi.Uint256))
	minWithdrawAmountFn         = abi.NewFunction("minWithdrawAmount", nil, abi.NewTypes(abi.Uint256))
	maxWithdrawAmountFn         = abi.NewFunction("maxWithdrawAmount", nil, abi.NewTypes(abi.Uint256))
	pausedFn                    = abi.NewFunction("paused", nil, abi.NewTypes(abi.Bool))
	eETHFn                      = abi.NewFunction("eETH", nil, abi.NewTypes(abi.Address))
	withdrawRequestNFTFn        = abi.NewFunction("withdrawRequestNFT", nil, abi.NewTypes(abi.Address))
	requestWithdrawWithPermitFn = abi.NewFunction("requestWithdrawWithPermit", abi.NewTypes(abi.Address, abi.Uint256, permitInputType), abi.NewTypes(abi.Uint256))
)

// Event signatures from LiquidityPool.
var (
	depositEvent = abi.NewEvent("Deposit", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint256},
		{Type: abi.Uint8},
		{Type: abi.Address},
	}, false)
	withdrawEvent = abi.NewEvent("Withdraw", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address},
		{Type: abi.Uint256},
		{Type: abi.Uint8},
	}, false)
)

// EncodeDeposit returns the calldata for deposit().
func EncodeDeposit() []byte {
	return depositFn.SelectorBytes()
}

// DecodeDeposit decodes the return data of deposit, the eETH shares minted.
func DecodeDeposit(data []byte) (*big.Int, error) {
	out, err := depositFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("etherfi: decodeDeposit: %w", err)
	}
	return out, nil
}

// EncodeDepositWithReferral returns the calldata for deposit(referral).
func EncodeDepositWithReferral(referral *types.Address) ([]byte, error) {
	data, err := depositWithReferralFn.EncodeCall(referral)
	if err != nil {
		return nil, fmt.Errorf("etherfi: encodeDepositWithReferral: %w", err)
	}
	return data, nil
}

// EncodeRequestWithdraw returns the calldata for requestWithdraw(recipient, amount).
func EncodeRequestWithdraw(recipient *types.Address, amount *big.Int) ([]byte, error) {
	data, err := requestWithdrawFn.EncodeCall(recipient, amount)
	if err != nil {
		return nil, fmt.Errorf("etherfi: encodeRequestWithdraw: %w", err)
	}
	return data, nil
}

// DecodeRequestWithdraw decodes the return data of requestWithdraw, the request ID minted as the WithdrawRequestNFT token ID.
func DecodeRequestWithdraw(data []byte) (*big.Int, error) {
	out, err := requestWithdrawFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("etherfi: decodeRequestWithdraw: %w", err)
	}
	return out, nil
}

// EncodeGetTotalPooledEther returns the calldata for getTotalPooledEther().
func EncodeGetTotalPooledEther() []byte {
	return getTotalPooledEtherFn.SelectorBytes()
}

// DecodeGetTotalPooledEther decodes the return data of getTotalPooledEther, in wei.
func DecodeGetTotalPooledEther(data []byte) (*big.Int, error) {
	out, err := getTotalPooledEtherFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("etherfi: decodeGetTotalPooledEther: %w", err)
	}
	return out, nil
}

// EncodeAmountForShare returns the calldata for amountForShare(share).
func EncodeAmountForShare(share *big.Int) ([]byte, error) {
	data, err := amountForShareFn.EncodeCall(share)
	if err != nil {
		return nil, fmt.Errorf("etherfi: encodeAmountForShare: %w", err)
	}
	return data, nil
}

// DecodeAmountForShare decodes the return data of amountForShare, in wei rounded down.
func DecodeAmountForShare(data []byte) (*big.Int, error) {
	out, err := amountForShareFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("etherfi: decodeAmountForShare: %w", err)
	}
	return out, nil
}

// EncodeSharesForAmount returns the calldata for sharesForAmount(amount).
func EncodeSharesForAmount(amount *big.Int) ([]byte, error) {
	data, err := sharesForAmountFn.EncodeCall(amount)
	if err != nil {
		return nil, fmt.Errorf("etherfi: encodeSharesForAmount: %w", err)
	}
	return data, nil
}

// DecodeSharesForAmount decodes the return data of sharesForAmount, rounded down.
func DecodeSharesForAmount(data []byte) (*big.Int, error) {
	out, err := sharesForAmountFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("etherfi: decodeSharesForAmount: %w", err)
	}
	return out, nil
}

// EncodeSharesForWithdrawalAmount returns the calldata for sharesForWithdrawalAmount(amount).
func EncodeSharesForWithdrawalAmount(amount *big.Int) ([]byte, error) {
	data, err := sharesForWithdrawalAmountFn.EncodeCall(amount)
	if err != nil {
		return nil, fmt.Errorf("etherfi: encodeSharesForWithdrawalAmount: %w", err)
	}
	return data, nil
}

// DecodeSharesForWithdrawalAmount decodes the return data of sharesForWithdrawalAmount, rounded up.
func DecodeSharesForWithdrawalAmount(data []byte) (*big.Int, error) {
	out, err := sharesForWithdrawalAmountFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("etherfi: decodeSharesForWithdrawalAmount: %w", err)
	}
	return out, nil
}

// EncodeGetTotalEtherClaimOf returns the calldata for getTotalEtherClaimOf(user).
func EncodeGetTotalEtherClaimOf(user *types.Address) ([]byte, error) {
	data, err := getTotalEtherClaimOfFn.EncodeCall(user)
	if err != nil {
		return nil, fmt.Errorf("etherfi: encodeGetTotalEtherClaimOf: %w", err)
	}
	return data, nil
}

// DecodeGetTotalEtherClaimOf decodes the return data of getTotalEtherClaimOf, in wei.
func DecodeGetTotalEtherClaimOf(data []byte) (*big.Int, error) {
	out, err := getTotalEtherClaimOfFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("etherfi: decodeGetTotalEtherClaimOf: %w", err)
	}
	return out, nil
}

// EncodeMinWithdrawAmount returns the calldata for minWithdrawAmount().
func EncodeMinWithdrawAmount() []byte {
	return minWithdrawAmountFn.SelectorBytes()
}

// DecodeMinWithdrawAmount decodes the return data of minWithdrawAmount, in wei.
func DecodeMinWithdrawAmount(data []byte) (*big.Int, error) {
	out, err := minWithdrawAmountFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("etherfi: decodeMinWithdrawAmount: %w", err)
	}
	return out, nil
}

// EncodeMaxWithdrawAmount returns the calldata for maxWithdrawAmount().
func EncodeMaxWithdrawAmount() []byte {
	return maxWithdrawAmountFn.SelectorBytes()
}

// DecodeMaxWithdrawAmount decodes the return data of maxWithdrawAmount, in wei.
func DecodeMaxWithdrawAmount(data []byte) (*big.Int, error) {
	out, err := maxWithdrawAmountFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("etherfi: decodeMaxWithdrawAmount: %w", err)
	}
	return out, nil
}

// EncodePaused returns the calldata for paused().
func EncodePaused() []byte {
	return pausedFn.SelectorBytes()
}

// DecodePaused decodes the return data of paused.
func DecodePaused(data []byte) (bool, error) {
	out, err := pausedFn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("etherfi: decodePaused: %w", err)
	}
	return out, nil
}

// EncodeEETH returns the calldata for eETH().
func EncodeEETH() []byte {
	return eETHFn.SelectorBytes()
}

// DecodeEETH decodes the return data of eETH.
func DecodeEETH(data []byte) (*types.Address, error) {
	out, err := eETHFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("etherfi: decodeEETH: %w", err)
	}
	return out, nil
}

// EncodeWithdrawRequestNFT returns the calldata for withdrawRequestNFT().
func EncodeWithdrawRequestNFT() []byte {
	return withdrawRequestNFTFn.SelectorBytes()
}

// DecodeWithdrawRequestNFT decodes the return data of withdrawRequestNFT.
func DecodeWithdrawRequestNFT(data []byte) (*types.Address, error) {
	out, err := withdrawRequestNFTFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("etherfi: decodeWithdrawRequestNFT: %w", err)
	}
	return out, nil
}

// EncodeRequestWithdrawWithPermit returns the calldata for requestWithdrawWithPermit(recipient, amount, permit).
func EncodeRequestWithdrawWithPermit(recipient *types.Address, amount *big.Int, permit *PermitInput) ([]byte, error) {
	if permit == nil || permit.Signature == nil || permit.Signature.IsZero() {
		return nil, fmt.Errorf("etherfi: encodeRequestWithdrawWithPermit: permit signature is nil or empty")
	}
	r, s := permit.Signature.RBytes(), permit.Signature.SBytes()
	data, err := requestWithdrawWithPermitFn.EncodeCall(recipient, amount, []any{permit.Value, permit.Deadline, permit.Signature.LegacyVByte(), r[:], s[:]})
	if err != nil {
		return nil, fmt.Errorf("etherfi: encodeRequestWithdrawWithPermit: %w", err)
	}
	return data, nil
}
