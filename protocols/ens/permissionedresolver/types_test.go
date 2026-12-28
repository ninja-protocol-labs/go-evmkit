package permissionedresolver

import (
	"errors"
	"math/big"
	"testing"

	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestRequestConstructors(t *testing.T) {
	contract := types.MustNewAddressFromHex("0xeEef3e194152b4AE160c3bdE7eEdE0be2D69c40a")
	account := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	node := types.MustNewHashFromHex("0x8c32e785106ec66bca540065ce798347d1402b5aeb720902bbfa78c84f002c21")
	name := []byte("\x06evmkit\x03eth\x00")
	data := []byte{0x01}
	iface := erc165.IERC165ID

	require.Equal(t, &ContractRequest{Contract: contract}, NewContractRequest(contract))
	require.Equal(t, &NameRequest{Contract: contract, Name: name}, NewNameRequest(contract, name))
	require.Equal(t, &CoinRequest{Contract: contract, Name: name, CoinType: 60}, NewCoinRequest(contract, name, 60))
	require.Equal(t, &KeyRequest{Contract: contract, Name: name, Key: "url"}, NewKeyRequest(contract, name, "url"))
	require.Equal(t, &ContentTypesRequest{Contract: contract, Name: name, ContentTypes: 5}, NewContentTypesRequest(contract, name, 5))
	require.Equal(t, &InterfaceRequest{Contract: contract, Name: name, InterfaceID: iface}, NewInterfaceRequest(contract, name, iface))
	require.Equal(t, &ResolveRequest{Contract: contract, Name: name, Data: data}, NewResolveRequest(contract, name, data))
	require.Equal(t, &ResolveMulticallRequest{Contract: contract, Name: name, Calls: [][]byte{data}}, NewResolveMulticallRequest(contract, name, [][]byte{data}))
	require.Equal(t, &NodeRequest{Contract: contract, Node: node}, NewNodeRequest(contract, node))
	require.Equal(t, &SetterRequest{Contract: contract, Setter: data}, NewSetterRequest(contract, data))
	require.Equal(t, &NamerRequest{Contract: contract, Namer: account}, NewNamerRequest(contract, account))
	require.Equal(t, &FeatureRequest{Contract: contract, Feature: ResolveMulticallFeature()}, NewFeatureRequest(contract, ResolveMulticallFeature()))
	require.Equal(t, &UpgradeFromRequest{Contract: contract, Previous: account}, NewUpgradeFromRequest(contract, account))
	require.Equal(t, &SetABIRequest{Contract: contract, Name: name, ContentType: 1, Data: data}, NewSetABIRequest(contract, name, 1, data))
	require.Equal(t, &SetAddressRequest{Contract: contract, Name: name, CoinType: 60, Address: account.Bytes()}, NewSetAddressRequest(contract, name, 60, account.Bytes()))
	require.Equal(t, &SetContenthashRequest{Contract: contract, Name: name, Hash: data}, NewSetContenthashRequest(contract, name, data))
	require.Equal(t, &SetDataRequest{Contract: contract, Name: name, Key: "avatar", Value: data}, NewSetDataRequest(contract, name, "avatar", data))
	require.Equal(t, &SetInterfaceRequest{Contract: contract, Name: name, InterfaceID: iface, Implementer: account}, NewSetInterfaceRequest(contract, name, iface, account))
	require.Equal(t, &SetNameRequest{Contract: contract, Name: name, PrimaryName: "evmkit.eth"}, NewSetNameRequest(contract, name, "evmkit.eth"))
	require.Equal(t, &SetTextRequest{Contract: contract, Name: name, Key: "url", Value: "https://evmkit.dev"}, NewSetTextRequest(contract, name, "url", "https://evmkit.dev"))
	require.Equal(t, &LinkToNodeRequest{Contract: contract, Name: name, Node: node}, NewLinkToNodeRequest(contract, name, node))
	require.Equal(t, &LinkToRecordRequest{Contract: contract, Name: name, RecordID: big.NewInt(2)}, NewLinkToRecordRequest(contract, name, big.NewInt(2)))
	require.Equal(t, &GrantSetterRolesRequest{Contract: contract, Setter: data, Account: account}, NewGrantSetterRolesRequest(contract, data, account))
	require.Equal(t, &InitializeRequest{Contract: contract, Grants: []Grant{*NewGrant(account, big.NewInt(1))}, Calls: [][]byte{data}}, NewInitializeRequest(contract, []Grant{*NewGrant(account, big.NewInt(1))}, [][]byte{data}))
	require.Equal(t, &MulticallRequest{Contract: contract, Calls: [][]byte{data}}, NewMulticallRequest(contract, [][]byte{data}))
	require.Equal(t, &MulticallWithNodeCheckRequest{Contract: contract, Node: node, Calls: [][]byte{data}}, NewMulticallWithNodeCheckRequest(contract, node, [][]byte{data}))
}

func TestResultAndEventConstructors(t *testing.T) {
	contract := types.MustNewAddressFromHex("0xeEef3e194152b4AE160c3bdE7eEdE0be2D69c40a")
	account := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	hash := types.MustNewHashFromHex("0x8c32e785106ec66bca540065ce798347d1402b5aeb720902bbfa78c84f002c21")
	iface := erc165.IERC165ID

	require.Equal(t, &Grant{Account: account, RoleBitmap: big.NewInt(1)}, NewGrant(account, big.NewInt(1)))
	require.Equal(t, &SetterRoles{Arg: []byte("url"), Resource: big.NewInt(2), RoleBitmap: big.NewInt(16)}, NewSetterRoles([]byte("url"), big.NewInt(2), big.NewInt(16)))
	require.Equal(t, &ABIRecord{ContentType: big.NewInt(1), Data: []byte("{}")}, NewABIRecord(big.NewInt(1), []byte("{}")))
	require.Equal(t, &ResolverCreatedEvent{Contract: contract}, NewResolverCreatedEvent(contract))
	require.Equal(t, &LinkedEvent{Contract: contract, RecordID: big.NewInt(1), Node: hash, Name: []byte{0}}, NewLinkedEvent(contract, big.NewInt(1), hash, []byte{0}))
	require.Equal(t, &ClearedEvent{Contract: contract, RecordID: big.NewInt(1)}, NewClearedEvent(contract, big.NewInt(1)))
	require.Equal(t, &ResourceArgumentEvent{Contract: contract, Resource: big.NewInt(2), Arg: []byte("url")}, NewResourceArgumentEvent(contract, big.NewInt(2), []byte("url")))
	require.Equal(t, &ABIUpdatedEvent{Contract: contract, RecordID: big.NewInt(1), ContentType: big.NewInt(4)}, NewABIUpdatedEvent(contract, big.NewInt(1), big.NewInt(4)))
	require.Equal(t, &AddressUpdatedEvent{Contract: contract, RecordID: big.NewInt(1), CoinType: big.NewInt(60), Address: account.Bytes()}, NewAddressUpdatedEvent(contract, big.NewInt(1), big.NewInt(60), account.Bytes()))
	require.Equal(t, &ContenthashUpdatedEvent{Contract: contract, RecordID: big.NewInt(1), Hash: []byte{0xe3}}, NewContenthashUpdatedEvent(contract, big.NewInt(1), []byte{0xe3}))
	require.Equal(t, &DataUpdatedEvent{Contract: contract, RecordID: big.NewInt(1), KeyHash: hash, Key: "avatar", Value: []byte{0xca}}, NewDataUpdatedEvent(contract, big.NewInt(1), hash, "avatar", []byte{0xca}))
	require.Equal(t, &InterfaceUpdatedEvent{Contract: contract, RecordID: big.NewInt(1), InterfaceID: iface, Implementer: account}, NewInterfaceUpdatedEvent(contract, big.NewInt(1), iface, account))
	require.Equal(t, &NameUpdatedEvent{Contract: contract, RecordID: big.NewInt(1), PrimaryName: "evmkit.eth"}, NewNameUpdatedEvent(contract, big.NewInt(1), "evmkit.eth"))
	require.Equal(t, &TextUpdatedEvent{Contract: contract, RecordID: big.NewInt(1), KeyHash: hash, Key: "url", Value: "x"}, NewTextUpdatedEvent(contract, big.NewInt(1), hash, "url", "x"))
}

func TestValidate(t *testing.T) {
	contract := types.MustNewAddressFromHex("0xeEef3e194152b4AE160c3bdE7eEdE0be2D69c40a")
	account := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	node := types.MustNewHashFromHex("0x8c32e785106ec66bca540065ce798347d1402b5aeb720902bbfa78c84f002c21")
	name := []byte("\x06evmkit\x03eth\x00")
	data := []byte{0x01}

	tests := []struct {
		name string
		req  interface{ Validate() error }
		want string
	}{
		{"contract ok", NewContractRequest(contract), ""},
		{"contract nil request", (*ContractRequest)(nil), "invalid request: request is nil"},
		{"contract nil contract", NewContractRequest(nil), "invalid request: contract is nil"},

		{"name ok", NewNameRequest(contract, name), ""},
		{"name nil request", (*NameRequest)(nil), "invalid request: request is nil"},
		{"name nil contract", NewNameRequest(nil, name), "invalid request: contract is nil"},
		{"name empty name", NewNameRequest(contract, nil), "invalid request: name is empty"},

		{"coin ok", NewCoinRequest(contract, name, 60), ""},
		{"coin nil request", (*CoinRequest)(nil), "invalid request: request is nil"},
		{"coin nil contract", NewCoinRequest(nil, name, 60), "invalid request: contract is nil"},
		{"coin empty name", NewCoinRequest(contract, nil, 60), "invalid request: name is empty"},

		{"key ok", NewKeyRequest(contract, name, "url"), ""},
		{"key nil request", (*KeyRequest)(nil), "invalid request: request is nil"},
		{"key nil contract", NewKeyRequest(nil, name, "url"), "invalid request: contract is nil"},
		{"key empty name", NewKeyRequest(contract, nil, "url"), "invalid request: name is empty"},

		{"content types ok", NewContentTypesRequest(contract, name, 0), ""},
		{"content types nil request", (*ContentTypesRequest)(nil), "invalid request: request is nil"},
		{"content types nil contract", NewContentTypesRequest(nil, name, 0), "invalid request: contract is nil"},
		{"content types empty name", NewContentTypesRequest(contract, nil, 0), "invalid request: name is empty"},

		{"interface ok", NewInterfaceRequest(contract, name, erc165.InterfaceID{}), ""},
		{"interface nil request", (*InterfaceRequest)(nil), "invalid request: request is nil"},
		{"interface nil contract", NewInterfaceRequest(nil, name, erc165.InterfaceID{}), "invalid request: contract is nil"},
		{"interface empty name", NewInterfaceRequest(contract, nil, erc165.InterfaceID{}), "invalid request: name is empty"},

		{"resolve ok", NewResolveRequest(contract, name, data), ""},
		{"resolve nil request", (*ResolveRequest)(nil), "invalid request: request is nil"},
		{"resolve nil contract", NewResolveRequest(nil, name, data), "invalid request: contract is nil"},
		{"resolve empty name", NewResolveRequest(contract, nil, data), "invalid request: name is empty"},
		{"resolve empty data", NewResolveRequest(contract, name, nil), "invalid request: data is empty"},

		{"resolve multicall ok", NewResolveMulticallRequest(contract, name, [][]byte{data}), ""},
		{"resolve multicall nil request", (*ResolveMulticallRequest)(nil), "invalid request: request is nil"},
		{"resolve multicall nil contract", NewResolveMulticallRequest(nil, name, [][]byte{data}), "invalid request: contract is nil"},
		{"resolve multicall empty name", NewResolveMulticallRequest(contract, nil, [][]byte{data}), "invalid request: name is empty"},
		{"resolve multicall empty calls", NewResolveMulticallRequest(contract, name, nil), "invalid request: calls is empty"},
		{"resolve multicall empty call", NewResolveMulticallRequest(contract, name, [][]byte{data, {}}), "invalid request: calls[1] is empty"},

		{"node ok", NewNodeRequest(contract, node), ""},
		{"node nil request", (*NodeRequest)(nil), "invalid request: request is nil"},
		{"node nil contract", NewNodeRequest(nil, node), "invalid request: contract is nil"},
		{"node nil node", NewNodeRequest(contract, nil), "invalid request: node is nil"},

		{"setter ok", NewSetterRequest(contract, data), ""},
		{"setter nil request", (*SetterRequest)(nil), "invalid request: request is nil"},
		{"setter nil contract", NewSetterRequest(nil, data), "invalid request: contract is nil"},
		{"setter empty setter", NewSetterRequest(contract, nil), "invalid request: setter is empty"},

		{"namer ok", NewNamerRequest(contract, account), ""},
		{"namer nil request", (*NamerRequest)(nil), "invalid request: request is nil"},
		{"namer nil contract", NewNamerRequest(nil, account), "invalid request: contract is nil"},
		{"namer nil namer", NewNamerRequest(contract, nil), "invalid request: namer is nil"},

		{"feature ok", NewFeatureRequest(contract, [4]byte{}), ""},
		{"feature nil request", (*FeatureRequest)(nil), "invalid request: request is nil"},
		{"feature nil contract", NewFeatureRequest(nil, [4]byte{}), "invalid request: contract is nil"},

		{"upgrade from ok", NewUpgradeFromRequest(contract, account), ""},
		{"upgrade from nil request", (*UpgradeFromRequest)(nil), "invalid request: request is nil"},
		{"upgrade from nil contract", NewUpgradeFromRequest(nil, account), "invalid request: contract is nil"},
		{"upgrade from nil previous", NewUpgradeFromRequest(contract, nil), "invalid request: previous is nil"},

		{"set abi ok", NewSetABIRequest(contract, name, 1, nil), ""},
		{"set abi nil request", (*SetABIRequest)(nil), "invalid request: request is nil"},
		{"set abi nil contract", NewSetABIRequest(nil, name, 1, nil), "invalid request: contract is nil"},
		{"set abi empty name", NewSetABIRequest(contract, nil, 1, nil), "invalid request: name is empty"},

		{"set address ok", NewSetAddressRequest(contract, name, 60, nil), ""},
		{"set address nil request", (*SetAddressRequest)(nil), "invalid request: request is nil"},
		{"set address nil contract", NewSetAddressRequest(nil, name, 60, nil), "invalid request: contract is nil"},
		{"set address empty name", NewSetAddressRequest(contract, nil, 60, nil), "invalid request: name is empty"},

		{"set contenthash ok", NewSetContenthashRequest(contract, name, nil), ""},
		{"set contenthash nil request", (*SetContenthashRequest)(nil), "invalid request: request is nil"},
		{"set contenthash nil contract", NewSetContenthashRequest(nil, name, nil), "invalid request: contract is nil"},
		{"set contenthash empty name", NewSetContenthashRequest(contract, nil, nil), "invalid request: name is empty"},

		{"set data ok", NewSetDataRequest(contract, name, "", nil), ""},
		{"set data nil request", (*SetDataRequest)(nil), "invalid request: request is nil"},
		{"set data nil contract", NewSetDataRequest(nil, name, "", nil), "invalid request: contract is nil"},
		{"set data empty name", NewSetDataRequest(contract, nil, "", nil), "invalid request: name is empty"},

		{"set interface ok", NewSetInterfaceRequest(contract, name, erc165.InterfaceID{}, types.ZeroAddress()), ""},
		{"set interface nil request", (*SetInterfaceRequest)(nil), "invalid request: request is nil"},
		{"set interface nil contract", NewSetInterfaceRequest(nil, name, erc165.InterfaceID{}, types.ZeroAddress()), "invalid request: contract is nil"},
		{"set interface empty name", NewSetInterfaceRequest(contract, nil, erc165.InterfaceID{}, types.ZeroAddress()), "invalid request: name is empty"},
		{"set interface nil implementer", NewSetInterfaceRequest(contract, name, erc165.InterfaceID{}, nil), "invalid request: implementer is nil"},

		{"set name ok", NewSetNameRequest(contract, name, ""), ""},
		{"set name nil request", (*SetNameRequest)(nil), "invalid request: request is nil"},
		{"set name nil contract", NewSetNameRequest(nil, name, ""), "invalid request: contract is nil"},
		{"set name empty name", NewSetNameRequest(contract, nil, ""), "invalid request: name is empty"},

		{"set text ok", NewSetTextRequest(contract, name, "", ""), ""},
		{"set text nil request", (*SetTextRequest)(nil), "invalid request: request is nil"},
		{"set text nil contract", NewSetTextRequest(nil, name, "", ""), "invalid request: contract is nil"},
		{"set text empty name", NewSetTextRequest(contract, nil, "", ""), "invalid request: name is empty"},

		{"link to node ok", NewLinkToNodeRequest(contract, name, node), ""},
		{"link to node nil request", (*LinkToNodeRequest)(nil), "invalid request: request is nil"},
		{"link to node nil contract", NewLinkToNodeRequest(nil, name, node), "invalid request: contract is nil"},
		{"link to node empty name", NewLinkToNodeRequest(contract, nil, node), "invalid request: name is empty"},
		{"link to node nil node", NewLinkToNodeRequest(contract, name, nil), "invalid request: node is nil"},

		{"link to record ok", NewLinkToRecordRequest(contract, name, big.NewInt(0)), ""},
		{"link to record nil request", (*LinkToRecordRequest)(nil), "invalid request: request is nil"},
		{"link to record nil contract", NewLinkToRecordRequest(nil, name, big.NewInt(0)), "invalid request: contract is nil"},
		{"link to record empty name", NewLinkToRecordRequest(contract, nil, big.NewInt(0)), "invalid request: name is empty"},
		{"link to record nil record id", NewLinkToRecordRequest(contract, name, nil), "invalid request: record id is nil"},

		{"grant setter roles ok", NewGrantSetterRolesRequest(contract, data, account), ""},
		{"grant setter roles nil request", (*GrantSetterRolesRequest)(nil), "invalid request: request is nil"},
		{"grant setter roles nil contract", NewGrantSetterRolesRequest(nil, data, account), "invalid request: contract is nil"},
		{"grant setter roles empty setter", NewGrantSetterRolesRequest(contract, nil, account), "invalid request: setter is empty"},
		{"grant setter roles nil account", NewGrantSetterRolesRequest(contract, data, nil), "invalid request: account is nil"},

		{"initialize ok", NewInitializeRequest(contract, []Grant{*NewGrant(account, big.NewInt(1))}, [][]byte{data}), ""},
		{"initialize empty ok", NewInitializeRequest(contract, nil, nil), ""},
		{"initialize nil request", (*InitializeRequest)(nil), "invalid request: request is nil"},
		{"initialize nil contract", NewInitializeRequest(nil, nil, nil), "invalid request: contract is nil"},
		{"initialize nil grant account", NewInitializeRequest(contract, []Grant{*NewGrant(account, big.NewInt(1)), *NewGrant(nil, big.NewInt(1))}, nil), "invalid request: grants[1] account is nil"},
		{"initialize nil grant role bitmap", NewInitializeRequest(contract, []Grant{*NewGrant(account, nil)}, nil), "invalid request: grants[0] role bitmap is nil"},
		{"initialize empty call", NewInitializeRequest(contract, nil, [][]byte{data, {}}), "invalid request: calls[1] is empty"},

		{"multicall ok", NewMulticallRequest(contract, [][]byte{data}), ""},
		{"multicall nil request", (*MulticallRequest)(nil), "invalid request: request is nil"},
		{"multicall nil contract", NewMulticallRequest(nil, [][]byte{data}), "invalid request: contract is nil"},
		{"multicall empty calls", NewMulticallRequest(contract, nil), "invalid request: calls is empty"},
		{"multicall empty call", NewMulticallRequest(contract, [][]byte{data, {}}), "invalid request: calls[1] is empty"},

		{"multicall with node check ok", NewMulticallWithNodeCheckRequest(contract, node, [][]byte{data}), ""},
		{"multicall with node check nil request", (*MulticallWithNodeCheckRequest)(nil), "invalid request: request is nil"},
		{"multicall with node check nil contract", NewMulticallWithNodeCheckRequest(nil, node, [][]byte{data}), "invalid request: contract is nil"},
		{"multicall with node check nil node", NewMulticallWithNodeCheckRequest(contract, nil, [][]byte{data}), "invalid request: node is nil"},
		{"multicall with node check empty calls", NewMulticallWithNodeCheckRequest(contract, node, nil), "invalid request: calls is empty"},
		{"multicall with node check empty call", NewMulticallWithNodeCheckRequest(contract, node, [][]byte{data, {}}), "invalid request: calls[1] is empty"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.req.Validate()
			if tc.want == "" {
				require.NoError(t, err)
				return
			}
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			require.EqualError(t, err, tc.want)
		})
	}
}

