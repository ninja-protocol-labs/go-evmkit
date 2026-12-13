package permissionedregistry

import (
	"context"
	"encoding/json/jsontext"
	"fmt"
	"math/big"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/protocols/ens/enhancedaccesscontrol"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/rpc/mocks"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc1155"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestReadsSendCallAndDecode(t *testing.T) {
	contract := types.MustNewAddressFromHex("0xD4eBcbBdF463C9c45784603Db0dDD499BC44A8B4")
	from := types.MustNewAddressFromHex("0x6667c8dc9fbfec411e7c1ee2b24de960149f930f")
	account := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	id, ok := new(big.Int).SetString("3ab909183ce5dbec00bfe031c131ebe211dacb2b275c99d96167415d00000000", 16)
	require.True(t, ok)
	roleBitmap, ok := new(big.Int).SetString("1110000000000000000000000000000001100000", 16)
	require.True(t, ok)
	opts := bind.NewCallOptions().WithFrom(from).WithBlock("0x1b4")

	for _, tc := range []struct {
		name   string
		encode func() ([]byte, error)
		result string
		call   func(p *PermissionedRegistry) (any, error)
		want   string
	}{
		{
			"getSubregistry",
			func() ([]byte, error) { return EncodeGetSubregistry("evmkit") },
			"0x0000000000000000000000001111111111111111111111111111111111111111",
			func(p *PermissionedRegistry) (any, error) {
				return p.GetSubregistry(t.Context(), opts, NewLabelRequest(contract, "evmkit"))
			},
			"0x1111111111111111111111111111111111111111",
		},
		{
			"getResolver",
			func() ([]byte, error) { return EncodeGetResolver("evmkit") },
			"0x0000000000000000000000001111111111111111111111111111111111111111",
			func(p *PermissionedRegistry) (any, error) {
				return p.GetResolver(t.Context(), opts, NewLabelRequest(contract, "evmkit"))
			},
			"0x1111111111111111111111111111111111111111",
		},
		{
			"findExpiry",
			func() ([]byte, error) { return EncodeFindExpiry("evmkit") },
			"0x000000000000000000000000000000000000000000000000000000006b3a2718",
			func(p *PermissionedRegistry) (any, error) {
				return p.FindExpiry(t.Context(), opts, NewLabelRequest(contract, "evmkit"))
			},
			"1798973208",
		},
		{
			"findOwner",
			func() ([]byte, error) { return EncodeFindOwner("evmkit") },
			"0x0000000000000000000000001111111111111111111111111111111111111111",
			func(p *PermissionedRegistry) (any, error) {
				return p.FindOwner(t.Context(), opts, NewLabelRequest(contract, "evmkit"))
			},
			"0x1111111111111111111111111111111111111111",
		},
		{
			"findTokenId",
			func() ([]byte, error) { return EncodeFindTokenID("evmkit") },
			"0x3ab909183ce5dbec00bfe031c131ebe211dacb2b275c99d96167415d00000000",
			func(p *PermissionedRegistry) (any, error) {
				return p.FindTokenID(t.Context(), opts, NewLabelRequest(contract, "evmkit"))
			},
			"26561074693982588790181303877980380616157242561779433561062362624844986580992",
		},
		{
			"getExpiry",
			func() ([]byte, error) { return EncodeGetExpiry(id) },
			"0x000000000000000000000000000000000000000000000000000000006b3a2718",
			func(p *PermissionedRegistry) (any, error) {
				return p.GetExpiry(t.Context(), opts, NewIDRequest(contract, id))
			},
			"1798973208",
		},
		{
			"getResource",
			func() ([]byte, error) { return EncodeGetResource(id) },
			"0x3ab909183ce5dbec00bfe031c131ebe211dacb2b275c99d96167415d00000000",
			func(p *PermissionedRegistry) (any, error) {
				return p.GetResource(t.Context(), opts, NewIDRequest(contract, id))
			},
			"26561074693982588790181303877980380616157242561779433561062362624844986580992",
		},
		{
			"getTokenId",
			func() ([]byte, error) { return EncodeGetTokenID(id) },
			"0x3ab909183ce5dbec00bfe031c131ebe211dacb2b275c99d96167415d00000000",
			func(p *PermissionedRegistry) (any, error) {
				return p.GetTokenID(t.Context(), opts, NewIDRequest(contract, id))
			},
			"26561074693982588790181303877980380616157242561779433561062362624844986580992",
		},
		{
			"getOwner",
			func() ([]byte, error) { return EncodeGetOwner(id) },
			"0x0000000000000000000000001111111111111111111111111111111111111111",
			func(p *PermissionedRegistry) (any, error) {
				return p.GetOwner(t.Context(), opts, NewIDRequest(contract, id))
			},
			"0x1111111111111111111111111111111111111111",
		},
		{
			"getStatus",
			func() ([]byte, error) { return EncodeGetStatus(id) },
			"0x0000000000000000000000000000000000000000000000000000000000000001",
			func(p *PermissionedRegistry) (any, error) {
				return p.GetStatus(t.Context(), opts, NewIDRequest(contract, id))
			},
			"RESERVED",
		},
		{
			"latestOwnerOf",
			func() ([]byte, error) { return EncodeLatestOwnerOf(id) },
			"0x0000000000000000000000001111111111111111111111111111111111111111",
			func(p *PermissionedRegistry) (any, error) {
				return p.LatestOwnerOf(t.Context(), opts, NewIDRequest(contract, id))
			},
			"0x1111111111111111111111111111111111111111",
		},
		{
			"ownerOf",
			func() ([]byte, error) { return EncodeOwnerOf(id) },
			"0x0000000000000000000000000000000000000000000000000000000000000000",
			func(p *PermissionedRegistry) (any, error) {
				return p.OwnerOf(t.Context(), opts, NewIDRequest(contract, id))
			},
			"0x0000000000000000000000000000000000000000",
		},
		{
			"isEmancipated",
			func() ([]byte, error) { return EncodeIsEmancipated(), nil },
			"0x0000000000000000000000000000000000000000000000000000000000000001",
			func(p *PermissionedRegistry) (any, error) {
				return p.IsEmancipated(t.Context(), opts, NewContractRequest(contract))
			},
			"true",
		},
		{
			"isContractNamer",
			func() ([]byte, error) { return EncodeIsContractNamer(account) },
			"0x0000000000000000000000000000000000000000000000000000000000000000",
			func(p *PermissionedRegistry) (any, error) {
				return p.IsContractNamer(t.Context(), opts, NewNamerRequest(contract, account))
			},
			"false",
		},
		{
			"LABEL_STORE",
			func() ([]byte, error) { return EncodeLabelStore(), nil },
			"0x000000000000000000000000ed8246ff02203a4d4cb262bd78beaa7408a57cae",
			func(p *PermissionedRegistry) (any, error) {
				return p.LabelStore(t.Context(), opts, NewContractRequest(contract))
			},
			"0xed8246FF02203a4d4cb262bD78bEAA7408A57cAE",
		},
		{
			"callRegister",
			func() ([]byte, error) {
				return EncodeRegister("evmkit", account, types.ZeroAddress(), types.ZeroAddress(), roleBitmap, 1798973208)
			},
			"0x3ab909183ce5dbec00bfe031c131ebe211dacb2b275c99d96167415d00000000",
			func(p *PermissionedRegistry) (any, error) {
				return p.CallRegister(t.Context(), opts, NewRegisterRequest(contract, "evmkit", account, types.ZeroAddress(), types.ZeroAddress(), roleBitmap, 1798973208))
			},
			"26561074693982588790181303877980380616157242561779433561062362624844986580992",
		},
		{
			"getParent",
			func() ([]byte, error) { return EncodeGetParent(), nil },
			"0x000000000000000000000000b458d6a3a77919449d03e7a6903c26827c1ec43f000000000000000000000000000000000000000000000000000000000000004000000000000000000000000000000000000000000000000000000000000000036574680000000000000000000000000000000000000000000000000000000000",
			func(p *PermissionedRegistry) (any, error) {
				r, err := p.GetParent(t.Context(), opts, NewContractRequest(contract))
				if err != nil {
					return nil, err
				}
				return fmt.Sprintf("%s %s", r.Registry, r.Label), nil
			},
			"0xB458D6a3a77919449d03e7A6903C26827c1eC43f eth",
		},
		{
			"getURI",
			func() ([]byte, error) { return EncodeGetURI(), nil },
			"0x00000000000000000000000000000000000000000000000000000000000000400000000000000000000000004d7f0349dffb8e7bed9ffba1b9e45f7ecbd4f0f80000000000000000000000000000000000000000000000000000000000000000",
			func(p *PermissionedRegistry) (any, error) {
				r, err := p.GetURI(t.Context(), opts, NewContractRequest(contract))
				if err != nil {
					return nil, err
				}
				return fmt.Sprintf("%q %s", r.URI, r.Renderer), nil
			},
			"\"\" 0x4D7f0349DfFB8e7BeD9fFBA1B9e45f7ECBD4f0f8",
		},
		{
			"getState",
			func() ([]byte, error) { return EncodeGetState(id) },
			"0x0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000006b3a271800000000000000000000000011111111111111111111111111111111111111113ab909183ce5dbec00bfe031c131ebe211dacb2b275c99d96167415d000000003ab909183ce5dbec00bfe031c131ebe211dacb2b275c99d96167415d00000000",
			func(p *PermissionedRegistry) (any, error) {
				r, err := p.GetState(t.Context(), opts, NewIDRequest(contract, id))
				if err != nil {
					return nil, err
				}
				return fmt.Sprintf("%s %d %s %x %x", r.Status, r.Expiry, r.LatestOwner, r.TokenID, r.Resource), nil
			},
			"REGISTERED 1798973208 0x1111111111111111111111111111111111111111 3ab909183ce5dbec00bfe031c131ebe211dacb2b275c99d96167415d00000000 3ab909183ce5dbec00bfe031c131ebe211dacb2b275c99d96167415d00000000",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calldata, err := tc.encode()
			require.NoError(t, err)

			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				require.Equal(t, rpc.MethodETHCall, e.Method)
				params, ok := e.Params.([]any)
				require.True(t, ok)
				require.Len(t, params, 2)
				call, ok := params[0].(*rpc.CallArgs)
				require.True(t, ok)
				require.Equal(t, contract.String(), call.To)
				require.Equal(t, from.String(), call.From)
				require.Equal(t, encoding.Hex.EncodePrefixed(calldata), call.Data)
				require.Equal(t, "0x1b4", params[1])

				result, ok := e.Result.(*string)
				require.True(t, ok)
				*result = tc.result
				return nil
			}).Once()

			got, err := tc.call(New(c))
			require.NoError(t, err)
			require.Equal(t, tc.want, fmt.Sprint(got))
		})
	}
}

