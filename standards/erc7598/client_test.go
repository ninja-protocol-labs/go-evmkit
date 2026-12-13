package erc7598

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
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc3009"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestTypehashGettersSendCallAndDecode(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x1c7d4b196cb0c7b01d743fbc6116a902379c7238")
	from := types.MustNewAddressFromHex("0x6667c8dc9fbfec411e7c1ee2b24de960149f930f")
	opts := bind.NewCallOptions().WithFrom(from).WithBlock("0x1b4")

	for _, tc := range []struct {
		name     string
		calldata []byte
		want     *types.Hash
		call     func(e *ERC7598) (*types.Hash, error)
	}{
		{
			"transfer",
			EncodeTransferWithAuthorizationTypehash(),
			erc3009.TransferWithAuthorizationTypehash,
			func(e *ERC7598) (*types.Hash, error) {
				return e.TransferWithAuthorizationTypehash(t.Context(), opts, NewTransferWithAuthorizationTypehashRequest(contract))
			},
		},
		{
			"receive",
			EncodeReceiveWithAuthorizationTypehash(),
			erc3009.ReceiveWithAuthorizationTypehash,
			func(e *ERC7598) (*types.Hash, error) {
				return e.ReceiveWithAuthorizationTypehash(t.Context(), opts, NewReceiveWithAuthorizationTypehashRequest(contract))
			},
		},
		{
			"cancel",
			EncodeCancelAuthorizationTypehash(),
			erc3009.CancelAuthorizationTypehash,
			func(e *ERC7598) (*types.Hash, error) {
				return e.CancelAuthorizationTypehash(t.Context(), opts, NewCancelAuthorizationTypehashRequest(contract))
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
				require.Equal(t, encoding.Hex.EncodePrefixed(tc.calldata), call.Data)
				require.Equal(t, "0x1b4", params[1])
				*e.Result.(*string) = tc.want.String()
				return nil
			}).Once()

			got, err := tc.call(New(c))
			require.NoError(t, err)
			require.True(t, got.Equal(tc.want))
		})
	}
}

func TestTypehashGettersRejectMalformedResultAndMapRevert(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x1c7d4b196cb0c7b01d743fbc6116a902379c7238")

	for _, result := range []string{"0x", "0xzz", "0x01", "not hex"} {
		t.Run(result, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				*e.Result.(*string) = result
				return nil
			}).Times(3)
			e := New(c)

			got, err := e.TransferWithAuthorizationTypehash(t.Context(), nil, NewTransferWithAuthorizationTypehashRequest(contract))
			require.ErrorContains(t, err, "erc7598: transferWithAuthorizationTypehash: ")
			require.Nil(t, got)
			got, err = e.ReceiveWithAuthorizationTypehash(t.Context(), nil, NewReceiveWithAuthorizationTypehashRequest(contract))
			require.ErrorContains(t, err, "erc7598: receiveWithAuthorizationTypehash: ")
			require.Nil(t, got)
			got, err = e.CancelAuthorizationTypehash(t.Context(), nil, NewCancelAuthorizationTypehashRequest(contract))
			require.ErrorContains(t, err, "erc7598: cancelAuthorizationTypehash: ")
			require.Nil(t, got)
		})
	}

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x"`)}).Once()
	got, err := New(c).CancelAuthorizationTypehash(t.Context(), nil, NewCancelAuthorizationTypehashRequest(contract))
	require.ErrorContains(t, err, "erc7598: cancelAuthorizationTypehash: ")
	var rpcErr *rpc.ResponseError
	require.ErrorAs(t, err, &rpcErr)
	require.Nil(t, got)
}

