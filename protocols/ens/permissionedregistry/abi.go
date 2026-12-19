package permissionedregistry

import (
	"encoding/json"
	"errors"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/protocols/ens/enhancedaccesscontrol"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc1155"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

// Interface ids the deployed PermissionedRegistry reports through supportsInterface, besides ERC-165, ERC-1155 and IEnhancedAccessControl.
var (
	IRegistryID             = [4]byte{0x51, 0xf6, 0x7f, 0x40}
	IPermissionedRegistryID = [4]byte{0xc1, 0x8b, 0xd5, 0x55}
	IStandardRegistryID     = [4]byte{0xb8, 0x44, 0xab, 0x6c}
	IUnsafeTransferableID   = [4]byte{0x35, 0xae, 0xe9, 0x16}
	IContractNamerID        = [4]byte{0x6f, 0x3f, 0xf7, 0x26}
	ITokenizedRegistryID    = [4]byte{0x91, 0xb3, 0xc0, 0x37}
	ITemporalRegistryID     = [4]byte{0x6f, 0x53, 0x7c, 0x72}
	IOwnedRegistryID        = [4]byte{0x63, 0x56, 0x0a, 0x8e}
	IERC1155SingletonID     = [4]byte{0x63, 0x52, 0x21, 0x1e}
	IERC1155MetadataURIID   = [4]byte{0x0e, 0x89, 0x34, 0x1c}
)

// RegistryRolesLib nybbles for enhancedaccesscontrol.RoleBitmap, where admin roles sit 32 nybbles above their role.
const (
	RoleRegistrar        uint = 0
	RoleRegisterReserved uint = 1
	RoleSetParent        uint = 2
	RoleUnregister       uint = 3
	RoleRenew            uint = 4
	RoleSetSubregistry   uint = 5
	RoleSetResolver      uint = 6
	RoleWasReserved      uint = 8
	RoleSetURI           uint = 9
	RoleCanName          uint = 30
	RoleUpgrade          uint = 31

	RoleRegistrarAdmin        uint = 32
	RoleRegisterReservedAdmin uint = 33
	RoleSetParentAdmin        uint = 34
	RoleUnregisterAdmin       uint = 35
	RoleRenewAdmin            uint = 36
	RoleSetSubregistryAdmin   uint = 37
	RoleSetResolverAdmin      uint = 38
	RoleCanTransferAdmin      uint = 39
	RoleSetURIAdmin           uint = 41
	RoleCanNameAdmin          uint = 62
	RoleUpgradeAdmin          uint = 63
)

var (
	getSubregistryFn      = abi.NewFunction("getSubregistry", abi.NewTypes(abi.String), abi.NewTypes(abi.Address))
	getResolverFn         = abi.NewFunction("getResolver", abi.NewTypes(abi.String), abi.NewTypes(abi.Address))
	getParentFn           = abi.NewFunction("getParent", nil, abi.NewTypes(abi.Address, abi.String))
	findExpiryFn          = abi.NewFunction("findExpiry", abi.NewTypes(abi.String), abi.NewTypes(abi.Uint64))
	findOwnerFn           = abi.NewFunction("findOwner", abi.NewTypes(abi.String), abi.NewTypes(abi.Address))
	findTokenIDFn         = abi.NewFunction("findTokenId", abi.NewTypes(abi.String), abi.NewTypes(abi.Uint256))
	getExpiryFn           = abi.NewFunction("getExpiry", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Uint64))
	getResourceFn         = abi.NewFunction("getResource", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Uint256))
	getTokenIDFn          = abi.NewFunction("getTokenId", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Uint256))
	getOwnerFn            = abi.NewFunction("getOwner", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Address))
	getStatusFn           = abi.NewFunction("getStatus", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Uint8))
	getStateFn            = abi.NewFunction("getState", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Tuple(abi.Uint8, abi.Uint64, abi.Address, abi.Uint256, abi.Uint256)))
	latestOwnerOfFn       = abi.NewFunction("latestOwnerOf", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Address))
	ownerOfFn             = abi.NewFunction("ownerOf", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Address))
	getURIFn              = abi.NewFunction("getURI", nil, abi.NewTypes(abi.String, abi.Address))
	isEmancipatedFn       = abi.NewFunction("isEmancipated", nil, abi.NewTypes(abi.Bool))
	isContractNamerFn     = abi.NewFunction("isContractNamer", abi.NewTypes(abi.Address), abi.NewTypes(abi.Bool))
	labelStoreFn          = abi.NewFunction("LABEL_STORE", nil, abi.NewTypes(abi.Address))
	registerFn            = abi.NewFunction("register", abi.NewTypes(abi.String, abi.Address, abi.Address, abi.Address, abi.Uint256, abi.Uint64), abi.NewTypes(abi.Uint256))
	renewFn               = abi.NewFunction("renew", abi.NewTypes(abi.Uint256, abi.Uint64), nil)
	unregisterFn          = abi.NewFunction("unregister", abi.NewTypes(abi.Uint256), nil)
	setSubregistryFn      = abi.NewFunction("setSubregistry", abi.NewTypes(abi.Uint256, abi.Address), nil)
	setResolverFn         = abi.NewFunction("setResolver", abi.NewTypes(abi.Uint256, abi.Address), nil)
	setParentFn           = abi.NewFunction("setParent", abi.NewTypes(abi.Address, abi.String), nil)
	setURIFn              = abi.NewFunction("setURI", abi.NewTypes(abi.String, abi.Address), nil)
	unsafeTransferFn      = abi.NewFunction("unsafeTransfer", abi.NewTypes(abi.Address, abi.Uint256, abi.Bytes), nil)
	unsafeBatchTransferFn = abi.NewFunction("unsafeBatchTransfer", abi.NewTypes(abi.Address, abi.Slice(abi.Uint256), abi.Bytes), nil)

	errLabelAlreadyRegistered                   = abi.NewError("LabelAlreadyRegistered", abi.NewTypes(abi.String))
	errLabelExpired                             = abi.NewError("LabelExpired", abi.NewTypes(abi.Uint256))
	errCannotReduceExpiry                       = abi.NewError("CannotReduceExpiry", abi.NewTypes(abi.Uint64, abi.Uint64))
	errCannotSetPastExpiry                      = abi.NewError("CannotSetPastExpiry", abi.NewTypes(abi.Uint64))
	errLabelAlreadyReserved                     = abi.NewError("LabelAlreadyReserved", abi.NewTypes(abi.String))
	errTransferDisallowed                       = abi.NewError("TransferDisallowed", abi.NewTypes(abi.Uint256, abi.Address))
	errTransferUnsafeUntilRegistryIsEmancipated = abi.NewError("TransferUnsafeUntilRegistryIsEmancipated", nil)
	errTransferUnsafeWithMultipleAssignees      = abi.NewError("TransferUnsafeWithMultipleAssignees", abi.NewTypes(abi.Uint256, abi.Address))
	errLabelIsEmpty                             = abi.NewError("LabelIsEmpty", nil)
	errLabelIsTooLong                           = abi.NewError("LabelIsTooLong", abi.NewTypes(abi.String))
)

