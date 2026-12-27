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

func TestSpokeReadsSendCallAndDecode(t *testing.T) {
	spoke := types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")
	hub := types.MustNewAddressFromHex("0xCca852Bc40e560adC3b1Cc58CA5b55638ce826c9")
	weth := types.MustNewAddressFromHex("0xC02aaA39b223FE8D0A0e5C4F27eAD9083C756Cc2")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	gateway := types.MustNewAddressFromHex("0xe68ab4F90Fe026B9873F5F276eD2d7efBbbE42Be")
	opts := bind.NewCallOptions().WithFrom(user).WithBlock("0x1b4")
	id := big.NewInt(7)
	hf := big.NewInt(950_000_000_000_000_000)
	amount := big.NewInt(1_000_000)

	addrWord, err := abi.Pack(abi.NewTypes(abi.Address), weth)
	require.NoError(t, err)
	intWord, err := abi.Pack(abi.NewTypes(abi.Uint256), big.NewInt(16))
	require.NoError(t, err)
	trueWord, err := abi.Pack(abi.NewTypes(abi.Bool), true)
	require.NoError(t, err)
	limitWord, err := abi.Pack(abi.NewTypes(abi.Uint16), uint16(65_535))
	require.NoError(t, err)
	pairWord, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint256), big.NewInt(11), big.NewInt(12))
	require.NoError(t, err)
	statusWord, err := abi.Pack(abi.NewTypes(abi.Bool, abi.Bool), true, false)
	require.NoError(t, err)
	reserveWord, err := abi.Pack(getReserveFn.Outputs(), []any{weth, hub, uint16(0), uint8(18), big.NewInt(0), uint8(12), uint32(3)})
	require.NoError(t, err)
	configWord, err := abi.Pack(getReserveConfigFn.Outputs(), []any{big.NewInt(500), false, false, true, true})
	require.NoError(t, err)
	dynamicWord, err := abi.Pack(getDynamicReserveConfigFn.Outputs(), []any{uint16(8_000), uint32(10_500), uint16(1_000)})
	require.NoError(t, err)
	liquidationWord, err := abi.Pack(getLiquidationConfigFn.Outputs(), []any{big.NewInt(1_050_000_000_000_000_000), uint64(950_000_000_000_000_000), uint16(9_000)})
	require.NoError(t, err)
	accountWord, err := abi.Pack(getUserAccountDataFn.Outputs(), []any{big.NewInt(1), big.NewInt(2), big.NewInt(3), big.NewInt(4), big.NewInt(5), big.NewInt(6), big.NewInt(7)})
	require.NoError(t, err)
	positionWord, err := abi.Pack(getUserPositionFn.Outputs(), []any{big.NewInt(5), big.NewInt(6), big.NewInt(-7), big.NewInt(8), uint32(9)})
	require.NoError(t, err)

	reserveData, err := EncodeGetReserve(id)
	require.NoError(t, err)
	configData, err := EncodeGetReserveConfig(id)
	require.NoError(t, err)
	dynamicData, err := EncodeGetDynamicReserveConfig(id, 3)
	require.NoError(t, err)
	reserveIDData, err := EncodeGetReserveID(hub, big.NewInt(5))
	require.NoError(t, err)
	suppliedAssetsData, err := EncodeGetReserveSuppliedAssets(id)
	require.NoError(t, err)
	suppliedSharesData, err := EncodeGetReserveSuppliedShares(id)
	require.NoError(t, err)
	reserveDebtData, err := EncodeGetReserveDebt(id)
	require.NoError(t, err)
	reserveTotalDebtData, err := EncodeGetReserveTotalDebt(id)
	require.NoError(t, err)
	accountData, err := EncodeGetUserAccountData(user)
	require.NoError(t, err)
	riskPremiumData, err := EncodeGetUserLastRiskPremium(user)
	require.NoError(t, err)
	userSuppliedAssetsData, err := EncodeGetUserSuppliedAssets(id, user)
	require.NoError(t, err)
	userSuppliedSharesData, err := EncodeGetUserSuppliedShares(id, user)
	require.NoError(t, err)
	userDebtData, err := EncodeGetUserDebt(id, user)
	require.NoError(t, err)
	userTotalDebtData, err := EncodeGetUserTotalDebt(id, user)
	require.NoError(t, err)
	premiumDebtData, err := EncodeGetUserPremiumDebtRay(id, user)
	require.NoError(t, err)
	positionData, err := EncodeGetUserPosition(id, user)
	require.NoError(t, err)
	statusData, err := EncodeGetUserReserveStatus(id, user)
	require.NoError(t, err)
	bonusData, err := EncodeGetLiquidationBonus(id, user, hf)
	require.NoError(t, err)
	isPMData, err := EncodeIsPositionManager(user, gateway)
	require.NoError(t, err)
	activeData, err := EncodeIsPositionManagerActive(gateway)
	require.NoError(t, err)
	supplyData, err := EncodeSupply(id, amount, user)
	require.NoError(t, err)
	withdrawData, err := EncodeWithdraw(id, MaxAmount(), user)
	require.NoError(t, err)
	borrowData, err := EncodeBorrow(id, amount, user)
	require.NoError(t, err)
	repayData, err := EncodeRepay(id, MaxAmount(), user)
	require.NoError(t, err)

	r := NewSpokeRequest(spoke)
	rr := NewSpokeReserveRequest(spoke, id)
	ur := NewSpokeUserRequest(spoke, user)
	urr := NewSpokeUserReserveRequest(spoke, id, user)
	for _, tc := range []struct {
		name     string
		calldata []byte
		result   []byte
		call     func(s *Spoke) (any, error)
		want     string
	}{
		{"oracle", EncodeOracle(), addrWord, func(s *Spoke) (any, error) { return s.GetOracle(t.Context(), opts, r) }, weth.String()},
		{"maxUserReservesLimit", EncodeMaxUserReservesLimit(), limitWord, func(s *Spoke) (any, error) { return s.GetMaxUserReservesLimit(t.Context(), opts, r) }, "65535"},
		{"getLiquidationLogic", EncodeGetLiquidationLogic(), addrWord, func(s *Spoke) (any, error) { return s.GetLiquidationLogic(t.Context(), opts, r) }, weth.String()},
		{"getLiquidationConfig", EncodeGetLiquidationConfig(), liquidationWord, func(s *Spoke) (any, error) { return s.GetLiquidationConfig(t.Context(), opts, r) }, "&{1050000000000000000 950000000000000000 9000}"},
		{"getReserveCount", EncodeGetReserveCount(), intWord, func(s *Spoke) (any, error) { return s.GetReserveCount(t.Context(), opts, r) }, "16"},
		{"getReserve", reserveData, reserveWord, func(s *Spoke) (any, error) { return s.GetReserve(t.Context(), opts, rr) }, fmt.Sprint(NewReserve(weth, hub, 0, 18, big.NewInt(0), 12, 3))},
		{"getReserveConfig", configData, configWord, func(s *Spoke) (any, error) { return s.GetReserveConfig(t.Context(), opts, rr) }, "&{500 false false true true}"},
		{"getDynamicReserveConfig", dynamicData, dynamicWord, func(s *Spoke) (any, error) {
			return s.GetDynamicReserveConfig(t.Context(), opts, NewGetDynamicReserveConfigRequest(spoke, id, 3))
		}, "&{8000 10500 1000}"},
		{"getReserveId", reserveIDData, intWord, func(s *Spoke) (any, error) {
			return s.GetReserveID(t.Context(), opts, NewGetReserveIDRequest(spoke, hub, big.NewInt(5)))
		}, "16"},
		{"getReserveSuppliedAssets", suppliedAssetsData, intWord, func(s *Spoke) (any, error) { return s.GetReserveSuppliedAssets(t.Context(), opts, rr) }, "16"},
		{"getReserveSuppliedShares", suppliedSharesData, intWord, func(s *Spoke) (any, error) { return s.GetReserveSuppliedShares(t.Context(), opts, rr) }, "16"},
		{"getReserveDebt", reserveDebtData, pairWord, func(s *Spoke) (any, error) { return s.GetReserveDebt(t.Context(), opts, rr) }, "&{11 12}"},
		{"getReserveTotalDebt", reserveTotalDebtData, intWord, func(s *Spoke) (any, error) { return s.GetReserveTotalDebt(t.Context(), opts, rr) }, "16"},
		{"getUserAccountData", accountData, accountWord, func(s *Spoke) (any, error) { return s.GetUserAccountData(t.Context(), opts, ur) }, "&{1 2 3 4 5 6 7}"},
		{"getUserLastRiskPremium", riskPremiumData, intWord, func(s *Spoke) (any, error) { return s.GetUserLastRiskPremium(t.Context(), opts, ur) }, "16"},
		{"getUserSuppliedAssets", userSuppliedAssetsData, intWord, func(s *Spoke) (any, error) { return s.GetUserSuppliedAssets(t.Context(), opts, urr) }, "16"},
		{"getUserSuppliedShares", userSuppliedSharesData, intWord, func(s *Spoke) (any, error) { return s.GetUserSuppliedShares(t.Context(), opts, urr) }, "16"},
		{"getUserDebt", userDebtData, pairWord, func(s *Spoke) (any, error) { return s.GetUserDebt(t.Context(), opts, urr) }, "&{11 12}"},
		{"getUserTotalDebt", userTotalDebtData, intWord, func(s *Spoke) (any, error) { return s.GetUserTotalDebt(t.Context(), opts, urr) }, "16"},
		{"getUserPremiumDebtRay", premiumDebtData, intWord, func(s *Spoke) (any, error) { return s.GetUserPremiumDebtRay(t.Context(), opts, urr) }, "16"},
		{"getUserPosition", positionData, positionWord, func(s *Spoke) (any, error) { return s.GetUserPosition(t.Context(), opts, urr) }, "&{5 6 -7 8 9}"},
		{"getUserReserveStatus", statusData, statusWord, func(s *Spoke) (any, error) { return s.GetUserReserveStatus(t.Context(), opts, urr) }, "&{true false}"},
		{"getLiquidationBonus", bonusData, intWord, func(s *Spoke) (any, error) {
			return s.GetLiquidationBonus(t.Context(), opts, NewGetLiquidationBonusRequest(spoke, id, user, hf))
		}, "16"},
		{"isPositionManager", isPMData, trueWord, func(s *Spoke) (any, error) {
			return s.IsPositionManager(t.Context(), opts, NewIsPositionManagerRequest(spoke, user, gateway))
		}, "true"},
		{"isPositionManagerActive", activeData, trueWord, func(s *Spoke) (any, error) {
			return s.IsPositionManagerActive(t.Context(), opts, NewIsPositionManagerActiveRequest(spoke, gateway))
		}, "true"},
		{"callSupply", supplyData, pairWord, func(s *Spoke) (any, error) {
			return s.CallSupply(t.Context(), opts, NewSupplyRequest(spoke, id, amount, user))
		}, "&{11 12}"},
		{"callWithdraw", withdrawData, pairWord, func(s *Spoke) (any, error) {
			return s.CallWithdraw(t.Context(), opts, NewWithdrawRequest(spoke, id, MaxAmount(), user))
		}, "&{11 12}"},
		{"callBorrow", borrowData, pairWord, func(s *Spoke) (any, error) {
			return s.CallBorrow(t.Context(), opts, NewBorrowRequest(spoke, id, amount, user))
		}, "&{11 12}"},
		{"callRepay", repayData, pairWord, func(s *Spoke) (any, error) {
			return s.CallRepay(t.Context(), opts, NewRepayRequest(spoke, id, MaxAmount(), user))
		}, "&{11 12}"},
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
				require.Equal(t, spoke.String(), call.To)
				require.Equal(t, user.String(), call.From)
				require.Equal(t, encoding.Hex.EncodePrefixed(tc.calldata), call.Data)
				require.Empty(t, call.Value)
				require.Equal(t, "0x1b4", params[1])
				*e.Result.(*string) = encoding.Hex.EncodePrefixed(tc.result)
				return nil
			}).Once()

			got, err := tc.call(NewSpoke(c))
			require.NoError(t, err)
			require.Equal(t, tc.want, fmt.Sprint(got))
		})
	}
}

