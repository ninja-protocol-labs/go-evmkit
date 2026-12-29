package morpho

import (
	"context"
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

func TestBlueReadsSendCallAndDecode(t *testing.T) {
	blue := types.MustNewAddressFromHex("0xBBBBBbbBBb9cC5e90e3b3Af64bdAF62C37EEFFCb")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	other := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	id := types.MustNewHashFromHex("0x8793cf302b8ffd655ab97bd1c695dbd967807e8367a65cb2f4edaf1380ba1bda")
	params := NewMarketParams(user, other, user, other, big.NewInt(860_000_000_000_000_000))
	market := NewMarket(big.NewInt(1), big.NewInt(2), big.NewInt(3), big.NewInt(4), big.NewInt(5), big.NewInt(6))
	opts := bind.NewCallOptions().WithFrom(user).WithBlock("0x1b4")
	amount := big.NewInt(2_000)
	none := new(big.Int)

	addrWord, err := abi.Pack(abi.NewTypes(abi.Address), user)
	require.NoError(t, err)
	amountWord, err := abi.Pack(abi.NewTypes(abi.Uint256), big.NewInt(1_990))
	require.NoError(t, err)
	trueWord, err := abi.Pack(abi.NewTypes(abi.Bool), true)
	require.NoError(t, err)
	marketWords, err := abi.Pack(abi.NewTypes(abi.Uint128, abi.Uint128, abi.Uint128, abi.Uint128, abi.Uint128, abi.Uint128), big.NewInt(1), big.NewInt(2), big.NewInt(3), big.NewInt(4), big.NewInt(5), big.NewInt(6))
	require.NoError(t, err)
	positionWords, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint128, abi.Uint128), big.NewInt(7), big.NewInt(8), big.NewInt(9))
	require.NoError(t, err)
	paramsWords, err := abi.Pack(abi.NewTypes(abi.Address, abi.Address, abi.Address, abi.Address, abi.Uint256), user, other, user, other, big.NewInt(860_000_000_000_000_000))
	require.NoError(t, err)
	pairWords, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint256), big.NewInt(10), big.NewInt(11))
	require.NoError(t, err)
	paramsID, err := params.ID()
	require.NoError(t, err)
	isIrm, err := EncodeBlueIsIrmEnabled(other)
	require.NoError(t, err)
	isLltv, err := EncodeBlueIsLltvEnabled(params.Lltv)
	require.NoError(t, err)
	isAuthorized, err := EncodeBlueIsAuthorized(user, other)
	require.NoError(t, err)
	nonce, err := EncodeBlueNonce(user)
	require.NoError(t, err)
	marketCall, err := EncodeBlueMarket(id)
	require.NoError(t, err)
	positionCall, err := EncodeBluePosition(id, user)
	require.NoError(t, err)
	paramsCall, err := EncodeBlueIDToMarketParams(id)
	require.NoError(t, err)
	borrowRate, err := EncodeIrmBorrowRateView(params, market)
	require.NoError(t, err)
	rateAtTarget, err := EncodeIrmRateAtTarget(id)
	require.NoError(t, err)
	supply, err := EncodeBlueSupply(params, amount, none, user)
	require.NoError(t, err)
	withdraw, err := EncodeBlueWithdraw(params, amount, none, user, other)
	require.NoError(t, err)
	borrow, err := EncodeBlueBorrow(params, amount, none, user, other)
	require.NoError(t, err)
	repay, err := EncodeBlueRepay(params, none, amount, user)
	require.NoError(t, err)
	supplyCollateral, err := EncodeBlueSupplyCollateral(params, amount, user)
	require.NoError(t, err)
	withdrawCollateral, err := EncodeBlueWithdrawCollateral(params, amount, user, other)
	require.NoError(t, err)

	for _, tc := range []struct {
		name     string
		calldata []byte
		result   []byte
		call     func(b *Blue) (any, error)
		want     string
	}{
		{"owner", EncodeBlueOwner(), addrWord, func(b *Blue) (any, error) { return b.GetOwner(t.Context(), opts, NewBlueRequest(blue)) }, user.String()},
		{"feeRecipient", EncodeBlueFeeRecipient(), addrWord, func(b *Blue) (any, error) { return b.GetFeeRecipient(t.Context(), opts, NewBlueRequest(blue)) }, user.String()},
		{"DOMAIN_SEPARATOR", EncodeBlueDomainSeparator(), amountWord, func(b *Blue) (any, error) { return b.GetDomainSeparator(t.Context(), opts, NewBlueRequest(blue)) }, "0x00000000000000000000000000000000000000000000000000000000000007c6"},
		{"isIrmEnabled", isIrm, trueWord, func(b *Blue) (any, error) {
			return b.IsIrmEnabled(t.Context(), opts, NewBlueAccountRequest(blue, other))
		}, "true"},
		{"isLltvEnabled", isLltv, trueWord, func(b *Blue) (any, error) {
			return b.IsLltvEnabled(t.Context(), opts, NewBlueLltvRequest(blue, params.Lltv))
		}, "true"},
		{"isAuthorized", isAuthorized, trueWord, func(b *Blue) (any, error) {
			return b.IsAuthorized(t.Context(), opts, NewBlueIsAuthorizedRequest(blue, user, other))
		}, "true"},
		{"nonce", nonce, amountWord, func(b *Blue) (any, error) { return b.GetNonce(t.Context(), opts, NewBlueAccountRequest(blue, user)) }, "1990"},
		{"market", marketCall, marketWords, func(b *Blue) (any, error) {
			m, err := b.GetMarket(t.Context(), opts, NewBlueIDRequest(blue, id))
			if err != nil {
				return nil, err
			}
			return []*big.Int{m.TotalSupplyAssets, m.TotalSupplyShares, m.TotalBorrowAssets, m.TotalBorrowShares, m.LastUpdate, m.Fee}, nil
		}, "[1 2 3 4 5 6]"},
		{"position", positionCall, positionWords, func(b *Blue) (any, error) {
			p, err := b.GetPosition(t.Context(), opts, NewBluePositionRequest(blue, id, user))
			if err != nil {
				return nil, err
			}
			return []*big.Int{p.SupplyShares, p.BorrowShares, p.Collateral}, nil
		}, "[7 8 9]"},
		{"idToMarketParams", paramsCall, paramsWords, func(b *Blue) (any, error) {
			p, err := b.GetMarketParams(t.Context(), opts, NewBlueIDRequest(blue, id))
			if err != nil {
				return nil, err
			}
			return p.ID()
		}, paramsID.String()},
		{"borrowRateView", borrowRate, amountWord, func(b *Blue) (any, error) {
			return b.GetBorrowRateView(t.Context(), opts, NewBlueBorrowRateRequest(blue, params, market))
		}, "1990"},
		{"rateAtTarget", rateAtTarget, amountWord, func(b *Blue) (any, error) { return b.GetRateAtTarget(t.Context(), opts, NewBlueIDRequest(blue, id)) }, "1990"},
		{"price", EncodeOraclePrice(), amountWord, func(b *Blue) (any, error) { return b.GetOraclePrice(t.Context(), opts, NewBlueRequest(blue)) }, "1990"},
		{"callSupply", supply, pairWords, func(b *Blue) (any, error) {
			out, err := b.CallSupply(t.Context(), opts, NewBlueSupplyRequest(blue, params, amount, none, user))
			if err != nil {
				return nil, err
			}
			return []*big.Int{out.Assets, out.Shares}, nil
		}, "[10 11]"},
		{"callWithdraw", withdraw, pairWords, func(b *Blue) (any, error) {
			out, err := b.CallWithdraw(t.Context(), opts, NewBlueWithdrawRequest(blue, params, amount, none, user, other))
			if err != nil {
				return nil, err
			}
			return []*big.Int{out.Assets, out.Shares}, nil
		}, "[10 11]"},
		{"callBorrow", borrow, pairWords, func(b *Blue) (any, error) {
			out, err := b.CallBorrow(t.Context(), opts, NewBlueWithdrawRequest(blue, params, amount, none, user, other))
			if err != nil {
				return nil, err
			}
			return []*big.Int{out.Assets, out.Shares}, nil
		}, "[10 11]"},
		{"callRepay", repay, pairWords, func(b *Blue) (any, error) {
			out, err := b.CallRepay(t.Context(), opts, NewBlueSupplyRequest(blue, params, none, amount, user))
			if err != nil {
				return nil, err
			}
			return []*big.Int{out.Assets, out.Shares}, nil
		}, "[10 11]"},
		{"callSupplyCollateral", supplyCollateral, nil, func(b *Blue) (any, error) {
			return "done", b.CallSupplyCollateral(t.Context(), opts, NewBlueSupplyCollateralRequest(blue, params, amount, user))
		}, "done"},
		{"callWithdrawCollateral", withdrawCollateral, nil, func(b *Blue) (any, error) {
			return "done", b.CallWithdrawCollateral(t.Context(), opts, NewBlueWithdrawCollateralRequest(blue, params, amount, user, other))
		}, "done"},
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
				require.Equal(t, blue.String(), call.To)
				require.Equal(t, user.String(), call.From)
				require.Equal(t, encoding.Hex.EncodePrefixed(tc.calldata), call.Data)
				require.Equal(t, "0x1b4", params[1])
				*e.Result.(*string) = encoding.Hex.EncodePrefixed(tc.result)
				return nil
			}).Once()

			got, err := tc.call(NewBlue(c))
			require.NoError(t, err)
			require.Equal(t, tc.want, fmt.Sprint(got))
		})
	}
}

