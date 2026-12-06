package userregistry

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/protocols/ens/permissionedregistry"
	"github.com/ninja-protocol-labs/go-evmkit/protocols/ens/permissionedresolver"
	"github.com/ninja-protocol-labs/go-evmkit/protocols/ens/verifiablefactory"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc1967"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

// Interface IDs a UserRegistry reports on top of PermissionedRegistry's.
var (
	IEACGrantInitializableID = [4]byte{0x37, 0xcb, 0x53, 0xa8}
	IProxyAuthorizationID    = [4]byte{0xf4, 0x1a, 0x14, 0x3d}
	UUPSUpgradeableID        = [4]byte{0xb0, 0xf3, 0xd3, 0x67}
)

var (
	initializeFn  = abi.NewFunction("initialize", abi.NewTypes(abi.Slice(abi.Tuple(abi.Address, abi.Uint256))), nil)
	uriRendererFn = abi.NewFunction("URI_RENDERER", nil, abi.NewTypes(abi.Address))
	upgradeSetFn  = abi.NewFunction("UPGRADE_SET", nil, abi.NewTypes(abi.Address))

	errUpgradeTargetNotApproved = abi.NewError("UpgradeTargetNotApproved", abi.NewTypes(abi.Address))
	errNestedUpgradeNotAllowed  = abi.NewError("NestedUpgradeNotAllowed", nil)
	errInvalidOwner             = abi.NewError("InvalidOwner", nil)
	errInvalidInitialization    = abi.NewError("InvalidInitialization", nil)
	errNotInitializing          = abi.NewError("NotInitializing", nil)
)

var (
	ErrUnknown                  = permissionedregistry.ErrUnknown
	ErrUpgradeTargetNotApproved = errors.New("upgrade target not approved")
	ErrNestedUpgradeNotAllowed  = errors.New("nested upgrade not allowed")
	ErrInvalidOwner             = errors.New("initialize grants no roles")
	ErrInvalidInitialization    = errors.New("invalid initialization")
	ErrNotInitializing          = errors.New("not initializing")
)

// EncodeInitialize returns the calldata for initialize(grants), also the deployProxy data for a new UserRegistry.
func EncodeInitialize(grants []permissionedresolver.Grant) ([]byte, error) {
	tuples := make([]any, len(grants))
	for i, grant := range grants {
		tuples[i] = []any{grant.Account, grant.RoleBitmap}
	}
	calldata, err := initializeFn.EncodeCall(tuples)
	if err != nil {
		return nil, fmt.Errorf("userregistry: encodeInitialize: %w", err)
	}
	return calldata, nil
}

// EncodeURIRenderer returns the calldata for URI_RENDERER().
func EncodeURIRenderer() []byte {
	return uriRendererFn.SelectorBytes()
}

// EncodeUpgradeSet returns the calldata for UPGRADE_SET().
func EncodeUpgradeSet() []byte {
	return upgradeSetFn.SelectorBytes()
}

// DecodeAddress decodes the single address of URI_RENDERER and UPGRADE_SET.
func DecodeAddress(data []byte) (*types.Address, error) {
	addr, err := uriRendererFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("userregistry: decodeAddress: %w", err)
	}
	return addr, nil
}

// DecodeError maps UserRegistry and Initializable errors, then verifiable proxy errors, then defers to permissionedregistry.DecodeError.
func DecodeError(data []byte) error {
	if len(data) < 4 {
		return permissionedregistry.DecodeError(data)
	}

	var sel abi.Selector
	copy(sel[:], data[:4])

	switch sel {
	case errUpgradeTargetNotApproved.Selector():
		vals, err := errUpgradeTargetNotApproved.Decode(data)
		if err != nil {
			return ErrUpgradeTargetNotApproved
		}
		implementation, ok := vals[0].(*types.Address)
		if !ok {
			return ErrUpgradeTargetNotApproved
		}
		return NewUpgradeTargetNotApprovedError(implementation)
	case errNestedUpgradeNotAllowed.Selector():
		return ErrNestedUpgradeNotAllowed
	case errInvalidOwner.Selector():
		return ErrInvalidOwner
	case errInvalidInitialization.Selector():
		return ErrInvalidInitialization
	case errNotInitializing.Selector():
		return ErrNotInitializing
	}

	if proxyErr := verifiablefactory.DecodeError(data); !errors.Is(proxyErr, verifiablefactory.ErrUnknown) {
		return proxyErr
	}
	return permissionedregistry.DecodeError(data)
}

// MapRevertError decodes a revert with DecodeError, falling back to the EAC/ERC-1155 and ERC-1967 mappers; a transport failure is returned unchanged.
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

	decoded := DecodeError(data)
	if errors.Is(decoded, ErrUnknown) {
		if mapped := permissionedregistry.MapRevertError(err); !errors.Is(mapped, permissionedregistry.ErrUnknown) {
			return mapped
		}
		if mapped := erc1967.MapRevertError(err); !errors.Is(mapped, erc1967.ErrUnknown) {
			return mapped
		}
	}
	return fmt.Errorf("%w: %w", decoded, err)
}
