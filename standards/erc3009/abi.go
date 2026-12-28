package erc3009

import (
	"errors"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
)

// Function signatures from IERC3009 and IERC3009Cancel.
var (
	authorizationStateFn        = abi.NewFunction("authorizationState", abi.NewTypes(abi.Address, abi.Bytes32), abi.NewTypes(abi.Bool))
	transferWithAuthorizationFn = abi.NewFunction("transferWithAuthorization", abi.NewTypes(abi.Address, abi.Address, abi.Uint256, abi.Uint256, abi.Uint256, abi.Bytes32, abi.Uint8, abi.Bytes32, abi.Bytes32), nil)
	receiveWithAuthorizationFn  = abi.NewFunction("receiveWithAuthorization", abi.NewTypes(abi.Address, abi.Address, abi.Uint256, abi.Uint256, abi.Uint256, abi.Bytes32, abi.Uint8, abi.Bytes32, abi.Bytes32), nil)
	cancelAuthorizationFn       = abi.NewFunction("cancelAuthorization", abi.NewTypes(abi.Address, abi.Bytes32, abi.Uint8, abi.Bytes32, abi.Bytes32), nil)
)

// Events from IERC3009 and IERC3009Cancel.
var (
	authorizationUsedEvent = abi.NewEvent("AuthorizationUsed", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
		{Type: abi.Bytes32, Indexed: true},
	}, false)
	authorizationCanceledEvent = abi.NewEvent("AuthorizationCanceled", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
		{Type: abi.Bytes32, Indexed: true},
	}, false)
)

// Custom errors from OpenZeppelin's ERC3009 and the ECDSA recovery it calls.
var (
	errInvalidSignature         = abi.NewError("ERC3009InvalidSignature", nil)
	errInvalidAuthorizationTime = abi.NewError("ERC3009InvalidAuthorizationTime", abi.NewTypes(abi.Uint256, abi.Uint256))
	errUsedAuthorization        = abi.NewError("ERC3009UsedAuthorization", abi.NewTypes(abi.Address, abi.Bytes32))
	errECDSAInvalidSignature    = abi.NewError("ECDSAInvalidSignature", nil)
	errECDSAInvalidSignatureLen = abi.NewError("ECDSAInvalidSignatureLength", abi.NewTypes(abi.Uint256))
	errECDSAInvalidSignatureS   = abi.NewError("ECDSAInvalidSignatureS", abi.NewTypes(abi.Bytes32))
)

// ErrInvalidSignature, etc. mirror ERC3009's custom errors (ECDSA failures map to ErrInvalidSignature), for errors.Is.
var (
	ErrInvalidSignature         = errors.New("invalid signature")
	ErrInvalidAuthorizationTime = errors.New("invalid authorization time")
	ErrUsedAuthorization        = errors.New("used authorization")
	ErrUnknown                  = errors.New("unknown revert")
)

// Spec typehashes, which tokens keep internal, so they are not read from chain.
var (
	transferWithAuthorizationTypehash = types.MustNewHashFromHex("0x7c7c6cdb67a18743f49ec6fa9b35f50d52ed05cbed4cc592e13b44501c1a2267")
	receiveWithAuthorizationTypehash  = types.MustNewHashFromHex("0xd099cc98ef71107a616c4f0f941f04c322d8e254fe26b3c6668db87aae413de8")
	cancelAuthorizationTypehash       = types.MustNewHashFromHex("0x158b0a9edf7a828aad02f63cd515c68ef2f50ba807396f6d12842833a1597429")
)

// TransferWithAuthorizationTypehash returns the spec TransferWithAuthorization typehash, which tokens keep internal.
func TransferWithAuthorizationTypehash() *types.Hash {
	return transferWithAuthorizationTypehash.Copy()
}

// ReceiveWithAuthorizationTypehash returns the spec ReceiveWithAuthorization typehash, which tokens keep internal.
func ReceiveWithAuthorizationTypehash() *types.Hash {
	return receiveWithAuthorizationTypehash.Copy()
}

// CancelAuthorizationTypehash returns the spec CancelAuthorization typehash, which tokens keep internal.
func CancelAuthorizationTypehash() *types.Hash {
	return cancelAuthorizationTypehash.Copy()
}

// EncodeAuthorizationState returns the calldata for authorizationState(authorizer, nonce).
func EncodeAuthorizationState(authorizer *types.Address, nonce *types.Hash) ([]byte, error) {
	if nonce == nil {
		return nil, fmt.Errorf("erc3009: encodeAuthorizationState: nonce is nil")
	}

	data, err := authorizationStateFn.EncodeCall(authorizer, nonce.Bytes())
	if err != nil {
		return nil, fmt.Errorf("erc3009: encodeAuthorizationState: %w", err)
	}
	return data, nil
}