func TestSpokeReadsRejectMalformedResult(t *testing.T) {
	spoke := types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	id := big.NewInt(7)

	for _, result := range []string{"0x", "0xzz", "0x01", "not hex"} {
		t.Run(result, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				*e.Result.(*string) = result
				return nil
			}).Times(29)
			s := NewSpokeReader(c)
			ctx := t.Context()
			opts := bind.NewCallOptions().WithFrom(user)
			r := NewSpokeRequest(spoke)
			rr := NewSpokeReserveRequest(spoke, id)
			ur := NewSpokeUserRequest(spoke, user)
			urr := NewSpokeUserReserveRequest(spoke, id, user)

			for name, call := range map[string]func() (any, error){
				"oracle":                   func() (any, error) { return s.GetOracle(ctx, nil, r) },
				"maxUserReservesLimit":     func() (any, error) { return s.GetMaxUserReservesLimit(ctx, nil, r) },
				"getLiquidationLogic":      func() (any, error) { return s.GetLiquidationLogic(ctx, nil, r) },
				"getLiquidationConfig":     func() (any, error) { return s.GetLiquidationConfig(ctx, nil, r) },
				"getReserveCount":          func() (any, error) { return s.GetReserveCount(ctx, nil, r) },
				"getReserve":               func() (any, error) { return s.GetReserve(ctx, nil, rr) },
				"getReserveConfig":         func() (any, error) { return s.GetReserveConfig(ctx, nil, rr) },
				"getReserveSuppliedAssets": func() (any, error) { return s.GetReserveSuppliedAssets(ctx, nil, rr) },
				"getReserveSuppliedShares": func() (any, error) { return s.GetReserveSuppliedShares(ctx, nil, rr) },
				"getReserveDebt":           func() (any, error) { return s.GetReserveDebt(ctx, nil, rr) },
				"getReserveTotalDebt":      func() (any, error) { return s.GetReserveTotalDebt(ctx, nil, rr) },
				"getUserAccountData":       func() (any, error) { return s.GetUserAccountData(ctx, nil, ur) },
				"getUserLastRiskPremium":   func() (any, error) { return s.GetUserLastRiskPremium(ctx, nil, ur) },
				"getUserSuppliedAssets":    func() (any, error) { return s.GetUserSuppliedAssets(ctx, nil, urr) },
				"getUserSuppliedShares":    func() (any, error) { return s.GetUserSuppliedShares(ctx, nil, urr) },
				"getUserDebt":              func() (any, error) { return s.GetUserDebt(ctx, nil, urr) },
				"getUserTotalDebt":         func() (any, error) { return s.GetUserTotalDebt(ctx, nil, urr) },
				"getUserPremiumDebtRay":    func() (any, error) { return s.GetUserPremiumDebtRay(ctx, nil, urr) },
				"getUserPosition":          func() (any, error) { return s.GetUserPosition(ctx, nil, urr) },
				"getUserReserveStatus":     func() (any, error) { return s.GetUserReserveStatus(ctx, nil, urr) },
				"getDynamicReserveConfig": func() (any, error) {
					return s.GetDynamicReserveConfig(ctx, nil, NewGetDynamicReserveConfigRequest(spoke, id, 0))
				},
				"getReserveId": func() (any, error) {
					return s.GetReserveID(ctx, nil, NewGetReserveIDRequest(spoke, spoke, id))
				},
				"getLiquidationBonus": func() (any, error) {
					return s.GetLiquidationBonus(ctx, nil, NewGetLiquidationBonusRequest(spoke, id, user, id))
				},
				"isPositionManager": func() (any, error) {
					return s.IsPositionManager(ctx, nil, NewIsPositionManagerRequest(spoke, user, spoke))
				},
				"isPositionManagerActive": func() (any, error) {
					return s.IsPositionManagerActive(ctx, nil, NewIsPositionManagerActiveRequest(spoke, spoke))
				},
				"callSupply":   func() (any, error) { return s.CallSupply(ctx, opts, NewSupplyRequest(spoke, id, id, user)) },
				"callWithdraw": func() (any, error) { return s.CallWithdraw(ctx, opts, NewWithdrawRequest(spoke, id, id, user)) },
				"callBorrow":   func() (any, error) { return s.CallBorrow(ctx, opts, NewBorrowRequest(spoke, id, id, user)) },
				"callRepay":    func() (any, error) { return s.CallRepay(ctx, opts, NewRepayRequest(spoke, id, id, user)) },
			} {
				_, err := call()
				require.ErrorContains(t, err, "aavev4: "+name+": ", name)
			}
		})
	}
}

