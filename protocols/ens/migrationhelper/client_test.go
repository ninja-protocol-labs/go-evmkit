package migrationhelper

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
	contract := types.MustNewAddressFromHex("0xa8f86ee5cdd28703bd876f3a8c10b1de70f36899")
	from := types.MustNewAddressFromHex("0x6667c8dc9fbfec411e7c1ee2b24de960149f930f")
	namer := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	opts := bind.NewCallOptions().WithFrom(from).WithBlock("0x1b4")

	for _, tc := range []struct {
		name     string
		calldata string
		result   string
		call     func(h *MigrationHelper) (any, error)
		want     string
	}{
		{"rootRegistry", "0xc92cc49a", "0x000000000000000000000000b458d6a3a77919449d03e7a6903c26827c1ec43f", func(h *MigrationHelper) (any, error) {
			return h.RootRegistry(t.Context(), opts, unlockedmigrationcontroller.NewContractRequest(contract))
		}, "0xB458D6a3a77919449d03e7A6903C26827c1eC43f"},
		{"unlockedController", "0x4ee4a142", "0x0000000000000000000000002a35b94df22cc7354570be2284655e2cdc0e64a2", func(h *MigrationHelper) (any, error) {
			return h.UnlockedController(t.Context(), opts, unlockedmigrationcontroller.NewContractRequest(contract))
		}, "0x2a35B94DF22cc7354570be2284655E2CDC0e64A2"},
		{"lockedController", "0x141b1a4c", "0x0000000000000000000000006029a063d69b09d23c52a754a90e4fe43adac3a8", func(h *MigrationHelper) (any, error) {
			return h.LockedController(t.Context(), opts, unlockedmigrationcontroller.NewContractRequest(contract))
		}, "0x6029a063d69b09D23c52a754a90E4FE43aDac3A8"},
		{"nameWrapper", "0x192cf07d", "0x0000000000000000000000000635513f179d50a207757e05759cbd106d7dfce8", func(h *MigrationHelper) (any, error) {
			return h.NameWrapper(t.Context(), opts, unlockedmigrationcontroller.NewContractRequest(contract))
		}, "0x0635513f179D50A207757E05759CbD106d7dFcE8"},
		{"contractNamer", "0x48ee1bcc", "0x000000000000000000000000606f2453484f4fa85b6e5fdb0e0bf777064bf9f3", func(h *MigrationHelper) (any, error) {
			return h.ContractNamer(t.Context(), opts, unlockedmigrationcontroller.NewContractRequest(contract))
		}, "0x606f2453484f4Fa85b6E5FDB0E0bf777064bf9F3"},
		{"isContractNamer", "0x6f3ff7260000000000000000000000002222222222222222222222222222222222222222", "0x0000000000000000000000000000000000000000000000000000000000000001", func(h *MigrationHelper) (any, error) {
			return h.IsContractNamer(t.Context(), opts, unlockedmigrationcontroller.NewNamerRequest(contract, namer))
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

func TestCallMigrateSendsCalldataToTheHelper(t *testing.T) {
	contract := types.MustNewAddressFromHex("0xa8f86ee5cdd28703bd876f3a8c10b1de70f36899")
	holder := types.MustNewAddressFromHex("0xf4F1fd81201cA8156acfA8de8d7C8227cCD7666E")
	owner := types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")
	zero := types.MustNewAddressFromHex("0x0000000000000000000000000000000000000000")
	resolver := types.MustNewAddressFromHex("0x4444444444444444444444444444444444444444")
	abc := unlockedmigrationcontroller.NewMigrationData("abc", owner, zero, resolver)

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		require.Equal(t, rpc.MethodETHCall, e.Method)
		call := e.Params.([]any)[0].(*rpc.CallArgs)
		require.Equal(t, contract.String(), call.To)
		require.Equal(t, holder.String(), call.From)
		require.Equal(t, "0x476e8b710000000000000000000000000000000000000000000000000000000000000080000000000000000000000000000000000000000000000000000000000000018000000000000000000000000000000000000000000000000000000000000001a000000000000000000000000000000000000000000000000000000000000001c000000000000000000000000000000000000000000000000000000000000000010000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000008000000000000000000000000033333333333333333333333333333333333333330000000000000000000000000000000000000000000000000000000000000000000000000000000000000000444444444444444444444444444444444444444400000000000000000000000000000000000000000000000000000000000000036162630000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000", call.Data)
		*e.Result.(*string) = "0x"
		return nil
	}).Once()

	require.NoError(t, NewMigrationHelperReader(c).CallMigrate(t.Context(), bind.NewCallOptions().WithFrom(holder), NewMigrateRequest(contract, []unlockedmigrationcontroller.MigrationData{*abc}, nil, nil, nil)))
}

func TestEmbeddedERC165SharesTheRPCClient(t *testing.T) {
	contract := types.MustNewAddressFromHex("0xa8f86ee5cdd28703bd876f3a8c10b1de70f36899")
	supportsData, err := erc165.EncodeSupportsInterface(unlockedmigrationcontroller.IContractNamerID)
	require.NoError(t, err)

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		call := e.Params.([]any)[0].(*rpc.CallArgs)
		require.Equal(t, contract.String(), call.To)
		require.Equal(t, encoding.Hex.EncodePrefixed(supportsData), call.Data)
		*e.Result.(*string) = "0x0000000000000000000000000000000000000000000000000000000000000001"
		return nil
	}).Once()

	var client IMigrationHelper = New(c)
	supported, err := client.SupportsInterface(t.Context(), nil, erc165.NewSupportsInterfaceRequest(contract, unlockedmigrationcontroller.IContractNamerID))
	require.NoError(t, err)
	require.True(t, supported)
}

