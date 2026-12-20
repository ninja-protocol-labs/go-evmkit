package permissionedregistry

import (
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"math/big"
	"testing"

	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/protocols/ens/enhancedaccesscontrol"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc1155"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestInterfaceIDs(t *testing.T) {
	tests := []struct {
		name string
		got  [4]byte
		want string
	}{
		{"IRegistry", IRegistryID, "0x51f67f40"},
		{"IPermissionedRegistry", IPermissionedRegistryID, "0xc18bd555"},
		{"IStandardRegistry", IStandardRegistryID, "0xb844ab6c"},
		{"IUnsafeTransferable", IUnsafeTransferableID, "0x35aee916"},
		{"IContractNamer", IContractNamerID, "0x6f3ff726"},
		{"ITokenizedRegistry", ITokenizedRegistryID, "0x91b3c037"},
		{"ITemporalRegistry", ITemporalRegistryID, "0x6f537c72"},
		{"IOwnedRegistry", IOwnedRegistryID, "0x63560a8e"},
		{"IERC1155Singleton", IERC1155SingletonID, "0x6352211e"},
		{"IERC1155MetadataURI", IERC1155MetadataURIID, "0x0e89341c"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(tc.got[:]))
		})
	}

	require.Equal(t, ITemporalRegistryID, erc165.NewInterfaceID(findExpiryFn.Selector()))
	require.Equal(t, IOwnedRegistryID, erc165.NewInterfaceID(findOwnerFn.Selector()))
	require.Equal(t, ITokenizedRegistryID, erc165.NewInterfaceID(findTokenIDFn.Selector()))
	require.Equal(t, IERC1155SingletonID, erc165.NewInterfaceID(ownerOfFn.Selector()))
	require.Equal(t, IContractNamerID, erc165.NewInterfaceID(isContractNamerFn.Selector()))
}

func TestRoleNybbles(t *testing.T) {
	tests := []struct {
		name   string
		nybble uint
		want   string
	}{
		{"ROLE_REGISTRAR", RoleRegistrar, "1"},
		{"ROLE_REGISTER_RESERVED", RoleRegisterReserved, "10"},
		{"ROLE_SET_PARENT", RoleSetParent, "100"},
		{"ROLE_UNREGISTER", RoleUnregister, "1000"},
		{"ROLE_RENEW", RoleRenew, "10000"},
		{"ROLE_SET_SUBREGISTRY", RoleSetSubregistry, "100000"},
		{"ROLE_SET_RESOLVER", RoleSetResolver, "1000000"},
		{"ROLE_WAS_RESERVED", RoleWasReserved, "100000000"},
		{"ROLE_SET_URI", RoleSetURI, "1000000000"},
		{"ROLE_CAN_NAME", RoleCanName, "1000000000000000000000000000000"},
		{"ROLE_UPGRADE", RoleUpgrade, "10000000000000000000000000000000"},
		{"ROLE_REGISTRAR_ADMIN", RoleRegistrarAdmin, "100000000000000000000000000000000"},
		{"ROLE_REGISTER_RESERVED_ADMIN", RoleRegisterReservedAdmin, "1000000000000000000000000000000000"},
		{"ROLE_SET_PARENT_ADMIN", RoleSetParentAdmin, "10000000000000000000000000000000000"},
		{"ROLE_UNREGISTER_ADMIN", RoleUnregisterAdmin, "100000000000000000000000000000000000"},
		{"ROLE_RENEW_ADMIN", RoleRenewAdmin, "1000000000000000000000000000000000000"},
		{"ROLE_SET_SUBREGISTRY_ADMIN", RoleSetSubregistryAdmin, "10000000000000000000000000000000000000"},
		{"ROLE_SET_RESOLVER_ADMIN", RoleSetResolverAdmin, "100000000000000000000000000000000000000"},
		{"ROLE_CAN_TRANSFER_ADMIN", RoleCanTransferAdmin, "1000000000000000000000000000000000000000"},
		{"ROLE_SET_URI_ADMIN", RoleSetURIAdmin, "100000000000000000000000000000000000000000"},
		{"ROLE_CAN_NAME_ADMIN", RoleCanNameAdmin, "100000000000000000000000000000000000000000000000000000000000000"},
		{"ROLE_UPGRADE_ADMIN", RoleUpgradeAdmin, "1000000000000000000000000000000000000000000000000000000000000000"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, enhancedaccesscontrol.MustRoleBitmap(tc.nybble).Text(16))
		})
	}

	require.Equal(t, "1110000000000000000000000000000001100000", enhancedaccesscontrol.MustRoleBitmap(RoleSetSubregistry, RoleSetResolver, RoleSetSubregistryAdmin, RoleSetResolverAdmin, RoleCanTransferAdmin).Text(16))
}

