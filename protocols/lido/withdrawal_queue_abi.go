package lido

import (
	"errors"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc721"
)

// permitInputType mirrors WithdrawalQueue.PermitInput (value, deadline, v, r, s).
var permitInputType = abi.Tuple(abi.Uint256, abi.Uint256, abi.Uint8, abi.Bytes32, abi.Bytes32)

// Function signatures from WithdrawalQueueERC721.
var (
	requestWithdrawalsFn                 = abi.NewFunction("requestWithdrawals", abi.NewTypes(abi.Slice(abi.Uint256), abi.Address), abi.NewTypes(abi.Slice(abi.Uint256)))
	requestWithdrawalsWstETHFn           = abi.NewFunction("requestWithdrawalsWstETH", abi.NewTypes(abi.Slice(abi.Uint256), abi.Address), abi.NewTypes(abi.Slice(abi.Uint256)))
	requestWithdrawalsWithPermitFn       = abi.NewFunction("requestWithdrawalsWithPermit", abi.NewTypes(abi.Slice(abi.Uint256), abi.Address, permitInputType), abi.NewTypes(abi.Slice(abi.Uint256)))
	requestWithdrawalsWstETHWithPermitFn = abi.NewFunction("requestWithdrawalsWstETHWithPermit", abi.NewTypes(abi.Slice(abi.Uint256), abi.Address, permitInputType), abi.NewTypes(abi.Slice(abi.Uint256)))
	getWithdrawalRequestsFn              = abi.NewFunction("getWithdrawalRequests", abi.NewTypes(abi.Address), abi.NewTypes(abi.Slice(abi.Uint256)))
	getWithdrawalStatusFn                = abi.NewFunction("getWithdrawalStatus", abi.NewTypes(abi.Slice(abi.Uint256)), abi.NewTypes(abi.Slice(abi.Tuple(abi.Uint256, abi.Uint256, abi.Address, abi.Uint256, abi.Bool, abi.Bool))))
	getClaimableEtherFn                  = abi.NewFunction("getClaimableEther", abi.NewTypes(abi.Slice(abi.Uint256), abi.Slice(abi.Uint256)), abi.NewTypes(abi.Slice(abi.Uint256)))
	findCheckpointHintsFn                = abi.NewFunction("findCheckpointHints", abi.NewTypes(abi.Slice(abi.Uint256), abi.Uint256, abi.Uint256), abi.NewTypes(abi.Slice(abi.Uint256)))
	claimWithdrawalFn                    = abi.NewFunction("claimWithdrawal", abi.NewTypes(abi.Uint256), nil)
	claimWithdrawalsFn                   = abi.NewFunction("claimWithdrawals", abi.NewTypes(abi.Slice(abi.Uint256), abi.Slice(abi.Uint256)), nil)
	claimWithdrawalsToFn                 = abi.NewFunction("claimWithdrawalsTo", abi.NewTypes(abi.Slice(abi.Uint256), abi.Slice(abi.Uint256), abi.Address), nil)
	getLastRequestIDFn                   = abi.NewFunction("getLastRequestId", nil, abi.NewTypes(abi.Uint256))
	getLastFinalizedRequestIDFn          = abi.NewFunction("getLastFinalizedRequestId", nil, abi.NewTypes(abi.Uint256))
	getLastCheckpointIndexFn             = abi.NewFunction("getLastCheckpointIndex", nil, abi.NewTypes(abi.Uint256))
	getLockedEtherAmountFn               = abi.NewFunction("getLockedEtherAmount", nil, abi.NewTypes(abi.Uint256))
	unfinalizedRequestNumberFn           = abi.NewFunction("unfinalizedRequestNumber", nil, abi.NewTypes(abi.Uint256))
	unfinalizedStETHFn                   = abi.NewFunction("unfinalizedStETH", nil, abi.NewTypes(abi.Uint256))
	bunkerModeSinceTimestampFn           = abi.NewFunction("bunkerModeSinceTimestamp", nil, abi.NewTypes(abi.Uint256))
	isBunkerModeActiveFn                 = abi.NewFunction("isBunkerModeActive", nil, abi.NewTypes(abi.Bool))
	isPausedFn                           = abi.NewFunction("isPaused", nil, abi.NewTypes(abi.Bool))
	minStETHWithdrawalAmountFn           = abi.NewFunction("MIN_STETH_WITHDRAWAL_AMOUNT", nil, abi.NewTypes(abi.Uint256))
	maxStETHWithdrawalAmountFn           = abi.NewFunction("MAX_STETH_WITHDRAWAL_AMOUNT", nil, abi.NewTypes(abi.Uint256))
	stETHConstantFn                      = abi.NewFunction("STETH", nil, abi.NewTypes(abi.Address))
	wstETHConstantFn                     = abi.NewFunction("WSTETH", nil, abi.NewTypes(abi.Address))
)

