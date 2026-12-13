package enhancedaccesscontrol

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
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/rpc/mocks"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestReadsSendCallAndDecode(t *testing.T) {
	contract := types.MustNewAddressFromHex("0xD4eBcbBdF463C9c45784603Db0dDD499BC44A8B4")
	from := types.MustNewAddressFromHex("0x6667c8dc9fbfec411e7c1ee2b24de960149f930f")
	account := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	resource, ok := new(big.Int).SetString("3ab909183ce5dbec00bfe031c131ebe211dacb2b275c99d96167415d00000000", 16)
	require.True(t, ok)
	role := big.NewInt(0x1000000)
	adminRole := new(big.Int).Lsh(role, 128)
	opts := bind.NewCallOptions().WithFrom(from).WithBlock("0x1b4")

	rolesData, err := EncodeRoles(resource, account)
	require.NoError(t, err)
	roleCountData, err := EncodeRoleCount(resource)
	require.NoError(t, err)
	hasRootRolesData, err := EncodeHasRootRoles(adminRole, account)
	require.NoError(t, err)
	hasRolesData, err := EncodeHasRoles(resource, role, account)
	require.NoError(t, err)
	getAssigneeCountData, err := EncodeGetAssigneeCount(resource, role)
	require.NoError(t, err)
	hasAssigneesData, err := EncodeHasAssignees(resource, role)
	require.NoError(t, err)
	isOnlyAssigneeData, err := EncodeIsOnlyAssignee(resource, role, account)
	require.NoError(t, err)
	grantData, err := EncodeGrantRoles(resource, role, account)
	require.NoError(t, err)
	grantRootData, err := EncodeGrantRootRoles(adminRole, account)
	require.NoError(t, err)
	revokeData, err := EncodeRevokeRoles(resource, role, account)
	require.NoError(t, err)
	revokeRootData, err := EncodeRevokeRootRoles(adminRole, account)
	require.NoError(t, err)

	trueWord := "0x0000000000000000000000000000000000000000000000000000000000000001"
	falseWord := "0x0000000000000000000000000000000000000000000000000000000000000000"

	for _, tc := range []struct {
		name     string
		calldata []byte
		result   string
		call     func(e *EnhancedAccessControl) (any, error)
		want     string
	}{
		{
			"ROOT_RESOURCE",
			EncodeRootResource(),
			falseWord,
			func(e *EnhancedAccessControl) (any, error) {
				return e.RootResource(t.Context(), opts, NewContractRequest(contract))
			},
			"0",
		},
		{
			"roles",
			rolesData,
			"0x0000000000000000000000001110000000000000000000000000000001100000",
			func(e *EnhancedAccessControl) (any, error) {
				r, err := e.Roles(t.Context(), opts, NewAccountRequest(contract, resource, account))
				if err != nil {
					return nil, err
				}
				return r.Text(16), nil
			},
			"1110000000000000000000000000000001100000",
		},
		{
			"roleCount",
			roleCountData,
			"0x0000000000000000000000001110000000000000000000000000000001100000",
			func(e *EnhancedAccessControl) (any, error) {
				r, err := e.RoleCount(t.Context(), opts, NewResourceRequest(contract, resource))
				if err != nil {
					return nil, err
				}
				return r.Text(16), nil
			},
			"1110000000000000000000000000000001100000",
		},
		{
			"hasRootRoles",
			hasRootRolesData,
			falseWord,
			func(e *EnhancedAccessControl) (any, error) {
				return e.HasRootRoles(t.Context(), opts, NewRootRolesRequest(contract, adminRole, account))
			},
			"false",
		},
		{
			"hasRoles",
			hasRolesData,
			trueWord,
			func(e *EnhancedAccessControl) (any, error) {
				return e.HasRoles(t.Context(), opts, NewRolesRequest(contract, resource, role, account))
			},
			"true",
		},
		{
			"getAssigneeCount",
			getAssigneeCountData,
			"0x0000000000000000000000000000000000000000000000000000000003000000000000000000000000000000000000000000000000000000000000000f000000",
			func(e *EnhancedAccessControl) (any, error) {
				c, err := e.GetAssigneeCount(t.Context(), opts, NewAssigneeRequest(contract, resource, role))
				if err != nil {
					return nil, err
				}
				return fmt.Sprintf("%x %x %d", c.Counts, c.Mask, c.Of(6)), nil
			},
			"3000000 f000000 3",
		},
		{
			"hasAssignees",
			hasAssigneesData,
			trueWord,
			func(e *EnhancedAccessControl) (any, error) {
				return e.HasAssignees(t.Context(), opts, NewAssigneeRequest(contract, resource, role))
			},
			"true",
		},
		{
			"isOnlyAssignee",
			isOnlyAssigneeData,
			falseWord,
			func(e *EnhancedAccessControl) (any, error) {
				return e.IsOnlyAssignee(t.Context(), opts, NewRolesRequest(contract, resource, role, account))
			},
			"false",
		},
		{
			"callGrantRoles",
			grantData,
			trueWord,
			func(e *EnhancedAccessControl) (any, error) {
				return e.CallGrantRoles(t.Context(), opts, NewRolesRequest(contract, resource, role, account))
			},
			"true",
		},
		{
			"callGrantRootRoles",
			grantRootData,
			falseWord,
			func(e *EnhancedAccessControl) (any, error) {
				return e.CallGrantRootRoles(t.Context(), opts, NewRootRolesRequest(contract, adminRole, account))
			},
			"false",
		},
		{
			"callRevokeRoles",
			revokeData,
			trueWord,
			func(e *EnhancedAccessControl) (any, error) {
				return e.CallRevokeRoles(t.Context(), opts, NewRolesRequest(contract, resource, role, account))
			},
			"true",
		},
		{
			"callRevokeRootRoles",
			revokeRootData,
			falseWord,
			func(e *EnhancedAccessControl) (any, error) {
				return e.CallRevokeRootRoles(t.Context(), opts, NewRootRolesRequest(contract, adminRole, account))
			},
			"false",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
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
				require.Equal(t, encoding.Hex.EncodePrefixed(tc.calldata), call.Data)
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

func TestSupportsInterfaceThroughEmbeddedERC165(t *testing.T) {
	contract := types.MustNewAddressFromHex("0xD4eBcbBdF463C9c45784603Db0dDD499BC44A8B4")
	wantCall, err := erc165.EncodeSupportsInterface(IEnhancedAccessControlID)
	require.NoError(t, err)

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		call := e.Params.([]any)[0].(*rpc.CallArgs)
		require.Equal(t, contract.String(), call.To)
		require.Equal(t, encoding.Hex.EncodePrefixed(wantCall), call.Data)
		*e.Result.(*string) = "0x0000000000000000000000000000000000000000000000000000000000000001"
		return nil
	}).Once()

	var client IEnhancedAccessControl = New(c)
	ok, err := client.SupportsInterface(t.Context(), nil, erc165.NewSupportsInterfaceRequest(contract, IEnhancedAccessControlID))
	require.NoError(t, err)
	require.True(t, ok)
}

