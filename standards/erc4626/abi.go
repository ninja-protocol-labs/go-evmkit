package erc4626

import (
	"encoding/json/v2"
	"errors"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

// Function signatures from solidity/interfaces/IERC4626.sol, for encoding calls and decoding results.
var (
	assetFn           = abi.NewFunction("asset", nil, abi.NewTypes(abi.Address))
	totalAssetsFn     = abi.NewFunction("totalAssets", nil, abi.NewTypes(abi.Uint256))
	convertToSharesFn = abi.NewFunction("convertToShares", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Uint256))
	convertToAssetsFn = abi.NewFunction("convertToAssets", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Uint256))
	maxDepositFn      = abi.NewFunction("maxDeposit", abi.NewTypes(abi.Address), abi.NewTypes(abi.Uint256))
	previewDepositFn  = abi.NewFunction("previewDeposit", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Uint256))
	depositFn         = abi.NewFunction("deposit", abi.NewTypes(abi.Uint256, abi.Address), abi.NewTypes(abi.Uint256))
	maxMintFn         = abi.NewFunction("maxMint", abi.NewTypes(abi.Address), abi.NewTypes(abi.Uint256))
	previewMintFn     = abi.NewFunction("previewMint", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Uint256))
	mintFn            = abi.NewFunction("mint", abi.NewTypes(abi.Uint256, abi.Address), abi.NewTypes(abi.Uint256))
	maxWithdrawFn     = abi.NewFunction("maxWithdraw", abi.NewTypes(abi.Address), abi.NewTypes(abi.Uint256))
	previewWithdrawFn = abi.NewFunction("previewWithdraw", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Uint256))
	withdrawFn        = abi.NewFunction("withdraw", abi.NewTypes(abi.Uint256, abi.Address, abi.Address), abi.NewTypes(abi.Uint256))
	maxRedeemFn       = abi.NewFunction("maxRedeem", abi.NewTypes(abi.Address), abi.NewTypes(abi.Uint256))
	previewRedeemFn   = abi.NewFunction("previewRedeem", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Uint256))
	redeemFn          = abi.NewFunction("redeem", abi.NewTypes(abi.Uint256, abi.Address, abi.Address), abi.NewTypes(abi.Uint256))
)

// Events from IERC4626, for decoding logs via Event.Decode.
var (
	depositEvent = abi.NewEvent("Deposit", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
	}, false)
	withdrawEvent = abi.NewEvent("Withdraw", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
	}, false)
)

// Custom errors from OpenZeppelin's ERC4626 and SafeERC20 (not part of IERC4626 itself).
var (
	errExceededMaxDeposit       = abi.NewError("ERC4626ExceededMaxDeposit", abi.NewTypes(abi.Address, abi.Uint256, abi.Uint256))
	errExceededMaxMint          = abi.NewError("ERC4626ExceededMaxMint", abi.NewTypes(abi.Address, abi.Uint256, abi.Uint256))
	errExceededMaxWithdraw      = abi.NewError("ERC4626ExceededMaxWithdraw", abi.NewTypes(abi.Address, abi.Uint256, abi.Uint256))
	errExceededMaxRedeem        = abi.NewError("ERC4626ExceededMaxRedeem", abi.NewTypes(abi.Address, abi.Uint256, abi.Uint256))
	errSafeERC20FailedOperation = abi.NewError("SafeERC20FailedOperation", abi.NewTypes(abi.Address))
)

// ErrExceededMaxDeposit, etc. mirror OpenZeppelin ERC4626's custom errors, for errors.Is.
var (
	ErrExceededMaxDeposit  = errors.New("exceeded max deposit")
	ErrExceededMaxMint     = errors.New("exceeded max mint")
	ErrExceededMaxWithdraw = errors.New("exceeded max withdraw")
	ErrExceededMaxRedeem   = errors.New("exceeded max redeem")
	ErrAssetTransferFailed = errors.New("asset transfer failed")
	ErrUnknown             = errors.New("unknown revert")
)

// EncodeAsset returns the calldata for asset().
func EncodeAsset() []byte {
	return assetFn.SelectorBytes()
}

// DecodeAsset decodes the return data of asset.
func DecodeAsset(data []byte) (*types.Address, error) {
	out, err := assetFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("erc4626: decodeAsset: %w", err)
	}
	return out, nil
}

// EncodeTotalAssets returns the calldata for totalAssets().
func EncodeTotalAssets() []byte {
	return totalAssetsFn.SelectorBytes()
}

// DecodeTotalAssets decodes the return data of totalAssets.
func DecodeTotalAssets(data []byte) (*big.Int, error) {
	out, err := totalAssetsFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("erc4626: decodeTotalAssets: %w", err)
	}
	return out, nil
}