// Event signatures from WithdrawalQueueBase.
var (
	withdrawalRequestedEvent = abi.NewEvent("WithdrawalRequested", []abi.EventParam{
		{Type: abi.Uint256, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
	}, false)
	withdrawalsFinalizedEvent = abi.NewEvent("WithdrawalsFinalized", []abi.EventParam{
		{Type: abi.Uint256, Indexed: true},
		{Type: abi.Uint256, Indexed: true},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
	}, false)
	withdrawalClaimedEvent = abi.NewEvent("WithdrawalClaimed", []abi.EventParam{
		{Type: abi.Uint256, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint256},
	}, false)
)

// Custom errors from WithdrawalQueue, WithdrawalQueueBase, WithdrawalQueueERC721 and PausableUntil that a user call can hit.
var (
	errResumedExpected                       = abi.NewError("ResumedExpected", nil)
	errRequestAmountTooSmall                 = abi.NewError("RequestAmountTooSmall", abi.NewTypes(abi.Uint256))
	errRequestAmountTooLarge                 = abi.NewError("RequestAmountTooLarge", abi.NewTypes(abi.Uint256))
	errRequestIDsNotSorted                   = abi.NewError("RequestIdsNotSorted", nil)
	errZeroRecipient                         = abi.NewError("ZeroRecipient", nil)
	errArraysLengthMismatch                  = abi.NewError("ArraysLengthMismatch", abi.NewTypes(abi.Uint256, abi.Uint256))
	errNotOwner                              = abi.NewError("NotOwner", abi.NewTypes(abi.Address, abi.Address))
	errInvalidRequestID                      = abi.NewError("InvalidRequestId", abi.NewTypes(abi.Uint256))
	errInvalidRequestIDRange                 = abi.NewError("InvalidRequestIdRange", abi.NewTypes(abi.Uint256, abi.Uint256))
	errRequestNotFoundOrNotFinalized         = abi.NewError("RequestNotFoundOrNotFinalized", abi.NewTypes(abi.Uint256))
	errRequestAlreadyClaimed                 = abi.NewError("RequestAlreadyClaimed", abi.NewTypes(abi.Uint256))
	errInvalidHint                           = abi.NewError("InvalidHint", abi.NewTypes(abi.Uint256))
	errNotEnoughEther                        = abi.NewError("NotEnoughEther", nil)
	errCantSendValueRecipientMayHaveReverted = abi.NewError("CantSendValueRecipientMayHaveReverted", nil)
	errApprovalToOwner                       = abi.NewError("ApprovalToOwner", nil)
	errApproveToCaller                       = abi.NewError("ApproveToCaller", nil)
	errNotOwnerOrApprovedForAll              = abi.NewError("NotOwnerOrApprovedForAll", abi.NewTypes(abi.Address))
	errNotOwnerOrApproved                    = abi.NewError("NotOwnerOrApproved", abi.NewTypes(abi.Address))
	errTransferFromIncorrectOwner            = abi.NewError("TransferFromIncorrectOwner", abi.NewTypes(abi.Address, abi.Address))
	errTransferToZeroAddress                 = abi.NewError("TransferToZeroAddress", nil)
	errTransferFromZeroAddress               = abi.NewError("TransferFromZeroAddress", nil)
	errTransferToThemselves                  = abi.NewError("TransferToThemselves", nil)
	errTransferToNonIERC721Receiver          = abi.NewError("TransferToNonIERC721Receiver", abi.NewTypes(abi.Address))
	errInvalidOwnerAddress                   = abi.NewError("InvalidOwnerAddress", abi.NewTypes(abi.Address))
)

// Sentinels for WithdrawalQueue custom errors without an erc721 equivalent.
var (
	ErrPaused                        = errors.New("withdrawal queue paused")
	ErrRequestAmountTooSmall         = errors.New("request amount too small")
	ErrRequestAmountTooLarge         = errors.New("request amount too large")
	ErrRequestIDsNotSorted           = errors.New("request ids not sorted")
	ErrZeroRecipient                 = errors.New("zero recipient")
	ErrArraysLengthMismatch          = errors.New("arrays length mismatch")
	ErrNotOwner                      = errors.New("not request owner")
	ErrInvalidRequestID              = errors.New("invalid request id")
	ErrInvalidRequestIDRange         = errors.New("invalid checkpoint index range")
	ErrRequestNotFoundOrNotFinalized = errors.New("request not found or not finalized")
	ErrRequestAlreadyClaimed         = errors.New("request already claimed")
	ErrInvalidHint                   = errors.New("invalid checkpoint hint")
	ErrNotEnoughEther                = errors.New("not enough ether")
	ErrRecipientMayHaveReverted      = errors.New("recipient may have reverted")
)

// withdrawalQueueErrors maps each WithdrawalQueue custom error selector to its sentinel, reusing erc721's for the unstETH NFT ones.
var withdrawalQueueErrors = map[abi.Selector]error{
	errResumedExpected.Selector():                       ErrPaused,
	errRequestAmountTooSmall.Selector():                 ErrRequestAmountTooSmall,
	errRequestAmountTooLarge.Selector():                 ErrRequestAmountTooLarge,
	errRequestIDsNotSorted.Selector():                   ErrRequestIDsNotSorted,
	errZeroRecipient.Selector():                         ErrZeroRecipient,
	errArraysLengthMismatch.Selector():                  ErrArraysLengthMismatch,
	errNotOwner.Selector():                              ErrNotOwner,
	errInvalidRequestID.Selector():                      ErrInvalidRequestID,
	errInvalidRequestIDRange.Selector():                 ErrInvalidRequestIDRange,
	errRequestNotFoundOrNotFinalized.Selector():         ErrRequestNotFoundOrNotFinalized,
	errRequestAlreadyClaimed.Selector():                 ErrRequestAlreadyClaimed,
	errInvalidHint.Selector():                           ErrInvalidHint,
	errNotEnoughEther.Selector():                        ErrNotEnoughEther,
	errCantSendValueRecipientMayHaveReverted.Selector(): ErrRecipientMayHaveReverted,
	errApprovalToOwner.Selector():                       erc721.ErrInvalidOperator,
	errApproveToCaller.Selector():                       erc721.ErrInvalidOperator,
	errNotOwnerOrApprovedForAll.Selector():              erc721.ErrInvalidApprover,
	errNotOwnerOrApproved.Selector():                    erc721.ErrInsufficientApproval,
	errTransferFromIncorrectOwner.Selector():            erc721.ErrIncorrectOwner,
	errTransferToZeroAddress.Selector():                 erc721.ErrInvalidReceiver,
	errTransferFromZeroAddress.Selector():               erc721.ErrInvalidSender,
	errTransferToThemselves.Selector():                  erc721.ErrInvalidReceiver,
	errTransferToNonIERC721Receiver.Selector():          erc721.ErrInvalidReceiver,
	errInvalidOwnerAddress.Selector():                   erc721.ErrInvalidOwner,
}

// EncodeRequestWithdrawals returns the calldata for requestWithdrawals(amounts, owner).
func EncodeRequestWithdrawals(amounts []*big.Int, owner *types.Address) ([]byte, error) {
	data, err := requestWithdrawalsFn.EncodeCall(amounts, owner)
	if err != nil {
		return nil, fmt.Errorf("lido: encodeRequestWithdrawals: %w", err)
	}
	return data, nil
}

// EncodeRequestWithdrawalsWstETH returns the calldata for requestWithdrawalsWstETH(amounts, owner).
func EncodeRequestWithdrawalsWstETH(amounts []*big.Int, owner *types.Address) ([]byte, error) {
	data, err := requestWithdrawalsWstETHFn.EncodeCall(amounts, owner)
	if err != nil {
		return nil, fmt.Errorf("lido: encodeRequestWithdrawalsWstETH: %w", err)
	}
	return data, nil
}

// EncodeRequestWithdrawalsWithPermit returns the calldata for requestWithdrawalsWithPermit(amounts, owner, permit).
func EncodeRequestWithdrawalsWithPermit(amounts []*big.Int, owner *types.Address, permit *PermitInput) ([]byte, error) {
	if permit == nil || permit.Signature == nil || permit.Signature.IsZero() {
		return nil, fmt.Errorf("lido: encodeRequestWithdrawalsWithPermit: permit signature is nil or empty")
	}
	r, s := permit.Signature.RBytes(), permit.Signature.SBytes()
	data, err := requestWithdrawalsWithPermitFn.EncodeCall(amounts, owner, []any{permit.Value, permit.Deadline, permit.Signature.LegacyVByte(), r[:], s[:]})
	if err != nil {
		return nil, fmt.Errorf("lido: encodeRequestWithdrawalsWithPermit: %w", err)
	}
	return data, nil
}

// EncodeRequestWithdrawalsWstETHWithPermit returns the calldata for requestWithdrawalsWstETHWithPermit(amounts, owner, permit).
func EncodeRequestWithdrawalsWstETHWithPermit(amounts []*big.Int, owner *types.Address, permit *PermitInput) ([]byte, error) {
	if permit == nil || permit.Signature == nil || permit.Signature.IsZero() {
		return nil, fmt.Errorf("lido: encodeRequestWithdrawalsWstETHWithPermit: permit signature is nil or empty")
	}
	r, s := permit.Signature.RBytes(), permit.Signature.SBytes()
	data, err := requestWithdrawalsWstETHWithPermitFn.EncodeCall(amounts, owner, []any{permit.Value, permit.Deadline, permit.Signature.LegacyVByte(), r[:], s[:]})
	if err != nil {
		return nil, fmt.Errorf("lido: encodeRequestWithdrawalsWstETHWithPermit: %w", err)
	}
	return data, nil
}

// DecodeRequestWithdrawals decodes the return data of every requestWithdrawals variant: the new request IDs in order.
func DecodeRequestWithdrawals(data []byte) ([]*big.Int, error) {
	elems, err := requestWithdrawalsFn.DecodeSingleReturn[[]any](data)
	if err != nil {
		return nil, fmt.Errorf("lido: decodeRequestWithdrawals: %w", err)
	}
	ids := make([]*big.Int, len(elems))
	for i, e := range elems {
		id, ok := e.(*big.Int)
		if !ok {
			return nil, fmt.Errorf("lido: decodeRequestWithdrawals: requestIds[%d]: unexpected decoded type: %T", i, e)
		}
		ids[i] = id
	}
	return ids, nil
}

// EncodeGetWithdrawalRequests returns the calldata for getWithdrawalRequests(owner).
func EncodeGetWithdrawalRequests(owner *types.Address) ([]byte, error) {
	data, err := getWithdrawalRequestsFn.EncodeCall(owner)
	if err != nil {
		return nil, fmt.Errorf("lido: encodeGetWithdrawalRequests: %w", err)
	}
	return data, nil
}

// DecodeGetWithdrawalRequests decodes the return data of getWithdrawalRequests: the owner's unclaimed request IDs in set order.
func DecodeGetWithdrawalRequests(data []byte) ([]*big.Int, error) {
	elems, err := getWithdrawalRequestsFn.DecodeSingleReturn[[]any](data)
	if err != nil {
		return nil, fmt.Errorf("lido: decodeGetWithdrawalRequests: %w", err)
	}
	ids := make([]*big.Int, len(elems))
	for i, e := range elems {
		id, ok := e.(*big.Int)
		if !ok {
			return nil, fmt.Errorf("lido: decodeGetWithdrawalRequests: requestsIds[%d]: unexpected decoded type: %T", i, e)
		}
		ids[i] = id
	}
	return ids, nil
}

// EncodeGetWithdrawalStatus returns the calldata for getWithdrawalStatus(requestIds).
func EncodeGetWithdrawalStatus(requestIDs []*big.Int) ([]byte, error) {
	data, err := getWithdrawalStatusFn.EncodeCall(requestIDs)
	if err != nil {
		return nil, fmt.Errorf("lido: encodeGetWithdrawalStatus: %w", err)
	}
	return data, nil
}

// DecodeGetWithdrawalStatus decodes the return data of getWithdrawalStatus, one status per requested ID.
func DecodeGetWithdrawalStatus(data []byte) ([]WithdrawalRequestStatus, error) {
	elems, err := getWithdrawalStatusFn.DecodeSingleReturn[[]any](data)
	if err != nil {
		return nil, fmt.Errorf("lido: decodeGetWithdrawalStatus: %w", err)
	}
	statuses := make([]WithdrawalRequestStatus, len(elems))
	for i, e := range elems {
		fields, ok := e.([]any)
		if !ok || len(fields) != 6 {
			return nil, fmt.Errorf("lido: decodeGetWithdrawalStatus: statuses[%d]: unexpected decoded type: %T", i, e)
		}
		amountOfStETH, ok := fields[0].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("lido: decodeGetWithdrawalStatus: statuses[%d]: unexpected decoded type for amountOfStETH: %T", i, fields[0])
		}
		amountOfShares, ok := fields[1].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("lido: decodeGetWithdrawalStatus: statuses[%d]: unexpected decoded type for amountOfShares: %T", i, fields[1])
		}
		owner, ok := fields[2].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("lido: decodeGetWithdrawalStatus: statuses[%d]: unexpected decoded type for owner: %T", i, fields[2])
		}
		timestamp, ok := fields[3].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("lido: decodeGetWithdrawalStatus: statuses[%d]: unexpected decoded type for timestamp: %T", i, fields[3])
		}
		isFinalized, ok := fields[4].(bool)
		if !ok {
			return nil, fmt.Errorf("lido: decodeGetWithdrawalStatus: statuses[%d]: unexpected decoded type for isFinalized: %T", i, fields[4])
		}
		isClaimed, ok := fields[5].(bool)
		if !ok {
			return nil, fmt.Errorf("lido: decodeGetWithdrawalStatus: statuses[%d]: unexpected decoded type for isClaimed: %T", i, fields[5])
		}
		statuses[i] = *NewWithdrawalRequestStatus(amountOfStETH, amountOfShares, owner, timestamp, isFinalized, isClaimed)
	}
	return statuses, nil
}

