package defaultreverseregistrar

import (
	"encoding/json"
	"errors"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip191"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc173"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

// Interface ids the DefaultReverseRegistrar reports through supportsInterface, besides ERC-165; it does not report ERC-173.
var (
	IDefaultReverseRegistrarID    = [4]byte{0x0c, 0x44, 0xfe, 0xda}
	IStandaloneReverseRegistrarID = [4]byte{0x4e, 0xc3, 0xbd, 0x23}
)

// MaxSignatureExpiry is how far past the current block timestamp a signature expiry may be, in seconds.
const MaxSignatureExpiry = 60 * 60

var (
	setNameFn                     = abi.NewFunction("setName", abi.NewTypes(abi.String), nil)
	setNameForAddrFn              = abi.NewFunction("setNameForAddr", abi.NewTypes(abi.Address, abi.String), nil)
	setNameForAddrWithSignatureFn = abi.NewFunction("setNameForAddrWithSignature", abi.NewTypes(abi.Address, abi.Uint256, abi.String, abi.Bytes), nil)
	nameForAddrFn                 = abi.NewFunction("nameForAddr", abi.NewTypes(abi.Address), abi.NewTypes(abi.String))
	controllersFn                 = abi.NewFunction("controllers", abi.NewTypes(abi.Address), abi.NewTypes(abi.Bool))
	setControllerFn               = abi.NewFunction("setController", abi.NewTypes(abi.Address, abi.Bool), nil)
	renounceOwnershipFn           = abi.NewFunction("renounceOwnership", nil, nil)

	errInvalidSignature       = abi.NewError("InvalidSignature", nil)
	errSignatureExpired       = abi.NewError("SignatureExpired", nil)
	errSignatureExpiryTooHigh = abi.NewError("SignatureExpiryTooHigh", nil)
)

// Events from IStandaloneReverseRegistrar and Controllable, for decoding logs via Event.Decode.
var (
	nameForAddrChangedEvent = abi.NewEvent("NameForAddrChanged", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
		{Type: abi.String},
	}, false)
	controllerChangedEvent = abi.NewEvent("ControllerChanged", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
		{Type: abi.Bool},
	}, false)
)

// Require reasons of Controllable and OpenZeppelin v4 Ownable, which the registrar reverts with as Error(string).
const (
	notControllerReason = "Controllable: Caller is not a controller"
	notOwnerReason      = "Ownable: caller is not the owner"
	zeroOwnerReason     = "Ownable: new owner is the zero address"
)

var (
	ErrInvalidSignature       = errors.New("invalid signature")
	ErrSignatureExpired       = errors.New("signature expired")
	ErrSignatureExpiryTooHigh = errors.New("signature expiry too high")
	ErrNotController          = errors.New("caller is not a controller")
	ErrUnknown                = errors.New("unknown revert")
)

// SetNameForAddrHash is the EIP-191 digest addr signs for setNameForAddrWithSignature on contract; ERC-1271 and ERC-6492 signers sign it too.
func SetNameForAddrHash(contract, addr *types.Address, signatureExpiry uint64, name string) (*types.Hash, error) {
	if contract == nil || addr == nil {
		return nil, errors.New("defaultreverseregistrar: setNameForAddrHash: contract or addr is nil")
	}
	packed := make([]byte, 0, 20+4+20+32+len(name))
	packed = append(packed, contract.Bytes()...)
	packed = append(packed, setNameForAddrWithSignatureFn.SelectorBytes()...)
	packed = append(packed, addr.Bytes()...)
	packed = append(packed, new(big.Int).SetUint64(signatureExpiry).FillBytes(make([]byte, 32))...)
	packed = append(packed, name...)
	return eip191.Hash(core.Keccak256(packed).Bytes()), nil
}

// EncodeSetName returns the calldata for setName(name), naming the caller.
func EncodeSetName(name string) ([]byte, error) {
	calldata, err := setNameFn.EncodeCall(name)
	if err != nil {
		return nil, fmt.Errorf("defaultreverseregistrar: encodeSetName: %w", err)
	}
	return calldata, nil
}

