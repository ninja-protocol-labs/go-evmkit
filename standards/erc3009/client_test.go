package erc3009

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
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/rpc/mocks"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip712"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc5267"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestAuthorizationStateSendsCallAndDecodes(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x833589fcd6edb6e08f4c7c32d4f71b54bda02913")
	authorizer := types.MustNewAddressFromHex("0x6667c8dc9fbfec411e7c1ee2b24de960149f930f")
	nonce := types.MustNewHashFromHex("0x0102030405060708091011121314151617181920212223242526272829303132")
	opts := bind.NewCallOptions().WithFrom(authorizer).WithBlock("0x1b4")
	calldata, err := EncodeAuthorizationState(authorizer, nonce)
	require.NoError(t, err)

	for _, tc := range []struct {
		result string
		want   bool
	}{
		{"0x0000000000000000000000000000000000000000000000000000000000000000", false},
		{"0x0000000000000000000000000000000000000000000000000000000000000001", true},
	} {
		t.Run(tc.result, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				require.Equal(t, rpc.MethodETHCall, e.Method)
				params, ok := e.Params.([]any)
				require.True(t, ok)
				require.Len(t, params, 2)
				call, ok := params[0].(*rpc.CallArgs)
				require.True(t, ok)
				require.Equal(t, contract.String(), call.To)
				require.Equal(t, authorizer.String(), call.From)
				require.Equal(t, encoding.Hex.EncodePrefixed(calldata), call.Data)
				require.Equal(t, "0x1b4", params[1])
				*e.Result.(*string) = tc.result
				return nil
			}).Once()

			got, err := New(c).AuthorizationState(t.Context(), opts, NewAuthorizationStateRequest(contract, authorizer, nonce))
			require.NoError(t, err)
			require.Equal(t, tc.want, got)
		})
	}
}

func TestAuthorizationStateRejectsMalformedResult(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x833589fcd6edb6e08f4c7c32d4f71b54bda02913")
	authorizer := types.MustNewAddressFromHex("0x6667c8dc9fbfec411e7c1ee2b24de960149f930f")
	nonce := types.MustNewHashFromHex("0x0102030405060708091011121314151617181920212223242526272829303132")

	for _, result := range []string{"0x", "0xzz", "0x01", "not hex", "0x0000000000000000000000000000000000000000000000000000000000000002"} {
		t.Run(result, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				*e.Result.(*string) = result
				return nil
			}).Once()

			got, err := New(c).AuthorizationState(t.Context(), nil, NewAuthorizationStateRequest(contract, authorizer, nonce))
			require.ErrorContains(t, err, "erc3009: authorizationState: ")
			require.False(t, got)
		})
	}
}

func TestAuthorizationStateMapsCallRevert(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x833589fcd6edb6e08f4c7c32d4f71b54bda02913")
	authorizer := types.MustNewAddressFromHex("0x6667c8dc9fbfec411e7c1ee2b24de960149f930f")
	nonce := types.MustNewHashFromHex("0x0102030405060708091011121314151617181920212223242526272829303132")

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0xdeadbeef"`)}).Once()

	got, err := New(c).AuthorizationState(t.Context(), nil, NewAuthorizationStateRequest(contract, authorizer, nonce))
	require.ErrorIs(t, err, ErrUnknown)
	require.ErrorContains(t, err, "erc3009: authorizationState: ")
	require.False(t, got)
}

func TestClientMethodsRejectInvalidRequestWithoutRPC(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x833589fcd6edb6e08f4c7c32d4f71b54bda02913")
	e := New(mocks.NewClient(t))

	used, err := e.AuthorizationState(t.Context(), nil, &AuthorizationStateRequest{})
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.EqualError(t, err, "erc3009: authorizationState: invalid request: contract is nil")
	require.False(t, used)

	signed, hash, err := e.TransferWithAuthorization(t.Context(), nil, NewTransferWithAuthorizationRequest(contract, nil, nil))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.EqualError(t, err, "erc3009: transferWithAuthorization: invalid request: authorization is nil")
	require.Nil(t, signed)
	require.Nil(t, hash)

	signed, hash, err = e.ReceiveWithAuthorization(t.Context(), nil, &ReceiveWithAuthorizationRequest{})
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.EqualError(t, err, "erc3009: receiveWithAuthorization: invalid request: contract is nil")
	require.Nil(t, signed)
	require.Nil(t, hash)

	signed, hash, err = e.CancelAuthorization(t.Context(), nil, NewCancelAuthorizationRequest(contract, NewCancelAuthorization(contract, types.NewHashFromBytes([]byte{1})), nil))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.EqualError(t, err, "erc3009: cancelAuthorization: invalid request: signature is nil or empty")
	require.Nil(t, signed)
	require.Nil(t, hash)
}

