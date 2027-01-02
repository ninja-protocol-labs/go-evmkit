package savax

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

func TestReadsSendCallAndDecode(t *testing.T) {
	savax := types.MustNewAddressFromHex("0x2b2C81e08f1Af8835a78Bb2A90AE924ACE0eA4bE")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")

	for _, tc := range []struct {
		name     string
		calldata string
		call     func(c rpc.Client) (*big.Int, error)
	}{
		{"totalPooledAvax", "0x629e8056", func(c rpc.Client) (*big.Int, error) {
			return NewStakedAvax(c).TotalPooledAvax(t.Context(), nil, NewStakedAvaxRequest(savax))
		}},
		{"cooldownPeriod", "0x04646a49", func(c rpc.Client) (*big.Int, error) {
			return NewStakedAvax(c).CooldownPeriod(t.Context(), nil, NewStakedAvaxRequest(savax))
		}},
		{"getSharesByPooledAvax", "0xf1ee8d920000000000000000000000000000000000000000000000000de0b6b3a7640000", func(c rpc.Client) (*big.Int, error) {
			return NewStakedAvax(c).SharesByPooledAvax(t.Context(), nil, NewAvaxAmountRequest(savax, big.NewInt(1_000_000_000_000_000_000)))
		}},
		{"getUnlockRequestCount", "0xc423f9a8000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d52", func(c rpc.Client) (*big.Int, error) {
			return NewStakedAvax(c).UnlockRequestCount(t.Context(), nil, NewUserRequest(savax, user))
		}},
		{"balanceOf", "0x70a08231000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d52", func(c rpc.Client) (*big.Int, error) {
			return NewStakedAvax(c).BalanceOf(t.Context(), nil, erc20.NewBalanceOfRequest(savax, user))
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				require.Equal(t, rpc.MethodETHCall, e.Method)
				params, ok := e.Params.([]any)
				require.True(t, ok)
				call, ok := params[0].(*rpc.CallArgs)
				require.True(t, ok)
				require.Equal(t, savax.String(), call.To)
				require.Equal(t, tc.calldata, call.Data)
				require.Empty(t, call.Value)
				require.Equal(t, "latest", params[1])
				*e.Result.(*string) = "0x00000000000000000000000000000000000000000000000000000000000004d2"
				return nil
			}).Once()

			got, err := tc.call(c)
			require.NoError(t, err)
			require.Equal(t, "1234", got.String())
		})
	}
}

func TestStructReadsSendCallAndDecode(t *testing.T) {
	savax := types.MustNewAddressFromHex("0x2b2C81e08f1Af8835a78Bb2A90AE924ACE0eA4bE")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	pair, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint256), big.NewInt(1_700_000_000), big.NewInt(5))
	require.NoError(t, err)
	list, err := abi.Pack(abi.NewTypes(abi.Slice(abi.Tuple(abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256))), [][]any{{big.NewInt(1_700_000_000), big.NewInt(5), big.NewInt(6), big.NewInt(100)}})
	require.NoError(t, err)
	var calls []string
	results := []string{encoding.Hex.EncodePrefixed(pair), encoding.Hex.EncodePrefixed(list)}
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		call, ok := e.Params.([]any)[0].(*rpc.CallArgs)
		require.True(t, ok)
		calls = append(calls, call.Data)
		*e.Result.(*string) = results[len(calls)-1]
		return nil
	}).Times(2)

	unlock, err := NewStakedAvax(c).UnlockRequest(t.Context(), nil, NewUserIndexRequest(savax, user, big.NewInt(2)))
	require.NoError(t, err)
	require.Equal(t, "1700000000 5", unlock.StartedAt.String()+" "+unlock.ShareAmount.String())
	requests, err := NewStakedAvax(c).WithdrawalRequests(t.Context(), nil, NewWithdrawalRequestsRequest(savax, user, big.NewInt(0), big.NewInt(5)))
	require.NoError(t, err)
	require.Equal(t, []WithdrawalRequest{*NewWithdrawalRequest(big.NewInt(1_700_000_000), big.NewInt(5), big.NewInt(6), big.NewInt(100))}, requests)
	require.Equal(t, []string{
		"0xfd012e34000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d520000000000000000000000000000000000000000000000000000000000000002",
		"0x4d2dc7ad000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d5200000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000005",
	}, calls)
}

