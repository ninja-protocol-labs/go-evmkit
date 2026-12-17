package l2reverseregistrar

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
	contract := types.MustNewAddressFromHex("0x00000BeEF055f7934784D6d81b6BC86665630dbA")
	from := types.MustNewAddressFromHex("0x6667c8dc9fbfec411e7c1ee2b24de960149f930f")
	addr := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	opts := bind.NewCallOptions().WithFrom(from).WithBlock("0x1b4")

	for _, tc := range []struct {
		name     string
		calldata string
		result   string
		call     func(l *L2ReverseRegistrar) (any, error)
		want     string
	}{
		{
			"nameForAddr",
			"0x4ec3bd230000000000000000000000001111111111111111111111111111111111111111",
			"0x0000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000000a65766d6b69742e65746800000000000000000000000000000000000000000000",
			func(l *L2ReverseRegistrar) (any, error) {
				return l.NameForAddr(t.Context(), opts, NewAddrRequest(contract, addr))
			},
			"evmkit.eth",
		},
		{
			"coinType",
			"0x1fe93ea8",
			"0x0000000000000000000000000000000000000000000000000000000080014a34",
			func(l *L2ReverseRegistrar) (any, error) {
				return l.CoinType(t.Context(), opts, NewContractRequest(contract))
			},
			"2147568180",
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
	contract := types.MustNewAddressFromHex("0x00000BeEF055f7934784D6d81b6BC86665630dbA")
	from := types.MustNewAddressFromHex("0x6667c8dc9fbfec411e7c1ee2b24de960149f930f")
	addr := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	owned := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	coinTypes := []*big.Int{big.NewInt(2147568180), big.NewInt(60)}
	signature := make([]byte, 65)
	for i := range signature {
		signature[i] = 0xab
	}
	opts := bind.NewCallOptions().WithFrom(from).WithBlock("0x1b4")

	for _, tc := range []struct {
		name     string
		calldata string
		call     func(l *L2ReverseRegistrar) error
	}{
		{
			"callSetNameForAddrWithSignature",
			"0x64752d0b0000000000000000000000001111111111111111111111111111111111111111000000000000000000000000000000000000000000000000000000006553f10000000000000000000000000000000000000000000000000000000000000000a000000000000000000000000000000000000000000000000000000000000000e00000000000000000000000000000000000000000000000000000000000000140000000000000000000000000000000000000000000000000000000000000000a65766d6b69742e6574680000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000080014a34000000000000000000000000000000000000000000000000000000000000003c0000000000000000000000000000000000000000000000000000000000000041ababababababababababababababababababababababababababababababababababababababababababababababababababababababababababababababababab00000000000000000000000000000000000000000000000000000000000000",
			func(l *L2ReverseRegistrar) error {
				return l.CallSetNameForAddrWithSignature(t.Context(), opts, NewSetNameForAddrWithSignatureRequest(contract, addr, 1700000000, "evmkit.eth", coinTypes, signature))
			},
		},
		{
			"callSetNameForOwnableWithSignature",
			"0x3e1ec1e500000000000000000000000022222222222222222222222222222222222222220000000000000000000000001111111111111111111111111111111111111111000000000000000000000000000000000000000000000000000000006553f10000000000000000000000000000000000000000000000000000000000000000c000000000000000000000000000000000000000000000000000000000000001000000000000000000000000000000000000000000000000000000000000000160000000000000000000000000000000000000000000000000000000000000000a65766d6b69742e6574680000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000080014a34000000000000000000000000000000000000000000000000000000000000003c0000000000000000000000000000000000000000000000000000000000000041ababababababababababababababababababababababababababababababababababababababababababababababababababababababababababababababababab00000000000000000000000000000000000000000000000000000000000000",
			func(l *L2ReverseRegistrar) error {
				return l.CallSetNameForOwnableWithSignature(t.Context(), opts, NewSetNameForOwnableWithSignatureRequest(contract, owned, addr, 1700000000, "evmkit.eth", coinTypes, signature))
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
	contract := types.MustNewAddressFromHex("0x00000BeEF055f7934784D6d81b6BC86665630dbA")
	supportsData, err := erc165.EncodeSupportsInterface(IL2ReverseRegistrarID)
	require.NoError(t, err)

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		call := e.Params.([]any)[0].(*rpc.CallArgs)
		require.Equal(t, contract.String(), call.To)
		require.Equal(t, encoding.Hex.EncodePrefixed(supportsData), call.Data)
		*e.Result.(*string) = "0x0000000000000000000000000000000000000000000000000000000000000001"
		return nil
	}).Once()

	var client IL2ReverseRegistrar = New(c)
	supported, err := client.SupportsInterface(t.Context(), nil, erc165.NewSupportsInterfaceRequest(contract, IL2ReverseRegistrarID))
	require.NoError(t, err)
	require.True(t, supported)
}

func TestReadsMapRevertToTypedErrors(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x00000BeEF055f7934784D6d81b6BC86665630dbA")
	addr := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	owned := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	signature := make([]byte, 65)

	for _, tc := range []struct {
		name string
		data string
		call func(l *L2ReverseRegistrar) error
		want error
	}{
		{
			"signature without the chain's coin type",
			`"0x8537a00b"`,
			func(l *L2ReverseRegistrar) error {
				return l.CallSetNameForAddrWithSignature(t.Context(), nil, NewSetNameForAddrWithSignatureRequest(contract, addr, 1, "evmkit.eth", []*big.Int{big.NewInt(60)}, signature))
			},
			ErrCoinTypeNotFound,
		},
		{
			"signature by a stranger",
			`"0x8baa579f"`,
			func(l *L2ReverseRegistrar) error {
				return l.CallSetNameForAddrWithSignature(t.Context(), nil, NewSetNameForAddrWithSignatureRequest(contract, addr, 1, "evmkit.eth", []*big.Int{big.NewInt(60)}, signature))
			},
			ErrInvalidSignature,
		},
		{
			"ownable signature by a non-owner",
			`"0x4570a024"`,
			func(l *L2ReverseRegistrar) error {
				return l.CallSetNameForOwnableWithSignature(t.Context(), nil, NewSetNameForOwnableWithSignatureRequest(contract, owned, addr, 1, "evmkit.eth", []*big.Int{big.NewInt(60)}, signature))
			},
			ErrNotOwnerOfContract,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).Return(fmt.Errorf("rpc: eth_call: %w", &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(tc.data)})).Once()

			err := tc.call(New(c))
			require.ErrorIs(t, err, tc.want)
			require.ErrorContains(t, err, "l2reverseregistrar: ")
		})
	}
}