// EncodeGetClaimableEther returns the calldata for getClaimableEther(requestIds, hints).
func EncodeGetClaimableEther(requestIDs, hints []*big.Int) ([]byte, error) {
	data, err := getClaimableEtherFn.EncodeCall(requestIDs, hints)
	if err != nil {
		return nil, fmt.Errorf("lido: encodeGetClaimableEther: %w", err)
	}
	return data, nil
}

// DecodeGetClaimableEther decodes the return data of getClaimableEther: the ETH per ID, zero when unfinalized or claimed.
func DecodeGetClaimableEther(data []byte) ([]*big.Int, error) {
	elems, err := getClaimableEtherFn.DecodeSingleReturn[[]any](data)
	if err != nil {
		return nil, fmt.Errorf("lido: decodeGetClaimableEther: %w", err)
	}
	values := make([]*big.Int, len(elems))
	for i, e := range elems {
		v, ok := e.(*big.Int)
		if !ok {
			return nil, fmt.Errorf("lido: decodeGetClaimableEther: claimableEthValues[%d]: unexpected decoded type: %T", i, e)
		}
		values[i] = v
	}
	return values, nil
}

// EncodeFindCheckpointHints returns the calldata for findCheckpointHints(requestIds, firstIndex, lastIndex).
func EncodeFindCheckpointHints(requestIDs []*big.Int, firstIndex, lastIndex *big.Int) ([]byte, error) {
	data, err := findCheckpointHintsFn.EncodeCall(requestIDs, firstIndex, lastIndex)
	if err != nil {
		return nil, fmt.Errorf("lido: encodeFindCheckpointHints: %w", err)
	}
	return data, nil
}