// Events from IRegistryEvents and IPermissionedRegistry, for decoding logs via Event.Decode.
var (
	registryCreatedEvent = abi.NewEvent("RegistryCreated", nil, false)
	labelRegisteredEvent = abi.NewEvent("LabelRegistered", []abi.EventParam{
		{Type: abi.Uint256, Indexed: true},
		{Type: abi.Bytes32, Indexed: true},
		{Type: abi.String},
		{Type: abi.Address},
		{Type: abi.Uint64},
		{Type: abi.Address, Indexed: true},
	}, false)
	labelReservedEvent = abi.NewEvent("LabelReserved", []abi.EventParam{
		{Type: abi.Uint256, Indexed: true},
		{Type: abi.Bytes32, Indexed: true},
		{Type: abi.String},
		{Type: abi.Uint64},
		{Type: abi.Address, Indexed: true},
	}, false)
	labelUnregisteredEvent = abi.NewEvent("LabelUnregistered", []abi.EventParam{
		{Type: abi.Uint256, Indexed: true},
		{Type: abi.Address, Indexed: true},
	}, false)
	expiryUpdatedEvent = abi.NewEvent("ExpiryUpdated", []abi.EventParam{
		{Type: abi.Uint256, Indexed: true},
		{Type: abi.Uint64, Indexed: true},
		{Type: abi.Address, Indexed: true},
	}, false)
	subregistryUpdatedEvent = abi.NewEvent("SubregistryUpdated", []abi.EventParam{
		{Type: abi.Uint256, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address, Indexed: true},
	}, false)
	resolverUpdatedEvent = abi.NewEvent("ResolverUpdated", []abi.EventParam{
		{Type: abi.Uint256, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address, Indexed: true},
	}, false)
	uriUpdatedEvent = abi.NewEvent("URIUpdated", []abi.EventParam{
		{Type: abi.String},
		{Type: abi.Address},
		{Type: abi.Address, Indexed: true},
	}, false)
	tokenRegeneratedEvent = abi.NewEvent("TokenRegenerated", []abi.EventParam{
		{Type: abi.Uint256, Indexed: true},
		{Type: abi.Uint256, Indexed: true},
	}, false)
	parentUpdatedEvent = abi.NewEvent("ParentUpdated", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
		{Type: abi.String},
		{Type: abi.Address, Indexed: true},
	}, false)
	tokenResourceEvent = abi.NewEvent("TokenResource", []abi.EventParam{
		{Type: abi.Uint256, Indexed: true},
		{Type: abi.Uint256, Indexed: true},
	}, false)
)