func TestEmbeddedClientsShareTheRPCClient(t *testing.T) {
	contract := types.MustNewAddressFromHex("0xD4eBcbBdF463C9c45784603Db0dDD499BC44A8B4")
	account := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	id := big.NewInt(7)

	supportsData, err := erc165.EncodeSupportsInterface(IPermissionedRegistryID)
	require.NoError(t, err)
	balanceData, err := erc1155.EncodeBalanceOf(account, id)
	require.NoError(t, err)
	rolesData, err := enhancedaccesscontrol.EncodeRoles(id, account)
	require.NoError(t, err)

	c := mocks.NewClient(t)
	for _, want := range [][]byte{supportsData, balanceData, rolesData} {
		c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
			call := e.Params.([]any)[0].(*rpc.CallArgs)
			require.Equal(t, contract.String(), call.To)
			require.Equal(t, encoding.Hex.EncodePrefixed(want), call.Data)
			*e.Result.(*string) = "0x0000000000000000000000000000000000000000000000000000000000000001"
			return nil
		}).Once()
	}

	var client IPermissionedRegistry = New(c)
	supported, err := client.SupportsInterface(t.Context(), nil, erc165.NewSupportsInterfaceRequest(contract, IPermissionedRegistryID))
	require.NoError(t, err)
	require.True(t, supported)

	balance, err := client.BalanceOf(t.Context(), nil, erc1155.NewBalanceOfRequest(contract, account, id))
	require.NoError(t, err)
	require.Equal(t, int64(1), balance.Int64())

	roles, err := client.Roles(t.Context(), nil, enhancedaccesscontrol.NewAccountRequest(contract, id, account))
	require.NoError(t, err)
	require.Equal(t, int64(1), roles.Int64())
}

