package permissionedresolver

import (
	"errors"
	"fmt"
	"math/big"
	"slices"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/protocols/ens/enhancedaccesscontrol"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip137"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc1967"
)

// Interface ids the deployed PermissionedResolver reports through supportsInterface, besides ERC-165 and IEnhancedAccessControl.
var (
	IPermissionedResolverID              = erc165.InterfaceID{0x8c, 0x24, 0x27, 0xcc}
	IPermissionedResolverInitializableID = erc165.InterfaceID{0x33, 0xcc, 0x44, 0xa0}
	IABISetterID                         = erc165.InterfaceID{0xd2, 0x6f, 0x55, 0x0e}
	IAddressSetterID                     = erc165.InterfaceID{0xb4, 0x43, 0x6d, 0xde}
	IContenthashSetterID                 = erc165.InterfaceID{0xc5, 0xd7, 0xba, 0xdd}
	IDataSetterID                        = erc165.InterfaceID{0xeb, 0x4b, 0x73, 0xbb}
	IInterfaceSetterID                   = erc165.InterfaceID{0x9c, 0xe8, 0xc3, 0x75}
	INameSetterID                        = erc165.InterfaceID{0x0c, 0xe0, 0x11, 0x2a}
	ITextSetterID                        = erc165.InterfaceID{0xc7, 0x27, 0x9f, 0x88}
	IExtendedResolverID                  = erc165.InterfaceID{0x90, 0x61, 0xb9, 0x23}
	IERC7996ID                           = erc165.InterfaceID{0x58, 0x2d, 0xe3, 0xe7}
	IMulticallableID                     = erc165.InterfaceID{0x4f, 0xbf, 0x04, 0x33}
	UUPSUpgradeableID                    = erc165.InterfaceID{0xb0, 0xf3, 0xd3, 0x67}
	IProxyAuthorizationID                = erc165.InterfaceID{0xf4, 0x1a, 0x14, 0x3d}
	IContractNamerID                     = erc165.InterfaceID{0x6f, 0x3f, 0xf7, 0x26}
)

var resolveMulticallFeature = [4]byte{0x96, 0xb6, 0x2d, 0xb8}

// ResolveMulticallFeature returns ResolverFeatures.RESOLVE_MULTICALL, the only feature supportsFeature reports.
func ResolveMulticallFeature() [4]byte {
	return resolveMulticallFeature
}

// PermissionedResolverLib nybbles for enhancedaccesscontrol.RoleBitmap, where admin roles sit 32 nybbles above their role.
const (
	RoleSetAddress     uint = 0
	RoleSetText        uint = 1
	RoleSetContenthash uint = 2
	RoleSetABI         uint = 3
	RoleSetInterface   uint = 4
	RoleSetName        uint = 5
	RoleSetData        uint = 6
	RoleLink           uint = 7
	RoleCanName        uint = 30
	RoleUpgrade        uint = 31

	RoleSetAddressAdmin     uint = 32
	RoleSetTextAdmin        uint = 33
	RoleSetContenthashAdmin uint = 34
	RoleSetABIAdmin         uint = 35
	RoleSetInterfaceAdmin   uint = 36
	RoleSetNameAdmin        uint = 37
	RoleSetDataAdmin        uint = 38
	RoleLinkAdmin           uint = 39
	RoleCanNameAdmin        uint = 62
	RoleUpgradeAdmin        uint = 63
)

