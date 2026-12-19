package erc7598

import (
	"encoding/json/v2"
	"errors"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc3009"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

// Function signatures from ERC-7598 and the typehash getters it requires.
var (
	transferWithAuthorizationTypehashFn = abi.NewFunction("TRANSFER_WITH_AUTHORIZATION_TYPEHASH", nil, abi.NewTypes(abi.Bytes32))
	receiveWithAuthorizationTypehashFn  = abi.NewFunction("RECEIVE_WITH_AUTHORIZATION_TYPEHASH", nil, abi.NewTypes(abi.Bytes32))
	cancelAuthorizationTypehashFn       = abi.NewFunction("CANCEL_AUTHORIZATION_TYPEHASH", nil, abi.NewTypes(abi.Bytes32))
	transferWithSignatureFn             = abi.NewFunction("transferWithAuthorization", abi.NewTypes(abi.Address, abi.Address, abi.Uint256, abi.Uint256, abi.Uint256, abi.Bytes32, abi.Bytes), nil)
	receiveWithSignatureFn              = abi.NewFunction("receiveWithAuthorization", abi.NewTypes(abi.Address, abi.Address, abi.Uint256, abi.Uint256, abi.Uint256, abi.Bytes32, abi.Bytes), nil)
	cancelWithSignatureFn               = abi.NewFunction("cancelAuthorization", abi.NewTypes(abi.Address, abi.Bytes32, abi.Bytes), nil)
)

// Revert reasons from Circle's FiatTokenV2_2 and the libraries it calls.
const (
	reasonInvalidSignature          = "FiatTokenV2: invalid signature"
	reasonECRecoverInvalidLength    = "ECRecover: invalid signature length"
	reasonECRecoverInvalidS         = "ECRecover: invalid signature 's' value"
	reasonECRecoverInvalidV         = "ECRecover: invalid signature 'v' value"
	reasonECRecoverInvalid          = "ECRecover: invalid signature"
	reasonNotYetValid               = "FiatTokenV2: authorization is not yet valid"
	reasonExpired                   = "FiatTokenV2: authorization is expired"
	reasonUsedAuthorization         = "FiatTokenV2: authorization is used or canceled"
	reasonCallerMustBePayee         = "FiatTokenV2: caller must be the payee"
	reasonTransferExceedsBalance    = "ERC20: transfer amount exceeds balance"
	reasonTransferFromZeroAddress   = "ERC20: transfer from the zero address"
	reasonTransferToZeroAddress     = "ERC20: transfer to the zero address"
	reasonPaused                    = "Pausable: paused"
	reasonAccountBlacklisted        = "Blacklistable: account is blacklisted"
	reasonBalanceAccountBlacklisted = "FiatTokenV2_2: Account is blacklisted"
)

// ErrPaused and ErrBlacklisted mirror FiatTokenV2_2's pause and blacklist reverts, for errors.Is.
var (
	ErrPaused      = errors.New("paused")
	ErrBlacklisted = errors.New("blacklisted")
)

// EncodeTransferWithAuthorizationTypehash returns the calldata for TRANSFER_WITH_AUTHORIZATION_TYPEHASH().
func EncodeTransferWithAuthorizationTypehash() []byte {
	return transferWithAuthorizationTypehashFn.SelectorBytes()
}

// DecodeTransferWithAuthorizationTypehash decodes the return data of TRANSFER_WITH_AUTHORIZATION_TYPEHASH.
func DecodeTransferWithAuthorizationTypehash(data []byte) ([]byte, error) {
	b, err := transferWithAuthorizationTypehashFn.DecodeSingleReturn[[]byte](data)
	if err != nil {
		return nil, fmt.Errorf("erc7598: decodeTransferWithAuthorizationTypehash: %w", err)
	}
	return b, nil
}

// EncodeReceiveWithAuthorizationTypehash returns the calldata for RECEIVE_WITH_AUTHORIZATION_TYPEHASH().
func EncodeReceiveWithAuthorizationTypehash() []byte {
	return receiveWithAuthorizationTypehashFn.SelectorBytes()
}

// DecodeReceiveWithAuthorizationTypehash decodes the return data of RECEIVE_WITH_AUTHORIZATION_TYPEHASH.
func DecodeReceiveWithAuthorizationTypehash(data []byte) ([]byte, error) {
	b, err := receiveWithAuthorizationTypehashFn.DecodeSingleReturn[[]byte](data)
	if err != nil {
		return nil, fmt.Errorf("erc7598: decodeReceiveWithAuthorizationTypehash: %w", err)
	}
	return b, nil
}

// EncodeCancelAuthorizationTypehash returns the calldata for CANCEL_AUTHORIZATION_TYPEHASH().
func EncodeCancelAuthorizationTypehash() []byte {
	return cancelAuthorizationTypehashFn.SelectorBytes()
}

// DecodeCancelAuthorizationTypehash decodes the return data of CANCEL_AUTHORIZATION_TYPEHASH.
func DecodeCancelAuthorizationTypehash(data []byte) ([]byte, error) {
	b, err := cancelAuthorizationTypehashFn.DecodeSingleReturn[[]byte](data)
	if err != nil {
		return nil, fmt.Errorf("erc7598: decodeCancelAuthorizationTypehash: %w", err)
	}
	return b, nil
}

// EncodeTransferWithSignature returns the calldata for transferWithAuthorization(..., bytes signature), where signature is r ∥ s ∥ v (27/28) for an EOA or the wallet's ERC-1271 signature.
func EncodeTransferWithSignature(auth *erc3009.TransferWithAuthorization, signature []byte) ([]byte, error) {
	if err := auth.Validate(); err != nil {
		return nil, fmt.Errorf("erc7598: encodeTransferWithSignature: %w", err)
	}
	if len(signature) == 0 {
		return nil, fmt.Errorf("erc7598: encodeTransferWithSignature: signature is empty")
	}

	data, err := transferWithSignatureFn.EncodeCall(auth.From, auth.To, auth.Value, auth.ValidAfter, auth.ValidBefore, auth.Nonce.Bytes(), signature)
	if err != nil {
		return nil, fmt.Errorf("erc7598: encodeTransferWithSignature: %w", err)
	}
	return data, nil
}

// EncodeReceiveWithSignature returns the calldata for receiveWithAuthorization(..., bytes signature), like EncodeTransferWithSignature.
func EncodeReceiveWithSignature(auth *erc3009.ReceiveWithAuthorization, signature []byte) ([]byte, error) {
	if err := auth.Validate(); err != nil {
		return nil, fmt.Errorf("erc7598: encodeReceiveWithSignature: %w", err)
	}
	if len(signature) == 0 {
		return nil, fmt.Errorf("erc7598: encodeReceiveWithSignature: signature is empty")
	}

	data, err := receiveWithSignatureFn.EncodeCall(auth.From, auth.To, auth.Value, auth.ValidAfter, auth.ValidBefore, auth.Nonce.Bytes(), signature)
	if err != nil {
		return nil, fmt.Errorf("erc7598: encodeReceiveWithSignature: %w", err)
	}
	return data, nil
}

// EncodeCancelWithSignature returns the calldata for cancelAuthorization(authorizer, nonce, bytes signature), like EncodeTransferWithSignature.
func EncodeCancelWithSignature(auth *erc3009.CancelAuthorization, signature []byte) ([]byte, error) {
	if err := auth.Validate(); err != nil {
		return nil, fmt.Errorf("erc7598: encodeCancelWithSignature: %w", err)
	}
	if len(signature) == 0 {
		return nil, fmt.Errorf("erc7598: encodeCancelWithSignature: signature is empty")
	}

	data, err := cancelWithSignatureFn.EncodeCall(auth.Authorizer, auth.Nonce.Bytes(), signature)
	if err != nil {
		return nil, fmt.Errorf("erc7598: encodeCancelWithSignature: %w", err)
	}
	return data, nil
}

// MapRevertError maps FiatTokenV2_2's revert reasons to erc3009, erc20 and erc7598 sentinels, falling through to erc3009.MapRevertError for custom errors.
func MapRevertError(err error) error {
	if rpcErr, ok := errors.AsType[*rpc.ResponseError](err); ok && rpcErr == nil {
		return nil
	}

	var rpcErr *rpc.ResponseError
	if !errors.As(err, &rpcErr) || len(rpcErr.Data) == 0 {
		return erc3009.MapRevertError(err)
	}

	var hexData string
	if jsonErr := json.Unmarshal(rpcErr.Data, &hexData); jsonErr != nil {
		return erc3009.MapRevertError(err)
	}

	data, decErr := encoding.Hex.Decode(hexData)
	if decErr != nil {
		return erc3009.MapRevertError(err)
	}

	reason, decErr := abi.DecodeRevert(data)
	if decErr != nil {
		return erc3009.MapRevertError(err)
	}

	switch reason {
	case reasonInvalidSignature, reasonECRecoverInvalidLength, reasonECRecoverInvalidS, reasonECRecoverInvalidV, reasonECRecoverInvalid:
		return fmt.Errorf("%w: %w", erc3009.ErrInvalidSignature, err)
	case reasonNotYetValid, reasonExpired:
		return fmt.Errorf("%w: %w", erc3009.ErrInvalidAuthorizationTime, err)
	case reasonUsedAuthorization:
		return fmt.Errorf("%w: %w", erc3009.ErrUsedAuthorization, err)
	case reasonCallerMustBePayee, reasonTransferToZeroAddress:
		return fmt.Errorf("%w: %w", erc20.ErrInvalidReceiver, err)
	case reasonTransferExceedsBalance:
		return fmt.Errorf("%w: %w", erc20.ErrInsufficientBalance, err)
	case reasonTransferFromZeroAddress:
		return fmt.Errorf("%w: %w", erc20.ErrInvalidSender, err)
	case reasonPaused:
		return fmt.Errorf("%w: %w", ErrPaused, err)
	case reasonAccountBlacklisted, reasonBalanceAccountBlacklisted:
		return fmt.Errorf("%w: %w", ErrBlacklisted, err)
	default:
		return fmt.Errorf("%w: %w", erc3009.ErrUnknown, err)
	}
}