func TestReadsRejectMalformedResult(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x00000BeEF055f7934784D6d81b6BC86665630dbA")
	addr := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		*e.Result.(*string) = "0xff00"
		return nil
	}).Times(2)

	_, err := New(c).NameForAddr(t.Context(), nil, NewAddrRequest(contract, addr))
	require.ErrorContains(t, err, "l2reverseregistrar: decodeNameForAddr: ")
	_, err = New(c).CoinType(t.Context(), nil, NewContractRequest(contract))
	require.ErrorContains(t, err, "l2reverseregistrar: decodeCoinType: ")
}

func TestMethodsRejectInvalidRequestsWithoutRPC(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	l := New(mocks.NewClient(t))
	topts := bind.NewTransactOptions(key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil))

	for _, tc := range []struct {
		name string
		call func() error
		want string
	}{
		{"nameForAddr", func() error {
			_, err := l.NameForAddr(t.Context(), nil, nil)
			return err
		}, "l2reverseregistrar: nameForAddr: invalid request: request is nil"},
		{"coinType", func() error {
			_, err := l.CoinType(t.Context(), nil, &ContractRequest{})
			return err
		}, "l2reverseregistrar: coinType: invalid request: contract is nil"},
		{"callSetNameForAddrWithSignature", func() error {
			return l.CallSetNameForAddrWithSignature(t.Context(), nil, &SetNameForAddrWithSignatureRequest{})
		}, "l2reverseregistrar: callSetNameForAddrWithSignature: invalid request: contract is nil"},
		{"callSetNameForOwnableWithSignature", func() error {
			return l.CallSetNameForOwnableWithSignature(t.Context(), nil, &SetNameForOwnableWithSignatureRequest{})
		}, "l2reverseregistrar: callSetNameForOwnableWithSignature: invalid request: contract is nil"},
		{"setName", func() error {
			signed, hash, err := l.SetName(t.Context(), topts, &SetNameRequest{})
			require.Nil(t, signed)
			require.Nil(t, hash)
			return err
		}, "l2reverseregistrar: setName: invalid request: contract is nil"},
		{"setNameForAddr", func() error {
			signed, hash, err := l.SetNameForAddr(t.Context(), topts, &SetNameForAddrRequest{})
			require.Nil(t, signed)
			require.Nil(t, hash)
			return err
		}, "l2reverseregistrar: setNameForAddr: invalid request: contract is nil"},
		{"setNameForAddrWithSignature", func() error {
			signed, hash, err := l.SetNameForAddrWithSignature(t.Context(), topts, &SetNameForAddrWithSignatureRequest{})
			require.Nil(t, signed)
			require.Nil(t, hash)
			return err
		}, "l2reverseregistrar: setNameForAddrWithSignature: invalid request: contract is nil"},
		{"setNameForOwnableWithSignature", func() error {
			signed, hash, err := l.SetNameForOwnableWithSignature(t.Context(), topts, &SetNameForOwnableWithSignatureRequest{})
			require.Nil(t, signed)
			require.Nil(t, hash)
			return err
		}, "l2reverseregistrar: setNameForOwnableWithSignature: invalid request: contract is nil"},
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
	contract := types.MustNewAddressFromHex("0x00000BeEF055f7934784D6d81b6BC86665630dbA")
	addr := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	owned := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	coinTypes := []*big.Int{big.NewInt(2147568180), big.NewInt(60)}
	signature := make([]byte, 65)
	for i := range signature {
		signature[i] = 0xab
	}

	for _, tc := range []struct {
		name     string
		calldata string
		send     func(l *L2ReverseRegistrar, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error)
	}{
		{
			"setName",
			"0xc47f00270000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000000a65766d6b69742e65746800000000000000000000000000000000000000000000",
			func(l *L2ReverseRegistrar, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
				return l.SetName(t.Context(), opts, NewSetNameRequest(contract, "evmkit.eth"))
			},
		},
		{
			"setNameForAddr",
			"0xc911994100000000000000000000000011111111111111111111111111111111111111110000000000000000000000000000000000000000000000000000000000000040000000000000000000000000000000000000000000000000000000000000000a65766d6b69742e65746800000000000000000000000000000000000000000000",
			func(l *L2ReverseRegistrar, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
				return l.SetNameForAddr(t.Context(), opts, NewSetNameForAddrRequest(contract, addr, "evmkit.eth"))
			},
		},
		{
			"setNameForAddrWithSignature",
			"0x64752d0b0000000000000000000000001111111111111111111111111111111111111111000000000000000000000000000000000000000000000000000000006553f10000000000000000000000000000000000000000000000000000000000000000a000000000000000000000000000000000000000000000000000000000000000e00000000000000000000000000000000000000000000000000000000000000140000000000000000000000000000000000000000000000000000000000000000a65766d6b69742e6574680000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000080014a34000000000000000000000000000000000000000000000000000000000000003c0000000000000000000000000000000000000000000000000000000000000041ababababababababababababababababababababababababababababababababababababababababababababababababababababababababababababababababab00000000000000000000000000000000000000000000000000000000000000",
			func(l *L2ReverseRegistrar, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
				return l.SetNameForAddrWithSignature(t.Context(), opts, NewSetNameForAddrWithSignatureRequest(contract, addr, 1700000000, "evmkit.eth", coinTypes, signature))
			},
		},
		{
			"setNameForOwnableWithSignature",
			"0x3e1ec1e500000000000000000000000022222222222222222222222222222222222222220000000000000000000000001111111111111111111111111111111111111111000000000000000000000000000000000000000000000000000000006553f10000000000000000000000000000000000000000000000000000000000000000c000000000000000000000000000000000000000000000000000000000000001000000000000000000000000000000000000000000000000000000000000000160000000000000000000000000000000000000000000000000000000000000000a65766d6b69742e6574680000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000080014a34000000000000000000000000000000000000000000000000000000000000003c0000000000000000000000000000000000000000000000000000000000000041ababababababababababababababababababababababababababababababababababababababababababababababababababababababababababababababababab00000000000000000000000000000000000000000000000000000000000000",
			func(l *L2ReverseRegistrar, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
				return l.SetNameForOwnableWithSignature(t.Context(), opts, NewSetNameForOwnableWithSignatureRequest(contract, owned, addr, 1700000000, "evmkit.eth", coinTypes, signature))
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
				WithChainID(big.NewInt(84532)).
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
			require.Zero(t, big.NewInt(84532).Cmp(dyn.ChainID))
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
	contract := types.MustNewAddressFromHex("0x00000BeEF055f7934784D6d81b6BC86665630dbA")
	addr := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	signature := make([]byte, 65)

	for _, tc := range []struct {
		name string
		data string
		send func(l *L2ReverseRegistrar, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error)
		want error
	}{
		{
			"setNameForAddr of another account",
			"0xd7a2ae6a",
			func(l *L2ReverseRegistrar, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
				return l.SetNameForAddr(t.Context(), opts, NewSetNameForAddrRequest(contract, addr, "evmkit.eth"))
			},
			ErrUnauthorised,
		},
		{
			"setNameForAddrWithSignature past its expiry",
			"0x0819bdcd",
			func(l *L2ReverseRegistrar, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
				return l.SetNameForAddrWithSignature(t.Context(), opts, NewSetNameForAddrWithSignatureRequest(contract, addr, 1, "evmkit.eth", []*big.Int{big.NewInt(60)}, signature))
			},
			ErrSignatureExpired,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
				WithChainID(big.NewInt(84532)).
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
	ctx := context.WithValue(t.Context(), marker{}, "l2reverseregistrar")
	contract := types.MustNewAddressFromHex("0x00000BeEF055f7934784D6d81b6BC86665630dbA")
	addr := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(got context.Context, e rpc.Element) error {
		require.Equal(t, "l2reverseregistrar", got.Value(marker{}))
		if e.Method == rpc.MethodETHSendRawTransaction {
			raw, err := encoding.Hex.Decode(e.Params.([]any)[0].(string))
			require.NoError(t, err)
			*e.Result.(*string) = core.Keccak256(raw).String()
			return nil
		}
		*e.Result.(*string) = "0x00000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000000"
		return nil
	}).Twice()

	_, err = New(c).NameForAddr(ctx, nil, NewAddrRequest(contract, addr))
	require.NoError(t, err)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(84532)).
		WithNonce(1).
		WithGasLimit(120_000).
		WithGasFeeCap(big.NewInt(2)).
		WithGasTipCap(big.NewInt(1))
	_, _, err = New(c).SetName(ctx, bind.NewTransactOptions(key, tmpl), NewSetNameRequest(contract, "evmkit.eth"))
	require.NoError(t, err)
}

func TestWritesReturnSignedTxOnBroadcastFailure(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	contract := types.MustNewAddressFromHex("0x00000BeEF055f7934784D6d81b6BC86665630dbA")

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(84532)).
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

	signed, hash, err := New(c).SetName(t.Context(), bind.NewTransactOptions(key, tmpl), NewSetNameRequest(contract, "evmkit.eth"))
	require.ErrorContains(t, err, "l2reverseregistrar: setName: ")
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
