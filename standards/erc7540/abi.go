package erc7540

import (
	"encoding/json"
	"errors"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc7575"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

var (
	requestDepositFn          = abi.NewFunction("requestDeposit", abi.NewTypes(abi.Uint256, abi.Address, abi.Address), abi.NewTypes(abi.Uint256))
	pendingDepositRequestFn   = abi.NewFunction("pendingDepositRequest", abi.NewTypes(abi.Uint256, abi.Address), abi.NewTypes(abi.Uint256))
	claimableDepositRequestFn = abi.NewFunction("claimableDepositRequest", abi.NewTypes(abi.Uint256, abi.Address), abi.NewTypes(abi.Uint256))
	depositWithControllerFn   = abi.NewFunction("deposit", abi.NewTypes(abi.Uint256, abi.Address, abi.Address), abi.NewTypes(abi.Uint256))
	mintWithControllerFn      = abi.NewFunction("mint", abi.NewTypes(abi.Uint256, abi.Address, abi.Address), abi.NewTypes(abi.Uint256))
	requestRedeemFn           = abi.NewFunction("requestRedeem", abi.NewTypes(abi.Uint256, abi.Address, abi.Address), abi.NewTypes(abi.Uint256))
	pendingRedeemRequestFn    = abi.NewFunction("pendingRedeemRequest", abi.NewTypes(abi.Uint256, abi.Address), abi.NewTypes(abi.Uint256))
	claimableRedeemRequestFn  = abi.NewFunction("claimableRedeemRequest", abi.NewTypes(abi.Uint256, abi.Address), abi.NewTypes(abi.Uint256))
	setOperatorFn             = abi.NewFunction("setOperator", abi.NewTypes(abi.Address, abi.Bool), abi.NewTypes(abi.Bool))
	isOperatorFn              = abi.NewFunction("isOperator", abi.NewTypes(abi.Address, abi.Address), abi.NewTypes(abi.Bool))
)

// Events from IERC7540, for decoding logs via Event.Decode.
var (
	depositRequestEvent = abi.NewEvent("DepositRequest", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint256, Indexed: true},
		{Type: abi.Address},
		{Type: abi.Uint256},
	}, false)
	redeemRequestEvent = abi.NewEvent("RedeemRequest", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint256, Indexed: true},
		{Type: abi.Address},
		{Type: abi.Uint256},
	}, false)
	operatorSetEvent = abi.NewEvent("OperatorSet", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Bool},
	}, false)
)

// OperatorInterfaceID is the ERC-165 id every ERC-7540 vault reports: isOperator ^ setOperator.
var OperatorInterfaceID = [4]byte{0xe3, 0xbc, 0x4e, 0x65}

// DepositInterfaceID is the ERC-165 id of an asynchronous deposit vault: the deposit Request methods plus the controller deposit and mint.
var DepositInterfaceID = [4]byte{0xce, 0x3b, 0xbe, 0x50}

// RedeemInterfaceID is the ERC-165 id of an asynchronous redemption vault: the redeem Request methods.
var RedeemInterfaceID = [4]byte{0x62, 0x0e, 0xe8, 0xe4}

// OpenZeppelin ERC7540 custom errors, for decoding reverts.
var (
	errInvalidOperator               = abi.NewError("ERC7540InvalidOperator", abi.NewTypes(abi.Address, abi.Address))
	errInvalidSelfOperator           = abi.NewError("ERC7540InvalidSelfOperator", abi.NewTypes(abi.Address))
	errSyncDeposit                   = abi.NewError("ERC7540SyncDeposit", nil)
	errAsyncDeposit                  = abi.NewError("ERC7540AsyncDeposit", nil)
	errSyncRedeem                    = abi.NewError("ERC7540SyncRedeem", nil)
	errAsyncRedeem                   = abi.NewError("ERC7540AsyncRedeem", nil)
	errInsufficientAssets            = abi.NewError("ERC7540InsufficientAssets", nil)
	errDepositInsufficientPendingAss = abi.NewError("ERC7540DepositInsufficientPendingAssets", abi.NewTypes(abi.Uint256, abi.Uint256))
	errRedeemInsufficientPendingSh   = abi.NewError("ERC7540RedeemInsufficientPendingShares", abi.NewTypes(abi.Uint256, abi.Uint256))
)

// ErrInvalidOperator, etc. mirror OpenZeppelin ERC7540's custom errors, for errors.Is.
var (
	ErrInvalidOperator                 = errors.New("caller is not the controller or its operator")
	ErrInvalidSelfOperator             = errors.New("controller cannot set itself as operator")
	ErrSyncDeposit                     = errors.New("deposit is synchronous")
	ErrAsyncDeposit                    = errors.New("deposit is asynchronous")
	ErrSyncRedeem                      = errors.New("redeem is synchronous")
	ErrAsyncRedeem                     = errors.New("redeem is asynchronous")
	ErrInsufficientAssets              = errors.New("vault assets do not cover pending and claimable requests")
	ErrDepositInsufficientPendingAsset = errors.New("fulfilled assets exceed the pending deposit request")
	ErrRedeemInsufficientPendingShares = errors.New("fulfilled shares exceed the pending redeem request")
)

