package v4

import (
	"context"
	"encoding/json/jsontext"
	"errors"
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

func TestGatewayReadsSendCallAndDecode(t *testing.T) {
	gateway := types.MustNewAddressFromHex("0xe68ab4F90Fe026B9873F5F276eD2d7efBbbE42Be")
	spoke := types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")
	weth := types.MustNewAddressFromHex("0xC02aaA39b223FE8D0A0e5C4F27eAD9083C756Cc2")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	opts := bind.NewCallOptions().WithFrom(user).WithBlock("0x1b4")
	id := big.NewInt(0)
	amount := big.NewInt(2_000)

	addrWord, err := abi.Pack(abi.NewTypes(abi.Address), weth)
	require.NoError(t, err)
	boolWord, err := abi.Pack(abi.NewTypes(abi.Bool), true)
	require.NoError(t, err)
	pair, err := abi.Pack(supplyNativeFn.Outputs(), big.NewInt(1_990), amount)
	require.NoError(t, err)
	registered, err := EncodeIsSpokeRegistered(spoke)
	require.NoError(t, err)
	supply, err := EncodeSupplyNative(spoke, id, amount)
	require.NoError(t, err)
	collateral, err := EncodeSupplyAsCollateralNative(spoke, id, amount)
	require.NoError(t, err)
	withdraw, err := EncodeWithdrawNative(spoke, id, amount)
	require.NoError(t, err)
	borrow, err := EncodeBorrowNative(spoke, id, amount)
	require.NoError(t, err)
	repay, err := EncodeRepayNative(spoke, id, amount)
	require.NoError(t, err)

	r := NewGatewayRequest(gateway)
	for _, tc := range []struct {
		name     string
		calldata []byte
		result   []byte
		value    string
		call     func(g *NativeTokenGateway) (any, error)
		want     string
	}{
		{"nativeTokenWrapper", EncodeNativeTokenWrapper(), addrWord, "", func(g *NativeTokenGateway) (any, error) { return g.GetNativeTokenWrapper(t.Context(), opts, r) }, weth.String()},
		{"rescueGuardian", EncodeRescueGuardian(), addrWord, "", func(g *NativeTokenGateway) (any, error) { return g.GetRescueGuardian(t.Context(), opts, r) }, weth.String()},
		{"isSpokeRegistered", registered, boolWord, "", func(g *NativeTokenGateway) (any, error) {
			return g.IsSpokeRegistered(t.Context(), opts, NewIsSpokeRegisteredRequest(gateway, spoke))
		}, "true"},
		{"callSupplyNative", supply, pair, "0x7d0", func(g *NativeTokenGateway) (any, error) {
			return g.CallSupplyNative(t.Context(), opts, NewSupplyNativeRequest(gateway, spoke, id, amount))
		}, "&{1990 2000}"},
		{"callSupplyAsCollateralNative", collateral, pair, "0x7d0", func(g *NativeTokenGateway) (any, error) {
			return g.CallSupplyAsCollateralNative(t.Context(), opts, NewSupplyAsCollateralNativeRequest(gateway, spoke, id, amount))
		}, "&{1990 2000}"},
		{"callWithdrawNative", withdraw, pair, "", func(g *NativeTokenGateway) (any, error) {
			return g.CallWithdrawNative(t.Context(), opts, NewWithdrawNativeRequest(gateway, spoke, id, amount))
		}, "&{1990 2000}"},
		{"callBorrowNative", borrow, pair, "", func(g *NativeTokenGateway) (any, error) {
			return g.CallBorrowNative(t.Context(), opts, NewBorrowNativeRequest(gateway, spoke, id, amount))
		}, "&{1990 2000}"},
		{"callRepayNative", repay, pair, "0x7d0", func(g *NativeTokenGateway) (any, error) {
			return g.CallRepayNative(t.Context(), opts, NewRepayNativeRequest(gateway, spoke, id, amount))
		}, "&{1990 2000}"},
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
				require.Equal(t, gateway.String(), call.To)
				require.Equal(t, user.String(), call.From)
				require.Equal(t, encoding.Hex.EncodePrefixed(tc.calldata), call.Data)
				require.Equal(t, tc.value, call.Value)
				require.Equal(t, "0x1b4", params[1])
				*e.Result.(*string) = encoding.Hex.EncodePrefixed(tc.result)
				return nil
			}).Once()

			got, err := tc.call(NewNativeTokenGateway(c))
			require.NoError(t, err)
			require.Equal(t, tc.want, fmt.Sprint(got))
		})
	}
	require.Nil(t, opts.Value)
}

