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

func TestGiverReadsSendCallAndDecode(t *testing.T) {
	giver := types.MustNewAddressFromHex("0x17A54b8d6D9C68e7fa1C7112AC998EA1BA51d11e")
	spoke := types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	opts := bind.NewCallOptions().WithFrom(user).WithBlock("0x1b4")
	id := big.NewInt(7)
	amount := big.NewInt(2_000)

	addrWord, err := abi.Pack(abi.NewTypes(abi.Address), user)
	require.NoError(t, err)
	boolWord, err := abi.Pack(abi.NewTypes(abi.Bool), true)
	require.NoError(t, err)
	pair, err := abi.Pack(supplyOnBehalfOfFn.Outputs(), big.NewInt(1_990), amount)
	require.NoError(t, err)
	registered, err := EncodeIsSpokeRegistered(spoke)
	require.NoError(t, err)
	supply, err := EncodeSupplyOnBehalfOf(spoke, id, amount, user)
	require.NoError(t, err)
	repay, err := EncodeRepayOnBehalfOf(spoke, id, amount, user)
	require.NoError(t, err)

	for _, tc := range []struct {
		name     string
		calldata []byte
		result   []byte
		call     func(g *GiverPositionManager) (any, error)
		want     string
	}{
		{"rescueGuardian", EncodeRescueGuardian(), addrWord, func(g *GiverPositionManager) (any, error) {
			return g.GetRescueGuardian(t.Context(), opts, NewPositionManagerRequest(giver))
		}, user.String()},
		{"isSpokeRegistered", registered, boolWord, func(g *GiverPositionManager) (any, error) {
			return g.IsSpokeRegistered(t.Context(), opts, NewIsSpokeRegisteredRequest(giver, spoke))
		}, "true"},
		{"callSupplyOnBehalfOf", supply, pair, func(g *GiverPositionManager) (any, error) {
			return g.CallSupplyOnBehalfOf(t.Context(), opts, NewSupplyOnBehalfOfRequest(giver, spoke, id, amount, user))
		}, "&{1990 2000}"},
		{"callRepayOnBehalfOf", repay, pair, func(g *GiverPositionManager) (any, error) {
			return g.CallRepayOnBehalfOf(t.Context(), opts, NewRepayOnBehalfOfRequest(giver, spoke, id, amount, user))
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
				require.Equal(t, giver.String(), call.To)
				require.Equal(t, user.String(), call.From)
				require.Equal(t, encoding.Hex.EncodePrefixed(tc.calldata), call.Data)
				require.Empty(t, call.Value)
				require.Equal(t, "0x1b4", params[1])
				*e.Result.(*string) = encoding.Hex.EncodePrefixed(tc.result)
				return nil
			}).Once()

			got, err := tc.call(NewGiverPositionManager(c))
			require.NoError(t, err)
			require.Equal(t, tc.want, fmt.Sprint(got))
		})
	}
}

func TestGiverReadsRejectMalformedResult(t *testing.T) {
	giver := types.MustNewAddressFromHex("0x17A54b8d6D9C68e7fa1C7112AC998EA1BA51d11e")
	spoke := types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	id := big.NewInt(7)
	one := big.NewInt(1)

	for _, result := range []string{"0x", "0xzz", "0x01", "not hex"} {
		t.Run(result, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				*e.Result.(*string) = result
				return nil
			}).Times(4)
			g := NewGiverPositionManagerReader(c)
			ctx := t.Context()
			opts := bind.NewCallOptions().WithFrom(user)

			for name, call := range map[string]func() (any, error){
				"rescueGuardian": func() (any, error) { return g.GetRescueGuardian(ctx, nil, NewPositionManagerRequest(giver)) },
				"isSpokeRegistered": func() (any, error) {
					return g.IsSpokeRegistered(ctx, nil, NewIsSpokeRegisteredRequest(giver, spoke))
				},
				"callSupplyOnBehalfOf": func() (any, error) {
					return g.CallSupplyOnBehalfOf(ctx, opts, NewSupplyOnBehalfOfRequest(giver, spoke, id, one, user))
				},
				"callRepayOnBehalfOf": func() (any, error) {
					return g.CallRepayOnBehalfOf(ctx, opts, NewRepayOnBehalfOfRequest(giver, spoke, id, one, user))
				},
			} {
				_, err := call()
				require.ErrorContains(t, err, "aavev4: "+name+": ", name)
			}
		})
	}
}