var (
	grantTuple = abi.Tuple(abi.Address, abi.Uint256)

	initializeFn             = abi.NewFunction("initialize", abi.NewTypes(abi.Slice(grantTuple), abi.Slice(abi.Bytes)), nil)
	setABIFn                 = abi.NewFunction("setABI", abi.NewTypes(abi.Bytes, abi.Uint256, abi.Bytes), nil)
	setAddressFn             = abi.NewFunction("setAddress", abi.NewTypes(abi.Bytes, abi.Uint256, abi.Bytes), nil)
	setContenthashFn         = abi.NewFunction("setContenthash", abi.NewTypes(abi.Bytes, abi.Bytes), nil)
	setDataFn                = abi.NewFunction("setData", abi.NewTypes(abi.Bytes, abi.String, abi.Bytes), nil)
	setInterfaceFn           = abi.NewFunction("setInterface", abi.NewTypes(abi.Bytes, abi.Bytes4, abi.Address), nil)
	setNameFn                = abi.NewFunction("setName", abi.NewTypes(abi.Bytes, abi.String), nil)
	setTextFn                = abi.NewFunction("setText", abi.NewTypes(abi.Bytes, abi.String, abi.String), nil)
	linkToNodeFn             = abi.NewFunction("linkToNode", abi.NewTypes(abi.Bytes, abi.Bytes32), nil)
	linkToRecordFn           = abi.NewFunction("linkToRecord", abi.NewTypes(abi.Bytes, abi.Uint256), nil)
	grantSetterRolesFn       = abi.NewFunction("grantSetterRoles", abi.NewTypes(abi.Bytes, abi.Address), abi.NewTypes(abi.Bool))
	multicallFn              = abi.NewFunction("multicall", abi.NewTypes(abi.Slice(abi.Bytes)), abi.NewTypes(abi.Slice(abi.Bytes)))
	multicallWithNodeCheckFn = abi.NewFunction("multicallWithNodeCheck", abi.NewTypes(abi.Bytes32, abi.Slice(abi.Bytes)), abi.NewTypes(abi.Slice(abi.Bytes)))
	resolveFn                = abi.NewFunction("resolve", abi.NewTypes(abi.Bytes, abi.Bytes), abi.NewTypes(abi.Bytes))
	getRecordCountFn         = abi.NewFunction("getRecordCount", nil, abi.NewTypes(abi.Uint256))
	getRecordIDFn            = abi.NewFunction("getRecordId", abi.NewTypes(abi.Bytes32), abi.NewTypes(abi.Uint256))
	decodeSetterFn           = abi.NewFunction("decodeSetter", abi.NewTypes(abi.Bytes), abi.NewTypes(abi.Bytes, abi.Uint256, abi.Uint256))
	isContractNamerFn        = abi.NewFunction("isContractNamer", abi.NewTypes(abi.Address), abi.NewTypes(abi.Bool))
	supportsFeatureFn        = abi.NewFunction("supportsFeature", abi.NewTypes(abi.Bytes4), abi.NewTypes(abi.Bool))
	canUpgradeFromFn         = abi.NewFunction("canUpgradeFrom", abi.NewTypes(abi.Address), abi.NewTypes(abi.Bool))

	dataFn                 = abi.NewFunction("data", abi.NewTypes(abi.Bytes32, abi.String), abi.NewTypes(abi.Bytes))
	hasAddrFn              = abi.NewFunction("hasAddr", abi.NewTypes(abi.Bytes32, abi.Uint256), abi.NewTypes(abi.Bool))
	interfaceImplementerFn = abi.NewFunction("interfaceImplementer", abi.NewTypes(abi.Bytes32, abi.Bytes4), abi.NewTypes(abi.Address))

	errInvalidRecord              = abi.NewError("InvalidRecord", nil)
	errUnsupportedResolverProfile = abi.NewError("UnsupportedResolverProfile", abi.NewTypes(abi.Bytes4))
	errInvalidContentType         = abi.NewError("InvalidContentType", abi.NewTypes(abi.Uint256))
	errInvalidEVMAddress          = abi.NewError("InvalidEVMAddress", abi.NewTypes(abi.Bytes))
	errDNSDecodingFailed          = abi.NewError("DNSDecodingFailed", abi.NewTypes(abi.Bytes))
	errInvalidInitialization      = abi.NewError("InvalidInitialization", nil)
	errNotInitializing            = abi.NewError("NotInitializing", nil)
	errAddressEmptyCode           = abi.NewError("AddressEmptyCode", abi.NewTypes(abi.Address))
	errFailedCall                 = abi.NewError("FailedCall", nil)
)