func TestClientMethodsRejectInvalidRequestWithoutRPC(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x1c7d4b196cb0c7b01d743fbc6116a902379c7238")
	nonce := types.MustNewHashFromHex("0x0102030405060708091011121314151617181920212223242526272829303132")
	e := New(mocks.NewClient(t))

	hash, err := e.TransferWithAuthorizationTypehash(t.Context(), nil, &TransferWithAuthorizationTypehashRequest{})
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.EqualError(t, err, "erc7598: transferWithAuthorizationTypehash: invalid request: contract is nil")
	require.Nil(t, hash)
	hash, err = e.ReceiveWithAuthorizationTypehash(t.Context(), nil, &ReceiveWithAuthorizationTypehashRequest{})
	require.EqualError(t, err, "erc7598: receiveWithAuthorizationTypehash: invalid request: contract is nil")
	require.Nil(t, hash)
	hash, err = e.CancelAuthorizationTypehash(t.Context(), nil, &CancelAuthorizationTypehashRequest{})
	require.EqualError(t, err, "erc7598: cancelAuthorizationTypehash: invalid request: contract is nil")
	require.Nil(t, hash)

	signed, txHash, err := e.TransferWithSignature(t.Context(), nil, NewTransferWithSignatureRequest(contract, nil, []byte{1}))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.EqualError(t, err, "erc7598: transferWithSignature: invalid request: authorization is nil")
	require.Nil(t, signed)
	require.Nil(t, txHash)

	signed, txHash, err = e.ReceiveWithSignature(t.Context(), nil, &ReceiveWithSignatureRequest{})
	require.EqualError(t, err, "erc7598: receiveWithSignature: invalid request: contract is nil")
	require.Nil(t, signed)
	require.Nil(t, txHash)

	signed, txHash, err = e.CancelWithSignature(t.Context(), nil, NewCancelWithSignatureRequest(contract, erc3009.NewCancelAuthorization(contract, nonce), nil))
	require.EqualError(t, err, "erc7598: cancelWithSignature: invalid request: signature is empty")
	require.Nil(t, signed)
	require.Nil(t, txHash)

	signed, txHash, err = e.TransferWithAuthorization(t.Context(), nil, &erc3009.TransferWithAuthorizationRequest{})
	require.EqualError(t, err, "erc7598: transferWithAuthorization: invalid request: contract is nil")
	require.Nil(t, signed)
	require.Nil(t, txHash)

	signed, txHash, err = e.ReceiveWithAuthorization(t.Context(), nil, &erc3009.ReceiveWithAuthorizationRequest{})
	require.EqualError(t, err, "erc7598: receiveWithAuthorization: invalid request: contract is nil")
	require.Nil(t, signed)
	require.Nil(t, txHash)

	signed, txHash, err = e.CancelAuthorization(t.Context(), nil, &erc3009.CancelAuthorizationRequest{})
	require.EqualError(t, err, "erc7598: cancelAuthorization: invalid request: contract is nil")
	require.Nil(t, signed)
	require.Nil(t, txHash)
}

func TestTransferWithSignatureRelaysEOASignature(t *testing.T) {
	authorizerKey, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
	require.NoError(t, err)
	relayerKey, err := types.NewPrivateKeyFromBig(big.NewInt(0xb0b))
	require.NoError(t, err)
	authorizer := core.PubkeyToAddress(authorizerKey.PublicKey())
	relayer := core.PubkeyToAddress(relayerKey.PublicKey())
	contract := types.MustNewAddressFromHex("0x1c7d4b196cb0c7b01d743fbc6116a902379c7238")
	to := types.MustNewAddressFromHex("0xba12222222228d8ba445958a75a0704d566bf2c8")
	nonce := types.MustNewHashFromHex("0x0102030405060708091011121314151617181920212223242526272829303132")
	domain := eip712.NewDomain("USDC", "2", big.NewInt(11155111), contract, nil)
	authorization := erc3009.NewTransferWithAuthorization(authorizer, to, big.NewInt(12345), big.NewInt(0), big.NewInt(1_900_000_000), nonce)
	sig, err := authorization.Sign(domain, authorizerKey)
	require.NoError(t, err)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(11155111)).
		WithNonce(4).
		WithGasLimit(120_000).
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

	signed, hash, err := New(c).TransferWithSignature(t.Context(), bind.NewTransactOptions(relayerKey, tmpl), NewTransferWithSignatureRequest(contract, authorization, sig.LegacyBytes()))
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
	require.Equal(t, "0xcf092995", encoding.Hex.EncodePrefixed(dyn.Data[:4]))

	vals, err := transferWithSignatureFn.DecodeCall(dyn.Data)
	require.NoError(t, err)
	packed := vals[6].([]byte)
	require.Len(t, packed, 65)
	require.Contains(t, []byte{27, 28}, packed[64])
	recovered, err := types.NewSignatureFromBytes(packed)
	require.NoError(t, err)
	digest, err := authorization.Hash(domain)
	require.NoError(t, err)
	pub, err := recovered.ECRecover(digest)
	require.NoError(t, err)
	require.True(t, core.PubkeyToAddress(pub).Equal(authorizer))
}

