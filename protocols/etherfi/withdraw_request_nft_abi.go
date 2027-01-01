package etherfi

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
)

// Function signatures from WithdrawRequestNFT; liquidityPool() and paused() reuse the WeETH and LiquidityPool encoders.
var (
	claimWithdrawFn          = abi.NewFunction("claimWithdraw", abi.NewTypes(abi.Uint256), nil)
	getClaimableAmountFn     = abi.NewFunction("getClaimableAmount", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Uint256))
	isFinalizedFn            = abi.NewFunction("isFinalized", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Bool))
	isValidFn                = abi.NewFunction("isValid", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Bool))
	batchClaimWithdrawFn     = abi.NewFunction("batchClaimWithdraw", abi.NewTypes(abi.Slice(abi.Uint256)), nil)
	getRequestFn             = abi.NewFunction("getRequest", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Tuple(abi.Uint96, abi.Uint96, abi.Bool, abi.Uint32)))
	nextRequestIDFn          = abi.NewFunction("nextRequestId", nil, abi.NewTypes(abi.Uint32))
	lastFinalizedRequestIDFn = abi.NewFunction("lastFinalizedRequestId", nil, abi.NewTypes(abi.Uint32))
)

// Event signatures from WithdrawRequestNFT.
var (
	withdrawRequestCreatedEvent = abi.NewEvent("WithdrawRequestCreated", []abi.EventParam{
		{Type: abi.Uint32, Indexed: true},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
		{Type: abi.Address},
	}, false)
	withdrawRequestClaimedEvent = abi.NewEvent("WithdrawRequestClaimed", []abi.EventParam{
		{Type: abi.Uint32, Indexed: true},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
		{Type: abi.Address},
	}, false)
)

// EncodeClaimWithdraw returns the calldata for claimWithdraw(requestID).
func EncodeClaimWithdraw(requestID *big.Int) ([]byte, error) {
	data, err := claimWithdrawFn.EncodeCall(requestID)
	if err != nil {
		return nil, fmt.Errorf("etherfi: encodeClaimWithdraw: %w", err)
	}
	return data, nil
}

// EncodeGetClaimableAmount returns the calldata for getClaimableAmount(requestID).
func EncodeGetClaimableAmount(requestID *big.Int) ([]byte, error) {
	data, err := getClaimableAmountFn.EncodeCall(requestID)
	if err != nil {
		return nil, fmt.Errorf("etherfi: encodeGetClaimableAmount: %w", err)
	}
	return data, nil
}

// DecodeGetClaimableAmount decodes the return data of getClaimableAmount, in wei.
func DecodeGetClaimableAmount(data []byte) (*big.Int, error) {
	out, err := getClaimableAmountFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("etherfi: decodeGetClaimableAmount: %w", err)
	}
	return out, nil
}

// EncodeIsFinalized returns the calldata for isFinalized(requestID).
func EncodeIsFinalized(requestID *big.Int) ([]byte, error) {
	data, err := isFinalizedFn.EncodeCall(requestID)
	if err != nil {
		return nil, fmt.Errorf("etherfi: encodeIsFinalized: %w", err)
	}
	return data, nil
}

// DecodeIsFinalized decodes the return data of isFinalized.
func DecodeIsFinalized(data []byte) (bool, error) {
	out, err := isFinalizedFn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("etherfi: decodeIsFinalized: %w", err)
	}
	return out, nil
}

// EncodeIsValid returns the calldata for isValid(requestID).
func EncodeIsValid(requestID *big.Int) ([]byte, error) {
	data, err := isValidFn.EncodeCall(requestID)
	if err != nil {
		return nil, fmt.Errorf("etherfi: encodeIsValid: %w", err)
	}
	return data, nil
}

// DecodeIsValid decodes the return data of isValid.
func DecodeIsValid(data []byte) (bool, error) {
	out, err := isValidFn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("etherfi: decodeIsValid: %w", err)
	}
	return out, nil
}

// EncodeBatchClaimWithdraw returns the calldata for batchClaimWithdraw(requestIDs).
func EncodeBatchClaimWithdraw(requestIDs []*big.Int) ([]byte, error) {
	data, err := batchClaimWithdrawFn.EncodeCall(requestIDs)
	if err != nil {
		return nil, fmt.Errorf("etherfi: encodeBatchClaimWithdraw: %w", err)
	}
	return data, nil
}

// EncodeGetRequest returns the calldata for getRequest(requestID).
func EncodeGetRequest(requestID *big.Int) ([]byte, error) {
	data, err := getRequestFn.EncodeCall(requestID)
	if err != nil {
		return nil, fmt.Errorf("etherfi: encodeGetRequest: %w", err)
	}
	return data, nil
}

// DecodeGetRequest decodes the return data of getRequest, all zero for a claimed or unknown request.
func DecodeGetRequest(data []byte) (*WithdrawRequest, error) {
	fields, err := getRequestFn.DecodeSingleReturn[[]any](data)
	if err != nil {
		return nil, fmt.Errorf("etherfi: decodeGetRequest: %w", err)
	}
	if len(fields) != 4 {
		return nil, fmt.Errorf("etherfi: decodeGetRequest: unexpected field count: %d", len(fields))
	}
	amountOfEETH, ok := fields[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("etherfi: decodeGetRequest: unexpected decoded type for amountOfEEth: %T", fields[0])
	}
	shareOfEETH, ok := fields[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("etherfi: decodeGetRequest: unexpected decoded type for shareOfEEth: %T", fields[1])
	}
	isValid, ok := fields[2].(bool)
	if !ok {
		return nil, fmt.Errorf("etherfi: decodeGetRequest: unexpected decoded type for isValid: %T", fields[2])
	}
	feeGwei, ok := fields[3].(uint32)
	if !ok {
		return nil, fmt.Errorf("etherfi: decodeGetRequest: unexpected decoded type for feeGwei: %T", fields[3])
	}
	return NewWithdrawRequest(amountOfEETH, shareOfEETH, isValid, feeGwei), nil
}

// EncodeNextRequestID returns the calldata for nextRequestId().
func EncodeNextRequestID() []byte {
	return nextRequestIDFn.SelectorBytes()
}

// DecodeNextRequestID decodes the return data of nextRequestId, widened to a token ID.
func DecodeNextRequestID(data []byte) (*big.Int, error) {
	out, err := nextRequestIDFn.DecodeSingleReturn[uint32](data)
	if err != nil {
		return nil, fmt.Errorf("etherfi: decodeNextRequestID: %w", err)
	}
	return new(big.Int).SetUint64(uint64(out)), nil
}

// EncodeLastFinalizedRequestID returns the calldata for lastFinalizedRequestId().
func EncodeLastFinalizedRequestID() []byte {
	return lastFinalizedRequestIDFn.SelectorBytes()
}

// DecodeLastFinalizedRequestID decodes the return data of lastFinalizedRequestId, widened to a token ID.
func DecodeLastFinalizedRequestID(data []byte) (*big.Int, error) {
	out, err := lastFinalizedRequestIDFn.DecodeSingleReturn[uint32](data)
	if err != nil {
		return nil, fmt.Errorf("etherfi: decodeLastFinalizedRequestID: %w", err)
	}
	return new(big.Int).SetUint64(uint64(out)), nil
}