func TestReadsMapRevertToSentinel(t *testing.T) {
	contract := types.MustNewAddressFromHex("0xD4eBcbBdF463C9c45784603Db0dDD499BC44A8B4")
	account := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")

	for _, tc := range []struct {
		name string
		data string
		call func(p *PermissionedRegistry) (any, error)
		want error
	}{
		{
			"callRegister on a taken label",
			`"0xdef545a40000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000000665766d6b69740000000000000000000000000000000000000000000000000000"`,
			func(p *PermissionedRegistry) (any, error) {
				return p.CallRegister(t.Context(), nil, NewRegisterRequest(contract, "evmkit", account, types.ZeroAddress(), types.ZeroAddress(), big.NewInt(0), 1798973208))
			},
			ErrLabelAlreadyRegistered,
		},
		{
			"callRegister on a reserved label",
			`"0xf60759e00000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000000665766d6b69740000000000000000000000000000000000000000000000000000"`,
			func(p *PermissionedRegistry) (any, error) {
				return p.CallRegister(t.Context(), nil, NewRegisterRequest(contract, "evmkit", account, types.ZeroAddress(), types.ZeroAddress(), big.NewInt(0), 1798973208))
			},
			ErrLabelAlreadyReserved,
		},
		{
			"callRegister in the past",
			`"0xf1d446c30000000000000000000000000000000000000000000000000000000000000000"`,
			func(p *PermissionedRegistry) (any, error) {
				return p.CallRegister(t.Context(), nil, NewRegisterRequest(contract, "evmkit", account, types.ZeroAddress(), types.ZeroAddress(), big.NewInt(0), 0))
			},
			ErrCannotSetPastExpiry,
		},
		{
			"callRegister without the registrar role",
			`"0x4b27a1333ab909183ce5dbec00bfe031c131ebe211dacb2b275c99d96167415d0000000000000000000000000000000000000000000000000000000000000000010000000000000000000000000000002222222222222222222222222222222222222222"`,
			func(p *PermissionedRegistry) (any, error) {
				return p.CallRegister(t.Context(), nil, NewRegisterRequest(contract, "evmkit", account, types.ZeroAddress(), types.ZeroAddress(), big.NewInt(0), 1798973208))
			},
			enhancedaccesscontrol.ErrUnauthorizedAccountRoles,
		},
		{
			"callRegister with a long label",
			`"0xdab6c73c0000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000000665766d6b69740000000000000000000000000000000000000000000000000000"`,
			func(p *PermissionedRegistry) (any, error) {
				return p.CallRegister(t.Context(), nil, NewRegisterRequest(contract, "evmkit", account, types.ZeroAddress(), types.ZeroAddress(), big.NewInt(0), 1798973208))
			},
			ErrLabelIsTooLong,
		},
		{
			"getStatus unknown revert",
			`"0xdeadbeef"`,
			func(p *PermissionedRegistry) (any, error) {
				return p.GetStatus(t.Context(), nil, NewIDRequest(contract, big.NewInt(1)))
			},
			ErrUnknown,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).Return(fmt.Errorf("rpc: eth_call: %w", &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(tc.data)})).Once()

			_, err := tc.call(New(c))
			require.ErrorIs(t, err, tc.want)
			var rpcErr *rpc.ResponseError
			require.ErrorAs(t, err, &rpcErr)
		})
	}
}

