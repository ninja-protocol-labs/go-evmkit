package erc1271

import (
	"errors"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var isValidSignatureFn = abi.NewFunction("isValidSignature", abi.NewTypes(abi.Bytes32, abi.Bytes), abi.NewTypes(abi.Bytes4))

// MagicValue is the bytes4 isValidSignature returns for a valid signature: bytes4(keccak256("isValidSignature(bytes32,bytes)")).
var MagicValue = [4]byte{0x16, 0x26, 0xba, 0x7e}

// ErrNotImplementedERC1271 means the account reverted isValidSignature or returned data that doesn't decode as bytes4; an EOA returns no data.
var ErrNotImplementedERC1271 = errors.New("account does not implement ERC-1271")

// EncodeIsValidSignature returns the calldata for isValidSignature(hash, signature).
func EncodeIsValidSignature(hash [32]byte, signature []byte) ([]byte, error) {
	if signature == nil {
		signature = []byte{}
	}

	data, err := isValidSignatureFn.EncodeCall(hash[:], signature)
	if err != nil {
		return nil, fmt.Errorf("erc1271: encodeIsValidSignature: %w", err)
	}
	return data, nil
}

// DecodeIsValidSignature decodes the bytes4 isValidSignature returned.
func DecodeIsValidSignature(data []byte) ([4]byte, error) {
	out, err := isValidSignatureFn.DecodeSingleReturn[[]byte](data)
	if err != nil {
		return [4]byte{}, fmt.Errorf("erc1271: decodeIsValidSignature: %w", err)
	}

	var magic [4]byte
	copy(magic[:], out)
	return magic, nil
}

// MapRevertError maps an on-chain revert to ErrNotImplementedERC1271, since some accounts revert instead of returning a non-magic value; a transport failure is returned unchanged.
func MapRevertError(err error) error {
	if rpcErr, ok := errors.AsType[*rpc.ResponseError](err); ok && rpcErr == nil {
		return nil
	}

	if _, ok := errors.AsType[*rpc.ResponseError](err); !ok {
		return err
	}
	return fmt.Errorf("%w: %w", ErrNotImplementedERC1271, err)
}
