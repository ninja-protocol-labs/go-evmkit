package permissionedresolver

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
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc1967"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestInterfaceIDs(t *testing.T) {
	tests := []struct {
		name string
		got  [4]byte
		want string
	}{
		{"IPermissionedResolver", IPermissionedResolverID, "0x8c2427cc"},
		{"IPermissionedResolverInitializable", IPermissionedResolverInitializableID, "0x33cc44a0"},
		{"IABISetter", IABISetterID, "0xd26f550e"},
		{"IAddressSetter", IAddressSetterID, "0xb4436dde"},
		{"IContenthashSetter", IContenthashSetterID, "0xc5d7badd"},
		{"IDataSetter", IDataSetterID, "0xeb4b73bb"},
		{"IInterfaceSetter", IInterfaceSetterID, "0x9ce8c375"},
		{"INameSetter", INameSetterID, "0x0ce0112a"},
		{"ITextSetter", ITextSetterID, "0xc7279f88"},
		{"IExtendedResolver", IExtendedResolverID, "0x9061b923"},
		{"IERC7996", IERC7996ID, "0x582de3e7"},
		{"IMulticallable", IMulticallableID, "0x4fbf0433"},
		{"UUPSUpgradeable", UUPSUpgradeableID, "0xb0f3d367"},
		{"IProxyAuthorization", IProxyAuthorizationID, "0xf41a143d"},
		{"IContractNamer", IContractNamerID, "0x6f3ff726"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(tc.got[:]))
		})
	}

	require.Equal(t, IPermissionedResolverInitializableID, erc165.NewInterfaceID(initializeFn.Selector()))
	require.Equal(t, IABISetterID, erc165.NewInterfaceID(setABIFn.Selector()))
	require.Equal(t, IAddressSetterID, erc165.NewInterfaceID(setAddressFn.Selector()))
	require.Equal(t, IContenthashSetterID, erc165.NewInterfaceID(setContenthashFn.Selector()))
	require.Equal(t, IDataSetterID, erc165.NewInterfaceID(setDataFn.Selector()))
	require.Equal(t, IInterfaceSetterID, erc165.NewInterfaceID(setInterfaceFn.Selector()))
	require.Equal(t, INameSetterID, erc165.NewInterfaceID(setNameFn.Selector()))
	require.Equal(t, ITextSetterID, erc165.NewInterfaceID(setTextFn.Selector()))
	require.Equal(t, IExtendedResolverID, erc165.NewInterfaceID(resolveFn.Selector()))
	require.Equal(t, IERC7996ID, erc165.NewInterfaceID(supportsFeatureFn.Selector()))
	require.Equal(t, IProxyAuthorizationID, erc165.NewInterfaceID(canUpgradeFromFn.Selector()))
	require.Equal(t, IContractNamerID, erc165.NewInterfaceID(isContractNamerFn.Selector()))
	require.Equal(t, "0x96b62db8", encoding.Hex.EncodePrefixed(resolveMulticallFeature[:]))
}

func TestRoleNybbles(t *testing.T) {
	tests := []struct {
		name   string
		nybble uint
		want   string
	}{
		{"ROLE_SET_ADDRESS", RoleSetAddress, "1"},
		{"ROLE_SET_TEXT", RoleSetText, "10"},
		{"ROLE_SET_CONTENTHASH", RoleSetContenthash, "100"},
		{"ROLE_SET_ABI", RoleSetABI, "1000"},
		{"ROLE_SET_INTERFACE", RoleSetInterface, "10000"},
		{"ROLE_SET_NAME", RoleSetName, "100000"},
		{"ROLE_SET_DATA", RoleSetData, "1000000"},
		{"ROLE_LINK", RoleLink, "10000000"},
		{"ROLE_CAN_NAME", RoleCanName, "1000000000000000000000000000000"},
		{"ROLE_UPGRADE", RoleUpgrade, "10000000000000000000000000000000"},
		{"ROLE_SET_ADDRESS_ADMIN", RoleSetAddressAdmin, "100000000000000000000000000000000"},
		{"ROLE_SET_TEXT_ADMIN", RoleSetTextAdmin, "1000000000000000000000000000000000"},
		{"ROLE_SET_CONTENTHASH_ADMIN", RoleSetContenthashAdmin, "10000000000000000000000000000000000"},
		{"ROLE_SET_ABI_ADMIN", RoleSetABIAdmin, "100000000000000000000000000000000000"},
		{"ROLE_SET_INTERFACE_ADMIN", RoleSetInterfaceAdmin, "1000000000000000000000000000000000000"},
		{"ROLE_SET_NAME_ADMIN", RoleSetNameAdmin, "10000000000000000000000000000000000000"},
		{"ROLE_SET_DATA_ADMIN", RoleSetDataAdmin, "100000000000000000000000000000000000000"},
		{"ROLE_LINK_ADMIN", RoleLinkAdmin, "1000000000000000000000000000000000000000"},
		{"ROLE_CAN_NAME_ADMIN", RoleCanNameAdmin, "100000000000000000000000000000000000000000000000000000000000000"},
		{"ROLE_UPGRADE_ADMIN", RoleUpgradeAdmin, "1000000000000000000000000000000000000000000000000000000000000000"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, enhancedaccesscontrol.MustRoleBitmap(tc.nybble).Text(16))
		})
	}
}

