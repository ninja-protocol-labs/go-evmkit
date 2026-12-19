package erc2771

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
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip712"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc5267"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestReadsSendCallAndDecode(t *testing.T) {
	forwarder := types.MustNewAddressFromHex("0x5555555555555555555555555555555555555555")
	recipient := types.MustNewAddressFromHex("0x4444444444444444444444444444444444444444")
	owner := types.MustNewAddressFromHex("0xF17B5CD0b0A4a929fE5f70Bf422A5f975A189554")
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
	require.NoError(t, err)
	request := NewForwardRequest(core.PubkeyToAddress(key.PublicKey()), recipient, big.NewInt(0), big.NewInt(50000), big.NewInt(0), 1767225600, []byte{1})
	sig, err := request.Sign(eip712.NewDomain("evmkit forwarder", "1", big.NewInt(1), forwarder, nil), key)
	require.NoError(t, err)
	opts := bind.NewCallOptions().WithFrom(owner).WithBlock("0x1b4")

	isTrustedCall, err := EncodeIsTrustedForwarder(forwarder)
	require.NoError(t, err)
	noncesCall, err := EncodeNonces(owner)
	require.NoError(t, err)
	verifyCall, err := EncodeVerify(NewForwardRequestData(request, sig))
	require.NoError(t, err)

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		require.Equal(t, rpc.MethodETHCall, e.Method)
		params := e.Params.([]any)
		call := params[0].(*rpc.CallArgs)
		require.Equal(t, recipient.String(), call.To)
		require.Equal(t, owner.String(), call.From)
		require.Equal(t, encoding.Hex.EncodePrefixed(isTrustedCall), call.Data)
		require.Empty(t, call.Value)
		require.Equal(t, "0x1b4", params[1])
		*e.Result.(*string) = "0x0000000000000000000000000000000000000000000000000000000000000001"
		return nil
	}).Once()
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		require.Equal(t, rpc.MethodETHCall, e.Method)
		params := e.Params.([]any)
		call := params[0].(*rpc.CallArgs)
		require.Equal(t, recipient.String(), call.To)
		require.Equal(t, owner.String(), call.From)
		require.Equal(t, encoding.Hex.EncodePrefixed(EncodeTrustedForwarder()), call.Data)
		require.Empty(t, call.Value)
		require.Equal(t, "0x1b4", params[1])
		*e.Result.(*string) = "0x0000000000000000000000005555555555555555555555555555555555555555"
		return nil
	}).Once()
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		require.Equal(t, rpc.MethodETHCall, e.Method)
		params := e.Params.([]any)
		call := params[0].(*rpc.CallArgs)
		require.Equal(t, forwarder.String(), call.To)
		require.Equal(t, owner.String(), call.From)
		require.Equal(t, encoding.Hex.EncodePrefixed(noncesCall), call.Data)
		require.Empty(t, call.Value)
		require.Equal(t, "0x1b4", params[1])
		*e.Result.(*string) = "0x0000000000000000000000000000000000000000000000000000000000000007"
		return nil
	}).Once()
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		require.Equal(t, rpc.MethodETHCall, e.Method)
		params := e.Params.([]any)
		call := params[0].(*rpc.CallArgs)
		require.Equal(t, forwarder.String(), call.To)
		require.Equal(t, owner.String(), call.From)
		require.Equal(t, encoding.Hex.EncodePrefixed(verifyCall), call.Data)
		require.Empty(t, call.Value)
		require.Equal(t, "0x1b4", params[1])
		*e.Result.(*string) = "0x0000000000000000000000000000000000000000000000000000000000000000"
		return nil
	}).Once()
	client := NewERC2771Reader(c)

	trusted, err := client.IsTrustedForwarder(t.Context(), opts, NewIsTrustedForwarderRequest(recipient, forwarder))
	require.NoError(t, err)
	require.True(t, trusted)
	got, err := client.TrustedForwarder(t.Context(), opts, NewContractRequest(recipient))
	require.NoError(t, err)
	require.True(t, got.Equal(forwarder))
	nonce, err := client.Nonces(t.Context(), opts, NewNoncesRequest(forwarder, owner))
	require.NoError(t, err)
	require.Equal(t, int64(7), nonce.Int64())
	valid, err := client.Verify(t.Context(), opts, NewVerifyRequest(forwarder, NewForwardRequestData(request, sig)))
	require.NoError(t, err)
	require.False(t, valid)
}