// DecodeFindCheckpointHints decodes the return data of findCheckpointHints: one hint per ID, zero when not found.
func DecodeFindCheckpointHints(data []byte) ([]*big.Int, error) {
	elems, err := findCheckpointHintsFn.DecodeSingleReturn[[]any](data)
	if err != nil {
		return nil, fmt.Errorf("lido: decodeFindCheckpointHints: %w", err)
	}
	hints := make([]*big.Int, len(elems))
	for i, e := range elems {
		hint, ok := e.(*big.Int)
		if !ok {
			return nil, fmt.Errorf("lido: decodeFindCheckpointHints: hintIds[%d]: unexpected decoded type: %T", i, e)
		}
		hints[i] = hint
	}
	return hints, nil
}

// EncodeClaimWithdrawal returns the calldata for claimWithdrawal(requestId).
func EncodeClaimWithdrawal(requestID *big.Int) ([]byte, error) {
	data, err := claimWithdrawalFn.EncodeCall(requestID)
	if err != nil {
		return nil, fmt.Errorf("lido: encodeClaimWithdrawal: %w", err)
	}
	return data, nil
}

// EncodeClaimWithdrawals returns the calldata for claimWithdrawals(requestIds, hints).
func EncodeClaimWithdrawals(requestIDs, hints []*big.Int) ([]byte, error) {
	data, err := claimWithdrawalsFn.EncodeCall(requestIDs, hints)
	if err != nil {
		return nil, fmt.Errorf("lido: encodeClaimWithdrawals: %w", err)
	}
	return data, nil
}

