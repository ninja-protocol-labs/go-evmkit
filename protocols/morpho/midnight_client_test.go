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

func TestMidnightReadsSendCallAndDecode(t *testing.T) {
	midnight := types.MustNewAddressFromHex("0xAdedD8ab6dE832766Fedf0FaC4992E5C4D3EA18A")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	other := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	market := NewMidnightMarket(big.NewInt(8453), midnight, other, []MidnightCollateralParams{
		*NewMidnightCollateralParams(other, big.NewInt(860_000_000_000_000_000), big.NewInt(300_000_000_000_000_000), user),
	}, big.NewInt(1_798_210_800), big.NewInt(3_000_000_000), types.ZeroAddress(), types.ZeroAddress())
	id, err := market.ID()
	require.NoError(t, err)
	opts := bind.NewCallOptions().WithFrom(user).WithBlock("0x1b4")
	units := big.NewInt(2_000)

	addrWord, err := abi.Pack(abi.NewTypes(abi.Address), user)
	require.NoError(t, err)
	amountWord, err := abi.Pack(abi.NewTypes(abi.Uint256), big.NewInt(1_990))
	require.NoError(t, err)
	trueWord, err := abi.Pack(abi.NewTypes(abi.Bool), true)
	require.NoError(t, err)
	positionWords, err := abi.Pack(abi.NewTypes(abi.Uint128, abi.Uint128, abi.Uint128, abi.Uint128, abi.Uint128, abi.Uint128), big.NewInt(1), big.NewInt(2), big.NewInt(3), big.NewInt(4), big.NewInt(5), big.NewInt(6))
	require.NoError(t, err)
	stateWords, err := abi.Pack(abi.NewTypes(abi.Uint128, abi.Uint128, abi.Uint128, abi.Uint128, abi.Uint16, abi.Uint16, abi.Uint16, abi.Uint16, abi.Uint16, abi.Uint16, abi.Uint16, abi.Uint32, abi.Uint8), big.NewInt(10), big.NewInt(11), big.NewInt(12), big.NewInt(13), uint16(1), uint16(2), uint16(3), uint16(4), uint16(5), uint16(6), uint16(7), uint32(8), uint8(4))
	require.NoError(t, err)
	marketValue, err := market.Value()
	require.NoError(t, err)
	marketWords, err := abi.Pack(abi.NewTypes(midnightMarketTuple), marketValue)
	require.NoError(t, err)
	updatedWords, err := abi.Pack(abi.NewTypes(abi.Uint128, abi.Uint128, abi.Uint128), big.NewInt(7), big.NewInt(8), big.NewInt(9))
	require.NoError(t, err)

	isLltv, err := EncodeMidnightIsLltvEnabled(big.NewInt(860_000_000_000_000_000))
	require.NoError(t, err)
	isCursor, err := EncodeMidnightIsLiquidationCursorEnabled(big.NewInt(300_000_000_000_000_000))
	require.NoError(t, err)
	isAuthorized, err := EncodeMidnightIsAuthorized(user, other)
	require.NoError(t, err)
	consumed, err := EncodeMidnightConsumed(user, id)
	require.NoError(t, err)
	defaultCbp, err := EncodeMidnightDefaultSettlementFeeCbp(other, 3)
	require.NoError(t, err)
	defaultFee, err := EncodeMidnightDefaultContinuousFee(other)
	require.NoError(t, err)
	position, err := EncodeMidnightPosition(id, user)
	require.NoError(t, err)
	collateral, err := EncodeMidnightCollateral(id, user, 0)
	require.NoError(t, err)
	marketState, err := EncodeMidnightMarketState(id)
	require.NoError(t, err)
	toMarket, err := EncodeMidnightToMarket(id)
	require.NoError(t, err)
	locked, err := EncodeMidnightLiquidationLocked(id, user)
	require.NoError(t, err)
	healthy, err := EncodeMidnightIsHealthy(market, user)
	require.NoError(t, err)
	settlementFee, err := EncodeMidnightSettlementFee(id, big.NewInt(86_400))
	require.NoError(t, err)
	updateView, err := EncodeMidnightUpdatePositionView(market, user)
	require.NoError(t, err)
	repay, err := EncodeMidnightRepay(market, units, user)
	require.NoError(t, err)
	withdraw, err := EncodeMidnightWithdraw(market, units, user, other)
	require.NoError(t, err)
	supplyCollateral, err := EncodeMidnightSupplyCollateral(market, 0, units, user)
	require.NoError(t, err)
	withdrawCollateral, err := EncodeMidnightWithdrawCollateral(market, 0, units, user, other)
	require.NoError(t, err)
	updatePosition, err := EncodeMidnightUpdatePosition(market, user)
	require.NoError(t, err)
	touchMarket, err := EncodeMidnightTouchMarket(market)
	require.NoError(t, err)

	for _, tc := range []struct {
		name     string
		calldata []byte
		result   []byte
		call     func(m *Midnight) (any, error)
		want     string
	}{
		{"configurator", EncodeMidnightConfigurator(), addrWord, func(m *Midnight) (any, error) {
			return m.GetConfigurator(t.Context(), opts, NewMidnightRequest(midnight))
		}, user.String()},
		{"feeSetter", EncodeMidnightFeeSetter(), addrWord, func(m *Midnight) (any, error) {
			return m.GetFeeSetter(t.Context(), opts, NewMidnightRequest(midnight))
		}, user.String()},
		{"feeClaimer", EncodeMidnightFeeClaimer(), addrWord, func(m *Midnight) (any, error) {
			return m.GetFeeClaimer(t.Context(), opts, NewMidnightRequest(midnight))
		}, user.String()},
		{"tickSpacingSetter", EncodeMidnightTickSpacingSetter(), addrWord, func(m *Midnight) (any, error) {
			return m.GetTickSpacingSetter(t.Context(), opts, NewMidnightRequest(midnight))
		}, user.String()},
		{"isLltvEnabled", isLltv, trueWord, func(m *Midnight) (any, error) {
			return m.IsLltvEnabled(t.Context(), opts, NewMidnightEnabledRequest(midnight, big.NewInt(860_000_000_000_000_000)))
		}, "true"},
		{"isLiquidationCursorEnabled", isCursor, trueWord, func(m *Midnight) (any, error) {
			return m.IsLiquidationCursorEnabled(t.Context(), opts, NewMidnightEnabledRequest(midnight, big.NewInt(300_000_000_000_000_000)))
		}, "true"},
		{"isAuthorized", isAuthorized, trueWord, func(m *Midnight) (any, error) {
			return m.IsAuthorized(t.Context(), opts, NewMidnightIsAuthorizedRequest(midnight, user, other))
		}, "true"},
		{"consumed", consumed, amountWord, func(m *Midnight) (any, error) {
			return m.GetConsumed(t.Context(), opts, NewMidnightConsumedRequest(midnight, user, id))
		}, "1990"},
		{"defaultSettlementFeeCbp", defaultCbp, amountWord, func(m *Midnight) (any, error) {
			return m.GetDefaultSettlementFeeCbp(t.Context(), opts, NewMidnightDefaultSettlementFeeRequest(midnight, other, 3))
		}, "1990"},
		{"defaultContinuousFee", defaultFee, amountWord, func(m *Midnight) (any, error) {
			return m.GetDefaultContinuousFee(t.Context(), opts, NewMidnightLoanTokenRequest(midnight, other))
		}, "1990"},
		{"position", position, positionWords, func(m *Midnight) (any, error) {
			p, err := m.GetPosition(t.Context(), opts, NewMidnightPositionRequest(midnight, id, user))
			if err != nil {
				return nil, err
			}
			return []*big.Int{p.Credit, p.PendingFee, p.LastLossFactor, p.LastAccrual, p.Debt, p.CollateralBitmap}, nil
		}, "[1 2 3 4 5 6]"},
		{"collateral", collateral, amountWord, func(m *Midnight) (any, error) {
			return m.GetCollateral(t.Context(), opts, NewMidnightCollateralRequest(midnight, id, user, 0))
		}, "1990"},
		{"marketState", marketState, stateWords, func(m *Midnight) (any, error) {
			s, err := m.GetMarketState(t.Context(), opts, NewMidnightIDRequest(midnight, id))
			if err != nil {
				return nil, err
			}
			return fmt.Sprint(s.TotalUnits, s.LossFactor, s.Withdrawable, s.ContinuousFeeCredit, s.SettlementFeeCbps, s.ContinuousFee, s.TickSpacing), nil
		}, "10 11 12 13 [1 2 3 4 5 6 7] 8 4"},
		{"toMarket", toMarket, marketWords, func(m *Midnight) (any, error) {
			got, err := m.GetMarket(t.Context(), opts, NewMidnightIDRequest(midnight, id))
			if err != nil {
				return nil, err
			}
			return got.ID()
		}, id.String()},
		{"liquidationLocked", locked, trueWord, func(m *Midnight) (any, error) {
			return m.IsLiquidationLocked(t.Context(), opts, NewMidnightPositionRequest(midnight, id, user))
		}, "true"},
		{"isHealthy", healthy, trueWord, func(m *Midnight) (any, error) {
			return m.IsHealthy(t.Context(), opts, NewMidnightMarketUserRequest(midnight, market, user))
		}, "true"},
		{"settlementFee", settlementFee, amountWord, func(m *Midnight) (any, error) {
			return m.GetSettlementFee(t.Context(), opts, NewMidnightSettlementFeeRequest(midnight, id, big.NewInt(86_400)))
		}, "1990"},
		{"updatePositionView", updateView, updatedWords, func(m *Midnight) (any, error) {
			u, err := m.GetUpdatedPosition(t.Context(), opts, NewMidnightMarketUserRequest(midnight, market, user))
			if err != nil {
				return nil, err
			}
			return []*big.Int{u.Credit, u.PendingFee, u.AccruedFee}, nil
		}, "[7 8 9]"},
		{"callRepay", repay, nil, func(m *Midnight) (any, error) {
			return "done", m.CallRepay(t.Context(), opts, NewMidnightRepayRequest(midnight, market, units, user))
		}, "done"},
		{"callWithdraw", withdraw, nil, func(m *Midnight) (any, error) {
			return "done", m.CallWithdraw(t.Context(), opts, NewMidnightWithdrawRequest(midnight, market, units, user, other))
		}, "done"},
		{"callSupplyCollateral", supplyCollateral, nil, func(m *Midnight) (any, error) {
			return "done", m.CallSupplyCollateral(t.Context(), opts, NewMidnightSupplyCollateralRequest(midnight, market, 0, units, user))
		}, "done"},
		{"callWithdrawCollateral", withdrawCollateral, nil, func(m *Midnight) (any, error) {
			return "done", m.CallWithdrawCollateral(t.Context(), opts, NewMidnightWithdrawCollateralRequest(midnight, market, 0, units, user, other))
		}, "done"},
		{"callUpdatePosition", updatePosition, updatedWords, func(m *Midnight) (any, error) {
			u, err := m.CallUpdatePosition(t.Context(), opts, NewMidnightMarketUserRequest(midnight, market, user))
			if err != nil {
				return nil, err
			}
			return []*big.Int{u.Credit, u.PendingFee, u.AccruedFee}, nil
		}, "[7 8 9]"},
		{"callTouchMarket", touchMarket, id.Bytes(), func(m *Midnight) (any, error) {
			return m.CallTouchMarket(t.Context(), opts, NewMidnightMarketRequest(midnight, market))
		}, id.String()},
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
				require.Equal(t, midnight.String(), call.To)
				require.Equal(t, user.String(), call.From)
				require.Equal(t, encoding.Hex.EncodePrefixed(tc.calldata), call.Data)
				require.Equal(t, "0x1b4", params[1])
				*e.Result.(*string) = encoding.Hex.EncodePrefixed(tc.result)
				return nil
			}).Once()

			got, err := tc.call(NewMidnight(c))
			require.NoError(t, err)
			require.Equal(t, tc.want, fmt.Sprint(got))
		})
	}
}