func TestGiverReadsMapRevertAndTransportErrors(t *testing.T) {
	giver := types.MustNewAddressFromHex("0x17A54b8d6D9C68e7fa1C7112AC998EA1BA51d11e")
	spoke := types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	opts := bind.NewCallOptions().WithFrom(user)

	unregistered := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x94918724"`)}
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(fmt.Errorf("rpc: eth_call: %w", unregistered)).Once()
	out, err := NewGiverPositionManagerReader(c).CallSupplyOnBehalfOf(t.Context(), opts, NewSupplyOnBehalfOfRequest(giver, spoke, big.NewInt(7), big.NewInt(1), user))
	require.Nil(t, out)
	require.ErrorIs(t, err, ErrSpokeNotRegistered)
	var rpcErr *rpc.ResponseError
	require.ErrorAs(t, err, &rpcErr)
	require.ErrorContains(t, err, "aavev4: callSupplyOnBehalfOf: ")

	unauthorized := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x82b42900"`)}
	c = mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(fmt.Errorf("rpc: eth_call: %w", unauthorized)).Once()
	out, err = NewGiverPositionManagerReader(c).CallRepayOnBehalfOf(t.Context(), opts, NewRepayOnBehalfOfRequest(giver, spoke, big.NewInt(7), big.NewInt(1), user))
	require.Nil(t, out)
	require.ErrorIs(t, err, ErrUnauthorized)
	require.ErrorContains(t, err, "aavev4: callRepayOnBehalfOf: ")

	dial := errors.New("dial tcp: connection refused")
	c = mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(dial).Once()
	registered, err := NewGiverPositionManagerReader(c).IsSpokeRegistered(t.Context(), nil, NewIsSpokeRegisteredRequest(giver, spoke))
	require.False(t, registered)
	require.ErrorIs(t, err, dial)
	require.False(t, errors.Is(err, ErrUnknown))
}

func TestGiverWritesSignAndSend(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	sender := core.PubkeyToAddress(key.PublicKey())
	giver := types.MustNewAddressFromHex("0x17A54b8d6D9C68e7fa1C7112AC998EA1BA51d11e")
	spoke := types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	id := big.NewInt(7)
	amount := big.NewInt(1_000_000)

	supply, err := EncodeSupplyOnBehalfOf(spoke, id, amount, user)
	require.NoError(t, err)
	repay, err := EncodeRepayOnBehalfOf(spoke, id, amount, user)
	require.NoError(t, err)

	for _, tc := range []struct {
		name     string
		calldata []byte
		send     func(g *GiverPositionManager, opts *bind.TransactOptions) (core.Transaction, error)
	}{
		{"supplyOnBehalfOf", supply, func(g *GiverPositionManager, opts *bind.TransactOptions) (core.Transaction, error) {
			return g.SupplyOnBehalfOf(t.Context(), opts, NewSupplyOnBehalfOfRequest(giver, spoke, id, amount, user))
		}},
		{"repayOnBehalfOf", repay, func(g *GiverPositionManager, opts *bind.TransactOptions) (core.Transaction, error) {
			return g.RepayOnBehalfOf(t.Context(), opts, NewRepayOnBehalfOfRequest(giver, spoke, id, amount, user))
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

			signed, err := tc.send(NewGiverPositionManager(c), bind.NewTransactOptions(key, tmpl))
			require.NoError(t, err)
			hash, err := signed.Hash()
			require.NoError(t, err)
			require.True(t, hash.Equal(core.Keccak256(raw)))
			require.Equal(t, uint64(7), signed.AddressNonce())

			decoded, err := core.DecodeTransaction(raw)
			require.NoError(t, err)
			dyn, ok := decoded.(*core.DynamicFeeTx)
			require.True(t, ok)
			require.True(t, dyn.To.Equal(giver))
			require.Zero(t, dyn.Value.Sign())
			require.Equal(t, tc.calldata, dyn.Data)
			got, err := decoded.Sender()
			require.NoError(t, err)
			require.True(t, got.Equal(sender))
		})
	}
}

