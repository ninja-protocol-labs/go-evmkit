package lockedmigrationcontroller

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
	"github.com/ninja-protocol-labs/go-evmkit/protocols/ens/unlockedmigrationcontroller"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/rpc/mocks"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestReadsSendCallAndDecode(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x6029a063d69b09d23c52a754a90e4fe43adac3a8")
	from := types.MustNewAddressFromHex("0x6667c8dc9fbfec411e7c1ee2b24de960149f930f")
	namer := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	opts := bind.NewCallOptions().WithFrom(from).WithBlock("0x1b4")

	for _, tc := range []struct {
		name     string
		calldata string
		result   string
		call     func(m *LockedMigrationController) (any, error)
		want     string
	}{
		{"nameWrapper", "0x192cf07d", "0x0000000000000000000000000635513f179d50a207757e05759cbd106d7dfce8", func(m *LockedMigrationController) (any, error) {
			return m.NameWrapper(t.Context(), opts, unlockedmigrationcontroller.NewContractRequest(contract))
		}, "0x0635513f179D50A207757E05759CbD106d7dFcE8"},
		{"graveyard", "0x5c1a6b68", "0x000000000000000000000000b58a90a39d13cce1d0e192b5da5c47640855b04d", func(m *LockedMigrationController) (any, error) {
			return m.Graveyard(t.Context(), opts, unlockedmigrationcontroller.NewContractRequest(contract))
		}, "0xB58A90a39D13CcE1D0E192B5da5c47640855B04D"},
		{"ethRegistry", "0x47500708", "0x000000000000000000000000d4ebcbbdf463c9c45784603db0ddd499bc44a8b4", func(m *LockedMigrationController) (any, error) {
			return m.ETHRegistry(t.Context(), opts, unlockedmigrationcontroller.NewContractRequest(contract))
		}, "0xD4eBcbBdF463C9c45784603Db0dDD499BC44A8B4"},
		{"verifiableFactory", "0x18ad9b71", "0x000000000000000000000000da70306c98e97ece36f997a21368e53298572991", func(m *LockedMigrationController) (any, error) {
			return m.VerifiableFactory(t.Context(), opts, unlockedmigrationcontroller.NewContractRequest(contract))
		}, "0xDa70306C98E97eCe36F997a21368e53298572991"},
		{"wrapperRegistryImpl", "0x547c9d2d", "0x000000000000000000000000be768b63e5fbbfbb0ae97e9064e0002df8001880", func(m *LockedMigrationController) (any, error) {
			return m.WrapperRegistryImpl(t.Context(), opts, unlockedmigrationcontroller.NewContractRequest(contract))
		}, "0xBe768b63E5fBBFBB0Ae97E9064E0002dF8001880"},
		{"publicResolverSet", "0xf923b685", "0x0000000000000000000000005b2bd5208dac31905106d8e5a4973ae1cd7414f2", func(m *LockedMigrationController) (any, error) {
			return m.PublicResolverSet(t.Context(), opts, unlockedmigrationcontroller.NewContractRequest(contract))
		}, "0x5B2bd5208dac31905106d8e5a4973Ae1Cd7414F2"},
		{"publicResolver", "0xffeb4a30", "0x000000000000000000000000dc4a563d00f5c3012b699794eb9e13a561be386f", func(m *LockedMigrationController) (any, error) {
			return m.PublicResolver(t.Context(), opts, unlockedmigrationcontroller.NewContractRequest(contract))
		}, "0xdC4a563d00F5c3012b699794eB9e13A561Be386F"},
		{"contractNamer", "0x48ee1bcc", "0x000000000000000000000000606f2453484f4fa85b6e5fdb0e0bf777064bf9f3", func(m *LockedMigrationController) (any, error) {
			return m.ContractNamer(t.Context(), opts, unlockedmigrationcontroller.NewContractRequest(contract))
		}, "0x606f2453484f4Fa85b6E5FDB0E0bf777064bf9F3"},
		{"isContractNamer", "0x6f3ff7260000000000000000000000002222222222222222222222222222222222222222", "0x0000000000000000000000000000000000000000000000000000000000000001", func(m *LockedMigrationController) (any, error) {
			return m.IsContractNamer(t.Context(), opts, unlockedmigrationcontroller.NewNamerRequest(contract, namer))
		}, "true"},
		{"wrappedNode", "0x6e7a2116", "0x93cdeb708b7545dc668eb9280176169d1c33cfd8ed6f04690a0bcc88a93fc4ae", func(m *LockedMigrationController) (any, error) {
			return m.WrappedNode(t.Context(), opts, unlockedmigrationcontroller.NewContractRequest(contract))
		}, "0x93cdeb708b7545dc668eb9280176169d1c33cfd8ed6f04690a0bcc88a93fc4ae"},
		{"wrappedName", "0x9b224b1d", "0x000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000050365746800000000000000000000000000000000000000000000000000000000", func(m *LockedMigrationController) (any, error) {
			name, err := m.WrappedName(t.Context(), opts, unlockedmigrationcontroller.NewContractRequest(contract))
			return encoding.Hex.EncodePrefixed(name), err
		}, "0x0365746800"},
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

func TestSimulationsCallTheNameWrapper(t *testing.T) {
	nameWrapper := types.MustNewAddressFromHex("0x0635513f179D50A207757E05759CbD106d7dFcE8")
	controller := types.MustNewAddressFromHex("0x6029a063d69b09d23c52a754a90e4fe43adac3a8")
	holder := types.MustNewAddressFromHex("0xAF01A75196273a7eEd5C74445Ab53f3A0a775F99")
	owner := types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")
	zero := types.MustNewAddressFromHex("0x0000000000000000000000000000000000000000")
	resolver := types.MustNewAddressFromHex("0x4444444444444444444444444444444444444444")
	widget := unlockedmigrationcontroller.NewMigrationData("widget", owner, zero, resolver)
	vincent := unlockedmigrationcontroller.NewMigrationData("vincent", owner, zero, resolver)
	opts := bind.NewCallOptions().WithFrom(holder)

	for _, tc := range []struct {
		name     string
		calldata string
		call     func(m *LockedMigrationController) error
	}{
		{"callMigrate", "0xf242432a000000000000000000000000af01a75196273a7eed5c74445ab53f3a0a775f990000000000000000000000006029a063d69b09d23c52a754a90e4fe43adac3a8881871fc093eb89c3fdef658714f9e7d93a85830b400b4a0b6d61f70ef2849fc000000000000000000000000000000000000000000000000000000000000000100000000000000000000000000000000000000000000000000000000000000a000000000000000000000000000000000000000000000000000000000000000e00000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000008000000000000000000000000033333333333333333333333333333333333333330000000000000000000000000000000000000000000000000000000000000000000000000000000000000000444444444444444444444444444444444444444400000000000000000000000000000000000000000000000000000000000000067769646765740000000000000000000000000000000000000000000000000000", func(m *LockedMigrationController) error {
			return m.CallMigrate(t.Context(), opts, unlockedmigrationcontroller.NewMigrateRequest(nameWrapper, controller, holder, widget))
		}},
		{"callMigrateBatch", "0x2eb2c2d6000000000000000000000000af01a75196273a7eed5c74445ab53f3a0a775f990000000000000000000000006029a063d69b09d23c52a754a90e4fe43adac3a800000000000000000000000000000000000000000000000000000000000000a0000000000000000000000000000000000000000000000000000000000000010000000000000000000000000000000000000000000000000000000000000001600000000000000000000000000000000000000000000000000000000000000002881871fc093eb89c3fdef658714f9e7d93a85830b400b4a0b6d61f70ef2849fc9f6849600c75d150a272777dcd0fe27574c29985be70db34bf4da20457ddf693000000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000010000000000000000000000000000000000000000000000000000000000000001000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000004000000000000000000000000000000000000000000000000000000000000001000000000000000000000000000000000000000000000000000000000000000080000000000000000000000000333333333333333333333333333333333333333300000000000000000000000000000000000000000000000000000000000000000000000000000000000000004444444444444444444444444444444444444444000000000000000000000000000000000000000000000000000000000000000677696467657400000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000080000000000000000000000000333333333333333333333333333333333333333300000000000000000000000000000000000000000000000000000000000000000000000000000000000000004444444444444444444444444444444444444444000000000000000000000000000000000000000000000000000000000000000776696e63656e7400000000000000000000000000000000000000000000000000", func(m *LockedMigrationController) error {
			return m.CallMigrateBatch(t.Context(), opts, unlockedmigrationcontroller.NewMigrateBatchRequest(nameWrapper, controller, holder, []unlockedmigrationcontroller.MigrationData{*widget, *vincent}))
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				require.Equal(t, rpc.MethodETHCall, e.Method)
				call := e.Params.([]any)[0].(*rpc.CallArgs)
				require.Equal(t, nameWrapper.String(), call.To)
				require.Equal(t, holder.String(), call.From)
				require.Equal(t, tc.calldata, call.Data)
				*e.Result.(*string) = "0x"
				return nil
			}).Once()

			require.NoError(t, tc.call(New(c)))
		})
	}
}