func TestReadsRejectMalformedResults(t *testing.T) {
	forwarder := types.MustNewAddressFromHex("0x5555555555555555555555555555555555555555")
	owner := types.MustNewAddressFromHex("0xF17B5CD0b0A4a929fE5f70Bf422A5f975A189554")
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
	require.NoError(t, err)
	request := NewForwardRequest(owner, forwarder, big.NewInt(0), big.NewInt(1), big.NewInt(0), 1, nil)
	sig, err := request.Sign(eip712.NewDomain("f", "1", big.NewInt(1), forwarder, nil), key)
	require.NoError(t, err)

	for _, result := range []string{"0x", "0xzz", "0x01", "not hex", "0x0000000000000000000000000000000000000000000000000000000000000002"} {
		t.Run(result, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				*e.Result.(*string) = result
				return nil
			}).Times(3)
			client := NewERC2771Reader(c)

			trusted, err := client.IsTrustedForwarder(t.Context(), nil, NewIsTrustedForwarderRequest(forwarder, owner))
			require.ErrorContains(t, err, "erc2771: isTrustedForwarder: ")
			require.False(t, trusted)
			valid, err := client.Verify(t.Context(), nil, NewVerifyRequest(forwarder, NewForwardRequestData(request, sig)))
			require.ErrorContains(t, err, "erc2771: verify: ")
			require.False(t, valid)
			got, err := client.TrustedForwarder(t.Context(), nil, NewContractRequest(forwarder))
			if result == "0x0000000000000000000000000000000000000000000000000000000000000002" {
				require.NoError(t, err)
				require.Equal(t, "0x0000000000000000000000000000000000000002", got.String())
				return
			}
			require.ErrorContains(t, err, "erc2771: trustedForwarder: ")
			require.Nil(t, got)
		})
	}

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		*e.Result.(*string) = "0x"
		return nil
	}).Once()
	nonce, err := NewERC2771Reader(c).Nonces(t.Context(), nil, NewNoncesRequest(forwarder, owner))
	require.ErrorContains(t, err, "erc2771: nonces: ")
	require.Nil(t, nonce)
}

func TestCallExecuteSetsValueAndMapsRevert(t *testing.T) {
	forwarder := types.MustNewAddressFromHex("0x5555555555555555555555555555555555555555")
	recipient := types.MustNewAddressFromHex("0x4444444444444444444444444444444444444444")
	relayer := types.MustNewAddressFromHex("0x6666666666666666666666666666666666666666")
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
	require.NoError(t, err)
	from := core.PubkeyToAddress(key.PublicKey())
	domain := eip712.NewDomain("evmkit forwarder", "1", big.NewInt(1), forwarder, nil)
	first := NewForwardRequest(from, recipient, big.NewInt(11), big.NewInt(50000), big.NewInt(0), 1767225600, []byte{1})
	firstSig, err := first.Sign(domain, key)
	require.NoError(t, err)
	second := NewForwardRequest(from, recipient, big.NewInt(31), big.NewInt(50000), big.NewInt(1), 1767225600, []byte{2})
	secondSig, err := second.Sign(domain, key)
	require.NoError(t, err)
	single := NewExecuteRequest(forwarder, NewForwardRequestData(first, firstSig))
	batch := NewExecuteBatchRequest(forwarder, []ForwardRequestData{*NewForwardRequestData(first, firstSig), *NewForwardRequestData(second, secondSig)}, relayer)
	executeCall, err := EncodeExecute(single.Request)
	require.NoError(t, err)
	batchCall, err := EncodeExecuteBatch(batch.Requests, batch.RefundReceiver)
	require.NoError(t, err)

	c := mocks.NewClient(t)
	for _, want := range []struct {
		data  []byte
		value string
	}{{executeCall, "0xb"}, {batchCall, "0x2a"}} {
		c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
			call := e.Params.([]any)[0].(*rpc.CallArgs)
			require.Equal(t, forwarder.String(), call.To)
			require.Equal(t, relayer.String(), call.From)
			require.Equal(t, want.value, call.Value)
			require.Equal(t, encoding.Hex.EncodePrefixed(want.data), call.Data)
			*e.Result.(*string) = "0x"
			return nil
		}).Once()
	}
	opts := bind.NewCallOptions().WithFrom(relayer)
	client := NewERC2771Reader(c)
	require.NoError(t, client.CallExecute(t.Context(), opts, single))
	require.NoError(t, client.CallExecuteBatch(t.Context(), opts, batch))
	require.Nil(t, opts.Value)

	reverting := mocks.NewClient(t)
	reverting.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x94eef58a000000000000000000000000000000000000000000000000000000006955b900"`)}).Once()
	reverting.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x39c6e3b7"`)}).Once()
	err = NewERC2771Reader(reverting).CallExecute(t.Context(), nil, single)
	require.ErrorIs(t, err, ErrExpiredRequest)
	require.ErrorContains(t, err, "erc2771: callExecute: expired request: deadline 1767225600")
	err = NewERC2771Reader(reverting).CallExecuteBatch(t.Context(), nil, batch)
	require.ErrorIs(t, err, ErrNoRefundReceiver)
	require.ErrorContains(t, err, "erc2771: callExecuteBatch: ")

	none := NewERC2771Reader(mocks.NewClient(t))
	err = none.CallExecute(t.Context(), bind.NewCallOptions().WithValue(big.NewInt(11)), single)
	require.ErrorIs(t, err, bind.ErrInvalidOptions)
	require.EqualError(t, err, "erc2771: callExecute: invalid options: value must be nil")
	err = none.CallExecuteBatch(t.Context(), bind.NewCallOptions().WithValue(big.NewInt(42)), batch)
	require.ErrorIs(t, err, bind.ErrInvalidOptions)
	require.EqualError(t, err, "erc2771: callExecuteBatch: invalid options: value must be nil")
}

