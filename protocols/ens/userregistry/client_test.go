package userregistry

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
	"github.com/ninja-protocol-labs/go-evmkit/protocols/ens/permissionedregistry"
	"github.com/ninja-protocol-labs/go-evmkit/protocols/ens/permissionedresolver"
	"github.com/ninja-protocol-labs/go-evmkit/protocols/ens/verifiablefactory"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/rpc/mocks"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc1967"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestReadsSendCallAndDecode(t *testing.T) {
	proxy := types.MustNewAddressFromHex("0x9005b27eea42c0fe651f00f0915f50bc463c1aed")
	impl := types.MustNewAddressFromHex("0x0822d199699f0a9d378617817a1439663234a126")
	from := types.MustNewAddressFromHex("0x6667c8dc9fbfec411e7c1ee2b24de960149f930f")
	opts := bind.NewCallOptions().WithFrom(from).WithBlock("0x1b4")

	for _, tc := range []struct {
		name     string
		to       *types.Address
		calldata string
		result   string
		call     func(u *UserRegistry) (any, error)
		want     string
	}{
		{"uriRenderer", proxy, "0x9c42d7e8", "0x0000000000000000000000000f5b101b6fc626b9b210bb5e70f60f3dd9ca0d96", func(u *UserRegistry) (any, error) {
			return u.URIRenderer(t.Context(), opts, permissionedregistry.NewContractRequest(proxy))
		}, "0x0f5B101b6Fc626b9b210bB5E70f60F3dd9cA0d96"},
		{"upgradeSet", proxy, "0xbf08765b", "0x000000000000000000000000f0a6f68c28603bdf2881ca17476ee477c72cd2fe", func(u *UserRegistry) (any, error) {
			return u.UpgradeSet(t.Context(), opts, permissionedregistry.NewContractRequest(proxy))
		}, "0xF0a6f68c28603bDF2881Ca17476Ee477C72cD2fE"},
		{"canUpgradeFrom", impl, "0xf41a143d0000000000000000000000000822d199699f0a9d378617817a1439663234a126", "0x0000000000000000000000000000000000000000000000000000000000000000", func(u *UserRegistry) (any, error) {
			return u.CanUpgradeFrom(t.Context(), opts, NewUpgradeFromRequest(impl, impl))
		}, "false"},
		{"proxiableUUID", impl, "0x52d1902d", "0x360894a13ba1a3210667c828492db98dca3e2076cc3735a920a3ca505d382bbc", func(u *UserRegistry) (any, error) {
			return u.ProxiableUUID(t.Context(), opts, permissionedregistry.NewContractRequest(impl))
		}, "0x360894a13ba1a3210667c828492db98dca3e2076cc3735a920a3ca505d382bbc"},
		{"upgradeInterfaceVersion", proxy, "0xad3cb1cc", "0x00000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000005352e302e30000000000000000000000000000000000000000000000000000000", func(u *UserRegistry) (any, error) {
			return u.UpgradeInterfaceVersion(t.Context(), opts, permissionedregistry.NewContractRequest(proxy))
		}, "5.0.0"},
		{"callInitialize", proxy, "0x37cb53a800000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000000", "0x", func(u *UserRegistry) (any, error) {
			return nil, u.CallInitialize(t.Context(), opts, NewInitializeRequest(proxy, nil))
		}, "<nil>"},
		{"callUpgradeToAndCall", proxy, "0x4f1ef2860000000000000000000000000822d199699f0a9d378617817a1439663234a12600000000000000000000000000000000000000000000000000000000000000400000000000000000000000000000000000000000000000000000000000000000", "0x", func(u *UserRegistry) (any, error) {
			return nil, u.CallUpgradeToAndCall(t.Context(), opts, erc1967.NewUpgradeToAndCallRequest(proxy, impl, nil))
		}, "<nil>"},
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
				require.Equal(t, tc.to.String(), call.To)
				require.Equal(t, from.String(), call.From)
				require.Equal(t, tc.calldata, call.Data)
				require.Equal(t, "0x1b4", params[1])
				*e.Result.(*string) = tc.result
				return nil
			}).Once()

			got, err := tc.call(New(c))
			require.NoError(t, err)
			require.Equal(t, tc.want, fmt.Sprint(got))
		})
	}
}

