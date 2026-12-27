package vrf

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
	"github.com/ninja-protocol-labs/go-evmkit/protocols/chainlink/link"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/rpc/mocks"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestCoordinatorReadsSendCallAndDecode(t *testing.T) {
	coord := types.MustNewAddressFromHex("0x5C210eF41CD1a72de73bF76eC39637bB0d3d7BEE")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	key := types.MustNewHashFromHex("0x9e1344a1247c8a1785d0a4681a27152bffdb43666ae5bf7d14d24a5efd44bf71")
	opts := bind.NewCallOptions().WithFrom(user).WithBlock("0x1b4")
	sub := big.NewInt(7)

	word := big.NewInt(9).FillBytes(make([]byte, 32))
	addrWord, err := abi.Pack(abi.NewTypes(abi.Address), user)
	require.NoError(t, err)
	boolWord, err := abi.Pack(abi.NewTypes(abi.Bool), true)
	require.NoError(t, err)
	subResult, err := abi.Pack(getSubscriptionFn.Outputs(), big.NewInt(5), big.NewInt(6), uint64(2), user, []any{user})
	require.NoError(t, err)
	ids, err := abi.Pack(getActiveSubscriptionIdsFn.Outputs(), []any{big.NewInt(9)})
	require.NoError(t, err)
	cfg, err := abi.Pack(sConfigFn.Outputs(), uint16(0), uint32(2_500_000), false, uint32(1), uint32(2), uint32(3), uint32(4), uint8(60), uint8(50))
	require.NoError(t, err)
	pk, err := abi.Pack(sProvingKeysFn.Outputs(), true, uint64(30))
	require.NoError(t, err)
	getSub, err := EncodeGetSubscription(sub)
	require.NoError(t, err)
	pending, err := EncodePendingRequestExists(sub)
	require.NoError(t, err)
	active, err := EncodeGetActiveSubscriptionIDs(big.NewInt(0), big.NewInt(10))
	require.NoError(t, err)
	provingKey, err := EncodeGetProvingKey(key)
	require.NoError(t, err)
	keyHash, err := EncodeGetProvingKeyHash(big.NewInt(0))
	require.NoError(t, err)
	commitment, err := EncodeGetRequestCommitment(sub)
	require.NoError(t, err)
	request, err := EncodeRequestRandomWords(key, sub, 1, 100_000, 2, EncodeExtraArgsV1(true))
	require.NoError(t, err)

	for _, tc := range []struct {
		name     string
		calldata []byte
		result   []byte
		call     func(c *Coordinator) (any, error)
		want     string
	}{
		{"getSubscription", getSub, subResult, func(c *Coordinator) (any, error) {
			return c.GetSubscription(t.Context(), opts, NewSubscriptionRequest(coord, sub))
		}, "&{5 6 2 " + user.String() + " [" + user.String() + "]}"},
		{"pendingRequestExists", pending, boolWord, func(c *Coordinator) (any, error) {
			return c.PendingRequestExists(t.Context(), opts, NewSubscriptionRequest(coord, sub))
		}, "true"},
		{"getActiveSubscriptionIds", active, ids, func(c *Coordinator) (any, error) {
			return c.GetActiveSubscriptionIDs(t.Context(), opts, NewActiveSubscriptionIDsRequest(coord, big.NewInt(0), big.NewInt(10)))
		}, "[9]"},
		{"s_config", EncodeGetConfig(), cfg, func(c *Coordinator) (any, error) {
			return c.GetConfig(t.Context(), opts, NewCoordinatorRequest(coord))
		}, "&{0 2500000 false 1 2 3 4 60 50}"},
		{"s_provingKeys", provingKey, pk, func(c *Coordinator) (any, error) {
			return c.GetProvingKey(t.Context(), opts, NewProvingKeyRequest(coord, key))
		}, "&{true 30}"},
		{"s_provingKeyHashes", keyHash, key.Bytes(), func(c *Coordinator) (any, error) {
			return c.GetProvingKeyHash(t.Context(), opts, NewProvingKeyHashRequest(coord, big.NewInt(0)))
		}, key.String()},
		{"s_requestCommitments", commitment, key.Bytes(), func(c *Coordinator) (any, error) {
			return c.GetRequestCommitment(t.Context(), opts, NewRequestIDRequest(coord, sub))
		}, key.String()},
		{"LINK", EncodeGetLink(), addrWord, func(c *Coordinator) (any, error) {
			return c.GetLink(t.Context(), opts, NewCoordinatorRequest(coord))
		}, user.String()},
		{"LINK_NATIVE_FEED", EncodeGetLinkNativeFeed(), addrWord, func(c *Coordinator) (any, error) {
			return c.GetLinkNativeFeed(t.Context(), opts, NewCoordinatorRequest(coord))
		}, user.String()},
		{"BLOCKHASH_STORE", EncodeGetBlockhashStore(), addrWord, func(c *Coordinator) (any, error) {
			return c.GetBlockhashStore(t.Context(), opts, NewCoordinatorRequest(coord))
		}, user.String()},
		{"owner", EncodeGetOwner(), addrWord, func(c *Coordinator) (any, error) {
			return c.GetOwner(t.Context(), opts, NewCoordinatorRequest(coord))
		}, user.String()},
		{"s_fallbackWeiPerUnitLink", EncodeGetFallbackWeiPerUnitLink(), word, func(c *Coordinator) (any, error) {
			return c.GetFallbackWeiPerUnitLink(t.Context(), opts, NewCoordinatorRequest(coord))
		}, "9"},
		{"s_currentSubNonce", EncodeGetCurrentSubNonce(), word, func(c *Coordinator) (any, error) {
			return c.GetCurrentSubNonce(t.Context(), opts, NewCoordinatorRequest(coord))
		}, "9"},
		{"s_totalBalance", EncodeGetTotalBalance(), word, func(c *Coordinator) (any, error) {
			return c.GetTotalBalance(t.Context(), opts, NewCoordinatorRequest(coord))
		}, "9"},
		{"s_totalNativeBalance", EncodeGetTotalNativeBalance(), word, func(c *Coordinator) (any, error) {
			return c.GetTotalNativeBalance(t.Context(), opts, NewCoordinatorRequest(coord))
		}, "9"},
		{"callCreateSubscription", EncodeCreateSubscription(), word, func(c *Coordinator) (any, error) {
			return c.CallCreateSubscription(t.Context(), opts, NewCoordinatorRequest(coord))
		}, "9"},
		{"callRequestRandomWords", request, word, func(c *Coordinator) (any, error) {
			return c.CallRequestRandomWords(t.Context(), opts, NewRandomWordsRequest(coord, key, sub, 1, 100_000, 2, true))
		}, "9"},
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
				require.Equal(t, coord.String(), call.To)
				require.Equal(t, user.String(), call.From)
				require.Equal(t, encoding.Hex.EncodePrefixed(tc.calldata), call.Data)
				require.Empty(t, call.Value)
				require.Equal(t, "0x1b4", params[1])
				*e.Result.(*string) = encoding.Hex.EncodePrefixed(tc.result)
				return nil
			}).Once()

			got, err := tc.call(NewCoordinator(c))
			require.NoError(t, err)
			require.Equal(t, tc.want, fmt.Sprint(got))
		})
	}
}

