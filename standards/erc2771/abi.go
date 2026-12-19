package erc2771

import (
	"encoding/json/v2"
	"errors"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

// forwardRequestData is ERC2771Forwarder.ForwardRequestData: (from, to, value, gas, deadline, data, signature).
var forwardRequestData = abi.Tuple(abi.Address, abi.Address, abi.Uint256, abi.Uint256, abi.Uint48, abi.Bytes, abi.Bytes)

// Function signatures from the ERC-2771 recipient interface, OpenZeppelin's ERC2771Context and ERC2771Forwarder.
var (
	isTrustedForwarderFn = abi.NewFunction("isTrustedForwarder", abi.NewTypes(abi.Address), abi.NewTypes(abi.Bool))
	trustedForwarderFn   = abi.NewFunction("trustedForwarder", nil, abi.NewTypes(abi.Address))
	noncesFn             = abi.NewFunction("nonces", abi.NewTypes(abi.Address), abi.NewTypes(abi.Uint256))
	verifyFn             = abi.NewFunction("verify", abi.NewTypes(forwardRequestData), abi.NewTypes(abi.Bool))
	executeFn            = abi.NewFunction("execute", abi.NewTypes(forwardRequestData), nil)
	executeBatchFn       = abi.NewFunction("executeBatch", abi.NewTypes(abi.Slice(forwardRequestData), abi.Address), nil)
)

// executedForwardRequestEvent is ERC2771Forwarder's ExecutedForwardRequest(address indexed signer, uint256 nonce, bool success).
var executedForwardRequestEvent = abi.NewEvent("ExecutedForwardRequest", []abi.EventParam{
	{Type: abi.Address, Indexed: true},
	{Type: abi.Uint256},
	{Type: abi.Bool},
}, false)

// Custom errors from ERC2771Forwarder, Errors and Address.
var (
	errNoRefundReceiver    = abi.NewError("ERC2771ForwarderNoRefundReceiver", nil)
	errInvalidSigner       = abi.NewError("ERC2771ForwarderInvalidSigner", abi.NewTypes(abi.Address, abi.Address))
	errMismatchedValue     = abi.NewError("ERC2771ForwarderMismatchedValue", abi.NewTypes(abi.Uint256, abi.Uint256))
	errExpiredRequest      = abi.NewError("ERC2771ForwarderExpiredRequest", abi.NewTypes(abi.Uint48))
	errUntrustfulTarget    = abi.NewError("ERC2771UntrustfulTarget", abi.NewTypes(abi.Address, abi.Address))
	errFailedCall          = abi.NewError("FailedCall", nil)
	errInsufficientBalance = abi.NewError("InsufficientBalance", abi.NewTypes(abi.Uint256, abi.Uint256))
)

// ForwardRequestTypehash is keccak256 of the ForwardRequest EIP-712 type string.
var ForwardRequestTypehash = types.MustNewHashFromHex("0x7f96328b83274ebc7c1cf4f7a3abda602b51a78b7fa1d86a2ce353d75e587cac")

// AppendSender returns data with sender's 20 bytes appended, as a trusted forwarder calls the recipient.
func AppendSender(data []byte, sender *types.Address) ([]byte, error) {
	if sender == nil {
		return nil, fmt.Errorf("erc2771: appendSender: sender is nil")
	}
	return append(append(make([]byte, 0, len(data)+types.AddressLength), data...), sender.Bytes()...), nil
}

// SplitSender splits forwarded calldata into the original data and the appended sender, which is only meaningful when the caller is a trusted forwarder.
func SplitSender(data []byte) ([]byte, *types.Address, error) {
	if len(data) < types.AddressLength {
		return nil, nil, fmt.Errorf("erc2771: splitSender: calldata is %d bytes, shorter than an address", len(data))
	}
	cut := len(data) - types.AddressLength
	return append([]byte{}, data[:cut]...), types.NewAddressFromBytes(data[cut:]), nil
}

// EncodeIsTrustedForwarder returns the calldata for isTrustedForwarder(forwarder).
func EncodeIsTrustedForwarder(forwarder *types.Address) ([]byte, error) {
	data, err := isTrustedForwarderFn.EncodeCall(forwarder)
	if err != nil {
		return nil, fmt.Errorf("erc2771: encodeIsTrustedForwarder: %w", err)
	}
	return data, nil
}

// EncodeTrustedForwarder returns the calldata for trustedForwarder().
func EncodeTrustedForwarder() []byte {
	data, err := trustedForwarderFn.EncodeCall()
	if err != nil {
		panic("erc2771: encodeTrustedForwarder: " + err.Error())
	}
	return data
}

// EncodeNonces returns the calldata for nonces(owner).
func EncodeNonces(owner *types.Address) ([]byte, error) {
	data, err := noncesFn.EncodeCall(owner)
	if err != nil {
		return nil, fmt.Errorf("erc2771: encodeNonces: %w", err)
	}
	return data, nil
}

// EncodeVerify returns the calldata for verify(request).
func EncodeVerify(request *ForwardRequestData) ([]byte, error) {
	if err := request.Validate(); err != nil {
		return nil, fmt.Errorf("erc2771: encodeVerify: %w", err)
	}

	data, err := verifyFn.EncodeCall(forwardRequestTuple(request))
	if err != nil {
		return nil, fmt.Errorf("erc2771: encodeVerify: %w", err)
	}
	return data, nil
}

// EncodeExecute returns the calldata for execute(request), to be sent with msg.value equal to the request's value.
func EncodeExecute(request *ForwardRequestData) ([]byte, error) {
	if err := request.Validate(); err != nil {
		return nil, fmt.Errorf("erc2771: encodeExecute: %w", err)
	}

	data, err := executeFn.EncodeCall(forwardRequestTuple(request))
	if err != nil {
		return nil, fmt.Errorf("erc2771: encodeExecute: %w", err)
	}
	return data, nil
}

// EncodeExecuteBatch returns the calldata for executeBatch(requests, refundReceiver), where a nil refundReceiver encodes the zero address (atomic batch).
func EncodeExecuteBatch(requests []ForwardRequestData, refundReceiver *types.Address) ([]byte, error) {
	tuples := make([]any, len(requests))
	for i, request := range requests {
		if err := request.Validate(); err != nil {
			return nil, fmt.Errorf("erc2771: encodeExecuteBatch: requests[%d]: %w", i, err)
		}
		tuples[i] = forwardRequestTuple(&request)
	}
	if refundReceiver == nil {
		refundReceiver = types.ZeroAddress()
	}

	data, err := executeBatchFn.EncodeCall(tuples, refundReceiver)
	if err != nil {
		return nil, fmt.Errorf("erc2771: encodeExecuteBatch: %w", err)
	}
	return data, nil
}

// forwardRequestTuple lays out a validated request as the ForwardRequestData tuple.
func forwardRequestTuple(d *ForwardRequestData) []any {
	data := d.Request.Data
	if data == nil {
		data = []byte{}
	}
	return []any{d.Request.From, d.Request.To, d.Request.Value, d.Request.Gas, new(big.Int).SetUint64(d.Request.Deadline), data, d.Signature.LegacyBytes()}
}

// DecodeBool decodes the return data of isTrustedForwarder or verify.
func DecodeBool(data []byte) (bool, error) {
	ok, err := verifyFn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("erc2771: decodeBool: %w", err)
	}
	return ok, nil
}

