package erc7674

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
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
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestCallTemporaryApprove(t *testing.T) {
	token := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	spender := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	owner := types.MustNewAddressFromHex("0xBC9512A5181070fDBE794Eb261622463c1414C1F")
	calldata, err := EncodeTemporaryApprove(spender, big.NewInt(5))
	require.NoError(t, err)

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		require.Equal(t, rpc.MethodETHCall, e.Method)
		params := e.Params.([]any)
		call := params[0].(*rpc.CallArgs)
		require.Equal(t, owner.String(), call.From)
		require.Equal(t, token.String(), call.To)
		require.Equal(t, encoding.Hex.EncodePrefixed(calldata), call.Data)
		require.Equal(t, "0x10", params[1])
		*e.Result.(*string) = "0x0000000000000000000000000000000000000000000000000000000000000001"
		return nil
	}).Once()
	ok, err := New(c).CallTemporaryApprove(t.Context(), bind.NewCallOptions().WithFrom(owner).WithBlock("0x10"), NewTemporaryApproveRequest(token, spender, big.NewInt(5)))
	require.NoError(t, err)
	require.True(t, ok)

	c = mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(fmt.Errorf("rpc: %s: %w", rpc.MethodETHCall, &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x94280d620000000000000000000000000000000000000000000000000000000000000000"`)})).Once()
	_, err = New(c).CallTemporaryApprove(t.Context(), nil, NewTemporaryApproveRequest(token, new(types.Address), big.NewInt(5)))
	require.ErrorIs(t, err, erc20.ErrInvalidSpender)
	require.ErrorContains(t, err, "erc7674: callTemporaryApprove: ")

	c = mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		*e.Result.(*string) = "0x01"
		return nil
	}).Once()
	_, err = New(c).CallTemporaryApprove(t.Context(), nil, NewTemporaryApproveRequest(token, spender, big.NewInt(5)))
	require.ErrorContains(t, err, "erc7674: callTemporaryApprove: ")
}

func TestTemporaryApproveBuildsTransaction(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0x7674))
	require.NoError(t, err)
	token := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	spender := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	calldata, err := EncodeTemporaryApprove(spender, big.NewInt(5))
	require.NoError(t, err)
	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(11155111)).
		WithNonce(4).
		WithGasLimit(60_000).
		WithGasFeeCap(big.NewInt(30_000_000_000)).
		WithGasTipCap(big.NewInt(1_000_000_000))

	var raw []byte
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		require.Equal(t, rpc.MethodETHSendRawTransaction, e.Method)
		var err error
		raw, err = encoding.Hex.Decode(e.Params.([]any)[0].(string))
		require.NoError(t, err)
		*e.Result.(*string) = core.Keccak256(raw).String()
		return nil
	}).Once()

	signed, hash, err := New(c).TemporaryApprove(t.Context(), bind.NewTransactOptions(key, tmpl), NewTemporaryApproveRequest(token, spender, big.NewInt(5)))
	require.NoError(t, err)
	require.True(t, hash.Equal(core.Keccak256(raw)))
	require.Equal(t, uint64(4), signed.AddressNonce())
	decoded, err := core.DecodeTransaction(raw)
	require.NoError(t, err)
	dyn, ok := decoded.(*core.DynamicFeeTx)
	require.True(t, ok)
	require.True(t, dyn.To.Equal(token))
	require.Equal(t, calldata, dyn.Data)
}

