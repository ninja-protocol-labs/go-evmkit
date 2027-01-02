package gsm

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// Function signatures from GsmRegistry, without the owner-only addGsm and removeGsm.
var (
	gsmListFn       = abi.NewFunction("getGsmList", nil, abi.NewTypes(abi.Slice(abi.Address)))
	gsmListLengthFn = abi.NewFunction("getGsmListLength", nil, abi.NewTypes(abi.Uint256))
	gsmAtIndexFn    = abi.NewFunction("getGsmAtIndex", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Address))
)

// EncodeGsmList returns the calldata for getGsmList().
func EncodeGsmList() []byte {
	return gsmListFn.SelectorBytes()
}

// DecodeGsmList decodes the return data of getGsmList, every registered GSM.
func DecodeGsmList(data []byte) ([]types.Address, error) {
	elems, err := gsmListFn.DecodeSingleReturn[[]any](data)
	if err != nil {
		return nil, fmt.Errorf("gsm: decodeGsmList: %w", err)
	}
	out := make([]types.Address, len(elems))
	for i, e := range elems {
		addr, ok := e.(*types.Address)
		if !ok {
			return nil, fmt.Errorf("gsm: decodeGsmList: [%d]: unexpected decoded type: %T", i, e)
		}
		out[i] = *addr
	}
	return out, nil
}

// EncodeGsmListLength returns the calldata for getGsmListLength().
func EncodeGsmListLength() []byte {
	return gsmListLengthFn.SelectorBytes()
}

// DecodeGsmListLength decodes the return data of getGsmListLength.
func DecodeGsmListLength(data []byte) (*big.Int, error) {
	out, err := gsmListLengthFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("gsm: decodeGsmListLength: %w", err)
	}
	return out, nil
}

// EncodeGsmAtIndex returns the calldata for getGsmAtIndex(index).
func EncodeGsmAtIndex(index *big.Int) ([]byte, error) {
	data, err := gsmAtIndexFn.EncodeCall(index)
	if err != nil {
		return nil, fmt.Errorf("gsm: encodeGsmAtIndex: %w", err)
	}
	return data, nil
}

// DecodeGsmAtIndex decodes the return data of getGsmAtIndex.
func DecodeGsmAtIndex(data []byte) (*types.Address, error) {
	out, err := gsmAtIndexFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("gsm: decodeGsmAtIndex: %w", err)
	}
	return out, nil
}