func TestGiverWritesMapEstimateRevertToSentinel(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	giver := types.MustNewAddressFromHex("0x17A54b8d6D9C68e7fa1C7112AC998EA1BA51d11e")
	spoke := types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	id := big.NewInt(7)
	one := big.NewInt(1)

	for _, tc := range []struct {
		name string
		err  *abi.Error
		send func(g *GiverPositionManager, opts *bind.TransactOptions) (core.Transaction, error)
		want error
	}{
		{"supply unregistered", errSpokeNotRegistered, func(g *GiverPositionManager, opts *bind.TransactOptions) (core.Transaction, error) {
			return g.SupplyOnBehalfOf(t.Context(), opts, NewSupplyOnBehalfOfRequest(giver, spoke, id, one, user))
		}, ErrSpokeNotRegistered},
		{"supply unauthorized", errUnauthorized, func(g *GiverPositionManager, opts *bind.TransactOptions) (core.Transaction, error) {
			return g.SupplyOnBehalfOf(t.Context(), opts, NewSupplyOnBehalfOfRequest(giver, spoke, id, one, user))
		}, ErrUnauthorized},
		{"repay max", errRepayOnBehalfMaxUintNotAllowed, func(g *GiverPositionManager, opts *bind.TransactOptions) (core.Transaction, error) {
			return g.RepayOnBehalfOf(t.Context(), opts, NewRepayOnBehalfOfRequest(giver, spoke, id, one, user))
		}, ErrRepayOnBehalfMaxUintNotAllowed},
		{"repay nothing borrowed", errInvalidAmount, func(g *GiverPositionManager, opts *bind.TransactOptions) (core.Transaction, error) {
			return g.RepayOnBehalfOf(t.Context(), opts, NewRepayOnBehalfOfRequest(giver, spoke, id, one, user))
		}, ErrInvalidAmount},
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

			signed, err := tc.send(NewGiverPositionManager(c), bind.NewTransactOptions(key, tmpl))
			require.ErrorIs(t, err, tc.want)
			require.ErrorContains(t, err, "aavev4: ")
			require.Nil(t, signed)
		})
	}
}

func TestGiverWritesReturnSignedTxOnBroadcastFailure(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	giver := types.MustNewAddressFromHex("0x17A54b8d6D9C68e7fa1C7112AC998EA1BA51d11e")
	spoke := types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(1)).
		WithNonce(9).
		WithGasLimit(400_000).
		WithGasFeeCap(big.NewInt(30_000_000_000)).
		WithGasTipCap(big.NewInt(1_000_000_000))

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{Code: -32000, Message: "insufficient funds for gas * price + value"}).Twice()

	signed, err := NewGiverPositionManagerWriter(c).SupplyOnBehalfOf(t.Context(), bind.NewTransactOptions(key, tmpl), NewSupplyOnBehalfOfRequest(giver, spoke, big.NewInt(7), big.NewInt(1), user))
	require.ErrorContains(t, err, "aavev4: supplyOnBehalfOf: ")
	require.ErrorContains(t, err, "insufficient funds")
	require.NotNil(t, signed)
	require.Equal(t, uint64(9), signed.AddressNonce())
}

