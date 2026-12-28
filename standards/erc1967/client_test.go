package erc1967

import (
	"context"
	"encoding/json/v2"
	"errors"
	"math/big"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/rpc/mocks"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestSlotGettersReadStorage(t *testing.T) {
	proxy := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	stored := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")

	for _, tc := range []struct {
		name string
		slot [32]byte
		call func(e *ERC1967) (*types.Address, error)
	}{
		{"implementation", ImplementationSlot(), func(e *ERC1967) (*types.Address, error) {
			return e.GetImplementation(t.Context(), bind.NewCallOptions().WithBlock("0x1b4"), NewGetImplementationRequest(proxy))
		}},
		{"admin", AdminSlot(), func(e *ERC1967) (*types.Address, error) {
			return e.GetAdmin(t.Context(), bind.NewCallOptions().WithBlock("0x1b4"), NewGetAdminRequest(proxy))
		}},
		{"beacon", BeaconSlot(), func(e *ERC1967) (*types.Address, error) {
			return e.GetBeacon(t.Context(), bind.NewCallOptions().WithBlock("0x1b4"), NewGetBeaconRequest(proxy))
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				require.Equal(t, rpc.MethodETHGetStorageAt, e.Method)
				require.Equal(t, []any{proxy.String(), encoding.Hex.EncodePrefixed(tc.slot[:]), "0x1b4"}, e.Params)
				*e.Result.(*string) = encoding.Hex.EncodePrefixed(append(make([]byte, 12), stored.Bytes()...))
				return nil
			}).Once()

			got, err := tc.call(New(c))
			require.NoError(t, err)
			require.True(t, got.Equal(stored))
		})
	}
}

func TestGetImplementationEmptySlotIsNil(t *testing.T) {
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		require.Equal(t, rpc.BlockTagLatest, e.Params.([]any)[2])
		*e.Result.(*string) = "0x0000000000000000000000000000000000000000000000000000000000000000"
		return nil
	}).Once()

	got, err := NewERC1967Reader(c).GetImplementation(t.Context(), nil, NewGetImplementationRequest(types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")))
	require.NoError(t, err)
	require.Nil(t, got)
}

func TestGetImplementationRejectsDirtySlot(t *testing.T) {
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		*e.Result.(*string) = "0x0100000000000000000000002222222222222222222222222222222222222222"
		return nil
	}).Once()

	got, err := NewERC1967Reader(c).GetImplementation(t.Context(), nil, NewGetImplementationRequest(types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")))
	require.ErrorIs(t, err, ErrInvalidSlotValue)
	require.Nil(t, got)
}

func TestSlotGettersRejectStateOverrideWithoutRPC(t *testing.T) {
	proxy := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	opts := bind.NewCallOptions().WithStateOverride(rpc.NewStateOverride().WithCode(proxy, []byte{0x00}))
	e := NewERC1967Reader(mocks.NewClient(t))

	_, err := e.GetImplementation(t.Context(), opts, NewGetImplementationRequest(proxy))
	require.ErrorIs(t, err, bind.ErrInvalidOptions)
	_, err = e.GetAdmin(t.Context(), opts, NewGetAdminRequest(proxy))
	require.ErrorIs(t, err, bind.ErrInvalidOptions)
	_, err = e.GetBeacon(t.Context(), opts, NewGetBeaconRequest(proxy))
	require.ErrorIs(t, err, bind.ErrInvalidOptions)
}

func TestSlotGettersRejectInvalidRequest(t *testing.T) {
	e := NewERC1967Reader(mocks.NewClient(t))

	_, err := e.GetImplementation(t.Context(), nil, NewGetImplementationRequest(nil))
	require.EqualError(t, err, "erc1967: getImplementation: invalid request: proxy is nil")
	_, err = e.GetAdmin(t.Context(), nil, NewGetAdminRequest(nil))
	require.EqualError(t, err, "erc1967: getAdmin: invalid request: proxy is nil")
	_, err = e.GetBeacon(t.Context(), nil, NewGetBeaconRequest(nil))
	require.EqualError(t, err, "erc1967: getBeacon: invalid request: proxy is nil")
	_, err = e.BeaconImplementation(t.Context(), nil, NewBeaconImplementationRequest(nil))
	require.EqualError(t, err, "erc1967: beaconImplementation: invalid request: beacon is nil")
	_, err = e.ProxiableUUID(t.Context(), nil, NewProxiableUUIDRequest(nil))
	require.EqualError(t, err, "erc1967: proxiableUUID: invalid request: contract is nil")
}

func TestBeaconImplementation(t *testing.T) {
	beacon := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	implementation := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	result, err := implementationFn.EncodeReturn(implementation)
	require.NoError(t, err)

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		require.Equal(t, rpc.MethodETHCall, e.Method)
		call := e.Params.([]any)[0].(*rpc.CallArgs)
		require.Equal(t, beacon.String(), call.To)
		require.Equal(t, "0x5c60da1b", call.Data)
		*e.Result.(*string) = encoding.Hex.EncodePrefixed(result)
		return nil
	}).Once()

	got, err := NewERC1967Reader(c).BeaconImplementation(t.Context(), nil, NewBeaconImplementationRequest(beacon))
	require.NoError(t, err)
	require.True(t, got.Equal(implementation))
}

