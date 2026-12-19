package unlockedmigrationcontroller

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
	contract := types.MustNewAddressFromHex("0x2a35b94df22cc7354570be2284655e2cdc0e64a2")
	from := types.MustNewAddressFromHex("0x6667c8dc9fbfec411e7c1ee2b24de960149f930f")
	namer := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	opts := bind.NewCallOptions().WithFrom(from).WithBlock("0x1b4")

	for _, tc := range []struct {
		name     string
		calldata string
		result   string
		call     func(m *UnlockedMigrationController) (any, error)
		want     string
	}{
		{"nameWrapper", "0x192cf07d", "0x0000000000000000000000000635513f179d50a207757e05759cbd106d7dfce8", func(m *UnlockedMigrationController) (any, error) {
			return m.NameWrapper(t.Context(), opts, NewContractRequest(contract))
		}, "0x0635513f179D50A207757E05759CbD106d7dFcE8"},
		{"graveyard", "0x5c1a6b68", "0x000000000000000000000000b58a90a39d13cce1d0e192b5da5c47640855b04d", func(m *UnlockedMigrationController) (any, error) {
			return m.Graveyard(t.Context(), opts, NewContractRequest(contract))
		}, "0xB58A90a39D13CcE1D0E192B5da5c47640855B04D"},
		{"ethRegistry", "0x47500708", "0x000000000000000000000000d4ebcbbdf463c9c45784603db0ddd499bc44a8b4", func(m *UnlockedMigrationController) (any, error) {
			return m.ETHRegistry(t.Context(), opts, NewContractRequest(contract))
		}, "0xD4eBcbBdF463C9c45784603Db0dDD499BC44A8B4"},
		{"contractNamer", "0x48ee1bcc", "0x000000000000000000000000606f2453484f4fa85b6e5fdb0e0bf777064bf9f3", func(m *UnlockedMigrationController) (any, error) {
			return m.ContractNamer(t.Context(), opts, NewContractRequest(contract))
		}, "0x606f2453484f4Fa85b6E5FDB0E0bf777064bf9F3"},
		{"isContractNamer", "0x6f3ff7260000000000000000000000002222222222222222222222222222222222222222", "0x0000000000000000000000000000000000000000000000000000000000000001", func(m *UnlockedMigrationController) (any, error) {
			return m.IsContractNamer(t.Context(), opts, NewNamerRequest(contract, namer))
		}, "true"},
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

func TestSimulationsCallTheV1TokenContract(t *testing.T) {
	baseRegistrar := types.MustNewAddressFromHex("0x57f1887a8BF19b14fC0dF6Fd9B2acc9Af147eA85")
	nameWrapper := types.MustNewAddressFromHex("0x0635513f179D50A207757E05759CbD106d7dFcE8")
	controller := types.MustNewAddressFromHex("0x2a35b94df22cc7354570be2284655e2cdc0e64a2")
	holder := types.MustNewAddressFromHex("0x179A862703a4adfb29896552DF9e307980D19285")
	owner := types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")
	zero := types.MustNewAddressFromHex("0x0000000000000000000000000000000000000000")
	resolver := types.MustNewAddressFromHex("0x4444444444444444444444444444444444444444")
	test := NewMigrationData("test", owner, zero, resolver)
	alice := NewMigrationData("alice", owner, zero, resolver)
	opts := bind.NewCallOptions().WithFrom(holder)

	for _, tc := range []struct {
		name     string
		to       *types.Address
		calldata string
		call     func(m *UnlockedMigrationController) error
	}{
		{"callMigrateUnwrapped", baseRegistrar, "0xb88d4fde000000000000000000000000179a862703a4adfb29896552df9e307980d192850000000000000000000000002a35b94df22cc7354570be2284655e2cdc0e64a29c22ff5f21f0b81b113e63f7db6da94fedef11b2119b4088b89664fb9a3cb658000000000000000000000000000000000000000000000000000000000000008000000000000000000000000000000000000000000000000000000000000000e00000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000008000000000000000000000000033333333333333333333333333333333333333330000000000000000000000000000000000000000000000000000000000000000000000000000000000000000444444444444444444444444444444444444444400000000000000000000000000000000000000000000000000000000000000047465737400000000000000000000000000000000000000000000000000000000", func(m *UnlockedMigrationController) error {
			return m.CallMigrateUnwrapped(t.Context(), opts, NewMigrateRequest(baseRegistrar, controller, holder, test))
		}},
		{"callMigrateWrapped", nameWrapper, "0xf242432a000000000000000000000000179a862703a4adfb29896552df9e307980d192850000000000000000000000002a35b94df22cc7354570be2284655e2cdc0e64a2eb4f647bea6caa36333c816d7b46fdcb05f9466ecacc140ea8c66faf15b3d9f1000000000000000000000000000000000000000000000000000000000000000100000000000000000000000000000000000000000000000000000000000000a000000000000000000000000000000000000000000000000000000000000000e00000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000008000000000000000000000000033333333333333333333333333333333333333330000000000000000000000000000000000000000000000000000000000000000000000000000000000000000444444444444444444444444444444444444444400000000000000000000000000000000000000000000000000000000000000047465737400000000000000000000000000000000000000000000000000000000", func(m *UnlockedMigrationController) error {
			return m.CallMigrateWrapped(t.Context(), opts, NewMigrateRequest(nameWrapper, controller, holder, test))
		}},
		{"callMigrateWrappedBatch", nameWrapper, "0x2eb2c2d6000000000000000000000000179a862703a4adfb29896552df9e307980d192850000000000000000000000002a35b94df22cc7354570be2284655e2cdc0e64a200000000000000000000000000000000000000000000000000000000000000a0000000000000000000000000000000000000000000000000000000000000010000000000000000000000000000000000000000000000000000000000000001600000000000000000000000000000000000000000000000000000000000000002eb4f647bea6caa36333c816d7b46fdcb05f9466ecacc140ea8c66faf15b3d9f1787192fc5378cc32aa956ddfdedbf26b24e8d78e40109add0eea2c1a012c3dec0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000100000000000000000000000000000000000000000000000000000000000000010000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000040000000000000000000000000000000000000000000000000000000000000010000000000000000000000000000000000000000000000000000000000000000800000000000000000000000003333333333333333333333333333333333333333000000000000000000000000000000000000000000000000000000000000000000000000000000000000000044444444444444444444444444444444444444440000000000000000000000000000000000000000000000000000000000000004746573740000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000800000000000000000000000003333333333333333333333333333333333333333000000000000000000000000000000000000000000000000000000000000000000000000000000000000000044444444444444444444444444444444444444440000000000000000000000000000000000000000000000000000000000000005616c696365000000000000000000000000000000000000000000000000000000", func(m *UnlockedMigrationController) error {
			return m.CallMigrateWrappedBatch(t.Context(), opts, NewMigrateBatchRequest(nameWrapper, controller, holder, []MigrationData{*test, *alice}))
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				require.Equal(t, rpc.MethodETHCall, e.Method)
				call := e.Params.([]any)[0].(*rpc.CallArgs)
				require.Equal(t, tc.to.String(), call.To)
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
	contract := types.MustNewAddressFromHex("0x2a35b94df22cc7354570be2284655e2cdc0e64a2")
	supportsData, err := erc165.EncodeSupportsInterface(IERC721ReceiverID)
	require.NoError(t, err)

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		call := e.Params.([]any)[0].(*rpc.CallArgs)
		require.Equal(t, contract.String(), call.To)
		require.Equal(t, encoding.Hex.EncodePrefixed(supportsData), call.Data)
		*e.Result.(*string) = "0x0000000000000000000000000000000000000000000000000000000000000001"
		return nil
	}).Once()

	var client IUnlockedMigrationController = New(c)
	supported, err := client.SupportsInterface(t.Context(), nil, erc165.NewSupportsInterfaceRequest(contract, IERC721ReceiverID))
	require.NoError(t, err)
	require.True(t, supported)
}

func TestSimulationsMapRevertToTypedErrors(t *testing.T) {
	nameWrapper := types.MustNewAddressFromHex("0x0635513f179D50A207757E05759CbD106d7dFcE8")
	controller := types.MustNewAddressFromHex("0x2a35b94df22cc7354570be2284655e2cdc0e64a2")
	holder := types.MustNewAddressFromHex("0x179A862703a4adfb29896552DF9e307980D19285")
	md := NewMigrationData("tess", holder, holder, holder)

	for _, tc := range []struct {
		name string
		data string
		want error
	}{
		{"wrapped mismatch", `"0x08c379a000000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000058577261707065644572726f723a3a30786564656333353639656234663634376265613663616133363333336338313664376234366664636230356639343636656361636331343065613863363666616631356233643966310000000000000000"`, ErrNameDataMismatch},
		{"raw invalid owner", `"0x49e27cff"`, ErrInvalidOwner},
		{"raw invalid data", `"0x5cb045db"`, ErrInvalidData},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).Return(fmt.Errorf("rpc: eth_call: %w", &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(tc.data)})).Once()

			err := NewUnlockedMigrationControllerReader(c).CallMigrateWrapped(t.Context(), nil, NewMigrateRequest(nameWrapper, controller, holder, md))
			require.ErrorIs(t, err, tc.want)
			require.ErrorContains(t, err, "unlockedmigrationcontroller: callMigrateWrapped: ")
		})
	}
}

