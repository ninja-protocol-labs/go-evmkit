package kelp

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
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestReadsSendCallAndDecode(t *testing.T) {
	pool := types.MustNewAddressFromHex("0x036676389e48133B63a802f8635AD39E752D375D")
	manager := types.MustNewAddressFromHex("0x62De59c08eB5dAE4b7E6F7a8cAd3006d6965ec16")
	oracle := types.MustNewAddressFromHex("0x349A73444b1a310BAe67ef67973022020d70020d")
	config := types.MustNewAddressFromHex("0x947Cb49334e6571ccBFEF1f1f1178d8469D65ec7")
	rseth := types.MustNewAddressFromHex("0xA1290d69c65A6Fe4DF752f95823fae25cB99e5A7")
	eth := types.MustNewAddressFromHex("0xEeeeeEeeeEeEeeEeEeEeeEEEeeeeEeeeeeeeEEeE")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")

	for _, tc := range []struct {
		name     string
		to       *types.Address
		calldata string
		call     func(c rpc.Client) (*big.Int, error)
	}{
		{"getRsETHAmountToMint", pool, "0xba5bb442000000000000000000000000eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee0000000000000000000000000000000000000000000000000005543df729c000", func(c rpc.Client) (*big.Int, error) {
			return NewDepositPool(c).RSETHAmountToMint(t.Context(), nil, NewAssetAmountRequest(pool, eth, big.NewInt(1_500_000_000_000_000)))
		}},
		{"nextLockedNonce", manager, "0xfac48eea000000000000000000000000eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee", func(c rpc.Client) (*big.Int, error) {
			return NewWithdrawalManager(c).NextLockedNonce(t.Context(), nil, NewAssetRequest(manager, eth))
		}},
		{"rsETHPrice", oracle, "0xb4b46434", func(c rpc.Client) (*big.Int, error) {
			return NewOracle(c).RSETHPrice(t.Context(), nil, NewOracleRequest(oracle))
		}},
		{"protocolFeeInBPS", config, "0x286893e7", func(c rpc.Client) (*big.Int, error) {
			return NewConfig(c).ProtocolFeeInBPS(t.Context(), nil, NewConfigRequest(config))
		}},
		{"transfersBlockedUntil", rseth, "0x2ca91f8d000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d52", func(c rpc.Client) (*big.Int, error) {
			return NewRSETH(c).TransfersBlockedUntil(t.Context(), nil, NewUserRequest(rseth, user))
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
				require.Equal(t, tc.to.String(), call.To)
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
	manager := types.MustNewAddressFromHex("0x62De59c08eB5dAE4b7E6F7a8cAd3006d6965ec16")
	config := types.MustNewAddressFromHex("0x947Cb49334e6571ccBFEF1f1f1178d8469D65ec7")
	eth := types.MustNewAddressFromHex("0xEeeeeEeeeEeEeeEeEeEeeEEEeeeeEeeeeeeeEEeE")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	four, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256), big.NewInt(9), big.NewInt(10), big.NewInt(26_765_681), big.NewInt(7240))
	require.NoError(t, err)
	list, err := abi.Pack(abi.NewTypes(abi.Slice(abi.Address)), []any{eth})
	require.NoError(t, err)
	var calls []string
	results := []string{encoding.Hex.EncodePrefixed(four), encoding.Hex.EncodePrefixed(list)}
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		call, ok := e.Params.([]any)[0].(*rpc.CallArgs)
		require.True(t, ok)
		calls = append(calls, call.To+" "+call.Data)
		*e.Result.(*string) = results[len(calls)-1]
		return nil
	}).Times(2)

	withdrawal, err := NewWithdrawalManager(c).UserWithdrawal(t.Context(), nil, NewUserWithdrawalIndexRequest(manager, eth, user, big.NewInt(1)))
	require.NoError(t, err)
	require.Equal(t, NewUserWithdrawal(big.NewInt(9), big.NewInt(10), big.NewInt(26_765_681), big.NewInt(7240)), withdrawal)
	assets, err := NewConfig(c).SupportedAssetList(t.Context(), nil, NewConfigRequest(config))
	require.NoError(t, err)
	require.Equal(t, []types.Address{*eth}, assets)
	require.Equal(t, []string{
		manager.String() + " 0x47204df1000000000000000000000000eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d520000000000000000000000000000000000000000000000000000000000000001",
		config.String() + " 0x770672a6",
	}, calls)
}