func TestSpokeReadsMapRevertAndTransportErrors(t *testing.T) {
	spoke := types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")

	revert := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x2e5d6bb4"`)}
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(fmt.Errorf("rpc: eth_call: %w", revert)).Once()
	reserve, err := NewSpokeReader(c).GetReserve(t.Context(), nil, NewSpokeReserveRequest(spoke, big.NewInt(99)))
	require.Nil(t, reserve)
	require.ErrorIs(t, err, ErrReserveNotListed)
	var rpcErr *rpc.ResponseError
	require.ErrorAs(t, err, &rpcErr)
	require.ErrorContains(t, err, "aavev4: getReserve: ")

	insufficient := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0xc730333f0000000000000000000000000000000000000000000000000000000000000005"`)}
	c = mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(fmt.Errorf("rpc: eth_call: %w", insufficient)).Once()
	borrowed, err := NewSpokeReader(c).CallBorrow(t.Context(), bind.NewCallOptions().WithFrom(user), NewBorrowRequest(spoke, big.NewInt(7), big.NewInt(10), user))
	require.Nil(t, borrowed)
	require.ErrorIs(t, err, ErrInsufficientLiquidity)
	require.ErrorContains(t, err, "aavev4: callBorrow: ")

	dial := errors.New("dial tcp: connection refused")
	c = mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(dial).Once()
	data, err := NewSpokeReader(c).GetUserAccountData(t.Context(), nil, NewSpokeUserRequest(spoke, user))
	require.Nil(t, data)
	require.ErrorIs(t, err, dial)
	require.False(t, errors.Is(err, ErrUnknown))
}