func TestMidnightWritesSignAndSend(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	sender := core.PubkeyToAddress(key.PublicKey())
	midnight := types.MustNewAddressFromHex("0xAdedD8ab6dE832766Fedf0FaC4992E5C4D3EA18A")
	other := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	market := NewMidnightMarket(big.NewInt(8453), midnight, other, []MidnightCollateralParams{
		*NewMidnightCollateralParams(other, big.NewInt(860_000_000_000_000_000), big.NewInt(300_000_000_000_000_000), other),
	}, big.NewInt(1_798_210_800), big.NewInt(3_000_000_000), types.ZeroAddress(), types.ZeroAddress())
	units := big.NewInt(1_000_000)

	repay, err := EncodeMidnightRepay(market, units, sender)
	require.NoError(t, err)
	withdraw, err := EncodeMidnightWithdraw(market, units, sender, sender)
	require.NoError(t, err)
	supplyCollateral, err := EncodeMidnightSupplyCollateral(market, 0, units, sender)
	require.NoError(t, err)
	withdrawCollateral, err := EncodeMidnightWithdrawCollateral(market, 0, units, sender, sender)
	require.NoError(t, err)
	setIsAuthorized, err := EncodeMidnightSetIsAuthorized(other, true, sender)
	require.NoError(t, err)
	updatePosition, err := EncodeMidnightUpdatePosition(market, sender)
	require.NoError(t, err)
	touchMarket, err := EncodeMidnightTouchMarket(market)
	require.NoError(t, err)
	multicall, err := EncodeMidnightMulticall([][]byte{repay, withdraw})
	require.NoError(t, err)

	for _, tc := range []struct {
		name     string
		calldata []byte
		send     func(m *Midnight, opts *bind.TransactOptions) (core.Transaction, error)
	}{
		{"repay", repay, func(m *Midnight, opts *bind.TransactOptions) (core.Transaction, error) {
			return m.Repay(t.Context(), opts, NewMidnightRepayRequest(midnight, market, units, sender))
		}},
		{"withdraw", withdraw, func(m *Midnight, opts *bind.TransactOptions) (core.Transaction, error) {
			return m.Withdraw(t.Context(), opts, NewMidnightWithdrawRequest(midnight, market, units, sender, sender))
		}},
		{"supplyCollateral", supplyCollateral, func(m *Midnight, opts *bind.TransactOptions) (core.Transaction, error) {
			return m.SupplyCollateral(t.Context(), opts, NewMidnightSupplyCollateralRequest(midnight, market, 0, units, sender))
		}},
		{"withdrawCollateral", withdrawCollateral, func(m *Midnight, opts *bind.TransactOptions) (core.Transaction, error) {
			return m.WithdrawCollateral(t.Context(), opts, NewMidnightWithdrawCollateralRequest(midnight, market, 0, units, sender, sender))
		}},
		{"setIsAuthorized", setIsAuthorized, func(m *Midnight, opts *bind.TransactOptions) (core.Transaction, error) {
			return m.SetIsAuthorized(t.Context(), opts, NewMidnightSetIsAuthorizedRequest(midnight, other, true, sender))
		}},
		{"updatePosition", updatePosition, func(m *Midnight, opts *bind.TransactOptions) (core.Transaction, error) {
			return m.UpdatePosition(t.Context(), opts, NewMidnightMarketUserRequest(midnight, market, sender))
		}},
		{"touchMarket", touchMarket, func(m *Midnight, opts *bind.TransactOptions) (core.Transaction, error) {
			return m.TouchMarket(t.Context(), opts, NewMidnightMarketRequest(midnight, market))
		}},
		{"multicall", multicall, func(m *Midnight, opts *bind.TransactOptions) (core.Transaction, error) {
			return m.Multicall(t.Context(), opts, NewMidnightMulticallRequest(midnight, [][]byte{repay, withdraw}))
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

			signed, err := tc.send(NewMidnight(c), bind.NewTransactOptions(key, tmpl))
			require.NoError(t, err)
			hash, err := signed.Hash()
			require.NoError(t, err)
			require.True(t, hash.Equal(core.Keccak256(raw)))

			decoded, err := core.DecodeTransaction(raw)
			require.NoError(t, err)
			dyn, ok := decoded.(*core.DynamicFeeTx)
			require.True(t, ok)
			require.True(t, dyn.To.Equal(midnight))
			require.Zero(t, dyn.Value.Sign())
			require.Equal(t, tc.calldata, dyn.Data)
		})
	}
}