func TestTemporaryApproveReturnsSignedTxOnSendError(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0x7674))
	require.NoError(t, err)
	token := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	spender := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")

	for _, found := range []bool{false, true} {
		t.Run(fmt.Sprintf("found by hash %t", found), func(t *testing.T) {
			tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
				WithChainID(big.NewInt(11155111)).
				WithNonce(9).
				WithGasLimit(60_000).
				WithGasFeeCap(big.NewInt(30_000_000_000)).
				WithGasTipCap(big.NewInt(1_000_000_000))

			var raw []byte
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				if e.Method == rpc.MethodETHGetTransactionByHash {
					if !found {
						return json.Unmarshal([]byte(`null`), e.Result)
					}
					decoded, err := core.DecodeTransaction(raw)
					require.NoError(t, err)
					dyn := decoded.(*core.DynamicFeeTx)
					return json.Unmarshal(fmt.Appendf(nil, `{"type":"0x2","chainId":"0x%x","nonce":"0x%x","gas":"0x%x","maxFeePerGas":"0x%x","maxPriorityFeePerGas":"0x%x","to":"%s","value":"0x%x","input":"%s","accessList":[],"r":"0x%x","s":"0x%x","yParity":"0x%x"}`, dyn.ChainID, dyn.Nonce, dyn.GasLimit, dyn.GasFeeCap, dyn.GasTipCap, dyn.To, dyn.Value, encoding.Hex.EncodePrefixed(dyn.Data), dyn.Signature.R(), dyn.Signature.S(), dyn.Signature.V()), e.Result)
				}
				require.Equal(t, rpc.MethodETHSendRawTransaction, e.Method)
				var err error
				raw, err = encoding.Hex.Decode(e.Params.([]any)[0].(string))
				require.NoError(t, err)
				return &rpc.ResponseError{Code: -32000, Message: "connection reset"}
			}).Twice()

			signed, hash, err := New(c).TemporaryApprove(t.Context(), bind.NewTransactOptions(key, tmpl), NewTemporaryApproveRequest(token, spender, big.NewInt(5)))
			require.NotNil(t, signed)
			require.Equal(t, uint64(9), signed.AddressNonce())
			signedHash, herr := signed.Hash()
			require.NoError(t, herr)
			require.True(t, signedHash.Equal(core.Keccak256(raw)))
			if found {
				require.NoError(t, err)
				require.True(t, hash.Equal(signedHash))
				return
			}
			var rpcErr *rpc.ResponseError
			require.ErrorAs(t, err, &rpcErr)
			require.Equal(t, "connection reset", rpcErr.Message)
			require.ErrorContains(t, err, "erc7674: temporaryApprove: ")
			require.Nil(t, hash)
		})
	}
}

func TestTemporaryApproveMapsEstimateReverts(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0x7674))
	require.NoError(t, err)
	c := mocks.NewClient(t)
	c.EXPECT().Batch(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, elems rpc.Elements) error {
		require.Equal(t, rpc.MethodETHEstimateGas, elems.GetMethod(0))
		return fmt.Errorf("rpc: %s: %w", rpc.MethodETHEstimateGas, &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x94280d620000000000000000000000000000000000000000000000000000000000000000"`)})
	}).Once()
	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(11155111)).
		WithNonce(4).
		WithGasFeeCap(big.NewInt(30_000_000_000)).
		WithGasTipCap(big.NewInt(1_000_000_000))
	signed, hash, err := New(c).TemporaryApprove(t.Context(), bind.NewTransactOptions(key, tmpl), NewTemporaryApproveRequest(types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111"), new(types.Address), big.NewInt(5)))
	require.ErrorIs(t, err, erc20.ErrInvalidSpender)
	require.ErrorContains(t, err, "erc7674: temporaryApprove: ")
	require.Nil(t, signed)
	require.Nil(t, hash)
}

func TestValidationAndOptionsStopBeforeRPC(t *testing.T) {
	r := New(mocks.NewClient(t))
	token := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	_, err := r.CallTemporaryApprove(t.Context(), nil, NewTemporaryApproveRequest(token, nil, big.NewInt(1)))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	_, _, err = r.TemporaryApprove(t.Context(), nil, NewTemporaryApproveRequest(token, token, nil))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	signed, hash, err := r.TemporaryApprove(t.Context(), nil, NewTemporaryApproveRequest(token, token, big.NewInt(1)))
	require.ErrorIs(t, err, bind.ErrInvalidOptions)
	require.Nil(t, signed)
	require.Nil(t, hash)
}