func TestEmbeddedERC165SharesTheRPCClient(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x6029a063d69b09d23c52a754a90e4fe43adac3a8")
	supportsData, err := erc165.EncodeSupportsInterface(unlockedmigrationcontroller.IERC1155ReceiverID)
	require.NoError(t, err)

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		call := e.Params.([]any)[0].(*rpc.CallArgs)
		require.Equal(t, contract.String(), call.To)
		require.Equal(t, encoding.Hex.EncodePrefixed(supportsData), call.Data)
		*e.Result.(*string) = "0x0000000000000000000000000000000000000000000000000000000000000001"
		return nil
	}).Once()

	var client ILockedMigrationController = New(c)
	supported, err := client.SupportsInterface(t.Context(), nil, erc165.NewSupportsInterfaceRequest(contract, unlockedmigrationcontroller.IERC1155ReceiverID))
	require.NoError(t, err)
	require.True(t, supported)
}

func TestSimulationsMapRevertToTypedErrors(t *testing.T) {
	nameWrapper := types.MustNewAddressFromHex("0x0635513f179D50A207757E05759CbD106d7dFcE8")
	controller := types.MustNewAddressFromHex("0x6029a063d69b09d23c52a754a90e4fe43adac3a8")
	holder := types.MustNewAddressFromHex("0xAF01A75196273a7eEd5C74445Ab53f3A0a775F99")
	md := unlockedmigrationcontroller.NewMigrationData("widget", holder, holder, holder)

	for _, tc := range []struct {
		name string
		data string
		want error
	}{
		{"wrapped not locked", `"0x08c379a000000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000058577261707065644572726f723a3a30783162666538663061383831383731666330393365623839633366646566363538373134663965376439336138353833306234303062346130623664363166373065663238343966630000000000000000"`, ErrNameNotLocked},
		{"wrapped frozen approval", `"0x08c379a000000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000058577261707065644572726f723a3a30786134663037373133383831383731666330393365623839633366646566363538373134663965376439336138353833306234303062346130623664363166373065663238343966630000000000000000"`, ErrFrozenTokenApproval},
		{"raw invalid owner", `"0x49e27cff"`, unlockedmigrationcontroller.ErrInvalidOwner},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).Return(fmt.Errorf("rpc: eth_call: %w", &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(tc.data)})).Once()

			err := NewLockedMigrationControllerReader(c).CallMigrate(t.Context(), nil, unlockedmigrationcontroller.NewMigrateRequest(nameWrapper, controller, holder, md))
			require.ErrorIs(t, err, tc.want)
			require.ErrorContains(t, err, "lockedmigrationcontroller: callMigrate: ")
		})
	}
}