var (
	ErrLabelAlreadyRegistered                   = errors.New("label already registered")
	ErrLabelExpired                             = errors.New("label expired")
	ErrCannotReduceExpiry                       = errors.New("cannot reduce expiry")
	ErrCannotSetPastExpiry                      = errors.New("cannot set past expiry")
	ErrLabelAlreadyReserved                     = errors.New("label already reserved")
	ErrTransferDisallowed                       = errors.New("transfer disallowed")
	ErrTransferUnsafeUntilRegistryIsEmancipated = errors.New("transfer unsafe until registry is emancipated")
	ErrTransferUnsafeWithMultipleAssignees      = errors.New("transfer unsafe with multiple assignees")
	ErrLabelIsEmpty                             = errors.New("label is empty")
	ErrLabelIsTooLong                           = errors.New("label is too long")
	ErrUnknown                                  = errors.New("unknown revert")
)

// EncodeGetSubregistry returns the calldata for getSubregistry(label).
func EncodeGetSubregistry(label string) ([]byte, error) {
	calldata, err := getSubregistryFn.EncodeCall(label)
	if err != nil {
		return nil, fmt.Errorf("permissionedregistry: encodeGetSubregistry: %w", err)
	}
	return calldata, nil
}

// EncodeGetResolver returns the calldata for getResolver(label).
func EncodeGetResolver(label string) ([]byte, error) {
	calldata, err := getResolverFn.EncodeCall(label)
	if err != nil {
		return nil, fmt.Errorf("permissionedregistry: encodeGetResolver: %w", err)
	}
	return calldata, nil
}

// EncodeGetParent returns the calldata for getParent().
func EncodeGetParent() []byte {
	return getParentFn.SelectorBytes()
}

// DecodeGetParent decodes getParent's (parent, label).
func DecodeGetParent(data []byte) (*Parent, error) {
	vals, err := getParentFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("permissionedregistry: decodeGetParent: %w", err)
	}
	registry, ok := vals[0].(*types.Address)
	if !ok {
		return nil, fmt.Errorf("permissionedregistry: decodeGetParent: unexpected decoded type for parent: %T", vals[0])
	}
	label, ok := vals[1].(string)
	if !ok {
		return nil, fmt.Errorf("permissionedregistry: decodeGetParent: unexpected decoded type for label: %T", vals[1])
	}
	return NewParent(registry, label), nil
}