func TestCallMigrateMapsRevertToTypedErrors(t *testing.T) {
	contract := types.MustNewAddressFromHex("0xa8f86ee5cdd28703bd876f3a8c10b1de70f36899")
	owner := types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")
	abc := unlockedmigrationcontroller.NewMigrationData("abc", owner, owner, owner)

	for _, tc := range []struct {
		name string
		data string
		want error
	}{
		{"parent not migrated", `"0x83d435f10000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000000c06706172656e7403657468000000000000000000000000000000000000000000"`, ErrParentNotMigrated},
		{"not approved operator", `"0x1cf8fdfe00000000000000000000000057f1887a8bf19b14fc0df6fd9b2acc9af147ea85000000000000000000000000f4f1fd81201ca8156acfa8de8d7c8227ccd7666e"`, ErrNotApprovedOperator},
		{"controller invalid owner", `"0x49e27cff"`, unlockedmigrationcontroller.ErrInvalidOwner},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).Return(fmt.Errorf("rpc: eth_call: %w", &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(tc.data)})).Once()

			err := NewMigrationHelperReader(c).CallMigrate(t.Context(), nil, NewMigrateRequest(contract, []unlockedmigrationcontroller.MigrationData{*abc}, nil, nil, nil))
			require.ErrorIs(t, err, tc.want)
			require.ErrorContains(t, err, "migrationhelper: callMigrate: ")
		})
	}
}

func TestReadsRejectMalformedResult(t *testing.T) {
	contract := types.MustNewAddressFromHex("0xa8f86ee5cdd28703bd876f3a8c10b1de70f36899")

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		*e.Result.(*string) = "0xff00"
		return nil
	}).Twice()

	_, err := NewMigrationHelperReader(c).RootRegistry(t.Context(), nil, unlockedmigrationcontroller.NewContractRequest(contract))
	require.ErrorContains(t, err, "migrationhelper: decodeAddress: ")
	_, err = NewMigrationHelperReader(c).IsContractNamer(t.Context(), nil, unlockedmigrationcontroller.NewNamerRequest(contract, contract))
	require.ErrorContains(t, err, "migrationhelper: decodeIsContractNamer: ")
}