func TestTypedErrors(t *testing.T) {
	profile := NewUnsupportedProfileError([4]byte{0x0c, 0xe0, 0x11, 0x2a})
	require.Equal(t, &UnsupportedProfileError{Selector: [4]byte{0x0c, 0xe0, 0x11, 0x2a}}, profile)
	require.EqualError(t, profile, "unsupported resolver profile: 0x0ce0112a")
	require.ErrorIs(t, profile, ErrUnsupportedResolverProfile)

	contentType := NewInvalidContentTypeError(big.NewInt(3))
	require.Equal(t, &InvalidContentTypeError{ContentType: big.NewInt(3)}, contentType)
	require.EqualError(t, contentType, "invalid content type: 3")
	require.ErrorIs(t, contentType, ErrInvalidContentType)

	evm := NewBytesError(ErrInvalidEVMAddress, []byte{0x11})
	require.Equal(t, &BytesError{Err: ErrInvalidEVMAddress, Value: []byte{0x11}}, evm)
	require.EqualError(t, evm, "invalid evm address: 0x11")
	require.ErrorIs(t, evm, ErrInvalidEVMAddress)
	require.NotErrorIs(t, evm, ErrDNSDecodingFailed)

	dns := NewBytesError(ErrDNSDecodingFailed, nil)
	require.EqualError(t, dns, "dns decoding failed: 0x")
	require.ErrorIs(t, dns, ErrDNSDecodingFailed)

	wrapped := errors.Join(errors.New("outer"), evm)
	got, ok := errors.AsType[*BytesError](wrapped)
	require.True(t, ok)
	require.Equal(t, []byte{0x11}, got.Value)
}

func TestRequestsRejectOutOfRangeValues(t *testing.T) {
	contract := types.MustNewAddressFromHex("0xeEef3e194152b4AE160c3bdE7eEdE0be2D69c40a")
	name := []byte("\x06evmkit\x03eth\x00")
	top := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))
	over := new(big.Int).Lsh(big.NewInt(1), 256)

	for _, v := range []*big.Int{big.NewInt(-1), over} {
		err := NewLinkToRecordRequest(contract, name, v).Validate()
		require.ErrorIs(t, err, bind.ErrInvalidRequest, "%s", v)
		require.EqualError(t, err, "invalid request: record id is out of uint256 range", "%s", v)
	}
	require.NoError(t, NewLinkToRecordRequest(contract, name, top).Validate())
}