// EncodeRequestDeposit returns the calldata for requestDeposit(assets, controller, owner).
func EncodeRequestDeposit(assets *big.Int, controller, owner *types.Address) ([]byte, error) {
	data, err := requestDepositFn.EncodeCall(assets, controller, owner)
	if err != nil {
		return nil, fmt.Errorf("erc7540: encodeRequestDeposit: %w", err)
	}
	return data, nil
}

// DecodeRequestDeposit decodes the requestId requestDeposit returned.
func DecodeRequestDeposit(data []byte) (*big.Int, error) {
	out, err := requestDepositFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("erc7540: decodeRequestDeposit: %w", err)
	}
	return out, nil
}

// EncodePendingDepositRequest returns the calldata for pendingDepositRequest(requestId, controller).
func EncodePendingDepositRequest(requestID *big.Int, controller *types.Address) ([]byte, error) {
	data, err := pendingDepositRequestFn.EncodeCall(requestID, controller)
	if err != nil {
		return nil, fmt.Errorf("erc7540: encodePendingDepositRequest: %w", err)
	}
	return data, nil
}

// DecodePendingDepositRequest decodes the pending assets pendingDepositRequest returned.
func DecodePendingDepositRequest(data []byte) (*big.Int, error) {
	out, err := pendingDepositRequestFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("erc7540: decodePendingDepositRequest: %w", err)
	}
	return out, nil
}

// EncodeClaimableDepositRequest returns the calldata for claimableDepositRequest(requestId, controller).
func EncodeClaimableDepositRequest(requestID *big.Int, controller *types.Address) ([]byte, error) {
	data, err := claimableDepositRequestFn.EncodeCall(requestID, controller)
	if err != nil {
		return nil, fmt.Errorf("erc7540: encodeClaimableDepositRequest: %w", err)
	}
	return data, nil
}

// DecodeClaimableDepositRequest decodes the claimable assets claimableDepositRequest returned.
func DecodeClaimableDepositRequest(data []byte) (*big.Int, error) {
	out, err := claimableDepositRequestFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("erc7540: decodeClaimableDepositRequest: %w", err)
	}
	return out, nil
}

// EncodeDepositWithController returns the calldata for deposit(assets, receiver, controller), the ERC-7540 overload.
func EncodeDepositWithController(assets *big.Int, receiver, controller *types.Address) ([]byte, error) {
	data, err := depositWithControllerFn.EncodeCall(assets, receiver, controller)
	if err != nil {
		return nil, fmt.Errorf("erc7540: encodeDepositWithController: %w", err)
	}
	return data, nil
}

// DecodeDepositWithController decodes the shares deposit(assets, receiver, controller) returned.
func DecodeDepositWithController(data []byte) (*big.Int, error) {
	out, err := depositWithControllerFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("erc7540: decodeDepositWithController: %w", err)
	}
	return out, nil
}

// EncodeMintWithController returns the calldata for mint(shares, receiver, controller), the ERC-7540 overload.
func EncodeMintWithController(shares *big.Int, receiver, controller *types.Address) ([]byte, error) {
	data, err := mintWithControllerFn.EncodeCall(shares, receiver, controller)
	if err != nil {
		return nil, fmt.Errorf("erc7540: encodeMintWithController: %w", err)
	}
	return data, nil
}

// DecodeMintWithController decodes the assets mint(shares, receiver, controller) returned.
func DecodeMintWithController(data []byte) (*big.Int, error) {
	out, err := mintWithControllerFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("erc7540: decodeMintWithController: %w", err)
	}
	return out, nil
}

// EncodeRequestRedeem returns the calldata for requestRedeem(shares, controller, owner).
func EncodeRequestRedeem(shares *big.Int, controller, owner *types.Address) ([]byte, error) {
	data, err := requestRedeemFn.EncodeCall(shares, controller, owner)
	if err != nil {
		return nil, fmt.Errorf("erc7540: encodeRequestRedeem: %w", err)
	}
	return data, nil
}

// DecodeRequestRedeem decodes the requestId requestRedeem returned.
func DecodeRequestRedeem(data []byte) (*big.Int, error) {
	out, err := requestRedeemFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("erc7540: decodeRequestRedeem: %w", err)
	}
	return out, nil
}

