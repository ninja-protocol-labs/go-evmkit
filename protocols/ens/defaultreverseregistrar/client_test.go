package defaultreverseregistrar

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
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc173"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc5313"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestReadsSendCallAndDecode(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x4F382928805ba0e23B30cFB75fC9E848e82DFD47")
	from := types.MustNewAddressFromHex("0x6667c8dc9fbfec411e7c1ee2b24de960149f930f")
	addr := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	controller := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	signature := make([]byte, 65)
	for i := range signature {
		signature[i] = 0xab
	}
	opts := bind.NewCallOptions().WithFrom(from).WithBlock("0x1b4")

	for _, tc := range []struct {
		name     string
		calldata string
		result   string
		call     func(d *DefaultReverseRegistrar) (any, error)
		want     string
	}{
		{
			"nameForAddr",
			"0x4ec3bd230000000000000000000000001111111111111111111111111111111111111111",
			"0x0000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000000a65766d6b69742e65746800000000000000000000000000000000000000000000",
			func(d *DefaultReverseRegistrar) (any, error) {
				return d.NameForAddr(t.Context(), opts, NewAddrRequest(contract, addr))
			},
			"evmkit.eth",
		},
		{
			"controllers",
			"0xda8c229e0000000000000000000000002222222222222222222222222222222222222222",
			"0x0000000000000000000000000000000000000000000000000000000000000001",
			func(d *DefaultReverseRegistrar) (any, error) {
				return d.Controllers(t.Context(), opts, NewControllerRequest(contract, controller))
			},
			"true",
		},
		{
			"callSetNameForAddrWithSignature",
			"0x012a67bc0000000000000000000000001111111111111111111111111111111111111111000000000000000000000000000000000000000000000000000000006553f100000000000000000000000000000000000000000000000000000000000000008000000000000000000000000000000000000000000000000000000000000000c0000000000000000000000000000000000000000000000000000000000000000a65766d6b69742e657468000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000041ababababababababababababababababababababababababababababababababababababababababababababababababababababababababababababababababab00000000000000000000000000000000000000000000000000000000000000",
			"0x",
			func(d *DefaultReverseRegistrar) (any, error) {
				return "ok", d.CallSetNameForAddrWithSignature(t.Context(), opts, NewSetNameForAddrWithSignatureRequest(contract, addr, 1700000000, "evmkit.eth", signature))
			},
			"ok",
		},
		{
			"owner",
			"0x8da5cb5b",
			"0x0000000000000000000000000f32b753afc8abad9ca6fe589f707755f4df2353",
			func(d *DefaultReverseRegistrar) (any, error) {
				return d.Owner(t.Context(), opts, erc5313.NewOwnerRequest(contract))
			},
			"0x0F32b753aFc8ABad9Ca6fE589F707755f4df2353",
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
				require.Equal(t, tc.calldata, call.Data)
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
	contract := types.MustNewAddressFromHex("0x4F382928805ba0e23B30cFB75fC9E848e82DFD47")

	supportsData, err := erc165.EncodeSupportsInterface(IDefaultReverseRegistrarID)
	require.NoError(t, err)

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		call := e.Params.([]any)[0].(*rpc.CallArgs)
		require.Equal(t, contract.String(), call.To)
		require.Equal(t, encoding.Hex.EncodePrefixed(supportsData), call.Data)
		*e.Result.(*string) = "0x0000000000000000000000000000000000000000000000000000000000000001"
		return nil
	}).Once()

	var client IDefaultReverseRegistrar = New(c)
	supported, err := client.SupportsInterface(t.Context(), nil, erc165.NewSupportsInterfaceRequest(contract, IDefaultReverseRegistrarID))
	require.NoError(t, err)
	require.True(t, supported)
}

func TestReadsMapRevertToSentinel(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x4F382928805ba0e23B30cFB75fC9E848e82DFD47")
	addr := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	signature := make([]byte, 65)

	for _, tc := range []struct {
		name string
		data string
		want error
	}{
		{"invalid signature", `"0x8baa579f"`, ErrInvalidSignature},
		{"expired", `"0x0819bdcd"`, ErrSignatureExpired},
		{"too high", `"0x5e4989ee"`, ErrSignatureExpiryTooHigh},
		{"unknown", `"0xdeadbeef"`, ErrUnknown},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).Return(fmt.Errorf("rpc: eth_call: %w", &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(tc.data)})).Once()

			err := New(c).CallSetNameForAddrWithSignature(t.Context(), nil, NewSetNameForAddrWithSignatureRequest(contract, addr, 1, "evmkit.eth", signature))
			require.ErrorIs(t, err, tc.want)
			require.ErrorContains(t, err, "defaultreverseregistrar: callSetNameForAddrWithSignature: ")
		})
	}
}