func TestReadsRejectMalformedResult(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x6029a063d69b09d23c52a754a90e4fe43adac3a8")

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		*e.Result.(*string) = "0xff00"
		return nil
	}).Times(4)

	m := NewLockedMigrationControllerReader(c)
	_, err := m.PublicResolver(t.Context(), nil, unlockedmigrationcontroller.NewContractRequest(contract))
	require.ErrorContains(t, err, "lockedmigrationcontroller: decodeAddress: ")
	_, err = m.IsContractNamer(t.Context(), nil, unlockedmigrationcontroller.NewNamerRequest(contract, contract))
	require.ErrorContains(t, err, "lockedmigrationcontroller: decodeIsContractNamer: ")
	_, err = m.WrappedNode(t.Context(), nil, unlockedmigrationcontroller.NewContractRequest(contract))
	require.ErrorContains(t, err, "lockedmigrationcontroller: decodeWrappedNode: ")
	_, err = m.WrappedName(t.Context(), nil, unlockedmigrationcontroller.NewContractRequest(contract))
	require.ErrorContains(t, err, "lockedmigrationcontroller: decodeWrappedName: ")
}

func TestMethodsRejectInvalidRequestsWithoutRPC(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	m := New(mocks.NewClient(t))
	topts := bind.NewTransactOptions(key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil))

	for _, tc := range []struct {
		name string
		call func() error
		want string
	}{
		{"nameWrapper", func() error {
			_, err := m.NameWrapper(t.Context(), nil, nil)
			return err
		}, "lockedmigrationcontroller: nameWrapper: invalid request: request is nil"},
		{"graveyard", func() error {
			_, err := m.Graveyard(t.Context(), nil, nil)
			return err
		}, "lockedmigrationcontroller: graveyard: invalid request: request is nil"},
		{"ethRegistry", func() error {
			_, err := m.ETHRegistry(t.Context(), nil, nil)
			return err
		}, "lockedmigrationcontroller: ethRegistry: invalid request: request is nil"},
		{"verifiableFactory", func() error {
			_, err := m.VerifiableFactory(t.Context(), nil, nil)
			return err
		}, "lockedmigrationcontroller: verifiableFactory: invalid request: request is nil"},
		{"wrapperRegistryImpl", func() error {
			_, err := m.WrapperRegistryImpl(t.Context(), nil, nil)
			return err
		}, "lockedmigrationcontroller: wrapperRegistryImpl: invalid request: request is nil"},
		{"publicResolverSet", func() error {
			_, err := m.PublicResolverSet(t.Context(), nil, nil)
			return err
		}, "lockedmigrationcontroller: publicResolverSet: invalid request: request is nil"},
		{"publicResolver", func() error {
			_, err := m.PublicResolver(t.Context(), nil, nil)
			return err
		}, "lockedmigrationcontroller: publicResolver: invalid request: request is nil"},
		{"contractNamer", func() error {
			_, err := m.ContractNamer(t.Context(), nil, nil)
			return err
		}, "lockedmigrationcontroller: contractNamer: invalid request: request is nil"},
		{"isContractNamer", func() error {
			_, err := m.IsContractNamer(t.Context(), nil, &unlockedmigrationcontroller.NamerRequest{})
			return err
		}, "lockedmigrationcontroller: isContractNamer: invalid request: contract is nil"},
		{"wrappedNode", func() error {
			_, err := m.WrappedNode(t.Context(), nil, &unlockedmigrationcontroller.ContractRequest{})
			return err
		}, "lockedmigrationcontroller: wrappedNode: invalid request: contract is nil"},
		{"wrappedName", func() error {
			_, err := m.WrappedName(t.Context(), nil, nil)
			return err
		}, "lockedmigrationcontroller: wrappedName: invalid request: request is nil"},
		{"callMigrate", func() error {
			return m.CallMigrate(t.Context(), nil, &unlockedmigrationcontroller.MigrateRequest{})
		}, "lockedmigrationcontroller: callMigrate: invalid request: token is nil"},
		{"callMigrateBatch", func() error {
			return m.CallMigrateBatch(t.Context(), nil, nil)
		}, "lockedmigrationcontroller: callMigrateBatch: invalid request: request is nil"},
		{"migrate", func() error {
			signed, err := m.Migrate(t.Context(), topts, nil)
			require.Nil(t, signed)
			return err
		}, "lockedmigrationcontroller: migrate: invalid request: request is nil"},
		{"migrateBatch", func() error {
			_, err := m.MigrateBatch(t.Context(), topts, &unlockedmigrationcontroller.MigrateBatchRequest{})
			return err
		}, "lockedmigrationcontroller: migrateBatch: invalid request: token is nil"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.call()
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			require.EqualError(t, err, tc.want)
		})
	}
}