// Events from IRecordResolver, IPermissionedResolver and the setter interfaces, for decoding logs via Event.Decode.
var (
	resolverCreatedEvent = abi.NewEvent("ResolverCreated", nil, false)
	linkedEvent          = abi.NewEvent("Linked", []abi.EventParam{
		{Type: abi.Uint256, Indexed: true},
		{Type: abi.Bytes32, Indexed: true},
		{Type: abi.Bytes},
	}, false)
	clearedEvent = abi.NewEvent("Cleared", []abi.EventParam{
		{Type: abi.Uint256, Indexed: true},
	}, false)
	resourceArgumentEvent = abi.NewEvent("ResourceArgument", []abi.EventParam{
		{Type: abi.Uint256, Indexed: true},
		{Type: abi.Bytes},
	}, false)
	abiUpdatedEvent = abi.NewEvent("ABIUpdated", []abi.EventParam{
		{Type: abi.Uint256, Indexed: true},
		{Type: abi.Uint256, Indexed: true},
	}, false)
	addressUpdatedEvent = abi.NewEvent("AddressUpdated", []abi.EventParam{
		{Type: abi.Uint256, Indexed: true},
		{Type: abi.Uint256},
		{Type: abi.Bytes},
	}, false)
	contenthashUpdatedEvent = abi.NewEvent("ContenthashUpdated", []abi.EventParam{
		{Type: abi.Uint256, Indexed: true},
		{Type: abi.Bytes},
	}, false)
	dataUpdatedEvent = abi.NewEvent("DataUpdated", []abi.EventParam{
		{Type: abi.Uint256, Indexed: true},
		{Type: abi.String, Indexed: true},
		{Type: abi.String},
		{Type: abi.Bytes},
	}, false)
	interfaceUpdatedEvent = abi.NewEvent("InterfaceUpdated", []abi.EventParam{
		{Type: abi.Uint256, Indexed: true},
		{Type: abi.Bytes4, Indexed: true},
		{Type: abi.Address},
	}, false)
	nameUpdatedEvent = abi.NewEvent("NameUpdated", []abi.EventParam{
		{Type: abi.Uint256, Indexed: true},
		{Type: abi.String},
	}, false)
	textUpdatedEvent = abi.NewEvent("TextUpdated", []abi.EventParam{
		{Type: abi.Uint256, Indexed: true},
		{Type: abi.String, Indexed: true},
		{Type: abi.String},
		{Type: abi.String},
	}, false)
)

var (
	ErrInvalidRecord              = errors.New("invalid record")
	ErrUnsupportedResolverProfile = errors.New("unsupported resolver profile")
	ErrInvalidContentType         = errors.New("invalid content type")
	ErrInvalidEVMAddress          = errors.New("invalid evm address")
	ErrDNSDecodingFailed          = errors.New("dns decoding failed")
	ErrInvalidInitialization      = errors.New("invalid initialization")
	ErrNotInitializing            = errors.New("not initializing")
	ErrAddressEmptyCode           = errors.New("address has no code")
	ErrFailedCall                 = errors.New("failed call")
	ErrUnknown                    = errors.New("unknown revert")
)

// ErrResultCountMismatch means ResolveMulticall got a different number of results than calls.
var ErrResultCountMismatch = errors.New("result count mismatch")

// KeyResource is PermissionedResolverLib.resource(key), the EAC resource of a text or data key.
func KeyResource(key string) *big.Int {
	return core.Keccak256([]byte(key)).Big()
}

// NumberResource is PermissionedResolverLib.resource(x), the EAC resource of a coin type or ABI content type.
func NumberResource(x uint64) *big.Int {
	var w [32]byte
	ops.PutTail(w[:], x)
	return core.Keccak256(w[:]).Big()
}

// InterfaceResource is PermissionedResolverLib.resource(interfaceId), the EAC resource of an interface id.
func InterfaceResource(interfaceID erc165.InterfaceID) *big.Int {
	return core.Keccak256(interfaceID[:]).Big()
}

