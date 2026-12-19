package erc5313

import (
	"errors"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var ownerFn = abi.NewFunction("owner", nil, abi.NewTypes(abi.Address))

// ErrNotImplementedERC5313 means the contract reverted owner() or returned data that doesn't decode as an address, such as an EOA's empty result.
var ErrNotImplementedERC5313 = errors.New("contract does not implement ERC-5313")

// EncodeOwner returns the calldata for owner().
func EncodeOwner() []byte {
	return ownerFn.SelectorBytes()
}

// DecodeOwner decodes the address owner() returned.
func DecodeOwner(data []byte) (*types.Address, error) {
	out, err := ownerFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("erc5313: decodeOwner: %w", err)
	}
	return out, nil
}

// MapRevertError maps an execution revert (rpc.ResponseError.Reverted) to ErrNotImplementedERC5313 and returns node and transport errors unchanged.
func MapRevertError(err error) error {
	rpcErr, ok := errors.AsType[*rpc.ResponseError](err)
	if ok && rpcErr == nil {
		return nil
	}

	if !ok || !rpcErr.Reverted() {
		return err
	}
	return fmt.Errorf("%w: %w", ErrNotImplementedERC5313, err)
}