func TestMidnightRejectsBadInputAndMapsReverts(t *testing.T) {
	midnight := types.MustNewAddressFromHex("0xAdedD8ab6dE832766Fedf0FaC4992E5C4D3EA18A")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	market := NewMidnightMarket(big.NewInt(8453), midnight, user, []MidnightCollateralParams{
		*NewMidnightCollateralParams(user, big.NewInt(1), big.NewInt(1), user),
	}, big.NewInt(1), big.NewInt(1), types.ZeroAddress(), types.ZeroAddress())
	one := big.NewInt(1)
	ctx := t.Context()
	var m IMidnight = NewMidnight(mocks.NewClient(t))

	for _, opts := range []*bind.CallOptions{nil, bind.NewCallOptions(), bind.NewCallOptions().WithFrom(types.NewAddressFromBytes(nil)), bind.NewCallOptions().WithFrom(user).WithValue(one)} {
		for name, call := range map[string]func() error{
			"callRepay": func() error {
				return m.CallRepay(ctx, opts, NewMidnightRepayRequest(midnight, market, one, user))
			},
			"callWithdraw": func() error {
				return m.CallWithdraw(ctx, opts, NewMidnightWithdrawRequest(midnight, market, one, user, user))
			},
			"callSupplyCollateral": func() error {
				return m.CallSupplyCollateral(ctx, opts, NewMidnightSupplyCollateralRequest(midnight, market, 0, one, user))
			},
			"callWithdrawCollateral": func() error {
				return m.CallWithdrawCollateral(ctx, opts, NewMidnightWithdrawCollateralRequest(midnight, market, 0, one, user, user))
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
	_, err = m.Repay(ctx, valued, NewMidnightRepayRequest(midnight, market, one, user))
	require.EqualError(t, err, "morpho: repay: invalid request: value 1 sent to a nonpayable function")
	_, err = m.Withdraw(ctx, nil, NewMidnightWithdrawRequest(midnight, market, new(big.Int).Lsh(one, 128), user, user))
	require.EqualError(t, err, "morpho: withdraw: invalid request: units 340282366920938463463374607431768211456 is nil or not a uint128")
	_, err = m.SupplyCollateral(ctx, nil, NewMidnightSupplyCollateralRequest(midnight, market, 1, one, user))
	require.EqualError(t, err, "morpho: supplyCollateral: invalid request: collateral index 1 is outside the market's 1 collaterals")
	_, err = m.Multicall(ctx, nil, NewMidnightMulticallRequest(midnight, [][]byte{{0x01}}))
	require.EqualError(t, err, "morpho: multicall: invalid request: calls[0] is 1 bytes, shorter than a selector")
	_, err = m.SetIsAuthorized(ctx, nil, NewMidnightSetIsAuthorizedRequest(midnight, user, true, types.ZeroAddress()))
	require.EqualError(t, err, "morpho: setIsAuthorized: invalid request: onBehalf is nil or the zero address")
	_, err = m.GetPosition(ctx, nil, NewMidnightPositionRequest(midnight, nil, user))
	require.EqualError(t, err, "morpho: position: invalid request: id is nil")
	_, err = m.GetCollateral(ctx, nil, NewMidnightCollateralRequest(midnight, types.NewHashFromBytes(nil), user, 128))
	require.EqualError(t, err, "morpho: collateral: invalid request: collateral index 128 is not below 128")
	_, err = m.GetDefaultSettlementFeeCbp(ctx, nil, NewMidnightDefaultSettlementFeeRequest(midnight, user, 7))
	require.EqualError(t, err, "morpho: defaultSettlementFeeCbp: invalid request: settlement fee index 7 is not 0 to 6")
	_, err = m.GetMarket(ctx, nil, nil)
	require.EqualError(t, err, "morpho: toMarket: invalid request: request is nil")
	_, err = m.CallUpdatePosition(ctx, bind.NewCallOptions().WithValue(one), NewMidnightMarketUserRequest(midnight, market, user))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	_, err = m.CallTouchMarket(ctx, nil, NewMidnightMarketRequest(midnight, nil))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)

	unauthorized := abi.NewError("Unauthorized", nil).Selector()
	revert := fmt.Errorf("rpc: eth_call: %w", &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: []byte(`"` + encoding.Hex.EncodePrefixed(unauthorized[:]) + `"`)})
	dial := errors.New("dial tcp: connection refused")
	for _, tc := range []struct {
		rpcErr   error
		sentinel error
	}{
		{revert, ErrUnauthorized},
		{dial, dial},
	} {
		c := mocks.NewClient(t)
		c.EXPECT().Call(mock.Anything, mock.Anything).Return(tc.rpcErr).Once()
		err := NewMidnight(c).CallWithdraw(ctx, bind.NewCallOptions().WithFrom(user), NewMidnightWithdrawRequest(midnight, market, one, user, user))
		require.ErrorIs(t, err, tc.sentinel)
		require.ErrorContains(t, err, "morpho: callWithdraw: ")
	}
}