// EncodeConvertToShares returns the calldata for convertToShares(assets).
func EncodeConvertToShares(assets *big.Int) ([]byte, error) {
	data, err := convertToSharesFn.EncodeCall(assets)
	if err != nil {
		return nil, fmt.Errorf("erc4626: encodeConvertToShares: %w", err)
	}
	return data, nil
}

// DecodeConvertToShares decodes the return data of convertToShares.
func DecodeConvertToShares(data []byte) (*big.Int, error) {
	out, err := convertToSharesFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("erc4626: decodeConvertToShares: %w", err)
	}
	return out, nil
}

// EncodeConvertToAssets returns the calldata for convertToAssets(shares).
func EncodeConvertToAssets(shares *big.Int) ([]byte, error) {
	data, err := convertToAssetsFn.EncodeCall(shares)
	if err != nil {
		return nil, fmt.Errorf("erc4626: encodeConvertToAssets: %w", err)
	}
	return data, nil
}

// DecodeConvertToAssets decodes the return data of convertToAssets.
func DecodeConvertToAssets(data []byte) (*big.Int, error) {
	out, err := convertToAssetsFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("erc4626: decodeConvertToAssets: %w", err)
	}
	return out, nil
}

// EncodeMaxDeposit returns the calldata for maxDeposit(receiver).
func EncodeMaxDeposit(receiver *types.Address) ([]byte, error) {
	data, err := maxDepositFn.EncodeCall(receiver)
	if err != nil {
		return nil, fmt.Errorf("erc4626: encodeMaxDeposit: %w", err)
	}
	return data, nil
}

// DecodeMaxDeposit decodes the return data of maxDeposit.
func DecodeMaxDeposit(data []byte) (*big.Int, error) {
	out, err := maxDepositFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("erc4626: decodeMaxDeposit: %w", err)
	}
	return out, nil
}

// EncodePreviewDeposit returns the calldata for previewDeposit(assets).
func EncodePreviewDeposit(assets *big.Int) ([]byte, error) {
	data, err := previewDepositFn.EncodeCall(assets)
	if err != nil {
		return nil, fmt.Errorf("erc4626: encodePreviewDeposit: %w", err)
	}
	return data, nil
}

// DecodePreviewDeposit decodes the return data of previewDeposit.
func DecodePreviewDeposit(data []byte) (*big.Int, error) {
	out, err := previewDepositFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("erc4626: decodePreviewDeposit: %w", err)
	}
	return out, nil
}

// EncodeDeposit returns the calldata for deposit(assets, receiver).
func EncodeDeposit(assets *big.Int, receiver *types.Address) ([]byte, error) {
	data, err := depositFn.EncodeCall(assets, receiver)
	if err != nil {
		return nil, fmt.Errorf("erc4626: encodeDeposit: %w", err)
	}
	return data, nil
}

// DecodeDeposit decodes the return data of deposit: the shares minted.
func DecodeDeposit(data []byte) (*big.Int, error) {
	out, err := depositFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("erc4626: decodeDeposit: %w", err)
	}
	return out, nil
}

// EncodeMaxMint returns the calldata for maxMint(receiver).
func EncodeMaxMint(receiver *types.Address) ([]byte, error) {
	data, err := maxMintFn.EncodeCall(receiver)
	if err != nil {
		return nil, fmt.Errorf("erc4626: encodeMaxMint: %w", err)
	}
	return data, nil
}

// DecodeMaxMint decodes the return data of maxMint.
func DecodeMaxMint(data []byte) (*big.Int, error) {
	out, err := maxMintFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("erc4626: decodeMaxMint: %w", err)
	}
	return out, nil
}

// EncodePreviewMint returns the calldata for previewMint(shares).
func EncodePreviewMint(shares *big.Int) ([]byte, error) {
	data, err := previewMintFn.EncodeCall(shares)
	if err != nil {
		return nil, fmt.Errorf("erc4626: encodePreviewMint: %w", err)
	}
	return data, nil
}

// DecodePreviewMint decodes the return data of previewMint.
func DecodePreviewMint(data []byte) (*big.Int, error) {
	out, err := previewMintFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("erc4626: decodePreviewMint: %w", err)
	}
	return out, nil
}

// EncodeMint returns the calldata for mint(shares, receiver).
func EncodeMint(shares *big.Int, receiver *types.Address) ([]byte, error) {
	data, err := mintFn.EncodeCall(shares, receiver)
	if err != nil {
		return nil, fmt.Errorf("erc4626: encodeMint: %w", err)
	}
	return data, nil
}

// DecodeMint decodes the return data of mint: the assets pulled.
func DecodeMint(data []byte) (*big.Int, error) {
	out, err := mintFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("erc4626: decodeMint: %w", err)
	}
	return out, nil
}

