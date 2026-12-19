package defaultreverseregistraradapter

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
	contract := types.MustNewAddressFromHex("0x36f97328e843e37520cbf530e9402791c2754066")
	from := types.MustNewAddressFromHex("0x6667c8dc9fbfec411e7c1ee2b24de960149f930f")
	namer := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	opts := bind.NewCallOptions().WithFrom(from).WithBlock("0x1b4")

	for _, tc := range []struct {
		name     string
		calldata string
		result   string
		call     func(a *DefaultReverseRegistrarAdapter) (any, error)
		want     string
	}{
		{
			"defaultReverseRegistrar",
			"0x8633886d",
			"0x0000000000000000000000004f382928805ba0e23b30cfb75fc9e848e82dfd47",
			func(a *DefaultReverseRegistrarAdapter) (any, error) {
				return a.DefaultReverseRegistrar(t.Context(), opts, NewContractRequest(contract))
			},
			"0x4F382928805ba0e23B30cFB75fC9E848e82DFD47",
		},
		{
			"standaloneHCAFactory",
			"0x976d13cf",
			"0x0000000000000000000000006bad0176236e97b346b5dd13bcc8325b931ee8ab",
			func(a *DefaultReverseRegistrarAdapter) (any, error) {
				return a.StandaloneHCAFactory(t.Context(), opts, NewContractRequest(contract))
			},
			"0x6Bad0176236e97b346B5Dd13BCc8325B931EE8ab",
		},
		{
			"contractNamer",
			"0x48ee1bcc",
			"0x000000000000000000000000606f2453484f4fa85b6e5fdb0e0bf777064bf9f3",
			func(a *DefaultReverseRegistrarAdapter) (any, error) {
				return a.ContractNamer(t.Context(), opts, NewContractRequest(contract))
			},
			"0x606f2453484f4Fa85b6E5FDB0E0bf777064bf9F3",
		},
		{
			"isContractNamer",
			"0x6f3ff7260000000000000000000000002222222222222222222222222222222222222222",
			"0x0000000000000000000000000000000000000000000000000000000000000001",
			func(a *DefaultReverseRegistrarAdapter) (any, error) {
				return a.IsContractNamer(t.Context(), opts, NewNamerRequest(contract, namer))
			},
			"true",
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

func TestSimulationsSendCallAndReturnNil(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x36f97328e843e37520cbf530e9402791c2754066")
	from := types.MustNewAddressFromHex("0x6667c8dc9fbfec411e7c1ee2b24de960149f930f")
	account := types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")
	opts := bind.NewCallOptions().WithFrom(from).WithBlock("0x1b4")

	for _, tc := range []struct {
		name     string
		calldata string
		call     func(a *DefaultReverseRegistrarAdapter) error
	}{
		{
			"callSetName",
			"0x3121db1c000000000000000000000000333333333333333333333333333333333333333300000000000000000000000000000000000000000000000000000000000000400000000000000000000000000000000000000000000000000000000000000009616c6963652e6574680000000000000000000000000000000000000000000000",
			func(a *DefaultReverseRegistrarAdapter) error {
				return a.CallSetName(t.Context(), opts, NewSetNameRequest(contract, account, "alice.eth"))
			},
		},
		{
			"callSetNameWithHCA",
			"0xab863445000000000000000000000000333333333333333333333333333333333333333300000000000000000000000000000000000000000000000000000000000000400000000000000000000000000000000000000000000000000000000000000009616c6963652e6574680000000000000000000000000000000000000000000000",
			func(a *DefaultReverseRegistrarAdapter) error {
				return a.CallSetNameWithHCA(t.Context(), opts, NewSetNameRequest(contract, account, "alice.eth"))
			},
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
				*e.Result.(*string) = "0x"
				return nil
			}).Once()

			require.NoError(t, tc.call(New(c)))
		})
	}
}

func TestEmbeddedERC165SharesTheRPCClient(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x36f97328e843e37520cbf530e9402791c2754066")
	supportsData, err := erc165.EncodeSupportsInterface(IDefaultReverseRegistrarAdapterID)
	require.NoError(t, err)

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		call := e.Params.([]any)[0].(*rpc.CallArgs)
		require.Equal(t, contract.String(), call.To)
		require.Equal(t, encoding.Hex.EncodePrefixed(supportsData), call.Data)
		*e.Result.(*string) = "0x0000000000000000000000000000000000000000000000000000000000000001"
		return nil
	}).Once()

	var client IDefaultReverseRegistrarAdapter = New(c)
	supported, err := client.SupportsInterface(t.Context(), nil, erc165.NewSupportsInterfaceRequest(contract, IDefaultReverseRegistrarAdapterID))
	require.NoError(t, err)
	require.True(t, supported)
}