// DecodeAddress decodes the return data of trustedForwarder.
func DecodeAddress(data []byte) (*types.Address, error) {
	addr, err := trustedForwarderFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("erc2771: decodeAddress: %w", err)
	}
	return addr, nil
}

// DecodeNonces decodes the return data of nonces.
func DecodeNonces(data []byte) (*big.Int, error) {
	nonce, err := noncesFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("erc2771: decodeNonces: %w", err)
	}
	return nonce, nil
}

// ExtractExecutedForwardRequests pulls every ExecutedForwardRequest log out of logs. Filter by Contract afterward.
func ExtractExecutedForwardRequests(logs []core.Log) ([]ExecutedForwardRequestEvent, error) {
	var events []ExecutedForwardRequestEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !executedForwardRequestEvent.Matches(topic0) || len(log.Topics) != executedForwardRequestEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("erc2771: extractExecutedForwardRequests: logs[%d]: %w", i, err)
		}
		vals, err := executedForwardRequestEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("erc2771: extractExecutedForwardRequests: logs[%d]: %w", i, err)
		}
		signer, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("erc2771: extractExecutedForwardRequests: logs[%d]: unexpected decoded type for signer: %T", i, vals[0])
		}
		nonce, ok := vals[1].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("erc2771: extractExecutedForwardRequests: logs[%d]: unexpected decoded type for nonce: %T", i, vals[1])
		}
		success, ok := vals[2].(bool)
		if !ok {
			return nil, fmt.Errorf("erc2771: extractExecutedForwardRequests: logs[%d]: unexpected decoded type for success: %T", i, vals[2])
		}
		events = append(events, *NewExecutedForwardRequestEvent(log.Address, signer, nonce, success))
	}
	return events, nil
}