func TestBeaconImplementationNotBeacon(t *testing.T) {
	beacon := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")

	empty := mocks.NewClient(t)
	empty.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		*e.Result.(*string) = "0x"
		return nil
	}).Once()
	_, err := NewERC1967Reader(empty).BeaconImplementation(t.Context(), nil, NewBeaconImplementationRequest(beacon))
	require.ErrorIs(t, err, ErrNotBeacon)

	reverted := mocks.NewClient(t)
	reverted.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{Code: 3, Message: "execution reverted"}).Once()
	_, err = NewERC1967Reader(reverted).BeaconImplementation(t.Context(), nil, NewBeaconImplementationRequest(beacon))
	require.ErrorIs(t, err, ErrNotBeacon)

	transport := mocks.NewClient(t)
	transport.EXPECT().Call(mock.Anything, mock.Anything).Return(errors.New("rpc: send http request: connection refused")).Once()
	_, err = NewERC1967Reader(transport).BeaconImplementation(t.Context(), nil, NewBeaconImplementationRequest(beacon))
	require.ErrorContains(t, err, "connection refused")
	require.NotErrorIs(t, err, ErrNotBeacon)

	params := mocks.NewClient(t)
	params.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{Code: -32602, Message: "invalid params"}).Once()
	_, err = NewERC1967Reader(params).BeaconImplementation(t.Context(), nil, NewBeaconImplementationRequest(beacon))
	require.ErrorContains(t, err, "invalid params")
	require.NotErrorIs(t, err, ErrNotBeacon)
}

func TestProxiableUUID(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	result, err := proxiableUUIDFn.EncodeReturn(implementationSlot[:])
	require.NoError(t, err)

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		call := e.Params.([]any)[0].(*rpc.CallArgs)
		require.Equal(t, "0x52d1902d", call.Data)
		*e.Result.(*string) = encoding.Hex.EncodePrefixed(result)
		return nil
	}).Once()

	got, err := NewERC1967Reader(c).ProxiableUUID(t.Context(), nil, NewProxiableUUIDRequest(contract))
	require.NoError(t, err)
	require.Equal(t, implementationSlot[:], got.Bytes())
}

func TestProxiableUUIDOnUUPSProxyIsNotImplemented(t *testing.T) {
	sel := errUUPSUnauthorizedCallContext.Selector()
	raw, err := json.Marshal(encoding.Hex.EncodePrefixed(sel[:]))
	require.NoError(t, err)

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{Code: 3, Message: "execution reverted", Data: raw}).Once()

	got, err := NewERC1967Reader(c).ProxiableUUID(t.Context(), nil, NewProxiableUUIDRequest(types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")))
	require.ErrorIs(t, err, ErrNotImplementedERC1822)
	require.ErrorIs(t, err, ErrUUPSUnauthorizedCallContext)
	require.Nil(t, got)
}

func TestUpgradeInterfaceVersion(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	result, err := upgradeInterfaceVersionFn.EncodeReturn("5.0.0")
	require.NoError(t, err)

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		call := e.Params.([]any)[0].(*rpc.CallArgs)
		require.Equal(t, contract.String(), call.To)
		require.Equal(t, "0xad3cb1cc", call.Data)
		*e.Result.(*string) = encoding.Hex.EncodePrefixed(result)
		return nil
	}).Once()

	got, err := NewERC1967Reader(c).UpgradeInterfaceVersion(t.Context(), nil, NewUpgradeInterfaceVersionRequest(contract))
	require.NoError(t, err)
	require.Equal(t, "5.0.0", got)
}

