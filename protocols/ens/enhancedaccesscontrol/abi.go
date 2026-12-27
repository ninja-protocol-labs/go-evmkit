package enhancedaccesscontrol

import (
	"bytes"
	"errors"
	"fmt"
	"math/big"
	"slices"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
)

// IEnhancedAccessControlID is the IEnhancedAccessControl interface id.
var IEnhancedAccessControlID = erc165.InterfaceID{0x01, 0x32, 0xe4, 0x3d}

// MaxNybble is the last role nybble: 0-31 are roles, 32-63 their admin roles.
const MaxNybble = 63

// RoleBitmap sets bit 0 of each nybble, rejecting a nybble past MaxNybble before touching the bitmap.
func RoleBitmap(nybbles ...uint) (*big.Int, error) {
	bitmap := new(big.Int)
	for _, nybble := range nybbles {
		if nybble > MaxNybble {
			return nil, fmt.Errorf("enhancedaccesscontrol: roleBitmap: nybble %d is past %d", nybble, MaxNybble)
		}
		bitmap.SetBit(bitmap, int(4*nybble), 1)
	}
	return bitmap, nil
}

// AllRoles returns a fresh EACBaseRolesLib.ALL_ROLES (0x1111…1111): bit 0 of all 64 nybbles, every role and admin role.
func AllRoles() *big.Int {
	return new(big.Int).SetBytes(bytes.Repeat([]byte{0x11}, 32))
}

// AdminRoles returns a fresh EACBaseRolesLib.ADMIN_ROLES (0x1111…0000): bit 0 of the upper 32 nybbles, every admin role.
func AdminRoles() *big.Int {
	return new(big.Int).SetBytes(slices.Concat(bytes.Repeat([]byte{0x11}, 16), make([]byte, 16)))
}

// MustRoleBitmap is RoleBitmap for constant nybbles and panics past MaxNybble.
func MustRoleBitmap(nybbles ...uint) *big.Int {
	bitmap, err := RoleBitmap(nybbles...)
	if err != nil {
		panic(err.Error())
	}
	return bitmap
}

var (
	grantRolesFn       = abi.NewFunction("grantRoles", abi.NewTypes(abi.Uint256, abi.Uint256, abi.Address), abi.NewTypes(abi.Bool))
	grantRootRolesFn   = abi.NewFunction("grantRootRoles", abi.NewTypes(abi.Uint256, abi.Address), abi.NewTypes(abi.Bool))
	revokeRolesFn      = abi.NewFunction("revokeRoles", abi.NewTypes(abi.Uint256, abi.Uint256, abi.Address), abi.NewTypes(abi.Bool))
	revokeRootRolesFn  = abi.NewFunction("revokeRootRoles", abi.NewTypes(abi.Uint256, abi.Address), abi.NewTypes(abi.Bool))
	rootResourceFn     = abi.NewFunction("ROOT_RESOURCE", nil, abi.NewTypes(abi.Uint256))
	rolesFn            = abi.NewFunction("roles", abi.NewTypes(abi.Uint256, abi.Address), abi.NewTypes(abi.Uint256))
	roleCountFn        = abi.NewFunction("roleCount", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Uint256))
	hasRootRolesFn     = abi.NewFunction("hasRootRoles", abi.NewTypes(abi.Uint256, abi.Address), abi.NewTypes(abi.Bool))
	hasRolesFn         = abi.NewFunction("hasRoles", abi.NewTypes(abi.Uint256, abi.Uint256, abi.Address), abi.NewTypes(abi.Bool))
	getAssigneeCountFn = abi.NewFunction("getAssigneeCount", abi.NewTypes(abi.Uint256, abi.Uint256), abi.NewTypes(abi.Uint256, abi.Uint256))
	hasAssigneesFn     = abi.NewFunction("hasAssignees", abi.NewTypes(abi.Uint256, abi.Uint256), abi.NewTypes(abi.Bool))
	isOnlyAssigneeFn   = abi.NewFunction("isOnlyAssignee", abi.NewTypes(abi.Uint256, abi.Uint256, abi.Address), abi.NewTypes(abi.Bool))

	errUnauthorizedAccountRoles = abi.NewError("EACUnauthorizedAccountRoles", abi.NewTypes(abi.Uint256, abi.Uint256, abi.Address))
	errCannotGrantRoles         = abi.NewError("EACCannotGrantRoles", abi.NewTypes(abi.Uint256, abi.Uint256, abi.Address))
	errCannotRevokeRoles        = abi.NewError("EACCannotRevokeRoles", abi.NewTypes(abi.Uint256, abi.Uint256, abi.Address))
	errRootResourceNotAllowed   = abi.NewError("EACRootResourceNotAllowed", nil)
	errMaxAssignees             = abi.NewError("EACMaxAssignees", abi.NewTypes(abi.Uint256, abi.Uint256))
	errMinAssignees             = abi.NewError("EACMinAssignees", abi.NewTypes(abi.Uint256, abi.Uint256))
	errInvalidRoleBitmap        = abi.NewError("EACInvalidRoleBitmap", abi.NewTypes(abi.Uint256))
	errInvalidAccount           = abi.NewError("EACInvalidAccount", nil)
)

