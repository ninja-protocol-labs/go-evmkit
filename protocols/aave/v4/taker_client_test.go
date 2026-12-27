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

func TestTakerReadsSendCallAndDecode(t *testing.T) {
	taker := types.MustNewAddressFromHex("0x6c044c0D3801499bCAbfAd458B70880bc518e9F7")
	spoke := types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	opts := bind.NewCallOptions().WithFrom(user).WithBlock("0x1b4")
	id := big.NewInt(7)
	amount := big.NewInt(2_000)

	addrWord, err := abi.Pack(abi.NewTypes(abi.Address), user)
	require.NoError(t, err)
	boolWord, err := abi.Pack(abi.NewTypes(abi.Bool), false)
	require.NoError(t, err)
	uintWord, err := abi.Pack(abi.NewTypes(abi.Uint256), big.NewInt(1_500))
	require.NoError(t, err)
	pair, err := abi.Pack(withdrawOnBehalfOfFn.Outputs(), big.NewInt(1_990), amount)
	require.NoError(t, err)
	registered, err := EncodeIsSpokeRegistered(spoke)
	require.NoError(t, err)
	withdrawAllowance, err := EncodeWithdrawAllowance(spoke, id, user, user)
	require.NoError(t, err)
	borrowAllowance, err := EncodeBorrowAllowance(spoke, id, user, user)
	require.NoError(t, err)
	withdraw, err := EncodeWithdrawOnBehalfOf(spoke, id, amount, user)
	require.NoError(t, err)
	borrow, err := EncodeBorrowOnBehalfOf(spoke, id, amount, user)
	require.NoError(t, err)

	for _, tc := range []struct {
		name     string
		calldata []byte
		result   []byte
		call     func(k *TakerPositionManager) (any, error)
		want     string
	}{
		{"rescueGuardian", EncodeRescueGuardian(), addrWord, func(k *TakerPositionManager) (any, error) {
			return k.GetRescueGuardian(t.Context(), opts, NewPositionManagerRequest(taker))
		}, user.String()},
		{"isSpokeRegistered", registered, boolWord, func(k *TakerPositionManager) (any, error) {
			return k.IsSpokeRegistered(t.Context(), opts, NewIsSpokeRegisteredRequest(taker, spoke))
		}, "false"},
		{"withdrawAllowance", withdrawAllowance, uintWord, func(k *TakerPositionManager) (any, error) {
			return k.GetWithdrawAllowance(t.Context(), opts, NewTakerAllowanceRequest(taker, spoke, id, user, user))
		}, "1500"},
		{"borrowAllowance", borrowAllowance, uintWord, func(k *TakerPositionManager) (any, error) {
			return k.GetBorrowAllowance(t.Context(), opts, NewTakerAllowanceRequest(taker, spoke, id, user, user))
		}, "1500"},
		{"callWithdrawOnBehalfOf", withdraw, pair, func(k *TakerPositionManager) (any, error) {
			return k.CallWithdrawOnBehalfOf(t.Context(), opts, NewWithdrawOnBehalfOfRequest(taker, spoke, id, amount, user))
		}, "&{1990 2000}"},
		{"callBorrowOnBehalfOf", borrow, pair, func(k *TakerPositionManager) (any, error) {
			return k.CallBorrowOnBehalfOf(t.Context(), opts, NewBorrowOnBehalfOfRequest(taker, spoke, id, amount, user))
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
				require.Equal(t, taker.String(), call.To)
				require.Equal(t, user.String(), call.From)
				require.Equal(t, encoding.Hex.EncodePrefixed(tc.calldata), call.Data)
				require.Empty(t, call.Value)
				require.Equal(t, "0x1b4", params[1])
				*e.Result.(*string) = encoding.Hex.EncodePrefixed(tc.result)
				return nil
			}).Once()

			got, err := tc.call(NewTakerPositionManager(c))
			require.NoError(t, err)
			require.Equal(t, tc.want, fmt.Sprint(got))
		})
	}
}