func TestSpokeWritesSignAndSend(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	sender := core.PubkeyToAddress(key.PublicKey())
	spoke := types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	gateway := types.MustNewAddressFromHex("0xe68ab4F90Fe026B9873F5F276eD2d7efBbbE42Be")
	id := big.NewInt(7)

	supplyData, err := EncodeSupply(id, big.NewInt(1_000), user)
	require.NoError(t, err)
	withdrawData, err := EncodeWithdraw(id, MaxAmount(), sender)
	require.NoError(t, err)
	borrowData, err := EncodeBorrow(id, big.NewInt(5), user)
	require.NoError(t, err)
	repayData, err := EncodeRepay(id, MaxAmount(), sender)
	require.NoError(t, err)
	collateralData, err := EncodeSetUsingAsCollateral(id, true, sender)
	require.NoError(t, err)
	managerData, err := EncodeSetUserPositionManager(gateway, false)
	require.NoError(t, err)

	for _, tc := range []struct {
		name     string
		calldata []byte
		send     func(s *Spoke, opts *bind.TransactOptions) (core.Transaction, error)
	}{
		{"supply", supplyData, func(s *Spoke, opts *bind.TransactOptions) (core.Transaction, error) {
			return s.Supply(t.Context(), opts, NewSupplyRequest(spoke, id, big.NewInt(1_000), user))
		}},
		{"withdraw", withdrawData, func(s *Spoke, opts *bind.TransactOptions) (core.Transaction, error) {
			return s.Withdraw(t.Context(), opts, NewWithdrawRequest(spoke, id, MaxAmount(), sender))
		}},
		{"borrow", borrowData, func(s *Spoke, opts *bind.TransactOptions) (core.Transaction, error) {
			return s.Borrow(t.Context(), opts, NewBorrowRequest(spoke, id, big.NewInt(5), user))
		}},
		{"repay", repayData, func(s *Spoke, opts *bind.TransactOptions) (core.Transaction, error) {
			return s.Repay(t.Context(), opts, NewRepayRequest(spoke, id, MaxAmount(), sender))
		}},
		{"setUsingAsCollateral", collateralData, func(s *Spoke, opts *bind.TransactOptions) (core.Transaction, error) {
			return s.SetUsingAsCollateral(t.Context(), opts, NewSetUsingAsCollateralRequest(spoke, id, true, sender))
		}},
		{"setUserPositionManager", managerData, func(s *Spoke, opts *bind.TransactOptions) (core.Transaction, error) {
			return s.SetUserPositionManager(t.Context(), opts, NewSetUserPositionManagerRequest(spoke, gateway, false))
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

			signed, err := tc.send(NewSpoke(c), bind.NewTransactOptions(key, tmpl))
			require.NoError(t, err)
			hash, err := signed.Hash()
			require.NoError(t, err)
			require.True(t, hash.Equal(core.Keccak256(raw)))
			require.Equal(t, uint64(7), signed.AddressNonce())

			decoded, err := core.DecodeTransaction(raw)
			require.NoError(t, err)
			dyn, ok := decoded.(*core.DynamicFeeTx)
			require.True(t, ok)
			require.True(t, dyn.To.Equal(spoke))
			require.Equal(t, "0", dyn.Value.String())
			require.Equal(t, tc.calldata, dyn.Data)
			got, err := decoded.Sender()
			require.NoError(t, err)
			require.True(t, got.Equal(sender))
		})
	}
}