func TestReadsRejectMalformedResult(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x2a35b94df22cc7354570be2284655e2cdc0e64a2")

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		*e.Result.(*string) = "0xff00"
		return nil
	}).Twice()

	_, err := NewUnlockedMigrationControllerReader(c).Graveyard(t.Context(), nil, NewContractRequest(contract))
	require.ErrorContains(t, err, "unlockedmigrationcontroller: decodeAddress: ")
	_, err = NewUnlockedMigrationControllerReader(c).IsContractNamer(t.Context(), nil, NewNamerRequest(contract, contract))
	require.ErrorContains(t, err, "unlockedmigrationcontroller: decodeIsContractNamer: ")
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
		}, "unlockedmigrationcontroller: nameWrapper: invalid request: request is nil"},
		{"graveyard", func() error {
			_, err := m.Graveyard(t.Context(), nil, &ContractRequest{})
			return err
		}, "unlockedmigrationcontroller: graveyard: invalid request: contract is nil"},
		{"ethRegistry", func() error {
			_, err := m.ETHRegistry(t.Context(), nil, nil)
			return err
		}, "unlockedmigrationcontroller: ethRegistry: invalid request: request is nil"},
		{"contractNamer", func() error {
			_, err := m.ContractNamer(t.Context(), nil, nil)
			return err
		}, "unlockedmigrationcontroller: contractNamer: invalid request: request is nil"},
		{"isContractNamer", func() error {
			_, err := m.IsContractNamer(t.Context(), nil, &NamerRequest{})
			return err
		}, "unlockedmigrationcontroller: isContractNamer: invalid request: contract is nil"},
		{"callMigrateUnwrapped", func() error {
			return m.CallMigrateUnwrapped(t.Context(), nil, &MigrateRequest{})
		}, "unlockedmigrationcontroller: callMigrateUnwrapped: invalid request: token is nil"},
		{"callMigrateWrapped", func() error {
			return m.CallMigrateWrapped(t.Context(), nil, nil)
		}, "unlockedmigrationcontroller: callMigrateWrapped: invalid request: request is nil"},
		{"callMigrateWrappedBatch", func() error {
			return m.CallMigrateWrappedBatch(t.Context(), nil, &MigrateBatchRequest{})
		}, "unlockedmigrationcontroller: callMigrateWrappedBatch: invalid request: token is nil"},
		{"migrateUnwrapped", func() error {
			signed, err := m.MigrateUnwrapped(t.Context(), topts, nil)
			require.Nil(t, signed)
			return err
		}, "unlockedmigrationcontroller: migrateUnwrapped: invalid request: request is nil"},
		{"migrateWrapped", func() error {
			_, err := m.MigrateWrapped(t.Context(), topts, &MigrateRequest{})
			return err
		}, "unlockedmigrationcontroller: migrateWrapped: invalid request: token is nil"},
		{"migrateWrappedBatch", func() error {
			_, err := m.MigrateWrappedBatch(t.Context(), topts, nil)
			return err
		}, "unlockedmigrationcontroller: migrateWrappedBatch: invalid request: request is nil"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.call()
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			require.EqualError(t, err, tc.want)
		})
	}
}