func TestReadsRejectMalformedResult(t *testing.T) {
	contract := types.MustNewAddressFromHex("0xD4eBcbBdF463C9c45784603Db0dDD499BC44A8B4")

	for _, result := range []string{"0x", "0xzz", "0x01", "not hex", "0x0000000000000000000000000000000000000000000000000000000000000003"} {
		t.Run(result, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				*e.Result.(*string) = result
				return nil
			}).Times(4)
			p := New(c)

			status, err := p.GetStatus(t.Context(), nil, NewIDRequest(contract, big.NewInt(1)))
			require.Error(t, err)
			require.Equal(t, StatusAvailable, status)

			state, err := p.GetState(t.Context(), nil, NewIDRequest(contract, big.NewInt(1)))
			require.Error(t, err)
			require.Nil(t, state)

			parent, err := p.GetParent(t.Context(), nil, NewContractRequest(contract))
			require.Error(t, err)
			require.Nil(t, parent)

			uri, err := p.GetURI(t.Context(), nil, NewContractRequest(contract))
			require.Error(t, err)
			require.Nil(t, uri)
		})
	}
}

func TestMethodsRejectInvalidRequestsWithoutRPC(t *testing.T) {
	p := New(mocks.NewClient(t))
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	topts := bind.NewTransactOptions(key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil))

	for _, tc := range []struct {
		name string
		call func() error
		want string
	}{
		{"getSubregistry", func() error {
			_, err := p.GetSubregistry(t.Context(), nil, &LabelRequest{})
			return err
		}, "permissionedregistry: getSubregistry: invalid request: contract is nil"},
		{"getResolver", func() error {
			_, err := p.GetResolver(t.Context(), nil, &LabelRequest{})
			return err
		}, "permissionedregistry: getResolver: invalid request: contract is nil"},
		{"getParent", func() error {
			_, err := p.GetParent(t.Context(), nil, &ContractRequest{})
			return err
		}, "permissionedregistry: getParent: invalid request: contract is nil"},
		{"findExpiry", func() error {
			_, err := p.FindExpiry(t.Context(), nil, &LabelRequest{})
			return err
		}, "permissionedregistry: findExpiry: invalid request: contract is nil"},
		{"findOwner", func() error {
			_, err := p.FindOwner(t.Context(), nil, &LabelRequest{})
			return err
		}, "permissionedregistry: findOwner: invalid request: contract is nil"},
		{"findTokenID", func() error {
			_, err := p.FindTokenID(t.Context(), nil, &LabelRequest{})
			return err
		}, "permissionedregistry: findTokenID: invalid request: contract is nil"},
		{"getExpiry", func() error {
			_, err := p.GetExpiry(t.Context(), nil, &IDRequest{})
			return err
		}, "permissionedregistry: getExpiry: invalid request: contract is nil"},
		{"getResource", func() error {
			_, err := p.GetResource(t.Context(), nil, &IDRequest{})
			return err
		}, "permissionedregistry: getResource: invalid request: contract is nil"},
		{"getTokenID", func() error {
			_, err := p.GetTokenID(t.Context(), nil, &IDRequest{})
			return err
		}, "permissionedregistry: getTokenID: invalid request: contract is nil"},
		{"getOwner", func() error {
			_, err := p.GetOwner(t.Context(), nil, &IDRequest{})
			return err
		}, "permissionedregistry: getOwner: invalid request: contract is nil"},
		{"getStatus", func() error {
			_, err := p.GetStatus(t.Context(), nil, &IDRequest{})
			return err
		}, "permissionedregistry: getStatus: invalid request: contract is nil"},
		{"getState", func() error {
			_, err := p.GetState(t.Context(), nil, &IDRequest{})
			return err
		}, "permissionedregistry: getState: invalid request: contract is nil"},
		{"latestOwnerOf", func() error {
			_, err := p.LatestOwnerOf(t.Context(), nil, &IDRequest{})
			return err
		}, "permissionedregistry: latestOwnerOf: invalid request: contract is nil"},
		{"ownerOf", func() error {
			_, err := p.OwnerOf(t.Context(), nil, &IDRequest{})
			return err
		}, "permissionedregistry: ownerOf: invalid request: contract is nil"},
		{"getURI", func() error {
			_, err := p.GetURI(t.Context(), nil, &ContractRequest{})
			return err
		}, "permissionedregistry: getURI: invalid request: contract is nil"},
		{"isEmancipated", func() error {
			_, err := p.IsEmancipated(t.Context(), nil, &ContractRequest{})
			return err
		}, "permissionedregistry: isEmancipated: invalid request: contract is nil"},
		{"isContractNamer", func() error {
			_, err := p.IsContractNamer(t.Context(), nil, &NamerRequest{})
			return err
		}, "permissionedregistry: isContractNamer: invalid request: contract is nil"},
		{"labelStore", func() error {
			_, err := p.LabelStore(t.Context(), nil, &ContractRequest{})
			return err
		}, "permissionedregistry: labelStore: invalid request: contract is nil"},
		{"callRegister", func() error {
			_, err := p.CallRegister(t.Context(), nil, &RegisterRequest{})
			return err
		}, "permissionedregistry: callRegister: invalid request: contract is nil"},
		{"register", func() error {
			signed, hash, err := p.Register(t.Context(), topts, &RegisterRequest{})
			require.Nil(t, signed)
			require.Nil(t, hash)
			return err
		}, "permissionedregistry: register: invalid request: contract is nil"},
		{"renew", func() error {
			signed, hash, err := p.Renew(t.Context(), topts, &RenewRequest{})
			require.Nil(t, signed)
			require.Nil(t, hash)
			return err
		}, "permissionedregistry: renew: invalid request: contract is nil"},
		{"unregister", func() error {
			signed, hash, err := p.Unregister(t.Context(), topts, &IDRequest{})
			require.Nil(t, signed)
			require.Nil(t, hash)
			return err
		}, "permissionedregistry: unregister: invalid request: contract is nil"},
		{"setSubregistry", func() error {
			signed, hash, err := p.SetSubregistry(t.Context(), topts, &SetSubregistryRequest{})
			require.Nil(t, signed)
			require.Nil(t, hash)
			return err
		}, "permissionedregistry: setSubregistry: invalid request: contract is nil"},
		{"setResolver", func() error {
			signed, hash, err := p.SetResolver(t.Context(), topts, &SetResolverRequest{})
			require.Nil(t, signed)
			require.Nil(t, hash)
			return err
		}, "permissionedregistry: setResolver: invalid request: contract is nil"},
		{"setParent", func() error {
			signed, hash, err := p.SetParent(t.Context(), topts, &SetParentRequest{})
			require.Nil(t, signed)
			require.Nil(t, hash)
			return err
		}, "permissionedregistry: setParent: invalid request: contract is nil"},
		{"setURI", func() error {
			signed, hash, err := p.SetURI(t.Context(), topts, &SetURIRequest{})
			require.Nil(t, signed)
			require.Nil(t, hash)
			return err
		}, "permissionedregistry: setURI: invalid request: contract is nil"},
		{"unsafeTransfer", func() error {
			signed, hash, err := p.UnsafeTransfer(t.Context(), topts, &UnsafeTransferRequest{})
			require.Nil(t, signed)
			require.Nil(t, hash)
			return err
		}, "permissionedregistry: unsafeTransfer: invalid request: contract is nil"},
		{"unsafeBatchTransfer", func() error {
			signed, hash, err := p.UnsafeBatchTransfer(t.Context(), topts, &UnsafeBatchTransferRequest{})
			require.Nil(t, signed)
			require.Nil(t, hash)
			return err
		}, "permissionedregistry: unsafeBatchTransfer: invalid request: contract is nil"},
		{"safeTransferFrom", func() error {
			signed, hash, err := p.SafeTransferFrom(t.Context(), topts, &erc1155.SafeTransferFromRequest{})
			require.Nil(t, signed)
			require.Nil(t, hash)
			return err
		}, "permissionedregistry: safeTransferFrom: invalid request: contract is nil"},
		{"safeBatchTransferFrom", func() error {
			signed, hash, err := p.SafeBatchTransferFrom(t.Context(), topts, &erc1155.SafeBatchTransferFromRequest{})
			require.Nil(t, signed)
			require.Nil(t, hash)
			return err
		}, "permissionedregistry: safeBatchTransferFrom: invalid request: contract is nil"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.call()
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			require.EqualError(t, err, tc.want)
		})
	}
}