func TestWritesSignAndSendToTheNameWrapper(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	sender := core.PubkeyToAddress(key.PublicKey())
	nameWrapper := types.MustNewAddressFromHex("0x0635513f179D50A207757E05759CbD106d7dFcE8")
	controller := types.MustNewAddressFromHex("0x6029a063d69b09d23c52a754a90e4fe43adac3a8")
	holder := types.MustNewAddressFromHex("0xAF01A75196273a7eEd5C74445Ab53f3A0a775F99")
	owner := types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")
	zero := types.MustNewAddressFromHex("0x0000000000000000000000000000000000000000")
	resolver := types.MustNewAddressFromHex("0x4444444444444444444444444444444444444444")
	widget := unlockedmigrationcontroller.NewMigrationData("widget", owner, zero, resolver)
	vincent := unlockedmigrationcontroller.NewMigrationData("vincent", owner, zero, resolver)

	for _, tc := range []struct {
		name     string
		calldata string
		send     func(m *LockedMigrationController, opts *bind.TransactOptions) (core.Transaction, error)
	}{
		{"migrate", "0xf242432a000000000000000000000000af01a75196273a7eed5c74445ab53f3a0a775f990000000000000000000000006029a063d69b09d23c52a754a90e4fe43adac3a8881871fc093eb89c3fdef658714f9e7d93a85830b400b4a0b6d61f70ef2849fc000000000000000000000000000000000000000000000000000000000000000100000000000000000000000000000000000000000000000000000000000000a000000000000000000000000000000000000000000000000000000000000000e00000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000008000000000000000000000000033333333333333333333333333333333333333330000000000000000000000000000000000000000000000000000000000000000000000000000000000000000444444444444444444444444444444444444444400000000000000000000000000000000000000000000000000000000000000067769646765740000000000000000000000000000000000000000000000000000", func(m *LockedMigrationController, opts *bind.TransactOptions) (core.Transaction, error) {
			return m.Migrate(t.Context(), opts, unlockedmigrationcontroller.NewMigrateRequest(nameWrapper, controller, holder, widget))
		}},
		{"migrateBatch", "0x2eb2c2d6000000000000000000000000af01a75196273a7eed5c74445ab53f3a0a775f990000000000000000000000006029a063d69b09d23c52a754a90e4fe43adac3a800000000000000000000000000000000000000000000000000000000000000a0000000000000000000000000000000000000000000000000000000000000010000000000000000000000000000000000000000000000000000000000000001600000000000000000000000000000000000000000000000000000000000000002881871fc093eb89c3fdef658714f9e7d93a85830b400b4a0b6d61f70ef2849fc9f6849600c75d150a272777dcd0fe27574c29985be70db34bf4da20457ddf693000000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000010000000000000000000000000000000000000000000000000000000000000001000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000004000000000000000000000000000000000000000000000000000000000000001000000000000000000000000000000000000000000000000000000000000000080000000000000000000000000333333333333333333333333333333333333333300000000000000000000000000000000000000000000000000000000000000000000000000000000000000004444444444444444444444444444444444444444000000000000000000000000000000000000000000000000000000000000000677696467657400000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000080000000000000000000000000333333333333333333333333333333333333333300000000000000000000000000000000000000000000000000000000000000000000000000000000000000004444444444444444444444444444444444444444000000000000000000000000000000000000000000000000000000000000000776696e63656e7400000000000000000000000000000000000000000000000000", func(m *LockedMigrationController, opts *bind.TransactOptions) (core.Transaction, error) {
			return m.MigrateBatch(t.Context(), opts, unlockedmigrationcontroller.NewMigrateBatchRequest(nameWrapper, controller, holder, []unlockedmigrationcontroller.MigrationData{*widget, *vincent}))
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
				WithChainID(big.NewInt(11155111)).
				WithNonce(7).
				WithGasLimit(900_000).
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
			require.Equal(t, uint64(7), signed.AddressNonce())

			decoded, err := core.DecodeTransaction(raw)
			require.NoError(t, err)
			dyn, ok := decoded.(*core.DynamicFeeTx)
			require.True(t, ok)
			require.True(t, dyn.To.Equal(nameWrapper))
			require.Zero(t, dyn.Value.Sign())
			require.Equal(t, tc.calldata, encoding.Hex.EncodePrefixed(dyn.Data))
			from, err := decoded.Sender()
			require.NoError(t, err)
			require.True(t, from.Equal(sender))
		})
	}
}