func TestMethodsRejectInvalidRequestsWithoutRPC(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	contract := types.MustNewAddressFromHex("0xa8f86ee5cdd28703bd876f3a8c10b1de70f36899")
	h := New(mocks.NewClient(t))
	topts := bind.NewTransactOptions(key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil))

	for _, tc := range []struct {
		name string
		call func() error
		want string
	}{
		{"rootRegistry", func() error {
			_, err := h.RootRegistry(t.Context(), nil, nil)
			return err
		}, "migrationhelper: rootRegistry: invalid request: request is nil"},
		{"unlockedController", func() error {
			_, err := h.UnlockedController(t.Context(), nil, nil)
			return err
		}, "migrationhelper: unlockedController: invalid request: request is nil"},
		{"lockedController", func() error {
			_, err := h.LockedController(t.Context(), nil, nil)
			return err
		}, "migrationhelper: lockedController: invalid request: request is nil"},
		{"nameWrapper", func() error {
			_, err := h.NameWrapper(t.Context(), nil, nil)
			return err
		}, "migrationhelper: nameWrapper: invalid request: request is nil"},
		{"contractNamer", func() error {
			_, err := h.ContractNamer(t.Context(), nil, nil)
			return err
		}, "migrationhelper: contractNamer: invalid request: request is nil"},
		{"isContractNamer", func() error {
			_, err := h.IsContractNamer(t.Context(), nil, &unlockedmigrationcontroller.NamerRequest{})
			return err
		}, "migrationhelper: isContractNamer: invalid request: contract is nil"},
		{"callMigrate", func() error {
			return h.CallMigrate(t.Context(), nil, NewMigrateRequest(contract, nil, nil, nil, nil))
		}, "migrationhelper: callMigrate: invalid request: nothing to migrate"},
		{"migrate", func() error {
			signed, err := h.Migrate(t.Context(), topts, nil)
			require.Nil(t, signed)
			return err
		}, "migrationhelper: migrate: invalid request: request is nil"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.call()
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			require.EqualError(t, err, tc.want)
		})
	}
}

func TestMigrateSignsAndSendsToTheHelper(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	sender := core.PubkeyToAddress(key.PublicKey())
	contract := types.MustNewAddressFromHex("0xa8f86ee5cdd28703bd876f3a8c10b1de70f36899")
	owner := types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")
	zero := types.MustNewAddressFromHex("0x0000000000000000000000000000000000000000")
	resolver := types.MustNewAddressFromHex("0x4444444444444444444444444444444444444444")
	abc := unlockedmigrationcontroller.NewMigrationData("abc", owner, zero, resolver)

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

	signed, err := NewMigrationHelperWriter(c).Migrate(t.Context(), bind.NewTransactOptions(key, tmpl), NewMigrateRequest(contract, []unlockedmigrationcontroller.MigrationData{*abc}, nil, nil, nil))
	require.NoError(t, err)
	hash, err := signed.Hash()
	require.NoError(t, err)
	require.True(t, hash.Equal(core.Keccak256(raw)))
	require.Equal(t, uint64(7), signed.AddressNonce())

	decoded, err := core.DecodeTransaction(raw)
	require.NoError(t, err)
	dyn, ok := decoded.(*core.DynamicFeeTx)
	require.True(t, ok)
	require.True(t, dyn.To.Equal(contract))
	require.Zero(t, dyn.Value.Sign())
	require.Equal(t, "0x476e8b710000000000000000000000000000000000000000000000000000000000000080000000000000000000000000000000000000000000000000000000000000018000000000000000000000000000000000000000000000000000000000000001a000000000000000000000000000000000000000000000000000000000000001c000000000000000000000000000000000000000000000000000000000000000010000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000008000000000000000000000000033333333333333333333333333333333333333330000000000000000000000000000000000000000000000000000000000000000000000000000000000000000444444444444444444444444444444444444444400000000000000000000000000000000000000000000000000000000000000036162630000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(dyn.Data))
	from, err := decoded.Sender()
	require.NoError(t, err)
	require.True(t, from.Equal(sender))
}

func TestMigrateMapsEstimateRevertToTypedErrors(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	contract := types.MustNewAddressFromHex("0xa8f86ee5cdd28703bd876f3a8c10b1de70f36899")
	owner := types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(11155111)).
		WithNonce(7).
		WithGasFeeCap(big.NewInt(30_000_000_000)).
		WithGasTipCap(big.NewInt(1_000_000_000))

	c := mocks.NewClient(t)
	c.EXPECT().Batch(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, elems rpc.Elements) error {
		require.Equal(t, 1, elems.Len())
		require.Equal(t, rpc.MethodETHEstimateGas, elems.GetMethod(0))
		return fmt.Errorf("rpc: %s: %w", rpc.MethodETHEstimateGas, &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0xd04374c0881871fc093eb89c3fdef658714f9e7d93a85830b400b4a0b6d61f70ef2849fc"`)})
	}).Once()

	signed, err := NewMigrationHelperWriter(c).Migrate(t.Context(), bind.NewTransactOptions(key, tmpl), NewMigrateRequest(contract, nil, [][]unlockedmigrationcontroller.MigrationData{{*unlockedmigrationcontroller.NewMigrationData("widget", owner, owner, owner)}}, nil, nil))
	require.ErrorIs(t, err, ErrWrappedOwnerMismatch)
	require.ErrorContains(t, err, "migrationhelper: migrate: ")
	require.Nil(t, signed)
}