func TestCallDepositETHSendsTheAmount(t *testing.T) {
	pool := types.MustNewAddressFromHex("0x036676389e48133B63a802f8635AD39E752D375D")
	manager := types.MustNewAddressFromHex("0x62De59c08eB5dAE4b7E6F7a8cAd3006d6965ec16")
	eth := types.MustNewAddressFromHex("0xEeeeeEeeeEeEeeEeEeEeeEEEeeeeEeeeeeeeEEeE")
	sender := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	req := NewDepositETHRequest(pool, big.NewInt(1_500_000_000_000_000), big.NewInt(7), "ninja")
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		call, ok := e.Params.([]any)[0].(*rpc.CallArgs)
		require.True(t, ok)
		require.Equal(t, sender.String(), call.From)
		require.Equal(t, "0x72c51c0b0000000000000000000000000000000000000000000000000000000000000007000000000000000000000000000000000000000000000000000000000000004000000000000000000000000000000000000000000000000000000000000000056e696e6a61000000000000000000000000000000000000000000000000000000", call.Data)
		require.Equal(t, "0x5543df729c000", call.Value)
		*e.Result.(*string) = "0x"
		return nil
	}).Once()

	require.NoError(t, NewDepositPool(c).CallDepositETH(t.Context(), bind.NewCallOptions().WithFrom(sender), req))
	require.EqualError(t, NewDepositPool(mocks.NewClient(t)).CallDepositETH(t.Context(), nil, req), "kelp: callDepositETH: invalid request: opts.From is unset, and LRTDepositPool acts for msg.sender")
	err := NewDepositPool(mocks.NewClient(t)).CallDepositETH(t.Context(), bind.NewCallOptions().WithFrom(sender).WithValue(big.NewInt(1)), req)
	require.ErrorIs(t, err, bind.ErrInvalidOptions)
	require.ErrorContains(t, err, "value must be nil, the request amount is sent")
	err = NewWithdrawalManager(mocks.NewClient(t)).CallInitiateWithdrawal(t.Context(), bind.NewCallOptions().WithFrom(sender).WithValue(big.NewInt(1)), NewWithdrawRequest(manager, eth, big.NewInt(1), ""))
	require.EqualError(t, err, "kelp: callInitiateWithdrawal: invalid request: value 1 sent to a nonpayable function")
}