func TestReadsMapRevertToSentinel(t *testing.T) {
	contract := types.MustNewAddressFromHex("0xD4eBcbBdF463C9c45784603Db0dDD499BC44A8B4")
	account := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")

	for _, tc := range []struct {
		name string
		data string
		call func(e *EnhancedAccessControl) (any, error)
		want error
	}{
		{
			"getAssigneeCount with an invalid bitmap",
			`"0x2a7b2d200000000000000000000000000000000000000000000000000000000000000002"`,
			func(e *EnhancedAccessControl) (any, error) {
				return e.GetAssigneeCount(t.Context(), nil, NewAssigneeRequest(contract, big.NewInt(1), big.NewInt(2)))
			},
			ErrInvalidRoleBitmap,
		},
		{
			"hasAssignees with an invalid bitmap",
			`"0x2a7b2d200000000000000000000000000000000000000000000000000000000000000002"`,
			func(e *EnhancedAccessControl) (any, error) {
				return e.HasAssignees(t.Context(), nil, NewAssigneeRequest(contract, big.NewInt(1), big.NewInt(2)))
			},
			ErrInvalidRoleBitmap,
		},
		{
			"isOnlyAssignee with an invalid bitmap",
			`"0x2a7b2d200000000000000000000000000000000000000000000000000000000000000002"`,
			func(e *EnhancedAccessControl) (any, error) {
				return e.IsOnlyAssignee(t.Context(), nil, NewRolesRequest(contract, big.NewInt(1), big.NewInt(2), account))
			},
			ErrInvalidRoleBitmap,
		},
		{
			"callGrantRoles on the root resource",
			`"0xc2842458"`,
			func(e *EnhancedAccessControl) (any, error) {
				return e.CallGrantRoles(t.Context(), nil, NewRolesRequest(contract, big.NewInt(0), big.NewInt(1), account))
			},
			ErrRootResourceNotAllowed,
		},
		{
			"callRevokeRoles below zero assignees",
			`"0x1f80c19b00000000000000000000000000000000000000000000000000000000000000070000000000000000000000000000000000000000000000000000000001000000"`,
			func(e *EnhancedAccessControl) (any, error) {
				return e.CallRevokeRoles(t.Context(), nil, NewRolesRequest(contract, big.NewInt(7), big.NewInt(0x1000000), account))
			},
			ErrMinAssignees,
		},
		{
			"roles with a reason string",
			`"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000046e6f706500000000000000000000000000000000000000000000000000000000"`,
			func(e *EnhancedAccessControl) (any, error) {
				return e.Roles(t.Context(), nil, NewAccountRequest(contract, big.NewInt(1), account))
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
	account := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")

	for _, result := range []string{"0x", "0xzz", "0x01", "not hex", "0x0000000000000000000000000000000000000000000000000000000000000002"} {
		t.Run(result, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				*e.Result.(*string) = result
				return nil
			}).Times(3)
			e := New(c)

			has, err := e.HasRoles(t.Context(), nil, NewRolesRequest(contract, big.NewInt(1), big.NewInt(1), account))
			require.Error(t, err)
			require.False(t, has)

			count, err := e.GetAssigneeCount(t.Context(), nil, NewAssigneeRequest(contract, big.NewInt(1), big.NewInt(1)))
			require.Error(t, err)
			require.Nil(t, count)

			only, err := e.IsOnlyAssignee(t.Context(), nil, NewRolesRequest(contract, big.NewInt(1), big.NewInt(1), account))
			require.Error(t, err)
			require.False(t, only)
		})
	}
}