// Namehash is NameCoder.namehash(name, 0) over a DNS-encoded name, failing with ErrDNSDecodingFailed if it is malformed.
func Namehash(name []byte) (*types.Hash, error) {
	var labels [][]byte
	for offset := 0; ; {
		if offset >= len(name) {
			return nil, fmt.Errorf("permissionedresolver: namehash: %w: 0x%x", ErrDNSDecodingFailed, name)
		}
		size := int(name[offset])
		if size == 0 {
			if offset+1 != len(name) {
				return nil, fmt.Errorf("permissionedresolver: namehash: %w: 0x%x", ErrDNSDecodingFailed, name)
			}
			break
		}
		next := offset + 1 + size
		if next >= len(name) {
			return nil, fmt.Errorf("permissionedresolver: namehash: %w: 0x%x", ErrDNSDecodingFailed, name)
		}
		labels = append(labels, name[offset+1:next])
		offset = next
	}

	node := new(types.Hash)
	for _, label := range slices.Backward(labels) {
		node = eip137.Subnode(node, core.Keccak256(label))
	}
	return node, nil
}

// EncodeInitialize returns initialize(grants, calls), whose calls delegatecall the proxy and so silently no-op when run from its constructor.
func EncodeInitialize(grants []Grant, calls [][]byte) ([]byte, error) {
	tuples := make([]any, len(grants))
	for i, grant := range grants {
		tuples[i] = []any{grant.Account, grant.RoleBitmap}
	}
	calldata, err := initializeFn.EncodeCall(tuples, calls)
	if err != nil {
		return nil, fmt.Errorf("permissionedresolver: encodeInitialize: %w", err)
	}
	return calldata, nil
}

// EncodeSetABI returns the calldata for setABI(name, contentType, data).
func EncodeSetABI(name []byte, contentType uint64, data []byte) ([]byte, error) {
	calldata, err := setABIFn.EncodeCall(name, ops.BigFromUint(contentType), data)
	if err != nil {
		return nil, fmt.Errorf("permissionedresolver: encodeSetABI: %w", err)
	}
	return calldata, nil
}

// EncodeSetAddress returns the calldata for setAddress(name, coinType, addressBytes).
func EncodeSetAddress(name []byte, coinType uint64, address []byte) ([]byte, error) {
	calldata, err := setAddressFn.EncodeCall(name, ops.BigFromUint(coinType), address)
	if err != nil {
		return nil, fmt.Errorf("permissionedresolver: encodeSetAddress: %w", err)
	}
	return calldata, nil
}

// EncodeSetContenthash returns the calldata for setContenthash(name, hash).
func EncodeSetContenthash(name, hash []byte) ([]byte, error) {
	calldata, err := setContenthashFn.EncodeCall(name, hash)
	if err != nil {
		return nil, fmt.Errorf("permissionedresolver: encodeSetContenthash: %w", err)
	}
	return calldata, nil
}

// EncodeSetData returns the calldata for setData(name, key, value).
func EncodeSetData(name []byte, key string, value []byte) ([]byte, error) {
	calldata, err := setDataFn.EncodeCall(name, key, value)
	if err != nil {
		return nil, fmt.Errorf("permissionedresolver: encodeSetData: %w", err)
	}
	return calldata, nil
}

// EncodeSetInterface returns the calldata for setInterface(name, interfaceId, implementer).
func EncodeSetInterface(name []byte, interfaceID erc165.InterfaceID, implementer *types.Address) ([]byte, error) {
	calldata, err := setInterfaceFn.EncodeCall(name, interfaceID[:], implementer)
	if err != nil {
		return nil, fmt.Errorf("permissionedresolver: encodeSetInterface: %w", err)
	}
	return calldata, nil
}

// EncodeSetName returns the calldata for setName(name, primaryName).
func EncodeSetName(name []byte, primaryName string) ([]byte, error) {
	calldata, err := setNameFn.EncodeCall(name, primaryName)
	if err != nil {
		return nil, fmt.Errorf("permissionedresolver: encodeSetName: %w", err)
	}
	return calldata, nil
}

// EncodeSetText returns the calldata for setText(name, key, value).
func EncodeSetText(name []byte, key, value string) ([]byte, error) {
	calldata, err := setTextFn.EncodeCall(name, key, value)
	if err != nil {
		return nil, fmt.Errorf("permissionedresolver: encodeSetText: %w", err)
	}
	return calldata, nil
}

