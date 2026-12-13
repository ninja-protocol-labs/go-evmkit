package reverseregistrar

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
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip181"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc173"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc5313"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestReadsSendCallAndDecode(t *testing.T) {
	contract := types.MustNewAddressFromHex("0xA0a1AbcDAe1a2a4A2EF8e9113Ff0e02DD81DC0C6")
	from := types.MustNewAddressFromHex("0x6667c8dc9fbfec411e7c1ee2b24de960149f930f")
	addr := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	owner := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	resolver := types.MustNewAddressFromHex("0xE99638b40E4Fff0129D56f03b55b6bbC4BBE49b5")
	opts := bind.NewCallOptions().WithFrom(from).WithBlock("0x1b4")

	for _, tc := range []struct {
		name     string
		calldata string
		result   string
		call     func(r *ReverseRegistrar) (any, error)
		want     string
	}{
		{
			"ens",
			"0x3f15457f",
			"0x00000000000000000000000000000000000c2e074ec69a0dfb2997ba6c7d2e1e",
			func(r *ReverseRegistrar) (any, error) {
				return r.ENS(t.Context(), opts, NewContractRequest(contract))
			},
			"0x00000000000C2E074eC69A0dFb2997BA6C7d2e1e",
		},
		{
			"defaultResolver",
			"0x828eab0e",
			"0x000000000000000000000000e99638b40e4fff0129d56f03b55b6bbc4bbe49b5",
			func(r *ReverseRegistrar) (any, error) {
				return r.DefaultResolver(t.Context(), opts, NewContractRequest(contract))
			},
			"0xE99638b40E4Fff0129D56f03b55b6bbC4BBE49b5",
		},
		{
			"controllers",
			"0xda8c229e0000000000000000000000002222222222222222222222222222222222222222",
			"0x0000000000000000000000000000000000000000000000000000000000000001",
			func(r *ReverseRegistrar) (any, error) {
				return r.Controllers(t.Context(), opts, NewControllerRequest(contract, owner))
			},
			"true",
		},
		{
			"callClaimForAddr",
			"0x6566963100000000000000000000000011111111111111111111111111111111111111110000000000000000000000002222222222222222222222222222222222222222000000000000000000000000e99638b40e4fff0129d56f03b55b6bbc4bbe49b5",
			"0x19e798729483c8dd1c93223c8c568fac7f64fc6d6ed33b20f51cae2fbbb65f4d",
			func(r *ReverseRegistrar) (any, error) {
				return r.CallClaimForAddr(t.Context(), opts, NewClaimForAddrRequest(contract, addr, owner, resolver))
			},
			"0x19e798729483c8dd1c93223c8c568fac7f64fc6d6ed33b20f51cae2fbbb65f4d",
		},
		{
			"callSetNameForAddr",
			"0x7a806d6b00000000000000000000000011111111111111111111111111111111111111110000000000000000000000002222222222222222222222222222222222222222000000000000000000000000e99638b40e4fff0129d56f03b55b6bbc4bbe49b50000000000000000000000000000000000000000000000000000000000000080000000000000000000000000000000000000000000000000000000000000000a65766d6b69742e65746800000000000000000000000000000000000000000000",
			"0x19e798729483c8dd1c93223c8c568fac7f64fc6d6ed33b20f51cae2fbbb65f4d",
			func(r *ReverseRegistrar) (any, error) {
				return r.CallSetNameForAddr(t.Context(), opts, NewSetNameForAddrRequest(contract, addr, owner, resolver, "evmkit.eth"))
			},
			"0x19e798729483c8dd1c93223c8c568fac7f64fc6d6ed33b20f51cae2fbbb65f4d",
		},
		{
			"node",
			"0xbffbe61c0000000000000000000000001111111111111111111111111111111111111111",
			"0x19e798729483c8dd1c93223c8c568fac7f64fc6d6ed33b20f51cae2fbbb65f4d",
			func(r *ReverseRegistrar) (any, error) {
				return r.Node(t.Context(), opts, eip181.NewNodeRequest(contract, addr))
			},
			"0x19e798729483c8dd1c93223c8c568fac7f64fc6d6ed33b20f51cae2fbbb65f4d",
		},
		{
			"owner",
			"0x8da5cb5b",
			"0x0000000000000000000000000f32b753afc8abad9ca6fe589f707755f4df2353",
			func(r *ReverseRegistrar) (any, error) {
				return r.Owner(t.Context(), opts, erc5313.NewOwnerRequest(contract))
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

func TestReadsMapRevertToSentinel(t *testing.T) {
	contract := types.MustNewAddressFromHex("0xA0a1AbcDAe1a2a4A2EF8e9113Ff0e02DD81DC0C6")
	addr := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(fmt.Errorf("rpc: eth_call: %w", &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x08c379a00000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000005b526576657273655265676973747261723a2043616c6c6572206973206e6f74206120636f6e74726f6c6c6572206f7220617574686f72697365642062792061646472657373206f7220746865206164647265737320697473656c660000000000"`)})).Once()
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(fmt.Errorf("rpc: eth_call: %w", &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x"`)})).Once()

	_, err := New(c).CallClaimForAddr(t.Context(), nil, NewClaimForAddrRequest(contract, contract, addr, addr))
	require.ErrorIs(t, err, ErrUnauthorised)
	require.ErrorContains(t, err, "reverseregistrar: callClaimForAddr: ")

	_, err = New(c).CallSetNameForAddr(t.Context(), nil, NewSetNameForAddrRequest(contract, addr, addr, addr, "x"))
	require.NotErrorIs(t, err, ErrUnauthorised)
	require.NotErrorIs(t, err, ErrUnknown)
	require.ErrorContains(t, err, "reverseregistrar: callSetNameForAddr: rpc: eth_call: ")
}

func TestReadsRejectMalformedResult(t *testing.T) {
	contract := types.MustNewAddressFromHex("0xA0a1AbcDAe1a2a4A2EF8e9113Ff0e02DD81DC0C6")
	addr := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		*e.Result.(*string) = "0xff00000000000000000000000000000000000000000000000000000000000002"
		return nil
	}).Times(3)

	_, err := New(c).ENS(t.Context(), nil, NewContractRequest(contract))
	require.ErrorContains(t, err, "reverseregistrar: decodeAddress: ")
	_, err = New(c).DefaultResolver(t.Context(), nil, NewContractRequest(contract))
	require.ErrorContains(t, err, "reverseregistrar: decodeAddress: ")
	_, err = New(c).Controllers(t.Context(), nil, NewControllerRequest(contract, addr))
	require.ErrorContains(t, err, "reverseregistrar: decodeControllers: ")
}

func TestMethodsRejectInvalidRequestsWithoutRPC(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	r := New(mocks.NewClient(t))
	topts := bind.NewTransactOptions(key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil))

	for _, tc := range []struct {
		name string
		call func() error
		want string
	}{
		{"ens", func() error {
			_, err := r.ENS(t.Context(), nil, nil)
			return err
		}, "reverseregistrar: ens: invalid request: request is nil"},
		{"defaultResolver", func() error {
			_, err := r.DefaultResolver(t.Context(), nil, &ContractRequest{})
			return err
		}, "reverseregistrar: defaultResolver: invalid request: contract is nil"},
		{"controllers", func() error {
			_, err := r.Controllers(t.Context(), nil, &ControllerRequest{})
			return err
		}, "reverseregistrar: controllers: invalid request: contract is nil"},
		{"callClaimForAddr", func() error {
			_, err := r.CallClaimForAddr(t.Context(), nil, &ClaimForAddrRequest{})
			return err
		}, "reverseregistrar: callClaimForAddr: invalid request: contract is nil"},
		{"callSetNameForAddr", func() error {
			_, err := r.CallSetNameForAddr(t.Context(), nil, &SetNameForAddrRequest{})
			return err
		}, "reverseregistrar: callSetNameForAddr: invalid request: contract is nil"},
		{"claimForAddr", func() error {
			signed, hash, err := r.ClaimForAddr(t.Context(), topts, &ClaimForAddrRequest{})
			require.Nil(t, signed)
			require.Nil(t, hash)
			return err
		}, "reverseregistrar: claimForAddr: invalid request: contract is nil"},
		{"setNameForAddr", func() error {
			signed, hash, err := r.SetNameForAddr(t.Context(), topts, &SetNameForAddrRequest{})
			require.Nil(t, signed)
			require.Nil(t, hash)
			return err
		}, "reverseregistrar: setNameForAddr: invalid request: contract is nil"},
		{"setDefaultResolver", func() error {
			signed, hash, err := r.SetDefaultResolver(t.Context(), topts, &SetDefaultResolverRequest{})
			require.Nil(t, signed)
			require.Nil(t, hash)
			return err
		}, "reverseregistrar: setDefaultResolver: invalid request: contract is nil"},
		{"setController", func() error {
			signed, hash, err := r.SetController(t.Context(), topts, &SetControllerRequest{})
			require.Nil(t, signed)
			require.Nil(t, hash)
			return err
		}, "reverseregistrar: setController: invalid request: contract is nil"},
		{"transferOwnership", func() error {
			signed, hash, err := r.TransferOwnership(t.Context(), topts, &erc173.TransferOwnershipRequest{})
			require.Nil(t, signed)
			require.Nil(t, hash)
			return err
		}, "reverseregistrar: transferOwnership: invalid request: contract is nil"},
		{"renounceOwnership", func() error {
			signed, hash, err := r.RenounceOwnership(t.Context(), topts, &ContractRequest{})
			require.Nil(t, signed)
			require.Nil(t, hash)
			return err
		}, "reverseregistrar: renounceOwnership: invalid request: contract is nil"},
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
	contract := types.MustNewAddressFromHex("0xA0a1AbcDAe1a2a4A2EF8e9113Ff0e02DD81DC0C6")
	addr := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	owner := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	resolver := types.MustNewAddressFromHex("0xE99638b40E4Fff0129D56f03b55b6bbC4BBE49b5")

	for _, tc := range []struct {
		name     string
		calldata string
		send     func(r *ReverseRegistrar, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error)
	}{
		{
			"claimForAddr",
			"0x6566963100000000000000000000000011111111111111111111111111111111111111110000000000000000000000002222222222222222222222222222222222222222000000000000000000000000e99638b40e4fff0129d56f03b55b6bbc4bbe49b5",
			func(r *ReverseRegistrar, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
				return r.ClaimForAddr(t.Context(), opts, NewClaimForAddrRequest(contract, addr, owner, resolver))
			},
		},
		{
			"setNameForAddr",
			"0x7a806d6b00000000000000000000000011111111111111111111111111111111111111110000000000000000000000002222222222222222222222222222222222222222000000000000000000000000e99638b40e4fff0129d56f03b55b6bbc4bbe49b50000000000000000000000000000000000000000000000000000000000000080000000000000000000000000000000000000000000000000000000000000000a65766d6b69742e65746800000000000000000000000000000000000000000000",
			func(r *ReverseRegistrar, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
				return r.SetNameForAddr(t.Context(), opts, NewSetNameForAddrRequest(contract, addr, owner, resolver, "evmkit.eth"))
			},
		},
		{
			"setDefaultResolver",
			"0xc66485b2000000000000000000000000e99638b40e4fff0129d56f03b55b6bbc4bbe49b5",
			func(r *ReverseRegistrar, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
				return r.SetDefaultResolver(t.Context(), opts, NewSetDefaultResolverRequest(contract, resolver))
			},
		},
		{
			"setController",
			"0xe0dba60f00000000000000000000000022222222222222222222222222222222222222220000000000000000000000000000000000000000000000000000000000000000",
			func(r *ReverseRegistrar, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
				return r.SetController(t.Context(), opts, NewSetControllerRequest(contract, owner, false))
			},
		},
		{
			"transferOwnership",
			"0xf2fde38b0000000000000000000000002222222222222222222222222222222222222222",
			func(r *ReverseRegistrar, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
				return r.TransferOwnership(t.Context(), opts, erc173.NewTransferOwnershipRequest(contract, owner))
			},
		},
		{
			"renounceOwnership",
			"0x715018a6",
			func(r *ReverseRegistrar, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
				return r.RenounceOwnership(t.Context(), opts, NewContractRequest(contract))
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
	contract := types.MustNewAddressFromHex("0xA0a1AbcDAe1a2a4A2EF8e9113Ff0e02DD81DC0C6")
	addr := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")

	for _, tc := range []struct {
		name string
		data string
		send func(r *ReverseRegistrar, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error)
		want error
	}{
		{
			"claimForAddr of a contract the sender does not own",
			"0x08c379a00000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000005b526576657273655265676973747261723a2043616c6c6572206973206e6f74206120636f6e74726f6c6c6572206f7220617574686f72697365642062792061646472657373206f7220746865206164647265737320697473656c660000000000",
			func(r *ReverseRegistrar, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
				return r.ClaimForAddr(t.Context(), opts, NewClaimForAddrRequest(contract, contract, addr, addr))
			},
			ErrUnauthorised,
		},
		{
			"setDefaultResolver to zero",
			"0x08c379a000000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000030526576657273655265676973747261723a205265736f6c7665722061646472657373206d757374206e6f74206265203000000000000000000000000000000000",
			func(r *ReverseRegistrar, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
				return r.SetDefaultResolver(t.Context(), opts, NewSetDefaultResolverRequest(contract, types.NewAddressFromBytes(make([]byte, 20))))
			},
			ErrZeroResolver,
		},
		{
			"setController from a non-owner",
			"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000204f776e61626c653a2063616c6c6572206973206e6f7420746865206f776e6572",
			func(r *ReverseRegistrar, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
				return r.SetController(t.Context(), opts, NewSetControllerRequest(contract, addr, true))
			},
			erc173.ErrUnauthorizedAccount,
		},
		{
			"transferOwnership to the zero address",
			"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000264f776e61626c653a206e6577206f776e657220697320746865207a65726f20616464726573730000000000000000000000000000000000000000000000000000",
			func(r *ReverseRegistrar, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
				return r.TransferOwnership(t.Context(), opts, erc173.NewTransferOwnershipRequest(contract, types.NewAddressFromBytes(make([]byte, 20))))
			},
			erc173.ErrInvalidOwner,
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
	ctx := context.WithValue(t.Context(), marker{}, "reverseregistrar")
	contract := types.MustNewAddressFromHex("0xA0a1AbcDAe1a2a4A2EF8e9113Ff0e02DD81DC0C6")
	addr := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(got context.Context, e rpc.Element) error {
		require.Equal(t, "reverseregistrar", got.Value(marker{}))
		if e.Method == rpc.MethodETHSendRawTransaction {
			raw, err := encoding.Hex.Decode(e.Params.([]any)[0].(string))
			require.NoError(t, err)
			*e.Result.(*string) = core.Keccak256(raw).String()
			return nil
		}
		*e.Result.(*string) = "0x19e798729483c8dd1c93223c8c568fac7f64fc6d6ed33b20f51cae2fbbb65f4d"
		return nil
	}).Twice()

	node, err := New(c).CallClaimForAddr(ctx, nil, NewClaimForAddrRequest(contract, addr, addr, addr))
	require.NoError(t, err)
	require.Equal(t, "0x19e798729483c8dd1c93223c8c568fac7f64fc6d6ed33b20f51cae2fbbb65f4d", node.String())

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(11155111)).
		WithNonce(1).
		WithGasLimit(90_000).
		WithGasFeeCap(big.NewInt(2)).
		WithGasTipCap(big.NewInt(1))
	_, _, err = New(c).ClaimForAddr(ctx, bind.NewTransactOptions(key, tmpl), NewClaimForAddrRequest(contract, addr, addr, addr))
	require.NoError(t, err)
}

func TestWritesReturnSignedTxOnBroadcastFailure(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	contract := types.MustNewAddressFromHex("0xA0a1AbcDAe1a2a4A2EF8e9113Ff0e02DD81DC0C6")
	addr := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")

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

	signed, hash, err := New(c).ClaimForAddr(t.Context(), bind.NewTransactOptions(key, tmpl), NewClaimForAddrRequest(contract, addr, addr, addr))
	require.ErrorContains(t, err, "reverseregistrar: claimForAddr: ")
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