// EncodeClaimWithdrawalsTo returns the calldata for claimWithdrawalsTo(requestIds, hints, recipient).
func EncodeClaimWithdrawalsTo(requestIDs, hints []*big.Int, recipient *types.Address) ([]byte, error) {
	data, err := claimWithdrawalsToFn.EncodeCall(requestIDs, hints, recipient)
	if err != nil {
		return nil, fmt.Errorf("lido: encodeClaimWithdrawalsTo: %w", err)
	}
	return data, nil
}

// EncodeGetLastRequestID returns the calldata for getLastRequestId().
func EncodeGetLastRequestID() []byte {
	return getLastRequestIDFn.SelectorBytes()
}

// DecodeGetLastRequestID decodes the return data of getLastRequestId.
func DecodeGetLastRequestID(data []byte) (*big.Int, error) {
	out, err := getLastRequestIDFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("lido: decodeGetLastRequestId: %w", err)
	}
	return out, nil
}

// EncodeGetLastFinalizedRequestID returns the calldata for getLastFinalizedRequestId().
func EncodeGetLastFinalizedRequestID() []byte {
	return getLastFinalizedRequestIDFn.SelectorBytes()
}

// DecodeGetLastFinalizedRequestID decodes the return data of getLastFinalizedRequestId.
func DecodeGetLastFinalizedRequestID(data []byte) (*big.Int, error) {
	out, err := getLastFinalizedRequestIDFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("lido: decodeGetLastFinalizedRequestId: %w", err)
	}
	return out, nil
}