func TestBlueExpectedMarketPinsTheBlock(t *testing.T) {
	blue := types.MustNewAddressFromHex("0xBBBBBbbBBb9cC5e90e3b3Af64bdAF62C37EEFFCb")
	irm := types.MustNewAddressFromHex("0x46415998764C29aB2a25CbeA6254146D50D22687")
	token := types.MustNewAddressFromHex("0x833589fCD6eDb6E08f4c7C32D4f71b54bdA02913")
	head := types.MustNewHashFromHex("0x00000000000000000000000000000000000000000000000000000000000000aa")
	supplyShares, ok := new(big.Int).SetString("981377559602012243817", 10)
	require.True(t, ok)
	borrowShares, ok := new(big.Int).SetString("870885909482314447123", 10)
	require.True(t, ok)
	stored, err := abi.Pack(abi.NewTypes(abi.Uint128, abi.Uint128, abi.Uint128, abi.Uint128, abi.Uint128, abi.Uint128), big.NewInt(1_099_418_160_634_930), supplyShares, big.NewInt(989_676_038_204_617), borrowShares, big.NewInt(1_798_522_516), big.NewInt(100_000_000_000_000_000))
	require.NoError(t, err)
	rate, err := abi.Pack(abi.NewTypes(abi.Uint256), big.NewInt(1_500_000_000))
	require.NoError(t, err)
	rateSelector := irmBorrowRateViewFn.Selector()

	for _, tc := range []struct {
		params *MarketParams
		opts   *bind.CallOptions
		lookup string
		tag    string
		calls  int
		want   string
	}{
		{NewMarketParams(token, token, token, irm, big.NewInt(1)), nil, rpc.MethodETHGetBlockByNumber, rpc.BlockTagLatest, 2, "[1099546430961218 981389008239809601735 989804308530905 870885909482314447123 1798608916 100000000000000000]"},
		{NewMarketParams(token, token, token, irm, big.NewInt(1)), bind.NewCallOptions().WithBlock(head.String()), rpc.MethodETHGetBlockByHash, head.String(), 2, "[1099546430961218 981389008239809601735 989804308530905 870885909482314447123 1798608916 100000000000000000]"},
		{NewMarketParams(token, token, token, types.NewAddressFromBytes(nil), big.NewInt(1)), bind.NewCallOptions().WithBlock("0x10"), rpc.MethodETHGetBlockByNumber, "0x10", 1, "[1099418160634930 981377559602012243817 989676038204617 870885909482314447123 1798608916 100000000000000000]"},
	} {
		calls := 0
		c := mocks.NewClient(t)
		c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
			params, ok := e.Params.([]any)
			require.True(t, ok)
			if e.Method != rpc.MethodETHCall {
				require.Equal(t, tc.lookup, e.Method)
				require.Equal(t, tc.tag, params[0])
				e.Result.(*core.Block).Hash = head
				e.Result.(*core.Block).Timestamp = 1_798_608_916
				return nil
			}
			calls++
			require.Equal(t, head.String(), params[1])
			call := params[0].(*rpc.CallArgs)
			data, err := encoding.Hex.Decode(call.Data)
			require.NoError(t, err)
			if abi.Selector(data[:4]) == rateSelector {
				require.Equal(t, irm.String(), call.To)
				*e.Result.(*string) = encoding.Hex.EncodePrefixed(rate)
				return nil
			}
			require.Equal(t, blue.String(), call.To)
			*e.Result.(*string) = encoding.Hex.EncodePrefixed(stored)
			return nil
		})

		m, err := NewBlue(c).GetExpectedMarket(t.Context(), tc.opts, NewBlueMarketRequest(blue, tc.params))
		require.NoError(t, err)
		require.Equal(t, tc.calls, calls)
		require.Equal(t, tc.want, fmt.Sprint([]*big.Int{m.TotalSupplyAssets, m.TotalSupplyShares, m.TotalBorrowAssets, m.TotalBorrowShares, m.LastUpdate, m.Fee}))
	}

	pending := mocks.NewClient(t)
	pending.EXPECT().Call(mock.Anything, mock.Anything).Return(nil).Once()
	_, err = NewBlue(pending).GetExpectedMarket(t.Context(), bind.NewCallOptions().WithBlock("pending"), NewBlueMarketRequest(blue, NewMarketParams(token, token, token, irm, big.NewInt(1))))
	require.EqualError(t, err, "morpho: expectedMarket: block pending has no hash")
}