func TestGiverMethodsRejectInvalidRequestWithoutRPC(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	giver := types.MustNewAddressFromHex("0x17A54b8d6D9C68e7fa1C7112AC998EA1BA51d11e")
	spoke := types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	g := NewGiverPositionManager(mocks.NewClient(t))
	ctx := t.Context()
	opts := bind.NewTransactOptions(key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil))
	from := bind.NewCallOptions().WithFrom(user)
	id := big.NewInt(7)
	one := big.NewInt(1)

	for name, call := range map[string]func() (any, error){
		"rescueGuardian": func() (any, error) { return g.GetRescueGuardian(ctx, nil, nil) },
		"isSpokeRegistered": func() (any, error) {
			return g.IsSpokeRegistered(ctx, nil, NewIsSpokeRegisteredRequest(giver, nil))
		},
		"callSupplyOnBehalfOf": func() (any, error) {
			return g.CallSupplyOnBehalfOf(ctx, from, NewSupplyOnBehalfOfRequest(giver, spoke, id, big.NewInt(0), user))
		},
		"callRepayOnBehalfOf": func() (any, error) {
			return g.CallRepayOnBehalfOf(ctx, from, NewRepayOnBehalfOfRequest(giver, spoke, id, MaxAmount(), user))
		},
		"supplyOnBehalfOf": func() (any, error) {
			return g.SupplyOnBehalfOf(ctx, opts, NewSupplyOnBehalfOfRequest(giver, spoke, id, one, nil))
		},
		"repayOnBehalfOf": func() (any, error) {
			return g.RepayOnBehalfOf(ctx, opts, NewRepayOnBehalfOfRequest(types.NewAddressFromBytes(nil), spoke, id, one, user))
		},
	} {
		_, err := call()
		require.ErrorIs(t, err, bind.ErrInvalidRequest, name)
		require.ErrorContains(t, err, "aavev4: "+name+": ", name)
	}
}

func TestGiverRejectsValueAndMissingFromWithoutRPC(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	giver := types.MustNewAddressFromHex("0x17A54b8d6D9C68e7fa1C7112AC998EA1BA51d11e")
	spoke := types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	ctx := t.Context()
	g := NewGiverPositionManager(mocks.NewClient(t))
	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)
	id := big.NewInt(7)
	one := big.NewInt(1)

	for _, tc := range []struct {
		name string
		send func(opts *bind.TransactOptions) (core.Transaction, error)
	}{
		{"supplyOnBehalfOf", func(opts *bind.TransactOptions) (core.Transaction, error) {
			return g.SupplyOnBehalfOf(ctx, opts, NewSupplyOnBehalfOfRequest(giver, spoke, id, one, user))
		}},
		{"repayOnBehalfOf", func(opts *bind.TransactOptions) (core.Transaction, error) {
			return g.RepayOnBehalfOf(ctx, opts, NewRepayOnBehalfOfRequest(giver, spoke, id, one, user))
		}},
	} {
		signed, err := tc.send(bind.NewTransactOptions(key, tmpl).WithValue(one))
		require.Nil(t, signed, tc.name)
		require.ErrorIs(t, err, bind.ErrInvalidRequest, tc.name)
		require.EqualError(t, err, "aavev4: "+tc.name+": invalid request: value 1 sent to a nonpayable function", tc.name)
	}

	for _, tc := range []struct {
		name string
		call func(opts *bind.CallOptions) (*ActionResult, error)
	}{
		{"callSupplyOnBehalfOf", func(opts *bind.CallOptions) (*ActionResult, error) {
			return g.CallSupplyOnBehalfOf(ctx, opts, NewSupplyOnBehalfOfRequest(giver, spoke, id, one, user))
		}},
		{"callRepayOnBehalfOf", func(opts *bind.CallOptions) (*ActionResult, error) {
			return g.CallRepayOnBehalfOf(ctx, opts, NewRepayOnBehalfOfRequest(giver, spoke, id, one, user))
		}},
	} {
		out, err := tc.call(bind.NewCallOptions().WithFrom(user).WithValue(one))
		require.Nil(t, out, tc.name)
		require.EqualError(t, err, "aavev4: "+tc.name+": invalid request: value 1 sent to a nonpayable function", tc.name)
		for _, opts := range []*bind.CallOptions{nil, bind.NewCallOptions(), bind.NewCallOptions().WithFrom(types.NewAddressFromBytes(nil))} {
			out, err = tc.call(opts)
			require.Nil(t, out, tc.name)
			require.ErrorIs(t, err, bind.ErrInvalidRequest, tc.name)
			require.EqualError(t, err, "aavev4: "+tc.name+": invalid request: opts.From is unset, and the position manager would act for the zero address", tc.name)
		}
	}
}