func TestSpokeWritesMapEstimateRevertToSentinel(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	spoke := types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	gateway := types.MustNewAddressFromHex("0xe68ab4F90Fe026B9873F5F276eD2d7efBbbE42Be")
	id := big.NewInt(7)

	for _, tc := range []struct {
		name string
		err  *abi.Error
		args []any
		send func(s *Spoke, opts *bind.TransactOptions) (core.Transaction, error)
		want error
	}{
		{"supply paused", errReservePaused, nil, func(s *Spoke, opts *bind.TransactOptions) (core.Transaction, error) {
			return s.Supply(t.Context(), opts, NewSupplyRequest(spoke, id, big.NewInt(1), user))
		}, ErrReservePaused},
		{"supply over cap", errAddCapExceeded, []any{big.NewInt(1_000)}, func(s *Spoke, opts *bind.TransactOptions) (core.Transaction, error) {
			return s.Supply(t.Context(), opts, NewSupplyRequest(spoke, id, big.NewInt(1), user))
		}, ErrAddCapExceeded},
		{"withdraw for another", errUnauthorized, nil, func(s *Spoke, opts *bind.TransactOptions) (core.Transaction, error) {
			return s.Withdraw(t.Context(), opts, NewWithdrawRequest(spoke, id, big.NewInt(1), user))
		}, ErrUnauthorized},
		{"borrow below threshold", errHealthFactorBelowThreshold, nil, func(s *Spoke, opts *bind.TransactOptions) (core.Transaction, error) {
			return s.Borrow(t.Context(), opts, NewBorrowRequest(spoke, id, big.NewInt(1), user))
		}, ErrHealthFactorBelowThreshold},
		{"borrow over liquidity", errInsufficientLiquidity, []any{big.NewInt(5)}, func(s *Spoke, opts *bind.TransactOptions) (core.Transaction, error) {
			return s.Borrow(t.Context(), opts, NewBorrowRequest(spoke, id, big.NewInt(1), user))
		}, ErrInsufficientLiquidity},
		{"repay nothing borrowed", errReserveNotBorrowed, nil, func(s *Spoke, opts *bind.TransactOptions) (core.Transaction, error) {
			return s.Repay(t.Context(), opts, NewRepayRequest(spoke, id, big.NewInt(1), user))
		}, ErrReserveNotBorrowed},
		{"collateral not listed", errReserveNotListed, nil, func(s *Spoke, opts *bind.TransactOptions) (core.Transaction, error) {
			return s.SetUsingAsCollateral(t.Context(), opts, NewSetUsingAsCollateralRequest(spoke, id, true, user))
		}, ErrReserveNotListed},
		{"manager inactive", errInvalidAddress, nil, func(s *Spoke, opts *bind.TransactOptions) (core.Transaction, error) {
			return s.SetUserPositionManager(t.Context(), opts, NewSetUserPositionManagerRequest(spoke, gateway, true))
		}, ErrInvalidAddress},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sel := tc.err.Selector()
			packed, err := abi.Pack(tc.err.Inputs(), tc.args...)
			require.NoError(t, err)
			data := jsontext.Value(`"` + encoding.Hex.EncodePrefixed(append(sel[:], packed...)) + `"`)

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

			signed, err := tc.send(NewSpoke(c), bind.NewTransactOptions(key, tmpl))
			require.ErrorIs(t, err, tc.want)
			require.ErrorContains(t, err, "aavev4: ")
			require.Nil(t, signed)
		})
	}
}

func TestSpokeWritesReturnSignedTxOnBroadcastFailure(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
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

	signed, err := NewSpokeWriter(c).Supply(t.Context(), bind.NewTransactOptions(key, tmpl), NewSupplyRequest(spoke, big.NewInt(7), big.NewInt(1), user))
	require.ErrorContains(t, err, "aavev4: supply: ")
	require.ErrorContains(t, err, "insufficient funds")
	require.NotNil(t, signed)
	require.Equal(t, uint64(9), signed.AddressNonce())
}