func TestGatewayReadsRejectMalformedResult(t *testing.T) {
	gateway := types.MustNewAddressFromHex("0xe68ab4F90Fe026B9873F5F276eD2d7efBbbE42Be")
	spoke := types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	id := big.NewInt(0)
	one := big.NewInt(1)

	for _, result := range []string{"0x", "0xzz", "0x01", "not hex"} {
		t.Run(result, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				*e.Result.(*string) = result
				return nil
			}).Times(8)
			g := NewNativeTokenGatewayReader(c)
			ctx := t.Context()
			opts := bind.NewCallOptions().WithFrom(user)

			for name, call := range map[string]func() (any, error){
				"nativeTokenWrapper": func() (any, error) { return g.GetNativeTokenWrapper(ctx, nil, NewGatewayRequest(gateway)) },
				"rescueGuardian":     func() (any, error) { return g.GetRescueGuardian(ctx, nil, NewGatewayRequest(gateway)) },
				"isSpokeRegistered": func() (any, error) {
					return g.IsSpokeRegistered(ctx, nil, NewIsSpokeRegisteredRequest(gateway, spoke))
				},
				"callSupplyNative": func() (any, error) {
					return g.CallSupplyNative(ctx, opts, NewSupplyNativeRequest(gateway, spoke, id, one))
				},
				"callSupplyAsCollateralNative": func() (any, error) {
					return g.CallSupplyAsCollateralNative(ctx, opts, NewSupplyAsCollateralNativeRequest(gateway, spoke, id, one))
				},
				"callWithdrawNative": func() (any, error) {
					return g.CallWithdrawNative(ctx, opts, NewWithdrawNativeRequest(gateway, spoke, id, one))
				},
				"callBorrowNative": func() (any, error) {
					return g.CallBorrowNative(ctx, opts, NewBorrowNativeRequest(gateway, spoke, id, one))
				},
				"callRepayNative": func() (any, error) {
					return g.CallRepayNative(ctx, opts, NewRepayNativeRequest(gateway, spoke, id, one))
				},
			} {
				_, err := call()
				require.ErrorContains(t, err, "aavev4: "+name+": ", name)
			}
		})
	}
}

func TestGatewayReadsMapRevertAndTransportErrors(t *testing.T) {
	gateway := types.MustNewAddressFromHex("0xe68ab4F90Fe026B9873F5F276eD2d7efBbbE42Be")
	spoke := types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	opts := bind.NewCallOptions().WithFrom(user)

	unregistered := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x94918724"`)}
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(fmt.Errorf("rpc: eth_call: %w", unregistered)).Once()
	out, err := NewNativeTokenGatewayReader(c).CallSupplyNative(t.Context(), opts, NewSupplyNativeRequest(gateway, spoke, big.NewInt(0), big.NewInt(1)))
	require.Nil(t, out)
	require.ErrorIs(t, err, ErrSpokeNotRegistered)
	var rpcErr *rpc.ResponseError
	require.ErrorAs(t, err, &rpcErr)
	require.ErrorContains(t, err, "aavev4: callSupplyNative: ")

	wrapped := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x75996463"`)}
	c = mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(fmt.Errorf("rpc: eth_call: %w", wrapped)).Once()
	out, err = NewNativeTokenGatewayReader(c).CallBorrowNative(t.Context(), opts, NewBorrowNativeRequest(gateway, spoke, big.NewInt(7), big.NewInt(1)))
	require.Nil(t, out)
	require.ErrorIs(t, err, ErrNotNativeWrappedAsset)
	require.ErrorContains(t, err, "aavev4: callBorrowNative: ")

	dial := errors.New("dial tcp: connection refused")
	c = mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(dial).Once()
	registered, err := NewNativeTokenGatewayReader(c).IsSpokeRegistered(t.Context(), nil, NewIsSpokeRegisteredRequest(gateway, spoke))
	require.False(t, registered)
	require.ErrorIs(t, err, dial)
	require.False(t, errors.Is(err, ErrUnknown))
}

