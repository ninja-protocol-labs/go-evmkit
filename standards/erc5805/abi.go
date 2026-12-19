package erc5805

import (
	"encoding/json"
	"errors"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc6372"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

var (
	getVotesFn           = abi.NewFunction("getVotes", abi.NewTypes(abi.Address), abi.NewTypes(abi.Uint256))
	getPastVotesFn       = abi.NewFunction("getPastVotes", abi.NewTypes(abi.Address, abi.Uint256), abi.NewTypes(abi.Uint256))
	getPastTotalSupplyFn = abi.NewFunction("getPastTotalSupply", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Uint256))
	delegatesFn          = abi.NewFunction("delegates", abi.NewTypes(abi.Address), abi.NewTypes(abi.Address))
	noncesFn             = abi.NewFunction("nonces", abi.NewTypes(abi.Address), abi.NewTypes(abi.Uint256))
	delegateFn           = abi.NewFunction("delegate", abi.NewTypes(abi.Address), nil)
	delegateBySigFn      = abi.NewFunction("delegateBySig", abi.NewTypes(abi.Address, abi.Uint256, abi.Uint256, abi.Uint8, abi.Bytes32, abi.Bytes32), nil)
)

// Events from IERC5805, for decoding logs via Event.Decode.
var (
	delegateChangedEvent = abi.NewEvent("DelegateChanged", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address, Indexed: true},
	}, false)
	delegateVotesChangedEvent = abi.NewEvent("DelegateVotesChanged", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
	}, false)
)

// OpenZeppelin Votes, Nonces and ECDSA custom errors, for decoding reverts.
var (
	errExpiredSignature       = abi.NewError("VotesExpiredSignature", abi.NewTypes(abi.Uint256))
	errFutureLookup           = abi.NewError("ERC5805FutureLookup", abi.NewTypes(abi.Uint256, abi.Uint48))
	errInvalidAccountNonce    = abi.NewError("InvalidAccountNonce", abi.NewTypes(abi.Address, abi.Uint256))
	errInvalidSignature       = abi.NewError("ECDSAInvalidSignature", nil)
	errInvalidSignatureLength = abi.NewError("ECDSAInvalidSignatureLength", abi.NewTypes(abi.Uint256))
	errInvalidSignatureS      = abi.NewError("ECDSAInvalidSignatureS", abi.NewTypes(abi.Bytes32))
)

// ErrExpiredSignature, etc. mirror OpenZeppelin Votes' custom errors, for errors.Is.
var (
	ErrExpiredSignature    = errors.New("delegation signature expired")
	ErrFutureLookup        = errors.New("timepoint is not in the past")
	ErrInvalidAccountNonce = errors.New("delegation nonce is not the signer's current nonce")
	ErrInvalidSignature    = errors.New("invalid delegation signature")
	ErrUnknown             = errors.New("unknown revert")
)

// EncodeGetVotes returns the calldata for getVotes(account).
func EncodeGetVotes(account *types.Address) ([]byte, error) {
	data, err := getVotesFn.EncodeCall(account)
	if err != nil {
		return nil, fmt.Errorf("erc5805: encodeGetVotes: %w", err)
	}
	return data, nil
}

// DecodeGetVotes decodes the votes getVotes returned.
func DecodeGetVotes(data []byte) (*big.Int, error) {
	out, err := getVotesFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("erc5805: decodeGetVotes: %w", err)
	}
	return out, nil
}

// EncodeGetPastVotes returns the calldata for getPastVotes(account, timepoint).
func EncodeGetPastVotes(account *types.Address, timepoint *big.Int) ([]byte, error) {
	data, err := getPastVotesFn.EncodeCall(account, timepoint)
	if err != nil {
		return nil, fmt.Errorf("erc5805: encodeGetPastVotes: %w", err)
	}
	return data, nil
}

// DecodeGetPastVotes decodes the votes getPastVotes returned.
func DecodeGetPastVotes(data []byte) (*big.Int, error) {
	out, err := getPastVotesFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("erc5805: decodeGetPastVotes: %w", err)
	}
	return out, nil
}