func TestCoordinatorReadsRejectMalformedResult(t *testing.T) {
	coord := types.MustNewAddressFromHex("0x5C210eF41CD1a72de73bF76eC39637bB0d3d7BEE")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	key := types.MustNewHashFromHex("0x9e1344a1247c8a1785d0a4681a27152bffdb43666ae5bf7d14d24a5efd44bf71")
	sub := big.NewInt(7)

	for _, result := range []string{"0x", "0xzz", "0x01", "not hex"} {
		t.Run(result, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				*e.Result.(*string) = result
				return nil
			}).Times(17)
			r := NewCoordinatorReader(c)
			ctx := t.Context()
			from := bind.NewCallOptions().WithFrom(user)
			req := NewCoordinatorRequest(coord)

			for name, call := range map[string]func() (any, error){
				"getSubscription":      func() (any, error) { return r.GetSubscription(ctx, nil, NewSubscriptionRequest(coord, sub)) },
				"pendingRequestExists": func() (any, error) { return r.PendingRequestExists(ctx, nil, NewSubscriptionRequest(coord, sub)) },
				"getActiveSubscriptionIds": func() (any, error) {
					return r.GetActiveSubscriptionIDs(ctx, nil, NewActiveSubscriptionIDsRequest(coord, sub, sub))
				},
				"s_config":                 func() (any, error) { return r.GetConfig(ctx, nil, req) },
				"s_provingKeys":            func() (any, error) { return r.GetProvingKey(ctx, nil, NewProvingKeyRequest(coord, key)) },
				"s_provingKeyHashes":       func() (any, error) { return r.GetProvingKeyHash(ctx, nil, NewProvingKeyHashRequest(coord, sub)) },
				"s_requestCommitments":     func() (any, error) { return r.GetRequestCommitment(ctx, nil, NewRequestIDRequest(coord, sub)) },
				"LINK":                     func() (any, error) { return r.GetLink(ctx, nil, req) },
				"LINK_NATIVE_FEED":         func() (any, error) { return r.GetLinkNativeFeed(ctx, nil, req) },
				"BLOCKHASH_STORE":          func() (any, error) { return r.GetBlockhashStore(ctx, nil, req) },
				"owner":                    func() (any, error) { return r.GetOwner(ctx, nil, req) },
				"s_fallbackWeiPerUnitLink": func() (any, error) { return r.GetFallbackWeiPerUnitLink(ctx, nil, req) },
				"s_currentSubNonce":        func() (any, error) { return r.GetCurrentSubNonce(ctx, nil, req) },
				"s_totalBalance":           func() (any, error) { return r.GetTotalBalance(ctx, nil, req) },
				"s_totalNativeBalance":     func() (any, error) { return r.GetTotalNativeBalance(ctx, nil, req) },
				"callCreateSubscription":   func() (any, error) { return r.CallCreateSubscription(ctx, from, req) },
				"callRequestRandomWords": func() (any, error) {
					return r.CallRequestRandomWords(ctx, from, NewRandomWordsRequest(coord, key, sub, 1, 1, 1, false))
				},
			} {
				_, err := call()
				require.ErrorContains(t, err, "vrf: "+name+": ", name)
			}
		})
	}
}

