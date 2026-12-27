package vrf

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
	"github.com/ninja-protocol-labs/go-evmkit/protocols/chainlink/link"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/rpc/mocks"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestWrapperReadsSendCallAndDecode(t *testing.T) {
	wrapper := types.MustNewAddressFromHex("0x7a1BaC17Ccc5b313516C5E16fb24f7659aA5ebed")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	key := types.MustNewHashFromHex("0x9e1344a1247c8a1785d0a4681a27152bffdb43666ae5bf7d14d24a5efd44bf71")
	opts := bind.NewCallOptions().WithFrom(user).WithBlock("0x1b4")
	gasPrice := big.NewInt(1_000_000)

	word := big.NewInt(9).FillBytes(make([]byte, 32))
	addrWord, err := abi.Pack(abi.NewTypes(abi.Address), user)
	require.NoError(t, err)
	boolWord, err := abi.Pack(abi.NewTypes(abi.Bool), true)
	require.NoError(t, err)
	cfg, err := abi.Pack(wrapperGetConfigFn.Outputs(), big.NewInt(1), uint32(2), uint32(3), uint32(4), uint32(5), uint32(6), uint32(7), uint16(8), uint8(9), uint8(10), key.Bytes(), uint8(11))
	require.NoError(t, err)
	cb, err := abi.Pack(sCallbacksFn.Outputs(), user, uint32(100_000), uint64(5))
	require.NoError(t, err)
	tv, err := abi.Pack(typeAndVersionFn.Outputs(), "VRFV2PlusWrapper 1.0.0")
	require.NoError(t, err)
	calc, err := EncodeCalculateRequestPrice(100_000, 2)
	require.NoError(t, err)
	calcNative, err := EncodeCalculateRequestPriceNative(100_000, 2)
	require.NoError(t, err)
	est, err := EncodeEstimateRequestPrice(100_000, 2, gasPrice)
	require.NoError(t, err)
	estNative, err := EncodeEstimateRequestPriceNative(100_000, 2, gasPrice)
	require.NoError(t, err)
	callback, err := EncodeGetCallback(big.NewInt(42))
	require.NoError(t, err)

	for _, tc := range []struct {
		name     string
		calldata []byte
		result   []byte
		call     func(w *Wrapper) (any, error)
		want     string
	}{
		{"lastRequestId", EncodeLastRequestID(), word, func(w *Wrapper) (any, error) {
			return w.GetLastRequestID(t.Context(), opts, NewWrapperRequest(wrapper))
		}, "9"},
		{"calculateRequestPrice", calc, word, func(w *Wrapper) (any, error) {
			return w.CalculateRequestPrice(t.Context(), opts, NewRequestPriceRequest(wrapper, 100_000, 2))
		}, "9"},
		{"calculateRequestPriceNative", calcNative, word, func(w *Wrapper) (any, error) {
			return w.CalculateRequestPriceNative(t.Context(), opts, NewRequestPriceRequest(wrapper, 100_000, 2))
		}, "9"},
		{"estimateRequestPrice", est, word, func(w *Wrapper) (any, error) {
			return w.EstimateRequestPrice(t.Context(), opts, NewEstimateRequestPriceRequest(wrapper, 100_000, 2, gasPrice))
		}, "9"},
		{"estimateRequestPriceNative", estNative, word, func(w *Wrapper) (any, error) {
			return w.EstimateRequestPriceNative(t.Context(), opts, NewEstimateRequestPriceRequest(wrapper, 100_000, 2, gasPrice))
		}, "9"},
		{"link", EncodeWrapperLink(), addrWord, func(w *Wrapper) (any, error) {
			return w.GetLink(t.Context(), opts, NewWrapperRequest(wrapper))
		}, user.String()},
		{"linkNativeFeed", EncodeWrapperLinkNativeFeed(), addrWord, func(w *Wrapper) (any, error) {
			return w.GetLinkNativeFeed(t.Context(), opts, NewWrapperRequest(wrapper))
		}, user.String()},
		{"SUBSCRIPTION_ID", EncodeSubscriptionID(), word, func(w *Wrapper) (any, error) {
			return w.GetSubscriptionID(t.Context(), opts, NewWrapperRequest(wrapper))
		}, "9"},
		{"s_vrfCoordinator", EncodeWrapperCoordinator(), addrWord, func(w *Wrapper) (any, error) {
			return w.GetCoordinator(t.Context(), opts, NewWrapperRequest(wrapper))
		}, user.String()},
		{"owner", EncodeGetOwner(), addrWord, func(w *Wrapper) (any, error) {
			return w.GetOwner(t.Context(), opts, NewWrapperRequest(wrapper))
		}, user.String()},
		{"getConfig", EncodeWrapperGetConfig(), cfg, func(w *Wrapper) (any, error) {
			return w.GetConfig(t.Context(), opts, NewWrapperRequest(wrapper))
		}, "&{1 2 3 4 5 6 7 8 9 10 " + key.String() + " 11}"},
		{"s_callbacks", callback, cb, func(w *Wrapper) (any, error) {
			return w.GetCallback(t.Context(), opts, NewRequestIDRequest(wrapper, big.NewInt(42)))
		}, "&{" + user.String() + " 100000 5}"},
		{"s_configured", EncodeIsConfigured(), boolWord, func(w *Wrapper) (any, error) {
			return w.IsConfigured(t.Context(), opts, NewWrapperRequest(wrapper))
		}, "true"},
		{"s_disabled", EncodeIsDisabled(), boolWord, func(w *Wrapper) (any, error) {
			return w.IsDisabled(t.Context(), opts, NewWrapperRequest(wrapper))
		}, "true"},
		{"s_fulfillmentTxSizeBytes", EncodeGetFulfillmentTxSize(), word, func(w *Wrapper) (any, error) {
			return w.GetFulfillmentTxSize(t.Context(), opts, NewWrapperRequest(wrapper))
		}, "9"},
		{"typeAndVersion", EncodeTypeAndVersion(), tv, func(w *Wrapper) (any, error) {
			return w.TypeAndVersion(t.Context(), opts, NewWrapperRequest(wrapper))
		}, "VRFV2PlusWrapper 1.0.0"},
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
				require.Equal(t, wrapper.String(), call.To)
				require.Equal(t, user.String(), call.From)
				require.Equal(t, encoding.Hex.EncodePrefixed(tc.calldata), call.Data)
				require.Empty(t, call.Value)
				require.Equal(t, "0x1b4", params[1])
				*e.Result.(*string) = encoding.Hex.EncodePrefixed(tc.result)
				return nil
			}).Once()

			got, err := tc.call(NewWrapper(c))
			require.NoError(t, err)
			require.Equal(t, tc.want, fmt.Sprint(got))
		})
	}
}