func TestTransferWithAuthorizationRelaysFromAnotherSender(t *testing.T) {
	authorizerKey, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
	require.NoError(t, err)
	relayerKey, err := types.NewPrivateKeyFromBig(big.NewInt(0xb0b))
	require.NoError(t, err)
	authorizer := core.PubkeyToAddress(authorizerKey.PublicKey())
	relayer := core.PubkeyToAddress(relayerKey.PublicKey())
	contract := types.MustNewAddressFromHex("0x833589fcd6edb6e08f4c7c32d4f71b54bda02913")
	to := types.MustNewAddressFromHex("0xba12222222228d8ba445958a75a0704d566bf2c8")
	nonce := types.MustNewHashFromHex("0x0102030405060708091011121314151617181920212223242526272829303132")
	domain := eip712.NewDomain("USD Coin", "2", big.NewInt(1), contract, nil)
	authorization := NewTransferWithAuthorization(authorizer, to, big.NewInt(12345), big.NewInt(0), big.NewInt(1_900_000_000), nonce)
	sig, err := authorization.Sign(domain, authorizerKey)
	require.NoError(t, err)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(1)).
		WithNonce(4).
		WithGasLimit(90_000).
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

	signed, hash, err := New(c).TransferWithAuthorization(t.Context(), bind.NewTransactOptions(relayerKey, tmpl), NewTransferWithAuthorizationRequest(contract, authorization, sig))
	require.NoError(t, err)
	require.True(t, hash.Equal(core.Keccak256(raw)))
	require.Equal(t, uint64(4), signed.AddressNonce())

	decoded, err := core.DecodeTransaction(raw)
	require.NoError(t, err)
	dyn, ok := decoded.(*core.DynamicFeeTx)
	require.True(t, ok)
	require.True(t, dyn.To.Equal(contract))
	require.Zero(t, dyn.Value.Sign())
	sender, err := decoded.Sender()
	require.NoError(t, err)
	require.True(t, sender.Equal(relayer))
	require.False(t, sender.Equal(authorizer))

	want, err := EncodeTransferWithAuthorization(authorization, sig)
	require.NoError(t, err)
	require.Equal(t, want, dyn.Data)

	vals, err := transferWithAuthorizationFn.DecodeCall(dyn.Data)
	require.NoError(t, err)
	digest, err := authorization.Hash(domain)
	require.NoError(t, err)
	recoveredSig, err := types.NewSignatureFromBytes(append(append(append([]byte{}, vals[7].([]byte)...), vals[8].([]byte)...), vals[6].(uint8)-27))
	require.NoError(t, err)
	pub, err := recoveredSig.ECRecover(digest)
	require.NoError(t, err)
	require.True(t, core.PubkeyToAddress(pub).Equal(authorizer))
}

func TestReceiveWithAuthorizationSendsFromPayee(t *testing.T) {
	authorizerKey, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
	require.NoError(t, err)
	payeeKey, err := types.NewPrivateKeyFromBig(big.NewInt(0xb0b))
	require.NoError(t, err)
	authorizer := core.PubkeyToAddress(authorizerKey.PublicKey())
	payee := core.PubkeyToAddress(payeeKey.PublicKey())
	contract := types.MustNewAddressFromHex("0x833589fcd6edb6e08f4c7c32d4f71b54bda02913")
	nonce := types.MustNewHashFromHex("0x0102030405060708091011121314151617181920212223242526272829303132")
	authorization := NewReceiveWithAuthorization(authorizer, payee, big.NewInt(77), big.NewInt(0), big.NewInt(1_900_000_000), nonce)
	sig, err := authorization.Sign(eip712.NewDomain("Token", "1", big.NewInt(1), contract, nil), authorizerKey)
	require.NoError(t, err)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(1)).
		WithNonce(0).
		WithGasLimit(90_000).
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

	_, hash, err := New(c).ReceiveWithAuthorization(t.Context(), bind.NewTransactOptions(payeeKey, tmpl), NewReceiveWithAuthorizationRequest(contract, authorization, sig))
	require.NoError(t, err)
	require.True(t, hash.Equal(core.Keccak256(raw)))

	decoded, err := core.DecodeTransaction(raw)
	require.NoError(t, err)
	sender, err := decoded.Sender()
	require.NoError(t, err)
	require.True(t, sender.Equal(payee))
	want, err := EncodeReceiveWithAuthorization(authorization, sig)
	require.NoError(t, err)
	require.Equal(t, want, decoded.(*core.DynamicFeeTx).Data)
	require.Equal(t, "0xef55bec6", encoding.Hex.EncodePrefixed(decoded.(*core.DynamicFeeTx).Data[:4]))
}