func TestErrorSelectors(t *testing.T) {
	tests := []struct {
		name string
		got  [4]byte
		want string
	}{
		{"LabelAlreadyRegistered", errLabelAlreadyRegistered.Selector(), "0xdef545a4"},
		{"LabelExpired", errLabelExpired.Selector(), "0xc44e2374"},
		{"CannotReduceExpiry", errCannotReduceExpiry.Selector(), "0x68c1425a"},
		{"CannotSetPastExpiry", errCannotSetPastExpiry.Selector(), "0xf1d446c3"},
		{"LabelAlreadyReserved", errLabelAlreadyReserved.Selector(), "0xf60759e0"},
		{"TransferDisallowed", errTransferDisallowed.Selector(), "0xe58f6d5a"},
		{"TransferUnsafeUntilRegistryIsEmancipated", errTransferUnsafeUntilRegistryIsEmancipated.Selector(), "0x54838f98"},
		{"TransferUnsafeWithMultipleAssignees", errTransferUnsafeWithMultipleAssignees.Selector(), "0x677f1c18"},
		{"LabelIsEmpty", errLabelIsEmpty.Selector(), "0xbf9a2740"},
		{"LabelIsTooLong", errLabelIsTooLong.Selector(), "0xdab6c73c"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(tc.got[:]))
		})
	}
}

func TestEventTopics(t *testing.T) {
	tests := []struct {
		name   string
		event  *abi.Event
		want   string
		topics int
	}{
		{"RegistryCreated", registryCreatedEvent, "0xce2f8c55f0f6fbc489417a09291281b739419d412c063df417ab075e6f052687", 1},
		{"LabelRegistered", labelRegisteredEvent, "0x2fe093918572373e9f1f0368f414dffd0043a74ae8c9fd7b0e390b26a0d20b6e", 4},
		{"LabelReserved", labelReservedEvent, "0x734822851860327a80c624af1471efac6bb0ac641852fc6c7bfeeee3202ae6a8", 4},
		{"LabelUnregistered", labelUnregisteredEvent, "0x5293e83951c7b759c1ef192ceed240dc2caa652e29ddbd95cafe1d88e5a9cea8", 3},
		{"ExpiryUpdated", expiryUpdatedEvent, "0x3260962d42d8f7ae0af25cbfdb2983c214a859cfa2ac6df8ea29b534c267d429", 4},
		{"SubregistryUpdated", subregistryUpdatedEvent, "0xca9c8d517128edd416adf5719242ca6ff93ce234442d95234da53c0ae8a10540", 4},
		{"ResolverUpdated", resolverUpdatedEvent, "0x9b6b420ff87c91604d447e507cbeedda5df2fa669a6b6534375e41fd3905a8d5", 4},
		{"URIUpdated", uriUpdatedEvent, "0xdf7e6d8d00864b80de2e2154ae6ccd74c37a89c700f024bda1d74d03406aafd5", 2},
		{"TokenRegenerated", tokenRegeneratedEvent, "0x4adeae13ec8831392865da923fda1c23d6894f7acb41defa2472480cd4b47d58", 3},
		{"ParentUpdated", parentUpdatedEvent, "0xe49f02c945e0ee4a8d961a371289bd054aa21d9ca1b73250ffd4880eb708cff4", 3},
		{"TokenResource", tokenResourceEvent, "0x35190fb7cb1f442974e3c68fa2be9cf56828d0043b1cfcfbd17b4efa85669296", 3},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			topic0, ok := tc.event.Topic0()
			require.True(t, ok)
			require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(topic0[:]))
			require.Equal(t, tc.topics, tc.event.TopicCount())
		})
	}
}