func TestEmbeddedRegistrySharesTheRPCClient(t *testing.T) {
	proxy := types.MustNewAddressFromHex("0x9005b27eea42c0fe651f00f0915f50bc463c1aed")

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		call := e.Params.([]any)[0].(*rpc.CallArgs)
		require.Equal(t, proxy.String(), call.To)
		require.Equal(t, encoding.Hex.EncodePrefixed(permissionedregistry.EncodeIsEmancipated()), call.Data)
		*e.Result.(*string) = "0x0000000000000000000000000000000000000000000000000000000000000001"
		return nil
	}).Once()

	emancipated, err := New(c).IsEmancipated(t.Context(), nil, permissionedregistry.NewContractRequest(proxy))
	require.NoError(t, err)
	require.True(t, emancipated)
}

func TestCallsMapRevertToTypedErrors(t *testing.T) {
	proxy := types.MustNewAddressFromHex("0x9005b27eea42c0fe651f00f0915f50bc463c1aed")
	impl := types.MustNewAddressFromHex("0x0822d199699f0a9d378617817a1439663234a126")
	actor := types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")

	for _, tc := range []struct {
		name   string
		data   string
		call   func(u *UserRegistry) error
		want   error
		prefix string
	}{
		{"initialize twice", `"0xf92ee8a9"`, func(u *UserRegistry) error {
			return u.CallInitialize(t.Context(), nil, NewInitializeRequest(proxy, []permissionedresolver.Grant{*permissionedresolver.NewGrant(actor, big.NewInt(1))}))
		}, ErrInvalidInitialization, "userregistry: callInitialize: "},
		{"initialize without roles", `"0x49e27cff"`, func(u *UserRegistry) error {
			return u.CallInitialize(t.Context(), nil, NewInitializeRequest(proxy, nil))
		}, ErrInvalidOwner, "userregistry: callInitialize: "},
		{"upgrade to unapproved target", `"0xf74d7dd0000000000000000000000000115eb53f0c60696633855f90b138178fb40b2b2c"`, func(u *UserRegistry) error {
			return u.CallUpgradeToAndCall(t.Context(), nil, erc1967.NewUpgradeToAndCallRequest(proxy, impl, nil))
		}, ErrUpgradeTargetNotApproved, "userregistry: callUpgradeToAndCall: "},
		{"upgrade rejected by the verifiable proxy", `"0xca3316870000000000000000000000000822d199699f0a9d378617817a1439663234a1260000000000000000000000000822d199699f0a9d378617817a1439663234a126"`, func(u *UserRegistry) error {
			return u.CallUpgradeToAndCall(t.Context(), nil, erc1967.NewUpgradeToAndCallRequest(proxy, impl, nil))
		}, verifiablefactory.ErrInvalidUpgradeTarget, "userregistry: callUpgradeToAndCall: "},
		{"upgrade without the role", `"0x4b27a13300000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000010000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000beef"`, func(u *UserRegistry) error {
			return u.CallUpgradeToAndCall(t.Context(), nil, erc1967.NewUpgradeToAndCallRequest(proxy, impl, nil))
		}, enhancedaccesscontrol.ErrUnauthorizedAccountRoles, "userregistry: callUpgradeToAndCall: "},
		{"proxiableUUID through the proxy", `"0xe07c8dba"`, func(u *UserRegistry) error {
			_, err := u.ProxiableUUID(t.Context(), nil, permissionedregistry.NewContractRequest(proxy))
			return err
		}, erc1967.ErrUUPSUnauthorizedCallContext, "userregistry: proxiableUUID: "},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).Return(fmt.Errorf("rpc: eth_call: %w", &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(tc.data)})).Once()

			err := tc.call(New(c))
			require.ErrorIs(t, err, tc.want)
			require.ErrorContains(t, err, tc.prefix)
		})
	}
}

func TestReadsRejectMalformedResult(t *testing.T) {
	proxy := types.MustNewAddressFromHex("0x9005b27eea42c0fe651f00f0915f50bc463c1aed")

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		*e.Result.(*string) = "0xff00"
		return nil
	}).Times(3)

	u := NewUserRegistryReader(c)
	_, err := u.URIRenderer(t.Context(), nil, permissionedregistry.NewContractRequest(proxy))
	require.ErrorContains(t, err, "userregistry: decodeAddress: ")
	_, err = u.UpgradeSet(t.Context(), nil, permissionedregistry.NewContractRequest(proxy))
	require.ErrorContains(t, err, "userregistry: decodeAddress: ")
	_, err = u.CanUpgradeFrom(t.Context(), nil, NewUpgradeFromRequest(proxy, proxy))
	require.ErrorContains(t, err, "verifiablefactory: decodeCanUpgradeFrom: ")
}