func TestGiverIntentWritesSignAndSend(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	sender := core.PubkeyToAddress(key.PublicKey())
	giver := types.MustNewAddressFromHex("0x17A54b8d6D9C68e7fa1C7112AC998EA1BA51d11e")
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
		send     func(x *GiverPositionManager, opts *bind.TransactOptions) (core.Transaction, error)
	}{
		{"setSelfAsUserPositionManagerWithSig", calldata0, func(x *GiverPositionManager, opts *bind.TransactOptions) (core.Transaction, error) {
			return x.SetSelfAsUserPositionManagerWithSig(t.Context(), opts, NewSetSelfAsUserPositionManagerWithSigRequest(giver, spoke, user, true, nonce, deadline, sig))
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

			signed, err := tc.send(NewGiverPositionManager(c), bind.NewTransactOptions(key, tmpl))
			require.NoError(t, err)
			decoded, err := core.DecodeTransaction(raw)
			require.NoError(t, err)
			hash, err := signed.Hash()
			require.NoError(t, err)
			require.True(t, hash.Equal(core.Keccak256(raw)))
			dyn, ok := decoded.(*core.DynamicFeeTx)
			require.True(t, ok)
			require.True(t, dyn.To.Equal(giver))
			require.Zero(t, dyn.Value.Sign())
			require.Equal(t, tc.calldata, dyn.Data)
			got, err := decoded.Sender()
			require.NoError(t, err)
			require.True(t, got.Equal(sender))
		})
	}
}

func TestGiverIntentMethodsRejectInvalidRequestAndValueWithoutRPC(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	giver := types.MustNewAddressFromHex("0x17A54b8d6D9C68e7fa1C7112AC998EA1BA51d11e")
	spoke := types.MustNewAddressFromHex("0x435272CefF93a1E657E8ABfdf0A13e95900A3a56")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	sig := []byte{0xab, 0xcd}
	x := NewGiverPositionManager(mocks.NewClient(t))
	ctx := t.Context()
	opts := bind.NewTransactOptions(key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil))
	one := big.NewInt(1)

	for name, call := range map[string]func() (any, error){
		"setSelfAsUserPositionManagerWithSig": func() (any, error) {
			return x.SetSelfAsUserPositionManagerWithSig(ctx, opts, NewSetSelfAsUserPositionManagerWithSigRequest(giver, nil, user, true, one, one, sig))
		},
	} {
		_, err := call()
		require.ErrorIs(t, err, bind.ErrInvalidRequest, name)
		require.ErrorContains(t, err, "aavev4: "+name+": ", name)
	}

	opts = opts.WithValue(one)
	for name, send := range map[string]func() (any, error){
		"setSelfAsUserPositionManagerWithSig": func() (any, error) {
			return x.SetSelfAsUserPositionManagerWithSig(ctx, opts, NewSetSelfAsUserPositionManagerWithSigRequest(giver, spoke, user, true, one, one, sig))
		},
	} {
		_, err := send()
		require.EqualError(t, err, "aavev4: "+name+": invalid request: value 1 sent to a nonpayable function", name)
	}
}
