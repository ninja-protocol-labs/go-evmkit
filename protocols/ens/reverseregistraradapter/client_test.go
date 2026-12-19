package reverseregistraradapter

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
	contract := types.MustNewAddressFromHex("0x56bce5e727faa9d237341bb5b9e8a03d5919779d")
	from := types.MustNewAddressFromHex("0x6667c8dc9fbfec411e7c1ee2b24de960149f930f")
	account := types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")
	namer := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	resolver := types.MustNewAddressFromHex("0xE99638b40E4Fff0129D56f03b55b6bbC4BBE49b5")
	opts := bind.NewCallOptions().WithFrom(from).WithBlock("0x1b4")

	for _, tc := range []struct {
		name     string
		calldata string
		result   string
		call     func(a *ReverseRegistrarAdapter) (any, error)
		want     string
	}{
		{
			"reverseRegistrar",
			"0x952899fc",
			"0x000000000000000000000000a0a1abcdae1a2a4a2ef8e9113ff0e02dd81dc0c6",
			func(a *ReverseRegistrarAdapter) (any, error) {
				return a.ReverseRegistrar(t.Context(), opts, NewContractRequest(contract))
			},
			"0xA0a1AbcDAe1a2a4A2EF8e9113Ff0e02DD81DC0C6",
		},
		{
			"standaloneHCAFactory",
			"0x976d13cf",
			"0x0000000000000000000000006bad0176236e97b346b5dd13bcc8325b931ee8ab",
			func(a *ReverseRegistrarAdapter) (any, error) {
				return a.StandaloneHCAFactory(t.Context(), opts, NewContractRequest(contract))
			},
			"0x6Bad0176236e97b346B5Dd13BCc8325B931EE8ab",
		},
		{
			"contractNamer",
			"0x48ee1bcc",
			"0x000000000000000000000000606f2453484f4fa85b6e5fdb0e0bf777064bf9f3",
			func(a *ReverseRegistrarAdapter) (any, error) {
				return a.ContractNamer(t.Context(), opts, NewContractRequest(contract))
			},
			"0x606f2453484f4Fa85b6E5FDB0E0bf777064bf9F3",
		},
		{
			"isContractNamer",
			"0x6f3ff7260000000000000000000000002222222222222222222222222222222222222222",
			"0x0000000000000000000000000000000000000000000000000000000000000001",
			func(a *ReverseRegistrarAdapter) (any, error) {
				return a.IsContractNamer(t.Context(), opts, NewNamerRequest(contract, namer))
			},
			"true",
		},
		{
			"callClaim",
			"0x21c0b3420000000000000000000000003333333333333333333333333333333333333333000000000000000000000000e99638b40e4fff0129d56f03b55b6bbc4bbe49b5",
			"0x6c565f5962910234e508cf7d919c839acda68c4f926654a88758125c33817e53",
			func(a *ReverseRegistrarAdapter) (any, error) {
				return a.CallClaim(t.Context(), opts, NewClaimRequest(contract, account, resolver))
			},
			"0x6c565f5962910234e508cf7d919c839acda68c4f926654a88758125c33817e53",
		},
		{
			"callClaimWithHCA",
			"0xc90695df0000000000000000000000003333333333333333333333333333333333333333000000000000000000000000e99638b40e4fff0129d56f03b55b6bbc4bbe49b5",
			"0x6c565f5962910234e508cf7d919c839acda68c4f926654a88758125c33817e53",
			func(a *ReverseRegistrarAdapter) (any, error) {
				return a.CallClaimWithHCA(t.Context(), opts, NewClaimRequest(contract, account, resolver))
			},
			"0x6c565f5962910234e508cf7d919c839acda68c4f926654a88758125c33817e53",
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

func TestEmbeddedERC165SharesTheRPCClient(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x56bce5e727faa9d237341bb5b9e8a03d5919779d")
	supportsData, err := erc165.EncodeSupportsInterface(IReverseRegistrarAdapterID)
	require.NoError(t, err)

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		call := e.Params.([]any)[0].(*rpc.CallArgs)
		require.Equal(t, contract.String(), call.To)
		require.Equal(t, encoding.Hex.EncodePrefixed(supportsData), call.Data)
		*e.Result.(*string) = "0x0000000000000000000000000000000000000000000000000000000000000001"
		return nil
	}).Once()

	var client IReverseRegistrarAdapter = New(c)
	supported, err := client.SupportsInterface(t.Context(), nil, erc165.NewSupportsInterfaceRequest(contract, IReverseRegistrarAdapterID))
	require.NoError(t, err)
	require.True(t, supported)
}