func TestSpokeMethodsRejectInvalidRequestWithoutRPC(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	spoke := types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	s := NewSpoke(mocks.NewClient(t))
	ctx := t.Context()
	opts := bind.NewTransactOptions(key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil))
	from := bind.NewCallOptions().WithFrom(user)

	for name, call := range map[string]func() (any, error){
		"oracle":               func() (any, error) { return s.GetOracle(ctx, nil, nil) },
		"maxUserReservesLimit": func() (any, error) { return s.GetMaxUserReservesLimit(ctx, nil, NewSpokeRequest(nil)) },
		"getLiquidationLogic":  func() (any, error) { return s.GetLiquidationLogic(ctx, nil, nil) },
		"getLiquidationConfig": func() (any, error) { return s.GetLiquidationConfig(ctx, nil, nil) },
		"getReserveCount":      func() (any, error) { return s.GetReserveCount(ctx, nil, nil) },
		"getReserve":           func() (any, error) { return s.GetReserve(ctx, nil, NewSpokeReserveRequest(spoke, nil)) },
		"getReserveConfig": func() (any, error) {
			return s.GetReserveConfig(ctx, nil, NewSpokeReserveRequest(spoke, big.NewInt(-1)))
		},
		"getDynamicReserveConfig": func() (any, error) { return s.GetDynamicReserveConfig(ctx, nil, nil) },
		"getReserveId": func() (any, error) {
			return s.GetReserveID(ctx, nil, NewGetReserveIDRequest(spoke, nil, big.NewInt(0)))
		},
		"getReserveSuppliedAssets": func() (any, error) { return s.GetReserveSuppliedAssets(ctx, nil, nil) },
		"getReserveSuppliedShares": func() (any, error) { return s.GetReserveSuppliedShares(ctx, nil, nil) },
		"getReserveDebt":           func() (any, error) { return s.GetReserveDebt(ctx, nil, nil) },
		"getReserveTotalDebt":      func() (any, error) { return s.GetReserveTotalDebt(ctx, nil, nil) },
		"getUserAccountData":       func() (any, error) { return s.GetUserAccountData(ctx, nil, NewSpokeUserRequest(spoke, nil)) },
		"getUserLastRiskPremium":   func() (any, error) { return s.GetUserLastRiskPremium(ctx, nil, nil) },
		"getUserSuppliedAssets": func() (any, error) {
			return s.GetUserSuppliedAssets(ctx, nil, NewSpokeUserReserveRequest(spoke, big.NewInt(0), nil))
		},
		"getUserSuppliedShares":   func() (any, error) { return s.GetUserSuppliedShares(ctx, nil, nil) },
		"getUserDebt":             func() (any, error) { return s.GetUserDebt(ctx, nil, nil) },
		"getUserTotalDebt":        func() (any, error) { return s.GetUserTotalDebt(ctx, nil, nil) },
		"getUserPremiumDebtRay":   func() (any, error) { return s.GetUserPremiumDebtRay(ctx, nil, nil) },
		"getUserPosition":         func() (any, error) { return s.GetUserPosition(ctx, nil, nil) },
		"getUserReserveStatus":    func() (any, error) { return s.GetUserReserveStatus(ctx, nil, nil) },
		"getLiquidationBonus":     func() (any, error) { return s.GetLiquidationBonus(ctx, nil, nil) },
		"isPositionManager":       func() (any, error) { return s.IsPositionManager(ctx, nil, nil) },
		"isPositionManagerActive": func() (any, error) { return s.IsPositionManagerActive(ctx, nil, nil) },
		"callSupply": func() (any, error) {
			return s.CallSupply(ctx, from, NewSupplyRequest(spoke, big.NewInt(0), big.NewInt(0), user))
		},
		"callWithdraw": func() (any, error) { return s.CallWithdraw(ctx, from, nil) },
		"callBorrow":   func() (any, error) { return s.CallBorrow(ctx, from, nil) },
		"callRepay":    func() (any, error) { return s.CallRepay(ctx, from, nil) },
		"supply":       func() (any, error) { return s.Supply(ctx, opts, NewSupplyRequest(spoke, big.NewInt(0), nil, user)) },
		"withdraw": func() (any, error) {
			return s.Withdraw(ctx, opts, NewWithdrawRequest(types.NewAddressFromBytes(nil), big.NewInt(0), big.NewInt(1), user))
		},
		"borrow": func() (any, error) {
			return s.Borrow(ctx, opts, NewBorrowRequest(spoke, big.NewInt(0), big.NewInt(1), nil))
		},
		"repay": func() (any, error) { return s.Repay(ctx, opts, nil) },
		"setUsingAsCollateral": func() (any, error) {
			return s.SetUsingAsCollateral(ctx, opts, NewSetUsingAsCollateralRequest(spoke, nil, true, user))
		},
		"setUserPositionManager": func() (any, error) {
			return s.SetUserPositionManager(ctx, opts, NewSetUserPositionManagerRequest(spoke, types.NewAddressFromBytes(nil), true))
		},
	} {
		_, err := call()
		require.ErrorIs(t, err, bind.ErrInvalidRequest, name)
		require.ErrorContains(t, err, "aavev4: "+name+": ", name)
	}
}

