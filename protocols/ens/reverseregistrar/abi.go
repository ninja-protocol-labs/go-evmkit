package reverseregistrar

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc173"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

var (
	claimForAddrFn       = abi.NewFunction("claimForAddr", abi.NewTypes(abi.Address, abi.Address, abi.Address), abi.NewTypes(abi.Bytes32))
	setNameForAddrFn     = abi.NewFunction("setNameForAddr", abi.NewTypes(abi.Address, abi.Address, abi.Address, abi.String), abi.NewTypes(abi.Bytes32))
	setDefaultResolverFn = abi.NewFunction("setDefaultResolver", abi.NewTypes(abi.Address), nil)
	defaultResolverFn    = abi.NewFunction("defaultResolver", nil, abi.NewTypes(abi.Address))
	ensFn                = abi.NewFunction("ens", nil, abi.NewTypes(abi.Address))
	controllersFn        = abi.NewFunction("controllers", abi.NewTypes(abi.Address), abi.NewTypes(abi.Bool))
	setControllerFn      = abi.NewFunction("setController", abi.NewTypes(abi.Address, abi.Bool), nil)
	renounceOwnershipFn  = abi.NewFunction("renounceOwnership", nil, nil)
)

// Events of ReverseRegistrar and Controllable, for decoding logs via Event.Decode.
var (
	reverseClaimedEvent = abi.NewEvent("ReverseClaimed", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
		{Type: abi.Bytes32, Indexed: true},
	}, false)
	defaultResolverChangedEvent = abi.NewEvent("DefaultResolverChanged", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
	}, false)
	controllerChangedEvent = abi.NewEvent("ControllerChanged", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
		{Type: abi.Bool},
	}, false)
)

// Require reasons of ReverseRegistrar and OpenZeppelin v4 Ownable, which the registrar reverts with as Error(string).
const (
	unauthorisedReason = "ReverseRegistrar: Caller is not a controller or authorised by address or the address itself"
	zeroResolverReason = "ReverseRegistrar: Resolver address must not be 0"
	notOwnerReason     = "Ownable: caller is not the owner"
	zeroOwnerReason    = "Ownable: new owner is the zero address"
)

// ErrUnauthorised is only reported for a contract addr, because for an addr without code the registrar's Ownable probe reverts with empty data.
var (
	ErrUnauthorised = errors.New("caller is not a controller or authorised by address")
	ErrZeroResolver = errors.New("resolver address must not be 0")
	ErrUnknown      = errors.New("unknown revert")
)

// EncodeClaimForAddr returns the calldata for claimForAddr(addr, owner, resolver).
func EncodeClaimForAddr(addr, owner, resolver *types.Address) ([]byte, error) {
	calldata, err := claimForAddrFn.EncodeCall(addr, owner, resolver)
	if err != nil {
		return nil, fmt.Errorf("reverseregistrar: encodeClaimForAddr: %w", err)
	}
	return calldata, nil
}

// EncodeSetNameForAddr returns the calldata for setNameForAddr(addr, owner, resolver, name).
func EncodeSetNameForAddr(addr, owner, resolver *types.Address, name string) ([]byte, error) {
	calldata, err := setNameForAddrFn.EncodeCall(addr, owner, resolver, name)
	if err != nil {
		return nil, fmt.Errorf("reverseregistrar: encodeSetNameForAddr: %w", err)
	}
	return calldata, nil
}

// EncodeSetDefaultResolver returns the calldata for setDefaultResolver(resolver), an owner-only write.
func EncodeSetDefaultResolver(resolver *types.Address) ([]byte, error) {
	calldata, err := setDefaultResolverFn.EncodeCall(resolver)
	if err != nil {
		return nil, fmt.Errorf("reverseregistrar: encodeSetDefaultResolver: %w", err)
	}
	return calldata, nil
}

// EncodeDefaultResolver returns the calldata for defaultResolver().
func EncodeDefaultResolver() []byte {
	return defaultResolverFn.SelectorBytes()
}

// EncodeENS returns the calldata for ens().
func EncodeENS() []byte {
	return ensFn.SelectorBytes()
}

// DecodeAddress decodes the address returned by defaultResolver or ens.
func DecodeAddress(data []byte) (*types.Address, error) {
	v, err := ensFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("reverseregistrar: decodeAddress: %w", err)
	}
	return v, nil
}

// EncodeControllers returns the calldata for controllers(controller).
func EncodeControllers(controller *types.Address) ([]byte, error) {
	calldata, err := controllersFn.EncodeCall(controller)
	if err != nil {
		return nil, fmt.Errorf("reverseregistrar: encodeControllers: %w", err)
	}
	return calldata, nil
}

// DecodeControllers decodes controllers' bool.
func DecodeControllers(data []byte) (bool, error) {
	v, err := controllersFn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("reverseregistrar: decodeControllers: %w", err)
	}
	return v, nil
}

// EncodeSetController returns the calldata for setController(controller, enabled), an owner-only write.
func EncodeSetController(controller *types.Address, enabled bool) ([]byte, error) {
	calldata, err := setControllerFn.EncodeCall(controller, enabled)
	if err != nil {
		return nil, fmt.Errorf("reverseregistrar: encodeSetController: %w", err)
	}
	return calldata, nil
}

// EncodeRenounceOwnership returns the calldata for renounceOwnership().
func EncodeRenounceOwnership() []byte {
	return renounceOwnershipFn.SelectorBytes()
}

// DecodeError maps ReverseRegistrar revert data to its sentinel and v4 Ownable reasons to the erc173 sentinels.
func DecodeError(data []byte) error {
	reason, err := abi.DecodeRevert(data)
	if err != nil {
		return fmt.Errorf("%w: 0x%x", ErrUnknown, data)
	}
	switch reason {
	case unauthorisedReason:
		return ErrUnauthorised
	case zeroResolverReason:
		return ErrZeroResolver
	case notOwnerReason:
		return erc173.ErrUnauthorizedAccount
	case zeroOwnerReason:
		return erc173.ErrInvalidOwner
	default:
		return fmt.Errorf("%w: %s", ErrUnknown, reason)
	}
}

// MapRevertError maps a revert in err to DecodeError's result, keeping err in the chain and leaving empty revert data as is.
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