func TestReadsMapRevertToTypedErrors(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x56bce5e727faa9d237341bb5b9e8a03d5919779d")
	account := types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")

	for _, tc := range []struct {
		name string
		data string
		call func(a *ReverseRegistrarAdapter) error
		want error
	}{
		{
			"claim of a foreign account",
			`"0x0d1b7e4e0000000000000000000000002222222222222222222222222222222222222222"`,
			func(a *ReverseRegistrarAdapter) error {
				_, err := a.CallClaim(t.Context(), nil, NewClaimRequest(contract, account, account))
				return err
			},
			ErrUnauthorizedNamer,
		},
		{
			"claimWithHCA from an untrusted caller",
			`"0x8d8590480000000000000000000000002222222222222222222222222222222222222222"`,
			func(a *ReverseRegistrarAdapter) error {
				_, err := a.CallClaimWithHCA(t.Context(), nil, NewClaimRequest(contract, account, account))
				return err
			},
			ErrHCADeploymentNotTrusted,
		},
		{
			"claimWithHCA for another account",
			`"0xa8f2205f00000000000000000000000022222222222222222222222222222222222222220000000000000000000000003333333333333333333333333333333333333333"`,
			func(a *ReverseRegistrarAdapter) error {
				_, err := a.CallClaimWithHCA(t.Context(), nil, NewClaimRequest(contract, account, account))
				return err
			},
			ErrHCAOwnerMismatch,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).Return(fmt.Errorf("rpc: eth_call: %w", &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(tc.data)})).Once()

			err := tc.call(New(c))
			require.ErrorIs(t, err, tc.want)
			require.ErrorContains(t, err, "reverseregistraradapter: ")
		})
	}
}