func TestTakerReadsRejectMalformedResult(t *testing.T) {
	taker := types.MustNewAddressFromHex("0x6c044c0D3801499bCAbfAd458B70880bc518e9F7")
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
			}).Times(6)
			k := NewTakerPositionManagerReader(c)
			ctx := t.Context()
			opts := bind.NewCallOptions().WithFrom(user)

			for name, call := range map[string]func() (any, error){
				"rescueGuardian": func() (any, error) { return k.GetRescueGuardian(ctx, nil, NewPositionManagerRequest(taker)) },
				"isSpokeRegistered": func() (any, error) {
					return k.IsSpokeRegistered(ctx, nil, NewIsSpokeRegisteredRequest(taker, spoke))
				},
				"withdrawAllowance": func() (any, error) {
					return k.GetWithdrawAllowance(ctx, nil, NewTakerAllowanceRequest(taker, spoke, id, user, user))
				},
				"borrowAllowance": func() (any, error) {
					return k.GetBorrowAllowance(ctx, nil, NewTakerAllowanceRequest(taker, spoke, id, user, user))
				},
				"callWithdrawOnBehalfOf": func() (any, error) {
					return k.CallWithdrawOnBehalfOf(ctx, opts, NewWithdrawOnBehalfOfRequest(taker, spoke, id, one, user))
				},
				"callBorrowOnBehalfOf": func() (any, error) {
					return k.CallBorrowOnBehalfOf(ctx, opts, NewBorrowOnBehalfOfRequest(taker, spoke, id, one, user))
				},
			} {
				_, err := call()
				require.ErrorContains(t, err, "aavev4: "+name+": ", name)
			}
		})
	}
}

func TestTakerReadsMapRevertAndTransportErrors(t *testing.T) {
	taker := types.MustNewAddressFromHex("0x6c044c0D3801499bCAbfAd458B70880bc518e9F7")
	spoke := types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	opts := bind.NewCallOptions().WithFrom(user)

	args, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint256), big.NewInt(0), big.NewInt(1))
	require.NoError(t, err)
	sel := errInsufficientWithdrawAllowance.Selector()
	short := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"` + encoding.Hex.EncodePrefixed(append(sel[:], args...)) + `"`)}
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(fmt.Errorf("rpc: eth_call: %w", short)).Once()
	out, err := NewTakerPositionManagerReader(c).CallWithdrawOnBehalfOf(t.Context(), opts, NewWithdrawOnBehalfOfRequest(taker, spoke, big.NewInt(7), big.NewInt(1), user))
	require.Nil(t, out)
	require.ErrorIs(t, err, ErrInsufficientWithdrawAllowance)
	var rpcErr *rpc.ResponseError
	require.ErrorAs(t, err, &rpcErr)
	require.ErrorContains(t, err, "aavev4: callWithdrawOnBehalfOf: ")

	sel = errInsufficientBorrowAllowance.Selector()
	short = &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"` + encoding.Hex.EncodePrefixed(append(sel[:], args...)) + `"`)}
	c = mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(fmt.Errorf("rpc: eth_call: %w", short)).Once()
	out, err = NewTakerPositionManagerReader(c).CallBorrowOnBehalfOf(t.Context(), opts, NewBorrowOnBehalfOfRequest(taker, spoke, big.NewInt(7), big.NewInt(1), user))
	require.Nil(t, out)
	require.ErrorIs(t, err, ErrInsufficientBorrowAllowance)
	require.ErrorContains(t, err, "aavev4: callBorrowOnBehalfOf: ")

	dial := errors.New("dial tcp: connection refused")
	c = mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(dial).Once()
	allowance, err := NewTakerPositionManagerReader(c).GetBorrowAllowance(t.Context(), nil, NewTakerAllowanceRequest(taker, spoke, big.NewInt(7), user, user))
	require.Nil(t, allowance)
	require.ErrorIs(t, err, dial)
	require.False(t, errors.Is(err, ErrUnknown))
}