func TestBlueWritesSignAndSend(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	sender := core.PubkeyToAddress(key.PublicKey())
	blue := types.MustNewAddressFromHex("0xBBBBBbbBBb9cC5e90e3b3Af64bdAF62C37EEFFCb")
	other := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	params := NewMarketParams(other, other, other, other, big.NewInt(860_000_000_000_000_000))
	amount := big.NewInt(1_000_000)
	none := new(big.Int)
	authorization := NewAuthorization(sender, other, true, big.NewInt(0), big.NewInt(1_900_000_000))
	sig, err := authorization.Sign(big.NewInt(8453), blue, key)
	require.NoError(t, err)

	supply, err := EncodeBlueSupply(params, amount, none, sender)
	require.NoError(t, err)
	withdraw, err := EncodeBlueWithdraw(params, none, amount, sender, sender)
	require.NoError(t, err)
	borrow, err := EncodeBlueBorrow(params, amount, none, sender, sender)
	require.NoError(t, err)
	repay, err := EncodeBlueRepay(params, none, amount, sender)
	require.NoError(t, err)
	supplyCollateral, err := EncodeBlueSupplyCollateral(params, amount, sender)
	require.NoError(t, err)
	withdrawCollateral, err := EncodeBlueWithdrawCollateral(params, amount, sender, sender)
	require.NoError(t, err)
	setAuthorization, err := EncodeBlueSetAuthorization(other, false)
	require.NoError(t, err)
	withSig, err := EncodeBlueSetAuthorizationWithSig(authorization, sig)
	require.NoError(t, err)
	accrue, err := EncodeBlueAccrueInterest(params)
	require.NoError(t, err)

	for _, tc := range []struct {
		name     string
		calldata []byte
		send     func(b *Blue, opts *bind.TransactOptions) (core.Transaction, error)
	}{
		{"supply", supply, func(b *Blue, opts *bind.TransactOptions) (core.Transaction, error) {
			return b.Supply(t.Context(), opts, NewBlueSupplyRequest(blue, params, amount, none, sender))
		}},
		{"withdraw", withdraw, func(b *Blue, opts *bind.TransactOptions) (core.Transaction, error) {
			return b.Withdraw(t.Context(), opts, NewBlueWithdrawRequest(blue, params, none, amount, sender, sender))
		}},
		{"borrow", borrow, func(b *Blue, opts *bind.TransactOptions) (core.Transaction, error) {
			return b.Borrow(t.Context(), opts, NewBlueWithdrawRequest(blue, params, amount, none, sender, sender))
		}},
		{"repay", repay, func(b *Blue, opts *bind.TransactOptions) (core.Transaction, error) {
			return b.Repay(t.Context(), opts, NewBlueSupplyRequest(blue, params, none, amount, sender))
		}},
		{"supplyCollateral", supplyCollateral, func(b *Blue, opts *bind.TransactOptions) (core.Transaction, error) {
			return b.SupplyCollateral(t.Context(), opts, NewBlueSupplyCollateralRequest(blue, params, amount, sender))
		}},
		{"withdrawCollateral", withdrawCollateral, func(b *Blue, opts *bind.TransactOptions) (core.Transaction, error) {
			return b.WithdrawCollateral(t.Context(), opts, NewBlueWithdrawCollateralRequest(blue, params, amount, sender, sender))
		}},
		{"setAuthorization", setAuthorization, func(b *Blue, opts *bind.TransactOptions) (core.Transaction, error) {
			return b.SetAuthorization(t.Context(), opts, NewBlueSetAuthorizationRequest(blue, other, false))
		}},
		{"setAuthorizationWithSig", withSig, func(b *Blue, opts *bind.TransactOptions) (core.Transaction, error) {
			return b.SetAuthorizationWithSig(t.Context(), opts, NewBlueSetAuthorizationWithSigRequest(blue, authorization, sig))
		}},
		{"accrueInterest", accrue, func(b *Blue, opts *bind.TransactOptions) (core.Transaction, error) {
			return b.AccrueInterest(t.Context(), opts, NewBlueMarketRequest(blue, params))
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
				WithChainID(big.NewInt(8453)).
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

			signed, err := tc.send(NewBlue(c), bind.NewTransactOptions(key, tmpl))
			require.NoError(t, err)
			hash, err := signed.Hash()
			require.NoError(t, err)
			require.True(t, hash.Equal(core.Keccak256(raw)))

			decoded, err := core.DecodeTransaction(raw)
			require.NoError(t, err)
			dyn, ok := decoded.(*core.DynamicFeeTx)
			require.True(t, ok)
			require.True(t, dyn.To.Equal(blue))
			require.Zero(t, dyn.Value.Sign())
			require.Equal(t, tc.calldata, dyn.Data)
		})
	}
}