func TestCancelAuthorizationRelaysSignedCancel(t *testing.T) {
	authorizerKey, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
	require.NoError(t, err)
	relayerKey, err := types.NewPrivateKeyFromBig(big.NewInt(0xb0b))
	require.NoError(t, err)
	authorizer := core.PubkeyToAddress(authorizerKey.PublicKey())
	contract := types.MustNewAddressFromHex("0x833589fcd6edb6e08f4c7c32d4f71b54bda02913")
	nonce := types.MustNewHashFromHex("0x0102030405060708091011121314151617181920212223242526272829303132")
	authorization := NewCancelAuthorization(authorizer, nonce)
	sig, err := authorization.Sign(eip712.NewDomain("Token", "1", big.NewInt(1), contract, nil), authorizerKey)
	require.NoError(t, err)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(1)).
		WithNonce(9).
		WithGasLimit(60_000).
		WithGasFeeCap(big.NewInt(30_000_000_000)).
		WithGasTipCap(big.NewInt(1_000_000_000))

	var raw []byte
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		raw, err = encoding.Hex.Decode(e.Params.([]any)[0].(string))
		require.NoError(t, err)
		*e.Result.(*string) = core.Keccak256(raw).String()
		return nil
	}).Once()

	signed, _, err := New(c).CancelAuthorization(t.Context(), bind.NewTransactOptions(relayerKey, tmpl), NewCancelAuthorizationRequest(contract, authorization, sig))
	require.NoError(t, err)
	require.Equal(t, uint64(9), signed.AddressNonce())

	decoded, err := core.DecodeTransaction(raw)
	require.NoError(t, err)
	vals, err := cancelAuthorizationFn.DecodeCall(decoded.(*core.DynamicFeeTx).Data)
	require.NoError(t, err)
	require.True(t, vals[0].(*types.Address).Equal(authorizer))
	require.Equal(t, nonce.Bytes(), vals[1])
}