func TestCallUpgradesSendCalldataToTarget(t *testing.T) {
	admin := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	proxy := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	implementation := types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")
	owner := types.MustNewAddressFromHex("0x4444444444444444444444444444444444444444")
	uupsData, err := EncodeUpgradeToAndCall(implementation, nil)
	require.NoError(t, err)
	beaconData, err := EncodeBeaconUpgradeTo(implementation)
	require.NoError(t, err)
	adminData, err := EncodeProxyAdminUpgradeAndCall(proxy, implementation, nil)
	require.NoError(t, err)

	for _, tc := range []struct {
		name string
		to   *types.Address
		data []byte
		call func(e *ERC1967, opts *bind.CallOptions) error
	}{
		{"uups", proxy, uupsData, func(e *ERC1967, opts *bind.CallOptions) error {
			return e.CallUpgradeToAndCall(t.Context(), opts, NewUpgradeToAndCallRequest(proxy, implementation, nil))
		}},
		{"beacon", proxy, beaconData, func(e *ERC1967, opts *bind.CallOptions) error {
			return e.CallUpgradeBeacon(t.Context(), opts, NewUpgradeBeaconRequest(proxy, implementation))
		}},
		{"proxy admin", admin, adminData, func(e *ERC1967, opts *bind.CallOptions) error {
			return e.CallProxyAdminUpgradeAndCall(t.Context(), opts, NewProxyAdminUpgradeAndCallRequest(admin, proxy, implementation, nil))
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				require.Equal(t, rpc.MethodETHCall, e.Method)
				call := e.Params.([]any)[0].(*rpc.CallArgs)
				require.Equal(t, tc.to.String(), call.To)
				require.Equal(t, owner.String(), call.From)
				require.Equal(t, encoding.Hex.EncodePrefixed(tc.data), call.Data)
				*e.Result.(*string) = "0x"
				return nil
			}).Once()

			require.NoError(t, tc.call(New(c), bind.NewCallOptions().WithFrom(owner)))
		})
	}
}

func TestCallUpgradeMapsRevert(t *testing.T) {
	sel := errOwnableUnauthorizedAccount.Selector()
	args, err := abi.Pack(errOwnableUnauthorizedAccount.Inputs(), types.MustNewAddressFromHex("0x4444444444444444444444444444444444444444"))
	require.NoError(t, err)
	raw, err := json.Marshal(encoding.Hex.EncodePrefixed(append(sel[:], args...)))
	require.NoError(t, err)

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{Code: 3, Message: "execution reverted", Data: raw}).Once()

	err = NewERC1967Reader(c).CallUpgradeBeacon(t.Context(), nil, NewUpgradeBeaconRequest(types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111"), types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")))
	require.ErrorIs(t, err, ErrOwnableUnauthorizedAccount)
	require.ErrorContains(t, err, "erc1967: callUpgradeBeacon: ")
}

func TestUpgradeTransactionsRejectInvalidInput(t *testing.T) {
	e := New(mocks.NewClient(t))
	a := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")

	signed, err := e.UpgradeToAndCall(t.Context(), nil, NewUpgradeToAndCallRequest(nil, a, nil))
	require.EqualError(t, err, "erc1967: upgradeToAndCall: invalid request: proxy is nil")
	require.Nil(t, signed)
	_, err = e.UpgradeBeacon(t.Context(), nil, NewUpgradeBeaconRequest(a, nil))
	require.EqualError(t, err, "erc1967: upgradeBeacon: invalid request: implementation is nil")
	_, err = e.ProxyAdminUpgradeAndCall(t.Context(), nil, NewProxyAdminUpgradeAndCallRequest(nil, a, a, nil))
	require.EqualError(t, err, "erc1967: proxyAdminUpgradeAndCall: invalid request: proxyAdmin is nil")

	_, err = e.UpgradeToAndCall(t.Context(), nil, NewUpgradeToAndCallRequest(a, a, nil))
	require.ErrorIs(t, err, bind.ErrInvalidOptions)
	require.ErrorIs(t, e.CallUpgradeToAndCall(t.Context(), nil, NewUpgradeToAndCallRequest(nil, a, nil)), bind.ErrInvalidRequest)
	require.ErrorIs(t, e.CallUpgradeBeacon(t.Context(), nil, NewUpgradeBeaconRequest(nil, a)), bind.ErrInvalidRequest)
	require.ErrorIs(t, e.CallProxyAdminUpgradeAndCall(t.Context(), nil, NewProxyAdminUpgradeAndCallRequest(a, nil, a, nil)), bind.ErrInvalidRequest)
	_, err = e.UpgradeInterfaceVersion(t.Context(), nil, NewUpgradeInterfaceVersionRequest(nil))
	require.EqualError(t, err, "erc1967: upgradeInterfaceVersion: invalid request: contract is nil")
}