func TestReceiveWithSignatureSendsContractSignatureFromPayee(t *testing.T) {
	payeeKey, err := types.NewPrivateKeyFromBig(big.NewInt(0xb0b))
	require.NoError(t, err)
	payee := core.PubkeyToAddress(payeeKey.PublicKey())
	wallet := types.MustNewAddressFromHex("0x00000000000000000000000000000000000a11ce")
	contract := types.MustNewAddressFromHex("0x1c7d4b196cb0c7b01d743fbc6116a902379c7238")
	nonce := types.MustNewHashFromHex("0x0102030405060708091011121314151617181920212223242526272829303132")
	authorization := erc3009.NewReceiveWithAuthorization(wallet, payee, big.NewInt(77), big.NewInt(0), big.NewInt(1_900_000_000), nonce)
	signature := make([]byte, 200)
	for i := range signature {
		signature[i] = byte(i)
	}

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(1)).
		WithNonce(0).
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

	_, hash, err := New(c).ReceiveWithSignature(t.Context(), bind.NewTransactOptions(payeeKey, tmpl), NewReceiveWithSignatureRequest(contract, authorization, signature))
	require.NoError(t, err)
	require.True(t, hash.Equal(core.Keccak256(raw)))

	decoded, err := core.DecodeTransaction(raw)
	require.NoError(t, err)
	sender, err := decoded.Sender()
	require.NoError(t, err)
	require.True(t, sender.Equal(payee))
	want, err := EncodeReceiveWithSignature(authorization, signature)
	require.NoError(t, err)
	require.Equal(t, want, decoded.(*core.DynamicFeeTx).Data)
	vals, err := receiveWithSignatureFn.DecodeCall(decoded.(*core.DynamicFeeTx).Data)
	require.NoError(t, err)
	require.True(t, vals[0].(*types.Address).Equal(wallet))
	require.Equal(t, signature, vals[6])
}

func TestCancelWithSignatureRelaysSignedCancel(t *testing.T) {
	authorizerKey, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
	require.NoError(t, err)
	relayerKey, err := types.NewPrivateKeyFromBig(big.NewInt(0xb0b))
	require.NoError(t, err)
	authorizer := core.PubkeyToAddress(authorizerKey.PublicKey())
	contract := types.MustNewAddressFromHex("0x1c7d4b196cb0c7b01d743fbc6116a902379c7238")
	nonce := types.MustNewHashFromHex("0x0102030405060708091011121314151617181920212223242526272829303132")
	authorization := erc3009.NewCancelAuthorization(authorizer, nonce)
	sig, err := authorization.Sign(eip712.NewDomain("USDC", "2", big.NewInt(1), contract, nil), authorizerKey)
	require.NoError(t, err)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(1)).
		WithNonce(9).
		WithGasLimit(80_000).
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

	signed, _, err := New(c).CancelWithSignature(t.Context(), bind.NewTransactOptions(relayerKey, tmpl), NewCancelWithSignatureRequest(contract, authorization, sig.LegacyBytes()))
	require.NoError(t, err)
	require.Equal(t, uint64(9), signed.AddressNonce())

	decoded, err := core.DecodeTransaction(raw)
	require.NoError(t, err)
	require.Equal(t, "0xb7b72899", encoding.Hex.EncodePrefixed(decoded.(*core.DynamicFeeTx).Data[:4]))
	vals, err := cancelWithSignatureFn.DecodeCall(decoded.(*core.DynamicFeeTx).Data)
	require.NoError(t, err)
	require.True(t, vals[0].(*types.Address).Equal(authorizer))
	require.Equal(t, nonce.Bytes(), vals[1])
	require.Equal(t, sig.LegacyBytes(), vals[2])
}