func TestSpokeRejectsValueAndMissingFromWithoutRPC(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	spoke := types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	ctx := t.Context()
	s := NewSpoke(mocks.NewClient(t))
	paid := bind.NewTransactOptions(key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)).WithValue(big.NewInt(1))
	id := big.NewInt(7)
	one := big.NewInt(1)

	for _, tc := range []struct {
		name string
		send func() (core.Transaction, error)
	}{
		{"supply", func() (core.Transaction, error) { return s.Supply(ctx, paid, NewSupplyRequest(spoke, id, one, user)) }},
		{"withdraw", func() (core.Transaction, error) {
			return s.Withdraw(ctx, paid, NewWithdrawRequest(spoke, id, one, user))
		}},
		{"borrow", func() (core.Transaction, error) { return s.Borrow(ctx, paid, NewBorrowRequest(spoke, id, one, user)) }},
		{"repay", func() (core.Transaction, error) { return s.Repay(ctx, paid, NewRepayRequest(spoke, id, one, user)) }},
		{"setUsingAsCollateral", func() (core.Transaction, error) {
			return s.SetUsingAsCollateral(ctx, paid, NewSetUsingAsCollateralRequest(spoke, id, true, user))
		}},
		{"setUserPositionManager", func() (core.Transaction, error) {
			return s.SetUserPositionManager(ctx, paid, NewSetUserPositionManagerRequest(spoke, user, true))
		}},
	} {
		signed, err := tc.send()
		require.Nil(t, signed, tc.name)
		require.ErrorIs(t, err, bind.ErrInvalidRequest, tc.name)
		require.EqualError(t, err, "aavev4: "+tc.name+": invalid request: value 1 sent to a nonpayable function", tc.name)
	}

	for _, tc := range []struct {
		name string
		call func(opts *bind.CallOptions) (*ActionResult, error)
	}{
		{"callSupply", func(opts *bind.CallOptions) (*ActionResult, error) {
			return s.CallSupply(ctx, opts, NewSupplyRequest(spoke, id, one, user))
		}},
		{"callWithdraw", func(opts *bind.CallOptions) (*ActionResult, error) {
			return s.CallWithdraw(ctx, opts, NewWithdrawRequest(spoke, id, one, user))
		}},
		{"callBorrow", func(opts *bind.CallOptions) (*ActionResult, error) {
			return s.CallBorrow(ctx, opts, NewBorrowRequest(spoke, id, one, user))
		}},
		{"callRepay", func(opts *bind.CallOptions) (*ActionResult, error) {
			return s.CallRepay(ctx, opts, NewRepayRequest(spoke, id, one, user))
		}},
	} {
		out, err := tc.call(bind.NewCallOptions().WithFrom(user).WithValue(one))
		require.Nil(t, out, tc.name)
		require.EqualError(t, err, "aavev4: "+tc.name+": invalid request: value 1 sent to a nonpayable function", tc.name)
		for _, opts := range []*bind.CallOptions{nil, bind.NewCallOptions(), bind.NewCallOptions().WithFrom(types.NewAddressFromBytes(nil))} {
			out, err = tc.call(opts)
			require.Nil(t, out, tc.name)
			require.ErrorIs(t, err, bind.ErrInvalidRequest, tc.name)
			require.EqualError(t, err, "aavev4: "+tc.name+": invalid request: opts.From is unset, and the Spoke would simulate for the zero address", tc.name)
		}
	}
}