func TestGatewayWritesSignAndSend(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	sender := core.PubkeyToAddress(key.PublicKey())
	gateway := types.MustNewAddressFromHex("0xe68ab4F90Fe026B9873F5F276eD2d7efBbbE42Be")
	spoke := types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")
	id := big.NewInt(0)
	amount := big.NewInt(2_000_000_000_000_000)

	supply, err := EncodeSupplyNative(spoke, id, amount)
	require.NoError(t, err)
	collateral, err := EncodeSupplyAsCollateralNative(spoke, id, amount)
	require.NoError(t, err)
	withdraw, err := EncodeWithdrawNative(spoke, id, MaxAmount())
	require.NoError(t, err)
	borrow, err := EncodeBorrowNative(spoke, id, amount)
	require.NoError(t, err)
	repay, err := EncodeRepayNative(spoke, id, amount)
	require.NoError(t, err)

	for _, tc := range []struct {
		name     string
		calldata []byte
		value    string
		send     func(g *NativeTokenGateway, opts *bind.TransactOptions) (core.Transaction, error)
	}{
		{"supplyNative", supply, "2000000000000000", func(g *NativeTokenGateway, opts *bind.TransactOptions) (core.Transaction, error) {
			return g.SupplyNative(t.Context(), opts, NewSupplyNativeRequest(gateway, spoke, id, amount))
		}},
		{"supplyAsCollateralNative", collateral, "2000000000000000", func(g *NativeTokenGateway, opts *bind.TransactOptions) (core.Transaction, error) {
			return g.SupplyAsCollateralNative(t.Context(), opts, NewSupplyAsCollateralNativeRequest(gateway, spoke, id, amount))
		}},
		{"withdrawNative", withdraw, "0", func(g *NativeTokenGateway, opts *bind.TransactOptions) (core.Transaction, error) {
			return g.WithdrawNative(t.Context(), opts, NewWithdrawNativeRequest(gateway, spoke, id, MaxAmount()))
		}},
		{"borrowNative", borrow, "0", func(g *NativeTokenGateway, opts *bind.TransactOptions) (core.Transaction, error) {
			return g.BorrowNative(t.Context(), opts, NewBorrowNativeRequest(gateway, spoke, id, amount))
		}},
		{"repayNative", repay, "2000000000000000", func(g *NativeTokenGateway, opts *bind.TransactOptions) (core.Transaction, error) {
			return g.RepayNative(t.Context(), opts, NewRepayNativeRequest(gateway, spoke, id, amount))
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
				WithChainID(big.NewInt(1)).
				WithNonce(7).
				WithGasLimit(400_000).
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

			opts := bind.NewTransactOptions(key, tmpl)
			signed, err := tc.send(NewNativeTokenGateway(c), opts)
			require.NoError(t, err)
			require.Nil(t, opts.Value)
			hash, err := signed.Hash()
			require.NoError(t, err)
			require.True(t, hash.Equal(core.Keccak256(raw)))
			require.Equal(t, uint64(7), signed.AddressNonce())

			decoded, err := core.DecodeTransaction(raw)
			require.NoError(t, err)
			dyn, ok := decoded.(*core.DynamicFeeTx)
			require.True(t, ok)
			require.True(t, dyn.To.Equal(gateway))
			require.Equal(t, tc.value, dyn.Value.String())
			require.Equal(t, tc.calldata, dyn.Data)
			got, err := decoded.Sender()
			require.NoError(t, err)
			require.True(t, got.Equal(sender))
		})
	}
}