// EncodeFindExpiry returns the calldata for findExpiry(label).
func EncodeFindExpiry(label string) ([]byte, error) {
	calldata, err := findExpiryFn.EncodeCall(label)
	if err != nil {
		return nil, fmt.Errorf("permissionedregistry: encodeFindExpiry: %w", err)
	}
	return calldata, nil
}

// EncodeFindOwner returns the calldata for findOwner(label).
func EncodeFindOwner(label string) ([]byte, error) {
	calldata, err := findOwnerFn.EncodeCall(label)
	if err != nil {
		return nil, fmt.Errorf("permissionedregistry: encodeFindOwner: %w", err)
	}
	return calldata, nil
}

// EncodeFindTokenID returns the calldata for findTokenId(label).
func EncodeFindTokenID(label string) ([]byte, error) {
	calldata, err := findTokenIDFn.EncodeCall(label)
	if err != nil {
		return nil, fmt.Errorf("permissionedregistry: encodeFindTokenID: %w", err)
	}
	return calldata, nil
}

// EncodeGetExpiry returns the calldata for getExpiry(anyId).
func EncodeGetExpiry(id *big.Int) ([]byte, error) {
	calldata, err := getExpiryFn.EncodeCall(id)
	if err != nil {
		return nil, fmt.Errorf("permissionedregistry: encodeGetExpiry: %w", err)
	}
	return calldata, nil
}

// EncodeGetResource returns the calldata for getResource(anyId).
func EncodeGetResource(id *big.Int) ([]byte, error) {
	calldata, err := getResourceFn.EncodeCall(id)
	if err != nil {
		return nil, fmt.Errorf("permissionedregistry: encodeGetResource: %w", err)
	}
	return calldata, nil
}

// EncodeGetTokenID returns the calldata for getTokenId(anyId).
func EncodeGetTokenID(id *big.Int) ([]byte, error) {
	calldata, err := getTokenIDFn.EncodeCall(id)
	if err != nil {
		return nil, fmt.Errorf("permissionedregistry: encodeGetTokenID: %w", err)
	}
	return calldata, nil
}

// EncodeGetOwner returns the calldata for getOwner(anyId).
func EncodeGetOwner(id *big.Int) ([]byte, error) {
	calldata, err := getOwnerFn.EncodeCall(id)
	if err != nil {
		return nil, fmt.Errorf("permissionedregistry: encodeGetOwner: %w", err)
	}
	return calldata, nil
}

// EncodeGetStatus returns the calldata for getStatus(anyId).
func EncodeGetStatus(id *big.Int) ([]byte, error) {
	calldata, err := getStatusFn.EncodeCall(id)
	if err != nil {
		return nil, fmt.Errorf("permissionedregistry: encodeGetStatus: %w", err)
	}
	return calldata, nil
}

// DecodeGetStatus decodes getStatus's enum and rejects values past REGISTERED.
func DecodeGetStatus(data []byte) (Status, error) {
	v, err := getStatusFn.DecodeSingleReturn[uint8](data)
	if err != nil {
		return 0, fmt.Errorf("permissionedregistry: decodeGetStatus: %w", err)
	}
	if Status(v) > StatusRegistered {
		return 0, fmt.Errorf("permissionedregistry: decodeGetStatus: unknown status %d", v)
	}
	return Status(v), nil
}

// EncodeGetState returns the calldata for getState(anyId).
func EncodeGetState(id *big.Int) ([]byte, error) {
	calldata, err := getStateFn.EncodeCall(id)
	if err != nil {
		return nil, fmt.Errorf("permissionedregistry: encodeGetState: %w", err)
	}
	return calldata, nil
}