func TestReadsMapRevertToTypedErrors(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x36f97328e843e37520cbf530e9402791c2754066")
	account := types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")

	for _, tc := range []struct {
		name string
		data string
		call func(a *DefaultReverseRegistrarAdapter) error
		want error
	}{
		{
			"setName of a foreign account",
			`"0x0d1b7e4e0000000000000000000000002222222222222222222222222222222222222222"`,
			func(a *DefaultReverseRegistrarAdapter) error {
				return a.CallSetName(t.Context(), nil, NewSetNameRequest(contract, account, "alice.eth"))
			},
			ErrUnauthorizedNamer,
		},
		{
			"setNameWithHCA from an untrusted caller",
			`"0x8d8590480000000000000000000000002222222222222222222222222222222222222222"`,
			func(a *DefaultReverseRegistrarAdapter) error {
				return a.CallSetNameWithHCA(t.Context(), nil, NewSetNameRequest(contract, account, "alice.eth"))
			},
			ErrHCADeploymentNotTrusted,
		},
		{
			"setNameWithHCA for another account",
			`"0xa8f2205f00000000000000000000000022222222222222222222222222222222222222220000000000000000000000003333333333333333333333333333333333333333"`,
			func(a *DefaultReverseRegistrarAdapter) error {
				return a.CallSetNameWithHCA(t.Context(), nil, NewSetNameRequest(contract, account, "alice.eth"))
			},
			ErrHCAOwnerMismatch,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).Return(fmt.Errorf("rpc: eth_call: %w", &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(tc.data)})).Once()

			err := tc.call(New(c))
			require.ErrorIs(t, err, tc.want)
			require.ErrorContains(t, err, "defaultreverseregistraradapter: ")
		})
	}
}

func TestReadsRejectMalformedResult(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x36f97328e843e37520cbf530e9402791c2754066")
	account := types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		*e.Result.(*string) = "0xff00"
		return nil
	}).Times(2)

	_, err := NewDefaultReverseRegistrarAdapterReader(c).DefaultReverseRegistrar(t.Context(), nil, NewContractRequest(contract))
	require.ErrorContains(t, err, "defaultreverseregistraradapter: decodeAddress: ")
	_, err = NewDefaultReverseRegistrarAdapterReader(c).IsContractNamer(t.Context(), nil, NewNamerRequest(contract, account))
	require.ErrorContains(t, err, "defaultreverseregistraradapter: decodeIsContractNamer: ")
}