func TestMethodsRejectInvalidRequestsWithoutRPC(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	proxy := types.MustNewAddressFromHex("0x9005b27eea42c0fe651f00f0915f50bc463c1aed")
	u := New(mocks.NewClient(t))
	topts := bind.NewTransactOptions(key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil))

	for _, tc := range []struct {
		name string
		call func() error
		want string
	}{
		{"uriRenderer", func() error {
			_, err := u.URIRenderer(t.Context(), nil, nil)
			return err
		}, "userregistry: uriRenderer: invalid request: request is nil"},
		{"upgradeSet", func() error {
			_, err := u.UpgradeSet(t.Context(), nil, permissionedregistry.NewContractRequest(nil))
			return err
		}, "userregistry: upgradeSet: invalid request: contract is nil"},
		{"canUpgradeFrom", func() error {
			_, err := u.CanUpgradeFrom(t.Context(), nil, NewUpgradeFromRequest(proxy, nil))
			return err
		}, "userregistry: canUpgradeFrom: invalid request: previous is nil"},
		{"proxiableUUID", func() error {
			_, err := u.ProxiableUUID(t.Context(), nil, nil)
			return err
		}, "userregistry: proxiableUUID: invalid request: request is nil"},
		{"upgradeInterfaceVersion", func() error {
			_, err := u.UpgradeInterfaceVersion(t.Context(), nil, nil)
			return err
		}, "userregistry: upgradeInterfaceVersion: invalid request: request is nil"},
		{"callInitialize", func() error {
			return u.CallInitialize(t.Context(), nil, NewInitializeRequest(proxy, []permissionedresolver.Grant{{}}))
		}, "userregistry: callInitialize: invalid request: grants[0] account is nil"},
		{"callUpgradeToAndCall", func() error {
			return u.CallUpgradeToAndCall(t.Context(), nil, nil)
		}, "userregistry: callUpgradeToAndCall: invalid request: request is nil"},
		{"initialize", func() error {
			signed, err := u.Initialize(t.Context(), topts, nil)
			require.Nil(t, signed)
			return err
		}, "userregistry: initialize: invalid request: request is nil"},
		{"upgradeToAndCall", func() error {
			signed, err := u.UpgradeToAndCall(t.Context(), topts, nil)
			require.Nil(t, signed)
			return err
		}, "userregistry: upgradeToAndCall: invalid request: request is nil"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.call()
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			require.EqualError(t, err, tc.want)
		})
	}
}

func TestInitializeSignsAndSendsToTheProxy(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	sender := core.PubkeyToAddress(key.PublicKey())
	proxy := types.MustNewAddressFromHex("0x9005b27eea42c0fe651f00f0915f50bc463c1aed")
	first := types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")
	second := types.MustNewAddressFromHex("0x4444444444444444444444444444444444444444")
	roles, ok := new(big.Int).SetString("10000000000000000000000000000011", 16)
	require.True(t, ok)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(11155111)).
		WithNonce(2).
		WithGasLimit(400_000).
		WithGasFeeCap(big.NewInt(30_000_000_000)).
		WithGasTipCap(big.NewInt(1_000_000_000))

	var raw []byte
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		require.Equal(t, rpc.MethodETHSendRawTransaction, e.Method)
		raw, err = encoding.Hex.Decode(e.Params.([]any)[0].(string))
		require.NoError(t, err)
		*e.Result.(*string) = core.Keccak256(raw).String()
		return nil
	}).Once()

	signed, err := NewUserRegistryWriter(c).Initialize(t.Context(), bind.NewTransactOptions(key, tmpl), NewInitializeRequest(proxy, []permissionedresolver.Grant{*permissionedresolver.NewGrant(first, roles), *permissionedresolver.NewGrant(second, big.NewInt(1))}))
	require.NoError(t, err)
	hash, err := signed.Hash()
	require.NoError(t, err)
	require.True(t, hash.Equal(core.Keccak256(raw)))
	require.Equal(t, uint64(2), signed.AddressNonce())

	decoded, err := core.DecodeTransaction(raw)
	require.NoError(t, err)
	dyn, ok := decoded.(*core.DynamicFeeTx)
	require.True(t, ok)
	require.True(t, dyn.To.Equal(proxy))
	require.Equal(t, "0x37cb53a8000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000020000000000000000000000003333333333333333333333333333333333333333000000000000000000000000000000001000000000000000000000000000001100000000000000000000000044444444444444444444444444444444444444440000000000000000000000000000000000000000000000000000000000000001", encoding.Hex.EncodePrefixed(dyn.Data))
	from, err := decoded.Sender()
	require.NoError(t, err)
	require.True(t, from.Equal(sender))
}

