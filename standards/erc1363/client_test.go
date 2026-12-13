package erc1363

import (
	"context"
	"encoding/json/jsontext"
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
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestCallsSendCallAndDecode(t *testing.T) {
	token := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	sender := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	to := types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")
	opts := bind.NewCallOptions().WithFrom(sender).WithBlock("0x1b4")
	amount := big.NewInt(1000)
	data := []byte{0xc0, 0xff, 0xee}

	transfer, err := EncodeTransferAndCall(to, amount)
	require.NoError(t, err)
	transferData, err := EncodeTransferAndCallWithData(to, amount, data)
	require.NoError(t, err)
	transferFrom, err := EncodeTransferFromAndCall(sender, to, amount)
	require.NoError(t, err)
	transferFromData, err := EncodeTransferFromAndCallWithData(sender, to, amount, data)
	require.NoError(t, err)
	approve, err := EncodeApproveAndCall(to, amount)
	require.NoError(t, err)
	approveData, err := EncodeApproveAndCallWithData(to, amount, data)
	require.NoError(t, err)

	for _, tc := range []struct {
		name     string
		calldata []byte
		call     func(e *ERC1363) (bool, error)
	}{
		{"transferAndCall", transfer, func(e *ERC1363) (bool, error) {
			return e.CallTransferAndCall(t.Context(), opts, NewTransferAndCallRequest(token, to, amount))
		}},
		{"transferAndCallWithData", transferData, func(e *ERC1363) (bool, error) {
			return e.CallTransferAndCallWithData(t.Context(), opts, NewTransferAndCallWithDataRequest(token, to, amount, data))
		}},
		{"transferFromAndCall", transferFrom, func(e *ERC1363) (bool, error) {
			return e.CallTransferFromAndCall(t.Context(), opts, NewTransferFromAndCallRequest(token, sender, to, amount))
		}},
		{"transferFromAndCallWithData", transferFromData, func(e *ERC1363) (bool, error) {
			return e.CallTransferFromAndCallWithData(t.Context(), opts, NewTransferFromAndCallWithDataRequest(token, sender, to, amount, data))
		}},
		{"approveAndCall", approve, func(e *ERC1363) (bool, error) {
			return e.CallApproveAndCall(t.Context(), opts, NewApproveAndCallRequest(token, to, amount))
		}},
		{"approveAndCallWithData", approveData, func(e *ERC1363) (bool, error) {
			return e.CallApproveAndCallWithData(t.Context(), opts, NewApproveAndCallWithDataRequest(token, to, amount, data))
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				require.Equal(t, rpc.MethodETHCall, e.Method)
				params := e.Params.([]any)
				call := params[0].(*rpc.CallArgs)
				require.Equal(t, token.String(), call.To)
				require.Equal(t, sender.String(), call.From)
				require.Equal(t, encoding.Hex.EncodePrefixed(tc.calldata), call.Data)
				require.Equal(t, "0x1b4", params[1])
				*e.Result.(*string) = "0x0000000000000000000000000000000000000000000000000000000000000001"
				return nil
			}).Once()

			got, err := tc.call(New(c))
			require.NoError(t, err)
			require.True(t, got)
		})
	}
}

func TestWritesSignAndSend(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	sender := core.PubkeyToAddress(key.PublicKey())
	token := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	to := types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")
	amount := big.NewInt(12345)
	data := []byte{0xc0, 0xff, 0xee}

	transfer, err := EncodeTransferAndCall(to, amount)
	require.NoError(t, err)
	transferData, err := EncodeTransferAndCallWithData(to, amount, data)
	require.NoError(t, err)
	transferFrom, err := EncodeTransferFromAndCall(sender, to, amount)
	require.NoError(t, err)
	transferFromData, err := EncodeTransferFromAndCallWithData(sender, to, amount, data)
	require.NoError(t, err)
	approve, err := EncodeApproveAndCall(to, amount)
	require.NoError(t, err)
	approveData, err := EncodeApproveAndCallWithData(to, amount, data)
	require.NoError(t, err)

	for _, tc := range []struct {
		name     string
		calldata []byte
		send     func(e *ERC1363, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error)
	}{
		{"transferAndCall", transfer, func(e *ERC1363, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
			return e.TransferAndCall(t.Context(), opts, NewTransferAndCallRequest(token, to, amount))
		}},
		{"transferAndCallWithData", transferData, func(e *ERC1363, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
			return e.TransferAndCallWithData(t.Context(), opts, NewTransferAndCallWithDataRequest(token, to, amount, data))
		}},
		{"transferFromAndCall", transferFrom, func(e *ERC1363, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
			return e.TransferFromAndCall(t.Context(), opts, NewTransferFromAndCallRequest(token, sender, to, amount))
		}},
		{"transferFromAndCallWithData", transferFromData, func(e *ERC1363, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
			return e.TransferFromAndCallWithData(t.Context(), opts, NewTransferFromAndCallWithDataRequest(token, sender, to, amount, data))
		}},
		{"approveAndCall", approve, func(e *ERC1363, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
			return e.ApproveAndCall(t.Context(), opts, NewApproveAndCallRequest(token, to, amount))
		}},
		{"approveAndCallWithData", approveData, func(e *ERC1363, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
			return e.ApproveAndCallWithData(t.Context(), opts, NewApproveAndCallWithDataRequest(token, to, amount, data))
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
				WithChainID(big.NewInt(1)).
				WithNonce(7).
				WithGasLimit(200_000).
				WithGasFeeCap(big.NewInt(30_000_000_000)).
				WithGasTipCap(big.NewInt(1_000_000_000))

			var raw []byte
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				require.Equal(t, rpc.MethodETHSendRawTransaction, e.Method)
				var decErr error
				raw, decErr = encoding.Hex.Decode(e.Params.([]any)[0].(string))
				require.NoError(t, decErr)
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
			require.True(t, dyn.To.Equal(token))
			require.Equal(t, tc.calldata, dyn.Data)
			from, err := decoded.Sender()
			require.NoError(t, err)
			require.True(t, from.Equal(sender))
		})
	}
}