func TestMethodsRejectInvalidRequestsWithoutRPC(t *testing.T) {
	e := New(mocks.NewClient(t))
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	topts := bind.NewTransactOptions(key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil))

	for _, tc := range []struct {
		name string
		call func() error
		want string
	}{
		{"rootResource", func() error { _, err := e.RootResource(t.Context(), nil, &ContractRequest{}); return err }, "enhancedaccesscontrol: rootResource: invalid request: contract is nil"},
		{"roles", func() error { _, err := e.Roles(t.Context(), nil, &AccountRequest{}); return err }, "enhancedaccesscontrol: roles: invalid request: contract is nil"},
		{"roleCount", func() error { _, err := e.RoleCount(t.Context(), nil, &ResourceRequest{}); return err }, "enhancedaccesscontrol: roleCount: invalid request: contract is nil"},
		{"hasRootRoles", func() error { _, err := e.HasRootRoles(t.Context(), nil, &RootRolesRequest{}); return err }, "enhancedaccesscontrol: hasRootRoles: invalid request: contract is nil"},
		{"hasRoles", func() error { _, err := e.HasRoles(t.Context(), nil, &RolesRequest{}); return err }, "enhancedaccesscontrol: hasRoles: invalid request: contract is nil"},
		{"getAssigneeCount", func() error {
			_, err := e.GetAssigneeCount(t.Context(), nil, &AssigneeRequest{})
			return err
		}, "enhancedaccesscontrol: getAssigneeCount: invalid request: contract is nil"},
		{"hasAssignees", func() error { _, err := e.HasAssignees(t.Context(), nil, &AssigneeRequest{}); return err }, "enhancedaccesscontrol: hasAssignees: invalid request: contract is nil"},
		{"isOnlyAssignee", func() error { _, err := e.IsOnlyAssignee(t.Context(), nil, &RolesRequest{}); return err }, "enhancedaccesscontrol: isOnlyAssignee: invalid request: contract is nil"},
		{"callGrantRoles", func() error { _, err := e.CallGrantRoles(t.Context(), nil, &RolesRequest{}); return err }, "enhancedaccesscontrol: callGrantRoles: invalid request: contract is nil"},
		{"callGrantRootRoles", func() error {
			_, err := e.CallGrantRootRoles(t.Context(), nil, &RootRolesRequest{})
			return err
		}, "enhancedaccesscontrol: callGrantRootRoles: invalid request: contract is nil"},
		{"callRevokeRoles", func() error { _, err := e.CallRevokeRoles(t.Context(), nil, &RolesRequest{}); return err }, "enhancedaccesscontrol: callRevokeRoles: invalid request: contract is nil"},
		{"callRevokeRootRoles", func() error {
			_, err := e.CallRevokeRootRoles(t.Context(), nil, &RootRolesRequest{})
			return err
		}, "enhancedaccesscontrol: callRevokeRootRoles: invalid request: contract is nil"},
		{"grantRoles", func() error {
			signed, hash, err := e.GrantRoles(t.Context(), topts, &RolesRequest{})
			require.Nil(t, signed)
			require.Nil(t, hash)
			return err
		}, "enhancedaccesscontrol: grantRoles: invalid request: contract is nil"},
		{"grantRootRoles", func() error {
			signed, hash, err := e.GrantRootRoles(t.Context(), topts, &RootRolesRequest{})
			require.Nil(t, signed)
			require.Nil(t, hash)
			return err
		}, "enhancedaccesscontrol: grantRootRoles: invalid request: contract is nil"},
		{"revokeRoles", func() error {
			signed, hash, err := e.RevokeRoles(t.Context(), topts, &RolesRequest{})
			require.Nil(t, signed)
			require.Nil(t, hash)
			return err
		}, "enhancedaccesscontrol: revokeRoles: invalid request: contract is nil"},
		{"revokeRootRoles", func() error {
			signed, hash, err := e.RevokeRootRoles(t.Context(), topts, &RootRolesRequest{})
			require.Nil(t, signed)
			require.Nil(t, hash)
			return err
		}, "enhancedaccesscontrol: revokeRootRoles: invalid request: contract is nil"},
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
	account := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	resource := big.NewInt(7)
	role := big.NewInt(0x1000000)
	adminRole := new(big.Int).Lsh(role, 128)

	grantData, err := EncodeGrantRoles(resource, role, account)
	require.NoError(t, err)
	grantRootData, err := EncodeGrantRootRoles(adminRole, account)
	require.NoError(t, err)
	revokeData, err := EncodeRevokeRoles(resource, role, account)
	require.NoError(t, err)
	revokeRootData, err := EncodeRevokeRootRoles(adminRole, account)
	require.NoError(t, err)

	for _, tc := range []struct {
		name     string
		calldata []byte
		send     func(e *EnhancedAccessControl, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error)
	}{
		{
			"grantRoles",
			grantData,
			func(e *EnhancedAccessControl, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
				return e.GrantRoles(t.Context(), opts, NewRolesRequest(contract, resource, role, account))
			},
		},
		{
			"grantRootRoles",
			grantRootData,
			func(e *EnhancedAccessControl, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
				return e.GrantRootRoles(t.Context(), opts, NewRootRolesRequest(contract, adminRole, account))
			},
		},
		{
			"revokeRoles",
			revokeData,
			func(e *EnhancedAccessControl, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
				return e.RevokeRoles(t.Context(), opts, NewRolesRequest(contract, resource, role, account))
			},
		},
		{
			"revokeRootRoles",
			revokeRootData,
			func(e *EnhancedAccessControl, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
				return e.RevokeRootRoles(t.Context(), opts, NewRootRolesRequest(contract, adminRole, account))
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
			require.Equal(t, tc.calldata, dyn.Data)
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
	account := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	role := big.NewInt(0x1000000)

	for _, tc := range []struct {
		name string
		data string
		send func(e *EnhancedAccessControl, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error)
		want error
	}{
		{
			"grantRoles without admin role",
			"0xd1a3b3553ab909183ce5dbec00bfe031c131ebe211dacb2b275c99d96167415d0000000000000000000000000000000001000000000000000000000000000000000000000000000000000000000000001111111111111111111111111111111111111111",
			func(e *EnhancedAccessControl, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
				return e.GrantRoles(t.Context(), opts, NewRolesRequest(contract, big.NewInt(7), role, account))
			},
			ErrCannotGrantRoles,
		},
		{
			"grantRoles to the zero account",
			"0xec3fc592",
			func(e *EnhancedAccessControl, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
				return e.GrantRoles(t.Context(), opts, NewRolesRequest(contract, big.NewInt(7), role, types.MustNewAddressFromHex("0x0000000000000000000000000000000000000000")))
			},
			ErrInvalidAccount,
		},
		{
			"grantRoles past fifteen assignees",
			"0xf916534800000000000000000000000000000000000000000000000000000000000000070000000000000000000000000000000000000000000000000000000001000000",
			func(e *EnhancedAccessControl, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
				return e.GrantRoles(t.Context(), opts, NewRolesRequest(contract, big.NewInt(7), role, account))
			},
			ErrMaxAssignees,
		},
		{
			"grantRootRoles without root admin",
			"0xd1a3b355000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000010000000000000000000000000000001111111111111111111111111111111111111111",
			func(e *EnhancedAccessControl, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
				return e.GrantRootRoles(t.Context(), opts, NewRootRolesRequest(contract, role, account))
			},
			ErrCannotGrantRoles,
		},
		{
			"revokeRoles on the root resource",
			"0xc2842458",
			func(e *EnhancedAccessControl, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
				return e.RevokeRoles(t.Context(), opts, NewRolesRequest(contract, big.NewInt(0), role, account))
			},
			ErrRootResourceNotAllowed,
		},
		{
			"revokeRootRoles with an invalid bitmap",
			"0x2a7b2d200000000000000000000000000000000000000000000000000000000000000002",
			func(e *EnhancedAccessControl, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
				return e.RevokeRootRoles(t.Context(), opts, NewRootRolesRequest(contract, big.NewInt(2), account))
			},
			ErrInvalidRoleBitmap,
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
	ctx := context.WithValue(t.Context(), marker{}, "enhancedaccesscontrol")
	contract := types.MustNewAddressFromHex("0xD4eBcbBdF463C9c45784603Db0dDD499BC44A8B4")
	account := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(got context.Context, e rpc.Element) error {
		require.Equal(t, "enhancedaccesscontrol", got.Value(marker{}))
		if e.Method == rpc.MethodETHSendRawTransaction {
			raw, err := encoding.Hex.Decode(e.Params.([]any)[0].(string))
			require.NoError(t, err)
			*e.Result.(*string) = core.Keccak256(raw).String()
			return nil
		}
		*e.Result.(*string) = "0x0000000000000000000000000000000000000000000000000000000000000001"
		return nil
	}).Twice()

	has, err := New(c).HasRoles(ctx, nil, NewRolesRequest(contract, big.NewInt(7), big.NewInt(1), account))
	require.NoError(t, err)
	require.True(t, has)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(11155111)).
		WithNonce(1).
		WithGasLimit(60_000).
		WithGasFeeCap(big.NewInt(2)).
		WithGasTipCap(big.NewInt(1))
	_, _, err = New(c).GrantRoles(ctx, bind.NewTransactOptions(key, tmpl), NewRolesRequest(contract, big.NewInt(7), big.NewInt(1), account))
	require.NoError(t, err)
}

func TestWritesReturnSignedTxOnBroadcastFailure(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	contract := types.MustNewAddressFromHex("0xD4eBcbBdF463C9c45784603Db0dDD499BC44A8B4")
	account := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")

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

	signed, hash, err := New(c).RevokeRoles(t.Context(), bind.NewTransactOptions(key, tmpl), NewRolesRequest(contract, big.NewInt(7), big.NewInt(1), account))
	require.ErrorContains(t, err, "enhancedaccesscontrol: revokeRoles: ")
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