// EncodeGetPastTotalSupply returns the calldata for getPastTotalSupply(timepoint).
func EncodeGetPastTotalSupply(timepoint *big.Int) ([]byte, error) {
	data, err := getPastTotalSupplyFn.EncodeCall(timepoint)
	if err != nil {
		return nil, fmt.Errorf("erc5805: encodeGetPastTotalSupply: %w", err)
	}
	return data, nil
}

// DecodeGetPastTotalSupply decodes the supply getPastTotalSupply returned.
func DecodeGetPastTotalSupply(data []byte) (*big.Int, error) {
	out, err := getPastTotalSupplyFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("erc5805: decodeGetPastTotalSupply: %w", err)
	}
	return out, nil
}

// EncodeDelegates returns the calldata for delegates(account).
func EncodeDelegates(account *types.Address) ([]byte, error) {
	data, err := delegatesFn.EncodeCall(account)
	if err != nil {
		return nil, fmt.Errorf("erc5805: encodeDelegates: %w", err)
	}
	return data, nil
}

// DecodeDelegates decodes the delegate address delegates returned.
func DecodeDelegates(data []byte) (*types.Address, error) {
	out, err := delegatesFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("erc5805: decodeDelegates: %w", err)
	}
	return out, nil
}

// EncodeNonces returns the calldata for nonces(owner).
func EncodeNonces(owner *types.Address) ([]byte, error) {
	data, err := noncesFn.EncodeCall(owner)
	if err != nil {
		return nil, fmt.Errorf("erc5805: encodeNonces: %w", err)
	}
	return data, nil
}

// DecodeNonces decodes the nonce nonces returned.
func DecodeNonces(data []byte) (*big.Int, error) {
	out, err := noncesFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("erc5805: decodeNonces: %w", err)
	}
	return out, nil
}

// EncodeDelegate returns the calldata for delegate(delegatee).
func EncodeDelegate(delegatee *types.Address) ([]byte, error) {
	data, err := delegateFn.EncodeCall(delegatee)
	if err != nil {
		return nil, fmt.Errorf("erc5805: encodeDelegate: %w", err)
	}
	return data, nil
}

// EncodeDelegateBySig returns the calldata for delegateBySig(delegatee, nonce, expiry, v, r, s), with v as sig.LegacyV() (27/28) for ecrecover.
func EncodeDelegateBySig(delegatee *types.Address, nonce, expiry *big.Int, sig *types.Signature) ([]byte, error) {
	if sig.IsZero() {
		return nil, fmt.Errorf("erc5805: encodeDelegateBySig: signature is nil or empty")
	}

	v := uint8(sig.LegacyV().Uint64())
	r := make([]byte, 32)
	sig.R().FillBytes(r)
	s := make([]byte, 32)
	sig.S().FillBytes(s)

	data, err := delegateBySigFn.EncodeCall(delegatee, nonce, expiry, v, r, s)
	if err != nil {
		return nil, fmt.Errorf("erc5805: encodeDelegateBySig: %w", err)
	}
	return data, nil
}

// MapRevertError maps OpenZeppelin Votes' custom errors to sentinels, falling through to erc6372.MapRevertError, and any other revert to ErrUnknown.
func MapRevertError(err error) error {
	if rpcErr, ok := errors.AsType[*rpc.ResponseError](err); ok && rpcErr == nil {
		return nil
	}

	var rpcErr *rpc.ResponseError
	if !errors.As(err, &rpcErr) || len(rpcErr.Data) == 0 {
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
	case errExpiredSignature.Selector():
		return fmt.Errorf("%w: %w", ErrExpiredSignature, err)
	case errFutureLookup.Selector():
		return fmt.Errorf("%w: %w", ErrFutureLookup, err)
	case errInvalidAccountNonce.Selector():
		return fmt.Errorf("%w: %w", ErrInvalidAccountNonce, err)
	case errInvalidSignature.Selector(), errInvalidSignatureLength.Selector(), errInvalidSignatureS.Selector():
		return fmt.Errorf("%w: %w", ErrInvalidSignature, err)
	}

	mapped := erc6372.MapRevertError(err)
	if errors.Is(mapped, erc6372.ErrUnknown) {
		return fmt.Errorf("%w: %w", ErrUnknown, err)
	}
	return mapped
}