// EncodeGetLastCheckpointIndex returns the calldata for getLastCheckpointIndex().
func EncodeGetLastCheckpointIndex() []byte {
	return getLastCheckpointIndexFn.SelectorBytes()
}

// DecodeGetLastCheckpointIndex decodes the return data of getLastCheckpointIndex.
func DecodeGetLastCheckpointIndex(data []byte) (*big.Int, error) {
	out, err := getLastCheckpointIndexFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("lido: decodeGetLastCheckpointIndex: %w", err)
	}
	return out, nil
}

// EncodeGetLockedEtherAmount returns the calldata for getLockedEtherAmount().
func EncodeGetLockedEtherAmount() []byte {
	return getLockedEtherAmountFn.SelectorBytes()
}

// DecodeGetLockedEtherAmount decodes the return data of getLockedEtherAmount.
func DecodeGetLockedEtherAmount(data []byte) (*big.Int, error) {
	out, err := getLockedEtherAmountFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("lido: decodeGetLockedEtherAmount: %w", err)
	}
	return out, nil
}

// EncodeUnfinalizedRequestNumber returns the calldata for unfinalizedRequestNumber().
func EncodeUnfinalizedRequestNumber() []byte {
	return unfinalizedRequestNumberFn.SelectorBytes()
}

// DecodeUnfinalizedRequestNumber decodes the return data of unfinalizedRequestNumber.
func DecodeUnfinalizedRequestNumber(data []byte) (*big.Int, error) {
	out, err := unfinalizedRequestNumberFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("lido: decodeUnfinalizedRequestNumber: %w", err)
	}
	return out, nil
}