func TestGatewayWritesMapEstimateRevertToSentinel(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	gateway := types.MustNewAddressFromHex("0xe68ab4F90Fe026B9873F5F276eD2d7efBbbE42Be")
	spoke := types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")
	id := big.NewInt(0)
	one := big.NewInt(1)

	for _, tc := range []struct {
		name string
		err  *abi.Error
		send func(g *NativeTokenGateway, opts *bind.TransactOptions) (core.Transaction, error)
		want error
	}{
		{"supply unregistered", errSpokeNotRegistered, func(g *NativeTokenGateway, opts *bind.TransactOptions) (core.Transaction, error) {
			return g.SupplyNative(t.Context(), opts, NewSupplyNativeRequest(gateway, spoke, id, one))
		}, ErrSpokeNotRegistered},
		{"collateral mismatch", errNativeAmountMismatch, func(g *NativeTokenGateway, opts *bind.TransactOptions) (core.Transaction, error) {
			return g.SupplyAsCollateralNative(t.Context(), opts, NewSupplyAsCollateralNativeRequest(gateway, spoke, id, one))
		}, ErrNativeAmountMismatch},
		{"withdraw not wrapped", errNotNativeWrappedAsset, func(g *NativeTokenGateway, opts *bind.TransactOptions) (core.Transaction, error) {
			return g.WithdrawNative(t.Context(), opts, NewWithdrawNativeRequest(gateway, spoke, id, one))
		}, ErrNotNativeWrappedAsset},
		{"borrow unauthorized", errUnauthorized, func(g *NativeTokenGateway, opts *bind.TransactOptions) (core.Transaction, error) {
			return g.BorrowNative(t.Context(), opts, NewBorrowNativeRequest(gateway, spoke, id, one))
		}, ErrUnauthorized},
		{"repay nothing borrowed", errReserveNotBorrowed, func(g *NativeTokenGateway, opts *bind.TransactOptions) (core.Transaction, error) {
			return g.RepayNative(t.Context(), opts, NewRepayNativeRequest(gateway, spoke, id, one))
		}, ErrReserveNotBorrowed},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sel := tc.err.Selector()
			data := jsontext.Value(`"` + encoding.Hex.EncodePrefixed(sel[:]) + `"`)

			tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
				WithChainID(big.NewInt(1)).
				WithNonce(7).
				WithGasFeeCap(big.NewInt(30_000_000_000)).
				WithGasTipCap(big.NewInt(1_000_000_000))

			c := mocks.NewClient(t)
			c.EXPECT().Batch(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, elems rpc.Elements) error {
				require.Equal(t, 1, elems.Len())
				require.Equal(t, rpc.MethodETHEstimateGas, elems.GetMethod(0))
				return fmt.Errorf("rpc: %s: %w", rpc.MethodETHEstimateGas, &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: data})
			}).Once()

			signed, err := tc.send(NewNativeTokenGateway(c), bind.NewTransactOptions(key, tmpl))
			require.ErrorIs(t, err, tc.want)
			require.ErrorContains(t, err, "aavev4: ")
			require.Nil(t, signed)
		})
	}
}

func TestGatewayWritesReturnSignedTxOnBroadcastFailure(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	gateway := types.MustNewAddressFromHex("0xe68ab4F90Fe026B9873F5F276eD2d7efBbbE42Be")
	spoke := types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(1)).
		WithNonce(9).
		WithGasLimit(400_000).
		WithGasFeeCap(big.NewInt(30_000_000_000)).
		WithGasTipCap(big.NewInt(1_000_000_000))

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{Code: -32000, Message: "insufficient funds for gas * price + value"}).Twice()

	signed, err := NewNativeTokenGatewayWriter(c).RepayNative(t.Context(), bind.NewTransactOptions(key, tmpl), NewRepayNativeRequest(gateway, spoke, big.NewInt(0), big.NewInt(1)))
	require.ErrorContains(t, err, "aavev4: repayNative: ")
	require.ErrorContains(t, err, "insufficient funds")
	require.NotNil(t, signed)
	require.Equal(t, uint64(9), signed.AddressNonce())
}