// rolesChangedEvent is IEnhancedAccessControl's EACRolesChanged, for decoding logs via Event.Decode.
var rolesChangedEvent = abi.NewEvent("EACRolesChanged", []abi.EventParam{
	{Type: abi.Uint256, Indexed: true},
	{Type: abi.Address, Indexed: true},
	{Type: abi.Uint256},
	{Type: abi.Uint256},
}, false)

var (
	ErrUnauthorizedAccountRoles = errors.New("unauthorized account roles")
	ErrCannotGrantRoles         = errors.New("cannot grant roles")
	ErrCannotRevokeRoles        = errors.New("cannot revoke roles")
	ErrRootResourceNotAllowed   = errors.New("root resource not allowed")
	ErrMaxAssignees             = errors.New("max assignees")
	ErrMinAssignees             = errors.New("min assignees")
	ErrInvalidRoleBitmap        = errors.New("invalid role bitmap")
	ErrInvalidAccount           = errors.New("invalid account")
	ErrUnknown                  = errors.New("unknown revert")
)

// EncodeGrantRoles returns the calldata for grantRoles(resource, roleBitmap, account).
func EncodeGrantRoles(resource, roleBitmap *big.Int, account *types.Address) ([]byte, error) {
	calldata, err := grantRolesFn.EncodeCall(resource, roleBitmap, account)
	if err != nil {
		return nil, fmt.Errorf("enhancedaccesscontrol: encodeGrantRoles: %w", err)
	}
	return calldata, nil
}

// EncodeGrantRootRoles returns the calldata for grantRootRoles(roleBitmap, account).
func EncodeGrantRootRoles(roleBitmap *big.Int, account *types.Address) ([]byte, error) {
	calldata, err := grantRootRolesFn.EncodeCall(roleBitmap, account)
	if err != nil {
		return nil, fmt.Errorf("enhancedaccesscontrol: encodeGrantRootRoles: %w", err)
	}
	return calldata, nil
}

// EncodeRevokeRoles returns the calldata for revokeRoles(resource, roleBitmap, account).
func EncodeRevokeRoles(resource, roleBitmap *big.Int, account *types.Address) ([]byte, error) {
	calldata, err := revokeRolesFn.EncodeCall(resource, roleBitmap, account)
	if err != nil {
		return nil, fmt.Errorf("enhancedaccesscontrol: encodeRevokeRoles: %w", err)
	}
	return calldata, nil
}

// EncodeRevokeRootRoles returns the calldata for revokeRootRoles(roleBitmap, account).
func EncodeRevokeRootRoles(roleBitmap *big.Int, account *types.Address) ([]byte, error) {
	calldata, err := revokeRootRolesFn.EncodeCall(roleBitmap, account)
	if err != nil {
		return nil, fmt.Errorf("enhancedaccesscontrol: encodeRevokeRootRoles: %w", err)
	}
	return calldata, nil
}