// EncodeLinkToNode returns the calldata for linkToNode(sourceName, targetNode).
func EncodeLinkToNode(name []byte, node *types.Hash) ([]byte, error) {
	if node == nil {
		return nil, errors.New("permissionedresolver: encodeLinkToNode: node is nil")
	}
	calldata, err := linkToNodeFn.EncodeCall(name, node.Bytes())
	if err != nil {
		return nil, fmt.Errorf("permissionedresolver: encodeLinkToNode: %w", err)
	}
	return calldata, nil
}

// EncodeLinkToRecord returns the calldata for linkToRecord(sourceName, recordId), where record 0 unlinks.
func EncodeLinkToRecord(name []byte, recordID *big.Int) ([]byte, error) {
	calldata, err := linkToRecordFn.EncodeCall(name, recordID)
	if err != nil {
		return nil, fmt.Errorf("permissionedresolver: encodeLinkToRecord: %w", err)
	}
	return calldata, nil
}

// EncodeGrantSetterRoles returns the calldata for grantSetterRoles(setter, account).
func EncodeGrantSetterRoles(setter []byte, account *types.Address) ([]byte, error) {
	calldata, err := grantSetterRolesFn.EncodeCall(setter, account)
	if err != nil {
		return nil, fmt.Errorf("permissionedresolver: encodeGrantSetterRoles: %w", err)
	}
	return calldata, nil
}

// EncodeMulticall returns the calldata for multicall(calls).
func EncodeMulticall(calls [][]byte) ([]byte, error) {
	calldata, err := multicallFn.EncodeCall(calls)
	if err != nil {
		return nil, fmt.Errorf("permissionedresolver: encodeMulticall: %w", err)
	}
	return calldata, nil
}

// EncodeMulticallWithNodeCheck returns the calldata for multicallWithNodeCheck(node, calls), whose node is ignored.
func EncodeMulticallWithNodeCheck(node *types.Hash, calls [][]byte) ([]byte, error) {
	if node == nil {
		return nil, errors.New("permissionedresolver: encodeMulticallWithNodeCheck: node is nil")
	}
	calldata, err := multicallWithNodeCheckFn.EncodeCall(node.Bytes(), calls)
	if err != nil {
		return nil, fmt.Errorf("permissionedresolver: encodeMulticallWithNodeCheck: %w", err)
	}
	return calldata, nil
}

// DecodeMulticall decodes the bytes[] of multicall and multicallWithNodeCheck, and of resolve over a multicall.
func DecodeMulticall(data []byte) ([][]byte, error) {
	v, err := multicallFn.DecodeSingleReturn[[]any](data)
	if err != nil {
		return nil, fmt.Errorf("permissionedresolver: decodeMulticall: %w", err)
	}
	results := make([][]byte, len(v))
	for i, elem := range v {
		result, ok := elem.([]byte)
		if !ok {
			return nil, fmt.Errorf("permissionedresolver: decodeMulticall: unexpected decoded type for results[%d]: %T", i, elem)
		}
		results[i] = result
	}
	return results, nil
}

// EncodeResolve returns the calldata for resolve(name, data).
func EncodeResolve(name, data []byte) ([]byte, error) {
	calldata, err := resolveFn.EncodeCall(name, data)
	if err != nil {
		return nil, fmt.Errorf("permissionedresolver: encodeResolve: %w", err)
	}
	return calldata, nil
}

// DecodeResolve unwraps resolve's bytes into the profile's own ABI-encoded result.
func DecodeResolve(data []byte) ([]byte, error) {
	v, err := resolveFn.DecodeSingleReturn[[]byte](data)
	if err != nil {
		return nil, fmt.Errorf("permissionedresolver: decodeResolve: %w", err)
	}
	return v, nil
}

// EncodeData returns the ENSIP-24 data(node, key) profile call, for resolve.
func EncodeData(node *types.Hash, key string) ([]byte, error) {
	if node == nil {
		return nil, errors.New("permissionedresolver: encodeData: node is nil")
	}
	calldata, err := dataFn.EncodeCall(node.Bytes(), key)
	if err != nil {
		return nil, fmt.Errorf("permissionedresolver: encodeData: %w", err)
	}
	return calldata, nil
}

// DecodeData decodes data(node, key)'s bytes.
func DecodeData(data []byte) ([]byte, error) {
	v, err := dataFn.DecodeSingleReturn[[]byte](data)
	if err != nil {
		return nil, fmt.Errorf("permissionedresolver: decodeData: %w", err)
	}
	return v, nil
}