func TestERC3009WritesKeepVRSCalldata(t *testing.T) {
	authorizerKey, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
	require.NoError(t, err)
	authorizer := core.PubkeyToAddress(authorizerKey.PublicKey())
	contract := types.MustNewAddressFromHex("0x1c7d4b196cb0c7b01d743fbc6116a902379c7238")
	nonce := types.MustNewHashFromHex("0x0102030405060708091011121314151617181920212223242526272829303132")
	domain := eip712.NewDomain("USDC", "2", big.NewInt(1), contract, nil)
	transfer := erc3009.NewTransferWithAuthorization(authorizer, contract, big.NewInt(1), big.NewInt(0), big.NewInt(1_900_000_000), nonce)
	transferSig, err := transfer.Sign(domain, authorizerKey)
	require.NoError(t, err)
	receive := erc3009.NewReceiveWithAuthorization(authorizer, authorizer, big.NewInt(1), big.NewInt(0), big.NewInt(1_900_000_000), nonce)
	receiveSig, err := receive.Sign(domain, authorizerKey)
	require.NoError(t, err)
	cancel := erc3009.NewCancelAuthorization(authorizer, nonce)
	cancelSig, err := cancel.Sign(domain, authorizerKey)
	require.NoError(t, err)
	wantTransfer, err := erc3009.EncodeTransferWithAuthorization(transfer, transferSig)
	require.NoError(t, err)
	wantReceive, err := erc3009.EncodeReceiveWithAuthorization(receive, receiveSig)
	require.NoError(t, err)
	wantCancel, err := erc3009.EncodeCancelAuthorization(cancel, cancelSig)
	require.NoError(t, err)

	var sent [][]byte
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		raw, err := encoding.Hex.Decode(e.Params.([]any)[0].(string))
		require.NoError(t, err)
		decoded, err := core.DecodeTransaction(raw)
		require.NoError(t, err)
		sent = append(sent, decoded.(*core.DynamicFeeTx).Data)
		*e.Result.(*string) = core.Keccak256(raw).String()
		return nil
	}).Times(3)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(1)).
		WithNonce(1).
		WithGasLimit(90_000).
		WithGasFeeCap(big.NewInt(30_000_000_000)).
		WithGasTipCap(big.NewInt(1_000_000_000))
	opts := bind.NewTransactOptions(authorizerKey, tmpl)
	e := New(c)

	_, _, err = e.TransferWithAuthorization(t.Context(), opts, erc3009.NewTransferWithAuthorizationRequest(contract, transfer, transferSig))
	require.NoError(t, err)
	_, _, err = e.ReceiveWithAuthorization(t.Context(), opts, erc3009.NewReceiveWithAuthorizationRequest(contract, receive, receiveSig))
	require.NoError(t, err)
	_, _, err = e.CancelAuthorization(t.Context(), opts, erc3009.NewCancelAuthorizationRequest(contract, cancel, cancelSig))
	require.NoError(t, err)
	require.Equal(t, [][]byte{wantTransfer, wantReceive, wantCancel}, sent)
}