// EncodeUnfinalizedStETH returns the calldata for unfinalizedStETH().
func EncodeUnfinalizedStETH() []byte {
	return unfinalizedStETHFn.SelectorBytes()
}

// DecodeUnfinalizedStETH decodes the return data of unfinalizedStETH.
func DecodeUnfinalizedStETH(data []byte) (*big.Int, error) {
	out, err := unfinalizedStETHFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("lido: decodeUnfinalizedStETH: %w", err)
	}
	return out, nil
}

// EncodeBunkerModeSinceTimestamp returns the calldata for bunkerModeSinceTimestamp().
func EncodeBunkerModeSinceTimestamp() []byte {
	return bunkerModeSinceTimestampFn.SelectorBytes()
}

// DecodeBunkerModeSinceTimestamp decodes the return data of bunkerModeSinceTimestamp: 2^256 - 1 while bunker mode is off.
func DecodeBunkerModeSinceTimestamp(data []byte) (*big.Int, error) {
	out, err := bunkerModeSinceTimestampFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("lido: decodeBunkerModeSinceTimestamp: %w", err)
	}
	return out, nil
}

// EncodeIsBunkerModeActive returns the calldata for isBunkerModeActive().
func EncodeIsBunkerModeActive() []byte {
	return isBunkerModeActiveFn.SelectorBytes()
}

// DecodeIsBunkerModeActive decodes the return data of isBunkerModeActive.
func DecodeIsBunkerModeActive(data []byte) (bool, error) {
	out, err := isBunkerModeActiveFn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("lido: decodeIsBunkerModeActive: %w", err)
	}
	return out, nil
}

// EncodeIsPaused returns the calldata for isPaused().
func EncodeIsPaused() []byte {
	return isPausedFn.SelectorBytes()
}

// DecodeIsPaused decodes the return data of isPaused.
func DecodeIsPaused(data []byte) (bool, error) {
	out, err := isPausedFn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("lido: decodeIsPaused: %w", err)
	}
	return out, nil
}

// EncodeMinStETHWithdrawalAmount returns the calldata for MIN_STETH_WITHDRAWAL_AMOUNT().
func EncodeMinStETHWithdrawalAmount() []byte {
	return minStETHWithdrawalAmountFn.SelectorBytes()
}

// DecodeMinStETHWithdrawalAmount decodes the return data of MIN_STETH_WITHDRAWAL_AMOUNT.
func DecodeMinStETHWithdrawalAmount(data []byte) (*big.Int, error) {
	out, err := minStETHWithdrawalAmountFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("lido: decodeMinStETHWithdrawalAmount: %w", err)
	}
	return out, nil
}

// EncodeMaxStETHWithdrawalAmount returns the calldata for MAX_STETH_WITHDRAWAL_AMOUNT().
func EncodeMaxStETHWithdrawalAmount() []byte {
	return maxStETHWithdrawalAmountFn.SelectorBytes()
}

// DecodeMaxStETHWithdrawalAmount decodes the return data of MAX_STETH_WITHDRAWAL_AMOUNT.
func DecodeMaxStETHWithdrawalAmount(data []byte) (*big.Int, error) {
	out, err := maxStETHWithdrawalAmountFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("lido: decodeMaxStETHWithdrawalAmount: %w", err)
	}
	return out, nil
}

// EncodeSTETH returns the calldata for STETH().
func EncodeSTETH() []byte {
	return stETHConstantFn.SelectorBytes()
}

// DecodeSTETH decodes the return data of STETH: the stETH token the queue pulls.
func DecodeSTETH(data []byte) (*types.Address, error) {
	out, err := stETHConstantFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("lido: decodeSTETH: %w", err)
	}
	return out, nil
}

// EncodeWSTETH returns the calldata for WSTETH().
func EncodeWSTETH() []byte {
	return wstETHConstantFn.SelectorBytes()
}

// DecodeWSTETH decodes the return data of WSTETH: the wstETH token the queue unwraps.
func DecodeWSTETH(data []byte) (*types.Address, error) {
	out, err := wstETHConstantFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("lido: decodeWSTETH: %w", err)
	}
	return out, nil
}