// DecodeGetState decodes getState's (status, expiry, latestOwner, tokenId, resource).
func DecodeGetState(data []byte) (*State, error) {
	v, err := getStateFn.DecodeSingleReturn[[]any](data)
	if err != nil {
		return nil, fmt.Errorf("permissionedregistry: decodeGetState: %w", err)
	}
	status, ok := v[0].(uint8)
	if !ok {
		return nil, fmt.Errorf("permissionedregistry: decodeGetState: unexpected decoded type for status: %T", v[0])
	}
	if Status(status) > StatusRegistered {
		return nil, fmt.Errorf("permissionedregistry: decodeGetState: unknown status %d", status)
	}
	expiry, ok := v[1].(uint64)
	if !ok {
		return nil, fmt.Errorf("permissionedregistry: decodeGetState: unexpected decoded type for expiry: %T", v[1])
	}
	latestOwner, ok := v[2].(*types.Address)
	if !ok {
		return nil, fmt.Errorf("permissionedregistry: decodeGetState: unexpected decoded type for latestOwner: %T", v[2])
	}
	tokenID, ok := v[3].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("permissionedregistry: decodeGetState: unexpected decoded type for tokenId: %T", v[3])
	}
	resource, ok := v[4].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("permissionedregistry: decodeGetState: unexpected decoded type for resource: %T", v[4])
	}
	return NewState(Status(status), expiry, latestOwner, tokenID, resource), nil
}

// EncodeLatestOwnerOf returns the calldata for latestOwnerOf(tokenId).
func EncodeLatestOwnerOf(tokenID *big.Int) ([]byte, error) {
	calldata, err := latestOwnerOfFn.EncodeCall(tokenID)
	if err != nil {
		return nil, fmt.Errorf("permissionedregistry: encodeLatestOwnerOf: %w", err)
	}
	return calldata, nil
}

// EncodeOwnerOf returns the calldata for ownerOf(tokenId).
func EncodeOwnerOf(tokenID *big.Int) ([]byte, error) {
	calldata, err := ownerOfFn.EncodeCall(tokenID)
	if err != nil {
		return nil, fmt.Errorf("permissionedregistry: encodeOwnerOf: %w", err)
	}
	return calldata, nil
}

// EncodeGetURI returns the calldata for getURI().
func EncodeGetURI() []byte {
	return getURIFn.SelectorBytes()
}

// DecodeGetURI decodes getURI's (uri, renderer).
func DecodeGetURI(data []byte) (*URIConfig, error) {
	vals, err := getURIFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("permissionedregistry: decodeGetURI: %w", err)
	}
	uri, ok := vals[0].(string)
	if !ok {
		return nil, fmt.Errorf("permissionedregistry: decodeGetURI: unexpected decoded type for uri: %T", vals[0])
	}
	renderer, ok := vals[1].(*types.Address)
	if !ok {
		return nil, fmt.Errorf("permissionedregistry: decodeGetURI: unexpected decoded type for renderer: %T", vals[1])
	}
	return NewURIConfig(uri, renderer), nil
}

// EncodeIsEmancipated returns the calldata for isEmancipated().
func EncodeIsEmancipated() []byte {
	return isEmancipatedFn.SelectorBytes()
}

// EncodeIsContractNamer returns the calldata for isContractNamer(namer).
func EncodeIsContractNamer(namer *types.Address) ([]byte, error) {
	calldata, err := isContractNamerFn.EncodeCall(namer)
	if err != nil {
		return nil, fmt.Errorf("permissionedregistry: encodeIsContractNamer: %w", err)
	}
	return calldata, nil
}

// EncodeLabelStore returns the calldata for LABEL_STORE().
func EncodeLabelStore() []byte {
	return labelStoreFn.SelectorBytes()
}

// EncodeRegister returns the calldata for register(label, owner, registry, resolver, roleBitmap, expiry).
func EncodeRegister(label string, owner, registry, resolver *types.Address, roleBitmap *big.Int, expiry uint64) ([]byte, error) {
	calldata, err := registerFn.EncodeCall(label, owner, registry, resolver, roleBitmap, expiry)
	if err != nil {
		return nil, fmt.Errorf("permissionedregistry: encodeRegister: %w", err)
	}
	return calldata, nil
}