// EncodeHasAddr returns the hasAddr(node, coinType) profile call, for resolve.
func EncodeHasAddr(node *types.Hash, coinType uint64) ([]byte, error) {
	if node == nil {
		return nil, errors.New("permissionedresolver: encodeHasAddr: node is nil")
	}
	calldata, err := hasAddrFn.EncodeCall(node.Bytes(), ops.BigFromUint(coinType))
	if err != nil {
		return nil, fmt.Errorf("permissionedresolver: encodeHasAddr: %w", err)
	}
	return calldata, nil
}

// EncodeInterfaceImplementer returns the ENSIP-8 interfaceImplementer(node, interfaceId) profile call, for resolve.
func EncodeInterfaceImplementer(node *types.Hash, interfaceID erc165.InterfaceID) ([]byte, error) {
	if node == nil {
		return nil, errors.New("permissionedresolver: encodeInterfaceImplementer: node is nil")
	}
	calldata, err := interfaceImplementerFn.EncodeCall(node.Bytes(), interfaceID[:])
	if err != nil {
		return nil, fmt.Errorf("permissionedresolver: encodeInterfaceImplementer: %w", err)
	}
	return calldata, nil
}

// EncodeGetRecordCount returns the calldata for getRecordCount().
func EncodeGetRecordCount() []byte {
	return getRecordCountFn.SelectorBytes()
}

// EncodeGetRecordID returns the calldata for getRecordId(node).
func EncodeGetRecordID(node *types.Hash) ([]byte, error) {
	if node == nil {
		return nil, errors.New("permissionedresolver: encodeGetRecordID: node is nil")
	}
	calldata, err := getRecordIDFn.EncodeCall(node.Bytes())
	if err != nil {
		return nil, fmt.Errorf("permissionedresolver: encodeGetRecordID: %w", err)
	}
	return calldata, nil
}

// EncodeDecodeSetter returns the calldata for decodeSetter(setter).
func EncodeDecodeSetter(setter []byte) ([]byte, error) {
	calldata, err := decodeSetterFn.EncodeCall(setter)
	if err != nil {
		return nil, fmt.Errorf("permissionedresolver: encodeDecodeSetter: %w", err)
	}
	return calldata, nil
}

// DecodeDecodeSetter decodes decodeSetter's (arg, resource, roleBitmap).
func DecodeDecodeSetter(data []byte) (*SetterRoles, error) {
	vals, err := decodeSetterFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("permissionedresolver: decodeDecodeSetter: %w", err)
	}
	arg, ok := vals[0].([]byte)
	if !ok {
		return nil, fmt.Errorf("permissionedresolver: decodeDecodeSetter: unexpected decoded type for arg: %T", vals[0])
	}
	resource, ok := vals[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("permissionedresolver: decodeDecodeSetter: unexpected decoded type for resource: %T", vals[1])
	}
	roleBitmap, ok := vals[2].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("permissionedresolver: decodeDecodeSetter: unexpected decoded type for roleBitmap: %T", vals[2])
	}
	return NewSetterRoles(arg, resource, roleBitmap), nil
}

// EncodeIsContractNamer returns the calldata for isContractNamer(namer).
func EncodeIsContractNamer(namer *types.Address) ([]byte, error) {
	calldata, err := isContractNamerFn.EncodeCall(namer)
	if err != nil {
		return nil, fmt.Errorf("permissionedresolver: encodeIsContractNamer: %w", err)
	}
	return calldata, nil
}

// EncodeSupportsFeature returns the calldata for supportsFeature(feature).
func EncodeSupportsFeature(feature [4]byte) ([]byte, error) {
	calldata, err := supportsFeatureFn.EncodeCall(feature[:])
	if err != nil {
		return nil, fmt.Errorf("permissionedresolver: encodeSupportsFeature: %w", err)
	}
	return calldata, nil
}

// EncodeCanUpgradeFrom returns the calldata for canUpgradeFrom(previousImplementation).
func EncodeCanUpgradeFrom(previous *types.Address) ([]byte, error) {
	calldata, err := canUpgradeFromFn.EncodeCall(previous)
	if err != nil {
		return nil, fmt.Errorf("permissionedresolver: encodeCanUpgradeFrom: %w", err)
	}
	return calldata, nil
}