// DecodeError maps revert data from ERC2771Forwarder to a typed error or sentinel, and anything else to ErrUnknown.
func DecodeError(data []byte) error {
	if len(data) < 4 {
		return fmt.Errorf("%w: %s", ErrUnknown, encoding.Hex.EncodePrefixed(data))
	}

	var sel abi.Selector
	copy(sel[:], data[:4])

	switch sel {
	case errNoRefundReceiver.Selector():
		return ErrNoRefundReceiver
	case errFailedCall.Selector():
		return ErrFailedCall
	case errInvalidSigner.Selector():
		vals, err := errInvalidSigner.Decode(data)
		if err != nil {
			return ErrInvalidSigner
		}
		signer, ok1 := vals[0].(*types.Address)
		from, ok2 := vals[1].(*types.Address)
		if !ok1 || !ok2 {
			return ErrInvalidSigner
		}
		return NewInvalidSignerError(signer, from)
	case errMismatchedValue.Selector():
		vals, err := errMismatchedValue.Decode(data)
		if err != nil {
			return ErrMismatchedValue
		}
		requested, ok1 := vals[0].(*big.Int)
		sent, ok2 := vals[1].(*big.Int)
		if !ok1 || !ok2 {
			return ErrMismatchedValue
		}
		return NewMismatchedValueError(requested, sent)
	case errExpiredRequest.Selector():
		vals, err := errExpiredRequest.Decode(data)
		if err != nil {
			return ErrExpiredRequest
		}
		deadline, ok := vals[0].(*big.Int)
		if !ok {
			return ErrExpiredRequest
		}
		return NewExpiredRequestError(deadline.Uint64())
	case errUntrustfulTarget.Selector():
		vals, err := errUntrustfulTarget.Decode(data)
		if err != nil {
			return ErrUntrustfulTarget
		}
		target, ok1 := vals[0].(*types.Address)
		forwarder, ok2 := vals[1].(*types.Address)
		if !ok1 || !ok2 {
			return ErrUntrustfulTarget
		}
		return NewUntrustfulTargetError(target, forwarder)
	case errInsufficientBalance.Selector():
		return ErrInsufficientBalance
	}

	return fmt.Errorf("%w: %s", ErrUnknown, encoding.Hex.EncodePrefixed(data))
}

// MapRevertError decodes a revert in err with DecodeError, keeping err in the chain, and returns a transport failure or undecodable data unchanged.
func MapRevertError(err error) error {
	rpcErr, ok := errors.AsType[*rpc.ResponseError](err)
	if ok && rpcErr == nil {
		return nil
	}
	if !ok || len(rpcErr.Data) == 0 {
		return err
	}

	var hexData string
	if jsonErr := json.Unmarshal(rpcErr.Data, &hexData); jsonErr != nil {
		return err
	}

	data, decErr := encoding.Hex.Decode(hexData)
	if decErr != nil || len(data) < 4 {
		return err
	}

	return fmt.Errorf("%w: %w", DecodeError(data), err)
}