func TestGatewayMethodsRejectInvalidRequestWithoutRPC(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	gateway := types.MustNewAddressFromHex("0xe68ab4F90Fe026B9873F5F276eD2d7efBbbE42Be")
	spoke := types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	g := NewNativeTokenGateway(mocks.NewClient(t))
	ctx := t.Context()
	opts := bind.NewTransactOptions(key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil))
	from := bind.NewCallOptions().WithFrom(user)
	id := big.NewInt(0)

	for name, call := range map[string]func() (any, error){
		"nativeTokenWrapper": func() (any, error) { return g.GetNativeTokenWrapper(ctx, nil, nil) },
		"rescueGuardian":     func() (any, error) { return g.GetRescueGuardian(ctx, nil, NewGatewayRequest(nil)) },
		"isSpokeRegistered": func() (any, error) {
			return g.IsSpokeRegistered(ctx, nil, NewIsSpokeRegisteredRequest(gateway, nil))
		},
		"callSupplyNative": func() (any, error) {
			return g.CallSupplyNative(ctx, from, NewSupplyNativeRequest(gateway, spoke, id, big.NewInt(0)))
		},
		"callSupplyAsCollateralNative": func() (any, error) { return g.CallSupplyAsCollateralNative(ctx, from, nil) },
		"callWithdrawNative": func() (any, error) {
			return g.CallWithdrawNative(ctx, from, NewWithdrawNativeRequest(gateway, nil, id, big.NewInt(1)))
		},
		"callBorrowNative": func() (any, error) {
			return g.CallBorrowNative(ctx, from, NewBorrowNativeRequest(gateway, spoke, nil, big.NewInt(1)))
		},
		"callRepayNative": func() (any, error) {
			return g.CallRepayNative(ctx, from, NewRepayNativeRequest(nil, spoke, id, big.NewInt(1)))
		},
		"supplyNative": func() (any, error) {
			return g.SupplyNative(ctx, opts, NewSupplyNativeRequest(gateway, spoke, id, nil))
		},
		"supplyAsCollateralNative": func() (any, error) {
			return g.SupplyAsCollateralNative(ctx, opts, NewSupplyAsCollateralNativeRequest(types.NewAddressFromBytes(nil), spoke, id, big.NewInt(1)))
		},
		"withdrawNative": func() (any, error) { return g.WithdrawNative(ctx, opts, nil) },
		"borrowNative": func() (any, error) {
			return g.BorrowNative(ctx, opts, NewBorrowNativeRequest(gateway, spoke, big.NewInt(-1), big.NewInt(1)))
		},
		"repayNative": func() (any, error) {
			return g.RepayNative(ctx, opts, NewRepayNativeRequest(gateway, types.NewAddressFromBytes(nil), id, big.NewInt(1)))
		},
	} {
		_, err := call()
		require.ErrorIs(t, err, bind.ErrInvalidRequest, name)
		require.ErrorContains(t, err, "aavev4: "+name+": ", name)
	}
}