func TestEncodeCalls(t *testing.T) {
	id, ok := new(big.Int).SetString("3ab909183ce5dbec00bfe031c131ebe211dacb2b275c99d96167415d00000000", 16)
	require.True(t, ok)
	owner := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	registry := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	resolver := types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")
	namer := types.MustNewAddressFromHex("0x4444444444444444444444444444444444444444")
	parent := types.MustNewAddressFromHex("0xB458D6a3a77919449d03e7A6903C26827c1eC43f")
	renderer := types.MustNewAddressFromHex("0x4D7f0349DfFB8e7BeD9fFBA1B9e45f7ECBD4f0f8")
	roleBitmap, ok := new(big.Int).SetString("1110000000000000000000000000000001100000", 16)
	require.True(t, ok)

	tests := []struct {
		name string
		got  func() ([]byte, error)
		want string
	}{
		{"getSubregistry", func() ([]byte, error) { return EncodeGetSubregistry("evmkit") }, "0x35af62160000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000000665766d6b69740000000000000000000000000000000000000000000000000000"},
		{"getResolver", func() ([]byte, error) { return EncodeGetResolver("evmkit") }, "0xe4ae7d770000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000000665766d6b69740000000000000000000000000000000000000000000000000000"},
		{"findExpiry", func() ([]byte, error) { return EncodeFindExpiry("evmkit") }, "0x6f537c720000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000000665766d6b69740000000000000000000000000000000000000000000000000000"},
		{"findOwner", func() ([]byte, error) { return EncodeFindOwner("evmkit") }, "0x63560a8e0000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000000665766d6b69740000000000000000000000000000000000000000000000000000"},
		{"findTokenId", func() ([]byte, error) { return EncodeFindTokenID("evmkit") }, "0x91b3c0370000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000000665766d6b69740000000000000000000000000000000000000000000000000000"},
		{"getExpiry", func() ([]byte, error) { return EncodeGetExpiry(id) }, "0x13c726083ab909183ce5dbec00bfe031c131ebe211dacb2b275c99d96167415d00000000"},
		{"getResource", func() ([]byte, error) { return EncodeGetResource(id) }, "0x1e8fca2d3ab909183ce5dbec00bfe031c131ebe211dacb2b275c99d96167415d00000000"},
		{"getTokenId", func() ([]byte, error) { return EncodeGetTokenID(id) }, "0x14ff5ea33ab909183ce5dbec00bfe031c131ebe211dacb2b275c99d96167415d00000000"},
		{"getOwner", func() ([]byte, error) { return EncodeGetOwner(id) }, "0xc41a360a3ab909183ce5dbec00bfe031c131ebe211dacb2b275c99d96167415d00000000"},
		{"getStatus", func() ([]byte, error) { return EncodeGetStatus(id) }, "0x5c622a0e3ab909183ce5dbec00bfe031c131ebe211dacb2b275c99d96167415d00000000"},
		{"getState", func() ([]byte, error) { return EncodeGetState(id) }, "0x44c9af283ab909183ce5dbec00bfe031c131ebe211dacb2b275c99d96167415d00000000"},
		{"latestOwnerOf", func() ([]byte, error) { return EncodeLatestOwnerOf(id) }, "0xbd242bcb3ab909183ce5dbec00bfe031c131ebe211dacb2b275c99d96167415d00000000"},
		{"ownerOf", func() ([]byte, error) { return EncodeOwnerOf(id) }, "0x6352211e3ab909183ce5dbec00bfe031c131ebe211dacb2b275c99d96167415d00000000"},
		{"isContractNamer", func() ([]byte, error) { return EncodeIsContractNamer(namer) }, "0x6f3ff7260000000000000000000000004444444444444444444444444444444444444444"},
		{"register", func() ([]byte, error) {
			return EncodeRegister("evmkit", owner, registry, resolver, roleBitmap, 1798973208)
		}, "0x85f3e64300000000000000000000000000000000000000000000000000000000000000c00000000000000000000000001111111111111111111111111111111111111111000000000000000000000000222222222222222222222222222222222222222200000000000000000000000033333333333333333333333333333333333333330000000000000000000000001110000000000000000000000000000001100000000000000000000000000000000000000000000000000000000000006b3a2718000000000000000000000000000000000000000000000000000000000000000665766d6b69740000000000000000000000000000000000000000000000000000"},
		{"reserve", func() ([]byte, error) {
			return EncodeRegister("evmkit", types.ZeroAddress(), registry, resolver, big.NewInt(0), 1798973208)
		}, "0x85f3e64300000000000000000000000000000000000000000000000000000000000000c00000000000000000000000000000000000000000000000000000000000000000000000000000000000000000222222222222222222222222222222222222222200000000000000000000000033333333333333333333333333333333333333330000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000006b3a2718000000000000000000000000000000000000000000000000000000000000000665766d6b69740000000000000000000000000000000000000000000000000000"},
		{"renew", func() ([]byte, error) { return EncodeRenew(id, 1799059608) }, "0x5569f33d3ab909183ce5dbec00bfe031c131ebe211dacb2b275c99d96167415d00000000000000000000000000000000000000000000000000000000000000006b3b7898"},
		{"unregister", func() ([]byte, error) { return EncodeUnregister(id) }, "0xa02b161e3ab909183ce5dbec00bfe031c131ebe211dacb2b275c99d96167415d00000000"},
		{"setSubregistry", func() ([]byte, error) { return EncodeSetSubregistry(id, registry) }, "0x341ec5593ab909183ce5dbec00bfe031c131ebe211dacb2b275c99d96167415d000000000000000000000000000000002222222222222222222222222222222222222222"},
		{"setResolver", func() ([]byte, error) { return EncodeSetResolver(id, resolver) }, "0xbc7b6d623ab909183ce5dbec00bfe031c131ebe211dacb2b275c99d96167415d000000000000000000000000000000003333333333333333333333333333333333333333"},
		{"setParent", func() ([]byte, error) { return EncodeSetParent(parent, "eth") }, "0x5357263f000000000000000000000000b458d6a3a77919449d03e7a6903c26827c1ec43f000000000000000000000000000000000000000000000000000000000000004000000000000000000000000000000000000000000000000000000000000000036574680000000000000000000000000000000000000000000000000000000000"},
		{"setParentEmpty", func() ([]byte, error) { return EncodeSetParent(types.ZeroAddress(), "") }, "0x5357263f000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000400000000000000000000000000000000000000000000000000000000000000000"},
		{"setURI", func() ([]byte, error) { return EncodeSetURI("https://ens.domains/{id}", renderer) }, "0x48688f9500000000000000000000000000000000000000000000000000000000000000400000000000000000000000004d7f0349dffb8e7bed9ffba1b9e45f7ecbd4f0f8000000000000000000000000000000000000000000000000000000000000001868747470733a2f2f656e732e646f6d61696e732f7b69647d0000000000000000"},
		{"unsafeTransfer", func() ([]byte, error) { return EncodeUnsafeTransfer(owner, id, []byte{0xde, 0xad, 0xbe, 0xef}) }, "0x087b079000000000000000000000000011111111111111111111111111111111111111113ab909183ce5dbec00bfe031c131ebe211dacb2b275c99d96167415d0000000000000000000000000000000000000000000000000000000000000000000000600000000000000000000000000000000000000000000000000000000000000004deadbeef00000000000000000000000000000000000000000000000000000000"},
		{"unsafeBatchTransfer", func() ([]byte, error) { return EncodeUnsafeBatchTransfer(owner, []*big.Int{id, big.NewInt(7)}, nil) }, "0x3dd5ee860000000000000000000000001111111111111111111111111111111111111111000000000000000000000000000000000000000000000000000000000000006000000000000000000000000000000000000000000000000000000000000000c000000000000000000000000000000000000000000000000000000000000000023ab909183ce5dbec00bfe031c131ebe211dacb2b275c99d96167415d0000000000000000000000000000000000000000000000000000000000000000000000070000000000000000000000000000000000000000000000000000000000000000"},
		{"getParent", func() ([]byte, error) { return EncodeGetParent(), nil }, "0x80f76021"},
		{"getURI", func() ([]byte, error) { return EncodeGetURI(), nil }, "0x7754305c"},
		{"isEmancipated", func() ([]byte, error) { return EncodeIsEmancipated(), nil }, "0x955266f5"},
		{"LABEL_STORE", func() ([]byte, error) { return EncodeLabelStore(), nil }, "0x9dbba19d"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tc.got()
			require.NoError(t, err)
			require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(got))
		})
	}
}