func TestTakerWritesSignAndSend(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	sender := core.PubkeyToAddress(key.PublicKey())
	taker := types.MustNewAddressFromHex("0x6c044c0D3801499bCAbfAd458B70880bc518e9F7")
	spoke := types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	id := big.NewInt(7)
	amount := big.NewInt(1_000_000)

	approveWithdraw, err := EncodeApproveWithdraw(spoke, id, user, amount)
	require.NoError(t, err)
	approveBorrow, err := EncodeApproveBorrow(spoke, id, user, big.NewInt(0))
	require.NoError(t, err)
	renounceWithdraw, err := EncodeRenounceWithdrawAllowance(spoke, id, user)
	require.NoError(t, err)
	renounceBorrow, err := EncodeRenounceBorrowAllowance(spoke, id, user)
	require.NoError(t, err)
	withdraw, err := EncodeWithdrawOnBehalfOf(spoke, id, MaxAmount(), user)
	require.NoError(t, err)
	borrow, err := EncodeBorrowOnBehalfOf(spoke, id, amount, user)
	require.NoError(t, err)

	for _, tc := range []struct {
		name     string
		calldata []byte
		send     func(k *TakerPositionManager, opts *bind.TransactOptions) (core.Transaction, error)
	}{
		{"approveWithdraw", approveWithdraw, func(k *TakerPositionManager, opts *bind.TransactOptions) (core.Transaction, error) {
			return k.ApproveWithdraw(t.Context(), opts, NewApproveWithdrawRequest(taker, spoke, id, user, amount))
		}},
		{"approveBorrow", approveBorrow, func(k *TakerPositionManager, opts *bind.TransactOptions) (core.Transaction, error) {
			return k.ApproveBorrow(t.Context(), opts, NewApproveBorrowRequest(taker, spoke, id, user, big.NewInt(0)))
		}},
		{"renounceWithdrawAllowance", renounceWithdraw, func(k *TakerPositionManager, opts *bind.TransactOptions) (core.Transaction, error) {
			return k.RenounceWithdrawAllowance(t.Context(), opts, NewRenounceWithdrawAllowanceRequest(taker, spoke, id, user))
		}},
		{"renounceBorrowAllowance", renounceBorrow, func(k *TakerPositionManager, opts *bind.TransactOptions) (core.Transaction, error) {
			return k.RenounceBorrowAllowance(t.Context(), opts, NewRenounceBorrowAllowanceRequest(taker, spoke, id, user))
		}},
		{"withdrawOnBehalfOf", withdraw, func(k *TakerPositionManager, opts *bind.TransactOptions) (core.Transaction, error) {
			return k.WithdrawOnBehalfOf(t.Context(), opts, NewWithdrawOnBehalfOfRequest(taker, spoke, id, MaxAmount(), user))
		}},
		{"borrowOnBehalfOf", borrow, func(k *TakerPositionManager, opts *bind.TransactOptions) (core.Transaction, error) {
			return k.BorrowOnBehalfOf(t.Context(), opts, NewBorrowOnBehalfOfRequest(taker, spoke, id, amount, user))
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

			signed, err := tc.send(NewTakerPositionManager(c), bind.NewTransactOptions(key, tmpl))
			require.NoError(t, err)
			hash, err := signed.Hash()
			require.NoError(t, err)
			require.True(t, hash.Equal(core.Keccak256(raw)))

			decoded, err := core.DecodeTransaction(raw)
			require.NoError(t, err)
			dyn, ok := decoded.(*core.DynamicFeeTx)
			require.True(t, ok)
			require.True(t, dyn.To.Equal(taker))
			require.Zero(t, dyn.Value.Sign())
			require.Equal(t, tc.calldata, dyn.Data)
			got, err := decoded.Sender()
			require.NoError(t, err)
			require.True(t, got.Equal(sender))
		})
	}
}