func TestCallSubmitSendsTheAmount(t *testing.T) {
	savax := types.MustNewAddressFromHex("0x2b2C81e08f1Af8835a78Bb2A90AE924ACE0eA4bE")
	sender := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	req := NewSubmitRequest(savax, big.NewInt(1_000_000_000_000_000_000))
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		call, ok := e.Params.([]any)[0].(*rpc.CallArgs)
		require.True(t, ok)
		require.Equal(t, sender.String(), call.From)
		require.Equal(t, "0x5bcb2fc6", call.Data)
		require.Equal(t, "0xde0b6b3a7640000", call.Value)
		*e.Result.(*string) = "0x0000000000000000000000000000000000000000000000000aa7c3a4f8b3c5b6"
		return nil
	}).Once()

	shares, err := NewStakedAvax(c).CallSubmit(t.Context(), bind.NewCallOptions().WithFrom(sender), req)
	require.NoError(t, err)
	require.Equal(t, "767797374804542902", shares.String())

	_, err = NewStakedAvax(mocks.NewClient(t)).CallSubmit(t.Context(), nil, req)
	require.EqualError(t, err, "savax: callSubmit: invalid request: opts.From is unset, and StakedAvax acts for msg.sender")
	_, err = NewStakedAvax(mocks.NewClient(t)).CallSubmit(t.Context(), bind.NewCallOptions().WithFrom(sender).WithValue(big.NewInt(1)), req)
	require.ErrorIs(t, err, bind.ErrInvalidOptions)
	require.ErrorContains(t, err, "value must be nil, the request amount is sent")
	err = NewStakedAvax(mocks.NewClient(t)).CallRequestUnlock(t.Context(), bind.NewCallOptions().WithFrom(sender).WithValue(big.NewInt(1)), NewSharesRequest(savax, big.NewInt(1)))
	require.EqualError(t, err, "savax: callRequestUnlock: invalid request: value 1 sent to a nonpayable function")
}

func TestWritesSignCalldata(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0x5afe))
	require.NoError(t, err)
	sender := core.PubkeyToAddress(key.PublicKey())
	savax := types.MustNewAddressFromHex("0x2b2C81e08f1Af8835a78Bb2A90AE924ACE0eA4bE")
	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(43114)).
		WithNonce(4).
		WithGasLimit(300_000).
		WithGasFeeCap(big.NewInt(25_000_000_000)).
		WithGasTipCap(big.NewInt(1_000_000_000))

	for _, tc := range []struct {
		name  string
		send  func(w *StakedAvax) (core.Transaction, error)
		data  string
		value string
	}{
		{"submit", func(w *StakedAvax) (core.Transaction, error) {
			return w.Submit(t.Context(), bind.NewTransactOptions(key, tmpl), NewSubmitRequest(savax, big.NewInt(200_000_000_000_000_000)))
		}, "0x5bcb2fc6", "200000000000000000"},
		{"requestUnlock", func(w *StakedAvax) (core.Transaction, error) {
			return w.RequestUnlock(t.Context(), bind.NewTransactOptions(key, tmpl), NewSharesRequest(savax, big.NewInt(7)))
		}, "0xc9d2ff9d0000000000000000000000000000000000000000000000000000000000000007", "0"},
		{"redeem", func(w *StakedAvax) (core.Transaction, error) {
			return w.Redeem(t.Context(), bind.NewTransactOptions(key, tmpl), NewRedeemRequest(savax, big.NewInt(3)))
		}, "0xdb006a750000000000000000000000000000000000000000000000000000000000000003", "0"},
		{"redeemAll", func(w *StakedAvax) (core.Transaction, error) {
			return w.RedeemAll(t.Context(), bind.NewTransactOptions(key, tmpl), NewStakedAvaxRequest(savax))
		}, "0xbe040fb0", "0"},
	} {
		t.Run(tc.name, func(t *testing.T) {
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

			signed, err := tc.send(NewStakedAvax(c))
			require.NoError(t, err)
			require.Equal(t, uint64(4), signed.AddressNonce())
			decoded, err := core.DecodeTransaction(raw)
			require.NoError(t, err)
			dyn, ok := decoded.(*core.DynamicFeeTx)
			require.True(t, ok)
			require.True(t, dyn.To.Equal(savax))
			require.Equal(t, tc.value, dyn.Value.String())
			require.Equal(t, tc.data, encoding.Hex.EncodePrefixed(dyn.Data))
			from, err := decoded.Sender()
			require.NoError(t, err)
			require.True(t, from.Equal(sender))
		})
	}

	signed, err := NewStakedAvax(mocks.NewClient(t)).Submit(t.Context(), nil, NewSubmitRequest(savax, big.NewInt(1)))
	require.Nil(t, signed)
	require.EqualError(t, err, "savax: submit: invalid options: options are nil")
	signed, err = NewStakedAvax(mocks.NewClient(t)).Submit(t.Context(), bind.NewTransactOptions(key, tmpl).WithValue(big.NewInt(1)), NewSubmitRequest(savax, big.NewInt(1)))
	require.Nil(t, signed)
	require.ErrorContains(t, err, "value must be nil, the request amount is sent")
	signed, err = NewStakedAvax(mocks.NewClient(t)).RequestUnlock(t.Context(), bind.NewTransactOptions(key, tmpl).WithValue(big.NewInt(1)), NewSharesRequest(savax, big.NewInt(1)))
	require.Nil(t, signed)
	require.EqualError(t, err, "savax: requestUnlock: invalid request: value 1 sent to a nonpayable function")
}