// EncodeRootResource returns the calldata for ROOT_RESOURCE().
func EncodeRootResource() []byte {
	return rootResourceFn.SelectorBytes()
}

// EncodeRoles returns the calldata for roles(resource, account).
func EncodeRoles(resource *big.Int, account *types.Address) ([]byte, error) {
	calldata, err := rolesFn.EncodeCall(resource, account)
	if err != nil {
		return nil, fmt.Errorf("enhancedaccesscontrol: encodeRoles: %w", err)
	}
	return calldata, nil
}

// EncodeRoleCount returns the calldata for roleCount(resource).
func EncodeRoleCount(resource *big.Int) ([]byte, error) {
	calldata, err := roleCountFn.EncodeCall(resource)
	if err != nil {
		return nil, fmt.Errorf("enhancedaccesscontrol: encodeRoleCount: %w", err)
	}
	return calldata, nil
}

// DecodeUint256 decodes the single uint256 of ROOT_RESOURCE, roles and roleCount.
func DecodeUint256(data []byte) (*big.Int, error) {
	v, err := rolesFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("enhancedaccesscontrol: decodeUint256: %w", err)
	}
	return v, nil
}

// EncodeHasRootRoles returns the calldata for hasRootRoles(roleBitmap, account).
func EncodeHasRootRoles(roleBitmap *big.Int, account *types.Address) ([]byte, error) {
	calldata, err := hasRootRolesFn.EncodeCall(roleBitmap, account)
	if err != nil {
		return nil, fmt.Errorf("enhancedaccesscontrol: encodeHasRootRoles: %w", err)
	}
	return calldata, nil
}

// EncodeHasRoles returns the calldata for hasRoles(resource, roleBitmap, account).
func EncodeHasRoles(resource, roleBitmap *big.Int, account *types.Address) ([]byte, error) {
	calldata, err := hasRolesFn.EncodeCall(resource, roleBitmap, account)
	if err != nil {
		return nil, fmt.Errorf("enhancedaccesscontrol: encodeHasRoles: %w", err)
	}
	return calldata, nil
}

// EncodeGetAssigneeCount returns the calldata for getAssigneeCount(resource, roleBitmap).
func EncodeGetAssigneeCount(resource, roleBitmap *big.Int) ([]byte, error) {
	calldata, err := getAssigneeCountFn.EncodeCall(resource, roleBitmap)
	if err != nil {
		return nil, fmt.Errorf("enhancedaccesscontrol: encodeGetAssigneeCount: %w", err)
	}
	return calldata, nil
}

// DecodeGetAssigneeCount decodes getAssigneeCount's (counts, mask).
func DecodeGetAssigneeCount(data []byte) (*AssigneeCount, error) {
	vals, err := getAssigneeCountFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("enhancedaccesscontrol: decodeGetAssigneeCount: %w", err)
	}
	counts, ok := vals[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("enhancedaccesscontrol: decodeGetAssigneeCount: unexpected decoded type for counts: %T", vals[0])
	}
	mask, ok := vals[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("enhancedaccesscontrol: decodeGetAssigneeCount: unexpected decoded type for mask: %T", vals[1])
	}
	return NewAssigneeCount(counts, mask), nil
}

// EncodeHasAssignees returns the calldata for hasAssignees(resource, roleBitmap).
func EncodeHasAssignees(resource, roleBitmap *big.Int) ([]byte, error) {
	calldata, err := hasAssigneesFn.EncodeCall(resource, roleBitmap)
	if err != nil {
		return nil, fmt.Errorf("enhancedaccesscontrol: encodeHasAssignees: %w", err)
	}
	return calldata, nil
}