func TestResources(t *testing.T) {
	require.Equal(t, "0xb68b5f5089998f2978a1dcc681e8ef27962b90d5c26c4c0b9c1945814ffa5ef0", encoding.Hex.EncodePrefixed(KeyResource("url").FillBytes(make([]byte, 32))))
	require.Equal(t, "0xd1f86c93d831119ad98fe983e643a7431e4ac992e3ead6e3007f4dd1adf66343", encoding.Hex.EncodePrefixed(KeyResource("avatar").FillBytes(make([]byte, 32))))
	require.Equal(t, "0xc6bb06cb7f92603de181bf256cd16846b93b752a170ff24824098b31aa008a7e", encoding.Hex.EncodePrefixed(NumberResource(60).FillBytes(make([]byte, 32))))
	require.Equal(t, "0xb10e2d527612073b26eecdfd717e6a320cf44b4afac2b0732d9fcbe2b7fa0cf6", encoding.Hex.EncodePrefixed(NumberResource(1).FillBytes(make([]byte, 32))))
	require.Equal(t, "0x9c71c307e9d8f8e0832d700582ffc921ebbd3bafe9dd110f65726dc5a219a435", encoding.Hex.EncodePrefixed(InterfaceResource([4]byte{0x01, 0xff, 0xc9, 0xa7}).FillBytes(make([]byte, 32))))
}

func TestNamehash(t *testing.T) {
	node, err := Namehash([]byte("\x06evmkit\x03eth\x00"))
	require.NoError(t, err)
	require.Equal(t, "0x8c32e785106ec66bca540065ce798347d1402b5aeb720902bbfa78c84f002c21", node.String())

	root, err := Namehash([]byte{0})
	require.NoError(t, err)
	require.Equal(t, "0x0000000000000000000000000000000000000000000000000000000000000000", root.String())

	for _, name := range [][]byte{nil, {0x01}, {0x03, 'e', 't', 'h'}, {0x00, 0x00}, {0x07, 'e', 'v', 'm', 'k', 'i', 't', 0x00}, {0x03, 'e', 't', 'h', 0x00, 0x00}} {
		got, err := Namehash(name)
		require.Nil(t, got)
		require.ErrorIs(t, err, ErrDNSDecodingFailed)
	}
}