func TestWrapperCallsSendValueAndMapReverts(t *testing.T) {
	wrapper := types.MustNewAddressFromHex("0x7a1BaC17Ccc5b313516C5E16fb24f7659aA5ebed")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	amount := big.NewInt(1_000_000)
	request, err := EncodeRequestRandomWordsInNative(100_000, 3, 2, EncodeExtraArgsV1(true))
	require.NoError(t, err)

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		call := e.Params.([]any)[0].(*rpc.CallArgs)
		require.Equal(t, encoding.Hex.EncodePrefixed(request), call.Data)
		require.Equal(t, "0xf4240", call.Value)
		*e.Result.(*string) = encoding.Hex.EncodePrefixed(big.NewInt(42).FillBytes(make([]byte, 32)))
		return nil
	}).Once()
	id, err := NewWrapperReader(c).CallRequestRandomWordsInNative(t.Context(), bind.NewCallOptions().WithFrom(user), NewRequestRandomWordsInNativeRequest(wrapper, 100_000, 3, 2, amount))
	require.NoError(t, err)
	require.Equal(t, "42", id.String())

	errorSel := abi.NewError("Error", abi.NewTypes(abi.String)).Selector()
	reason, err := abi.Pack(abi.NewTypes(abi.String), "fee too low")
	require.NoError(t, err)
	tooLow := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"` + encoding.Hex.EncodePrefixed(append(errorSel[:], reason...)) + `"`)}
	c = mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(fmt.Errorf("rpc: eth_call: %w", tooLow)).Once()
	id, err = NewWrapperReader(c).CallRequestRandomWordsInNative(t.Context(), bind.NewCallOptions().WithFrom(user), NewRequestRandomWordsInNativeRequest(wrapper, 100_000, 3, 2, big.NewInt(1)))
	require.Nil(t, id)
	require.ErrorIs(t, err, ErrFeeTooLow)
	require.ErrorContains(t, err, "vrf: callRequestRandomWordsInNative: ")

	check, err := EncodeCheckPaymentMode(EncodeExtraArgsV1(true), true)
	require.NoError(t, err)
	mismatch := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x6048aa68"`)}
	c = mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		require.Equal(t, encoding.Hex.EncodePrefixed(check), e.Params.([]any)[0].(*rpc.CallArgs).Data)
		return fmt.Errorf("rpc: eth_call: %w", mismatch)
	}).Once()
	err = NewWrapperReader(c).CheckPaymentMode(t.Context(), nil, NewCheckPaymentModeRequest(wrapper, EncodeExtraArgsV1(true), true))
	require.ErrorIs(t, err, ErrNativePaymentInOnTokenTransfer)
	require.ErrorContains(t, err, "vrf: checkPaymentMode: ")

	c = mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		*e.Result.(*string) = "0x"
		return nil
	}).Once()
	require.NoError(t, NewWrapperReader(c).CheckPaymentMode(t.Context(), nil, NewCheckPaymentModeRequest(wrapper, nil, true)))
}