func TestTakerWritesMapEstimateRevertToSentinel(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	taker := types.MustNewAddressFromHex("0x6c044c0D3801499bCAbfAd458B70880bc518e9F7")
	spoke := types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	id := big.NewInt(7)
	one := big.NewInt(1)

	for _, tc := range []struct {
		name string
		err  *abi.Error
		send func(k *TakerPositionManager, opts *bind.TransactOptions) (core.Transaction, error)
		want error
	}{
		{"approve unregistered", errSpokeNotRegistered, func(k *TakerPositionManager, opts *bind.TransactOptions) (core.Transaction, error) {
			return k.ApproveWithdraw(t.Context(), opts, NewApproveWithdrawRequest(taker, spoke, id, user, one))
		}, ErrSpokeNotRegistered},
		{"renounce unregistered", errSpokeNotRegistered, func(k *TakerPositionManager, opts *bind.TransactOptions) (core.Transaction, error) {
			return k.RenounceBorrowAllowance(t.Context(), opts, NewRenounceBorrowAllowanceRequest(taker, spoke, id, user))
		}, ErrSpokeNotRegistered},
		{"withdraw over allowance", errInsufficientWithdrawAllowance, func(k *TakerPositionManager, opts *bind.TransactOptions) (core.Transaction, error) {
			return k.WithdrawOnBehalfOf(t.Context(), opts, NewWithdrawOnBehalfOfRequest(taker, spoke, id, one, user))
		}, ErrInsufficientWithdrawAllowance},
		{"borrow unhealthy", errHealthFactorBelowThreshold, func(k *TakerPositionManager, opts *bind.TransactOptions) (core.Transaction, error) {
			return k.BorrowOnBehalfOf(t.Context(), opts, NewBorrowOnBehalfOfRequest(taker, spoke, id, one, user))
		}, ErrHealthFactorBelowThreshold},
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

			signed, err := tc.send(NewTakerPositionManager(c), bind.NewTransactOptions(key, tmpl))
			require.ErrorIs(t, err, tc.want)
			require.ErrorContains(t, err, "aavev4: ")
			require.Nil(t, signed)
		})
	}
}

func TestTakerMethodsRejectInvalidRequestWithoutRPC(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	taker := types.MustNewAddressFromHex("0x6c044c0D3801499bCAbfAd458B70880bc518e9F7")
	spoke := types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	k := NewTakerPositionManager(mocks.NewClient(t))
	ctx := t.Context()
	opts := bind.NewTransactOptions(key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil))
	from := bind.NewCallOptions().WithFrom(user)
	id := big.NewInt(7)
	one := big.NewInt(1)

	for name, call := range map[string]func() (any, error){
		"rescueGuardian":    func() (any, error) { return k.GetRescueGuardian(ctx, nil, NewPositionManagerRequest(nil)) },
		"isSpokeRegistered": func() (any, error) { return k.IsSpokeRegistered(ctx, nil, nil) },
		"withdrawAllowance": func() (any, error) {
			return k.GetWithdrawAllowance(ctx, nil, NewTakerAllowanceRequest(taker, spoke, id, nil, user))
		},
		"borrowAllowance": func() (any, error) {
			return k.GetBorrowAllowance(ctx, nil, NewTakerAllowanceRequest(taker, spoke, nil, user, user))
		},
		"callWithdrawOnBehalfOf": func() (any, error) {
			return k.CallWithdrawOnBehalfOf(ctx, from, NewWithdrawOnBehalfOfRequest(taker, spoke, id, big.NewInt(0), user))
		},
		"callBorrowOnBehalfOf": func() (any, error) { return k.CallBorrowOnBehalfOf(ctx, from, nil) },
		"approveWithdraw": func() (any, error) {
			return k.ApproveWithdraw(ctx, opts, NewApproveWithdrawRequest(taker, spoke, id, nil, one))
		},
		"approveBorrow": func() (any, error) {
			return k.ApproveBorrow(ctx, opts, NewApproveBorrowRequest(taker, spoke, id, user, nil))
		},
		"renounceWithdrawAllowance": func() (any, error) {
			return k.RenounceWithdrawAllowance(ctx, opts, NewRenounceWithdrawAllowanceRequest(taker, nil, id, user))
		},
		"renounceBorrowAllowance": func() (any, error) {
			return k.RenounceBorrowAllowance(ctx, opts, NewRenounceBorrowAllowanceRequest(taker, spoke, id, types.NewAddressFromBytes(nil)))
		},
		"withdrawOnBehalfOf": func() (any, error) {
			return k.WithdrawOnBehalfOf(ctx, opts, NewWithdrawOnBehalfOfRequest(nil, spoke, id, one, user))
		},
		"borrowOnBehalfOf": func() (any, error) {
			return k.BorrowOnBehalfOf(ctx, opts, NewBorrowOnBehalfOfRequest(taker, spoke, big.NewInt(-1), one, user))
		},
	} {
		_, err := call()
		require.ErrorIs(t, err, bind.ErrInvalidRequest, name)
		require.ErrorContains(t, err, "aavev4: "+name+": ", name)
	}
}