// EncodeMaxWithdraw returns the calldata for maxWithdraw(owner).
func EncodeMaxWithdraw(owner *types.Address) ([]byte, error) {
	data, err := maxWithdrawFn.EncodeCall(owner)
	if err != nil {
		return nil, fmt.Errorf("erc4626: encodeMaxWithdraw: %w", err)
	}
	return data, nil
}

// DecodeMaxWithdraw decodes the return data of maxWithdraw.
func DecodeMaxWithdraw(data []byte) (*big.Int, error) {
	out, err := maxWithdrawFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("erc4626: decodeMaxWithdraw: %w", err)
	}
	return out, nil
}

// EncodePreviewWithdraw returns the calldata for previewWithdraw(assets).
func EncodePreviewWithdraw(assets *big.Int) ([]byte, error) {
	data, err := previewWithdrawFn.EncodeCall(assets)
	if err != nil {
		return nil, fmt.Errorf("erc4626: encodePreviewWithdraw: %w", err)
	}
	return data, nil
}

// DecodePreviewWithdraw decodes the return data of previewWithdraw.
func DecodePreviewWithdraw(data []byte) (*big.Int, error) {
	out, err := previewWithdrawFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("erc4626: decodePreviewWithdraw: %w", err)
	}
	return out, nil
}

// EncodeWithdraw returns the calldata for withdraw(assets, receiver, owner).
func EncodeWithdraw(assets *big.Int, receiver, owner *types.Address) ([]byte, error) {
	data, err := withdrawFn.EncodeCall(assets, receiver, owner)
	if err != nil {
		return nil, fmt.Errorf("erc4626: encodeWithdraw: %w", err)
	}
	return data, nil
}

// DecodeWithdraw decodes the return data of withdraw: the shares burned.
func DecodeWithdraw(data []byte) (*big.Int, error) {
	out, err := withdrawFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("erc4626: decodeWithdraw: %w", err)
	}
	return out, nil
}

// EncodeMaxRedeem returns the calldata for maxRedeem(owner).
func EncodeMaxRedeem(owner *types.Address) ([]byte, error) {
	data, err := maxRedeemFn.EncodeCall(owner)
	if err != nil {
		return nil, fmt.Errorf("erc4626: encodeMaxRedeem: %w", err)
	}
	return data, nil
}

// DecodeMaxRedeem decodes the return data of maxRedeem.
func DecodeMaxRedeem(data []byte) (*big.Int, error) {
	out, err := maxRedeemFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("erc4626: decodeMaxRedeem: %w", err)
	}
	return out, nil
}

// EncodePreviewRedeem returns the calldata for previewRedeem(shares).
func EncodePreviewRedeem(shares *big.Int) ([]byte, error) {
	data, err := previewRedeemFn.EncodeCall(shares)
	if err != nil {
		return nil, fmt.Errorf("erc4626: encodePreviewRedeem: %w", err)
	}
	return data, nil
}

// DecodePreviewRedeem decodes the return data of previewRedeem.
func DecodePreviewRedeem(data []byte) (*big.Int, error) {
	out, err := previewRedeemFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("erc4626: decodePreviewRedeem: %w", err)
	}
	return out, nil
}

// EncodeRedeem returns the calldata for redeem(shares, receiver, owner).
func EncodeRedeem(shares *big.Int, receiver, owner *types.Address) ([]byte, error) {
	data, err := redeemFn.EncodeCall(shares, receiver, owner)
	if err != nil {
		return nil, fmt.Errorf("erc4626: encodeRedeem: %w", err)
	}
	return data, nil
}

// DecodeRedeem decodes the return data of redeem: the assets sent.
func DecodeRedeem(data []byte) (*big.Int, error) {
	out, err := redeemFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("erc4626: decodeRedeem: %w", err)
	}
	return out, nil
}

// MapRevertError maps a known OpenZeppelin ERC4626 or SafeERC20 custom error in err to its sentinel, then defers to erc20.MapRevertError for share and asset transfer errors.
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
	case errExceededMaxDeposit.Selector():
		return fmt.Errorf("%w: %w", ErrExceededMaxDeposit, err)
	case errExceededMaxMint.Selector():
		return fmt.Errorf("%w: %w", ErrExceededMaxMint, err)
	case errExceededMaxWithdraw.Selector():
		return fmt.Errorf("%w: %w", ErrExceededMaxWithdraw, err)
	case errExceededMaxRedeem.Selector():
		return fmt.Errorf("%w: %w", ErrExceededMaxRedeem, err)
	case errSafeERC20FailedOperation.Selector():
		return fmt.Errorf("%w: %w", ErrAssetTransferFailed, err)
	}

	mapped := erc20.MapRevertError(err)
	if errors.Is(mapped, erc20.ErrUnknown) {
		return fmt.Errorf("%w: %w", ErrUnknown, err)
	}
	return mapped
}