func TestCoordinatorReadsMapRevertAndTransportErrors(t *testing.T) {
	coord := types.MustNewAddressFromHex("0x5C210eF41CD1a72de73bF76eC39637bB0d3d7BEE")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	key := types.MustNewHashFromHex("0x9e1344a1247c8a1785d0a4681a27152bffdb43666ae5bf7d14d24a5efd44bf71")

	invalid := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x1f6a65b6"`)}
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(fmt.Errorf("rpc: eth_call: %w", invalid)).Once()
	sub, err := NewCoordinatorReader(c).GetSubscription(t.Context(), nil, NewSubscriptionRequest(coord, big.NewInt(1)))
	require.Nil(t, sub)
	require.ErrorIs(t, err, ErrInvalidSubscription)
	var rpcErr *rpc.ResponseError
	require.ErrorAs(t, err, &rpcErr)
	require.ErrorContains(t, err, "vrf: getSubscription: ")

	consumer := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x79bfd4010000000000000000000000000000000000000000000000000000000000000001000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d52"`)}
	c = mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(fmt.Errorf("rpc: eth_call: %w", consumer)).Once()
	id, err := NewCoordinatorReader(c).CallRequestRandomWords(t.Context(), bind.NewCallOptions().WithFrom(user), NewRandomWordsRequest(coord, key, big.NewInt(1), 1, 1, 1, false))
	require.Nil(t, id)
	require.ErrorIs(t, err, ErrInvalidConsumer)
	require.ErrorContains(t, err, "vrf: callRequestRandomWords: ")

	dial := errors.New("dial tcp: connection refused")
	c = mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(dial).Once()
	exists, err := NewCoordinatorReader(c).PendingRequestExists(t.Context(), nil, NewSubscriptionRequest(coord, big.NewInt(1)))
	require.False(t, exists)
	require.ErrorIs(t, err, dial)
	require.False(t, errors.Is(err, ErrUnknown))
}