func TestRequestsRejectedWithoutRPC(t *testing.T) {
	savax := types.MustNewAddressFromHex("0x2b2C81e08f1Af8835a78Bb2A90AE924ACE0eA4bE")
	c := mocks.NewClient(t)

	_, err := NewStakedAvax(c).TotalShares(t.Context(), nil, nil)
	require.EqualError(t, err, "savax: totalShares: invalid request: request is nil")
	_, err = NewStakedAvax(c).WithdrawalRequests(t.Context(), nil, NewWithdrawalRequestsRequest(savax, nil, big.NewInt(0), big.NewInt(1)))
	require.EqualError(t, err, "savax: withdrawalRequests: invalid request: user is nil")
	signed, err := NewStakedAvax(c).Redeem(t.Context(), nil, NewRedeemRequest(savax, nil))
	require.Nil(t, signed)
	require.EqualError(t, err, "savax: redeem: invalid request: unlockIndex is nil")
}

func TestCallsAndWritesMapReverts(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0x5afe))
	require.NoError(t, err)
	sender := core.PubkeyToAddress(key.PublicKey())
	savax := types.MustNewAddressFromHex("0x2b2C81e08f1Af8835a78Bb2A90AE924ACE0eA4bE")
	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(43114)).
		WithNonce(5).
		WithGasFeeCap(big.NewInt(25_000_000_000)).
		WithGasTipCap(big.NewInt(1_000_000_000))
	cooling, err := abi.Pack(abi.NewTypes(abi.String), "Unlock request is not redeemable")
	require.NoError(t, err)
	tooLarge, err := abi.Pack(abi.NewTypes(abi.String), "Unlock amount too large")
	require.NoError(t, err)
	early := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x08c379a0` + encoding.Hex.Encode(cooling) + `"`)}
	large := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x08c379a0` + encoding.Hex.Encode(tooLarge) + `"`)}

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(fmt.Errorf("bind: call: %w", early)).Once()
	err = NewStakedAvax(c).CallRedeem(t.Context(), bind.NewCallOptions().WithFrom(sender), NewRedeemRequest(savax, big.NewInt(0)))
	require.ErrorIs(t, err, ErrNotRedeemable)
	require.ErrorIs(t, err, early)

	c = mocks.NewClient(t)
	c.EXPECT().Batch(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, elems rpc.Elements) error {
		require.Equal(t, rpc.MethodETHEstimateGas, elems.GetMethod(0))
		return fmt.Errorf("rpc: %s: %w", rpc.MethodETHEstimateGas, large)
	}).Once()
	signed, err := NewStakedAvax(c).RequestUnlock(t.Context(), bind.NewTransactOptions(key, tmpl), NewSharesRequest(savax, big.NewInt(1)))
	require.Nil(t, signed)
	require.ErrorIs(t, err, ErrUnlockAmountTooLarge)
	require.ErrorIs(t, err, large)

	c = mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		*e.Result.(*string) = "0x01"
		return nil
	}).Once()
	_, err = NewStakedAvax(c).UnlockRequest(t.Context(), nil, NewUserIndexRequest(savax, sender, big.NewInt(0)))
	require.ErrorContains(t, err, "savax: unlockRequest: savax: decodeUnlockRequest: ")
}
