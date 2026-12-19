package erc4494

import (
	"encoding/json/v2"
	"errors"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc721"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

// Function signatures from IERC4494, for encoding calls and decoding results.
var (
	permitFn          = abi.NewFunction("permit", abi.NewTypes(abi.Address, abi.Uint256, abi.Uint256, abi.Bytes), nil)
	noncesFn          = abi.NewFunction("nonces", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Uint256))
	domainSeparatorFn = abi.NewFunction("DOMAIN_SEPARATOR", nil, abi.NewTypes(abi.Bytes32))
)

// errReason is Solidity's Error(string), which the reference implementation reverts with.
var errReason = abi.NewError("Error", abi.NewTypes(abi.String))

// InterfaceID is IERC4494's ERC-165 id, permit ^ nonces ^ DOMAIN_SEPARATOR.
var InterfaceID = [4]byte{0x56, 0x04, 0xe2, 0x25}

// PermitTypehash is keccak256 of the Permit type string.
var PermitTypehash = core.Keccak256([]byte("Permit(address spender,uint256 tokenId,uint256 nonce,uint256 deadline)"))

// ErrExpiredPermit, etc. match the reference implementation's revert reasons, since the spec defines no errors.
var (
	ErrExpiredPermit          = errors.New("expired permit")
	ErrInvalidPermitSignature = errors.New("invalid permit signature")
	ErrUnknown                = errors.New("unknown revert")
)

// EncodePermit returns the calldata for permit(spender, tokenId, deadline, sig).
func EncodePermit(spender *types.Address, tokenID, deadline *big.Int, sig []byte) ([]byte, error) {
	if len(sig) == 0 {
		return nil, fmt.Errorf("erc4494: encodePermit: signature is empty")
	}

	data, err := permitFn.EncodeCall(spender, tokenID, deadline, sig)
	if err != nil {
		return nil, fmt.Errorf("erc4494: encodePermit: %w", err)
	}
	return data, nil
}

// EncodeNonces returns the calldata for nonces(tokenId).
func EncodeNonces(tokenID *big.Int) ([]byte, error) {
	data, err := noncesFn.EncodeCall(tokenID)
	if err != nil {
		return nil, fmt.Errorf("erc4494: encodeNonces: %w", err)
	}
	return data, nil
}

// DecodeNonces decodes the return data of nonces.
func DecodeNonces(data []byte) (*big.Int, error) {
	n, err := noncesFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("erc4494: decodeNonces: %w", err)
	}
	return n, nil
}

// EncodeDomainSeparator returns the calldata for DOMAIN_SEPARATOR().
func EncodeDomainSeparator() []byte {
	return domainSeparatorFn.SelectorBytes()
}

// DecodeDomainSeparator decodes the return data of DOMAIN_SEPARATOR.
func DecodeDomainSeparator(data []byte) (*types.Hash, error) {
	b, err := domainSeparatorFn.DecodeSingleReturn[[]byte](data)
	if err != nil {
		return nil, fmt.Errorf("erc4494: decodeDomainSeparator: %w", err)
	}
	return types.NewHashFromBytes(b), nil
}

// DecodeError maps Error(string) revert data to a sentinel: the reference reasons and OpenZeppelin 4.x nonexistent-token reasons.
func DecodeError(data []byte) error {
	if len(data) < 4 {
		return fmt.Errorf("%w: %s", ErrUnknown, encoding.Hex.EncodePrefixed(data))
	}

	var sel abi.Selector
	copy(sel[:], data[:4])
	if sel != errReason.Selector() {
		return fmt.Errorf("%w: %s", ErrUnknown, encoding.Hex.EncodePrefixed(data))
	}

	vals, err := abi.Unpack(errReason.Inputs, data[4:])
	if err != nil {
		return fmt.Errorf("%w: %s", ErrUnknown, encoding.Hex.EncodePrefixed(data))
	}
	reason, ok := vals[0].(string)
	if !ok {
		return fmt.Errorf("%w: %s", ErrUnknown, encoding.Hex.EncodePrefixed(data))
	}

	switch reason {
	case "!PERMIT_DEADLINE_EXPIRED!":
		return fmt.Errorf("%w: %q", ErrExpiredPermit, reason)
	case "!INVALID_PERMIT_SIGNATURE!":
		return fmt.Errorf("%w: %q", ErrInvalidPermitSignature, reason)
	case "!UNKNOWN_TOKEN!", "ERC721: owner query for nonexistent token", "ERC721: operator query for nonexistent token", "ERC721: approved query for nonexistent token":
		return fmt.Errorf("%w: %q", erc721.ErrNonexistentToken, reason)
	default:
		return fmt.Errorf("%w: %q", ErrUnknown, reason)
	}
}

// MapRevertError wraps err with DecodeError for Error(string) reverts and defers other selectors to erc721.MapRevertError.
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
	if sel != errReason.Selector() {
		return erc721.MapRevertError(err)
	}

	return fmt.Errorf("%w: %w", DecodeError(data), err)
}