func TestEncodeCallsRejectInvalidInputs(t *testing.T) {
	owner := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	tooBig := new(big.Int).Lsh(big.NewInt(1), 256)
	negative := big.NewInt(-1)

	tests := []struct {
		name string
		got  func() ([]byte, error)
		want string
	}{
		{"getExpiry overflow", func() ([]byte, error) { return EncodeGetExpiry(tooBig) }, "permissionedregistry: encodeGetExpiry: "},
		{"getResource negative", func() ([]byte, error) { return EncodeGetResource(negative) }, "permissionedregistry: encodeGetResource: "},
		{"getTokenId overflow", func() ([]byte, error) { return EncodeGetTokenID(tooBig) }, "permissionedregistry: encodeGetTokenID: "},
		{"getOwner negative", func() ([]byte, error) { return EncodeGetOwner(negative) }, "permissionedregistry: encodeGetOwner: "},
		{"getStatus overflow", func() ([]byte, error) { return EncodeGetStatus(tooBig) }, "permissionedregistry: encodeGetStatus: "},
		{"getState negative", func() ([]byte, error) { return EncodeGetState(negative) }, "permissionedregistry: encodeGetState: "},
		{"latestOwnerOf overflow", func() ([]byte, error) { return EncodeLatestOwnerOf(tooBig) }, "permissionedregistry: encodeLatestOwnerOf: "},
		{"ownerOf negative", func() ([]byte, error) { return EncodeOwnerOf(negative) }, "permissionedregistry: encodeOwnerOf: "},
		{"register role bitmap overflow", func() ([]byte, error) { return EncodeRegister("evmkit", owner, owner, owner, tooBig, 1) }, "permissionedregistry: encodeRegister: "},
		{"register nil owner", func() ([]byte, error) { return EncodeRegister("evmkit", nil, owner, owner, big.NewInt(0), 1) }, "permissionedregistry: encodeRegister: "},
		{"renew negative", func() ([]byte, error) { return EncodeRenew(negative, 1) }, "permissionedregistry: encodeRenew: "},
		{"unregister overflow", func() ([]byte, error) { return EncodeUnregister(tooBig) }, "permissionedregistry: encodeUnregister: "},
		{"setSubregistry nil registry", func() ([]byte, error) { return EncodeSetSubregistry(big.NewInt(1), nil) }, "permissionedregistry: encodeSetSubregistry: "},
		{"setResolver overflow", func() ([]byte, error) { return EncodeSetResolver(tooBig, owner) }, "permissionedregistry: encodeSetResolver: "},
		{"setParent nil parent", func() ([]byte, error) { return EncodeSetParent(nil, "eth") }, "permissionedregistry: encodeSetParent: "},
		{"setURI nil renderer", func() ([]byte, error) { return EncodeSetURI("", nil) }, "permissionedregistry: encodeSetURI: "},
		{"isContractNamer nil namer", func() ([]byte, error) { return EncodeIsContractNamer(nil) }, "permissionedregistry: encodeIsContractNamer: "},
		{"unsafeTransfer negative", func() ([]byte, error) { return EncodeUnsafeTransfer(owner, negative, nil) }, "permissionedregistry: encodeUnsafeTransfer: "},
		{"unsafeBatchTransfer overflow", func() ([]byte, error) {
			return EncodeUnsafeBatchTransfer(owner, []*big.Int{big.NewInt(1), tooBig}, nil)
		}, "permissionedregistry: encodeUnsafeBatchTransfer: "},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tc.got()
			require.Nil(t, got)
			require.ErrorContains(t, err, tc.want)
		})
	}
}