func TestTakerRejectsValueAndMissingFromWithoutRPC(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	taker := types.MustNewAddressFromHex("0x6c044c0D3801499bCAbfAd458B70880bc518e9F7")
	spoke := types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	ctx := t.Context()
	k := NewTakerPositionManager(mocks.NewClient(t))
	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)
	id := big.NewInt(7)
	one := big.NewInt(1)

	for _, tc := range []struct {
		name string
		send func(opts *bind.TransactOptions) (core.Transaction, error)
	}{
		{"approveWithdraw", func(opts *bind.TransactOptions) (core.Transaction, error) {
			return k.ApproveWithdraw(ctx, opts, NewApproveWithdrawRequest(taker, spoke, id, user, one))
		}},
		{"approveBorrow", func(opts *bind.TransactOptions) (core.Transaction, error) {
			return k.ApproveBorrow(ctx, opts, NewApproveBorrowRequest(taker, spoke, id, user, one))
		}},
		{"renounceWithdrawAllowance", func(opts *bind.TransactOptions) (core.Transaction, error) {
			return k.RenounceWithdrawAllowance(ctx, opts, NewRenounceWithdrawAllowanceRequest(taker, spoke, id, user))
		}},
		{"renounceBorrowAllowance", func(opts *bind.TransactOptions) (core.Transaction, error) {
			return k.RenounceBorrowAllowance(ctx, opts, NewRenounceBorrowAllowanceRequest(taker, spoke, id, user))
		}},
		{"withdrawOnBehalfOf", func(opts *bind.TransactOptions) (core.Transaction, error) {
			return k.WithdrawOnBehalfOf(ctx, opts, NewWithdrawOnBehalfOfRequest(taker, spoke, id, one, user))
		}},
		{"borrowOnBehalfOf", func(opts *bind.TransactOptions) (core.Transaction, error) {
			return k.BorrowOnBehalfOf(ctx, opts, NewBorrowOnBehalfOfRequest(taker, spoke, id, one, user))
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
		{"callWithdrawOnBehalfOf", func(opts *bind.CallOptions) (*ActionResult, error) {
			return k.CallWithdrawOnBehalfOf(ctx, opts, NewWithdrawOnBehalfOfRequest(taker, spoke, id, one, user))
		}},
		{"callBorrowOnBehalfOf", func(opts *bind.CallOptions) (*ActionResult, error) {
			return k.CallBorrowOnBehalfOf(ctx, opts, NewBorrowOnBehalfOfRequest(taker, spoke, id, one, user))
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

func TestTakerIntentReadsSendCallAndDecode(t *testing.T) {
	taker := types.MustNewAddressFromHex("0x6c044c0D3801499bCAbfAd458B70880bc518e9F7")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	nonce, err := PackKeyNonce(big.NewInt(5), 3)
	require.NoError(t, err)
	opts := bind.NewCallOptions().WithFrom(user).WithBlock("0x1b4")
	hashWord, err := encoding.Hex.Decode("0x0827743ae0ea5f18b91b4e7825e1e7b0ea9c936a1dbb0759f610f64b2c8139de")
	require.NoError(t, err)
	nonceWord, err := abi.Pack(abi.NewTypes(abi.Uint256), nonce)
	require.NoError(t, err)
	nonces, err := EncodeNonces(user, big.NewInt(5))
	require.NoError(t, err)
	hashText := "0x0827743ae0ea5f18b91b4e7825e1e7b0ea9c936a1dbb0759f610f64b2c8139de"

	for _, tc := range []struct {
		name     string
		calldata []byte
		result   []byte
		call     func(x *TakerPositionManager) (any, error)
		want     string
	}{
		{"domainSeparator", EncodeDomainSeparator(), hashWord, func(x *TakerPositionManager) (any, error) {
			return x.GetDomainSeparator(t.Context(), opts, NewPositionManagerRequest(taker))
		}, hashText},
		{"withdrawPermitTypehash", EncodeWithdrawPermitTypehash(), hashWord, func(x *TakerPositionManager) (any, error) {
			return x.GetWithdrawPermitTypehash(t.Context(), opts, NewPositionManagerRequest(taker))
		}, hashText},
		{"borrowPermitTypehash", EncodeBorrowPermitTypehash(), hashWord, func(x *TakerPositionManager) (any, error) {
			return x.GetBorrowPermitTypehash(t.Context(), opts, NewPositionManagerRequest(taker))
		}, hashText},
		{"nonces", nonces, nonceWord, func(x *TakerPositionManager) (any, error) {
			return x.GetNonces(t.Context(), opts, NewKeyedNonceRequest(taker, user, big.NewInt(5)))
		}, "92233720368547758083"},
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
				require.Equal(t, taker.String(), call.To)
				require.Equal(t, user.String(), call.From)
				require.Equal(t, encoding.Hex.EncodePrefixed(tc.calldata), call.Data)
				require.Equal(t, "0x1b4", params[1])
				*e.Result.(*string) = encoding.Hex.EncodePrefixed(tc.result)
				return nil
			}).Once()

			got, err := tc.call(NewTakerPositionManager(c))
			require.NoError(t, err)
			require.Equal(t, tc.want, fmt.Sprint(got))
		})
	}

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		*e.Result.(*string) = "0x01"
		return nil
	}).Times(4)
	x := NewTakerPositionManager(c)
	_, err = x.GetDomainSeparator(t.Context(), nil, NewPositionManagerRequest(taker))
	require.ErrorContains(t, err, "aavev4: domainSeparator: ")
	_, err = x.GetWithdrawPermitTypehash(t.Context(), nil, NewPositionManagerRequest(taker))
	require.ErrorContains(t, err, "aavev4: withdrawPermitTypehash: ")
	_, err = x.GetBorrowPermitTypehash(t.Context(), nil, NewPositionManagerRequest(taker))
	require.ErrorContains(t, err, "aavev4: borrowPermitTypehash: ")
	_, err = x.GetNonces(t.Context(), nil, NewKeyedNonceRequest(taker, user, big.NewInt(5)))
	require.ErrorContains(t, err, "aavev4: nonces: ")

	sel := errInvalidAccountNonce.Selector()
	c = mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(fmt.Errorf("rpc: eth_call: %w", &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"` + encoding.Hex.EncodePrefixed(sel[:]) + `"`)})).Once()
	_, err = NewTakerPositionManager(c).GetNonces(t.Context(), nil, NewKeyedNonceRequest(taker, user, big.NewInt(5)))
	require.ErrorIs(t, err, ErrInvalidAccountNonce)

	dial := errors.New("dial tcp: connection refused")
	c = mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(dial).Once()
	_, err = NewTakerPositionManager(c).GetDomainSeparator(t.Context(), nil, NewPositionManagerRequest(taker))
	require.ErrorIs(t, err, dial)
}

func TestTakerIntentWritesSignAndSend(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	sender := core.PubkeyToAddress(key.PublicKey())
	taker := types.MustNewAddressFromHex("0x6c044c0D3801499bCAbfAd458B70880bc518e9F7")
	spoke := types.MustNewAddressFromHex("0x435272CefF93a1E657E8ABfdf0A13e95900A3a56")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	spender := types.MustNewAddressFromHex("0x6E3B91A951DA9b515a5E98F0c7D210a697382e7F")
	nonce, err := PackKeyNonce(big.NewInt(5), 3)
	require.NoError(t, err)
	deadline := big.NewInt(1_800_000_000)
	sig := []byte{0xab, 0xcd}
	calldata0, err := EncodeApproveWithdrawWithSig(NewWithdrawPermit(spoke, big.NewInt(7), user, spender, big.NewInt(0), nonce, deadline), sig)
	require.NoError(t, err)
	calldata1, err := EncodeApproveBorrowWithSig(NewBorrowPermit(spoke, big.NewInt(7), user, spender, MaxAmount(), nonce, deadline), sig)
	require.NoError(t, err)
	calldata2, err := EncodeUseNonce(big.NewInt(5))
	require.NoError(t, err)
	calldata3, err := EncodeSetSelfAsUserPositionManagerWithSig(spoke, user, true, nonce, deadline, sig)
	require.NoError(t, err)

	for _, tc := range []struct {
		name     string
		calldata []byte
		send     func(x *TakerPositionManager, opts *bind.TransactOptions) (core.Transaction, error)
	}{
		{"approveWithdrawWithSig", calldata0, func(x *TakerPositionManager, opts *bind.TransactOptions) (core.Transaction, error) {
			return x.ApproveWithdrawWithSig(t.Context(), opts, NewApproveWithdrawWithSigRequest(taker, NewWithdrawPermit(spoke, big.NewInt(7), user, spender, big.NewInt(0), nonce, deadline), sig))
		}},
		{"approveBorrowWithSig", calldata1, func(x *TakerPositionManager, opts *bind.TransactOptions) (core.Transaction, error) {
			return x.ApproveBorrowWithSig(t.Context(), opts, NewApproveBorrowWithSigRequest(taker, NewBorrowPermit(spoke, big.NewInt(7), user, spender, MaxAmount(), nonce, deadline), sig))
		}},
		{"useNonce", calldata2, func(x *TakerPositionManager, opts *bind.TransactOptions) (core.Transaction, error) {
			return x.UseNonce(t.Context(), opts, NewUseNonceRequest(taker, big.NewInt(5)))
		}},
		{"setSelfAsUserPositionManagerWithSig", calldata3, func(x *TakerPositionManager, opts *bind.TransactOptions) (core.Transaction, error) {
			return x.SetSelfAsUserPositionManagerWithSig(t.Context(), opts, NewSetSelfAsUserPositionManagerWithSigRequest(taker, spoke, user, true, nonce, deadline, sig))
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

			signed, err := tc.send(NewTakerPositionManager(c), bind.NewTransactOptions(key, tmpl))
			require.NoError(t, err)
			decoded, err := core.DecodeTransaction(raw)
			require.NoError(t, err)
			hash, err := signed.Hash()
			require.NoError(t, err)
			require.True(t, hash.Equal(core.Keccak256(raw)))
			dyn, ok := decoded.(*core.DynamicFeeTx)
			require.True(t, ok)
			require.True(t, dyn.To.Equal(taker))
			require.Zero(t, dyn.Value.Sign())
			require.Equal(t, tc.calldata, dyn.Data)
			got, err := decoded.Sender()
			require.NoError(t, err)
			require.True(t, got.Equal(sender))
		})
	}
}

func TestTakerIntentMethodsRejectInvalidRequestAndValueWithoutRPC(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	taker := types.MustNewAddressFromHex("0x6c044c0D3801499bCAbfAd458B70880bc518e9F7")
	spoke := types.MustNewAddressFromHex("0x435272CefF93a1E657E8ABfdf0A13e95900A3a56")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	spender := types.MustNewAddressFromHex("0x6E3B91A951DA9b515a5E98F0c7D210a697382e7F")
	sig := []byte{0xab, 0xcd}
	x := NewTakerPositionManager(mocks.NewClient(t))
	ctx := t.Context()
	opts := bind.NewTransactOptions(key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil))
	one := big.NewInt(1)

	for name, call := range map[string]func() (any, error){
		"approveWithdrawWithSig": func() (any, error) {
			return x.ApproveWithdrawWithSig(ctx, opts, NewApproveWithdrawWithSigRequest(taker, NewWithdrawPermit(spoke, one, nil, spender, one, one, one), sig))
		},
		"approveBorrowWithSig": func() (any, error) {
			return x.ApproveBorrowWithSig(ctx, opts, NewApproveBorrowWithSigRequest(taker, NewBorrowPermit(spoke, one, user, spender, one, one, one), nil))
		},
		"domainSeparator": func() (any, error) {
			return x.GetDomainSeparator(ctx, nil, nil)
		},
		"nonces": func() (any, error) {
			return x.GetNonces(ctx, nil, NewKeyedNonceRequest(taker, user, new(big.Int).Lsh(one, 192)))
		},
		"withdrawPermitTypehash": func() (any, error) {
			return x.GetWithdrawPermitTypehash(ctx, nil, nil)
		},
		"borrowPermitTypehash": func() (any, error) {
			return x.GetBorrowPermitTypehash(ctx, nil, nil)
		},
		"useNonce": func() (any, error) {
			return x.UseNonce(ctx, opts, NewUseNonceRequest(taker, big.NewInt(-1)))
		},
		"setSelfAsUserPositionManagerWithSig": func() (any, error) {
			return x.SetSelfAsUserPositionManagerWithSig(ctx, opts, NewSetSelfAsUserPositionManagerWithSigRequest(taker, nil, user, true, one, one, sig))
		},
	} {
		_, err := call()
		require.ErrorIs(t, err, bind.ErrInvalidRequest, name)
		require.ErrorContains(t, err, "aavev4: "+name+": ", name)
	}

	opts = opts.WithValue(one)
	for name, send := range map[string]func() (any, error){
		"approveWithdrawWithSig": func() (any, error) {
			return x.ApproveWithdrawWithSig(ctx, opts, NewApproveWithdrawWithSigRequest(taker, NewWithdrawPermit(spoke, one, user, spender, one, one, one), sig))
		},
		"approveBorrowWithSig": func() (any, error) {
			return x.ApproveBorrowWithSig(ctx, opts, NewApproveBorrowWithSigRequest(taker, NewBorrowPermit(spoke, one, user, spender, one, one, one), sig))
		},
		"useNonce": func() (any, error) {
			return x.UseNonce(ctx, opts, NewUseNonceRequest(taker, one))
		},
		"setSelfAsUserPositionManagerWithSig": func() (any, error) {
			return x.SetSelfAsUserPositionManagerWithSig(ctx, opts, NewSetSelfAsUserPositionManagerWithSigRequest(taker, spoke, user, true, one, one, sig))
		},
	} {
		_, err := send()
		require.EqualError(t, err, "aavev4: "+name+": invalid request: value 1 sent to a nonpayable function", name)
	}
}