func TestExecuteRelaysWithRequestValue(t *testing.T) {
	userKey, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
	require.NoError(t, err)
	relayerKey, err := types.NewPrivateKeyFromBig(big.NewInt(0xb0b))
	require.NoError(t, err)
	user := core.PubkeyToAddress(userKey.PublicKey())
	relayer := core.PubkeyToAddress(relayerKey.PublicKey())
	forwarder := types.MustNewAddressFromHex("0x5555555555555555555555555555555555555555")
	recipient := types.MustNewAddressFromHex("0x4444444444444444444444444444444444444444")
	domain := eip712.NewDomain("evmkit forwarder", "1", big.NewInt(1), forwarder, nil)
	first := NewForwardRequest(user, recipient, big.NewInt(11), big.NewInt(50000), big.NewInt(0), 1767225600, []byte{1})
	firstSig, err := first.Sign(domain, userKey)
	require.NoError(t, err)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(1)).
		WithNonce(4).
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

	opts := bind.NewTransactOptions(relayerKey, tmpl)
	signed, err := NewERC2771Writer(c).Execute(t.Context(), opts, NewExecuteRequest(forwarder, NewForwardRequestData(first, firstSig)))
	require.NoError(t, err)
	hash, err := signed.Hash()
	require.NoError(t, err)
	require.Nil(t, opts.Value)
	require.True(t, hash.Equal(core.Keccak256(raw)))
	require.Equal(t, uint64(4), signed.AddressNonce())

	decoded, err := core.DecodeTransaction(raw)
	require.NoError(t, err)
	dyn, ok := decoded.(*core.DynamicFeeTx)
	require.True(t, ok)
	require.True(t, dyn.To.Equal(forwarder))
	require.Equal(t, int64(11), dyn.Value.Int64())
	sender, err := decoded.Sender()
	require.NoError(t, err)
	require.True(t, sender.Equal(relayer))
	require.False(t, sender.Equal(user))
	want, err := EncodeExecute(NewForwardRequestData(first, firstSig))
	require.NoError(t, err)
	require.Equal(t, want, dyn.Data)

	none := NewERC2771Writer(mocks.NewClient(t))
	signed, err = none.Execute(t.Context(), bind.NewTransactOptions(relayerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)).WithValue(big.NewInt(11)), NewExecuteRequest(forwarder, NewForwardRequestData(first, firstSig)))
	require.ErrorIs(t, err, bind.ErrInvalidOptions)
	require.EqualError(t, err, "erc2771: execute: invalid options: value must be nil")
	require.Nil(t, signed)
	signed, err = none.ExecuteBatch(t.Context(), bind.NewTransactOptions(relayerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)).WithValue(big.NewInt(42)), NewExecuteBatchRequest(forwarder, nil, nil))
	require.ErrorIs(t, err, bind.ErrInvalidOptions)
	require.EqualError(t, err, "erc2771: executeBatch: invalid options: value must be nil")
	require.Nil(t, signed)
}