func TestWritesMapFiatTokenRevertsToSentinels(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
	require.NoError(t, err)
	authorizer := core.PubkeyToAddress(key.PublicKey())
	contract := types.MustNewAddressFromHex("0x1c7d4b196cb0c7b01d743fbc6116a902379c7238")
	nonce := types.MustNewHashFromHex("0x0102030405060708091011121314151617181920212223242526272829303132")
	domain := eip712.NewDomain("USDC", "2", big.NewInt(1), contract, nil)
	transfer := erc3009.NewTransferWithAuthorization(authorizer, contract, big.NewInt(1), big.NewInt(0), big.NewInt(1), nonce)
	transferSig, err := transfer.Sign(domain, key)
	require.NoError(t, err)
	receive := erc3009.NewReceiveWithAuthorization(authorizer, authorizer, big.NewInt(1), big.NewInt(0), big.NewInt(1), nonce)
	receiveSig, err := receive.Sign(domain, key)
	require.NoError(t, err)
	cancel := erc3009.NewCancelAuthorization(authorizer, nonce)
	cancelSig, err := cancel.Sign(domain, key)
	require.NoError(t, err)
	errorFn := abi.NewFunction("Error", abi.NewTypes(abi.String), nil)

	for _, tc := range []struct {
		reason string
		want   error
	}{
		{"FiatTokenV2: invalid signature", erc3009.ErrInvalidSignature},
		{"ECRecover: invalid signature 's' value", erc3009.ErrInvalidSignature},
		{"FiatTokenV2: authorization is expired", erc3009.ErrInvalidAuthorizationTime},
		{"FiatTokenV2: authorization is used or canceled", erc3009.ErrUsedAuthorization},
		{"FiatTokenV2: caller must be the payee", erc20.ErrInvalidReceiver},
		{"ERC20: transfer amount exceeds balance", erc20.ErrInsufficientBalance},
		{"Pausable: paused", ErrPaused},
		{"Blacklistable: account is blacklisted", ErrBlacklisted},
		{"FiatToken: caller is not a minter", erc3009.ErrUnknown},
	} {
		t.Run(tc.reason, func(t *testing.T) {
			revert, err := errorFn.EncodeCall(tc.reason)
			require.NoError(t, err)

			for _, write := range []struct {
				prefix string
				send   func(e *ERC7598, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error)
			}{
				{
					"erc7598: transferWithSignature: ",
					func(e *ERC7598, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
						return e.TransferWithSignature(t.Context(), opts, NewTransferWithSignatureRequest(contract, transfer, transferSig.LegacyBytes()))
					},
				},
				{
					"erc7598: receiveWithSignature: ",
					func(e *ERC7598, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
						return e.ReceiveWithSignature(t.Context(), opts, NewReceiveWithSignatureRequest(contract, receive, receiveSig.LegacyBytes()))
					},
				},
				{
					"erc7598: cancelWithSignature: ",
					func(e *ERC7598, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
						return e.CancelWithSignature(t.Context(), opts, NewCancelWithSignatureRequest(contract, cancel, cancelSig.LegacyBytes()))
					},
				},
				{
					"erc7598: transferWithAuthorization: ",
					func(e *ERC7598, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
						return e.TransferWithAuthorization(t.Context(), opts, erc3009.NewTransferWithAuthorizationRequest(contract, transfer, transferSig))
					},
				},
				{
					"erc7598: receiveWithAuthorization: ",
					func(e *ERC7598, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
						return e.ReceiveWithAuthorization(t.Context(), opts, erc3009.NewReceiveWithAuthorizationRequest(contract, receive, receiveSig))
					},
				},
				{
					"erc7598: cancelAuthorization: ",
					func(e *ERC7598, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
						return e.CancelAuthorization(t.Context(), opts, erc3009.NewCancelAuthorizationRequest(contract, cancel, cancelSig))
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
					return fmt.Errorf("rpc: %s: %w", rpc.MethodETHEstimateGas, &rpc.ResponseError{Code: 3, Message: "execution reverted: " + tc.reason, Data: jsontext.Value(`"` + encoding.Hex.EncodePrefixed(revert) + `"`)})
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
	contract := types.MustNewAddressFromHex("0x1c7d4b196cb0c7b01d743fbc6116a902379c7238")
	nonce := types.MustNewHashFromHex("0x0102030405060708091011121314151617181920212223242526272829303132")
	transfer := erc3009.NewTransferWithAuthorization(authorizer, contract, big.NewInt(1), big.NewInt(0), big.NewInt(1), nonce)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(1)).
		WithNonce(11).
		WithGasLimit(90_000).
		WithGasFeeCap(big.NewInt(30_000_000_000)).
		WithGasTipCap(big.NewInt(1_000_000_000))

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{Code: -32000, Message: "nonce too low"}).Twice()

	signed, hash, err := New(c).TransferWithSignature(t.Context(), bind.NewTransactOptions(key, tmpl), NewTransferWithSignatureRequest(contract, transfer, []byte{0x01}))
	require.ErrorContains(t, err, "erc7598: transferWithSignature: ")
	require.ErrorContains(t, err, "nonce too low")
	require.NotErrorIs(t, err, erc3009.ErrUnknown)
	require.Nil(t, hash)
	require.NotNil(t, signed)
	require.Equal(t, uint64(11), signed.AddressNonce())
}

func TestCallsPropagateContext(t *testing.T) {
	type marker struct{}
	ctx := context.WithValue(t.Context(), marker{}, "erc7598")
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
	require.NoError(t, err)
	authorizer := core.PubkeyToAddress(key.PublicKey())
	contract := types.MustNewAddressFromHex("0x1c7d4b196cb0c7b01d743fbc6116a902379c7238")
	nonce := types.MustNewHashFromHex("0x0102030405060708091011121314151617181920212223242526272829303132")
	transfer := erc3009.NewTransferWithAuthorization(authorizer, contract, big.NewInt(1), big.NewInt(0), big.NewInt(1), nonce)
	receive := erc3009.NewReceiveWithAuthorization(authorizer, authorizer, big.NewInt(1), big.NewInt(0), big.NewInt(1), nonce)
	cancel := erc3009.NewCancelAuthorization(authorizer, nonce)

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(got context.Context, e rpc.Element) error {
		require.Equal(t, "erc7598", got.Value(marker{}))
		*e.Result.(*string) = "0x0000000000000000000000000000000000000000000000000000000000000001"
		return nil
	}).Times(6)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(1)).
		WithNonce(1).
		WithGasLimit(90_000).
		WithGasFeeCap(big.NewInt(30_000_000_000)).
		WithGasTipCap(big.NewInt(1_000_000_000))
	opts := bind.NewTransactOptions(key, tmpl)
	e := New(c)

	_, err = e.TransferWithAuthorizationTypehash(ctx, nil, NewTransferWithAuthorizationTypehashRequest(contract))
	require.NoError(t, err)
	_, err = e.ReceiveWithAuthorizationTypehash(ctx, nil, NewReceiveWithAuthorizationTypehashRequest(contract))
	require.NoError(t, err)
	_, err = e.CancelAuthorizationTypehash(ctx, nil, NewCancelAuthorizationTypehashRequest(contract))
	require.NoError(t, err)
	_, _, _ = e.TransferWithSignature(ctx, opts, NewTransferWithSignatureRequest(contract, transfer, []byte{0x01}))
	_, _, _ = e.ReceiveWithSignature(ctx, opts, NewReceiveWithSignatureRequest(contract, receive, []byte{0x01}))
	_, _, _ = e.CancelWithSignature(ctx, opts, NewCancelWithSignatureRequest(contract, cancel, []byte{0x01}))
}

func TestERC3009MethodsArePromoted(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x1c7d4b196cb0c7b01d743fbc6116a902379c7238")
	authorizer := types.MustNewAddressFromHex("0x6667c8dc9fbfec411e7c1ee2b24de960149f930f")
	nonce := types.MustNewHashFromHex("0x0102030405060708091011121314151617181920212223242526272829303132")
	stateData, err := erc3009.EncodeAuthorizationState(authorizer, nonce)
	require.NoError(t, err)
	balanceOfData, err := erc20.EncodeBalanceOf(authorizer)
	require.NoError(t, err)

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		call := e.Params.([]any)[0].(*rpc.CallArgs)
		require.Equal(t, contract.String(), call.To)
		require.Equal(t, encoding.Hex.EncodePrefixed(stateData), call.Data)
		*e.Result.(*string) = "0x0000000000000000000000000000000000000000000000000000000000000001"
		return nil
	}).Once()
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		call := e.Params.([]any)[0].(*rpc.CallArgs)
		require.Equal(t, encoding.Hex.EncodePrefixed(balanceOfData), call.Data)
		*e.Result.(*string) = "0x000000000000000000000000000000000000000000000000000000000000002a"
		return nil
	}).Once()

	var client IERC7598 = New(c)
	used, err := client.AuthorizationState(t.Context(), nil, erc3009.NewAuthorizationStateRequest(contract, authorizer, nonce))
	require.NoError(t, err)
	require.True(t, used)
	balance, err := client.BalanceOf(t.Context(), nil, erc20.NewBalanceOfRequest(contract, authorizer))
	require.NoError(t, err)
	require.Equal(t, "42", balance.String())
}