// EncodeSetNameForAddr returns the calldata for setNameForAddr(addr, name), a controller-only write.
func EncodeSetNameForAddr(addr *types.Address, name string) ([]byte, error) {
	calldata, err := setNameForAddrFn.EncodeCall(addr, name)
	if err != nil {
		return nil, fmt.Errorf("defaultreverseregistrar: encodeSetNameForAddr: %w", err)
	}
	return calldata, nil
}

// EncodeSetNameForAddrWithSignature returns the calldata for setNameForAddrWithSignature(addr, signatureExpiry, name, signature).
func EncodeSetNameForAddrWithSignature(addr *types.Address, signatureExpiry uint64, name string, signature []byte) ([]byte, error) {
	calldata, err := setNameForAddrWithSignatureFn.EncodeCall(addr, new(big.Int).SetUint64(signatureExpiry), name, signature)
	if err != nil {
		return nil, fmt.Errorf("defaultreverseregistrar: encodeSetNameForAddrWithSignature: %w", err)
	}
	return calldata, nil
}

// EncodeNameForAddr returns the calldata for nameForAddr(addr).
func EncodeNameForAddr(addr *types.Address) ([]byte, error) {
	calldata, err := nameForAddrFn.EncodeCall(addr)
	if err != nil {
		return nil, fmt.Errorf("defaultreverseregistrar: encodeNameForAddr: %w", err)
	}
	return calldata, nil
}

// DecodeNameForAddr decodes nameForAddr's string; an unnamed address yields "".
func DecodeNameForAddr(data []byte) (string, error) {
	v, err := nameForAddrFn.DecodeSingleReturn[string](data)
	if err != nil {
		return "", fmt.Errorf("defaultreverseregistrar: decodeNameForAddr: %w", err)
	}
	return v, nil
}

// EncodeControllers returns the calldata for controllers(controller).
func EncodeControllers(controller *types.Address) ([]byte, error) {
	calldata, err := controllersFn.EncodeCall(controller)
	if err != nil {
		return nil, fmt.Errorf("defaultreverseregistrar: encodeControllers: %w", err)
	}
	return calldata, nil
}

// DecodeControllers decodes controllers' bool.
func DecodeControllers(data []byte) (bool, error) {
	v, err := controllersFn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("defaultreverseregistrar: decodeControllers: %w", err)
	}
	return v, nil
}

// EncodeSetController returns the calldata for setController(controller, enabled), an owner-only write.
func EncodeSetController(controller *types.Address, enabled bool) ([]byte, error) {
	calldata, err := setControllerFn.EncodeCall(controller, enabled)
	if err != nil {
		return nil, fmt.Errorf("defaultreverseregistrar: encodeSetController: %w", err)
	}
	return calldata, nil
}

// EncodeRenounceOwnership returns the calldata for renounceOwnership(), which leaves the controller set frozen.
func EncodeRenounceOwnership() []byte {
	return renounceOwnershipFn.SelectorBytes()
}

// DecodeError maps DefaultReverseRegistrar revert data to its sentinel; Controllable and v4 Ownable reasons map to ErrNotController and the erc173 sentinels.
func DecodeError(data []byte) error {
	if len(data) < 4 {
		return fmt.Errorf("%w: 0x%x", ErrUnknown, data)
	}

	var sel abi.Selector
	copy(sel[:], data[:4])

	switch sel {
	case errInvalidSignature.Selector():
		return ErrInvalidSignature
	case errSignatureExpired.Selector():
		return ErrSignatureExpired
	case errSignatureExpiryTooHigh.Selector():
		return ErrSignatureExpiryTooHigh
	}

	reason, err := abi.DecodeRevert(data)
	if err != nil {
		return fmt.Errorf("%w: 0x%x", ErrUnknown, data)
	}
	switch reason {
	case notControllerReason:
		return ErrNotController
	case notOwnerReason:
		return erc173.ErrUnauthorizedAccount
	case zeroOwnerReason:
		return erc173.ErrInvalidOwner
	default:
		return fmt.Errorf("%w: %s", ErrUnknown, reason)
	}
}

// MapRevertError maps a revert in err to DecodeError's result, keeping err in the chain.
func MapRevertError(err error) error {
	rpcErr, ok := errors.AsType[*rpc.ResponseError](err)
	if ok && rpcErr == nil {
		return nil
	}
	if !ok || len(rpcErr.Data) == 0 {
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

	return fmt.Errorf("%w: %w", DecodeError(data), err)
}
