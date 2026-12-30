package lido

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
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestWstETHUintReadsSendCallAndDecode(t *testing.T) {
	wsteth := types.MustNewAddressFromHex("0x7f39C581F595B53c5cb19bD0b3f8dA6c935E2Ca0")
	user := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	opts := bind.NewCallOptions().WithFrom(user).WithBlock("latest")
	word, err := abi.Pack(abi.NewTypes(abi.Uint256), big.NewInt(1253211727983050187))
	require.NoError(t, err)

	for _, tc := range []struct {
		name     string
		calldata string
		call     func(r *WstETHReader) (*big.Int, error)
	}{
		{"getWstETHByStETH", "0xb0e3890000000000000000000000000000000000000000000000000000000000000003e8", func(r *WstETHReader) (*big.Int, error) {
			return r.GetWstETHByStETH(t.Context(), opts, NewWrapRequest(wsteth, big.NewInt(1000)))
		}},
		{"getStETHByWstETH", "0xbb2952fc00000000000000000000000000000000000000000000000000000000000003e8", func(r *WstETHReader) (*big.Int, error) {
			return r.GetStETHByWstETH(t.Context(), opts, NewUnwrapRequest(wsteth, big.NewInt(1000)))
		}},
		{"stEthPerToken", "0x035faf82", func(r *WstETHReader) (*big.Int, error) {
			return r.StEthPerToken(t.Context(), opts, NewWstETHRequest(wsteth))
		}},
		{"tokensPerStEth", "0x9576a0c8", func(r *WstETHReader) (*big.Int, error) {
			return r.TokensPerStEth(t.Context(), opts, NewWstETHRequest(wsteth))
		}},
		{"wrap", "0xea598cb000000000000000000000000000000000000000000000000000000000000003e8", func(r *WstETHReader) (*big.Int, error) {
			return r.CallWrap(t.Context(), opts, NewWrapRequest(wsteth, big.NewInt(1000)))
		}},
		{"unwrap", "0xde0e9a3e00000000000000000000000000000000000000000000000000000000000003e8", func(r *WstETHReader) (*big.Int, error) {
			return r.CallUnwrap(t.Context(), opts, NewUnwrapRequest(wsteth, big.NewInt(1000)))
		}},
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
				require.Equal(t, wsteth.String(), call.To)
				require.Equal(t, user.String(), call.From)
				require.Equal(t, tc.calldata, call.Data)
				require.Equal(t, "latest", params[1])
				*e.Result.(*string) = encoding.Hex.EncodePrefixed(word)
				return nil
			}).Once()

			got, err := tc.call(NewWstETHReader(c))
			require.NoError(t, err)
			require.Equal(t, "1253211727983050187", got.String())
		})
	}
}

func TestWstETHStETHRead(t *testing.T) {
	wsteth := types.MustNewAddressFromHex("0x7f39C581F595B53c5cb19bD0b3f8dA6c935E2Ca0")
	steth := types.MustNewAddressFromHex("0xae7ab96520DE3A18E5e111B5EaAb095312D7fE84")
	word, err := abi.Pack(abi.NewTypes(abi.Address), steth)
	require.NoError(t, err)

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		call := e.Params.([]any)[0].(*rpc.CallArgs)
		require.Equal(t, wsteth.String(), call.To)
		require.Equal(t, "0xc1fe3e48", call.Data)
		*e.Result.(*string) = encoding.Hex.EncodePrefixed(word)
		return nil
	}).Once()

	got, err := NewWstETHReader(c).StETH(t.Context(), nil, NewWstETHRequest(wsteth))
	require.NoError(t, err)
	require.True(t, got.Equal(steth))
}

func TestWstETHReadsRejectInvalidRequestWithoutRPC(t *testing.T) {
	r := NewWstETHReader(mocks.NewClient(t))
	ctx := t.Context()

	for name, call := range map[string]func() (any, error){
		"getWstETHByStETH": func() (any, error) { return r.GetWstETHByStETH(ctx, nil, &WrapRequest{}) },
		"getStETHByWstETH": func() (any, error) { return r.GetStETHByWstETH(ctx, nil, &UnwrapRequest{}) },
		"stEthPerToken":    func() (any, error) { return r.StEthPerToken(ctx, nil, &WstETHRequest{}) },
		"tokensPerStEth":   func() (any, error) { return r.TokensPerStEth(ctx, nil, &WstETHRequest{}) },
		"stETH":            func() (any, error) { return r.StETH(ctx, nil, &WstETHRequest{}) },
		"wrap":             func() (any, error) { return r.CallWrap(ctx, nil, &WrapRequest{}) },
		"unwrap":           func() (any, error) { return r.CallUnwrap(ctx, nil, &UnwrapRequest{}) },
	} {
		_, err := call()
		require.ErrorIs(t, err, bind.ErrInvalidRequest, name)
		require.EqualError(t, err, "lido: "+name+": invalid request: contract is nil", name)
	}
}