func TestWrapperReadsRejectMalformedResult(t *testing.T) {
	wrapper := types.MustNewAddressFromHex("0x7a1BaC17Ccc5b313516C5E16fb24f7659aA5ebed")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	one := big.NewInt(1)

	for _, result := range []string{"0x", "0xzz", "0x01", "not hex"} {
		t.Run(result, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				*e.Result.(*string) = result
				return nil
			}).Times(17)
			r := NewWrapperReader(c)
			ctx := t.Context()
			req := NewWrapperRequest(wrapper)

			for name, call := range map[string]func() (any, error){
				"lastRequestId":         func() (any, error) { return r.GetLastRequestID(ctx, nil, req) },
				"calculateRequestPrice": func() (any, error) { return r.CalculateRequestPrice(ctx, nil, NewRequestPriceRequest(wrapper, 1, 1)) },
				"calculateRequestPriceNative": func() (any, error) {
					return r.CalculateRequestPriceNative(ctx, nil, NewRequestPriceRequest(wrapper, 1, 1))
				},
				"estimateRequestPrice": func() (any, error) {
					return r.EstimateRequestPrice(ctx, nil, NewEstimateRequestPriceRequest(wrapper, 1, 1, one))
				},
				"estimateRequestPriceNative": func() (any, error) {
					return r.EstimateRequestPriceNative(ctx, nil, NewEstimateRequestPriceRequest(wrapper, 1, 1, one))
				},
				"link":                     func() (any, error) { return r.GetLink(ctx, nil, req) },
				"linkNativeFeed":           func() (any, error) { return r.GetLinkNativeFeed(ctx, nil, req) },
				"SUBSCRIPTION_ID":          func() (any, error) { return r.GetSubscriptionID(ctx, nil, req) },
				"s_vrfCoordinator":         func() (any, error) { return r.GetCoordinator(ctx, nil, req) },
				"owner":                    func() (any, error) { return r.GetOwner(ctx, nil, req) },
				"getConfig":                func() (any, error) { return r.GetConfig(ctx, nil, req) },
				"s_callbacks":              func() (any, error) { return r.GetCallback(ctx, nil, NewRequestIDRequest(wrapper, one)) },
				"s_configured":             func() (any, error) { return r.IsConfigured(ctx, nil, req) },
				"s_disabled":               func() (any, error) { return r.IsDisabled(ctx, nil, req) },
				"s_fulfillmentTxSizeBytes": func() (any, error) { return r.GetFulfillmentTxSize(ctx, nil, req) },
				"typeAndVersion":           func() (any, error) { return r.TypeAndVersion(ctx, nil, req) },
				"callRequestRandomWordsInNative": func() (any, error) {
					return r.CallRequestRandomWordsInNative(ctx, bind.NewCallOptions().WithFrom(user), NewRequestRandomWordsInNativeRequest(wrapper, 1, 1, 1, one))
				},
			} {
				_, err := call()
				require.ErrorContains(t, err, "vrf: "+name+": ", name)
			}
		})
	}
}