func TestGatewayRejectsValueAndMissingFromWithoutRPC(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	gateway := types.MustNewAddressFromHex("0xe68ab4F90Fe026B9873F5F276eD2d7efBbbE42Be")
	spoke := types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	ctx := t.Context()
	g := NewNativeTokenGateway(mocks.NewClient(t))
	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)
	id := big.NewInt(0)
	one := big.NewInt(1)

	for _, tc := range []struct {
		name string
		send func(opts *bind.TransactOptions) (core.Transaction, error)
	}{
		{"withdrawNative", func(opts *bind.TransactOptions) (core.Transaction, error) {
			return g.WithdrawNative(ctx, opts, NewWithdrawNativeRequest(gateway, spoke, id, one))
		}},
		{"borrowNative", func(opts *bind.TransactOptions) (core.Transaction, error) {
			return g.BorrowNative(ctx, opts, NewBorrowNativeRequest(gateway, spoke, id, one))
		}},
	} {
		signed, err := tc.send(bind.NewTransactOptions(key, tmpl).WithValue(one))
		require.Nil(t, signed, tc.name)
		require.ErrorIs(t, err, bind.ErrInvalidRequest, tc.name)
		require.EqualError(t, err, "aavev4: "+tc.name+": invalid request: value 1 sent to a nonpayable function", tc.name)
	}

	for _, tc := range []struct {
		name string
		send func(opts *bind.TransactOptions) (core.Transaction, error)
	}{
		{"supplyNative", func(opts *bind.TransactOptions) (core.Transaction, error) {
			return g.SupplyNative(ctx, opts, NewSupplyNativeRequest(gateway, spoke, id, one))
		}},
		{"supplyAsCollateralNative", func(opts *bind.TransactOptions) (core.Transaction, error) {
			return g.SupplyAsCollateralNative(ctx, opts, NewSupplyAsCollateralNativeRequest(gateway, spoke, id, one))
		}},
		{"repayNative", func(opts *bind.TransactOptions) (core.Transaction, error) {
			return g.RepayNative(ctx, opts, NewRepayNativeRequest(gateway, spoke, id, one))
		}},
	} {
		for _, v := range []*big.Int{one, big.NewInt(0)} {
			signed, err := tc.send(bind.NewTransactOptions(key, tmpl).WithValue(v))
			require.Nil(t, signed, tc.name)
			require.ErrorIs(t, err, bind.ErrInvalidOptions, tc.name)
			require.EqualError(t, err, "aavev4: "+tc.name+": invalid options: value must be nil, the call sends req.Amount", tc.name)
		}
	}

	for _, tc := range []struct {
		name    string
		payable bool
		call    func(opts *bind.CallOptions) (*ActionResult, error)
	}{
		{"callSupplyNative", true, func(opts *bind.CallOptions) (*ActionResult, error) {
			return g.CallSupplyNative(ctx, opts, NewSupplyNativeRequest(gateway, spoke, id, one))
		}},
		{"callSupplyAsCollateralNative", true, func(opts *bind.CallOptions) (*ActionResult, error) {
			return g.CallSupplyAsCollateralNative(ctx, opts, NewSupplyAsCollateralNativeRequest(gateway, spoke, id, one))
		}},
		{"callWithdrawNative", false, func(opts *bind.CallOptions) (*ActionResult, error) {
			return g.CallWithdrawNative(ctx, opts, NewWithdrawNativeRequest(gateway, spoke, id, one))
		}},
		{"callBorrowNative", false, func(opts *bind.CallOptions) (*ActionResult, error) {
			return g.CallBorrowNative(ctx, opts, NewBorrowNativeRequest(gateway, spoke, id, one))
		}},
		{"callRepayNative", true, func(opts *bind.CallOptions) (*ActionResult, error) {
			return g.CallRepayNative(ctx, opts, NewRepayNativeRequest(gateway, spoke, id, one))
		}},
	} {
		out, err := tc.call(bind.NewCallOptions().WithFrom(user).WithValue(one))
		require.Nil(t, out, tc.name)
		if tc.payable {
			require.ErrorIs(t, err, bind.ErrInvalidOptions, tc.name)
			require.EqualError(t, err, "aavev4: "+tc.name+": invalid options: value must be nil, the call sends req.Amount", tc.name)
		} else {
			require.EqualError(t, err, "aavev4: "+tc.name+": invalid request: value 1 sent to a nonpayable function", tc.name)
		}
		for _, opts := range []*bind.CallOptions{nil, bind.NewCallOptions(), bind.NewCallOptions().WithFrom(types.NewAddressFromBytes(nil))} {
			out, err = tc.call(opts)
			require.Nil(t, out, tc.name)
			require.ErrorIs(t, err, bind.ErrInvalidRequest, tc.name)
			require.EqualError(t, err, "aavev4: "+tc.name+": invalid request: opts.From is unset, and the gateway would act for the zero address", tc.name)
		}
	}
}