func TestSpokeIntentReadsSendCallAndDecode(t *testing.T) {
	spoke := types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")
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
		call     func(x *Spoke) (any, error)
		want     string
	}{
		{"domainSeparator", EncodeDomainSeparator(), hashWord, func(x *Spoke) (any, error) {
			return x.GetDomainSeparator(t.Context(), opts, NewSpokeRequest(spoke))
		}, hashText},
		{"setUserPositionManagersTypehash", EncodeSetUserPositionManagersTypehash(), hashWord, func(x *Spoke) (any, error) {
			return x.GetSetUserPositionManagersTypehash(t.Context(), opts, NewSpokeRequest(spoke))
		}, hashText},
		{"nonces", nonces, nonceWord, func(x *Spoke) (any, error) {
			return x.GetNonces(t.Context(), opts, NewKeyedNonceRequest(spoke, user, big.NewInt(5)))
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
				require.Equal(t, spoke.String(), call.To)
				require.Equal(t, user.String(), call.From)
				require.Equal(t, encoding.Hex.EncodePrefixed(tc.calldata), call.Data)
				require.Equal(t, "0x1b4", params[1])
				*e.Result.(*string) = encoding.Hex.EncodePrefixed(tc.result)
				return nil
			}).Once()

			got, err := tc.call(NewSpoke(c))
			require.NoError(t, err)
			require.Equal(t, tc.want, fmt.Sprint(got))
		})
	}

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		*e.Result.(*string) = "0x01"
		return nil
	}).Times(3)
	x := NewSpoke(c)
	_, err = x.GetDomainSeparator(t.Context(), nil, NewSpokeRequest(spoke))
	require.ErrorContains(t, err, "aavev4: domainSeparator: ")
	_, err = x.GetSetUserPositionManagersTypehash(t.Context(), nil, NewSpokeRequest(spoke))
	require.ErrorContains(t, err, "aavev4: setUserPositionManagersTypehash: ")
	_, err = x.GetNonces(t.Context(), nil, NewKeyedNonceRequest(spoke, user, big.NewInt(5)))
	require.ErrorContains(t, err, "aavev4: nonces: ")

	sel := errInvalidAccountNonce.Selector()
	c = mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(fmt.Errorf("rpc: eth_call: %w", &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"` + encoding.Hex.EncodePrefixed(sel[:]) + `"`)})).Once()
	_, err = NewSpoke(c).GetNonces(t.Context(), nil, NewKeyedNonceRequest(spoke, user, big.NewInt(5)))
	require.ErrorIs(t, err, ErrInvalidAccountNonce)

	dial := errors.New("dial tcp: connection refused")
	c = mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(dial).Once()
	_, err = NewSpoke(c).GetDomainSeparator(t.Context(), nil, NewSpokeRequest(spoke))
	require.ErrorIs(t, err, dial)
}

func TestSpokeIntentWritesSignAndSend(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	sender := core.PubkeyToAddress(key.PublicKey())
	spoke := types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	spender := types.MustNewAddressFromHex("0x6E3B91A951DA9b515a5E98F0c7D210a697382e7F")
	nonce, err := PackKeyNonce(big.NewInt(5), 3)
	require.NoError(t, err)
	deadline := big.NewInt(1_800_000_000)
	sig := []byte{0xab, 0xcd}
	calldata0, err := EncodeSetUserPositionManagersWithSig(NewSetUserPositionManagersIntent(user, []*PositionManagerUpdate{NewPositionManagerUpdate(spender, true)}, nonce, deadline), sig)
	require.NoError(t, err)
	calldata1, err := EncodeUseNonce(big.NewInt(5))
	require.NoError(t, err)

	for _, tc := range []struct {
		name     string
		calldata []byte
		send     func(x *Spoke, opts *bind.TransactOptions) (core.Transaction, error)
	}{
		{"setUserPositionManagersWithSig", calldata0, func(x *Spoke, opts *bind.TransactOptions) (core.Transaction, error) {
			return x.SetUserPositionManagersWithSig(t.Context(), opts, NewSetUserPositionManagersWithSigRequest(spoke, NewSetUserPositionManagersIntent(user, []*PositionManagerUpdate{NewPositionManagerUpdate(spender, true)}, nonce, deadline), sig))
		}},
		{"useNonce", calldata1, func(x *Spoke, opts *bind.TransactOptions) (core.Transaction, error) {
			return x.UseNonce(t.Context(), opts, NewUseNonceRequest(spoke, big.NewInt(5)))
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

			signed, err := tc.send(NewSpoke(c), bind.NewTransactOptions(key, tmpl))
			require.NoError(t, err)
			decoded, err := core.DecodeTransaction(raw)
			require.NoError(t, err)
			hash, err := signed.Hash()
			require.NoError(t, err)
			require.True(t, hash.Equal(core.Keccak256(raw)))
			dyn, ok := decoded.(*core.DynamicFeeTx)
			require.True(t, ok)
			require.True(t, dyn.To.Equal(spoke))
			require.Zero(t, dyn.Value.Sign())
			require.Equal(t, tc.calldata, dyn.Data)
			got, err := decoded.Sender()
			require.NoError(t, err)
			require.True(t, got.Equal(sender))
		})
	}
}

func TestSpokeIntentMethodsRejectInvalidRequestAndValueWithoutRPC(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	spoke := types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	sig := []byte{0xab, 0xcd}
	x := NewSpoke(mocks.NewClient(t))
	ctx := t.Context()
	opts := bind.NewTransactOptions(key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil))
	one := big.NewInt(1)

	for name, call := range map[string]func() (any, error){
		"setUserPositionManagersWithSig": func() (any, error) {
			return x.SetUserPositionManagersWithSig(ctx, opts, NewSetUserPositionManagersWithSigRequest(spoke, NewSetUserPositionManagersIntent(user, []*PositionManagerUpdate{nil}, one, one), sig))
		},
		"domainSeparator": func() (any, error) {
			return x.GetDomainSeparator(ctx, nil, nil)
		},
		"nonces": func() (any, error) {
			return x.GetNonces(ctx, nil, NewKeyedNonceRequest(spoke, user, new(big.Int).Lsh(one, 192)))
		},
		"setUserPositionManagersTypehash": func() (any, error) {
			return x.GetSetUserPositionManagersTypehash(ctx, nil, nil)
		},
		"useNonce": func() (any, error) {
			return x.UseNonce(ctx, opts, NewUseNonceRequest(spoke, big.NewInt(-1)))
		},
	} {
		_, err := call()
		require.ErrorIs(t, err, bind.ErrInvalidRequest, name)
		require.ErrorContains(t, err, "aavev4: "+name+": ", name)
	}

	opts = opts.WithValue(one)
	for name, send := range map[string]func() (any, error){
		"setUserPositionManagersWithSig": func() (any, error) {
			return x.SetUserPositionManagersWithSig(ctx, opts, NewSetUserPositionManagersWithSigRequest(spoke, NewSetUserPositionManagersIntent(user, nil, one, one), sig))
		},
		"useNonce": func() (any, error) {
			return x.UseNonce(ctx, opts, NewUseNonceRequest(spoke, one))
		},
	} {
		_, err := send()
		require.EqualError(t, err, "aavev4: "+name+": invalid request: value 1 sent to a nonpayable function", name)
	}
}