func TestWritesSignCalldata(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0x5afe))
	require.NoError(t, err)
	sender := core.PubkeyToAddress(key.PublicKey())
	pool := types.MustNewAddressFromHex("0x036676389e48133B63a802f8635AD39E752D375D")
	manager := types.MustNewAddressFromHex("0x62De59c08eB5dAE4b7E6F7a8cAd3006d6965ec16")
	eth := types.MustNewAddressFromHex("0xEeeeeEeeeEeEeeEeEeEeeEEEeeeeEeeeeeeeEEeE")
	steth := types.MustNewAddressFromHex("0xae7ab96520DE3A18E5e111B5EaAb095312D7fE84")
	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(1)).
		WithNonce(4).
		WithGasLimit(300_000).
		WithGasFeeCap(big.NewInt(2_000_000_000)).
		WithGasTipCap(big.NewInt(100_000_000))

	for _, tc := range []struct {
		name  string
		to    *types.Address
		send  func(c rpc.Client) (core.Transaction, error)
		data  string
		value string
	}{
		{"depositETH", pool, func(c rpc.Client) (core.Transaction, error) {
			return NewDepositPool(c).DepositETH(t.Context(), bind.NewTransactOptions(key, tmpl), NewDepositETHRequest(pool, big.NewInt(1_500_000_000_000_000), big.NewInt(7), "ninja"))
		}, "0x72c51c0b0000000000000000000000000000000000000000000000000000000000000007000000000000000000000000000000000000000000000000000000000000004000000000000000000000000000000000000000000000000000000000000000056e696e6a61000000000000000000000000000000000000000000000000000000", "1500000000000000"},
		{"depositAsset", pool, func(c rpc.Client) (core.Transaction, error) {
			return NewDepositPool(c).DepositAsset(t.Context(), bind.NewTransactOptions(key, tmpl), NewDepositAssetRequest(pool, steth, big.NewInt(9), big.NewInt(8), ""))
		}, "0xc3ae1766000000000000000000000000ae7ab96520de3a18e5e111b5eaab095312d7fe840000000000000000000000000000000000000000000000000000000000000009000000000000000000000000000000000000000000000000000000000000000800000000000000000000000000000000000000000000000000000000000000800000000000000000000000000000000000000000000000000000000000000000", "0"},
		{"initiateWithdrawal", manager, func(c rpc.Client) (core.Transaction, error) {
			return NewWithdrawalManager(c).InitiateWithdrawal(t.Context(), bind.NewTransactOptions(key, tmpl), NewWithdrawRequest(manager, eth, big.NewInt(7), "ninja"))
		}, "0xc5a67b01000000000000000000000000eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee0000000000000000000000000000000000000000000000000000000000000007000000000000000000000000000000000000000000000000000000000000006000000000000000000000000000000000000000000000000000000000000000056e696e6a61000000000000000000000000000000000000000000000000000000", "0"},
		{"completeWithdrawal", manager, func(c rpc.Client) (core.Transaction, error) {
			return NewWithdrawalManager(c).CompleteWithdrawal(t.Context(), bind.NewTransactOptions(key, tmpl), NewCompleteWithdrawalRequest(manager, eth, "ninja"))
		}, "0xd3a86833000000000000000000000000eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee000000000000000000000000000000000000000000000000000000000000004000000000000000000000000000000000000000000000000000000000000000056e696e6a61000000000000000000000000000000000000000000000000000000", "0"},
		{"instantWithdrawal", manager, func(c rpc.Client) (core.Transaction, error) {
			return NewWithdrawalManager(c).InstantWithdrawal(t.Context(), bind.NewTransactOptions(key, tmpl), NewWithdrawRequest(manager, steth, big.NewInt(7), ""))
		}, "0x2a25f7a9000000000000000000000000ae7ab96520de3a18e5e111b5eaab095312d7fe84000000000000000000000000000000000000000000000000000000000000000700000000000000000000000000000000000000000000000000000000000000600000000000000000000000000000000000000000000000000000000000000000", "0"},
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

			signed, err := tc.send(c)
			require.NoError(t, err)
			require.Equal(t, uint64(4), signed.AddressNonce())
			decoded, err := core.DecodeTransaction(raw)
			require.NoError(t, err)
			dyn, ok := decoded.(*core.DynamicFeeTx)
			require.True(t, ok)
			require.True(t, dyn.To.Equal(tc.to))
			require.Equal(t, tc.value, dyn.Value.String())
			require.Equal(t, tc.data, encoding.Hex.EncodePrefixed(dyn.Data))
			from, err := decoded.Sender()
			require.NoError(t, err)
			require.True(t, from.Equal(sender))
		})
	}

	signed, err := NewDepositPool(mocks.NewClient(t)).DepositETH(t.Context(), nil, NewDepositETHRequest(pool, big.NewInt(1), big.NewInt(0), ""))
	require.Nil(t, signed)
	require.EqualError(t, err, "kelp: depositETH: invalid options: options are nil")
	signed, err = NewDepositPool(mocks.NewClient(t)).DepositETH(t.Context(), bind.NewTransactOptions(key, tmpl).WithValue(big.NewInt(1)), NewDepositETHRequest(pool, big.NewInt(1), big.NewInt(0), ""))
	require.Nil(t, signed)
	require.ErrorContains(t, err, "value must be nil, the request amount is sent")
	signed, err = NewWithdrawalManager(mocks.NewClient(t)).CompleteWithdrawal(t.Context(), bind.NewTransactOptions(key, tmpl).WithValue(big.NewInt(1)), NewCompleteWithdrawalRequest(manager, eth, ""))
	require.Nil(t, signed)
	require.EqualError(t, err, "kelp: completeWithdrawal: invalid request: value 1 sent to a nonpayable function")
}