func TestWritesMapEstimateRevertToTypedErrors(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	nameWrapper := types.MustNewAddressFromHex("0x0635513f179D50A207757E05759CbD106d7dFcE8")
	controller := types.MustNewAddressFromHex("0x6029a063d69b09d23c52a754a90e4fe43adac3a8")
	holder := types.MustNewAddressFromHex("0xAF01A75196273a7eEd5C74445Ab53f3A0a775F99")

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(11155111)).
		WithNonce(7).
		WithGasFeeCap(big.NewInt(30_000_000_000)).
		WithGasTipCap(big.NewInt(1_000_000_000))

	c := mocks.NewClient(t)
	c.EXPECT().Batch(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, elems rpc.Elements) error {
		require.Equal(t, 1, elems.Len())
		require.Equal(t, rpc.MethodETHEstimateGas, elems.GetMethod(0))
		return fmt.Errorf("rpc: %s: %w", rpc.MethodETHEstimateGas, &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x08c379a000000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000058577261707065644572726f723a3a30786134663037373133383831383731666330393365623839633366646566363538373134663965376439336138353833306234303062346130623664363166373065663238343966630000000000000000"`)})
	}).Once()

	signed, err := NewLockedMigrationControllerWriter(c).Migrate(t.Context(), bind.NewTransactOptions(key, tmpl), unlockedmigrationcontroller.NewMigrateRequest(nameWrapper, controller, holder, unlockedmigrationcontroller.NewMigrationData("widget", holder, holder, holder)))
	require.ErrorIs(t, err, ErrFrozenTokenApproval)
	require.ErrorContains(t, err, "lockedmigrationcontroller: migrate: ")
	require.Nil(t, signed)
}