func TestBlueRejectsBadInputAndMapsReverts(t *testing.T) {
	blue := types.MustNewAddressFromHex("0xBBBBBbbBBb9cC5e90e3b3Af64bdAF62C37EEFFCb")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	params := NewMarketParams(user, user, user, user, big.NewInt(1))
	one := big.NewInt(1)
	none := new(big.Int)
	ctx := t.Context()
	var b IBlue = NewBlue(mocks.NewClient(t))

	for _, opts := range []*bind.CallOptions{nil, bind.NewCallOptions(), bind.NewCallOptions().WithFrom(types.NewAddressFromBytes(nil)), bind.NewCallOptions().WithFrom(user).WithValue(one)} {
		for name, call := range map[string]func() error{
			"callSupply": func() error {
				_, err := b.CallSupply(ctx, opts, NewBlueSupplyRequest(blue, params, one, none, user))
				return err
			},
			"callWithdraw": func() error {
				_, err := b.CallWithdraw(ctx, opts, NewBlueWithdrawRequest(blue, params, one, none, user, user))
				return err
			},
			"callBorrow": func() error {
				_, err := b.CallBorrow(ctx, opts, NewBlueWithdrawRequest(blue, params, one, none, user, user))
				return err
			},
			"callRepay": func() error {
				_, err := b.CallRepay(ctx, opts, NewBlueSupplyRequest(blue, params, none, one, user))
				return err
			},
			"callSupplyCollateral": func() error {
				return b.CallSupplyCollateral(ctx, opts, NewBlueSupplyCollateralRequest(blue, params, one, user))
			},
			"callWithdrawCollateral": func() error {
				return b.CallWithdrawCollateral(ctx, opts, NewBlueWithdrawCollateralRequest(blue, params, one, user, user))
			},
		} {
			err := call()
			require.ErrorIs(t, err, bind.ErrInvalidRequest, name)
			require.ErrorContains(t, err, "morpho: "+name+": invalid request: ", name)
		}
	}

	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	valued := bind.NewTransactOptions(key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)).WithValue(one)
	_, err = b.Supply(ctx, valued, NewBlueSupplyRequest(blue, params, one, none, user))
	require.EqualError(t, err, "morpho: supply: invalid request: value 1 sent to a nonpayable function")
	_, err = b.Borrow(ctx, nil, NewBlueWithdrawRequest(blue, params, one, one, user, user))
	require.EqualError(t, err, "morpho: borrow: invalid request: exactly one of assets 1 and shares 1 must be zero")
	_, err = b.GetPosition(ctx, nil, NewBluePositionRequest(blue, nil, user))
	require.EqualError(t, err, "morpho: position: invalid request: id is nil")
	_, err = b.GetExpectedMarket(ctx, nil, NewBlueMarketRequest(blue, nil))
	require.EqualError(t, err, "morpho: expectedMarket: invalid request: market params is nil")

	insufficient, err := abi.NewError("Error", abi.NewTypes(abi.String)).Encode("insufficient collateral")
	require.NoError(t, err)
	revert := fmt.Errorf("rpc: eth_call: %w", &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: []byte(`"` + encoding.Hex.EncodePrefixed(insufficient) + `"`)})
	dial := errors.New("dial tcp: connection refused")
	for _, tc := range []struct {
		rpcErr   error
		sentinel error
	}{
		{revert, ErrInsufficientCollateral},
		{dial, dial},
	} {
		c := mocks.NewClient(t)
		c.EXPECT().Call(mock.Anything, mock.Anything).Return(tc.rpcErr).Once()
		out, err := NewBlue(c).CallBorrow(ctx, bind.NewCallOptions().WithFrom(user), NewBlueWithdrawRequest(blue, params, one, none, user, user))
		require.Nil(t, out)
		require.ErrorIs(t, err, tc.sentinel)
		require.ErrorContains(t, err, "morpho: callBorrow: ")
	}
}