// EncodeRenew returns the calldata for renew(anyId, newExpiry).
func EncodeRenew(id *big.Int, newExpiry uint64) ([]byte, error) {
	calldata, err := renewFn.EncodeCall(id, newExpiry)
	if err != nil {
		return nil, fmt.Errorf("permissionedregistry: encodeRenew: %w", err)
	}
	return calldata, nil
}

// EncodeUnregister returns the calldata for unregister(anyId).
func EncodeUnregister(id *big.Int) ([]byte, error) {
	calldata, err := unregisterFn.EncodeCall(id)
	if err != nil {
		return nil, fmt.Errorf("permissionedregistry: encodeUnregister: %w", err)
	}
	return calldata, nil
}

// EncodeSetSubregistry returns the calldata for setSubregistry(anyId, registry).
func EncodeSetSubregistry(id *big.Int, registry *types.Address) ([]byte, error) {
	calldata, err := setSubregistryFn.EncodeCall(id, registry)
	if err != nil {
		return nil, fmt.Errorf("permissionedregistry: encodeSetSubregistry: %w", err)
	}
	return calldata, nil
}

// EncodeSetResolver returns the calldata for setResolver(anyId, resolver).
func EncodeSetResolver(id *big.Int, resolver *types.Address) ([]byte, error) {
	calldata, err := setResolverFn.EncodeCall(id, resolver)
	if err != nil {
		return nil, fmt.Errorf("permissionedregistry: encodeSetResolver: %w", err)
	}
	return calldata, nil
}

// EncodeSetParent returns the calldata for setParent(parent, label).
func EncodeSetParent(parent *types.Address, label string) ([]byte, error) {
	calldata, err := setParentFn.EncodeCall(parent, label)
	if err != nil {
		return nil, fmt.Errorf("permissionedregistry: encodeSetParent: %w", err)
	}
	return calldata, nil
}

// EncodeSetURI returns the calldata for setURI(uri, renderer).
func EncodeSetURI(uri string, renderer *types.Address) ([]byte, error) {
	calldata, err := setURIFn.EncodeCall(uri, renderer)
	if err != nil {
		return nil, fmt.Errorf("permissionedregistry: encodeSetURI: %w", err)
	}
	return calldata, nil
}

// EncodeUnsafeTransfer returns the calldata for unsafeTransfer(to, tokenId, data).
func EncodeUnsafeTransfer(to *types.Address, tokenID *big.Int, data []byte) ([]byte, error) {
	calldata, err := unsafeTransferFn.EncodeCall(to, tokenID, data)
	if err != nil {
		return nil, fmt.Errorf("permissionedregistry: encodeUnsafeTransfer: %w", err)
	}
	return calldata, nil
}

// EncodeUnsafeBatchTransfer returns the calldata for unsafeBatchTransfer(to, tokenIds, data).
func EncodeUnsafeBatchTransfer(to *types.Address, tokenIDs []*big.Int, data []byte) ([]byte, error) {
	calldata, err := unsafeBatchTransferFn.EncodeCall(to, tokenIDs, data)
	if err != nil {
		return nil, fmt.Errorf("permissionedregistry: encodeUnsafeBatchTransfer: %w", err)
	}
	return calldata, nil
}

// DecodeUint256 decodes the single uint256 of findTokenId, getResource, getTokenId and register.
func DecodeUint256(data []byte) (*big.Int, error) {
	v, err := getResourceFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("permissionedregistry: decodeUint256: %w", err)
	}
	return v, nil
}

// DecodeUint64 decodes the single uint64 of findExpiry and getExpiry.
func DecodeUint64(data []byte) (uint64, error) {
	v, err := getExpiryFn.DecodeSingleReturn[uint64](data)
	if err != nil {
		return 0, fmt.Errorf("permissionedregistry: decodeUint64: %w", err)
	}
	return v, nil
}