func TestWritesMapEstimateRevertToSentinel(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
	require.NoError(t, err)
	authorizer := core.PubkeyToAddress(key.PublicKey())
	contract := types.MustNewAddressFromHex("0x833589fcd6edb6e08f4c7c32d4f71b54bda02913")
	nonce := types.MustNewHashFromHex("0x0102030405060708091011121314151617181920212223242526272829303132")
	domain := eip712.NewDomain("Token", "1", big.NewInt(1), contract, nil)
	transfer := NewTransferWithAuthorization(authorizer, contract, big.NewInt(1), big.NewInt(0), big.NewInt(1), nonce)
	transferSig, err := transfer.Sign(domain, key)
	require.NoError(t, err)
	receive := NewReceiveWithAuthorization(authorizer, authorizer, big.NewInt(1), big.NewInt(0), big.NewInt(1), nonce)
	receiveSig, err := receive.Sign(domain, key)
	require.NoError(t, err)
	cancel := NewCancelAuthorization(authorizer, nonce)
	cancelSig, err := cancel.Sign(domain, key)
	require.NoError(t, err)

	timeArgs, err := abi.Pack(errInvalidAuthorizationTime.Inputs, big.NewInt(0), big.NewInt(1))
	require.NoError(t, err)
	usedArgs, err := abi.Pack(errUsedAuthorization.Inputs, authorizer, nonce.Bytes())
	require.NoError(t, err)
	receiverArgs, err := abi.Pack(abi.NewTypes(abi.Address), authorizer)
	require.NoError(t, err)
	invalidSel := errInvalidSignature.Selector()
	timeSel := errInvalidAuthorizationTime.Selector()
	usedSel := errUsedAuthorization.Selector()
	receiverSel := abi.NewError("ERC20InvalidReceiver", abi.NewTypes(abi.Address)).Selector()

	for _, tc := range []struct {
		name   string
		revert []byte
		want   error
	}{
		{"invalid signature", invalidSel[:], ErrInvalidSignature},
		{"invalid time", append(append([]byte{}, timeSel[:]...), timeArgs...), ErrInvalidAuthorizationTime},
		{"used", append(append([]byte{}, usedSel[:]...), usedArgs...), ErrUsedAuthorization},
		{"caller is not payee", append(append([]byte{}, receiverSel[:]...), receiverArgs...), erc20.ErrInvalidReceiver},
		{"unknown", []byte{0xde, 0xad, 0xbe, 0xef}, ErrUnknown},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, write := range []struct {
				prefix string
				send   func(e *ERC3009, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error)
			}{
				{
					"erc3009: transferWithAuthorization: ",
					func(e *ERC3009, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
						return e.TransferWithAuthorization(t.Context(), opts, NewTransferWithAuthorizationRequest(contract, transfer, transferSig))
					},
				},
				{
					"erc3009: receiveWithAuthorization: ",
					func(e *ERC3009, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
						return e.ReceiveWithAuthorization(t.Context(), opts, NewReceiveWithAuthorizationRequest(contract, receive, receiveSig))
					},
				},
				{
					"erc3009: cancelAuthorization: ",
					func(e *ERC3009, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
						return e.CancelAuthorization(t.Context(), opts, NewCancelAuthorizationRequest(contract, cancel, cancelSig))
					},
				},
			} {
				tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
					WithChainID(big.NewInt(1)).
					WithNonce(4).
					WithGasFeeCap(big.NewInt(30_000_000_000)).
					WithGasTipCap(big.NewInt(1_000_000_000))

				c := mocks.NewClient(t)
				c.EXPECT().Batch(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, elems rpc.Elements) error {
					require.Equal(t, 1, elems.Len())
					require.Equal(t, rpc.MethodETHEstimateGas, elems.GetMethod(0))
					return fmt.Errorf("rpc: %s: %w", rpc.MethodETHEstimateGas, &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"` + encoding.Hex.EncodePrefixed(tc.revert) + `"`)})
				}).Once()

				signed, hash, err := write.send(New(c), bind.NewTransactOptions(key, tmpl))
				require.ErrorIs(t, err, tc.want, write.prefix)
				require.ErrorContains(t, err, write.prefix)
				var rpcErr *rpc.ResponseError
				require.ErrorAs(t, err, &rpcErr)
				require.Nil(t, signed)
				require.Nil(t, hash)
			}
		})
	}
}

func TestWritesReturnSignedTxOnBroadcastFailure(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
	require.NoError(t, err)
	authorizer := core.PubkeyToAddress(key.PublicKey())
	contract := types.MustNewAddressFromHex("0x833589fcd6edb6e08f4c7c32d4f71b54bda02913")
	nonce := types.MustNewHashFromHex("0x0102030405060708091011121314151617181920212223242526272829303132")
	transfer := NewTransferWithAuthorization(authorizer, contract, big.NewInt(1), big.NewInt(0), big.NewInt(1), nonce)
	sig, err := transfer.Sign(eip712.NewDomain("Token", "1", big.NewInt(1), contract, nil), key)
	require.NoError(t, err)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(1)).
		WithNonce(11).
		WithGasLimit(90_000).
		WithGasFeeCap(big.NewInt(30_000_000_000)).
		WithGasTipCap(big.NewInt(1_000_000_000))

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{Code: -32000, Message: "nonce too low"}).Twice()

	signed, hash, err := New(c).TransferWithAuthorization(t.Context(), bind.NewTransactOptions(key, tmpl), NewTransferWithAuthorizationRequest(contract, transfer, sig))
	require.ErrorContains(t, err, "erc3009: transferWithAuthorization: ")
	require.ErrorContains(t, err, "nonce too low")
	require.NotErrorIs(t, err, ErrUnknown)
	require.Nil(t, hash)
	require.NotNil(t, signed)
	require.Equal(t, uint64(11), signed.AddressNonce())
}

func TestCallsPropagateContext(t *testing.T) {
	type marker struct{}
	ctx := context.WithValue(t.Context(), marker{}, "erc3009")
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
	require.NoError(t, err)
	authorizer := core.PubkeyToAddress(key.PublicKey())
	contract := types.MustNewAddressFromHex("0x833589fcd6edb6e08f4c7c32d4f71b54bda02913")
	nonce := types.MustNewHashFromHex("0x0102030405060708091011121314151617181920212223242526272829303132")
	domain := eip712.NewDomain("Token", "1", big.NewInt(1), contract, nil)
	transfer := NewTransferWithAuthorization(authorizer, contract, big.NewInt(1), big.NewInt(0), big.NewInt(1), nonce)
	transferSig, err := transfer.Sign(domain, key)
	require.NoError(t, err)
	receive := NewReceiveWithAuthorization(authorizer, authorizer, big.NewInt(1), big.NewInt(0), big.NewInt(1), nonce)
	receiveSig, err := receive.Sign(domain, key)
	require.NoError(t, err)
	cancel := NewCancelAuthorization(authorizer, nonce)
	cancelSig, err := cancel.Sign(domain, key)
	require.NoError(t, err)

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(got context.Context, e rpc.Element) error {
		require.Equal(t, "erc3009", got.Value(marker{}))
		*e.Result.(*string) = "0x0000000000000000000000000000000000000000000000000000000000000001"
		return nil
	}).Times(4)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(1)).
		WithNonce(1).
		WithGasLimit(90_000).
		WithGasFeeCap(big.NewInt(30_000_000_000)).
		WithGasTipCap(big.NewInt(1_000_000_000))
	opts := bind.NewTransactOptions(key, tmpl)
	e := New(c)

	_, err = e.AuthorizationState(ctx, nil, NewAuthorizationStateRequest(contract, authorizer, nonce))
	require.NoError(t, err)
	_, _, _ = e.TransferWithAuthorization(ctx, opts, NewTransferWithAuthorizationRequest(contract, transfer, transferSig))
	_, _, _ = e.ReceiveWithAuthorization(ctx, opts, NewReceiveWithAuthorizationRequest(contract, receive, receiveSig))
	_, _, _ = e.CancelAuthorization(ctx, opts, NewCancelAuthorizationRequest(contract, cancel, cancelSig))
}

func TestERC20AndERC5267MethodsArePromoted(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x833589fcd6edb6e08f4c7c32d4f71b54bda02913")
	owner := types.MustNewAddressFromHex("0x6667c8dc9fbfec411e7c1ee2b24de960149f930f")
	balanceOfData, err := erc20.EncodeBalanceOf(owner)
	require.NoError(t, err)
	balanceWord, err := abi.Pack(abi.NewTypes(abi.Uint256), big.NewInt(42))
	require.NoError(t, err)
	domainWord, err := abi.Pack(abi.NewTypes(abi.Bytes1, abi.String, abi.String, abi.Uint256, abi.Address, abi.Bytes32, abi.Slice(abi.Uint256)), []byte{0x0f}, "USD Coin", "2", big.NewInt(8453), contract, make([]byte, 32), []*big.Int{})
	require.NoError(t, err)

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		call := e.Params.([]any)[0].(*rpc.CallArgs)
		require.Equal(t, contract.String(), call.To)
		require.Equal(t, encoding.Hex.EncodePrefixed(balanceOfData), call.Data)
		*e.Result.(*string) = encoding.Hex.EncodePrefixed(balanceWord)
		return nil
	}).Once()
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		call := e.Params.([]any)[0].(*rpc.CallArgs)
		require.Equal(t, contract.String(), call.To)
		require.Equal(t, encoding.Hex.EncodePrefixed(erc5267.EncodeEIP712Domain()), call.Data)
		*e.Result.(*string) = encoding.Hex.EncodePrefixed(domainWord)
		return nil
	}).Once()

	var client IERC3009 = New(c)
	balance, err := client.BalanceOf(t.Context(), nil, erc20.NewBalanceOfRequest(contract, owner))
	require.NoError(t, err)
	require.Equal(t, "42", balance.String())

	reported, err := client.EIP712Domain(t.Context(), nil, erc5267.NewEIP712DomainRequest(contract))
	require.NoError(t, err)
	domain, err := reported.Domain()
	require.NoError(t, err)
	require.Equal(t, "USD Coin", domain.Name)
	require.Equal(t, "2", domain.Version)
	require.Zero(t, big.NewInt(8453).Cmp(domain.ChainID))
	require.True(t, contract.Equal(domain.VerifyingContract))
}
