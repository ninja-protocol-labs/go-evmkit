package v3

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// Function signatures from IWrappedTokenGatewayV3 and WrappedTokenGatewayV3, where POOL() shares dpPoolFn with the data provider.
var (
	gatewayWETHFn                  = abi.NewFunction("WETH", nil, abi.NewTypes(abi.Address))
	gatewayGetWETHAddressFn        = abi.NewFunction("getWETHAddress", nil, abi.NewTypes(abi.Address))
	gatewayDepositETHFn            = abi.NewFunction("depositETH", abi.NewTypes(abi.Address, abi.Address, abi.Uint16), nil)
	gatewayWithdrawETHFn           = abi.NewFunction("withdrawETH", abi.NewTypes(abi.Address, abi.Uint256, abi.Address), nil)
	gatewayRepayETHFn              = abi.NewFunction("repayETH", abi.NewTypes(abi.Address, abi.Uint256, abi.Address), nil)
	gatewayBorrowETHFn             = abi.NewFunction("borrowETH", abi.NewTypes(abi.Address, abi.Uint256, abi.Uint16), nil)
	gatewayWithdrawETHWithPermitFn = abi.NewFunction("withdrawETHWithPermit", abi.NewTypes(abi.Address, abi.Uint256, abi.Address, abi.Uint256, abi.Uint8, abi.Bytes32, abi.Bytes32), nil)
)

// EncodeGatewayWETH returns the calldata for WETH().
func EncodeGatewayWETH() []byte {
	return gatewayWETHFn.SelectorBytes()
}

// DecodeGatewayWETH decodes the return data of WETH: the wrapped native token the gateway supplies.
func DecodeGatewayWETH(data []byte) (*types.Address, error) {
	out, err := gatewayWETHFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: decodeGatewayWETH: %w", err)
	}
	return out, nil
}

// EncodeGetWETHAddress returns the calldata for getWETHAddress().
func EncodeGetWETHAddress() []byte {
	return gatewayGetWETHAddressFn.SelectorBytes()
}

// DecodeGetWETHAddress decodes the return data of getWETHAddress: the wrapped native token the gateway supplies.
func DecodeGetWETHAddress(data []byte) (*types.Address, error) {
	out, err := gatewayGetWETHAddressFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: decodeGetWETHAddress: %w", err)
	}
	return out, nil
}

// EncodeDepositETH returns the calldata for depositETH(pool, onBehalfOf, referralCode), whose amount is msg.value.
func EncodeDepositETH(pool, onBehalfOf *types.Address, referralCode uint16) ([]byte, error) {
	data, err := gatewayDepositETHFn.EncodeCall(pool, onBehalfOf, referralCode)
	if err != nil {
		return nil, fmt.Errorf("aavev3: encodeDepositETH: %w", err)
	}
	return data, nil
}

// EncodeWithdrawETH returns the calldata for withdrawETH(pool, amount, to).
func EncodeWithdrawETH(pool *types.Address, amount *big.Int, to *types.Address) ([]byte, error) {
	data, err := gatewayWithdrawETHFn.EncodeCall(pool, amount, to)
	if err != nil {
		return nil, fmt.Errorf("aavev3: encodeWithdrawETH: %w", err)
	}
	return data, nil
}

// EncodeRepayETH returns the calldata for repayETH(pool, amount, onBehalfOf), where msg.value pays the debt.
func EncodeRepayETH(pool *types.Address, amount *big.Int, onBehalfOf *types.Address) ([]byte, error) {
	data, err := gatewayRepayETHFn.EncodeCall(pool, amount, onBehalfOf)
	if err != nil {
		return nil, fmt.Errorf("aavev3: encodeRepayETH: %w", err)
	}
	return data, nil
}

// EncodeBorrowETH returns the calldata for borrowETH(pool, amount, referralCode).
func EncodeBorrowETH(pool *types.Address, amount *big.Int, referralCode uint16) ([]byte, error) {
	data, err := gatewayBorrowETHFn.EncodeCall(pool, amount, referralCode)
	if err != nil {
		return nil, fmt.Errorf("aavev3: encodeBorrowETH: %w", err)
	}
	return data, nil
}

// EncodeWithdrawETHWithPermit returns the calldata for withdrawETHWithPermit(pool, amount, to, deadline, v, r, s).
func EncodeWithdrawETHWithPermit(pool *types.Address, amount *big.Int, to *types.Address, deadline *big.Int, sig *types.Signature) ([]byte, error) {
	if sig.IsZero() {
		return nil, fmt.Errorf("aavev3: encodeWithdrawETHWithPermit: signature is nil or empty")
	}
	r, s := make([]byte, 32), make([]byte, 32)
	sig.R().FillBytes(r)
	sig.S().FillBytes(s)
	data, err := gatewayWithdrawETHWithPermitFn.EncodeCall(pool, amount, to, deadline, uint8(sig.LegacyV().Uint64()), r, s)
	if err != nil {
		return nil, fmt.Errorf("aavev3: encodeWithdrawETHWithPermit: %w", err)
	}
	return data, nil
}
