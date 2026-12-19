package v3

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// Function signatures from ICreditDelegationToken, where the scaled getters, POOL() and nonces() share the aToken and erc2612 encoders.
var (
	approveDelegationFn  = abi.NewFunction("approveDelegation", abi.NewTypes(abi.Address, abi.Uint256), nil)
	renounceDelegationFn = abi.NewFunction("renounceDelegation", abi.NewTypes(abi.Address), nil)
	borrowAllowanceFn    = abi.NewFunction("borrowAllowance", abi.NewTypes(abi.Address, abi.Address), abi.NewTypes(abi.Uint256))
	delegationWithSigFn  = abi.NewFunction("delegationWithSig", abi.NewTypes(abi.Address, abi.Address, abi.Uint256, abi.Uint256, abi.Uint8, abi.Bytes32, abi.Bytes32), nil)
)

// borrowAllowanceDelegatedEvent is ICreditDelegationToken's BorrowAllowanceDelegated, with every parameter but the amount indexed.
var borrowAllowanceDelegatedEvent = abi.NewEvent("BorrowAllowanceDelegated", []abi.EventParam{
	{Type: abi.Address, Indexed: true},
	{Type: abi.Address, Indexed: true},
	{Type: abi.Address, Indexed: true},
	{Type: abi.Uint256},
}, false)

// EncodeApproveDelegation returns the calldata for approveDelegation(delegatee, amount).
func EncodeApproveDelegation(delegatee *types.Address, amount *big.Int) ([]byte, error) {
	data, err := approveDelegationFn.EncodeCall(delegatee, amount)
	if err != nil {
		return nil, fmt.Errorf("aavev3: encodeApproveDelegation: %w", err)
	}
	return data, nil
}

// EncodeRenounceDelegation returns the calldata for renounceDelegation(delegator).
func EncodeRenounceDelegation(delegator *types.Address) ([]byte, error) {
	data, err := renounceDelegationFn.EncodeCall(delegator)
	if err != nil {
		return nil, fmt.Errorf("aavev3: encodeRenounceDelegation: %w", err)
	}
	return data, nil
}

// EncodeBorrowAllowance returns the calldata for borrowAllowance(fromUser, toUser).
func EncodeBorrowAllowance(fromUser, toUser *types.Address) ([]byte, error) {
	data, err := borrowAllowanceFn.EncodeCall(fromUser, toUser)
	if err != nil {
		return nil, fmt.Errorf("aavev3: encodeBorrowAllowance: %w", err)
	}
	return data, nil
}

// DecodeBorrowAllowance decodes the return data of borrowAllowance: how much toUser may still borrow on fromUser's credit.
func DecodeBorrowAllowance(data []byte) (*big.Int, error) {
	out, err := borrowAllowanceFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: decodeBorrowAllowance: %w", err)
	}
	return out, nil
}

// EncodeDelegationWithSig returns the calldata for delegationWithSig(delegator, delegatee, value, deadline, v, r, s).
func EncodeDelegationWithSig(delegator, delegatee *types.Address, amount, deadline *big.Int, sig *types.Signature) ([]byte, error) {
	if sig.IsZero() {
		return nil, fmt.Errorf("aavev3: encodeDelegationWithSig: signature is nil or empty")
	}
	r, s := make([]byte, 32), make([]byte, 32)
	sig.R().FillBytes(r)
	sig.S().FillBytes(s)
	data, err := delegationWithSigFn.EncodeCall(delegator, delegatee, amount, deadline, uint8(sig.LegacyV().Uint64()), r, s)
	if err != nil {
		return nil, fmt.Errorf("aavev3: encodeDelegationWithSig: %w", err)
	}
	return data, nil
}

// ExtractBorrowAllowanceDelegations pulls every BorrowAllowanceDelegated log out of logs from any Aave V3 debt token and fails the whole call on one malformed match, so pass only non-removed logs from trusted contracts.
func ExtractBorrowAllowanceDelegations(logs []core.Log) ([]BorrowAllowanceDelegatedEvent, error) {
	var events []BorrowAllowanceDelegatedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !borrowAllowanceDelegatedEvent.Matches(topic0) || len(log.Topics) != borrowAllowanceDelegatedEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("aavev3: extractBorrowAllowanceDelegations: logs[%d]: %w", i, err)
		}
		vals, err := borrowAllowanceDelegatedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("aavev3: extractBorrowAllowanceDelegations: logs[%d]: %w", i, err)
		}
		fromUser, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("aavev3: extractBorrowAllowanceDelegations: logs[%d]: unexpected decoded type for fromUser: %T", i, vals[0])
		}
		toUser, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("aavev3: extractBorrowAllowanceDelegations: logs[%d]: unexpected decoded type for toUser: %T", i, vals[1])
		}
		asset, ok := vals[2].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("aavev3: extractBorrowAllowanceDelegations: logs[%d]: unexpected decoded type for asset: %T", i, vals[2])
		}
		amount, ok := vals[3].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("aavev3: extractBorrowAllowanceDelegations: logs[%d]: unexpected decoded type for amount: %T", i, vals[3])
		}
		events = append(events, *NewBorrowAllowanceDelegatedEvent(log.Address, fromUser, toUser, asset, amount))
	}
	return events, nil
}