func TestDecodeReturns(t *testing.T) {
	raw1, err := encoding.Hex.Decode("0x000000000000000000000000b458d6a3a77919449d03e7a6903c26827c1ec43f000000000000000000000000000000000000000000000000000000000000004000000000000000000000000000000000000000000000000000000000000000036574680000000000000000000000000000000000000000000000000000000000")
	require.NoError(t, err)
	parent, err := DecodeGetParent(raw1)
	require.NoError(t, err)
	require.True(t, parent.Registry.Equal(types.MustNewAddressFromHex("0xB458D6a3a77919449d03e7A6903C26827c1eC43f")))
	require.Equal(t, "eth", parent.Label)

	raw2, err := encoding.Hex.Decode("0x00000000000000000000000000000000000000000000000000000000000000400000000000000000000000004d7f0349dffb8e7bed9ffba1b9e45f7ecbd4f0f80000000000000000000000000000000000000000000000000000000000000000")
	require.NoError(t, err)
	uri, err := DecodeGetURI(raw2)
	require.NoError(t, err)
	require.Empty(t, uri.URI)
	require.True(t, uri.Renderer.Equal(types.MustNewAddressFromHex("0x4D7f0349DfFB8e7BeD9fFBA1B9e45f7ECBD4f0f8")))

	raw3, err := encoding.Hex.Decode("0x0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000006b3a271800000000000000000000000011111111111111111111111111111111111111113ab909183ce5dbec00bfe031c131ebe211dacb2b275c99d96167415d000000003ab909183ce5dbec00bfe031c131ebe211dacb2b275c99d96167415d00000000")
	require.NoError(t, err)
	state, err := DecodeGetState(raw3)
	require.NoError(t, err)
	require.Equal(t, StatusRegistered, state.Status)
	require.Equal(t, uint64(1798973208), state.Expiry)
	require.True(t, state.LatestOwner.Equal(types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")))
	require.Equal(t, "3ab909183ce5dbec00bfe031c131ebe211dacb2b275c99d96167415d00000000", state.TokenID.Text(16))
	require.Equal(t, "3ab909183ce5dbec00bfe031c131ebe211dacb2b275c99d96167415d00000000", state.Resource.Text(16))

	for word, want := range map[string]Status{
		"0x0000000000000000000000000000000000000000000000000000000000000000": StatusAvailable,
		"0x0000000000000000000000000000000000000000000000000000000000000001": StatusReserved,
		"0x0000000000000000000000000000000000000000000000000000000000000002": StatusRegistered,
	} {
		raw4, err := encoding.Hex.Decode(word)
		require.NoError(t, err)
		status, err := DecodeGetStatus(raw4)
		require.NoError(t, err)
		require.Equal(t, want, status)
	}

	raw5, err := encoding.Hex.Decode("0x3ab909183ce5dbec00bfe031c131ebe211dacb2b275c99d96167415d00000000")
	require.NoError(t, err)
	id, err := DecodeUint256(raw5)
	require.NoError(t, err)
	require.Equal(t, "3ab909183ce5dbec00bfe031c131ebe211dacb2b275c99d96167415d00000000", id.Text(16))

	raw6, err := encoding.Hex.Decode("0x000000000000000000000000000000000000000000000000000000006b3a2718")
	require.NoError(t, err)
	expiry, err := DecodeUint64(raw6)
	require.NoError(t, err)
	require.Equal(t, uint64(1798973208), expiry)

	raw7, err := encoding.Hex.Decode("0x000000000000000000000000ed8246ff02203a4d4cb262bd78beaa7408a57cae")
	require.NoError(t, err)
	addr, err := DecodeAddress(raw7)
	require.NoError(t, err)
	require.True(t, addr.Equal(types.MustNewAddressFromHex("0xed8246FF02203a4d4cb262bD78bEAA7408A57cAE")))

	raw8, err := encoding.Hex.Decode("0x0000000000000000000000000000000000000000000000000000000000000001")
	require.NoError(t, err)
	emancipated, err := DecodeBool(raw8)
	require.NoError(t, err)
	require.True(t, emancipated)
}

func TestStatusString(t *testing.T) {
	require.Equal(t, "AVAILABLE", StatusAvailable.String())
	require.Equal(t, "RESERVED", StatusReserved.String())
	require.Equal(t, "REGISTERED", StatusRegistered.String())
	require.Equal(t, "Status(3)", Status(3).String())
}

func TestDecodeReturnsRejectMalformedData(t *testing.T) {
	short := []byte{0x01}
	statusThree, err := encoding.Hex.Decode("0x0000000000000000000000000000000000000000000000000000000000000003")
	require.NoError(t, err)

	_, err = DecodeGetParent(short)
	require.ErrorContains(t, err, "permissionedregistry: decodeGetParent: ")
	_, err = DecodeGetURI(short)
	require.ErrorContains(t, err, "permissionedregistry: decodeGetURI: ")
	_, err = DecodeGetState(short)
	require.ErrorContains(t, err, "permissionedregistry: decodeGetState: ")
	_, err = DecodeGetStatus(short)
	require.ErrorContains(t, err, "permissionedregistry: decodeGetStatus: ")
	_, err = DecodeUint256(short)
	require.ErrorContains(t, err, "permissionedregistry: decodeUint256: ")
	_, err = DecodeUint64(short)
	require.ErrorContains(t, err, "permissionedregistry: decodeUint64: ")
	_, err = DecodeAddress(short)
	require.ErrorContains(t, err, "permissionedregistry: decodeAddress: ")
	_, err = DecodeBool(short)
	require.ErrorContains(t, err, "permissionedregistry: decodeBool: ")

	_, err = DecodeGetStatus(statusThree)
	require.EqualError(t, err, "permissionedregistry: decodeGetStatus: unknown status 3")
	raw10, err := encoding.Hex.Decode("0x0000000000000000000000000000000000000000000000000000000000000003000000000000000000000000000000000000000000000000000000006b3a2718000000000000000000000000111111111111111111111111111111111111111100000000000000000000000000000000000000000000000000000000000000010000000000000000000000000000000000000000000000000000000000000001")
	require.NoError(t, err)
	_, err = DecodeGetState(raw10)
	require.EqualError(t, err, "permissionedregistry: decodeGetState: unknown status 3")
}

func TestDecodeError(t *testing.T) {
	tests := []struct {
		name string
		data string
		want error
		msg  string
	}{
		{"LabelAlreadyRegistered", "0xdef545a40000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000000665766d6b69740000000000000000000000000000000000000000000000000000", ErrLabelAlreadyRegistered, "label already registered"},
		{"LabelAlreadyReserved", "0xf60759e00000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000000665766d6b69740000000000000000000000000000000000000000000000000000", ErrLabelAlreadyReserved, "label already reserved"},
		{"TransferUnsafeUntilRegistryIsEmancipated", "0x54838f98", ErrTransferUnsafeUntilRegistryIsEmancipated, "transfer unsafe until registry is emancipated"},
		{"LabelIsEmpty", "0xbf9a2740", ErrLabelIsEmpty, "label is empty"},
		{"LabelIsTooLong", "0xdab6c73c0000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000000665766d6b69740000000000000000000000000000000000000000000000000000", ErrLabelIsTooLong, "label is too long"},
		{"LabelExpired", "0xc44e23743ab909183ce5dbec00bfe031c131ebe211dacb2b275c99d96167415d00000000", ErrLabelExpired, "label expired: token 26561074693982588790181303877980380616157242561779433561062362624844986580992"},
		{"CannotReduceExpiry", "0x68c1425a000000000000000000000000000000000000000000000000000000006b3b7898000000000000000000000000000000000000000000000000000000006b3a2718", ErrCannotReduceExpiry, "cannot reduce expiry: 1798973208 < 1799059608"},
		{"CannotSetPastExpiry", "0xf1d446c30000000000000000000000000000000000000000000000000000000000000000", ErrCannotSetPastExpiry, "cannot set past expiry: 0"},
		{"TransferDisallowed", "0xe58f6d5a3ab909183ce5dbec00bfe031c131ebe211dacb2b275c99d96167415d000000000000000000000000000000001111111111111111111111111111111111111111", ErrTransferDisallowed, "transfer disallowed: token 26561074693982588790181303877980380616157242561779433561062362624844986580992 from 0x1111111111111111111111111111111111111111"},
		{"TransferUnsafeWithMultipleAssignees", "0x677f1c183ab909183ce5dbec00bfe031c131ebe211dacb2b275c99d96167415d000000000000000000000000000000001111111111111111111111111111111111111111", ErrTransferUnsafeWithMultipleAssignees, "transfer unsafe with multiple assignees: token 26561074693982588790181303877980380616157242561779433561062362624844986580992 from 0x1111111111111111111111111111111111111111"},
		{"LabelExpired truncated", "0xc44e2374", ErrLabelExpired, "label expired"},
		{"CannotReduceExpiry truncated", "0x68c1425a00", ErrCannotReduceExpiry, "cannot reduce expiry"},
		{"CannotSetPastExpiry truncated", "0xf1d446c3", ErrCannotSetPastExpiry, "cannot set past expiry"},
		{"TransferDisallowed truncated", "0xe58f6d5a", ErrTransferDisallowed, "transfer disallowed"},
		{"TransferUnsafeWithMultipleAssignees truncated", "0x677f1c18", ErrTransferUnsafeWithMultipleAssignees, "transfer unsafe with multiple assignees"},
		{"Error(string)", "0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000036e6f700000000000000000000000000000000000000000000000000000000000", ErrUnknown, "unknown revert: nop"},
		{"unknown selector", "0xdeadbeef", ErrUnknown, "unknown revert: 0xdeadbeef"},
		{"short", "0x0102", ErrUnknown, "unknown revert: 0x0102"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			raw11, err := encoding.Hex.Decode(tc.data)
			require.NoError(t, err)
			err = DecodeError(raw11)
			require.ErrorIs(t, err, tc.want)
			require.EqualError(t, err, tc.msg)
		})
	}
}

func TestDecodeErrorTypedFields(t *testing.T) {
	owner := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")

	raw12, err := encoding.Hex.Decode("0xc44e23743ab909183ce5dbec00bfe031c131ebe211dacb2b275c99d96167415d00000000")
	require.NoError(t, err)
	expired, ok := errors.AsType[*LabelExpiredError](DecodeError(raw12))
	require.True(t, ok)
	require.Equal(t, "3ab909183ce5dbec00bfe031c131ebe211dacb2b275c99d96167415d00000000", expired.TokenID.Text(16))

	raw13, err := encoding.Hex.Decode("0x68c1425a000000000000000000000000000000000000000000000000000000006b3b7898000000000000000000000000000000000000000000000000000000006b3a2718")
	require.NoError(t, err)
	reduce, ok := errors.AsType[*CannotReduceExpiryError](DecodeError(raw13))
	require.True(t, ok)
	require.Equal(t, uint64(1799059608), reduce.OldExpiry)
	require.Equal(t, uint64(1798973208), reduce.NewExpiry)

	raw14, err := encoding.Hex.Decode("0xf1d446c30000000000000000000000000000000000000000000000000000000000000000")
	require.NoError(t, err)
	past, ok := errors.AsType[*CannotSetPastExpiryError](DecodeError(raw14))
	require.True(t, ok)
	require.Zero(t, past.Expiry)

	raw15, err := encoding.Hex.Decode("0xe58f6d5a3ab909183ce5dbec00bfe031c131ebe211dacb2b275c99d96167415d000000000000000000000000000000001111111111111111111111111111111111111111")
	require.NoError(t, err)
	disallowed, ok := errors.AsType[*TransferError](DecodeError(raw15))
	require.True(t, ok)
	require.Equal(t, ErrTransferDisallowed, disallowed.Err)
	require.Equal(t, "3ab909183ce5dbec00bfe031c131ebe211dacb2b275c99d96167415d00000000", disallowed.TokenID.Text(16))
	require.True(t, disallowed.From.Equal(owner))
	require.NotErrorIs(t, disallowed, ErrTransferUnsafeWithMultipleAssignees)

	raw16, err := encoding.Hex.Decode("0x677f1c183ab909183ce5dbec00bfe031c131ebe211dacb2b275c99d96167415d000000000000000000000000000000001111111111111111111111111111111111111111")
	require.NoError(t, err)
	multiple, ok := errors.AsType[*TransferError](DecodeError(raw16))
	require.True(t, ok)
	require.Equal(t, ErrTransferUnsafeWithMultipleAssignees, multiple.Err)
	require.True(t, multiple.From.Equal(owner))
	require.NotErrorIs(t, multiple, ErrTransferDisallowed)
}

func TestMapRevertError(t *testing.T) {
	require.NoError(t, MapRevertError(nil))
	var success *rpc.ResponseError
	require.NoError(t, MapRevertError(success))

	plain := errors.New("dial tcp: connection refused")
	require.Equal(t, plain, MapRevertError(plain))

	for _, data := range []string{``, `"0x"`, `"0xzz"`, `"0xc44e"`, `{"x":1}`} {
		rpcErr := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(data)}
		require.Equal(t, rpcErr, MapRevertError(rpcErr), data)
	}

	var rpcErr *rpc.ResponseError

	reserved := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0xf60759e00000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000000665766d6b69740000000000000000000000000000000000000000000000000000"`)}
	mapped := MapRevertError(fmt.Errorf("rpc: eth_call: %w", reserved))
	require.ErrorIs(t, mapped, ErrLabelAlreadyReserved)
	require.ErrorAs(t, mapped, &rpcErr)
	require.ErrorContains(t, mapped, "label already reserved: rpc: eth_call: ")

	expired := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0xc44e23743ab909183ce5dbec00bfe031c131ebe211dacb2b275c99d96167415d00000000"`)}
	mapped = MapRevertError(expired)
	require.ErrorIs(t, mapped, ErrLabelExpired)
	_, ok := errors.AsType[*LabelExpiredError](mapped)
	require.True(t, ok)
	require.ErrorAs(t, mapped, &rpcErr)

	unauthorized := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x4b27a1333ab909183ce5dbec00bfe031c131ebe211dacb2b275c99d96167415d0000000000000000000000000000000000000000000000000000000000000000010000000000000000000000000000002222222222222222222222222222222222222222"`)}
	mapped = MapRevertError(unauthorized)
	require.ErrorIs(t, mapped, enhancedaccesscontrol.ErrUnauthorizedAccountRoles)
	require.NotErrorIs(t, mapped, ErrUnknown)
	roles, ok := errors.AsType[*enhancedaccesscontrol.AccountRolesError](mapped)
	require.True(t, ok)
	require.Equal(t, "1000000", roles.RoleBitmap.Text(16))
	require.ErrorAs(t, mapped, &rpcErr)

	missingApproval := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0xe237d92200000000000000000000000022222222222222222222222222222222222222220000000000000000000000001111111111111111111111111111111111111111"`)}
	mapped = MapRevertError(missingApproval)
	require.ErrorIs(t, mapped, erc1155.ErrMissingApprovalForAll)
	require.NotErrorIs(t, mapped, ErrUnknown)
	require.NotErrorIs(t, mapped, enhancedaccesscontrol.ErrUnknown)
	require.ErrorAs(t, mapped, &rpcErr)

	unknown := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0xdeadbeef"`)}
	mapped = MapRevertError(unknown)
	require.ErrorIs(t, mapped, ErrUnknown)
	require.NotErrorIs(t, mapped, enhancedaccesscontrol.ErrUnknown)
	require.EqualError(t, mapped, "unknown revert: 0xdeadbeef: "+unknown.Error())
}
