package umbrella

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

var ioDataTuple = abi.Tuple(abi.Address, abi.Address, abi.Uint256)

// Function signatures from IUmbrellaBatchHelper, owner and rescue calls left out.
var (
	initializePathFn     = abi.NewFunction("initializePath", abi.NewTypes(abi.Slice(abi.Address)), nil)
	cooldownPermitFn     = abi.NewFunction("cooldownPermit", abi.NewTypes(abi.Tuple(abi.Address, abi.Uint256, abi.Uint8, abi.Bytes32, abi.Bytes32)), nil)
	claimRewardsPermitFn = abi.NewFunction("claimRewardsPermit", abi.NewTypes(abi.Tuple(abi.Address, abi.Slice(abi.Address), abi.Uint256, abi.Uint8, abi.Bytes32, abi.Bytes32, abi.Bool)), nil)
	batchPermitFn        = abi.NewFunction("permit", abi.NewTypes(abi.Tuple(abi.Address, abi.Uint256, abi.Uint256, abi.Uint8, abi.Bytes32, abi.Bytes32)), nil)
	batchDepositFn       = abi.NewFunction("deposit", abi.NewTypes(ioDataTuple), nil)
	batchRedeemFn        = abi.NewFunction("redeem", abi.NewTypes(ioDataTuple), nil)
	multicallFn          = abi.NewFunction("multicall", abi.NewTypes(abi.Slice(abi.Bytes)), abi.NewTypes(abi.Slice(abi.Bytes)))
)

// EncodeInitializePath returns the calldata for initializePath(stakeTokens).
func EncodeInitializePath(stakeTokens []types.Address) ([]byte, error) {
	data, err := initializePathFn.EncodeCall(stakeTokens)
	if err != nil {
		return nil, fmt.Errorf("umbrella: encodeInitializePath: %w", err)
	}
	return data, nil
}

// EncodeCooldownPermit returns the calldata for cooldownPermit((stakeToken, deadline, v, r, s)).
func EncodeCooldownPermit(stakeToken *types.Address, deadline *big.Int, sig *types.Signature) ([]byte, error) {
	if sig == nil || sig.IsZero() {
		return nil, fmt.Errorf("umbrella: encodeCooldownPermit: signature is nil or empty")
	}
	r, s := sig.RBytes(), sig.SBytes()
	data, err := cooldownPermitFn.EncodeCall([]any{stakeToken, deadline, sig.LegacyVByte(), r[:], s[:]})
	if err != nil {
		return nil, fmt.Errorf("umbrella: encodeCooldownPermit: %w", err)
	}
	return data, nil
}

// EncodeClaimRewardsPermit returns the calldata for claimRewardsPermit((stakeToken, rewards, deadline, v, r, s, restake)).
func EncodeClaimRewardsPermit(stakeToken *types.Address, rewards []types.Address, deadline *big.Int, sig *types.Signature, restake bool) ([]byte, error) {
	if sig == nil || sig.IsZero() {
		return nil, fmt.Errorf("umbrella: encodeClaimRewardsPermit: signature is nil or empty")
	}
	r, s := sig.RBytes(), sig.SBytes()
	data, err := claimRewardsPermitFn.EncodeCall([]any{stakeToken, rewards, deadline, sig.LegacyVByte(), r[:], s[:], restake})
	if err != nil {
		return nil, fmt.Errorf("umbrella: encodeClaimRewardsPermit: %w", err)
	}
	return data, nil
}

// EncodeBatchPermit returns the calldata for the helper's permit((token, value, deadline, v, r, s)).
func EncodeBatchPermit(token *types.Address, value, deadline *big.Int, sig *types.Signature) ([]byte, error) {
	if sig == nil || sig.IsZero() {
		return nil, fmt.Errorf("umbrella: encodeBatchPermit: signature is nil or empty")
	}
	r, s := sig.RBytes(), sig.SBytes()
	data, err := batchPermitFn.EncodeCall([]any{token, value, deadline, sig.LegacyVByte(), r[:], s[:]})
	if err != nil {
		return nil, fmt.Errorf("umbrella: encodeBatchPermit: %w", err)
	}
	return data, nil
}

// EncodeBatchDeposit returns the calldata for the helper's deposit((stakeToken, edgeToken, value)).
func EncodeBatchDeposit(stakeToken, edgeToken *types.Address, value *big.Int) ([]byte, error) {
	data, err := batchDepositFn.EncodeCall([]any{stakeToken, edgeToken, value})
	if err != nil {
		return nil, fmt.Errorf("umbrella: encodeBatchDeposit: %w", err)
	}
	return data, nil
}

// EncodeBatchRedeem returns the calldata for the helper's redeem((stakeToken, edgeToken, value)).
func EncodeBatchRedeem(stakeToken, edgeToken *types.Address, value *big.Int) ([]byte, error) {
	data, err := batchRedeemFn.EncodeCall([]any{stakeToken, edgeToken, value})
	if err != nil {
		return nil, fmt.Errorf("umbrella: encodeBatchRedeem: %w", err)
	}
	return data, nil
}

// EncodeMulticall returns the calldata for multicall(data), each entry being calldata for one helper call.
func EncodeMulticall(calls [][]byte) ([]byte, error) {
	data, err := multicallFn.EncodeCall(calls)
	if err != nil {
		return nil, fmt.Errorf("umbrella: encodeMulticall: %w", err)
	}
	return data, nil
}

// DecodeMulticall decodes the return data of multicall, one entry per call, empty for the helper's own calls.
func DecodeMulticall(data []byte) ([][]byte, error) {
	elems, err := multicallFn.DecodeSingleReturn[[]any](data)
	if err != nil {
		return nil, fmt.Errorf("umbrella: decodeMulticall: %w", err)
	}
	out := make([][]byte, len(elems))
	for i, e := range elems {
		b, ok := e.([]byte)
		if !ok {
			return nil, fmt.Errorf("umbrella: decodeMulticall: results[%d]: unexpected decoded type: %T", i, e)
		}
		out[i] = b
	}
	return out, nil
}