// DecodeAddress decodes the single address of getSubregistry, getResolver, findOwner, getOwner, latestOwnerOf, ownerOf and LABEL_STORE.
func DecodeAddress(data []byte) (*types.Address, error) {
	v, err := getOwnerFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("permissionedregistry: decodeAddress: %w", err)
	}
	return v, nil
}

// DecodeBool decodes the single bool of isEmancipated and isContractNamer.
func DecodeBool(data []byte) (bool, error) {
	v, err := isEmancipatedFn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("permissionedregistry: decodeBool: %w", err)
	}
	return v, nil
}

// DecodeError maps PermissionedRegistry and LabelStore revert data to its sentinel or typed error, and Error(string) keeps its reason.
func DecodeError(data []byte) error {
	if len(data) < 4 {
		return fmt.Errorf("%w: 0x%x", ErrUnknown, data)
	}

	var sel abi.Selector
	copy(sel[:], data[:4])

	switch sel {
	case errLabelAlreadyRegistered.Selector():
		return ErrLabelAlreadyRegistered
	case errLabelAlreadyReserved.Selector():
		return ErrLabelAlreadyReserved
	case errTransferUnsafeUntilRegistryIsEmancipated.Selector():
		return ErrTransferUnsafeUntilRegistryIsEmancipated
	case errLabelIsEmpty.Selector():
		return ErrLabelIsEmpty
	case errLabelIsTooLong.Selector():
		return ErrLabelIsTooLong
	case errLabelExpired.Selector():
		vals, err := errLabelExpired.Decode(data)
		if err != nil {
			return ErrLabelExpired
		}
		tokenID, ok := vals[0].(*big.Int)
		if !ok {
			return ErrLabelExpired
		}
		return NewLabelExpiredError(tokenID)
	case errCannotReduceExpiry.Selector():
		vals, err := errCannotReduceExpiry.Decode(data)
		if err != nil {
			return ErrCannotReduceExpiry
		}
		oldExpiry, ok := vals[0].(uint64)
		if !ok {
			return ErrCannotReduceExpiry
		}
		newExpiry, ok := vals[1].(uint64)
		if !ok {
			return ErrCannotReduceExpiry
		}
		return NewCannotReduceExpiryError(oldExpiry, newExpiry)
	case errCannotSetPastExpiry.Selector():
		vals, err := errCannotSetPastExpiry.Decode(data)
		if err != nil {
			return ErrCannotSetPastExpiry
		}
		expiry, ok := vals[0].(uint64)
		if !ok {
			return ErrCannotSetPastExpiry
		}
		return NewCannotSetPastExpiryError(expiry)
	case errTransferDisallowed.Selector(), errTransferUnsafeWithMultipleAssignees.Selector():
		sentinel, decoder := ErrTransferDisallowed, errTransferDisallowed
		if sel == errTransferUnsafeWithMultipleAssignees.Selector() {
			sentinel, decoder = ErrTransferUnsafeWithMultipleAssignees, errTransferUnsafeWithMultipleAssignees
		}
		vals, err := decoder.Decode(data)
		if err != nil {
			return sentinel
		}
		tokenID, ok := vals[0].(*big.Int)
		if !ok {
			return sentinel
		}
		from, ok := vals[1].(*types.Address)
		if !ok {
			return sentinel
		}
		return NewTransferError(sentinel, tokenID, from)
	}

	if reason, err := abi.DecodeRevert(data); err == nil {
		return fmt.Errorf("%w: %s", ErrUnknown, reason)
	}
	return fmt.Errorf("%w: 0x%x", ErrUnknown, data)
}

// MapRevertError maps a revert in err to DecodeError's result, falling back to the EnhancedAccessControl and ERC-1155 sentinels, keeping err in the chain.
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
		if mapped := enhancedaccesscontrol.MapRevertError(err); !errors.Is(mapped, enhancedaccesscontrol.ErrUnknown) {
			return mapped
		}
		if mapped := erc1155.MapRevertError(err); !errors.Is(mapped, erc1155.ErrUnknown) {
			return mapped
		}
	}
	return fmt.Errorf("%w: %w", decoded, err)
}