func TestExecuteBatchRelaysWithTotalValue(t *testing.T) {
	userKey, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
	require.NoError(t, err)
	relayerKey, err := types.NewPrivateKeyFromBig(big.NewInt(0xb0b))
	require.NoError(t, err)
	user := core.PubkeyToAddress(userKey.PublicKey())
	relayer := core.PubkeyToAddress(relayerKey.PublicKey())
	forwarder := types.MustNewAddressFromHex("0x5555555555555555555555555555555555555555")
	recipient := types.MustNewAddressFromHex("0x4444444444444444444444444444444444444444")
	domain := eip712.NewDomain("evmkit forwarder", "1", big.NewInt(1), forwarder, nil)
	first := NewForwardRequest(user, recipient, big.NewInt(11), big.NewInt(50000), big.NewInt(0), 1767225600, []byte{1})
	firstSig, err := first.Sign(domain, userKey)
	require.NoError(t, err)
	second := NewForwardRequest(user, recipient, big.NewInt(31), big.NewInt(50000), big.NewInt(1), 1767225600, []byte{2})
	secondSig, err := second.Sign(domain, userKey)
	require.NoError(t, err)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(1)).
		WithNonce(4).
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

	opts := bind.NewTransactOptions(relayerKey, tmpl)
	signed, err := NewERC2771Writer(c).ExecuteBatch(t.Context(), opts, NewExecuteBatchRequest(forwarder, []ForwardRequestData{*NewForwardRequestData(first, firstSig), *NewForwardRequestData(second, secondSig)}, nil))
	require.NoError(t, err)
	hash, err := signed.Hash()
	require.NoError(t, err)
	require.Nil(t, opts.Value)
	require.True(t, hash.Equal(core.Keccak256(raw)))
	require.Equal(t, uint64(4), signed.AddressNonce())

	decoded, err := core.DecodeTransaction(raw)
	require.NoError(t, err)
	dyn, ok := decoded.(*core.DynamicFeeTx)
	require.True(t, ok)
	require.True(t, dyn.To.Equal(forwarder))
	require.Equal(t, int64(42), dyn.Value.Int64())
	sender, err := decoded.Sender()
	require.NoError(t, err)
	require.True(t, sender.Equal(relayer))
	require.False(t, sender.Equal(user))
	want, err := EncodeExecuteBatch([]ForwardRequestData{*NewForwardRequestData(first, firstSig), *NewForwardRequestData(second, secondSig)}, nil)
	require.NoError(t, err)
	require.Equal(t, want, dyn.Data)
}

func TestWritesMapEstimateRevert(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
	require.NoError(t, err)
	user := core.PubkeyToAddress(key.PublicKey())
	forwarder := types.MustNewAddressFromHex("0x5555555555555555555555555555555555555555")
	request := NewForwardRequest(user, forwarder, big.NewInt(0), big.NewInt(50000), big.NewInt(0), 1767225600, nil)
	sig, err := request.Sign(eip712.NewDomain("evmkit forwarder", "1", big.NewInt(1), forwarder, nil), key)
	require.NoError(t, err)

	for _, tc := range []struct {
		name string
		data string
		want error
	}{
		{"untrustful", `"0xd2650cd100000000000000000000000055555555555555555555555555555555555555550000000000000000000000005555555555555555555555555555555555555555"`, ErrUntrustfulTarget},
		{"invalidSigner", `"0xc845a05600000000000000000000000033333333333333333333333333333333333333330000000000000000000000004444444444444444444444444444444444444444"`, ErrInvalidSigner},
		{"failedCall", `"0xd6bda275"`, ErrFailedCall},
		{"unknown", `"0xdeadbeef"`, ErrUnknown},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
				WithChainID(big.NewInt(1)).
				WithNonce(1).
				WithGasFeeCap(big.NewInt(30_000_000_000)).
				WithGasTipCap(big.NewInt(1_000_000_000))

			c := mocks.NewClient(t)
			c.EXPECT().Batch(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, elems rpc.Elements) error {
				require.Equal(t, 1, elems.Len())
				require.Equal(t, rpc.MethodETHEstimateGas, elems.GetMethod(0))
				return fmt.Errorf("rpc: %s: %w", rpc.MethodETHEstimateGas, &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(tc.data)})
			}).Twice()

			client := NewERC2771Writer(c)
			signed, err := client.Execute(t.Context(), bind.NewTransactOptions(key, tmpl), NewExecuteRequest(forwarder, NewForwardRequestData(request, sig)))
			require.ErrorIs(t, err, tc.want)
			require.ErrorContains(t, err, "erc2771: execute: ")
			var rpcErr *rpc.ResponseError
			require.ErrorAs(t, err, &rpcErr)
			require.Nil(t, signed)
			signed, err = client.ExecuteBatch(t.Context(), bind.NewTransactOptions(key, tmpl), NewExecuteBatchRequest(forwarder, []ForwardRequestData{*NewForwardRequestData(request, sig)}, nil))
			require.ErrorIs(t, err, tc.want)
			require.ErrorContains(t, err, "erc2771: executeBatch: ")
			require.Nil(t, signed)
		})
	}
}

