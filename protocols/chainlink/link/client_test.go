package link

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
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestTransferAndCallSignsAndSends(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	sender := core.PubkeyToAddress(key.PublicKey())
	token := types.MustNewAddressFromHex("0xE4aB69C077896252FAFBD49EFD26B5D171A32410")
	to := types.MustNewAddressFromHex("0x000000000000000000000000000000000000bEEF")
	calldata, err := EncodeTransferAndCall(to, big.NewInt(5), []byte{0xca, 0xfe})
	require.NoError(t, err)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(84532)).
		WithNonce(7).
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

	signed, err := New(c).TransferAndCall(t.Context(), bind.NewTransactOptions(key, tmpl), NewTransferAndCallRequest(token, to, big.NewInt(5), []byte{0xca, 0xfe}))
	require.NoError(t, err)
	hash, err := signed.Hash()
	require.NoError(t, err)
	require.True(t, hash.Equal(core.Keccak256(raw)))

	decoded, err := core.DecodeTransaction(raw)
	require.NoError(t, err)
	dyn, ok := decoded.(*core.DynamicFeeTx)
	require.True(t, ok)
	require.True(t, dyn.To.Equal(token))
	require.Equal(t, "0", dyn.Value.String())
	require.Equal(t, calldata, dyn.Data)
	got, err := decoded.Sender()
	require.NoError(t, err)
	require.True(t, got.Equal(sender))
}

func TestTransferAndCallRejectsWithoutRPC(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	token := types.MustNewAddressFromHex("0xE4aB69C077896252FAFBD49EFD26B5D171A32410")
	to := types.MustNewAddressFromHex("0x000000000000000000000000000000000000bEEF")
	opts := bind.NewTransactOptions(key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil))
	w := NewLinkTokenWriter(mocks.NewClient(t))

	signed, err := w.TransferAndCall(t.Context(), opts, NewTransferAndCallRequest(token, nil, big.NewInt(1), nil))
	require.Nil(t, signed)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.EqualError(t, err, "link: transferAndCall: invalid request: to is nil")

	signed, err = w.TransferAndCall(t.Context(), opts, nil)
	require.Nil(t, signed)
	require.EqualError(t, err, "link: transferAndCall: invalid request: request is nil")

	signed, err = w.TransferAndCall(t.Context(), bind.NewTransactOptions(key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)).WithValue(big.NewInt(1)), NewTransferAndCallRequest(token, to, big.NewInt(1), nil))
	require.Nil(t, signed)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.EqualError(t, err, "link: transferAndCall: invalid request: value 1 sent to a nonpayable function")

	signed, err = w.TransferAndCall(t.Context(), nil, NewTransferAndCallRequest(token, to, big.NewInt(1), nil))
	require.Nil(t, signed)
	require.ErrorIs(t, err, bind.ErrInvalidOptions)
	require.EqualError(t, err, "link: transferAndCall: bind: transact: invalid options: options is nil")
}

func TestTransferAndCallMapsEstimateRevert(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	token := types.MustNewAddressFromHex("0xE4aB69C077896252FAFBD49EFD26B5D171A32410")
	to := types.MustNewAddressFromHex("0x000000000000000000000000000000000000bEEF")
	packed, err := abi.Pack(abi.NewTypes(abi.String), "ERC20: transfer amount exceeds balance")
	require.NoError(t, err)
	balanceData := append([]byte{0x08, 0xc3, 0x79, 0xa0}, packed...)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(84532)).
		WithNonce(7).
		WithGasFeeCap(big.NewInt(30_000_000_000)).
		WithGasTipCap(big.NewInt(1_000_000_000))

	for _, tc := range []struct {
		revert *rpc.ResponseError
		want   error
	}{
		{&rpc.ResponseError{Code: 3, Message: "execution reverted: ERC20: transfer amount exceeds balance", Data: jsontext.Value(`"` + encoding.Hex.EncodePrefixed(balanceData) + `"`)}, erc20.ErrInsufficientBalance},
		{&rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x"`)}, ErrReverted},
	} {
		c := mocks.NewClient(t)
		c.EXPECT().Batch(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, elems rpc.Elements) error {
			require.Equal(t, rpc.MethodETHEstimateGas, elems.GetMethod(0))
			return fmt.Errorf("rpc: %s: %w", rpc.MethodETHEstimateGas, tc.revert)
		}).Once()

		signed, err := New(c).TransferAndCall(t.Context(), bind.NewTransactOptions(key, tmpl), NewTransferAndCallRequest(token, to, big.NewInt(1), nil))
		require.Nil(t, signed)
		require.ErrorIs(t, err, tc.want)
		require.ErrorIs(t, err, tc.revert)
		require.ErrorContains(t, err, "link: transferAndCall: ")
	}
}

func TestTransferAndCallReturnsSignedTxOnBroadcastFailure(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	token := types.MustNewAddressFromHex("0xE4aB69C077896252FAFBD49EFD26B5D171A32410")
	to := types.MustNewAddressFromHex("0x000000000000000000000000000000000000bEEF")

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(84532)).
		WithNonce(9).
		WithGasLimit(90_000).
		WithGasFeeCap(big.NewInt(30_000_000_000)).
		WithGasTipCap(big.NewInt(1_000_000_000))

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{Code: -32000, Message: "insufficient funds for gas * price + value"}).Twice()

	signed, err := New(c).TransferAndCall(t.Context(), bind.NewTransactOptions(key, tmpl), NewTransferAndCallRequest(token, to, big.NewInt(1), nil))
	require.ErrorContains(t, err, "link: transferAndCall: ")
	require.ErrorContains(t, err, "insufficient funds")
	require.NotErrorIs(t, err, ErrReverted)
	require.NotNil(t, signed)
	require.Equal(t, uint64(9), signed.AddressNonce())
}

func TestERC20MethodsArePromoted(t *testing.T) {
	token := types.MustNewAddressFromHex("0xE4aB69C077896252FAFBD49EFD26B5D171A32410")
	owner := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	balanceOfData, err := erc20.EncodeBalanceOf(owner)
	require.NoError(t, err)
	word, err := abi.Pack(abi.NewTypes(abi.Uint256), big.NewInt(42))
	require.NoError(t, err)

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		call := e.Params.([]any)[0].(*rpc.CallArgs)
		require.Equal(t, token.String(), call.To)
		require.Equal(t, encoding.Hex.EncodePrefixed(balanceOfData), call.Data)
		*e.Result.(*string) = encoding.Hex.EncodePrefixed(word)
		return nil
	}).Once()

	balance, err := New(c).BalanceOf(t.Context(), nil, erc20.NewBalanceOfRequest(token, owner))
	require.NoError(t, err)
	require.Equal(t, "42", balance.String())
}