func TestUpgradeToAndCallSignsAndSendsToTheProxy(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	proxy := types.MustNewAddressFromHex("0x9005b27eea42c0fe651f00f0915f50bc463c1aed")
	impl := types.MustNewAddressFromHex("0x0822d199699f0a9d378617817a1439663234a126")

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(11155111)).
		WithNonce(3).
		WithGasLimit(200_000).
		WithGasFeeCap(big.NewInt(30_000_000_000)).
		WithGasTipCap(big.NewInt(1_000_000_000))

	var raw []byte
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		require.Equal(t, rpc.MethodETHSendRawTransaction, e.Method)
		raw, err = encoding.Hex.Decode(e.Params.([]any)[0].(string))
		require.NoError(t, err)
		*e.Result.(*string) = core.Keccak256(raw).String()
		return nil
	}).Once()

	signed, err := NewUserRegistryWriter(c).UpgradeToAndCall(t.Context(), bind.NewTransactOptions(key, tmpl), erc1967.NewUpgradeToAndCallRequest(proxy, impl, nil))
	require.NoError(t, err)
	hash, err := signed.Hash()
	require.NoError(t, err)
	require.True(t, hash.Equal(core.Keccak256(raw)))

	decoded, err := core.DecodeTransaction(raw)
	require.NoError(t, err)
	dyn, ok := decoded.(*core.DynamicFeeTx)
	require.True(t, ok)
	require.True(t, dyn.To.Equal(proxy))
	require.Equal(t, "0x4f1ef2860000000000000000000000000822d199699f0a9d378617817a1439663234a12600000000000000000000000000000000000000000000000000000000000000400000000000000000000000000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(dyn.Data))
}

func TestTransactionsMapEstimateRevertToTypedErrors(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	proxy := types.MustNewAddressFromHex("0x9005b27eea42c0fe651f00f0915f50bc463c1aed")
	impl := types.MustNewAddressFromHex("0x0822d199699f0a9d378617817a1439663234a126")
	actor := types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(11155111)).
		WithNonce(4).
		WithGasFeeCap(big.NewInt(30_000_000_000)).
		WithGasTipCap(big.NewInt(1_000_000_000))

	c := mocks.NewClient(t)
	c.EXPECT().Batch(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, elems rpc.Elements) error {
		require.Equal(t, rpc.MethodETHEstimateGas, elems.GetMethod(0))
		return fmt.Errorf("rpc: %s: %w", rpc.MethodETHEstimateGas, &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0xf92ee8a9"`)})
	}).Once()
	c.EXPECT().Batch(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, elems rpc.Elements) error {
		require.Equal(t, rpc.MethodETHEstimateGas, elems.GetMethod(0))
		return fmt.Errorf("rpc: %s: %w", rpc.MethodETHEstimateGas, &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0xf74d7dd00000000000000000000000000822d199699f0a9d378617817a1439663234a126"`)})
	}).Once()

	signed, err := NewUserRegistryWriter(c).Initialize(t.Context(), bind.NewTransactOptions(key, tmpl), NewInitializeRequest(proxy, []permissionedresolver.Grant{*permissionedresolver.NewGrant(actor, big.NewInt(1))}))
	require.ErrorIs(t, err, ErrInvalidInitialization)
	require.ErrorContains(t, err, "userregistry: initialize: ")
	require.Nil(t, signed)

	signed, err = NewUserRegistryWriter(c).UpgradeToAndCall(t.Context(), bind.NewTransactOptions(key, tmpl), erc1967.NewUpgradeToAndCallRequest(proxy, impl, nil))
	require.ErrorIs(t, err, ErrUpgradeTargetNotApproved)
	require.ErrorContains(t, err, "userregistry: upgradeToAndCall: ")
	require.Nil(t, signed)
}