func TestWritesSignAndSend(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	sender := core.PubkeyToAddress(key.PublicKey())
	contract := types.MustNewAddressFromHex("0xD4eBcbBdF463C9c45784603Db0dDD499BC44A8B4")
	owner := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	registry := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	resolver := types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")
	parent := types.MustNewAddressFromHex("0xB458D6a3a77919449d03e7A6903C26827c1eC43f")
	renderer := types.MustNewAddressFromHex("0x4D7f0349DfFB8e7BeD9fFBA1B9e45f7ECBD4f0f8")
	id, ok := new(big.Int).SetString("3ab909183ce5dbec00bfe031c131ebe211dacb2b275c99d96167415d00000000", 16)
	require.True(t, ok)
	roleBitmap, ok := new(big.Int).SetString("1110000000000000000000000000000001100000", 16)
	require.True(t, ok)

	for _, tc := range []struct {
		name     string
		calldata string
		send     func(p *PermissionedRegistry, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error)
	}{
		{
			"register",
			"0x85f3e64300000000000000000000000000000000000000000000000000000000000000c00000000000000000000000001111111111111111111111111111111111111111000000000000000000000000222222222222222222222222222222222222222200000000000000000000000033333333333333333333333333333333333333330000000000000000000000001110000000000000000000000000000001100000000000000000000000000000000000000000000000000000000000006b3a2718000000000000000000000000000000000000000000000000000000000000000665766d6b69740000000000000000000000000000000000000000000000000000",
			func(p *PermissionedRegistry, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
				return p.Register(t.Context(), opts, NewRegisterRequest(contract, "evmkit", owner, registry, resolver, roleBitmap, 1798973208))
			},
		},
		{
			"reserve",
			"0x85f3e64300000000000000000000000000000000000000000000000000000000000000c00000000000000000000000000000000000000000000000000000000000000000000000000000000000000000222222222222222222222222222222222222222200000000000000000000000033333333333333333333333333333333333333330000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000006b3a2718000000000000000000000000000000000000000000000000000000000000000665766d6b69740000000000000000000000000000000000000000000000000000",
			func(p *PermissionedRegistry, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
				return p.Register(t.Context(), opts, NewRegisterRequest(contract, "evmkit", types.ZeroAddress(), registry, resolver, big.NewInt(0), 1798973208))
			},
		},
		{
			"renew",
			"0x5569f33d3ab909183ce5dbec00bfe031c131ebe211dacb2b275c99d96167415d00000000000000000000000000000000000000000000000000000000000000006b3b7898",
			func(p *PermissionedRegistry, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
				return p.Renew(t.Context(), opts, NewRenewRequest(contract, id, 1799059608))
			},
		},
		{
			"unregister",
			"0xa02b161e3ab909183ce5dbec00bfe031c131ebe211dacb2b275c99d96167415d00000000",
			func(p *PermissionedRegistry, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
				return p.Unregister(t.Context(), opts, NewIDRequest(contract, id))
			},
		},
		{
			"setSubregistry",
			"0x341ec5593ab909183ce5dbec00bfe031c131ebe211dacb2b275c99d96167415d000000000000000000000000000000002222222222222222222222222222222222222222",
			func(p *PermissionedRegistry, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
				return p.SetSubregistry(t.Context(), opts, NewSetSubregistryRequest(contract, id, registry))
			},
		},
		{
			"setResolver",
			"0xbc7b6d623ab909183ce5dbec00bfe031c131ebe211dacb2b275c99d96167415d000000000000000000000000000000003333333333333333333333333333333333333333",
			func(p *PermissionedRegistry, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
				return p.SetResolver(t.Context(), opts, NewSetResolverRequest(contract, id, resolver))
			},
		},
		{
			"setParent",
			"0x5357263f000000000000000000000000b458d6a3a77919449d03e7a6903c26827c1ec43f000000000000000000000000000000000000000000000000000000000000004000000000000000000000000000000000000000000000000000000000000000036574680000000000000000000000000000000000000000000000000000000000",
			func(p *PermissionedRegistry, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
				return p.SetParent(t.Context(), opts, NewSetParentRequest(contract, parent, "eth"))
			},
		},
		{
			"setURI",
			"0x48688f9500000000000000000000000000000000000000000000000000000000000000400000000000000000000000004d7f0349dffb8e7bed9ffba1b9e45f7ecbd4f0f8000000000000000000000000000000000000000000000000000000000000001868747470733a2f2f656e732e646f6d61696e732f7b69647d0000000000000000",
			func(p *PermissionedRegistry, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
				return p.SetURI(t.Context(), opts, NewSetURIRequest(contract, "https://ens.domains/{id}", renderer))
			},
		},
		{
			"unsafeTransfer",
			"0x087b079000000000000000000000000011111111111111111111111111111111111111113ab909183ce5dbec00bfe031c131ebe211dacb2b275c99d96167415d0000000000000000000000000000000000000000000000000000000000000000000000600000000000000000000000000000000000000000000000000000000000000004deadbeef00000000000000000000000000000000000000000000000000000000",
			func(p *PermissionedRegistry, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
				return p.UnsafeTransfer(t.Context(), opts, NewUnsafeTransferRequest(contract, owner, id, []byte{0xde, 0xad, 0xbe, 0xef}))
			},
		},
		{
			"unsafeBatchTransfer",
			"0x3dd5ee860000000000000000000000001111111111111111111111111111111111111111000000000000000000000000000000000000000000000000000000000000006000000000000000000000000000000000000000000000000000000000000000c000000000000000000000000000000000000000000000000000000000000000023ab909183ce5dbec00bfe031c131ebe211dacb2b275c99d96167415d0000000000000000000000000000000000000000000000000000000000000000000000070000000000000000000000000000000000000000000000000000000000000000",
			func(p *PermissionedRegistry, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
				return p.UnsafeBatchTransfer(t.Context(), opts, NewUnsafeBatchTransferRequest(contract, owner, []*big.Int{id, big.NewInt(7)}, nil))
			},
		},
		{
			"safeTransferFrom",
			"0xf242432a000000000000000000000000111111111111111111111111111111111111111100000000000000000000000022222222222222222222222222222222222222223ab909183ce5dbec00bfe031c131ebe211dacb2b275c99d96167415d00000000000000000000000000000000000000000000000000000000000000000000000100000000000000000000000000000000000000000000000000000000000000a00000000000000000000000000000000000000000000000000000000000000000",
			func(p *PermissionedRegistry, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
				return p.SafeTransferFrom(t.Context(), opts, erc1155.NewSafeTransferFromRequest(contract, owner, registry, id, big.NewInt(1), nil))
			},
		},
		{
			"safeBatchTransferFrom",
			"0x2eb2c2d60000000000000000000000001111111111111111111111111111111111111111000000000000000000000000222222222222222222222222222222222222222200000000000000000000000000000000000000000000000000000000000000a000000000000000000000000000000000000000000000000000000000000000e0000000000000000000000000000000000000000000000000000000000000012000000000000000000000000000000000000000000000000000000000000000013ab909183ce5dbec00bfe031c131ebe211dacb2b275c99d96167415d00000000000000000000000000000000000000000000000000000000000000000000000100000000000000000000000000000000000000000000000000000000000000010000000000000000000000000000000000000000000000000000000000000000",
			func(p *PermissionedRegistry, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
				return p.SafeBatchTransferFrom(t.Context(), opts, erc1155.NewSafeBatchTransferFromRequest(contract, owner, registry, []*big.Int{id}, []*big.Int{big.NewInt(1)}, nil))
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
				WithChainID(big.NewInt(11155111)).
				WithNonce(7).
				WithGasLimit(300_000).
				WithGasFeeCap(big.NewInt(30_000_000_000)).
				WithGasTipCap(big.NewInt(1_000_000_000))

			var raw []byte
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				require.Equal(t, rpc.MethodETHSendRawTransaction, e.Method)
				params, ok := e.Params.([]any)
				require.True(t, ok)
				require.Len(t, params, 1)
				rawHex, ok := params[0].(string)
				require.True(t, ok)
				raw, err = encoding.Hex.Decode(rawHex)
				require.NoError(t, err)
				*e.Result.(*string) = core.Keccak256(raw).String()
				return nil
			}).Once()

			signed, hash, err := tc.send(New(c), bind.NewTransactOptions(key, tmpl))
			require.NoError(t, err)
			require.True(t, hash.Equal(core.Keccak256(raw)))
			require.Equal(t, uint64(7), signed.AddressNonce())

			decoded, err := core.DecodeTransaction(raw)
			require.NoError(t, err)
			dyn, ok := decoded.(*core.DynamicFeeTx)
			require.True(t, ok)
			require.True(t, dyn.To.Equal(contract))
			require.Zero(t, dyn.Value.Sign())
			require.Zero(t, big.NewInt(11155111).Cmp(dyn.ChainID))
			require.Equal(t, tc.calldata, encoding.Hex.EncodePrefixed(dyn.Data))
			from, err := decoded.Sender()
			require.NoError(t, err)
			require.True(t, from.Equal(sender))
		})
	}
}