// EncodeIsOnlyAssignee returns the calldata for isOnlyAssignee(resource, roleBitmap, account).
func EncodeIsOnlyAssignee(resource, roleBitmap *big.Int, account *types.Address) ([]byte, error) {
	calldata, err := isOnlyAssigneeFn.EncodeCall(resource, roleBitmap, account)
	if err != nil {
		return nil, fmt.Errorf("enhancedaccesscontrol: encodeIsOnlyAssignee: %w", err)
	}
	return calldata, nil
}

// DecodeBool decodes the single bool of the has*, isOnlyAssignee, grant* and revoke* calls.
func DecodeBool(data []byte) (bool, error) {
	v, err := hasRolesFn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("enhancedaccesscontrol: decodeBool: %w", err)
	}
	return v, nil
}

// DecodeError maps EnhancedAccessControl revert data to its sentinel or typed error, and Error(string) keeps its reason.
func DecodeError(data []byte) error {
	if len(data) < 4 {
		return fmt.Errorf("%w: %s", ErrUnknown, abi.TruncateRevertData(data))
	}

	sel := abi.Selector(data[:4])

	switch sel {
	case errRootResourceNotAllowed.Selector():
		return ErrRootResourceNotAllowed
	case errInvalidAccount.Selector():
		return ErrInvalidAccount
	case errUnauthorizedAccountRoles.Selector(), errCannotGrantRoles.Selector(), errCannotRevokeRoles.Selector():
		sentinel := ErrUnauthorizedAccountRoles
		decoder := errUnauthorizedAccountRoles
		if sel.Equal(errCannotGrantRoles.Selector()) {
			sentinel, decoder = ErrCannotGrantRoles, errCannotGrantRoles
		} else if sel.Equal(errCannotRevokeRoles.Selector()) {
			sentinel, decoder = ErrCannotRevokeRoles, errCannotRevokeRoles
		}
		vals, err := decoder.Decode(data)
		if err != nil {
			return sentinel
		}
		resource, ok := vals[0].(*big.Int)
		if !ok {
			return sentinel
		}
		roleBitmap, ok := vals[1].(*big.Int)
		if !ok {
			return sentinel
		}
		account, ok := vals[2].(*types.Address)
		if !ok {
			return sentinel
		}
		return NewAccountRolesError(sentinel, resource, roleBitmap, account)
	case errMaxAssignees.Selector(), errMinAssignees.Selector():
		sentinel, decoder := ErrMaxAssignees, errMaxAssignees
		if sel.Equal(errMinAssignees.Selector()) {
			sentinel, decoder = ErrMinAssignees, errMinAssignees
		}
		vals, err := decoder.Decode(data)
		if err != nil {
			return sentinel
		}
		resource, ok := vals[0].(*big.Int)
		if !ok {
			return sentinel
		}
		roleBitmap, ok := vals[1].(*big.Int)
		if !ok {
			return sentinel
		}
		return NewAssigneesError(sentinel, resource, roleBitmap)
	case errInvalidRoleBitmap.Selector():
		vals, err := errInvalidRoleBitmap.Decode(data)
		if err != nil {
			return ErrInvalidRoleBitmap
		}
		roleBitmap, ok := vals[0].(*big.Int)
		if !ok {
			return ErrInvalidRoleBitmap
		}
		return NewInvalidRoleBitmapError(roleBitmap)
	}

	if reason, err := abi.DecodeRevert(data); err == nil {
		return fmt.Errorf("%w: %s", ErrUnknown, abi.TruncateRevertReason(reason))
	}
	return fmt.Errorf("%w: %s", ErrUnknown, abi.TruncateRevertData(data))
}

// MapRevertError maps a revert in err to DecodeError's result, keeping err in the chain.
func MapRevertError(err error) error {
	rpcErr, ok := errors.AsType[*rpc.ResponseError](err)
	if ok && rpcErr == nil {
		return nil
	}

	data, ok := rpcErr.RevertData()
	if !ok {
		return err
	}

	return fmt.Errorf("%w: %w", DecodeError(data), err)
}