func TestErrorSelectors(t *testing.T) {
	tests := []struct {
		name string
		got  abi.Selector
		want string
	}{
		{"InvalidRecord", errInvalidRecord.Selector(), "0xf2a3e8db"},
		{"UnsupportedResolverProfile", errUnsupportedResolverProfile.Selector(), "0x7b1c461b"},
		{"InvalidContentType", errInvalidContentType.Selector(), "0x5742bb26"},
		{"InvalidEVMAddress", errInvalidEVMAddress.Selector(), "0x8d666f60"},
		{"DNSDecodingFailed", errDNSDecodingFailed.Selector(), "0xba4adc23"},
		{"InvalidInitialization", errInvalidInitialization.Selector(), "0xf92ee8a9"},
		{"NotInitializing", errNotInitializing.Selector(), "0xd7e6bcf8"},
		{"AddressEmptyCode", errAddressEmptyCode.Selector(), "0x9996b315"},
		{"FailedCall", errFailedCall.Selector(), "0xd6bda275"},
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
		{"ResolverCreated", resolverCreatedEvent, "0xc565120216610bc78c877fe30511bff4fa0ef4ec2fa200861306d601ce9fe65b", 1},
		{"Linked", linkedEvent, "0x66fd1d4edf16fc35ee08adaecfdf6fd5f75283da903b50f642558d6e0ba630ff", 3},
		{"Cleared", clearedEvent, "0x6aa9b75b5139e8cd8f6d74d4d4d43cdd80d70cfc892d2f19dbd27539d3241661", 2},
		{"ResourceArgument", resourceArgumentEvent, "0x92e004abe10c8757cf5990633f6f6e2a40d9b458d29c9dace3fc41c953b46fc2", 2},
		{"ABIUpdated", abiUpdatedEvent, "0xf83617dd316efef30b8a8ad3bb258faba2a53bdfac3b18c462b9ce7a82cbfd31", 3},
		{"AddressUpdated", addressUpdatedEvent, "0x5856fffa4d8f7605f45813e1cc223ac63a6fa1f09ca60f0e6a6525317bc7fa41", 2},
		{"ContenthashUpdated", contenthashUpdatedEvent, "0x68b7ae5ba2c25f241afa460c505b3434dda69fa5d410efc6e0854ee62361950d", 2},
		{"DataUpdated", dataUpdatedEvent, "0xdbde59187c9a9313f0304849d2ec5200e67fb37bf090416487dae4b601ec3db5", 3},
		{"InterfaceUpdated", interfaceUpdatedEvent, "0x9bd94a259bca9da62eb1385d381c134ad632eda9e7e60d2abfd5c47f5590ee97", 3},
		{"NameUpdated", nameUpdatedEvent, "0x70a8f52a5cc7cf2d25e71645299888cb2ed1590225e7fca72f35ac61cf61d324", 2},
		{"TextUpdated", textUpdatedEvent, "0x14cf4389d9a790cb32a054e033d7e3d3b78119dee4fea3c0983aac1db3f54015", 3},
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
	name := []byte("\x06evmkit\x03eth\x00")
	node := types.MustNewHashFromHex("0x8c32e785106ec66bca540065ce798347d1402b5aeb720902bbfa78c84f002c21")
	account := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	implementer := types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")
	implementation := types.MustNewAddressFromHex("0x115eb53f0c60696633855f90b138178fb40b2b2c")
	setText, err := encoding.Hex.Decode("0xc7279f88000000000000000000000000000000000000000000000000000000000000006000000000000000000000000000000000000000000000000000000000000000a000000000000000000000000000000000000000000000000000000000000000e0000000000000000000000000000000000000000000000000000000000000000c0665766d6b697403657468000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000375726c0000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000001268747470733a2f2f65766d6b69742e6465760000000000000000000000000000")
	require.NoError(t, err)

	tests := []struct {
		name string
		got  func() ([]byte, error)
		want string
	}{
		{"setABI", func() ([]byte, error) { return EncodeSetABI(name, 1, []byte("{}")) }, "0xd26f550e0000000000000000000000000000000000000000000000000000000000000060000000000000000000000000000000000000000000000000000000000000000100000000000000000000000000000000000000000000000000000000000000a0000000000000000000000000000000000000000000000000000000000000000c0665766d6b69740365746800000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000027b7d000000000000000000000000000000000000000000000000000000000000"},
		{"setAddress", func() ([]byte, error) { return EncodeSetAddress(name, 60, account.Bytes()) }, "0xb4436dde0000000000000000000000000000000000000000000000000000000000000060000000000000000000000000000000000000000000000000000000000000003c00000000000000000000000000000000000000000000000000000000000000a0000000000000000000000000000000000000000000000000000000000000000c0665766d6b69740365746800000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000141111111111111111111111111111111111111111000000000000000000000000"},
		{"setContenthash", func() ([]byte, error) { return EncodeSetContenthash(name, []byte{0xe3, 0x01, 0x01, 0x70}) }, "0xc5d7badd00000000000000000000000000000000000000000000000000000000000000400000000000000000000000000000000000000000000000000000000000000080000000000000000000000000000000000000000000000000000000000000000c0665766d6b6974036574680000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000004e301017000000000000000000000000000000000000000000000000000000000"},
		{"setData", func() ([]byte, error) { return EncodeSetData(name, "avatar", []byte{0xca, 0xfe}) }, "0xeb4b73bb000000000000000000000000000000000000000000000000000000000000006000000000000000000000000000000000000000000000000000000000000000a000000000000000000000000000000000000000000000000000000000000000e0000000000000000000000000000000000000000000000000000000000000000c0665766d6b697403657468000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000661766174617200000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000002cafe000000000000000000000000000000000000000000000000000000000000"},
		{"setInterface", func() ([]byte, error) { return EncodeSetInterface(name, erc165.IERC165ID, implementer) }, "0x9ce8c375000000000000000000000000000000000000000000000000000000000000006001ffc9a7000000000000000000000000000000000000000000000000000000000000000000000000000000003333333333333333333333333333333333333333000000000000000000000000000000000000000000000000000000000000000c0665766d6b697403657468000000000000000000000000000000000000000000"},
		{"setName", func() ([]byte, error) { return EncodeSetName(name, "evmkit.eth") }, "0x0ce0112a00000000000000000000000000000000000000000000000000000000000000400000000000000000000000000000000000000000000000000000000000000080000000000000000000000000000000000000000000000000000000000000000c0665766d6b697403657468000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000a65766d6b69742e65746800000000000000000000000000000000000000000000"},
		{"setText", func() ([]byte, error) { return EncodeSetText(name, "url", "https://evmkit.dev") }, "0xc7279f88000000000000000000000000000000000000000000000000000000000000006000000000000000000000000000000000000000000000000000000000000000a000000000000000000000000000000000000000000000000000000000000000e0000000000000000000000000000000000000000000000000000000000000000c0665766d6b697403657468000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000375726c0000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000001268747470733a2f2f65766d6b69742e6465760000000000000000000000000000"},
		{"linkToNode", func() ([]byte, error) { return EncodeLinkToNode(name, node) }, "0x5d27b8e500000000000000000000000000000000000000000000000000000000000000408c32e785106ec66bca540065ce798347d1402b5aeb720902bbfa78c84f002c21000000000000000000000000000000000000000000000000000000000000000c0665766d6b697403657468000000000000000000000000000000000000000000"},
		{"linkToRecord", func() ([]byte, error) { return EncodeLinkToRecord(name, big.NewInt(2)) }, "0x3537809700000000000000000000000000000000000000000000000000000000000000400000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000c0665766d6b697403657468000000000000000000000000000000000000000000"},
		{"grantSetterRoles", func() ([]byte, error) { return EncodeGrantSetterRoles(setText, account) }, "0xccd3eaff000000000000000000000000000000000000000000000000000000000000004000000000000000000000000011111111111111111111111111111111111111110000000000000000000000000000000000000000000000000000000000000124c7279f88000000000000000000000000000000000000000000000000000000000000006000000000000000000000000000000000000000000000000000000000000000a000000000000000000000000000000000000000000000000000000000000000e0000000000000000000000000000000000000000000000000000000000000000c0665766d6b697403657468000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000375726c0000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000001268747470733a2f2f65766d6b69742e646576000000000000000000000000000000000000000000000000000000000000000000000000000000000000"},
		{"multicall", func() ([]byte, error) { return EncodeMulticall([][]byte{setText, {0x01}}) }, "0xac9650d800000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000004000000000000000000000000000000000000000000000000000000000000001a00000000000000000000000000000000000000000000000000000000000000124c7279f88000000000000000000000000000000000000000000000000000000000000006000000000000000000000000000000000000000000000000000000000000000a000000000000000000000000000000000000000000000000000000000000000e0000000000000000000000000000000000000000000000000000000000000000c0665766d6b697403657468000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000375726c0000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000001268747470733a2f2f65766d6b69742e64657600000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000010100000000000000000000000000000000000000000000000000000000000000"},
		{"multicallWithNodeCheck", func() ([]byte, error) { return EncodeMulticallWithNodeCheck(node, [][]byte{setText}) }, "0xe32954eb8c32e785106ec66bca540065ce798347d1402b5aeb720902bbfa78c84f002c210000000000000000000000000000000000000000000000000000000000000040000000000000000000000000000000000000000000000000000000000000000100000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000124c7279f88000000000000000000000000000000000000000000000000000000000000006000000000000000000000000000000000000000000000000000000000000000a000000000000000000000000000000000000000000000000000000000000000e0000000000000000000000000000000000000000000000000000000000000000c0665766d6b697403657468000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000375726c0000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000001268747470733a2f2f65766d6b69742e646576000000000000000000000000000000000000000000000000000000000000000000000000000000000000"},
		{"initialize", func() ([]byte, error) {
			return EncodeInitialize([]Grant{*NewGrant(account, big.NewInt(0x1111))}, [][]byte{setText})
		}, "0x33cc44a0000000000000000000000000000000000000000000000000000000000000004000000000000000000000000000000000000000000000000000000000000000a0000000000000000000000000000000000000000000000000000000000000000100000000000000000000000011111111111111111111111111111111111111110000000000000000000000000000000000000000000000000000000000001111000000000000000000000000000000000000000000000000000000000000000100000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000124c7279f88000000000000000000000000000000000000000000000000000000000000006000000000000000000000000000000000000000000000000000000000000000a000000000000000000000000000000000000000000000000000000000000000e0000000000000000000000000000000000000000000000000000000000000000c0665766d6b697403657468000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000375726c0000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000001268747470733a2f2f65766d6b69742e646576000000000000000000000000000000000000000000000000000000000000000000000000000000000000"},
		{"initialize empty", func() ([]byte, error) { return EncodeInitialize(nil, nil) }, "0x33cc44a00000000000000000000000000000000000000000000000000000000000000040000000000000000000000000000000000000000000000000000000000000006000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000"},
		{"resolve", func() ([]byte, error) {
			addr, err := encoding.Hex.Decode("0x3b3b57de8c32e785106ec66bca540065ce798347d1402b5aeb720902bbfa78c84f002c21")
			require.NoError(t, err)
			return EncodeResolve(name, addr)
		}, "0x9061b92300000000000000000000000000000000000000000000000000000000000000400000000000000000000000000000000000000000000000000000000000000080000000000000000000000000000000000000000000000000000000000000000c0665766d6b69740365746800000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000243b3b57de8c32e785106ec66bca540065ce798347d1402b5aeb720902bbfa78c84f002c2100000000000000000000000000000000000000000000000000000000"},
		{"data", func() ([]byte, error) { return EncodeData(node, "avatar") }, "0xecbfada38c32e785106ec66bca540065ce798347d1402b5aeb720902bbfa78c84f002c21000000000000000000000000000000000000000000000000000000000000004000000000000000000000000000000000000000000000000000000000000000066176617461720000000000000000000000000000000000000000000000000000"},
		{"hasAddr", func() ([]byte, error) { return EncodeHasAddr(node, 60) }, "0x32f111d78c32e785106ec66bca540065ce798347d1402b5aeb720902bbfa78c84f002c21000000000000000000000000000000000000000000000000000000000000003c"},
		{"interfaceImplementer", func() ([]byte, error) { return EncodeInterfaceImplementer(node, erc165.IERC165ID) }, "0x124a319c8c32e785106ec66bca540065ce798347d1402b5aeb720902bbfa78c84f002c2101ffc9a700000000000000000000000000000000000000000000000000000000"},
		{"getRecordCount", func() ([]byte, error) { return EncodeGetRecordCount(), nil }, "0xca267f28"},
		{"getRecordId", func() ([]byte, error) { return EncodeGetRecordID(node) }, "0xfaf100868c32e785106ec66bca540065ce798347d1402b5aeb720902bbfa78c84f002c21"},
		{"decodeSetter", func() ([]byte, error) { return EncodeDecodeSetter(setText) }, "0x18308aef00000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000124c7279f88000000000000000000000000000000000000000000000000000000000000006000000000000000000000000000000000000000000000000000000000000000a000000000000000000000000000000000000000000000000000000000000000e0000000000000000000000000000000000000000000000000000000000000000c0665766d6b697403657468000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000375726c0000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000001268747470733a2f2f65766d6b69742e646576000000000000000000000000000000000000000000000000000000000000000000000000000000000000"},
		{"isContractNamer", func() ([]byte, error) { return EncodeIsContractNamer(account) }, "0x6f3ff7260000000000000000000000001111111111111111111111111111111111111111"},
		{"supportsFeature", func() ([]byte, error) { return EncodeSupportsFeature(ResolveMulticallFeature()) }, "0x582de3e796b62db800000000000000000000000000000000000000000000000000000000"},
		{"canUpgradeFrom", func() ([]byte, error) { return EncodeCanUpgradeFrom(implementation) }, "0xf41a143d000000000000000000000000115eb53f0c60696633855f90b138178fb40b2b2c"},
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
	name := []byte("\x06evmkit\x03eth\x00")
	account := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	tooBig := new(big.Int).Lsh(big.NewInt(1), 256)
	negative := big.NewInt(-1)

	tests := []struct {
		name string
		got  func() ([]byte, error)
		want string
	}{
		{"setInterface nil implementer", func() ([]byte, error) { return EncodeSetInterface(name, erc165.InterfaceID{}, nil) }, "permissionedresolver: encodeSetInterface: "},
		{"linkToNode nil node", func() ([]byte, error) { return EncodeLinkToNode(name, nil) }, "permissionedresolver: encodeLinkToNode: node is nil"},
		{"linkToRecord overflow", func() ([]byte, error) { return EncodeLinkToRecord(name, tooBig) }, "permissionedresolver: encodeLinkToRecord: "},
		{"linkToRecord negative", func() ([]byte, error) { return EncodeLinkToRecord(name, negative) }, "permissionedresolver: encodeLinkToRecord: "},
		{"linkToRecord nil", func() ([]byte, error) { return EncodeLinkToRecord(name, nil) }, "permissionedresolver: encodeLinkToRecord: "},
		{"grantSetterRoles nil account", func() ([]byte, error) { return EncodeGrantSetterRoles([]byte{0x01}, nil) }, "permissionedresolver: encodeGrantSetterRoles: "},
		{"multicallWithNodeCheck nil node", func() ([]byte, error) { return EncodeMulticallWithNodeCheck(nil, nil) }, "permissionedresolver: encodeMulticallWithNodeCheck: node is nil"},
		{"initialize nil account", func() ([]byte, error) { return EncodeInitialize([]Grant{*NewGrant(nil, big.NewInt(1))}, nil) }, "permissionedresolver: encodeInitialize: "},
		{"initialize overflow", func() ([]byte, error) { return EncodeInitialize([]Grant{*NewGrant(account, tooBig)}, nil) }, "permissionedresolver: encodeInitialize: "},
		{"data nil node", func() ([]byte, error) { return EncodeData(nil, "avatar") }, "permissionedresolver: encodeData: node is nil"},
		{"hasAddr nil node", func() ([]byte, error) { return EncodeHasAddr(nil, 60) }, "permissionedresolver: encodeHasAddr: node is nil"},
		{"interfaceImplementer nil node", func() ([]byte, error) { return EncodeInterfaceImplementer(nil, erc165.InterfaceID{}) }, "permissionedresolver: encodeInterfaceImplementer: node is nil"},
		{"getRecordId nil node", func() ([]byte, error) { return EncodeGetRecordID(nil) }, "permissionedresolver: encodeGetRecordID: node is nil"},
		{"isContractNamer nil namer", func() ([]byte, error) { return EncodeIsContractNamer(nil) }, "permissionedresolver: encodeIsContractNamer: "},
		{"canUpgradeFrom nil previous", func() ([]byte, error) { return EncodeCanUpgradeFrom(nil) }, "permissionedresolver: encodeCanUpgradeFrom: "},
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
	resolved, err := encoding.Hex.Decode("0x000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000200000000000000000000000001111111111111111111111111111111111111111")
	require.NoError(t, err)
	inner, err := DecodeResolve(resolved)
	require.NoError(t, err)
	require.Equal(t, "0x0000000000000000000000001111111111111111111111111111111111111111", encoding.Hex.EncodePrefixed(inner))

	multicall, err := encoding.Hex.Decode("0x0000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000400000000000000000000000000000000000000000000000000000000000000080000000000000000000000000000000000000000000000000000000000000000101000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000")
	require.NoError(t, err)
	results, err := DecodeMulticall(multicall)
	require.NoError(t, err)
	require.Equal(t, [][]byte{{0x01}, {}}, results)

	setter, err := encoding.Hex.Decode("0x0000000000000000000000000000000000000000000000000000000000000060b68b5f5089998f2978a1dcc681e8ef27962b90d5c26c4c0b9c1945814ffa5ef00000000000000000000000000000000000000000000000000000000000000010000000000000000000000000000000000000000000000000000000000000000375726c0000000000000000000000000000000000000000000000000000000000")
	require.NoError(t, err)
	roles, err := DecodeDecodeSetter(setter)
	require.NoError(t, err)
	require.Equal(t, []byte("url"), roles.Arg)
	require.Equal(t, KeyResource("url"), roles.Resource)
	require.Equal(t, enhancedaccesscontrol.MustRoleBitmap(RoleSetText), roles.RoleBitmap)

	data, err := encoding.Hex.Decode("0x00000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000002cafe000000000000000000000000000000000000000000000000000000000000")
	require.NoError(t, err)
	value, err := DecodeData(data)
	require.NoError(t, err)
	require.Equal(t, []byte{0xca, 0xfe}, value)

	count, err := encoding.Hex.Decode("0x0000000000000000000000000000000000000000000000000000000000000002")
	require.NoError(t, err)
	n, err := DecodeUint256(count)
	require.NoError(t, err)
	require.Equal(t, int64(2), n.Int64())

	flag, err := encoding.Hex.Decode("0x0000000000000000000000000000000000000000000000000000000000000001")
	require.NoError(t, err)
	ok, err := DecodeBool(flag)
	require.NoError(t, err)
	require.True(t, ok)

	addr, err := encoding.Hex.Decode("0x0000000000000000000000003333333333333333333333333333333333333333")
	require.NoError(t, err)
	implementer, err := DecodeAddress(addr)
	require.NoError(t, err)
	require.True(t, implementer.Equal(types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")))
}

func TestDecodeReturnsRejectMalformedData(t *testing.T) {
	short := []byte{0x01}
	dirtyBool, err := encoding.Hex.Decode("0x0000000000000000000000000000000000000000000000000000000000000002")
	require.NoError(t, err)

	_, err = DecodeResolve(short)
	require.ErrorContains(t, err, "permissionedresolver: decodeResolve: ")
	_, err = DecodeMulticall(short)
	require.ErrorContains(t, err, "permissionedresolver: decodeMulticall: ")
	_, err = DecodeDecodeSetter(short)
	require.ErrorContains(t, err, "permissionedresolver: decodeDecodeSetter: ")
	_, err = DecodeData(short)
	require.ErrorContains(t, err, "permissionedresolver: decodeData: ")
	_, err = DecodeUint256(short)
	require.ErrorContains(t, err, "permissionedresolver: decodeUint256: ")
	_, err = DecodeBool(dirtyBool)
	require.ErrorContains(t, err, "permissionedresolver: decodeBool: ")
	_, err = DecodeAddress(short)
	require.ErrorContains(t, err, "permissionedresolver: decodeAddress: ")
}

func TestDecodeError(t *testing.T) {
	tests := []struct {
		name string
		data string
		want error
		msg  string
	}{
		{"InvalidRecord", "0xf2a3e8db", ErrInvalidRecord, "invalid record"},
		{"InvalidInitialization", "0xf92ee8a9", ErrInvalidInitialization, "invalid initialization"},
		{"NotInitializing", "0xd7e6bcf8", ErrNotInitializing, "not initializing"},
		{"FailedCall", "0xd6bda275", ErrFailedCall, "failed call"},
		{"AddressEmptyCode", "0x9996b3150000000000000000000000001111111111111111111111111111111111111111", ErrAddressEmptyCode, "address has no code"},
		{"UnsupportedResolverProfile", "0x7b1c461b0ce0112a00000000000000000000000000000000000000000000000000000000", ErrUnsupportedResolverProfile, "unsupported resolver profile: 0x0ce0112a"},
		{"InvalidContentType", "0x5742bb260000000000000000000000000000000000000000000000000000000000000003", ErrInvalidContentType, "invalid content type: 3"},
		{"InvalidEVMAddress", "0x8d666f60000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000011100000000000000000000000000000000000000000000000000000000000000", ErrInvalidEVMAddress, "invalid evm address: 0x11"},
		{"DNSDecodingFailed", "0xba4adc23000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000010100000000000000000000000000000000000000000000000000000000000000", ErrDNSDecodingFailed, "dns decoding failed: 0x01"},
		{"UnsupportedResolverProfile truncated", "0x7b1c461b", ErrUnsupportedResolverProfile, "unsupported resolver profile"},
		{"InvalidContentType truncated", "0x5742bb2600", ErrInvalidContentType, "invalid content type"},
		{"InvalidEVMAddress truncated", "0x8d666f60", ErrInvalidEVMAddress, "invalid evm address"},
		{"DNSDecodingFailed truncated", "0xba4adc23", ErrDNSDecodingFailed, "dns decoding failed"},
		{"Error(string)", "0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000036e6f700000000000000000000000000000000000000000000000000000000000", ErrUnknown, "unknown revert: nop"},
		{"unknown selector", "0xdeadbeef", ErrUnknown, "unknown revert: 0xdeadbeef"},
		{"short", "0x0102", ErrUnknown, "unknown revert: 0x0102"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			raw, err := encoding.Hex.Decode(tc.data)
			require.NoError(t, err)
			err = DecodeError(raw)
			require.ErrorIs(t, err, tc.want)
			require.EqualError(t, err, tc.msg)
		})
	}
}

func TestDecodeErrorTypedFields(t *testing.T) {
	raw1, err := encoding.Hex.Decode("0x7b1c461b0ce0112a00000000000000000000000000000000000000000000000000000000")
	require.NoError(t, err)
	profile, ok := errors.AsType[*UnsupportedProfileError](DecodeError(raw1))
	require.True(t, ok)
	require.Equal(t, [4]byte(INameSetterID), profile.Selector)

	raw2, err := encoding.Hex.Decode("0x5742bb260000000000000000000000000000000000000000000000000000000000000003")
	require.NoError(t, err)
	contentType, ok := errors.AsType[*InvalidContentTypeError](DecodeError(raw2))
	require.True(t, ok)
	require.Equal(t, int64(3), contentType.ContentType.Int64())

	raw3, err := encoding.Hex.Decode("0x8d666f60000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000011100000000000000000000000000000000000000000000000000000000000000")
	require.NoError(t, err)
	evm, ok := errors.AsType[*BytesError](DecodeError(raw3))
	require.True(t, ok)
	require.Equal(t, ErrInvalidEVMAddress, evm.Err)
	require.Equal(t, []byte{0x11}, evm.Value)
	require.NotErrorIs(t, evm, ErrDNSDecodingFailed)

	raw4, err := encoding.Hex.Decode("0xba4adc23000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000010100000000000000000000000000000000000000000000000000000000000000")
	require.NoError(t, err)
	dns, ok := errors.AsType[*BytesError](DecodeError(raw4))
	require.True(t, ok)
	require.Equal(t, ErrDNSDecodingFailed, dns.Err)
	require.Equal(t, []byte{0x01}, dns.Value)
	require.NotErrorIs(t, dns, ErrInvalidEVMAddress)
}

func TestMapRevertError(t *testing.T) {
	require.NoError(t, MapRevertError(nil))
	var success *rpc.ResponseError
	require.NoError(t, MapRevertError(success))

	plain := errors.New("dial tcp: connection refused")
	require.Equal(t, plain, MapRevertError(plain))

	for _, data := range []string{``, `"0x"`, `"0xzz"`, `"0xf2a3"`, `{"x":1}`} {
		rpcErr := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(data)}
		require.Equal(t, rpcErr, MapRevertError(rpcErr), data)
	}

	var rpcErr *rpc.ResponseError

	invalid := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0xf2a3e8db"`)}
	mapped := MapRevertError(fmt.Errorf("rpc: eth_call: %w", invalid))
	require.ErrorIs(t, mapped, ErrInvalidRecord)
	require.ErrorAs(t, mapped, &rpcErr)
	require.ErrorContains(t, mapped, "invalid record: rpc: eth_call: ")

	profile := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x7b1c461b0ce0112a00000000000000000000000000000000000000000000000000000000"`)}
	mapped = MapRevertError(profile)
	require.ErrorIs(t, mapped, ErrUnsupportedResolverProfile)
	_, ok := errors.AsType[*UnsupportedProfileError](mapped)
	require.True(t, ok)
	require.ErrorAs(t, mapped, &rpcErr)

	unauthorized := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x4b27a133b68b5f5089998f2978a1dcc681e8ef27962b90d5c26c4c0b9c1945814ffa5ef000000000000000000000000000000000000000000000000000000000000000100000000000000000000000001111111111111111111111111111111111111111"`)}
	mapped = MapRevertError(unauthorized)
	require.ErrorIs(t, mapped, enhancedaccesscontrol.ErrUnauthorizedAccountRoles)
	require.NotErrorIs(t, mapped, ErrUnknown)
	roles, ok := errors.AsType[*enhancedaccesscontrol.AccountRolesError](mapped)
	require.True(t, ok)
	require.Equal(t, "10", roles.RoleBitmap.Text(16))
	require.Equal(t, KeyResource("url"), roles.Resource)
	require.ErrorAs(t, mapped, &rpcErr)

	uups := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0xe07c8dba"`)}
	mapped = MapRevertError(uups)
	require.ErrorIs(t, mapped, erc1967.ErrUUPSUnauthorizedCallContext)
	require.NotErrorIs(t, mapped, ErrUnknown)
	require.NotErrorIs(t, mapped, enhancedaccesscontrol.ErrUnknown)
	require.ErrorAs(t, mapped, &rpcErr)

	unknown := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0xdeadbeef"`)}
	mapped = MapRevertError(unknown)
	require.ErrorIs(t, mapped, ErrUnknown)
	require.NotErrorIs(t, mapped, enhancedaccesscontrol.ErrUnknown)
	require.NotErrorIs(t, mapped, erc1967.ErrUnknown)
	require.EqualError(t, mapped, "unknown revert: 0xdeadbeef: "+unknown.Error())
}

func TestConstantsReturnCopies(t *testing.T) {
	resolveMulticallFeatureCopy := ResolveMulticallFeature()
	resolveMulticallFeatureCopy[0] ^= 0xff
	require.NotEqual(t, resolveMulticallFeatureCopy, ResolveMulticallFeature())
}