func TestReadsRejectMalformedResult(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x4F382928805ba0e23B30cFB75fC9E848e82DFD47")
	addr := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		*e.Result.(*string) = "0x0000000000000000000000000000000000000000000000000000000000000002"
		return nil
	}).Twice()

	_, err := New(c).NameForAddr(t.Context(), nil, NewAddrRequest(contract, addr))
	require.ErrorContains(t, err, "defaultreverseregistrar: decodeNameForAddr: ")
	_, err = New(c).Controllers(t.Context(), nil, NewControllerRequest(contract, addr))
	require.ErrorContains(t, err, "defaultreverseregistrar: decodeControllers: ")
}

func TestMethodsRejectInvalidRequestsWithoutRPC(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	d := New(mocks.NewClient(t))
	topts := bind.NewTransactOptions(key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil))

	for _, tc := range []struct {
		name string
		call func() error
		want string
	}{
		{"nameForAddr", func() error {
			_, err := d.NameForAddr(t.Context(), nil, &AddrRequest{})
			return err
		}, "defaultreverseregistrar: nameForAddr: invalid request: contract is nil"},
		{"controllers", func() error {
			_, err := d.Controllers(t.Context(), nil, nil)
			return err
		}, "defaultreverseregistrar: controllers: invalid request: request is nil"},
		{"callSetNameForAddrWithSignature", func() error {
			return d.CallSetNameForAddrWithSignature(t.Context(), nil, &SetNameForAddrWithSignatureRequest{})
		}, "defaultreverseregistrar: callSetNameForAddrWithSignature: invalid request: contract is nil"},
		{"setName", func() error {
			signed, hash, err := d.SetName(t.Context(), topts, &SetNameRequest{})
			require.Nil(t, signed)
			require.Nil(t, hash)
			return err
		}, "defaultreverseregistrar: setName: invalid request: contract is nil"},
		{"setNameForAddr", func() error {
			signed, hash, err := d.SetNameForAddr(t.Context(), topts, &SetNameForAddrRequest{})
			require.Nil(t, signed)
			require.Nil(t, hash)
			return err
		}, "defaultreverseregistrar: setNameForAddr: invalid request: contract is nil"},
		{"setNameForAddrWithSignature", func() error {
			signed, hash, err := d.SetNameForAddrWithSignature(t.Context(), topts, &SetNameForAddrWithSignatureRequest{})
			require.Nil(t, signed)
			require.Nil(t, hash)
			return err
		}, "defaultreverseregistrar: setNameForAddrWithSignature: invalid request: contract is nil"},
		{"setController", func() error {
			signed, hash, err := d.SetController(t.Context(), topts, &SetControllerRequest{})
			require.Nil(t, signed)
			require.Nil(t, hash)
			return err
		}, "defaultreverseregistrar: setController: invalid request: contract is nil"},
		{"transferOwnership", func() error {
			signed, hash, err := d.TransferOwnership(t.Context(), topts, &erc173.TransferOwnershipRequest{})
			require.Nil(t, signed)
			require.Nil(t, hash)
			return err
		}, "defaultreverseregistrar: transferOwnership: invalid request: contract is nil"},
		{"renounceOwnership", func() error {
			signed, hash, err := d.RenounceOwnership(t.Context(), topts, &ContractRequest{})
			require.Nil(t, signed)
			require.Nil(t, hash)
			return err
		}, "defaultreverseregistrar: renounceOwnership: invalid request: contract is nil"},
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
	contract := types.MustNewAddressFromHex("0x4F382928805ba0e23B30cFB75fC9E848e82DFD47")
	addr := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	controller := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	signature := make([]byte, 65)
	for i := range signature {
		signature[i] = 0xab
	}

	for _, tc := range []struct {
		name     string
		calldata string
		send     func(d *DefaultReverseRegistrar, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error)
	}{
		{
			"setName",
			"0xc47f00270000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000000a65766d6b69742e65746800000000000000000000000000000000000000000000",
			func(d *DefaultReverseRegistrar, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
				return d.SetName(t.Context(), opts, NewSetNameRequest(contract, "evmkit.eth"))
			},
		},
		{
			"setNameForAddr",
			"0xc911994100000000000000000000000011111111111111111111111111111111111111110000000000000000000000000000000000000000000000000000000000000040000000000000000000000000000000000000000000000000000000000000000a65766d6b69742e65746800000000000000000000000000000000000000000000",
			func(d *DefaultReverseRegistrar, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
				return d.SetNameForAddr(t.Context(), opts, NewSetNameForAddrRequest(contract, addr, "evmkit.eth"))
			},
		},
		{
			"setNameForAddrWithSignature",
			"0x012a67bc0000000000000000000000001111111111111111111111111111111111111111000000000000000000000000000000000000000000000000000000006553f100000000000000000000000000000000000000000000000000000000000000008000000000000000000000000000000000000000000000000000000000000000c0000000000000000000000000000000000000000000000000000000000000000a65766d6b69742e657468000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000041ababababababababababababababababababababababababababababababababababababababababababababababababababababababababababababababababab00000000000000000000000000000000000000000000000000000000000000",
			func(d *DefaultReverseRegistrar, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
				return d.SetNameForAddrWithSignature(t.Context(), opts, NewSetNameForAddrWithSignatureRequest(contract, addr, 1700000000, "evmkit.eth", signature))
			},
		},
		{
			"setController",
			"0xe0dba60f00000000000000000000000022222222222222222222222222222222222222220000000000000000000000000000000000000000000000000000000000000001",
			func(d *DefaultReverseRegistrar, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
				return d.SetController(t.Context(), opts, NewSetControllerRequest(contract, controller, true))
			},
		},
		{
			"renounceOwnership",
			"0x715018a6",
			func(d *DefaultReverseRegistrar, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
				return d.RenounceOwnership(t.Context(), opts, NewContractRequest(contract))
			},
		},
		{
			"transferOwnership",
			"0xf2fde38b0000000000000000000000002222222222222222222222222222222222222222",
			func(d *DefaultReverseRegistrar, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
				return d.TransferOwnership(t.Context(), opts, erc173.NewTransferOwnershipRequest(contract, controller))
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
				WithChainID(big.NewInt(11155111)).
				WithNonce(7).
				WithGasLimit(200_000).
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
	contract := types.MustNewAddressFromHex("0x4F382928805ba0e23B30cFB75fC9E848e82DFD47")
	addr := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	signature := make([]byte, 65)

	for _, tc := range []struct {
		name string
		data string
		send func(d *DefaultReverseRegistrar, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error)
		want error
	}{
		{
			"setNameForAddr from a non-controller",
			"0x08c379a000000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000028436f6e74726f6c6c61626c653a2043616c6c6572206973206e6f74206120636f6e74726f6c6c6572000000000000000000000000000000000000000000000000",
			func(d *DefaultReverseRegistrar, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
				return d.SetNameForAddr(t.Context(), opts, NewSetNameForAddrRequest(contract, addr, "evmkit.eth"))
			},
			ErrNotController,
		},
		{
			"setNameForAddrWithSignature by another signer",
			"0x8baa579f",
			func(d *DefaultReverseRegistrar, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
				return d.SetNameForAddrWithSignature(t.Context(), opts, NewSetNameForAddrWithSignatureRequest(contract, addr, 1, "evmkit.eth", signature))
			},
			ErrInvalidSignature,
		},
		{
			"setController from a non-owner",
			"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000204f776e61626c653a2063616c6c6572206973206e6f7420746865206f776e6572",
			func(d *DefaultReverseRegistrar, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
				return d.SetController(t.Context(), opts, NewSetControllerRequest(contract, addr, true))
			},
			erc173.ErrUnauthorizedAccount,
		},
		{
			"transferOwnership to the zero address",
			"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000264f776e61626c653a206e6577206f776e657220697320746865207a65726f20616464726573730000000000000000000000000000000000000000000000000000",
			func(d *DefaultReverseRegistrar, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
				return d.TransferOwnership(t.Context(), opts, erc173.NewTransferOwnershipRequest(contract, types.NewAddressFromBytes(make([]byte, 20))))
			},
			erc173.ErrInvalidOwner,
		},
		{
			"renounceOwnership from a non-owner",
			"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000204f776e61626c653a2063616c6c6572206973206e6f7420746865206f776e6572",
			func(d *DefaultReverseRegistrar, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
				return d.RenounceOwnership(t.Context(), opts, NewContractRequest(contract))
			},
			erc173.ErrUnauthorizedAccount,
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
	ctx := context.WithValue(t.Context(), marker{}, "defaultreverseregistrar")
	contract := types.MustNewAddressFromHex("0x4F382928805ba0e23B30cFB75fC9E848e82DFD47")
	addr := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(got context.Context, e rpc.Element) error {
		require.Equal(t, "defaultreverseregistrar", got.Value(marker{}))
		if e.Method == rpc.MethodETHSendRawTransaction {
			raw, err := encoding.Hex.Decode(e.Params.([]any)[0].(string))
			require.NoError(t, err)
			*e.Result.(*string) = core.Keccak256(raw).String()
			return nil
		}
		*e.Result.(*string) = "0x0000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000000a65766d6b69742e65746800000000000000000000000000000000000000000000"
		return nil
	}).Twice()

	name, err := New(c).NameForAddr(ctx, nil, NewAddrRequest(contract, addr))
	require.NoError(t, err)
	require.Equal(t, "evmkit.eth", name)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(11155111)).
		WithNonce(1).
		WithGasLimit(90_000).
		WithGasFeeCap(big.NewInt(2)).
		WithGasTipCap(big.NewInt(1))
	_, _, err = New(c).SetName(ctx, bind.NewTransactOptions(key, tmpl), NewSetNameRequest(contract, "evmkit.eth"))
	require.NoError(t, err)
}

func TestWritesReturnSignedTxOnBroadcastFailure(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	contract := types.MustNewAddressFromHex("0x4F382928805ba0e23B30cFB75fC9E848e82DFD47")

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(11155111)).
		WithNonce(9).
		WithGasLimit(90_000).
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

	signed, hash, err := New(c).SetName(t.Context(), bind.NewTransactOptions(key, tmpl), NewSetNameRequest(contract, "evmkit.eth"))
	require.ErrorContains(t, err, "defaultreverseregistrar: setName: ")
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