func TestWstETHReadsRejectMalformedResult(t *testing.T) {
	wsteth := types.MustNewAddressFromHex("0x7f39C581F595B53c5cb19bD0b3f8dA6c935E2Ca0")

	for _, result := range []string{"0x", "0xzz", "0x01", "not hex"} {
		t.Run(result, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				*e.Result.(*string) = result
				return nil
			}).Times(3)
			r := NewWstETHReader(c)

			for name, call := range map[string]func() (any, error){
				"stEthPerToken": func() (any, error) { return r.StEthPerToken(t.Context(), nil, NewWstETHRequest(wsteth)) },
				"stETH":         func() (any, error) { return r.StETH(t.Context(), nil, NewWstETHRequest(wsteth)) },
				"wrap": func() (any, error) {
					return r.CallWrap(t.Context(), bind.NewCallOptions().WithFrom(wsteth), NewWrapRequest(wsteth, big.NewInt(1)))
				},
			} {
				_, err := call()
				require.ErrorContains(t, err, "lido: "+name+": ", name)
			}
		})
	}
}

func TestWstETHReadsMapRevertAndKeepTransportErrors(t *testing.T) {
	wsteth := types.MustNewAddressFromHex("0x7f39C581F595B53c5cb19bD0b3f8dA6c935E2Ca0")
	packed, err := abi.Pack(abi.NewTypes(abi.String), "wstETH: can't wrap zero stETH")
	require.NoError(t, err)
	data := encoding.Hex.EncodePrefixed(append([]byte{0x08, 0xc3, 0x79, 0xa0}, packed...))

	revert := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"` + data + `"`)}
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(fmt.Errorf("rpc: eth_call: %w", revert)).Once()
	minted, err := NewWstETHReader(c).CallWrap(t.Context(), bind.NewCallOptions().WithFrom(wsteth), NewWrapRequest(wsteth, big.NewInt(0)))
	require.Nil(t, minted)
	require.ErrorIs(t, err, ErrZeroAmount)
	require.ErrorIs(t, err, revert)
	require.ErrorContains(t, err, "lido: wrap: zero amount: ")

	dial := errors.New("dial tcp: connection refused")
	c = mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(dial).Once()
	rate, err := NewWstETHReader(c).StEthPerToken(t.Context(), nil, NewWstETHRequest(wsteth))
	require.Nil(t, rate)
	require.ErrorIs(t, err, dial)
	require.NotErrorIs(t, err, ErrUnknown)
}

func TestWstETHWritesSignAndSend(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0x11d0))
	require.NoError(t, err)
	sender := core.PubkeyToAddress(key.PublicKey())
	wsteth := types.MustNewAddressFromHex("0x7f39C581F595B53c5cb19bD0b3f8dA6c935E2Ca0")
	wrapData, err := EncodeWrap(big.NewInt(1000))
	require.NoError(t, err)
	unwrapData, err := EncodeUnwrap(big.NewInt(1000))
	require.NoError(t, err)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(1)).
		WithNonce(6).
		WithGasLimit(150_000).
		WithGasFeeCap(big.NewInt(2_000_000_000)).
		WithGasTipCap(big.NewInt(100_000_000))

	for _, tc := range []struct {
		name string
		data []byte
		send func(w *WstETH) (core.Transaction, error)
	}{
		{"wrap", wrapData, func(w *WstETH) (core.Transaction, error) {
			return w.Wrap(t.Context(), bind.NewTransactOptions(key, tmpl), NewWrapRequest(wsteth, big.NewInt(1000)))
		}},
		{"unwrap", unwrapData, func(w *WstETH) (core.Transaction, error) {
			return w.Unwrap(t.Context(), bind.NewTransactOptions(key, tmpl), NewUnwrapRequest(wsteth, big.NewInt(1000)))
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var raw []byte
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				require.Equal(t, rpc.MethodETHSendRawTransaction, e.Method)
				raw, err = encoding.Hex.Decode(e.Params.([]any)[0].(string))
				require.NoError(t, err)
				*e.Result.(*string) = core.Keccak256(raw).String()
				return nil
			}).Once()

			signed, err := tc.send(NewWstETH(c))
			require.NoError(t, err)
			hash, err := signed.Hash()
			require.NoError(t, err)
			require.True(t, hash.Equal(core.Keccak256(raw)))

			decoded, err := core.DecodeTransaction(raw)
			require.NoError(t, err)
			dyn, ok := decoded.(*core.DynamicFeeTx)
			require.True(t, ok)
			require.True(t, dyn.To.Equal(wsteth))
			require.Equal(t, "0", dyn.Value.String())
			require.Equal(t, tc.data, dyn.Data)
			got, err := decoded.Sender()
			require.NoError(t, err)
			require.True(t, got.Equal(sender))
		})
	}
}

func TestWstETHWritesRejectWithoutRPC(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0x11d0))
	require.NoError(t, err)
	wsteth := types.MustNewAddressFromHex("0x7f39C581F595B53c5cb19bD0b3f8dA6c935E2Ca0")
	w := NewWstETHWriter(mocks.NewClient(t))
	ctx := t.Context()

	for _, tc := range []struct {
		send func() (core.Transaction, error)
		is   error
		want string
	}{
		{func() (core.Transaction, error) { return w.Wrap(ctx, nil, NewWrapRequest(wsteth, nil)) }, bind.ErrInvalidRequest, "lido: wrap: invalid request: amount is nil"},
		{func() (core.Transaction, error) {
			return w.Wrap(ctx, bind.NewTransactOptions(key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)).WithValue(big.NewInt(1)), NewWrapRequest(wsteth, big.NewInt(1)))
		}, bind.ErrInvalidRequest, "lido: wrap: invalid request: value 1 sent to a nonpayable function"},
		{func() (core.Transaction, error) { return w.Wrap(ctx, nil, NewWrapRequest(wsteth, big.NewInt(1))) }, bind.ErrInvalidOptions, "lido: wrap: bind: transact: invalid options: options is nil"},
		{func() (core.Transaction, error) { return w.Unwrap(ctx, nil, nil) }, bind.ErrInvalidRequest, "lido: unwrap: invalid request: request is nil"},
		{func() (core.Transaction, error) {
			return w.Unwrap(ctx, bind.NewTransactOptions(key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)).WithValue(big.NewInt(3)), NewUnwrapRequest(wsteth, big.NewInt(1)))
		}, bind.ErrInvalidRequest, "lido: unwrap: invalid request: value 3 sent to a nonpayable function"},
	} {
		signed, err := tc.send()
		require.Nil(t, signed, tc.want)
		require.ErrorIs(t, err, tc.is, tc.want)
		require.EqualError(t, err, tc.want)
	}
}

func TestWstETHWritesMapEstimateRevert(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0x11d0))
	require.NoError(t, err)
	wsteth := types.MustNewAddressFromHex("0x7f39C581F595B53c5cb19bD0b3f8dA6c935E2Ca0")

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(1)).
		WithNonce(7).
		WithGasFeeCap(big.NewInt(2_000_000_000)).
		WithGasTipCap(big.NewInt(100_000_000))

	for _, tc := range []struct {
		reason string
		want   error
		send   func(w *WstETHWriter) (core.Transaction, error)
	}{
		{"ALLOWANCE_EXCEEDED", erc20.ErrInsufficientAllowance, func(w *WstETHWriter) (core.Transaction, error) {
			return w.Wrap(t.Context(), bind.NewTransactOptions(key, tmpl), NewWrapRequest(wsteth, big.NewInt(1)))
		}},
		{"wstETH: zero amount unwrap not allowed", ErrZeroAmount, func(w *WstETHWriter) (core.Transaction, error) {
			return w.Unwrap(t.Context(), bind.NewTransactOptions(key, tmpl), NewUnwrapRequest(wsteth, big.NewInt(0)))
		}},
		{"ERC20: burn amount exceeds balance", erc20.ErrInsufficientBalance, func(w *WstETHWriter) (core.Transaction, error) {
			return w.Unwrap(t.Context(), bind.NewTransactOptions(key, tmpl), NewUnwrapRequest(wsteth, big.NewInt(1)))
		}},
	} {
		packed, err := abi.Pack(abi.NewTypes(abi.String), tc.reason)
		require.NoError(t, err)
		revert := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"` + encoding.Hex.EncodePrefixed(append([]byte{0x08, 0xc3, 0x79, 0xa0}, packed...)) + `"`)}
		c := mocks.NewClient(t)
		c.EXPECT().Batch(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, elems rpc.Elements) error {
			require.Equal(t, rpc.MethodETHEstimateGas, elems.GetMethod(0))
			return fmt.Errorf("rpc: %s: %w", rpc.MethodETHEstimateGas, revert)
		}).Once()

		signed, err := tc.send(NewWstETHWriter(c))
		require.Nil(t, signed, tc.reason)
		require.ErrorIs(t, err, tc.want, tc.reason)
		require.ErrorIs(t, err, revert, tc.reason)
	}
}

func TestWstETHReturnsSignedTxOnBroadcastFailure(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0x11d0))
	require.NoError(t, err)
	wsteth := types.MustNewAddressFromHex("0x7f39C581F595B53c5cb19bD0b3f8dA6c935E2Ca0")

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(1)).
		WithNonce(11).
		WithGasLimit(150_000).
		WithGasFeeCap(big.NewInt(2_000_000_000)).
		WithGasTipCap(big.NewInt(100_000_000))

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{Code: -32000, Message: "nonce too low"}).Twice()

	signed, err := NewWstETHWriter(c).Wrap(t.Context(), bind.NewTransactOptions(key, tmpl), NewWrapRequest(wsteth, big.NewInt(1)))
	require.ErrorContains(t, err, "lido: wrap: ")
	require.ErrorContains(t, err, "nonce too low")
	require.NotNil(t, signed)
	require.Equal(t, uint64(11), signed.AddressNonce())
}