func TestReadsRejectMalformedResult(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x56bce5e727faa9d237341bb5b9e8a03d5919779d")
	account := types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		*e.Result.(*string) = "0xff00"
		return nil
	}).Times(3)

	_, err := NewReverseRegistrarAdapterReader(c).ReverseRegistrar(t.Context(), nil, NewContractRequest(contract))
	require.ErrorContains(t, err, "reverseregistraradapter: decodeAddress: ")
	_, err = NewReverseRegistrarAdapterReader(c).IsContractNamer(t.Context(), nil, NewNamerRequest(contract, account))
	require.ErrorContains(t, err, "reverseregistraradapter: decodeIsContractNamer: ")
	_, err = NewReverseRegistrarAdapterReader(c).CallClaim(t.Context(), nil, NewClaimRequest(contract, account, account))
	require.ErrorContains(t, err, "reverseregistraradapter: decodeNode: ")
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
		{"reverseRegistrar", func() error {
			_, err := a.ReverseRegistrar(t.Context(), nil, nil)
			return err
		}, "reverseregistraradapter: reverseRegistrar: invalid request: request is nil"},
		{"standaloneHCAFactory", func() error {
			_, err := a.StandaloneHCAFactory(t.Context(), nil, &ContractRequest{})
			return err
		}, "reverseregistraradapter: standaloneHCAFactory: invalid request: contract is nil"},
		{"contractNamer", func() error {
			_, err := a.ContractNamer(t.Context(), nil, &ContractRequest{})
			return err
		}, "reverseregistraradapter: contractNamer: invalid request: contract is nil"},
		{"isContractNamer", func() error {
			_, err := a.IsContractNamer(t.Context(), nil, &NamerRequest{})
			return err
		}, "reverseregistraradapter: isContractNamer: invalid request: contract is nil"},
		{"callClaim", func() error {
			_, err := a.CallClaim(t.Context(), nil, &ClaimRequest{})
			return err
		}, "reverseregistraradapter: callClaim: invalid request: contract is nil"},
		{"callClaimWithHCA", func() error {
			_, err := a.CallClaimWithHCA(t.Context(), nil, &ClaimRequest{})
			return err
		}, "reverseregistraradapter: callClaimWithHCA: invalid request: contract is nil"},
		{"claim", func() error {
			signed, err := a.Claim(t.Context(), topts, &ClaimRequest{})
			require.Nil(t, signed)
			return err
		}, "reverseregistraradapter: claim: invalid request: contract is nil"},
		{"claimWithHCA", func() error {
			signed, err := a.ClaimWithHCA(t.Context(), topts, &ClaimRequest{})
			require.Nil(t, signed)
			return err
		}, "reverseregistraradapter: claimWithHCA: invalid request: contract is nil"},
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
	contract := types.MustNewAddressFromHex("0x56bce5e727faa9d237341bb5b9e8a03d5919779d")
	account := types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")
	resolver := types.MustNewAddressFromHex("0xE99638b40E4Fff0129D56f03b55b6bbC4BBE49b5")

	for _, tc := range []struct {
		name     string
		calldata string
		send     func(a *ReverseRegistrarAdapter, opts *bind.TransactOptions) (core.Transaction, error)
	}{
		{
			"claim",
			"0x21c0b3420000000000000000000000003333333333333333333333333333333333333333000000000000000000000000e99638b40e4fff0129d56f03b55b6bbc4bbe49b5",
			func(a *ReverseRegistrarAdapter, opts *bind.TransactOptions) (core.Transaction, error) {
				return a.Claim(t.Context(), opts, NewClaimRequest(contract, account, resolver))
			},
		},
		{
			"claimWithHCA",
			"0xc90695df0000000000000000000000003333333333333333333333333333333333333333000000000000000000000000e99638b40e4fff0129d56f03b55b6bbc4bbe49b5",
			func(a *ReverseRegistrarAdapter, opts *bind.TransactOptions) (core.Transaction, error) {
				return a.ClaimWithHCA(t.Context(), opts, NewClaimRequest(contract, account, resolver))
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
	contract := types.MustNewAddressFromHex("0x56bce5e727faa9d237341bb5b9e8a03d5919779d")
	account := types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")

	for _, tc := range []struct {
		name string
		data string
		send func(a *ReverseRegistrarAdapter, opts *bind.TransactOptions) (core.Transaction, error)
		want error
	}{
		{
			"claim of a foreign account",
			"0x0d1b7e4e0000000000000000000000002222222222222222222222222222222222222222",
			func(a *ReverseRegistrarAdapter, opts *bind.TransactOptions) (core.Transaction, error) {
				return a.Claim(t.Context(), opts, NewClaimRequest(contract, account, account))
			},
			ErrUnauthorizedNamer,
		},
		{
			"claimWithHCA from an EOA",
			"0x8d8590480000000000000000000000002222222222222222222222222222222222222222",
			func(a *ReverseRegistrarAdapter, opts *bind.TransactOptions) (core.Transaction, error) {
				return a.ClaimWithHCA(t.Context(), opts, NewClaimRequest(contract, account, account))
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
	ctx := context.WithValue(t.Context(), marker{}, "reverseregistraradapter")
	contract := types.MustNewAddressFromHex("0x56bce5e727faa9d237341bb5b9e8a03d5919779d")
	account := types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(got context.Context, e rpc.Element) error {
		require.Equal(t, "reverseregistraradapter", got.Value(marker{}))
		if e.Method == rpc.MethodETHSendRawTransaction {
			raw, err := encoding.Hex.Decode(e.Params.([]any)[0].(string))
			require.NoError(t, err)
			*e.Result.(*string) = core.Keccak256(raw).String()
			return nil
		}
		*e.Result.(*string) = "0x6c565f5962910234e508cf7d919c839acda68c4f926654a88758125c33817e53"
		return nil
	}).Twice()

	node, err := NewReverseRegistrarAdapterReader(c).CallClaim(ctx, nil, NewClaimRequest(contract, account, account))
	require.NoError(t, err)
	require.Equal(t, "0x6c565f5962910234e508cf7d919c839acda68c4f926654a88758125c33817e53", node.String())

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(11155111)).
		WithNonce(1).
		WithGasLimit(90_000).
		WithGasFeeCap(big.NewInt(2)).
		WithGasTipCap(big.NewInt(1))
	_, err = NewReverseRegistrarAdapterWriter(c).Claim(ctx, bind.NewTransactOptions(key, tmpl), NewClaimRequest(contract, account, account))
	require.NoError(t, err)
}

func TestWritesReturnSignedTxOnBroadcastFailure(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	contract := types.MustNewAddressFromHex("0x56bce5e727faa9d237341bb5b9e8a03d5919779d")
	account := types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")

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

	signed, err := NewReverseRegistrarAdapterWriter(c).Claim(t.Context(), bind.NewTransactOptions(key, tmpl), NewClaimRequest(contract, account, account))
	require.ErrorContains(t, err, "reverseregistraradapter: claim: ")
	require.ErrorContains(t, err, "nonce too low")
	require.NotErrorIs(t, err, ErrUnknown)
	require.NotErrorIs(t, err, bind.ErrInvalidRequest)
	require.NotNil(t, signed)
	require.Equal(t, uint64(9), signed.AddressNonce())
	signedHash, err := signed.Hash()
	require.NoError(t, err)
	require.True(t, signedHash.Equal(core.Keccak256(raw)))
}