func TestWrapperWritesSignAndSend(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	sender := core.PubkeyToAddress(key.PublicKey())
	wrapper := types.MustNewAddressFromHex("0x7a1BaC17Ccc5b313516C5E16fb24f7659aA5ebed")
	token := types.MustNewAddressFromHex("0xE4aB69C077896252FAFBD49EFD26B5D171A32410")
	amount := big.NewInt(1_000_000)

	native, err := EncodeRequestRandomWordsInNative(100_000, 3, 2, EncodeExtraArgsV1(true))
	require.NoError(t, err)
	data, err := EncodeWrapperLinkRequest(100_000, 3, 2, EncodeExtraArgsV1(false))
	require.NoError(t, err)
	withLink, err := link.EncodeTransferAndCall(wrapper, amount, data)
	require.NoError(t, err)

	for _, tc := range []struct {
		name     string
		to       *types.Address
		value    *big.Int
		calldata []byte
		send     func(w *Wrapper, opts *bind.TransactOptions) (core.Transaction, error)
	}{
		{"requestRandomWordsInNative", wrapper, amount, native, func(w *Wrapper, opts *bind.TransactOptions) (core.Transaction, error) {
			return w.RequestRandomWordsInNative(t.Context(), opts, NewRequestRandomWordsInNativeRequest(wrapper, 100_000, 3, 2, amount))
		}},
		{"requestRandomWordsWithLink", token, big.NewInt(0), withLink, func(w *Wrapper, opts *bind.TransactOptions) (core.Transaction, error) {
			return w.RequestRandomWordsWithLink(t.Context(), opts, NewRequestRandomWordsWithLinkRequest(wrapper, token, 100_000, 3, 2, amount))
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
				WithChainID(big.NewInt(84532)).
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

			signed, err := tc.send(NewWrapper(c), bind.NewTransactOptions(key, tmpl))
			require.NoError(t, err)
			h, err := signed.Hash()
			require.NoError(t, err)
			require.True(t, h.Equal(core.Keccak256(raw)))

			decoded, err := core.DecodeTransaction(raw)
			require.NoError(t, err)
			dyn, ok := decoded.(*core.DynamicFeeTx)
			require.True(t, ok)
			require.True(t, dyn.To.Equal(tc.to))
			require.Zero(t, dyn.Value.Cmp(tc.value))
			require.Equal(t, tc.calldata, dyn.Data)
			got, err := decoded.Sender()
			require.NoError(t, err)
			require.True(t, got.Equal(sender))
		})
	}
}

func TestWrapperWritesMapEstimateRevertToSentinel(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	wrapper := types.MustNewAddressFromHex("0x7a1BaC17Ccc5b313516C5E16fb24f7659aA5ebed")
	token := types.MustNewAddressFromHex("0xE4aB69C077896252FAFBD49EFD26B5D171A32410")
	errorSel := abi.NewError("Error", abi.NewTypes(abi.String)).Selector()

	for _, tc := range []struct {
		name   string
		reason string
		send   func(w *Wrapper, opts *bind.TransactOptions) (core.Transaction, error)
		want   error
	}{
		{"native fee too low", "fee too low", func(w *Wrapper, opts *bind.TransactOptions) (core.Transaction, error) {
			return w.RequestRandomWordsInNative(t.Context(), opts, NewRequestRandomWordsInNativeRequest(wrapper, 100_000, 3, 2, big.NewInt(1)))
		}, ErrFeeTooLow},
		{"link disabled", "wrapper is disabled", func(w *Wrapper, opts *bind.TransactOptions) (core.Transaction, error) {
			return w.RequestRandomWordsWithLink(t.Context(), opts, NewRequestRandomWordsWithLinkRequest(wrapper, token, 100_000, 3, 2, big.NewInt(1)))
		}, ErrWrapperDisabled},
	} {
		t.Run(tc.name, func(t *testing.T) {
			packed, err := abi.Pack(abi.NewTypes(abi.String), tc.reason)
			require.NoError(t, err)
			data := jsontext.Value(`"` + encoding.Hex.EncodePrefixed(append(errorSel[:], packed...)) + `"`)

			tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
				WithChainID(big.NewInt(84532)).
				WithNonce(7).
				WithGasFeeCap(big.NewInt(30_000_000_000)).
				WithGasTipCap(big.NewInt(1_000_000_000))

			c := mocks.NewClient(t)
			c.EXPECT().Batch(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, elems rpc.Elements) error {
				require.Equal(t, rpc.MethodETHEstimateGas, elems.GetMethod(0))
				return fmt.Errorf("rpc: %s: %w", rpc.MethodETHEstimateGas, &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: data})
			}).Once()

			signed, err := tc.send(NewWrapper(c), bind.NewTransactOptions(key, tmpl))
			require.ErrorIs(t, err, tc.want)
			require.ErrorContains(t, err, "vrf: ")
			require.Nil(t, signed)
		})
	}
}