// DecodeUint256 decodes the single uint256 of getRecordCount and getRecordId.
func DecodeUint256(data []byte) (*big.Int, error) {
	v, err := getRecordCountFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("permissionedresolver: decodeUint256: %w", err)
	}
	return v, nil
}

// DecodeBool decodes the single bool of grantSetterRoles, isContractNamer, supportsFeature, canUpgradeFrom and hasAddr.
func DecodeBool(data []byte) (bool, error) {
	v, err := isContractNamerFn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("permissionedresolver: decodeBool: %w", err)
	}
	return v, nil
}

// DecodeAddress decodes interfaceImplementer's address.
func DecodeAddress(data []byte) (*types.Address, error) {
	v, err := interfaceImplementerFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("permissionedresolver: decodeAddress: %w", err)
	}
	return v, nil
}

// DecodeError maps PermissionedResolver revert data to its sentinel or typed error, and Error(string) keeps its reason.
func DecodeError(data []byte) error {
	if len(data) < 4 {
		return fmt.Errorf("%w: %s", ErrUnknown, abi.TruncateRevertData(data))
	}

	sel := abi.Selector(data[:4])

	switch sel {
	case errInvalidRecord.Selector():
		return ErrInvalidRecord
	case errInvalidInitialization.Selector():
		return ErrInvalidInitialization
	case errNotInitializing.Selector():
		return ErrNotInitializing
	case errFailedCall.Selector():
		return ErrFailedCall
	case errAddressEmptyCode.Selector():
		return ErrAddressEmptyCode
	case errUnsupportedResolverProfile.Selector():
		vals, err := errUnsupportedResolverProfile.Decode(data)
		if err != nil {
			return ErrUnsupportedResolverProfile
		}
		selector, ok := vals[0].([]byte)
		if !ok {
			return ErrUnsupportedResolverProfile
		}
		return NewUnsupportedProfileError([4]byte(selector))
	case errInvalidContentType.Selector():
		vals, err := errInvalidContentType.Decode(data)
		if err != nil {
			return ErrInvalidContentType
		}
		contentType, ok := vals[0].(*big.Int)
		if !ok {
			return ErrInvalidContentType
		}
		return NewInvalidContentTypeError(contentType)
	case errInvalidEVMAddress.Selector(), errDNSDecodingFailed.Selector():
		sentinel, decoder := ErrInvalidEVMAddress, errInvalidEVMAddress
		if sel.Equal(errDNSDecodingFailed.Selector()) {
			sentinel, decoder = ErrDNSDecodingFailed, errDNSDecodingFailed
		}
		vals, err := decoder.Decode(data)
		if err != nil {
			return sentinel
		}
		value, ok := vals[0].([]byte)
		if !ok {
			return sentinel
		}
		return NewBytesError(sentinel, value)
	}

	if reason, err := abi.DecodeRevert(data); err == nil {
		return fmt.Errorf("%w: %s", ErrUnknown, abi.TruncateRevertReason(reason))
	}
	return fmt.Errorf("%w: %s", ErrUnknown, abi.TruncateRevertData(data))
}

// MapRevertError maps a revert in err to DecodeError's result, falling back to the EnhancedAccessControl and ERC-1967 sentinels, keeping err in the chain.
func MapRevertError(err error) error {
	rpcErr, ok := errors.AsType[*rpc.ResponseError](err)
	if ok && rpcErr == nil {
		return nil
	}

	data, ok := rpcErr.RevertData()
	if !ok {
		return err
	}

	decoded := DecodeError(data)
	if errors.Is(decoded, ErrUnknown) {
		if mapped := enhancedaccesscontrol.MapRevertError(err); !errors.Is(mapped, enhancedaccesscontrol.ErrUnknown) {
			return mapped
		}
		if mapped := erc1967.MapRevertError(err); !errors.Is(mapped, erc1967.ErrUnknown) {
			return mapped
		}
	}
	return fmt.Errorf("%w: %w", decoded, err)
}
