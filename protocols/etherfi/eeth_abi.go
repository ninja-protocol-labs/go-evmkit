package etherfi

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// Function signatures from EETH; paused() reuses the LiquidityPool encoder.
var (
	sharesFn      = abi.NewFunction("shares", abi.NewTypes(abi.Address), abi.NewTypes(abi.Uint256))
	totalSharesFn = abi.NewFunction("totalShares", nil, abi.NewTypes(abi.Uint256))
)

// EncodeShares returns the calldata for shares(account).
func EncodeShares(account *types.Address) ([]byte, error) {
	data, err := sharesFn.EncodeCall(account)
	if err != nil {
		return nil, fmt.Errorf("etherfi: encodeShares: %w", err)
	}
	return data, nil
}

// DecodeShares decodes the return data of shares.
func DecodeShares(data []byte) (*big.Int, error) {
	out, err := sharesFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("etherfi: decodeShares: %w", err)
	}
	return out, nil
}

// EncodeTotalShares returns the calldata for totalShares().
func EncodeTotalShares() []byte {
	return totalSharesFn.SelectorBytes()
}

// DecodeTotalShares decodes the return data of totalShares.
func DecodeTotalShares(data []byte) (*big.Int, error) {
	out, err := totalSharesFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("etherfi: decodeTotalShares: %w", err)
	}
	return out, nil
}