func TestWrapperMethodsRejectInvalidRequestAndOptionsWithoutRPC(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	wrapper := types.MustNewAddressFromHex("0x7a1BaC17Ccc5b313516C5E16fb24f7659aA5ebed")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	w := NewWrapper(mocks.NewClient(t))
	ctx := t.Context()
	opts := bind.NewTransactOptions(key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil))
	one := big.NewInt(1)

	for name, call := range map[string]func() (any, error){
		"lastRequestId": func() (any, error) { return w.GetLastRequestID(ctx, nil, nil) },
		"estimateRequestPrice": func() (any, error) {
			return w.EstimateRequestPrice(ctx, nil, NewEstimateRequestPriceRequest(wrapper, 1, 1, nil))
		},
		"s_callbacks": func() (any, error) { return w.GetCallback(ctx, nil, NewRequestIDRequest(wrapper, nil)) },
		"checkPaymentMode": func() (any, error) {
			return nil, w.CheckPaymentMode(ctx, nil, NewCheckPaymentModeRequest(nil, nil, true))
		},
		"calculateRequestPrice": func() (any, error) { return w.CalculateRequestPrice(ctx, nil, NewRequestPriceRequest(nil, 1, 1)) },
		"callRequestRandomWordsInNative": func() (any, error) {
			return w.CallRequestRandomWordsInNative(ctx, bind.NewCallOptions().WithFrom(user), NewRequestRandomWordsInNativeRequest(wrapper, 1, 1, 1, nil))
		},
		"requestRandomWordsInNative": func() (any, error) {
			return w.RequestRandomWordsInNative(ctx, opts, NewRequestRandomWordsInNativeRequest(nil, 1, 1, 1, one))
		},
		"requestRandomWordsWithLink": func() (any, error) {
			return w.RequestRandomWordsWithLink(ctx, opts, NewRequestRandomWordsWithLinkRequest(wrapper, nil, 1, 1, 1, one))
		},
	} {
		_, err := call()
		require.ErrorIs(t, err, bind.ErrInvalidRequest, name)
		require.ErrorContains(t, err, "vrf: "+name+": ", name)
	}

	signed, err := w.RequestRandomWordsInNative(ctx, opts.WithValue(one), NewRequestRandomWordsInNativeRequest(wrapper, 1, 1, 1, one))
	require.Nil(t, signed)
	require.EqualError(t, err, "vrf: requestRandomWordsInNative: invalid options: value must be nil, the call sends req.Amount")

	id, err := w.CallRequestRandomWordsInNative(ctx, bind.NewCallOptions().WithFrom(user).WithValue(one), NewRequestRandomWordsInNativeRequest(wrapper, 1, 1, 1, one))
	require.Nil(t, id)
	require.EqualError(t, err, "vrf: callRequestRandomWordsInNative: invalid options: value must be nil, the call sends req.Amount")
	for _, o := range []*bind.CallOptions{nil, bind.NewCallOptions(), bind.NewCallOptions().WithFrom(types.NewAddressFromBytes(nil))} {
		id, err = w.CallRequestRandomWordsInNative(ctx, o, NewRequestRandomWordsInNativeRequest(wrapper, 1, 1, 1, one))
		require.Nil(t, id)
		require.EqualError(t, err, "vrf: callRequestRandomWordsInNative: invalid request: opts.From is unset, and the wrapper calls the sender back")
	}
}