func TestGatewayIntentWritesSignAndSend(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	sender := core.PubkeyToAddress(key.PublicKey())
	gateway := types.MustNewAddressFromHex("0xe68ab4F90Fe026B9873F5F276eD2d7efBbbE42Be")
	spoke := types.MustNewAddressFromHex("0x435272CefF93a1E657E8ABfdf0A13e95900A3a56")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	nonce, err := PackKeyNonce(big.NewInt(5), 3)
	require.NoError(t, err)
	deadline := big.NewInt(1_800_000_000)
	sig := []byte{0xab, 0xcd}
	calldata0, err := EncodeSetSelfAsUserPositionManagerWithSig(spoke, user, true, nonce, deadline, sig)
	require.NoError(t, err)

	for _, tc := range []struct {
		name     string
		calldata []byte
		send     func(x *NativeTokenGateway, opts *bind.TransactOptions) (core.Transaction, error)
	}{
		{"setSelfAsUserPositionManagerWithSig", calldata0, func(x *NativeTokenGateway, opts *bind.TransactOptions) (core.Transaction, error) {
			return x.SetSelfAsUserPositionManagerWithSig(t.Context(), opts, NewSetSelfAsUserPositionManagerWithSigRequest(gateway, spoke, user, true, nonce, deadline, sig))
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
				WithChainID(big.NewInt(1)).
				WithNonce(7).
				WithGasLimit(400_000).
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

			signed, err := tc.send(NewNativeTokenGateway(c), bind.NewTransactOptions(key, tmpl))
			require.NoError(t, err)
			decoded, err := core.DecodeTransaction(raw)
			require.NoError(t, err)
			hash, err := signed.Hash()
			require.NoError(t, err)
			require.True(t, hash.Equal(core.Keccak256(raw)))
			dyn, ok := decoded.(*core.DynamicFeeTx)
			require.True(t, ok)
			require.True(t, dyn.To.Equal(gateway))
			require.Zero(t, dyn.Value.Sign())
			require.Equal(t, tc.calldata, dyn.Data)
			got, err := decoded.Sender()
			require.NoError(t, err)
			require.True(t, got.Equal(sender))
		})
	}
}

func TestGatewayIntentMethodsRejectInvalidRequestAndValueWithoutRPC(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	gateway := types.MustNewAddressFromHex("0xe68ab4F90Fe026B9873F5F276eD2d7efBbbE42Be")
	spoke := types.MustNewAddressFromHex("0x435272CefF93a1E657E8ABfdf0A13e95900A3a56")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	sig := []byte{0xab, 0xcd}
	x := NewNativeTokenGateway(mocks.NewClient(t))
	ctx := t.Context()
	opts := bind.NewTransactOptions(key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil))
	one := big.NewInt(1)

	for name, call := range map[string]func() (any, error){
		"setSelfAsUserPositionManagerWithSig": func() (any, error) {
			return x.SetSelfAsUserPositionManagerWithSig(ctx, opts, NewSetSelfAsUserPositionManagerWithSigRequest(gateway, nil, user, true, one, one, sig))
		},
	} {
		_, err := call()
		require.ErrorIs(t, err, bind.ErrInvalidRequest, name)
		require.ErrorContains(t, err, "aavev4: "+name+": ", name)
	}

	opts = opts.WithValue(one)
	for name, send := range map[string]func() (any, error){
		"setSelfAsUserPositionManagerWithSig": func() (any, error) {
			return x.SetSelfAsUserPositionManagerWithSig(ctx, opts, NewSetSelfAsUserPositionManagerWithSigRequest(gateway, spoke, user, true, one, one, sig))
		},
	} {
		_, err := send()
		require.EqualError(t, err, "aavev4: "+name+": invalid request: value 1 sent to a nonpayable function", name)
	}
}