func TestClientMethodsRejectInvalidRequestWithoutRPC(t *testing.T) {
	addr := types.MustNewAddressFromHex("0x5555555555555555555555555555555555555555")
	client := New(mocks.NewClient(t))

	trusted, err := client.IsTrustedForwarder(t.Context(), nil, NewIsTrustedForwarderRequest(addr, nil))
	require.EqualError(t, err, "erc2771: isTrustedForwarder: invalid request: forwarder is nil")
	require.False(t, trusted)
	forwarder, err := client.TrustedForwarder(t.Context(), nil, &ContractRequest{})
	require.EqualError(t, err, "erc2771: trustedForwarder: invalid request: contract is nil")
	require.Nil(t, forwarder)
	nonce, err := client.Nonces(t.Context(), nil, NewNoncesRequest(addr, nil))
	require.EqualError(t, err, "erc2771: nonces: invalid request: owner is nil")
	require.Nil(t, nonce)
	valid, err := client.Verify(t.Context(), nil, NewVerifyRequest(addr, nil))
	require.EqualError(t, err, "erc2771: verify: invalid request: forward request data is nil")
	require.False(t, valid)
	err = client.CallExecute(t.Context(), nil, NewExecuteRequest(nil, nil))
	require.EqualError(t, err, "erc2771: callExecute: invalid request: contract is nil")
	err = client.CallExecuteBatch(t.Context(), nil, NewExecuteBatchRequest(addr, []ForwardRequestData{{}}, nil))
	require.EqualError(t, err, "erc2771: callExecuteBatch: requests[0]: invalid request: forward request is nil")
	signed, err := client.Execute(t.Context(), nil, &ExecuteRequest{})
	require.EqualError(t, err, "erc2771: execute: invalid request: contract is nil")
	require.Nil(t, signed)
	signed, err = client.ExecuteBatch(t.Context(), nil, NewExecuteBatchRequest(nil, nil, nil))
	require.EqualError(t, err, "erc2771: executeBatch: invalid request: contract is nil")
	require.Nil(t, signed)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
}

func TestEIP712DomainIsPromoted(t *testing.T) {
	forwarder := types.MustNewAddressFromHex("0x5555555555555555555555555555555555555555")

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		call := e.Params.([]any)[0].(*rpc.CallArgs)
		require.Equal(t, forwarder.String(), call.To)
		require.Equal(t, "0x84b0196e", call.Data)
		*e.Result.(*string) = "0x0f0000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000e000000000000000000000000000000000000000000000000000000000000001200000000000000000000000000000000000000000000000000000000000aa36a7000000000000000000000000555555555555555555555555555555555555555500000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000160000000000000000000000000000000000000000000000000000000000000001065766d6b697420666f7277617264657200000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000131000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000"
		return nil
	}).Once()

	got, err := New(c).EIP712Domain(t.Context(), nil, erc5267.NewEIP712DomainRequest(forwarder))
	require.NoError(t, err)
	domain, err := got.Domain()
	require.NoError(t, err)
	require.Equal(t, eip712.NewDomain("evmkit forwarder", "1", big.NewInt(11155111), forwarder, nil), domain)
}