func TestCoordinatorWritesSignAndSend(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	sender := core.PubkeyToAddress(key.PublicKey())
	coord := types.MustNewAddressFromHex("0x5C210eF41CD1a72de73bF76eC39637bB0d3d7BEE")
	token := types.MustNewAddressFromHex("0xE4aB69C077896252FAFBD49EFD26B5D171A32410")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	hash := types.MustNewHashFromHex("0x9e1344a1247c8a1785d0a4681a27152bffdb43666ae5bf7d14d24a5efd44bf71")
	sub := big.NewInt(7)
	amount := big.NewInt(1_000_000)

	add, err := EncodeAddConsumer(sub, user)
	require.NoError(t, err)
	remove, err := EncodeRemoveConsumer(sub, user)
	require.NoError(t, err)
	cancel, err := EncodeCancelSubscription(sub, user)
	require.NoError(t, err)
	transfer, err := EncodeRequestSubscriptionOwnerTransfer(sub, user)
	require.NoError(t, err)
	accept, err := EncodeAcceptSubscriptionOwnerTransfer(sub)
	require.NoError(t, err)
	request, err := EncodeRequestRandomWords(hash, sub, 3, 100_000, 2, EncodeExtraArgsV1(false))
	require.NoError(t, err)
	migrate, err := EncodeMigrate(sub, user)
	require.NoError(t, err)
	fundNative, err := EncodeFundSubscriptionWithNative(sub)
	require.NoError(t, err)
	funding, err := EncodeSubscriptionFunding(sub)
	require.NoError(t, err)
	fundLink, err := link.EncodeTransferAndCall(coord, amount, funding)
	require.NoError(t, err)

	for _, tc := range []struct {
		name     string
		to       *types.Address
		value    *big.Int
		calldata []byte
		send     func(c *Coordinator, opts *bind.TransactOptions) (core.Transaction, error)
	}{
		{"createSubscription", coord, big.NewInt(0), EncodeCreateSubscription(), func(c *Coordinator, opts *bind.TransactOptions) (core.Transaction, error) {
			return c.CreateSubscription(t.Context(), opts, NewCoordinatorRequest(coord))
		}},
		{"fundSubscriptionWithNative", coord, amount, fundNative, func(c *Coordinator, opts *bind.TransactOptions) (core.Transaction, error) {
			return c.FundSubscriptionWithNative(t.Context(), opts, NewFundSubscriptionWithNativeRequest(coord, sub, amount))
		}},
		{"fundSubscriptionWithLink", token, big.NewInt(0), fundLink, func(c *Coordinator, opts *bind.TransactOptions) (core.Transaction, error) {
			return c.FundSubscriptionWithLink(t.Context(), opts, NewFundSubscriptionWithLinkRequest(coord, token, sub, amount))
		}},
		{"addConsumer", coord, big.NewInt(0), add, func(c *Coordinator, opts *bind.TransactOptions) (core.Transaction, error) {
			return c.AddConsumer(t.Context(), opts, NewConsumerRequest(coord, sub, user))
		}},
		{"removeConsumer", coord, big.NewInt(0), remove, func(c *Coordinator, opts *bind.TransactOptions) (core.Transaction, error) {
			return c.RemoveConsumer(t.Context(), opts, NewConsumerRequest(coord, sub, user))
		}},
		{"cancelSubscription", coord, big.NewInt(0), cancel, func(c *Coordinator, opts *bind.TransactOptions) (core.Transaction, error) {
			return c.CancelSubscription(t.Context(), opts, NewCancelSubscriptionRequest(coord, sub, user))
		}},
		{"requestSubscriptionOwnerTransfer", coord, big.NewInt(0), transfer, func(c *Coordinator, opts *bind.TransactOptions) (core.Transaction, error) {
			return c.RequestSubscriptionOwnerTransfer(t.Context(), opts, NewSubscriptionOwnerTransferRequest(coord, sub, user))
		}},
		{"acceptSubscriptionOwnerTransfer", coord, big.NewInt(0), accept, func(c *Coordinator, opts *bind.TransactOptions) (core.Transaction, error) {
			return c.AcceptSubscriptionOwnerTransfer(t.Context(), opts, NewSubscriptionRequest(coord, sub))
		}},
		{"requestRandomWords", coord, big.NewInt(0), request, func(c *Coordinator, opts *bind.TransactOptions) (core.Transaction, error) {
			return c.RequestRandomWords(t.Context(), opts, NewRandomWordsRequest(coord, hash, sub, 3, 100_000, 2, false))
		}},
		{"migrate", coord, big.NewInt(0), migrate, func(c *Coordinator, opts *bind.TransactOptions) (core.Transaction, error) {
			return c.Migrate(t.Context(), opts, NewMigrateRequest(coord, sub, user))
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

			signed, err := tc.send(NewCoordinator(c), bind.NewTransactOptions(key, tmpl))
			require.NoError(t, err)
			h, err := signed.Hash()
			require.NoError(t, err)
			require.True(t, h.Equal(core.Keccak256(raw)))
			require.Equal(t, uint64(7), signed.AddressNonce())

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

func TestCoordinatorWritesMapEstimateRevertToSentinel(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	coord := types.MustNewAddressFromHex("0x5C210eF41CD1a72de73bF76eC39637bB0d3d7BEE")
	token := types.MustNewAddressFromHex("0xE4aB69C077896252FAFBD49EFD26B5D171A32410")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	sub := big.NewInt(7)

	for _, tc := range []struct {
		name string
		err  *abi.Error
		send func(c *Coordinator, opts *bind.TransactOptions) (core.Transaction, error)
		want error
	}{
		{"cancel pending", errPendingRequestExists, func(c *Coordinator, opts *bind.TransactOptions) (core.Transaction, error) {
			return c.CancelSubscription(t.Context(), opts, NewCancelSubscriptionRequest(coord, sub, user))
		}, ErrPendingRequestExists},
		{"add not owner", errMustBeSubOwner, func(c *Coordinator, opts *bind.TransactOptions) (core.Transaction, error) {
			return c.AddConsumer(t.Context(), opts, NewConsumerRequest(coord, sub, user))
		}, ErrMustBeSubOwner},
		{"fund link invalid sub", errInvalidSubscription, func(c *Coordinator, opts *bind.TransactOptions) (core.Transaction, error) {
			return c.FundSubscriptionWithLink(t.Context(), opts, NewFundSubscriptionWithLinkRequest(coord, token, sub, big.NewInt(1)))
		}, ErrInvalidSubscription},
		{"fund native invalid sub", errInvalidSubscription, func(c *Coordinator, opts *bind.TransactOptions) (core.Transaction, error) {
			return c.FundSubscriptionWithNative(t.Context(), opts, NewFundSubscriptionWithNativeRequest(coord, sub, big.NewInt(1)))
		}, ErrInvalidSubscription},
		{"migrate unregistered", errCoordinatorNotRegistered, func(c *Coordinator, opts *bind.TransactOptions) (core.Transaction, error) {
			return c.Migrate(t.Context(), opts, NewMigrateRequest(coord, sub, user))
		}, ErrCoordinatorNotRegistered},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sel := tc.err.Selector()
			data := jsontext.Value(`"` + encoding.Hex.EncodePrefixed(append(sel[:], make([]byte, 32)...)) + `"`)

			tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
				WithChainID(big.NewInt(84532)).
				WithNonce(7).
				WithGasFeeCap(big.NewInt(30_000_000_000)).
				WithGasTipCap(big.NewInt(1_000_000_000))

			c := mocks.NewClient(t)
			c.EXPECT().Batch(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, elems rpc.Elements) error {
				require.Equal(t, 1, elems.Len())
				require.Equal(t, rpc.MethodETHEstimateGas, elems.GetMethod(0))
				return fmt.Errorf("rpc: %s: %w", rpc.MethodETHEstimateGas, &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: data})
			}).Once()

			signed, err := tc.send(NewCoordinator(c), bind.NewTransactOptions(key, tmpl))
			require.ErrorIs(t, err, tc.want)
			require.ErrorContains(t, err, "vrf: ")
			require.Nil(t, signed)
		})
	}
}

