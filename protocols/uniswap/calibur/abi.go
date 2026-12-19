package calibur

import (
	"encoding/json/v2"
	"errors"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

var (
	callT              = abi.Tuple(abi.Address, abi.Uint256, abi.Bytes)
	batchedCallT       = abi.Tuple(abi.Slice(callT), abi.Bool)
	signedBatchedCallT = abi.Tuple(batchedCallT, abi.Uint256, abi.Bytes32, abi.Address, abi.Uint256)

	executeSignedFn   = abi.NewFunction("execute", abi.NewTypes(signedBatchedCallT, abi.Bytes), nil)
	executeUserOpFn   = abi.NewFunction("executeUserOp", abi.NewTypes(abi.Tuple(abi.Address, abi.Uint256, abi.Bytes, abi.Bytes, abi.Bytes32, abi.Uint256, abi.Bytes32, abi.Bytes, abi.Bytes), abi.Bytes32), nil)
	getSeqFn          = abi.NewFunction("getSeq", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Uint256))
	domainSeparatorFn = abi.NewFunction("domainSeparator", nil, abi.NewTypes(abi.Bytes32))

	wrappedSignatureTypes = abi.NewTypes(abi.Bytes, abi.Bytes)

	errUnauthorized             = abi.NewError("Unauthorized", nil)
	errInvalidSignature         = abi.NewError("InvalidSignature", nil)
	errSignatureExpired         = abi.NewError("SignatureExpired", nil)
	errInvalidNonce             = abi.NewError("InvalidNonce", nil)
	errCallFailed               = abi.NewError("CallFailed", abi.NewTypes(abi.Bytes))
	errUnsupportedExecutionMode = abi.NewError("UnsupportedExecutionMode", nil)
	errOnlyAdminCanSelfCall     = abi.NewError("OnlyAdminCanSelfCall", nil)
	errKeyExpired               = abi.NewError("KeyExpired", abi.NewTypes(abi.Uint40))
	errKeyDoesNotExist          = abi.NewError("KeyDoesNotExist", nil)
	errInvalidSignatureLength   = abi.NewError("InvalidSignatureLength", nil)
)

// Sentinels for Calibur's custom errors, where ErrCallFailed wraps an inner call's revert decoded by CallFailedReason.
var (
	ErrUnknown                  = errors.New("unknown revert")
	ErrUnauthorized             = errors.New("unauthorized")
	ErrInvalidSignature         = errors.New("invalid signature")
	ErrSignatureExpired         = errors.New("signature expired")
	ErrInvalidNonce             = errors.New("invalid nonce")
	ErrCallFailed               = errors.New("call failed")
	ErrUnsupportedExecutionMode = errors.New("unsupported execution mode")
	ErrOnlyAdminCanSelfCall     = errors.New("only admin can self call")
	ErrKeyExpired               = errors.New("key expired")
	ErrKeyDoesNotExist          = errors.New("key does not exist")
	ErrInvalidSignatureLength   = errors.New("invalid signature length")
)

// WrapSignature returns abi.encode(signature, hookData), the wrappedSignature execute expects.
func WrapSignature(signature, hookData []byte) ([]byte, error) {
	if len(signature) < 64 {
		return nil, fmt.Errorf("calibur: wrapSignature: signature must be at least 64 bytes, got %d", len(signature))
	}
	if hookData == nil {
		hookData = []byte{}
	}

	data, err := abi.Pack(wrappedSignatureTypes, signature, hookData)
	if err != nil {
		return nil, fmt.Errorf("calibur: wrapSignature: %w", err)
	}
	return data, nil
}

// EncodeExecuteSigned returns the calldata for execute(signedBatchedCall, wrappedSignature).
func EncodeExecuteSigned(c *SignedBatchedCall, wrappedSignature []byte) ([]byte, error) {
	if err := c.Validate(); err != nil {
		return nil, fmt.Errorf("calibur: encodeExecuteSigned: %w", err)
	}

	calls := make([][]any, len(c.BatchedCall.Calls))
	for i, call := range c.BatchedCall.Calls {
		to := call.To
		if to == nil {
			to = types.ZeroAddress()
		}
		value := call.Value
		if value == nil {
			value = new(big.Int)
		}
		data := call.Data
		if data == nil {
			data = []byte{}
		}
		calls[i] = []any{to, value, data}
	}
	executor := c.Executor
	if executor == nil {
		executor = types.ZeroAddress()
	}
	deadline := c.Deadline
	if deadline == nil {
		deadline = new(big.Int)
	}

	signed := []any{[]any{calls, c.BatchedCall.RevertOnFailure}, c.Nonce, c.KeyHash[:], executor, deadline}
	data, err := executeSignedFn.EncodeCall(signed, wrappedSignature)
	if err != nil {
		return nil, fmt.Errorf("calibur: encodeExecuteSigned: %w", err)
	}
	return data, nil
}