// DecodeAuthorizationState decodes the return data of authorizationState.
func DecodeAuthorizationState(data []byte) (bool, error) {
	used, err := authorizationStateFn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("erc3009: decodeAuthorizationState: %w", err)
	}
	return used, nil
}

// EncodeTransferWithAuthorization returns the calldata for transferWithAuthorization with sig split into legacy v (27/28), r, s.
func EncodeTransferWithAuthorization(auth *TransferWithAuthorization, sig *types.Signature) ([]byte, error) {
	if err := auth.Validate(); err != nil {
		return nil, fmt.Errorf("erc3009: encodeTransferWithAuthorization: %w", err)
	}
	if sig == nil || sig.IsZero() {
		return nil, fmt.Errorf("erc3009: encodeTransferWithAuthorization: signature is nil or empty")
	}

	r, s := sig.RBytes(), sig.SBytes()
	data, err := transferWithAuthorizationFn.EncodeCall(auth.From, auth.To, auth.Value, auth.ValidAfter, auth.ValidBefore, auth.Nonce.Bytes(), sig.LegacyVByte(), r[:], s[:])
	if err != nil {
		return nil, fmt.Errorf("erc3009: encodeTransferWithAuthorization: %w", err)
	}
	return data, nil
}

// EncodeReceiveWithAuthorization returns the calldata for receiveWithAuthorization, like EncodeTransferWithAuthorization.
func EncodeReceiveWithAuthorization(auth *ReceiveWithAuthorization, sig *types.Signature) ([]byte, error) {
	if err := auth.Validate(); err != nil {
		return nil, fmt.Errorf("erc3009: encodeReceiveWithAuthorization: %w", err)
	}
	if sig == nil || sig.IsZero() {
		return nil, fmt.Errorf("erc3009: encodeReceiveWithAuthorization: signature is nil or empty")
	}

	r, s := sig.RBytes(), sig.SBytes()
	data, err := receiveWithAuthorizationFn.EncodeCall(auth.From, auth.To, auth.Value, auth.ValidAfter, auth.ValidBefore, auth.Nonce.Bytes(), sig.LegacyVByte(), r[:], s[:])
	if err != nil {
		return nil, fmt.Errorf("erc3009: encodeReceiveWithAuthorization: %w", err)
	}
	return data, nil
}

// EncodeCancelAuthorization returns the calldata for cancelAuthorization, like EncodeTransferWithAuthorization.
func EncodeCancelAuthorization(auth *CancelAuthorization, sig *types.Signature) ([]byte, error) {
	if err := auth.Validate(); err != nil {
		return nil, fmt.Errorf("erc3009: encodeCancelAuthorization: %w", err)
	}
	if sig == nil || sig.IsZero() {
		return nil, fmt.Errorf("erc3009: encodeCancelAuthorization: signature is nil or empty")
	}

	r, s := sig.RBytes(), sig.SBytes()
	data, err := cancelAuthorizationFn.EncodeCall(auth.Authorizer, auth.Nonce.Bytes(), sig.LegacyVByte(), r[:], s[:])
	if err != nil {
		return nil, fmt.Errorf("erc3009: encodeCancelAuthorization: %w", err)
	}
	return data, nil
}

// MapRevertError maps a known ERC3009 or ECDSA custom error in err to its sentinel, then defers to erc20.MapRevertError for transfer errors.
func MapRevertError(err error) error {
	rpcErr, ok := errors.AsType[*rpc.ResponseError](err)
	if ok && rpcErr == nil {
		return nil
	}

	data, ok := rpcErr.RevertData()
	if !ok {
		return err
	}

	switch abi.Selector(data[:4]) {
	case errInvalidSignature.Selector(), errECDSAInvalidSignature.Selector(), errECDSAInvalidSignatureLen.Selector(), errECDSAInvalidSignatureS.Selector():
		return fmt.Errorf("%w: %w", ErrInvalidSignature, err)
	case errInvalidAuthorizationTime.Selector():
		return fmt.Errorf("%w: %w", ErrInvalidAuthorizationTime, err)
	case errUsedAuthorization.Selector():
		return fmt.Errorf("%w: %w", ErrUsedAuthorization, err)
	}

	mapped := erc20.MapRevertError(err)
	if errors.Is(mapped, erc20.ErrUnknown) {
		return fmt.Errorf("%w: %w", ErrUnknown, err)
	}
	return mapped
}