func TestCoordinatorWritesReturnSignedTxOnBroadcastFailure(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	coord := types.MustNewAddressFromHex("0x5C210eF41CD1a72de73bF76eC39637bB0d3d7BEE")

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(84532)).
		WithNonce(9).
		WithGasLimit(400_000).
		WithGasFeeCap(big.NewInt(30_000_000_000)).
		WithGasTipCap(big.NewInt(1_000_000_000))

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{Code: -32000, Message: "insufficient funds for gas * price + value"}).Twice()

	signed, err := NewCoordinatorWriter(c).FundSubscriptionWithNative(t.Context(), bind.NewTransactOptions(key, tmpl), NewFundSubscriptionWithNativeRequest(coord, big.NewInt(7), big.NewInt(1)))
	require.ErrorContains(t, err, "vrf: fundSubscriptionWithNative: ")
	require.ErrorContains(t, err, "insufficient funds")
	require.NotNil(t, signed)
	require.Equal(t, uint64(9), signed.AddressNonce())
}

func TestCoordinatorMethodsRejectInvalidRequestWithoutRPC(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	coord := types.MustNewAddressFromHex("0x5C210eF41CD1a72de73bF76eC39637bB0d3d7BEE")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	c := NewCoordinator(mocks.NewClient(t))
	ctx := t.Context()
	opts := bind.NewTransactOptions(key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil))
	from := bind.NewCallOptions().WithFrom(user)
	sub := big.NewInt(7)

	for name, call := range map[string]func() (any, error){
		"getSubscription":        func() (any, error) { return c.GetSubscription(ctx, nil, NewSubscriptionRequest(coord, nil)) },
		"s_config":               func() (any, error) { return c.GetConfig(ctx, nil, nil) },
		"s_provingKeys":          func() (any, error) { return c.GetProvingKey(ctx, nil, NewProvingKeyRequest(coord, nil)) },
		"callCreateSubscription": func() (any, error) { return c.CallCreateSubscription(ctx, from, NewCoordinatorRequest(nil)) },
		"callRequestRandomWords": func() (any, error) {
			return c.CallRequestRandomWords(ctx, from, NewRandomWordsRequest(coord, nil, sub, 1, 1, 1, false))
		},
		"createSubscription": func() (any, error) { return c.CreateSubscription(ctx, opts, nil) },
		"fundSubscriptionWithNative": func() (any, error) {
			return c.FundSubscriptionWithNative(ctx, opts, NewFundSubscriptionWithNativeRequest(coord, sub, nil))
		},
		"fundSubscriptionWithLink": func() (any, error) {
			return c.FundSubscriptionWithLink(ctx, opts, NewFundSubscriptionWithLinkRequest(coord, nil, sub, sub))
		},
		"addConsumer":    func() (any, error) { return c.AddConsumer(ctx, opts, NewConsumerRequest(coord, sub, nil)) },
		"removeConsumer": func() (any, error) { return c.RemoveConsumer(ctx, opts, NewConsumerRequest(nil, sub, user)) },
		"cancelSubscription": func() (any, error) {
			return c.CancelSubscription(ctx, opts, NewCancelSubscriptionRequest(coord, sub, nil))
		},
		"requestSubscriptionOwnerTransfer": func() (any, error) {
			return c.RequestSubscriptionOwnerTransfer(ctx, opts, NewSubscriptionOwnerTransferRequest(coord, nil, user))
		},
		"acceptSubscriptionOwnerTransfer": func() (any, error) {
			return c.AcceptSubscriptionOwnerTransfer(ctx, opts, NewSubscriptionRequest(coord, big.NewInt(-1)))
		},
		"requestRandomWords": func() (any, error) {
			return c.RequestRandomWords(ctx, opts, NewRandomWordsRequest(coord, nil, sub, 1, 1, 1, false))
		},
		"migrate": func() (any, error) { return c.Migrate(ctx, opts, NewMigrateRequest(coord, sub, nil)) },
	} {
		_, err := call()
		require.ErrorIs(t, err, bind.ErrInvalidRequest, name)
		require.ErrorContains(t, err, "vrf: "+name+": ", name)
	}
}