// EncodePendingRedeemRequest returns the calldata for pendingRedeemRequest(requestId, controller).
func EncodePendingRedeemRequest(requestID *big.Int, controller *types.Address) ([]byte, error) {
	data, err := pendingRedeemRequestFn.EncodeCall(requestID, controller)
	if err != nil {
		return nil, fmt.Errorf("erc7540: encodePendingRedeemRequest: %w", err)
	}
	return data, nil
}

// DecodePendingRedeemRequest decodes the pending shares pendingRedeemRequest returned.
func DecodePendingRedeemRequest(data []byte) (*big.Int, error) {
	out, err := pendingRedeemRequestFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("erc7540: decodePendingRedeemRequest: %w", err)
	}
	return out, nil
}

// EncodeClaimableRedeemRequest returns the calldata for claimableRedeemRequest(requestId, controller).
func EncodeClaimableRedeemRequest(requestID *big.Int, controller *types.Address) ([]byte, error) {
	data, err := claimableRedeemRequestFn.EncodeCall(requestID, controller)
	if err != nil {
		return nil, fmt.Errorf("erc7540: encodeClaimableRedeemRequest: %w", err)
	}
	return data, nil
}

// DecodeClaimableRedeemRequest decodes the claimable shares claimableRedeemRequest returned.
func DecodeClaimableRedeemRequest(data []byte) (*big.Int, error) {
	out, err := claimableRedeemRequestFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("erc7540: decodeClaimableRedeemRequest: %w", err)
	}
	return out, nil
}

// EncodeSetOperator returns the calldata for setOperator(operator, approved).
func EncodeSetOperator(operator *types.Address, approved bool) ([]byte, error) {
	data, err := setOperatorFn.EncodeCall(operator, approved)
	if err != nil {
		return nil, fmt.Errorf("erc7540: encodeSetOperator: %w", err)
	}
	return data, nil
}

// DecodeSetOperator decodes the bool setOperator returned.
func DecodeSetOperator(data []byte) (bool, error) {
	out, err := setOperatorFn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("erc7540: decodeSetOperator: %w", err)
	}
	return out, nil
}

// EncodeIsOperator returns the calldata for isOperator(controller, operator).
func EncodeIsOperator(controller, operator *types.Address) ([]byte, error) {
	data, err := isOperatorFn.EncodeCall(controller, operator)
	if err != nil {
		return nil, fmt.Errorf("erc7540: encodeIsOperator: %w", err)
	}
	return data, nil
}

// DecodeIsOperator decodes the bool isOperator returned.
func DecodeIsOperator(data []byte) (bool, error) {
	out, err := isOperatorFn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("erc7540: decodeIsOperator: %w", err)
	}
	return out, nil
}

// MapRevertError maps OpenZeppelin ERC7540's custom errors to sentinels, falling through to erc7575.MapRevertError (ERC-4626, then ERC-20).
func MapRevertError(err error) error {
	if rpcErr, ok := errors.AsType[*rpc.ResponseError](err); ok && rpcErr == nil {
		return nil
	}

	var rpcErr *rpc.ResponseError
	if !errors.As(err, &rpcErr) || len(rpcErr.Data) == 0 {
		return erc7575.MapRevertError(err)
	}

	var hexData string
	if jsonErr := json.Unmarshal(rpcErr.Data, &hexData); jsonErr != nil {
		return erc7575.MapRevertError(err)
	}

	data, decErr := encoding.Hex.Decode(hexData)
	if decErr != nil || len(data) < 4 {
		return erc7575.MapRevertError(err)
	}

	var sel abi.Selector
	copy(sel[:], data[:4])

	switch sel {
	case errInvalidOperator.Selector():
		return fmt.Errorf("%w: %w", ErrInvalidOperator, err)
	case errInvalidSelfOperator.Selector():
		return fmt.Errorf("%w: %w", ErrInvalidSelfOperator, err)
	case errSyncDeposit.Selector():
		return fmt.Errorf("%w: %w", ErrSyncDeposit, err)
	case errAsyncDeposit.Selector():
		return fmt.Errorf("%w: %w", ErrAsyncDeposit, err)
	case errSyncRedeem.Selector():
		return fmt.Errorf("%w: %w", ErrSyncRedeem, err)
	case errAsyncRedeem.Selector():
		return fmt.Errorf("%w: %w", ErrAsyncRedeem, err)
	case errInsufficientAssets.Selector():
		return fmt.Errorf("%w: %w", ErrInsufficientAssets, err)
	case errDepositInsufficientPendingAss.Selector():
		return fmt.Errorf("%w: %w", ErrDepositInsufficientPendingAsset, err)
	case errRedeemInsufficientPendingSh.Selector():
		return fmt.Errorf("%w: %w", ErrRedeemInsufficientPendingShares, err)
	default:
		return erc7575.MapRevertError(err)
	}
}