func TestMethodsRejectInvalidRequestsWithoutRPC(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	a := New(mocks.NewClient(t))
	topts := bind.NewTransactOptions(key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil))

	for _, tc := range []struct {
		name string
		call func() error
		want string
	}{
		{"defaultReverseRegistrar", func() error {
			_, err := a.DefaultReverseRegistrar(t.Context(), nil, nil)
			return err
		}, "defaultreverseregistraradapter: defaultReverseRegistrar: invalid request: request is nil"},
		{"standaloneHCAFactory", func() error {
			_, err := a.StandaloneHCAFactory(t.Context(), nil, &ContractRequest{})
			return err
		}, "defaultreverseregistraradapter: standaloneHCAFactory: invalid request: contract is nil"},
		{"contractNamer", func() error {
			_, err := a.ContractNamer(t.Context(), nil, &ContractRequest{})
			return err
		}, "defaultreverseregistraradapter: contractNamer: invalid request: contract is nil"},
		{"isContractNamer", func() error {
			_, err := a.IsContractNamer(t.Context(), nil, &NamerRequest{})
			return err
		}, "defaultreverseregistraradapter: isContractNamer: invalid request: contract is nil"},
		{"callSetName", func() error {
			return a.CallSetName(t.Context(), nil, &SetNameRequest{})
		}, "defaultreverseregistraradapter: callSetName: invalid request: contract is nil"},
		{"callSetNameWithHCA", func() error {
			return a.CallSetNameWithHCA(t.Context(), nil, &SetNameRequest{})
		}, "defaultreverseregistraradapter: callSetNameWithHCA: invalid request: contract is nil"},
		{"setName", func() error {
			signed, err := a.SetName(t.Context(), topts, &SetNameRequest{})
			require.Nil(t, signed)
			return err
		}, "defaultreverseregistraradapter: setName: invalid request: contract is nil"},
		{"setNameWithHCA", func() error {
			signed, err := a.SetNameWithHCA(t.Context(), topts, &SetNameRequest{})
			require.Nil(t, signed)
			return err
		}, "defaultreverseregistraradapter: setNameWithHCA: invalid request: contract is nil"},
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
	contract := types.MustNewAddressFromHex("0x36f97328e843e37520cbf530e9402791c2754066")
	account := types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")

	for _, tc := range []struct {
		name     string
		calldata string
		send     func(a *DefaultReverseRegistrarAdapter, opts *bind.TransactOptions) (core.Transaction, error)
	}{
		{
			"setName",
			"0x3121db1c000000000000000000000000333333333333333333333333333333333333333300000000000000000000000000000000000000000000000000000000000000400000000000000000000000000000000000000000000000000000000000000009616c6963652e6574680000000000000000000000000000000000000000000000",
			func(a *DefaultReverseRegistrarAdapter, opts *bind.TransactOptions) (core.Transaction, error) {
				return a.SetName(t.Context(), opts, NewSetNameRequest(contract, account, "alice.eth"))
			},
		},
		{
			"setNameWithHCA",
			"0xab863445000000000000000000000000333333333333333333333333333333333333333300000000000000000000000000000000000000000000000000000000000000400000000000000000000000000000000000000000000000000000000000000009616c6963652e6574680000000000000000000000000000000000000000000000",
			func(a *DefaultReverseRegistrarAdapter, opts *bind.TransactOptions) (core.Transaction, error) {
				return a.SetNameWithHCA(t.Context(), opts, NewSetNameRequest(contract, account, "alice.eth"))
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

func TestWritesMapEstimateRevertToTypedErrors(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	contract := types.MustNewAddressFromHex("0x36f97328e843e37520cbf530e9402791c2754066")
	account := types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")

	for _, tc := range []struct {
		name string
		data string
		send func(a *DefaultReverseRegistrarAdapter, opts *bind.TransactOptions) (core.Transaction, error)
		want error
	}{
		{
			"setName of a foreign account",
			"0x0d1b7e4e0000000000000000000000002222222222222222222222222222222222222222",
			func(a *DefaultReverseRegistrarAdapter, opts *bind.TransactOptions) (core.Transaction, error) {
				return a.SetName(t.Context(), opts, NewSetNameRequest(contract, account, "alice.eth"))
			},
			ErrUnauthorizedNamer,
		},
		{
			"setNameWithHCA from an EOA",
			"0x8d8590480000000000000000000000002222222222222222222222222222222222222222",
			func(a *DefaultReverseRegistrarAdapter, opts *bind.TransactOptions) (core.Transaction, error) {
				return a.SetNameWithHCA(t.Context(), opts, NewSetNameRequest(contract, account, "alice.eth"))
			},
			ErrHCADeploymentNotTrusted,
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

			signed, err := tc.send(New(c), bind.NewTransactOptions(key, tmpl))
			require.ErrorIs(t, err, tc.want)
			require.Nil(t, signed)
		})
	}
}

func TestCallsPropagateContext(t *testing.T) {
	type marker struct{}
	ctx := context.WithValue(t.Context(), marker{}, "defaultreverseregistraradapter")
	contract := types.MustNewAddressFromHex("0x36f97328e843e37520cbf530e9402791c2754066")
	account := types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(got context.Context, e rpc.Element) error {
		require.Equal(t, "defaultreverseregistraradapter", got.Value(marker{}))
		if e.Method == rpc.MethodETHSendRawTransaction {
			raw, err := encoding.Hex.Decode(e.Params.([]any)[0].(string))
			require.NoError(t, err)
			*e.Result.(*string) = core.Keccak256(raw).String()
			return nil
		}
		*e.Result.(*string) = "0x"
		return nil
	}).Twice()

	require.NoError(t, NewDefaultReverseRegistrarAdapterReader(c).CallSetName(ctx, nil, NewSetNameRequest(contract, account, "alice.eth")))

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(11155111)).
		WithNonce(1).
		WithGasLimit(120_000).
		WithGasFeeCap(big.NewInt(2)).
		WithGasTipCap(big.NewInt(1))
	_, err = NewDefaultReverseRegistrarAdapterWriter(c).SetName(ctx, bind.NewTransactOptions(key, tmpl), NewSetNameRequest(contract, account, "alice.eth"))
	require.NoError(t, err)
}

func TestWritesReturnSignedTxOnBroadcastFailure(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	contract := types.MustNewAddressFromHex("0x36f97328e843e37520cbf530e9402791c2754066")
	account := types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(11155111)).
		WithNonce(9).
		WithGasLimit(120_000).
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

	signed, err := NewDefaultReverseRegistrarAdapterWriter(c).SetName(t.Context(), bind.NewTransactOptions(key, tmpl), NewSetNameRequest(contract, account, "alice.eth"))
	require.ErrorContains(t, err, "defaultreverseregistraradapter: setName: ")
	require.ErrorContains(t, err, "nonce too low")
	require.NotErrorIs(t, err, ErrUnknown)
	require.NotErrorIs(t, err, bind.ErrInvalidRequest)
	require.NotNil(t, signed)
	require.Equal(t, uint64(9), signed.AddressNonce())
	signedHash, err := signed.Hash()
	require.NoError(t, err)
	require.True(t, signedHash.Equal(core.Keccak256(raw)))
}