func TestRequestsRejectedWithoutRPC(t *testing.T) {
	manager := types.MustNewAddressFromHex("0x62De59c08eB5dAE4b7E6F7a8cAd3006d6965ec16")
	c := mocks.NewClient(t)

	_, err := NewOracle(c).RSETHPrice(t.Context(), nil, nil)
	require.EqualError(t, err, "kelp: rsETHPrice: invalid request: request is nil")
	_, err = NewWithdrawalManager(c).Withdrawal(t.Context(), nil, NewRequestIDRequest(manager, nil))
	require.EqualError(t, err, "kelp: withdrawal: invalid request: requestID is nil")
	signed, err := NewWithdrawalManager(c).InitiateWithdrawal(t.Context(), nil, NewWithdrawRequest(manager, nil, big.NewInt(1), ""))
	require.Nil(t, signed)
	require.EqualError(t, err, "kelp: initiateWithdrawal: invalid request: asset is nil")
}

func TestCallsAndWritesMapReverts(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0x5afe))
	require.NoError(t, err)
	sender := core.PubkeyToAddress(key.PublicKey())
	pool := types.MustNewAddressFromHex("0x036676389e48133B63a802f8635AD39E752D375D")
	manager := types.MustNewAddressFromHex("0x62De59c08eB5dAE4b7E6F7a8cAd3006d6965ec16")
	eth := types.MustNewAddressFromHex("0xEeeeeEeeeEeEeeEeEeEeeEEEeeeeEeeeeeeeEEeE")
	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(1)).
		WithNonce(5).
		WithGasFeeCap(big.NewInt(2_000_000_000)).
		WithGasTipCap(big.NewInt(100_000_000))
	small := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x91c6ba02"`)}
	locked := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x321116dc"`)}

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(fmt.Errorf("bind: call: %w", small)).Once()
	err = NewDepositPool(c).CallDepositETH(t.Context(), bind.NewCallOptions().WithFrom(sender), NewDepositETHRequest(pool, big.NewInt(1), big.NewInt(0), ""))
	require.ErrorIs(t, err, ErrInvalidAmountToDeposit)
	require.ErrorIs(t, err, small)

	c = mocks.NewClient(t)
	c.EXPECT().Batch(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, elems rpc.Elements) error {
		require.Equal(t, rpc.MethodETHEstimateGas, elems.GetMethod(0))
		return fmt.Errorf("rpc: %s: %w", rpc.MethodETHEstimateGas, locked)
	}).Once()
	signed, err := NewWithdrawalManager(c).CompleteWithdrawal(t.Context(), bind.NewTransactOptions(key, tmpl), NewCompleteWithdrawalRequest(manager, eth, ""))
	require.Nil(t, signed)
	require.ErrorIs(t, err, ErrWithdrawalLocked)
	require.ErrorIs(t, err, locked)

	c = mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		*e.Result.(*string) = "0x01"
		return nil
	}).Once()
	_, err = NewWithdrawalManager(c).UserAssociatedNonces(t.Context(), nil, NewUserAssetRequest(manager, eth, sender))
	require.ErrorContains(t, err, "kelp: userAssociatedNonces: kelp: decodeUserAssociatedNonces: ")
}
