package erc7674

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

var temporaryApproveFn = abi.NewFunction("temporaryApprove", abi.NewTypes(abi.Address, abi.Uint256), abi.NewTypes(abi.Bool))

var transientApprovalEvent = abi.NewEvent("TransientApproval", []abi.EventParam{{Type: abi.Address, Indexed: true}, {Type: abi.Address, Indexed: true}, {Type: abi.Uint256}}, false)

// EncodeTemporaryApprove returns the calldata for temporaryApprove(spender, value).
func EncodeTemporaryApprove(spender *types.Address, value *big.Int) ([]byte, error) {
	data, err := temporaryApproveFn.EncodeCall(spender, value)
	if err != nil {
		return nil, fmt.Errorf("erc7674: encodeTemporaryApprove: %w", err)
	}
	return data, nil
}

// DecodeTemporaryApprove decodes temporaryApprove's bool.
func DecodeTemporaryApprove(data []byte) (bool, error) {
	vals, err := temporaryApproveFn.DecodeReturn(data)
	if err != nil {
		return false, fmt.Errorf("erc7674: decodeTemporaryApprove: %w", err)
	}
	ok, isBool := vals[0].(bool)
	if !isBool {
		return false, fmt.Errorf("erc7674: decodeTemporaryApprove: unexpected decoded type %T", vals[0])
	}
	return ok, nil
}