func TestWritesMapEstimateRevertToSentinel(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	contract := types.MustNewAddressFromHex("0xD4eBcbBdF463C9c45784603Db0dDD499BC44A8B4")
	owner := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	registry := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	id := big.NewInt(7)

	for _, tc := range []struct {
		name string
		data string
		send func(p *PermissionedRegistry, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error)
		want error
	}{
		{
			"renew backwards",
			"0x68c1425a000000000000000000000000000000000000000000000000000000006b3b7898000000000000000000000000000000000000000000000000000000006b3a2718",
			func(p *PermissionedRegistry, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
				return p.Renew(t.Context(), opts, NewRenewRequest(contract, id, 1798973208))
			},
			ErrCannotReduceExpiry,
		},
		{
			"renew an expired name",
			"0xc44e23743ab909183ce5dbec00bfe031c131ebe211dacb2b275c99d96167415d00000000",
			func(p *PermissionedRegistry, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
				return p.Renew(t.Context(), opts, NewRenewRequest(contract, id, 1798973208))
			},
			ErrLabelExpired,
		},
		{
			"setResolver without the role",
			"0x4b27a1333ab909183ce5dbec00bfe031c131ebe211dacb2b275c99d96167415d0000000000000000000000000000000000000000000000000000000000000000010000000000000000000000000000002222222222222222222222222222222222222222",
			func(p *PermissionedRegistry, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
				return p.SetResolver(t.Context(), opts, NewSetResolverRequest(contract, id, owner))
			},
			enhancedaccesscontrol.ErrUnauthorizedAccountRoles,
		},
		{
			"register an empty label",
			"0xbf9a2740",
			func(p *PermissionedRegistry, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
				return p.Register(t.Context(), opts, NewRegisterRequest(contract, "x", owner, owner, owner, big.NewInt(0), 1))
			},
			ErrLabelIsEmpty,
		},
		{
			"unsafeTransfer without transfer admin",
			"0xe58f6d5a3ab909183ce5dbec00bfe031c131ebe211dacb2b275c99d96167415d000000000000000000000000000000001111111111111111111111111111111111111111",
			func(p *PermissionedRegistry, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
				return p.UnsafeTransfer(t.Context(), opts, NewUnsafeTransferRequest(contract, owner, id, nil))
			},
			ErrTransferDisallowed,
		},
		{
			"unsafeBatchTransfer of nothing",
			"0x01a835140000000000000000000000000000000000000000000000000000000000000000",
			func(p *PermissionedRegistry, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
				return p.UnsafeBatchTransfer(t.Context(), opts, NewUnsafeBatchTransferRequest(contract, owner, []*big.Int{id}, nil))
			},
			erc1155.ErrInvalidSender,
		},
		{
			"safeTransferFrom before emancipation",
			"0x54838f98",
			func(p *PermissionedRegistry, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
				return p.SafeTransferFrom(t.Context(), opts, erc1155.NewSafeTransferFromRequest(contract, owner, registry, id, big.NewInt(1), nil))
			},
			ErrTransferUnsafeUntilRegistryIsEmancipated,
		},
		{
			"safeBatchTransferFrom with co-assignees",
			"0x677f1c183ab909183ce5dbec00bfe031c131ebe211dacb2b275c99d96167415d000000000000000000000000000000001111111111111111111111111111111111111111",
			func(p *PermissionedRegistry, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
				return p.SafeBatchTransferFrom(t.Context(), opts, erc1155.NewSafeBatchTransferFromRequest(contract, owner, registry, []*big.Int{id}, []*big.Int{big.NewInt(1)}, nil))
			},
			ErrTransferUnsafeWithMultipleAssignees,
		},
		{
			"safeTransferFrom without approval",
			"0xe237d92200000000000000000000000022222222222222222222222222222222222222220000000000000000000000001111111111111111111111111111111111111111",
			func(p *PermissionedRegistry, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
				return p.SafeTransferFrom(t.Context(), opts, erc1155.NewSafeTransferFromRequest(contract, owner, registry, id, big.NewInt(1), nil))
			},
			erc1155.ErrMissingApprovalForAll,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
				WithChainID(big.NewInt(11155111)).
				WithNonce(7).
				WithGasFeeCap(big.NewInt(30_000_000_000)).
				WithGasTipCap(big.NewInt(1_000_000_000))

			c := mocks.NewClient(t)
			c.EXPECT().Batch(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, elems rpc.Elements) error {
				require.Equal(t, 1, elems.Len())
				require.Equal(t, rpc.MethodETHEstimateGas, elems.GetMethod(0))
				return fmt.Errorf("rpc: %s: %w", rpc.MethodETHEstimateGas, &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"` + tc.data + `"`)})
			}).Once()

			signed, hash, err := tc.send(New(c), bind.NewTransactOptions(key, tmpl))
			require.ErrorIs(t, err, tc.want)
			require.Nil(t, signed)
			require.Nil(t, hash)
		})
	}
}

func TestCallsPropagateContext(t *testing.T) {
	type marker struct{}
	ctx := context.WithValue(t.Context(), marker{}, "permissionedregistry")
	contract := types.MustNewAddressFromHex("0xD4eBcbBdF463C9c45784603Db0dDD499BC44A8B4")
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(got context.Context, e rpc.Element) error {
		require.Equal(t, "permissionedregistry", got.Value(marker{}))
		if e.Method == rpc.MethodETHSendRawTransaction {
			raw, err := encoding.Hex.Decode(e.Params.([]any)[0].(string))
			require.NoError(t, err)
			*e.Result.(*string) = core.Keccak256(raw).String()
			return nil
		}
		*e.Result.(*string) = "0x0000000000000000000000000000000000000000000000000000000000000002"
		return nil
	}).Twice()

	status, err := New(c).GetStatus(ctx, nil, NewIDRequest(contract, big.NewInt(7)))
	require.NoError(t, err)
	require.Equal(t, StatusRegistered, status)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(11155111)).
		WithNonce(1).
		WithGasLimit(60_000).
		WithGasFeeCap(big.NewInt(2)).
		WithGasTipCap(big.NewInt(1))
	_, _, err = New(c).Renew(ctx, bind.NewTransactOptions(key, tmpl), NewRenewRequest(contract, big.NewInt(7), 1799059608))
	require.NoError(t, err)
}

func TestWritesReturnSignedTxOnBroadcastFailure(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	contract := types.MustNewAddressFromHex("0xD4eBcbBdF463C9c45784603Db0dDD499BC44A8B4")

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(11155111)).
		WithNonce(9).
		WithGasLimit(60_000).
		WithGasFeeCap(big.NewInt(30_000_000_000)).
		WithGasTipCap(big.NewInt(1_000_000_000))

	var raw []byte
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		if e.Method == rpc.MethodETHGetTransactionByHash {
			return nil
		}
		raw, err = encoding.Hex.Decode(e.Params.([]any)[0].(string))
		require.NoError(t, err)
		return &rpc.ResponseError{Code: -32000, Message: "nonce too low"}
	}).Twice()

	signed, hash, err := New(c).Unregister(t.Context(), bind.NewTransactOptions(key, tmpl), NewIDRequest(contract, big.NewInt(7)))
	require.ErrorContains(t, err, "permissionedregistry: unregister: ")
	require.ErrorContains(t, err, "nonce too low")
	require.NotErrorIs(t, err, ErrUnknown)
	require.NotErrorIs(t, err, bind.ErrInvalidRequest)
	require.Nil(t, hash)
	require.NotNil(t, signed)
	require.Equal(t, uint64(9), signed.AddressNonce())
	signedHash, err := signed.Hash()
	require.NoError(t, err)
	require.True(t, signedHash.Equal(core.Keccak256(raw)))
}
