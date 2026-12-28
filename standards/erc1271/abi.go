package erc1271

import (
	"errors"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var isValidSignatureFn = abi.NewFunction("isValidSignature", abi.NewTypes(abi.Bytes32, abi.Bytes), abi.NewTypes(abi.Bytes4))

var magicValue = [4]byte{0x16, 0x26, 0xba, 0x7e}

// MagicValue returns the bytes4 a valid isValidSignature call answers with, bytes4(keccak256("isValidSignature(bytes32,bytes)")).
func MagicValue() [4]byte {
	return magicValue
}

// ErrNotImplementedERC1271 means the account reverted isValidSignature or returned data that doesn't decode as bytes4, such as an EOA's empty result.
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

	return [4]byte(out), nil
}

// MapRevertError maps an execution revert (rpc.ResponseError.Reverted) to ErrNotImplementedERC1271 and returns node and transport errors unchanged.
func MapRevertError(err error) error {
	rpcErr, ok := errors.AsType[*rpc.ResponseError](err)
	if ok && rpcErr == nil {
		return nil
	}

	if !ok || !rpcErr.Reverted() {
		return err
	}
	return fmt.Errorf("%w: %w", ErrNotImplementedERC1271, err)
}