// EncodeExecuteUserOp returns the UserOperation callData Calibur's executeUserOp decodes: the executeUserOp selector followed by abi.encode(batchedCall).
func EncodeExecuteUserOp(batchedCall *BatchedCall) ([]byte, error) {
	if batchedCall == nil {
		return nil, fmt.Errorf("calibur: encodeExecuteUserOp: %w: batched call is nil", bind.ErrInvalidRequest)
	}

	calls := make([][]any, len(batchedCall.Calls))
	for i := range batchedCall.Calls {
		to, value, data := (&batchedCall.Calls[i]).To, (&batchedCall.Calls[i]).Value, (&batchedCall.Calls[i]).Data
		if to == nil {
			to = types.ZeroAddress()
		}
		if value == nil {
			value = new(big.Int)
		}
		if data == nil {
			data = []byte{}
		}
		calls[i] = []any{to, value, data}
	}
	packed, err := abi.Pack(abi.NewTypes(batchedCallT), []any{calls, batchedCall.RevertOnFailure})
	if err != nil {
		return nil, fmt.Errorf("calibur: encodeExecuteUserOp: %w", err)
	}
	sel := executeUserOpFn.Selector()
	return append(sel[:], packed...), nil
}

// EncodeGetSeq returns the calldata for getSeq(key).
func EncodeGetSeq(key *big.Int) ([]byte, error) {
	data, err := getSeqFn.EncodeCall(key)
	if err != nil {
		return nil, fmt.Errorf("calibur: encodeGetSeq: %w", err)
	}
	return data, nil
}

// DecodeGetSeq decodes the return data of getSeq.
func DecodeGetSeq(data []byte) (*big.Int, error) {
	out, err := getSeqFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("calibur: decodeGetSeq: %w", err)
	}
	return out, nil
}

// EncodeDomainSeparator returns the calldata for domainSeparator().
func EncodeDomainSeparator() ([]byte, error) {
	data, err := domainSeparatorFn.EncodeCall()
	if err != nil {
		return nil, fmt.Errorf("calibur: encodeDomainSeparator: %w", err)
	}
	return data, nil
}

// DecodeDomainSeparator decodes the return data of domainSeparator().
func DecodeDomainSeparator(data []byte) (*types.Hash, error) {
	out, err := domainSeparatorFn.DecodeSingleReturn[[]byte](data)
	if err != nil {
		return nil, fmt.Errorf("calibur: decodeDomainSeparator: %w", err)
	}
	return types.NewHashFromBytes(out), nil
}

// CallFailedReason returns the inner revert data carried by a CallFailed(bytes) error, for that contract's MapRevertError.
func CallFailedReason(err error) ([]byte, bool) {
	rpcErr, ok := errors.AsType[*rpc.ResponseError](err)
	if !ok || rpcErr == nil || len(rpcErr.Data) == 0 {
		return nil, false
	}

	var hexData string
	if json.Unmarshal(rpcErr.Data, &hexData) != nil {
		return nil, false
	}
	data, decErr := encoding.Hex.Decode(hexData)
	if decErr != nil || len(data) < 4 {
		return nil, false
	}

	var sel abi.Selector
	copy(sel[:], data[:4])
	if sel != errCallFailed.Selector() {
		return nil, false
	}

	out, unpackErr := abi.Unpack(errCallFailed.Inputs, data[4:])
	if unpackErr != nil {
		return nil, false
	}
	reason, ok := out[0].([]byte)
	return reason, ok
}

// MapRevertError maps a Calibur custom error in err to its sentinel and other reverts to ErrUnknown.
func MapRevertError(err error) error {
	if rpcErr, ok := errors.AsType[*rpc.ResponseError](err); ok && rpcErr == nil {
		return nil
	}

	rpcErr, ok := errors.AsType[*rpc.ResponseError](err)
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

	var sel abi.Selector
	copy(sel[:], data[:4])

	switch sel {
	case errUnauthorized.Selector():
		return fmt.Errorf("%w: %w", ErrUnauthorized, err)
	case errInvalidSignature.Selector():
		return fmt.Errorf("%w: %w", ErrInvalidSignature, err)
	case errSignatureExpired.Selector():
		return fmt.Errorf("%w: %w", ErrSignatureExpired, err)
	case errInvalidNonce.Selector():
		return fmt.Errorf("%w: %w", ErrInvalidNonce, err)
	case errCallFailed.Selector():
		return fmt.Errorf("%w: %w", ErrCallFailed, err)
	case errUnsupportedExecutionMode.Selector():
		return fmt.Errorf("%w: %w", ErrUnsupportedExecutionMode, err)
	case errOnlyAdminCanSelfCall.Selector():
		return fmt.Errorf("%w: %w", ErrOnlyAdminCanSelfCall, err)
	case errKeyExpired.Selector():
		return fmt.Errorf("%w: %w", ErrKeyExpired, err)
	case errKeyDoesNotExist.Selector():
		return fmt.Errorf("%w: %w", ErrKeyDoesNotExist, err)
	case errInvalidSignatureLength.Selector():
		return fmt.Errorf("%w: %w", ErrInvalidSignatureLength, err)
	default:
		return fmt.Errorf("%w: %w", ErrUnknown, err)
	}
}