func TestCoordinatorRejectsValueAndMissingFromWithoutRPC(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	coord := types.MustNewAddressFromHex("0x5C210eF41CD1a72de73bF76eC39637bB0d3d7BEE")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	hash := types.MustNewHashFromHex("0x9e1344a1247c8a1785d0a4681a27152bffdb43666ae5bf7d14d24a5efd44bf71")
	ctx := t.Context()
	c := NewCoordinator(mocks.NewClient(t))
	one := big.NewInt(1)
	opts := bind.NewTransactOptions(key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)).WithValue(one)

	for name, send := range map[string]func() (core.Transaction, error){
		"createSubscription": func() (core.Transaction, error) { return c.CreateSubscription(ctx, opts, NewCoordinatorRequest(coord)) },
		"addConsumer": func() (core.Transaction, error) {
			return c.AddConsumer(ctx, opts, NewConsumerRequest(coord, one, user))
		},
		"requestRandomWords": func() (core.Transaction, error) {
			return c.RequestRandomWords(ctx, opts, NewRandomWordsRequest(coord, hash, one, 1, 1, 1, false))
		},
	} {
		signed, err := send()
		require.Nil(t, signed, name)
		require.EqualError(t, err, "vrf: "+name+": invalid request: value 1 sent to a nonpayable function", name)
	}

	signed, err := c.FundSubscriptionWithNative(ctx, opts, NewFundSubscriptionWithNativeRequest(coord, one, one))
	require.Nil(t, signed)
	require.ErrorIs(t, err, bind.ErrInvalidOptions)
	require.EqualError(t, err, "vrf: fundSubscriptionWithNative: invalid options: value must be nil, the call sends req.Amount")

	signed, err = c.FundSubscriptionWithLink(ctx, opts, NewFundSubscriptionWithLinkRequest(coord, coord, one, one))
	require.Nil(t, signed)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.ErrorContains(t, err, "vrf: fundSubscriptionWithLink: link: transferAndCall: ")

	for _, o := range []*bind.CallOptions{nil, bind.NewCallOptions(), bind.NewCallOptions().WithFrom(types.NewAddressFromBytes(nil))} {
		id, err := c.CallCreateSubscription(ctx, o, NewCoordinatorRequest(coord))
		require.Nil(t, id)
		require.EqualError(t, err, "vrf: callCreateSubscription: invalid request: opts.From is unset, and the subscription id depends on the sender")
		id, err = c.CallRequestRandomWords(ctx, o, NewRandomWordsRequest(coord, hash, one, 1, 1, 1, false))
		require.Nil(t, id)
		require.EqualError(t, err, "vrf: callRequestRandomWords: invalid request: opts.From is unset, and the coordinator checks the sender is a consumer")
	}
}