func TestProxyAdminUpgradeAndCallBuildsTransaction(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xad41))
	require.NoError(t, err)
	admin := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	proxy := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	implementation := types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")
	calldata, err := EncodeProxyAdminUpgradeAndCall(proxy, implementation, []byte{0x01})
	require.NoError(t, err)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(84532)).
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

	signed, err := NewERC1967Writer(c).ProxyAdminUpgradeAndCall(t.Context(), bind.NewTransactOptions(key, tmpl).WithValue(big.NewInt(5)), NewProxyAdminUpgradeAndCallRequest(admin, proxy, implementation, []byte{0x01}))
	require.NoError(t, err)
	hash, err := signed.Hash()
	require.NoError(t, err)
	require.True(t, hash.Equal(core.Keccak256(raw)))

	decoded, err := core.DecodeTransaction(raw)
	require.NoError(t, err)
	dyn, ok := decoded.(*core.DynamicFeeTx)
	require.True(t, ok)
	require.True(t, dyn.To.Equal(admin))
	require.Equal(t, calldata, dyn.Data)
	require.Equal(t, int64(5), dyn.Value.Int64())
	from, err := decoded.Sender()
	require.NoError(t, err)
	require.True(t, from.Equal(core.PubkeyToAddress(key.PublicKey())))
	require.Equal(t, uint64(3), signed.AddressNonce())
}

func TestUpgradeToAndCallAndUpgradeBeaconBuildTransactions(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xbeac))
	require.NoError(t, err)
	target := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	implementation := types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")
	uupsData, err := EncodeUpgradeToAndCall(implementation, []byte{0x02})
	require.NoError(t, err)
	beaconData, err := EncodeBeaconUpgradeTo(implementation)
	require.NoError(t, err)

	for _, tc := range []struct {
		name string
		data []byte
		send func(e *ERC1967, opts *bind.TransactOptions) (core.Transaction, error)
	}{
		{"uups", uupsData, func(e *ERC1967, opts *bind.TransactOptions) (core.Transaction, error) {
			return e.UpgradeToAndCall(t.Context(), opts, NewUpgradeToAndCallRequest(target, implementation, []byte{0x02}))
		}},
		{"beacon", beaconData, func(e *ERC1967, opts *bind.TransactOptions) (core.Transaction, error) {
			return e.UpgradeBeacon(t.Context(), opts, NewUpgradeBeaconRequest(target, implementation))
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
				WithChainID(big.NewInt(84532)).
				WithNonce(11).
				WithGasLimit(150_000).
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

			signed, err := tc.send(New(c), bind.NewTransactOptions(key, tmpl))
			require.NoError(t, err)
			hash, err := signed.Hash()
			require.NoError(t, err)
			require.True(t, hash.Equal(core.Keccak256(raw)))
			require.Equal(t, uint64(11), signed.AddressNonce())
			decoded, err := core.DecodeTransaction(raw)
			require.NoError(t, err)
			dyn, ok := decoded.(*core.DynamicFeeTx)
			require.True(t, ok)
			require.True(t, dyn.To.Equal(target))
			require.Equal(t, tc.data, dyn.Data)
			require.Zero(t, dyn.Value.Sign())
		})
	}
}

func TestUpgradeTransactionMapsBroadcastRevert(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xbeac))
	require.NoError(t, err)
	sel := errERC1967InvalidImplementation.Selector()
	args, err := abi.Pack(errERC1967InvalidImplementation.Inputs(), types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333"))
	require.NoError(t, err)
	raw, err := json.Marshal(encoding.Hex.EncodePrefixed(append(sel[:], args...)))
	require.NoError(t, err)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(84532)).
		WithNonce(1).
		WithGasLimit(100_000).
		WithGasFeeCap(big.NewInt(30_000_000_000)).
		WithGasTipCap(big.NewInt(1_000_000_000))
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{Code: 3, Message: "execution reverted", Data: raw}).Times(2)

	signed, err := NewERC1967Writer(c).UpgradeToAndCall(t.Context(), bind.NewTransactOptions(key, tmpl), NewUpgradeToAndCallRequest(types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111"), types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333"), nil))
	require.ErrorIs(t, err, ErrInvalidImplementation)
	require.ErrorContains(t, err, "erc1967: upgradeToAndCall: ")
	require.NotNil(t, signed, "the signed tx is returned even when broadcasting fails")
}