func TestCallsMapReverts(t *testing.T) {
	token := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	eoa := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x8a96cd9c000000000000000000000000000000000000000000000000000000000000dead"`)}).Once()
	ok, err := New(c).CallTransferAndCall(t.Context(), nil, NewTransferAndCallRequest(token, eoa, big.NewInt(1)))
	require.ErrorIs(t, err, ErrInvalidReceiver)
	require.ErrorContains(t, err, "erc1363: callTransferAndCall: ")
	require.False(t, ok)

	c = mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0xdeb6d3ed000000000000000000000000000000000000000000000000000000000000dead"`)}).Once()
	ok, err = New(c).CallApproveAndCallWithData(t.Context(), nil, NewApproveAndCallWithDataRequest(token, eoa, big.NewInt(1), []byte{}))
	require.ErrorIs(t, err, ErrInvalidSpender)
	require.False(t, ok)

	c = mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0xfb8f41b2000000000000000000000000000000000000000000000000000000000000dead00000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000001"`)}).Once()
	ok, err = New(c).CallTransferFromAndCall(t.Context(), nil, NewTransferFromAndCallRequest(token, eoa, eoa, big.NewInt(1)))
	require.ErrorIs(t, err, erc20.ErrInsufficientAllowance)
	require.False(t, ok)

	c = mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0xe450d38c000000000000000000000000000000000000000000000000000000000000dead00000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000001"`)}).Once()
	balance, err := New(c).CallTransfer(t.Context(), nil, erc20.NewTransferRequest(token, eoa, big.NewInt(1)))
	require.ErrorIs(t, err, erc20.ErrInsufficientBalance, "the promoted erc20 CallTransfer maps through erc20")
	require.False(t, balance)
}

func TestCallsAndWritesRejectInvalidRequest(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	token := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	to := types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")
	e := New(mocks.NewClient(t))

	ok, err := e.CallTransferAndCall(t.Context(), nil, NewTransferAndCallRequest(token, nil, big.NewInt(1)))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.False(t, ok)

	ok, err = e.CallTransferFromAndCallWithData(t.Context(), nil, NewTransferFromAndCallWithDataRequest(token, to, to, big.NewInt(1), nil))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.False(t, ok)

	ok, err = e.CallApproveAndCall(t.Context(), nil, NewApproveAndCallRequest(token, to, big.NewInt(-1)))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.False(t, ok)

	signed, hash, err := e.TransferAndCallWithData(t.Context(), bind.NewTransactOptions(key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewTransferAndCallWithDataRequest(token, to, big.NewInt(-1), []byte{}))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.Nil(t, signed)
	require.Nil(t, hash)

	signed, hash, err = e.ApproveAndCallWithData(t.Context(), bind.NewTransactOptions(key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewApproveAndCallWithDataRequest(nil, to, big.NewInt(1), []byte{}))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.Nil(t, signed)
	require.Nil(t, hash)
}

func TestCallsRejectMalformedResult(t *testing.T) {
	token := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	to := types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")

	for _, result := range []string{"0x", "0x01", "0xzz", "0x0000000000000000000000000000000000000000000000000000000000000002"} {
		t.Run(result, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				*e.Result.(*string) = result
				return nil
			}).Twice()
			e := New(c)

			ok, err := e.CallTransferAndCall(t.Context(), nil, NewTransferAndCallRequest(token, to, big.NewInt(1)))
			require.ErrorContains(t, err, "erc1363: callTransferAndCall: ")
			require.False(t, ok)

			ok, err = e.CallApproveAndCallWithData(t.Context(), nil, NewApproveAndCallWithDataRequest(token, to, big.NewInt(1), []byte{}))
			require.ErrorContains(t, err, "erc1363: callApproveAndCallWithData: ")
			require.False(t, ok)
		})
	}
}

func TestEmbeddedERC20AndERC165ArePromoted(t *testing.T) {
	token := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	holder := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		call := e.Params.([]any)[0].(*rpc.CallArgs)
		require.Equal(t, token.String(), call.To)
		if call.Data == "0x01ffc9a7b0202a1100000000000000000000000000000000000000000000000000000000" {
			*e.Result.(*string) = "0x0000000000000000000000000000000000000000000000000000000000000001"
			return nil
		}
		*e.Result.(*string) = "0x00000000000000000000000000000000000000000000000000000000000003e8"
		return nil
	}).Twice()
	e := New(c)

	supported, err := e.SupportsInterface(t.Context(), nil, erc165.NewSupportsInterfaceRequest(token, InterfaceID))
	require.NoError(t, err)
	require.True(t, supported)

	balance, err := e.BalanceOf(t.Context(), nil, erc20.NewBalanceOfRequest(token, holder))
	require.NoError(t, err)
	require.Equal(t, int64(1000), balance.Int64())
}
