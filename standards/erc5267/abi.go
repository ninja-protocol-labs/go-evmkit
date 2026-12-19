package erc5267

import (
	"errors"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var eip712DomainFn = abi.NewFunction("eip712Domain", nil, abi.NewTypes(abi.Bytes1, abi.String, abi.String, abi.Uint256, abi.Address, abi.Bytes32, abi.Slice(abi.Uint256)))

// ErrNotImplementedERC5267 means the contract reverted eip712Domain or returned data that doesn't decode as its seven outputs, such as an EOA's empty result.
var ErrNotImplementedERC5267 = errors.New("contract does not implement ERC-5267")

// EncodeEIP712Domain returns the calldata for eip712Domain().
func EncodeEIP712Domain() []byte {
	return eip712DomainFn.SelectorBytes()
}

// DecodeEIP712Domain decodes the seven outputs of eip712Domain().
func DecodeEIP712Domain(data []byte) (*EIP712Domain, error) {
	vals, err := eip712DomainFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("erc5267: decodeEIP712Domain: %w", err)
	}
	fields, ok := vals[0].([]byte)
	if !ok || len(fields) != 1 {
		return nil, fmt.Errorf("erc5267: decodeEIP712Domain: unexpected decoded type for fields: %T", vals[0])
	}
	name, ok := vals[1].(string)
	if !ok {
		return nil, fmt.Errorf("erc5267: decodeEIP712Domain: unexpected decoded type for name: %T", vals[1])
	}
	version, ok := vals[2].(string)
	if !ok {
		return nil, fmt.Errorf("erc5267: decodeEIP712Domain: unexpected decoded type for version: %T", vals[2])
	}
	chainID, ok := vals[3].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("erc5267: decodeEIP712Domain: unexpected decoded type for chainId: %T", vals[3])
	}
	verifyingContract, ok := vals[4].(*types.Address)
	if !ok {
		return nil, fmt.Errorf("erc5267: decodeEIP712Domain: unexpected decoded type for verifyingContract: %T", vals[4])
	}
	salt, ok := vals[5].([]byte)
	if !ok {
		return nil, fmt.Errorf("erc5267: decodeEIP712Domain: unexpected decoded type for salt: %T", vals[5])
	}
	rawExtensions, ok := vals[6].([]any)
	if !ok {
		return nil, fmt.Errorf("erc5267: decodeEIP712Domain: unexpected decoded type for extensions: %T", vals[6])
	}
	extensions := make([]*big.Int, len(rawExtensions))
	for i, v := range rawExtensions {
		extensions[i], ok = v.(*big.Int)
		if !ok {
			return nil, fmt.Errorf("erc5267: decodeEIP712Domain: unexpected decoded type for extensions[%d]: %T", i, v)
		}
	}
	return NewEIP712Domain(fields[0], name, version, chainID, verifyingContract, types.NewHashFromBytes(salt), extensions), nil
}

// MapRevertError maps an execution revert (rpc.ResponseError.Reverted) to ErrNotImplementedERC5267 and returns node and transport errors unchanged.
func MapRevertError(err error) error {
	rpcErr, ok := errors.AsType[*rpc.ResponseError](err)
	if ok && rpcErr == nil {
		return nil
	}

	if !ok || !rpcErr.Reverted() {
		return err
	}
	return fmt.Errorf("%w: %w", ErrNotImplementedERC5267, err)
}