func TestWritesSignAndSendToTheV1TokenContract(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	sender := core.PubkeyToAddress(key.PublicKey())
	baseRegistrar := types.MustNewAddressFromHex("0x57f1887a8BF19b14fC0dF6Fd9B2acc9Af147eA85")
	nameWrapper := types.MustNewAddressFromHex("0x0635513f179D50A207757E05759CbD106d7dFcE8")
	controller := types.MustNewAddressFromHex("0x2a35b94df22cc7354570be2284655e2cdc0e64a2")
	holder := types.MustNewAddressFromHex("0x179A862703a4adfb29896552DF9e307980D19285")
	owner := types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")
	zero := types.MustNewAddressFromHex("0x0000000000000000000000000000000000000000")
	resolver := types.MustNewAddressFromHex("0x4444444444444444444444444444444444444444")
	test := NewMigrationData("test", owner, zero, resolver)
	alice := NewMigrationData("alice", owner, zero, resolver)

	for _, tc := range []struct {
		name     string
		to       *types.Address
		calldata string
		send     func(m *UnlockedMigrationController, opts *bind.TransactOptions) (core.Transaction, error)
	}{
		{"migrateUnwrapped", baseRegistrar, "0xb88d4fde000000000000000000000000179a862703a4adfb29896552df9e307980d192850000000000000000000000002a35b94df22cc7354570be2284655e2cdc0e64a29c22ff5f21f0b81b113e63f7db6da94fedef11b2119b4088b89664fb9a3cb658000000000000000000000000000000000000000000000000000000000000008000000000000000000000000000000000000000000000000000000000000000e00000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000008000000000000000000000000033333333333333333333333333333333333333330000000000000000000000000000000000000000000000000000000000000000000000000000000000000000444444444444444444444444444444444444444400000000000000000000000000000000000000000000000000000000000000047465737400000000000000000000000000000000000000000000000000000000", func(m *UnlockedMigrationController, opts *bind.TransactOptions) (core.Transaction, error) {
			return m.MigrateUnwrapped(t.Context(), opts, NewMigrateRequest(baseRegistrar, controller, holder, test))
		}},
		{"migrateWrapped", nameWrapper, "0xf242432a000000000000000000000000179a862703a4adfb29896552df9e307980d192850000000000000000000000002a35b94df22cc7354570be2284655e2cdc0e64a2eb4f647bea6caa36333c816d7b46fdcb05f9466ecacc140ea8c66faf15b3d9f1000000000000000000000000000000000000000000000000000000000000000100000000000000000000000000000000000000000000000000000000000000a000000000000000000000000000000000000000000000000000000000000000e00000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000008000000000000000000000000033333333333333333333333333333333333333330000000000000000000000000000000000000000000000000000000000000000000000000000000000000000444444444444444444444444444444444444444400000000000000000000000000000000000000000000000000000000000000047465737400000000000000000000000000000000000000000000000000000000", func(m *UnlockedMigrationController, opts *bind.TransactOptions) (core.Transaction, error) {
			return m.MigrateWrapped(t.Context(), opts, NewMigrateRequest(nameWrapper, controller, holder, test))
		}},
		{"migrateWrappedBatch", nameWrapper, "0x2eb2c2d6000000000000000000000000179a862703a4adfb29896552df9e307980d192850000000000000000000000002a35b94df22cc7354570be2284655e2cdc0e64a200000000000000000000000000000000000000000000000000000000000000a0000000000000000000000000000000000000000000000000000000000000010000000000000000000000000000000000000000000000000000000000000001600000000000000000000000000000000000000000000000000000000000000002eb4f647bea6caa36333c816d7b46fdcb05f9466ecacc140ea8c66faf15b3d9f1787192fc5378cc32aa956ddfdedbf26b24e8d78e40109add0eea2c1a012c3dec0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000100000000000000000000000000000000000000000000000000000000000000010000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000040000000000000000000000000000000000000000000000000000000000000010000000000000000000000000000000000000000000000000000000000000000800000000000000000000000003333333333333333333333333333333333333333000000000000000000000000000000000000000000000000000000000000000000000000000000000000000044444444444444444444444444444444444444440000000000000000000000000000000000000000000000000000000000000004746573740000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000800000000000000000000000003333333333333333333333333333333333333333000000000000000000000000000000000000000000000000000000000000000000000000000000000000000044444444444444444444444444444444444444440000000000000000000000000000000000000000000000000000000000000005616c696365000000000000000000000000000000000000000000000000000000", func(m *UnlockedMigrationController, opts *bind.TransactOptions) (core.Transaction, error) {
			return m.MigrateWrappedBatch(t.Context(), opts, NewMigrateBatchRequest(nameWrapper, controller, holder, []MigrationData{*test, *alice}))
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
				WithChainID(big.NewInt(11155111)).
				WithNonce(7).
				WithGasLimit(500_000).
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
			require.True(t, dyn.To.Equal(tc.to))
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
	controller := types.MustNewAddressFromHex("0x2a35b94df22cc7354570be2284655e2cdc0e64a2")
	holder := types.MustNewAddressFromHex("0x179A862703a4adfb29896552DF9e307980D19285")

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(11155111)).
		WithNonce(7).
		WithGasFeeCap(big.NewInt(30_000_000_000)).
		WithGasTipCap(big.NewInt(1_000_000_000))

	c := mocks.NewClient(t)
	c.EXPECT().Batch(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, elems rpc.Elements) error {
		require.Equal(t, 1, elems.Len())
		require.Equal(t, rpc.MethodETHEstimateGas, elems.GetMethod(0))
		return fmt.Errorf("rpc: %s: %w", rpc.MethodETHEstimateGas, &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x08c379a000000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000058577261707065644572726f723a3a30786564656333353639656234663634376265613663616133363333336338313664376234366664636230356639343636656361636331343065613863363666616631356233643966310000000000000000"`)})
	}).Once()

	signed, err := NewUnlockedMigrationControllerWriter(c).MigrateWrapped(t.Context(), bind.NewTransactOptions(key, tmpl), NewMigrateRequest(nameWrapper, controller, holder, NewMigrationData("tess", holder, holder, holder)))
	require.ErrorIs(t, err, ErrNameDataMismatch)
	require.Nil(t, signed)
}
