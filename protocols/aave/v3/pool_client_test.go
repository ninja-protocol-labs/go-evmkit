package v3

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

func TestPoolReadsSendCallAndDecode(t *testing.T) {
	pool := types.MustNewAddressFromHex("0x8bAB6d1b75f19e9eD9fCe8b9BD338844fF79aE27")
	weth := types.MustNewAddressFromHex("0x4200000000000000000000000000000000000006")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	opts := bind.NewCallOptions().WithFrom(user).WithBlock("0x1b4")

	amountWord, err := abi.Pack(abi.NewTypes(abi.Uint256), big.NewInt(999))
	require.NoError(t, err)
	accountWord, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256), big.NewInt(1), big.NewInt(2), big.NewInt(3), big.NewInt(4), big.NewInt(5), big.NewInt(6))
	require.NoError(t, err)
	reserveWord, err := encoding.Hex.Decode("0x100000000000000000000003e80000009c40000004b003e88512283c2134209e000000000000000000000000000000000000000004c9b56ca9fdf021adfa9e310000000000000000000000000000000000000000000b26ed826e34936d554a520000000000000000000000000000000000000000051ff1d22c46e4ec845f644000000000000000000000000000000000000000000017616fbeb54b1e88b41bf80000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000006b23f67d000000000000000000000000000000000000000000000000000000000000000300000000000000000000000073a5bb60b0b0fc35710ddc0ea9c407031e31bdbb0000000000000000000000000000000000000000000000000000000000000000000000000000000000000000562abf6562d6a2b165ada02b5946bc3e7b4dd653000000000000000000000000705f7d9ed0ac3724ec974daf6a099ba59d254b920000000000000000000000000000000000000000000000003aa699ec1ab6871d00000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000")
	require.NoError(t, err)
	listWord, err := abi.Pack(abi.NewTypes(abi.Slice(abi.Address)), []*types.Address{weth, user})
	require.NoError(t, err)
	addressWord, err := abi.Pack(abi.NewTypes(abi.Address), weth)
	require.NoError(t, err)

	withdrawData, err := EncodeWithdraw(weth, MaxAmount(), user)
	require.NoError(t, err)
	sig, err := types.NewSignatureFromHex("0x1111111111111111111111111111111111111111111111111111111111111111222222222222222222222222222222222222222222222222222222222222222201")
	require.NoError(t, err)
	repayData, err := EncodeRepay(weth, MaxAmount(), InterestRateModeVariable, user)
	require.NoError(t, err)
	repayWithPermitData, err := EncodeRepayWithPermit(weth, MaxAmount(), InterestRateModeVariable, user, big.NewInt(1_767_225_600), sig)
	require.NoError(t, err)
	repayWithATokensData, err := EncodeRepayWithATokens(weth, MaxAmount(), InterestRateModeVariable)
	require.NoError(t, err)
	accountData, err := EncodeGetUserAccountData(user)
	require.NoError(t, err)
	reserveData, err := EncodeGetReserveData(weth)
	require.NoError(t, err)
	byIDData, err := EncodeGetReserveAddressByID(3)
	require.NoError(t, err)

	for _, tc := range []struct {
		name     string
		calldata []byte
		result   []byte
		call     func(p *Pool) (any, error)
		want     string
	}{
		{"callWithdraw", withdrawData, amountWord, func(p *Pool) (any, error) {
			return p.CallWithdraw(t.Context(), opts, NewWithdrawRequest(pool, weth, MaxAmount(), user))
		}, "999"},
		{"callRepay", repayData, amountWord, func(p *Pool) (any, error) {
			return p.CallRepay(t.Context(), opts, NewRepayRequest(pool, weth, MaxAmount(), InterestRateModeVariable, user))
		}, "999"},
		{"callRepayWithPermit", repayWithPermitData, amountWord, func(p *Pool) (any, error) {
			return p.CallRepayWithPermit(t.Context(), opts, NewRepayWithPermitRequest(pool, weth, MaxAmount(), InterestRateModeVariable, user, big.NewInt(1_767_225_600), sig))
		}, "999"},
		{"callRepayWithATokens", repayWithATokensData, amountWord, func(p *Pool) (any, error) {
			return p.CallRepayWithATokens(t.Context(), opts, NewRepayWithATokensRequest(pool, weth, MaxAmount(), InterestRateModeVariable))
		}, "999"},
		{"getUserAccountData", accountData, accountWord, func(p *Pool) (any, error) {
			return p.GetUserAccountData(t.Context(), opts, NewGetUserAccountDataRequest(pool, user))
		}, fmt.Sprint(NewUserAccountData(big.NewInt(1), big.NewInt(2), big.NewInt(3), big.NewInt(4), big.NewInt(5), big.NewInt(6)))},
		{"getReserveData", reserveData, reserveWord, func(p *Pool) (any, error) {
			d, err := p.GetReserveData(t.Context(), opts, NewGetReserveDataRequest(pool, weth))
			if err != nil {
				return nil, err
			}
			return fmt.Sprint(d.ID, d.ATokenAddress, d.VariableDebtTokenAddress), nil
		}, "3 0x73a5bB60b0B0fc35710DDc0ea9c407031E31Bdbb 0x562abf6562d6A2b165aDa02b5946bc3E7b4dD653"},
		{"getReservesList", EncodeGetReservesList(), listWord, func(p *Pool) (any, error) {
			return p.GetReservesList(t.Context(), opts, NewGetReservesListRequest(pool))
		}, fmt.Sprint([]*types.Address{weth, user})},
		{"getReserveAddressByID", byIDData, addressWord, func(p *Pool) (any, error) {
			return p.GetReserveAddressByID(t.Context(), opts, NewGetReserveAddressByIDRequest(pool, 3))
		}, weth.String()},
		{"getAddressesProvider", EncodeAddressesProvider(), addressWord, func(p *Pool) (any, error) {
			return p.GetAddressesProvider(t.Context(), opts, NewGetAddressesProviderRequest(pool))
		}, weth.String()},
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
				require.Equal(t, pool.String(), call.To)
				require.Equal(t, user.String(), call.From)
				require.Equal(t, encoding.Hex.EncodePrefixed(tc.calldata), call.Data)
				require.Empty(t, call.Value)
				require.Equal(t, "0x1b4", params[1])
				*e.Result.(*string) = encoding.Hex.EncodePrefixed(tc.result)
				return nil
			}).Once()

			got, err := tc.call(NewPool(c))
			require.NoError(t, err)
			require.Equal(t, tc.want, fmt.Sprint(got))
		})
	}
}

func TestPoolReadsRejectMalformedResult(t *testing.T) {
	pool := types.MustNewAddressFromHex("0x8bAB6d1b75f19e9eD9fCe8b9BD338844fF79aE27")
	weth := types.MustNewAddressFromHex("0x4200000000000000000000000000000000000006")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")

	sig, err := types.NewSignatureFromHex("0x1111111111111111111111111111111111111111111111111111111111111111222222222222222222222222222222222222222222222222222222222222222201")
	require.NoError(t, err)

	for _, result := range []string{"0x", "0xzz", "0x01", "not hex"} {
		t.Run(result, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				*e.Result.(*string) = result
				return nil
			}).Times(9)
			p := NewPool(c)
			ctx := t.Context()

			withdrawn, err := p.CallWithdraw(ctx, bind.NewCallOptions().WithFrom(user), NewWithdrawRequest(pool, weth, big.NewInt(1), user))
			require.Nil(t, withdrawn)
			require.ErrorContains(t, err, "aavev3: callWithdraw: ")
			repaid, err := p.CallRepay(ctx, bind.NewCallOptions().WithFrom(user), NewRepayRequest(pool, weth, big.NewInt(1), InterestRateModeVariable, user))
			require.Nil(t, repaid)
			require.ErrorContains(t, err, "aavev3: callRepay: ")
			repaid, err = p.CallRepayWithPermit(ctx, bind.NewCallOptions().WithFrom(user), NewRepayWithPermitRequest(pool, weth, big.NewInt(1), InterestRateModeVariable, user, big.NewInt(1), sig))
			require.Nil(t, repaid)
			require.ErrorContains(t, err, "aavev3: callRepayWithPermit: ")
			repaid, err = p.CallRepayWithATokens(ctx, bind.NewCallOptions().WithFrom(user), NewRepayWithATokensRequest(pool, weth, big.NewInt(1), InterestRateModeVariable))
			require.Nil(t, repaid)
			require.ErrorContains(t, err, "aavev3: callRepayWithATokens: ")
			account, err := p.GetUserAccountData(ctx, nil, NewGetUserAccountDataRequest(pool, user))
			require.Nil(t, account)
			require.ErrorContains(t, err, "aavev3: getUserAccountData: ")
			reserve, err := p.GetReserveData(ctx, nil, NewGetReserveDataRequest(pool, weth))
			require.Nil(t, reserve)
			require.ErrorContains(t, err, "aavev3: getReserveData: ")
			list, err := p.GetReservesList(ctx, nil, NewGetReservesListRequest(pool))
			require.Nil(t, list)
			require.ErrorContains(t, err, "aavev3: getReservesList: ")
			asset, err := p.GetReserveAddressByID(ctx, nil, NewGetReserveAddressByIDRequest(pool, 3))
			require.Nil(t, asset)
			require.ErrorContains(t, err, "aavev3: getReserveAddressByID: ")
			provider, err := p.GetAddressesProvider(ctx, nil, NewGetAddressesProviderRequest(pool))
			require.Nil(t, provider)
			require.ErrorContains(t, err, "aavev3: addressesProvider: ")
		})
	}
}

func TestPoolReadsMapRevertToSentinel(t *testing.T) {
	pool := types.MustNewAddressFromHex("0x8bAB6d1b75f19e9eD9fCe8b9BD338844fF79aE27")
	weth := types.MustNewAddressFromHex("0x4200000000000000000000000000000000000006")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	sig, err := types.NewSignatureFromHex("0x1111111111111111111111111111111111111111111111111111111111111111222222222222222222222222222222222222222222222222222222222222222201")
	require.NoError(t, err)

	for _, tc := range []struct {
		name string
		data string
		call func(p *Pool) error
		want error
	}{
		{"callWithdraw not enough balance", "0x47bc4b2c", func(p *Pool) error {
			_, err := p.CallWithdraw(t.Context(), bind.NewCallOptions().WithFrom(user), NewWithdrawRequest(pool, weth, big.NewInt(1), user))
			return err
		}, ErrNotEnoughAvailableUserBalance},
		{"callRepay no debt", "0xf0788fb2", func(p *Pool) error {
			_, err := p.CallRepay(t.Context(), bind.NewCallOptions().WithFrom(user), NewRepayRequest(pool, weth, big.NewInt(1), InterestRateModeVariable, user))
			return err
		}, ErrNoDebtOfSelectedType},
		{"callRepayWithPermit no debt", "0xf0788fb2", func(p *Pool) error {
			_, err := p.CallRepayWithPermit(t.Context(), bind.NewCallOptions().WithFrom(user), NewRepayWithPermitRequest(pool, weth, big.NewInt(1), InterestRateModeVariable, user, big.NewInt(1), sig))
			return err
		}, ErrNoDebtOfSelectedType},
		{"callRepayWithATokens no debt", "0xf0788fb2", func(p *Pool) error {
			_, err := p.CallRepayWithATokens(t.Context(), bind.NewCallOptions().WithFrom(user), NewRepayWithATokensRequest(pool, weth, big.NewInt(1), InterestRateModeVariable))
			return err
		}, ErrNoDebtOfSelectedType},
		{"getReserveData unknown", "0xdeadbeef", func(p *Pool) error {
			_, err := p.GetReserveData(t.Context(), nil, NewGetReserveDataRequest(pool, weth))
			return err
		}, ErrUnknown},
	} {
		t.Run(tc.name, func(t *testing.T) {
			revert := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"` + tc.data + `"`)}
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).Return(fmt.Errorf("rpc: eth_call: %w", revert)).Once()

			err := tc.call(NewPool(c))
			require.ErrorIs(t, err, tc.want)
			var rpcErr *rpc.ResponseError
			require.ErrorAs(t, err, &rpcErr)
			require.ErrorContains(t, err, "aavev3: ")
		})
	}
}

func TestPoolReadsPassThroughTransportError(t *testing.T) {
	pool := types.MustNewAddressFromHex("0x8bAB6d1b75f19e9eD9fCe8b9BD338844fF79aE27")
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(errors.New("dial tcp: connection refused")).Once()

	list, err := NewPool(c).GetReservesList(t.Context(), nil, NewGetReservesListRequest(pool))
	require.Nil(t, list)
	require.EqualError(t, err, "aavev3: getReservesList: dial tcp: connection refused")
	require.NotErrorIs(t, err, ErrUnknown)
}

func TestPoolWritesSignAndSend(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	sender := core.PubkeyToAddress(key.PublicKey())
	pool := types.MustNewAddressFromHex("0x8bAB6d1b75f19e9eD9fCe8b9BD338844fF79aE27")
	weth := types.MustNewAddressFromHex("0x4200000000000000000000000000000000000006")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")

	supplyData, err := EncodeSupply(weth, big.NewInt(1_000), user, 7)
	require.NoError(t, err)
	withdrawData, err := EncodeWithdraw(weth, MaxAmount(), user)
	require.NoError(t, err)
	borrowData, err := EncodeBorrow(weth, big.NewInt(5), InterestRateModeVariable, 0, user)
	require.NoError(t, err)
	repayData, err := EncodeRepay(weth, MaxAmount(), InterestRateModeVariable, sender)
	require.NoError(t, err)
	repayOnBehalfData, err := EncodeRepay(weth, big.NewInt(5), InterestRateModeVariable, user)
	require.NoError(t, err)
	collateralData, err := EncodeSetUserUseReserveAsCollateral(weth, false)
	require.NoError(t, err)
	sig, err := types.NewSignatureFromHex("0x1111111111111111111111111111111111111111111111111111111111111111222222222222222222222222222222222222222222222222222222222222222201")
	require.NoError(t, err)
	supplyWithPermitData, err := EncodeSupplyWithPermit(weth, big.NewInt(1_000), user, 7, big.NewInt(1_767_225_600), sig)
	require.NoError(t, err)
	repayWithPermitData, err := EncodeRepayWithPermit(weth, MaxAmount(), InterestRateModeVariable, sender, big.NewInt(1_767_225_600), sig)
	require.NoError(t, err)
	repayWithPermitOnBehalfData, err := EncodeRepayWithPermit(weth, big.NewInt(5), InterestRateModeVariable, user, big.NewInt(1_767_225_600), sig)
	require.NoError(t, err)
	repayWithATokensData, err := EncodeRepayWithATokens(weth, MaxAmount(), InterestRateModeVariable)
	require.NoError(t, err)

	for _, tc := range []struct {
		name     string
		calldata []byte
		send     func(p *Pool, opts *bind.TransactOptions) (core.Transaction, error)
	}{
		{"supply", supplyData, func(p *Pool, opts *bind.TransactOptions) (core.Transaction, error) {
			return p.Supply(t.Context(), opts, NewSupplyRequest(pool, weth, big.NewInt(1_000), user, 7))
		}},
		{"withdraw", withdrawData, func(p *Pool, opts *bind.TransactOptions) (core.Transaction, error) {
			return p.Withdraw(t.Context(), opts, NewWithdrawRequest(pool, weth, MaxAmount(), user))
		}},
		{"borrow", borrowData, func(p *Pool, opts *bind.TransactOptions) (core.Transaction, error) {
			return p.Borrow(t.Context(), opts, NewBorrowRequest(pool, weth, big.NewInt(5), InterestRateModeVariable, 0, user))
		}},
		{"repay", repayData, func(p *Pool, opts *bind.TransactOptions) (core.Transaction, error) {
			return p.Repay(t.Context(), opts, NewRepayRequest(pool, weth, MaxAmount(), InterestRateModeVariable, sender))
		}},
		{"repay on behalf", repayOnBehalfData, func(p *Pool, opts *bind.TransactOptions) (core.Transaction, error) {
			return p.Repay(t.Context(), opts, NewRepayRequest(pool, weth, big.NewInt(5), InterestRateModeVariable, user))
		}},
		{"setUserUseReserveAsCollateral", collateralData, func(p *Pool, opts *bind.TransactOptions) (core.Transaction, error) {
			return p.SetUserUseReserveAsCollateral(t.Context(), opts, NewSetUserUseReserveAsCollateralRequest(pool, weth, false))
		}},
		{"supplyWithPermit", supplyWithPermitData, func(p *Pool, opts *bind.TransactOptions) (core.Transaction, error) {
			return p.SupplyWithPermit(t.Context(), opts, NewSupplyWithPermitRequest(pool, weth, big.NewInt(1_000), user, 7, big.NewInt(1_767_225_600), sig))
		}},
		{"repayWithPermit", repayWithPermitData, func(p *Pool, opts *bind.TransactOptions) (core.Transaction, error) {
			return p.RepayWithPermit(t.Context(), opts, NewRepayWithPermitRequest(pool, weth, MaxAmount(), InterestRateModeVariable, sender, big.NewInt(1_767_225_600), sig))
		}},
		{"repayWithPermit on behalf", repayWithPermitOnBehalfData, func(p *Pool, opts *bind.TransactOptions) (core.Transaction, error) {
			return p.RepayWithPermit(t.Context(), opts, NewRepayWithPermitRequest(pool, weth, big.NewInt(5), InterestRateModeVariable, user, big.NewInt(1_767_225_600), sig))
		}},
		{"repayWithATokens", repayWithATokensData, func(p *Pool, opts *bind.TransactOptions) (core.Transaction, error) {
			return p.RepayWithATokens(t.Context(), opts, NewRepayWithATokensRequest(pool, weth, MaxAmount(), InterestRateModeVariable))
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

			signed, err := tc.send(NewPool(c), bind.NewTransactOptions(key, tmpl))
			require.NoError(t, err)
			hash, err := signed.Hash()
			require.NoError(t, err)
			require.True(t, hash.Equal(core.Keccak256(raw)))
			require.Equal(t, uint64(7), signed.AddressNonce())

			decoded, err := core.DecodeTransaction(raw)
			require.NoError(t, err)
			dyn, ok := decoded.(*core.DynamicFeeTx)
			require.True(t, ok)
			require.True(t, dyn.To.Equal(pool))
			require.Equal(t, "0", dyn.Value.String())
			require.Equal(t, tc.calldata, dyn.Data)
			got, err := decoded.Sender()
			require.NoError(t, err)
			require.True(t, got.Equal(sender))
		})
	}
}

func TestPoolWritesMapEstimateRevertToSentinel(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	pool := types.MustNewAddressFromHex("0x8bAB6d1b75f19e9eD9fCe8b9BD338844fF79aE27")
	weth := types.MustNewAddressFromHex("0x4200000000000000000000000000000000000006")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")

	sig, err := types.NewSignatureFromHex("0x1111111111111111111111111111111111111111111111111111111111111111222222222222222222222222222222222222222222222222222222222222222201")
	require.NoError(t, err)

	for _, tc := range []struct {
		name string
		err  *abi.Error
		args []any
		send func(p *Pool, opts *bind.TransactOptions) (core.Transaction, error)
		want error
	}{
		{"supply too small", errInvalidAmount, nil, func(p *Pool, opts *bind.TransactOptions) (core.Transaction, error) {
			return p.Supply(t.Context(), opts, NewSupplyRequest(pool, weth, big.NewInt(1), user, 0))
		}, ErrInvalidAmount},
		{"withdraw too much", errNotEnoughAvailableUserBalance, nil, func(p *Pool, opts *bind.TransactOptions) (core.Transaction, error) {
			return p.Withdraw(t.Context(), opts, NewWithdrawRequest(pool, weth, big.NewInt(1), user))
		}, ErrNotEnoughAvailableUserBalance},
		{"borrow without collateral", errCollateralCannotCoverNewBorrow, nil, func(p *Pool, opts *bind.TransactOptions) (core.Transaction, error) {
			return p.Borrow(t.Context(), opts, NewBorrowRequest(pool, weth, big.NewInt(1), InterestRateModeVariable, 0, user))
		}, ErrCollateralCannotCoverNewBorrow},
		{"borrow wrong emode", errInvalidCollateralInEmode, []any{weth, big.NewInt(1)}, func(p *Pool, opts *bind.TransactOptions) (core.Transaction, error) {
			return p.Borrow(t.Context(), opts, NewBorrowRequest(pool, weth, big.NewInt(1), InterestRateModeVariable, 0, user))
		}, ErrInvalidCollateralInEmode},
		{"repay no debt", errNoDebtOfSelectedType, nil, func(p *Pool, opts *bind.TransactOptions) (core.Transaction, error) {
			return p.Repay(t.Context(), opts, NewRepayRequest(pool, weth, big.NewInt(1), InterestRateModeVariable, user))
		}, ErrNoDebtOfSelectedType},
		{"collateral underlying zero", errUnderlyingBalanceZero, nil, func(p *Pool, opts *bind.TransactOptions) (core.Transaction, error) {
			return p.SetUserUseReserveAsCollateral(t.Context(), opts, NewSetUserUseReserveAsCollateralRequest(pool, weth, true))
		}, ErrUnderlyingBalanceZero},
		{"supplyWithPermit too small", errInvalidAmount, nil, func(p *Pool, opts *bind.TransactOptions) (core.Transaction, error) {
			return p.SupplyWithPermit(t.Context(), opts, NewSupplyWithPermitRequest(pool, weth, big.NewInt(1), user, 0, big.NewInt(1), sig))
		}, ErrInvalidAmount},
		{"repayWithPermit no debt", errNoDebtOfSelectedType, nil, func(p *Pool, opts *bind.TransactOptions) (core.Transaction, error) {
			return p.RepayWithPermit(t.Context(), opts, NewRepayWithPermitRequest(pool, weth, big.NewInt(1), InterestRateModeVariable, user, big.NewInt(1), sig))
		}, ErrNoDebtOfSelectedType},
		{"repayWithATokens no debt", errNoDebtOfSelectedType, nil, func(p *Pool, opts *bind.TransactOptions) (core.Transaction, error) {
			return p.RepayWithATokens(t.Context(), opts, NewRepayWithATokensRequest(pool, weth, big.NewInt(1), InterestRateModeVariable))
		}, ErrNoDebtOfSelectedType},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sel := tc.err.Selector()
			packed, err := abi.Pack(tc.err.Inputs, tc.args...)
			require.NoError(t, err)
			data := jsontext.Value(`"` + encoding.Hex.EncodePrefixed(append(sel[:], packed...)) + `"`)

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

			signed, err := tc.send(NewPool(c), bind.NewTransactOptions(key, tmpl))
			require.ErrorIs(t, err, tc.want)
			require.ErrorContains(t, err, "aavev3: ")
			require.Nil(t, signed)
		})
	}
}

func TestPoolWritesReturnSignedTxOnBroadcastFailure(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	pool := types.MustNewAddressFromHex("0x8bAB6d1b75f19e9eD9fCe8b9BD338844fF79aE27")
	weth := types.MustNewAddressFromHex("0x4200000000000000000000000000000000000006")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(84532)).
		WithNonce(9).
		WithGasLimit(400_000).
		WithGasFeeCap(big.NewInt(30_000_000_000)).
		WithGasTipCap(big.NewInt(1_000_000_000))

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{Code: -32000, Message: "insufficient funds for gas * price + value"}).Twice()

	signed, err := NewPool(c).Supply(t.Context(), bind.NewTransactOptions(key, tmpl), NewSupplyRequest(pool, weth, big.NewInt(1), user, 0))
	require.ErrorContains(t, err, "aavev3: supply: ")
	require.ErrorContains(t, err, "insufficient funds")
	require.NotNil(t, signed)
	require.Equal(t, uint64(9), signed.AddressNonce())
}

func TestPoolMethodsRejectInvalidRequestWithoutRPC(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	opts := bind.NewTransactOptions(key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil))
	p := NewPool(mocks.NewClient(t))
	ctx := t.Context()

	signed, err := p.Supply(ctx, opts, &SupplyRequest{})
	require.Nil(t, signed)
	require.EqualError(t, err, "aavev3: supply: "+(&SupplyRequest{}).Validate().Error())
	signed, err = p.Withdraw(ctx, opts, &WithdrawRequest{})
	require.Nil(t, signed)
	require.EqualError(t, err, "aavev3: withdraw: "+(&WithdrawRequest{}).Validate().Error())
	signed, err = p.Borrow(ctx, opts, &BorrowRequest{})
	require.Nil(t, signed)
	require.EqualError(t, err, "aavev3: borrow: "+(&BorrowRequest{}).Validate().Error())
	signed, err = p.Repay(ctx, opts, &RepayRequest{})
	require.Nil(t, signed)
	require.EqualError(t, err, "aavev3: repay: "+(&RepayRequest{}).Validate().Error())
	signed, err = p.SetUserUseReserveAsCollateral(ctx, opts, &SetUserUseReserveAsCollateralRequest{})
	require.Nil(t, signed)
	require.EqualError(t, err, "aavev3: setUserUseReserveAsCollateral: "+(&SetUserUseReserveAsCollateralRequest{}).Validate().Error())
	signed, err = p.SupplyWithPermit(ctx, opts, &SupplyWithPermitRequest{})
	require.Nil(t, signed)
	require.EqualError(t, err, "aavev3: supplyWithPermit: "+(&SupplyWithPermitRequest{}).Validate().Error())
	signed, err = p.RepayWithPermit(ctx, opts, &RepayWithPermitRequest{})
	require.Nil(t, signed)
	require.EqualError(t, err, "aavev3: repayWithPermit: "+(&RepayWithPermitRequest{}).Validate().Error())
	signed, err = p.RepayWithATokens(ctx, opts, &RepayWithATokensRequest{})
	require.Nil(t, signed)
	require.EqualError(t, err, "aavev3: repayWithATokens: "+(&RepayWithATokensRequest{}).Validate().Error())

	withdrawn, err := p.CallWithdraw(ctx, nil, &WithdrawRequest{})
	require.Nil(t, withdrawn)
	require.EqualError(t, err, "aavev3: callWithdraw: "+(&WithdrawRequest{}).Validate().Error())
	repaid, err := p.CallRepay(ctx, nil, &RepayRequest{})
	require.Nil(t, repaid)
	require.EqualError(t, err, "aavev3: callRepay: "+(&RepayRequest{}).Validate().Error())
	repaid, err = p.CallRepayWithPermit(ctx, nil, &RepayWithPermitRequest{})
	require.Nil(t, repaid)
	require.EqualError(t, err, "aavev3: callRepayWithPermit: "+(&RepayWithPermitRequest{}).Validate().Error())
	repaid, err = p.CallRepayWithATokens(ctx, nil, &RepayWithATokensRequest{})
	require.Nil(t, repaid)
	require.EqualError(t, err, "aavev3: callRepayWithATokens: "+(&RepayWithATokensRequest{}).Validate().Error())
	account, err := p.GetUserAccountData(ctx, nil, &GetUserAccountDataRequest{})
	require.Nil(t, account)
	require.EqualError(t, err, "aavev3: getUserAccountData: "+(&GetUserAccountDataRequest{}).Validate().Error())
	reserve, err := p.GetReserveData(ctx, nil, &GetReserveDataRequest{})
	require.Nil(t, reserve)
	require.EqualError(t, err, "aavev3: getReserveData: "+(&GetReserveDataRequest{}).Validate().Error())
	list, err := p.GetReservesList(ctx, nil, &GetReservesListRequest{})
	require.Nil(t, list)
	require.EqualError(t, err, "aavev3: getReservesList: "+(&GetReservesListRequest{}).Validate().Error())
	asset, err := p.GetReserveAddressByID(ctx, nil, &GetReserveAddressByIDRequest{})
	require.Nil(t, asset)
	require.EqualError(t, err, "aavev3: getReserveAddressByID: "+(&GetReserveAddressByIDRequest{}).Validate().Error())

	pool := types.MustNewAddressFromHex("0x8bAB6d1b75f19e9eD9fCe8b9BD338844fF79aE27")
	signed, err = p.Supply(ctx, nil, NewSupplyRequest(pool, pool, big.NewInt(1), pool, 0))
	require.Nil(t, signed)
	require.ErrorIs(t, err, bind.ErrInvalidOptions)
	require.EqualError(t, err, "aavev3: supply: bind: transact: invalid options: options is nil")
}

func TestPoolRepayRejectsMaxAmountOnBehalfWithoutRPC(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	sender := core.PubkeyToAddress(key.PublicKey())
	pool := types.MustNewAddressFromHex("0x8bAB6d1b75f19e9eD9fCe8b9BD338844fF79aE27")
	weth := types.MustNewAddressFromHex("0x4200000000000000000000000000000000000006")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	p := NewPool(mocks.NewClient(t))

	signed, err := p.Repay(t.Context(), bind.NewTransactOptions(key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewRepayRequest(pool, weth, MaxAmount(), InterestRateModeVariable, user))
	require.Nil(t, signed)
	require.ErrorIs(t, err, ErrNoExplicitAmountToRepayOnBehalf)
	require.EqualError(t, err, "aavev3: repay: no explicit amount to repay on behalf: signer "+sender.String()+" repays "+user.String())

	signed, err = p.Repay(t.Context(), nil, NewRepayRequest(pool, weth, MaxAmount(), InterestRateModeVariable, user))
	require.Nil(t, signed)
	require.ErrorIs(t, err, bind.ErrInvalidOptions)
	require.EqualError(t, err, "aavev3: repay: bind: from: invalid options: options is nil")

	sig, err := types.NewSignatureFromHex("0x1111111111111111111111111111111111111111111111111111111111111111222222222222222222222222222222222222222222222222222222222222222201")
	require.NoError(t, err)
	signed, err = p.RepayWithPermit(t.Context(), bind.NewTransactOptions(key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewRepayWithPermitRequest(pool, weth, MaxAmount(), InterestRateModeVariable, user, big.NewInt(1), sig))
	require.Nil(t, signed)
	require.ErrorIs(t, err, ErrNoExplicitAmountToRepayOnBehalf)
	require.EqualError(t, err, "aavev3: repayWithPermit: no explicit amount to repay on behalf: signer "+sender.String()+" repays "+user.String())
	signed, err = p.RepayWithPermit(t.Context(), nil, NewRepayWithPermitRequest(pool, weth, MaxAmount(), InterestRateModeVariable, user, big.NewInt(1), sig))
	require.Nil(t, signed)
	require.ErrorIs(t, err, bind.ErrInvalidOptions)
	require.EqualError(t, err, "aavev3: repayWithPermit: bind: from: invalid options: options is nil")
}

func TestPoolRejectsValueAndMissingFromWithoutRPC(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	sender := core.PubkeyToAddress(key.PublicKey())
	pool := types.MustNewAddressFromHex("0x8bAB6d1b75f19e9eD9fCe8b9BD338844fF79aE27")
	weth := types.MustNewAddressFromHex("0x4200000000000000000000000000000000000006")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	ctx := t.Context()
	p := NewPool(mocks.NewClient(t))
	paid := bind.NewTransactOptions(key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)).WithValue(big.NewInt(1))

	signed, err := p.Supply(ctx, paid, NewSupplyRequest(pool, weth, big.NewInt(1), user, 0))
	require.Nil(t, signed)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.EqualError(t, err, "aavev3: supply: invalid request: value 1 sent to a nonpayable function")
	signed, err = p.Withdraw(ctx, paid, NewWithdrawRequest(pool, weth, big.NewInt(1), user))
	require.Nil(t, signed)
	require.EqualError(t, err, "aavev3: withdraw: invalid request: value 1 sent to a nonpayable function")
	signed, err = p.Borrow(ctx, paid, NewBorrowRequest(pool, weth, big.NewInt(1), InterestRateModeVariable, 0, user))
	require.Nil(t, signed)
	require.EqualError(t, err, "aavev3: borrow: invalid request: value 1 sent to a nonpayable function")
	signed, err = p.Repay(ctx, paid, NewRepayRequest(pool, weth, big.NewInt(1), InterestRateModeVariable, user))
	require.Nil(t, signed)
	require.EqualError(t, err, "aavev3: repay: invalid request: value 1 sent to a nonpayable function")
	signed, err = p.SetUserUseReserveAsCollateral(ctx, paid, NewSetUserUseReserveAsCollateralRequest(pool, weth, true))
	require.Nil(t, signed)
	require.EqualError(t, err, "aavev3: setUserUseReserveAsCollateral: invalid request: value 1 sent to a nonpayable function")

	withdrawn, err := p.CallWithdraw(ctx, bind.NewCallOptions().WithFrom(user).WithValue(big.NewInt(1)), NewWithdrawRequest(pool, weth, big.NewInt(1), user))
	require.Nil(t, withdrawn)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.EqualError(t, err, "aavev3: callWithdraw: invalid request: value 1 sent to a nonpayable function")
	repaid, err := p.CallRepay(ctx, bind.NewCallOptions().WithFrom(user).WithValue(big.NewInt(1)), NewRepayRequest(pool, weth, big.NewInt(1), InterestRateModeVariable, user))
	require.Nil(t, repaid)
	require.EqualError(t, err, "aavev3: callRepay: invalid request: value 1 sent to a nonpayable function")

	withdrawn, err = p.CallWithdraw(ctx, nil, NewWithdrawRequest(pool, weth, big.NewInt(1), user))
	require.Nil(t, withdrawn)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.EqualError(t, err, "aavev3: callWithdraw: invalid request: opts.From is unset, and the Pool would simulate for the zero address")
	withdrawn, err = p.CallWithdraw(ctx, bind.NewCallOptions(), NewWithdrawRequest(pool, weth, big.NewInt(1), user))
	require.Nil(t, withdrawn)
	require.EqualError(t, err, "aavev3: callWithdraw: invalid request: opts.From is unset, and the Pool would simulate for the zero address")
	withdrawn, err = p.CallWithdraw(ctx, bind.NewCallOptions().WithFrom(types.ZeroAddress()), NewWithdrawRequest(pool, weth, big.NewInt(1), user))
	require.Nil(t, withdrawn)
	require.EqualError(t, err, "aavev3: callWithdraw: invalid request: opts.From is unset, and the Pool would simulate for the zero address")
	repaid, err = p.CallRepay(ctx, nil, NewRepayRequest(pool, weth, big.NewInt(1), InterestRateModeVariable, user))
	require.Nil(t, repaid)
	require.EqualError(t, err, "aavev3: callRepay: invalid request: opts.From is unset, and the Pool would simulate for the zero address")
	repaid, err = p.CallRepay(ctx, bind.NewCallOptions().WithFrom(types.ZeroAddress()), NewRepayRequest(pool, weth, big.NewInt(1), InterestRateModeVariable, user))
	require.Nil(t, repaid)
	require.EqualError(t, err, "aavev3: callRepay: invalid request: opts.From is unset, and the Pool would simulate for the zero address")

	repaid, err = p.CallRepay(ctx, bind.NewCallOptions().WithFrom(sender), NewRepayRequest(pool, weth, MaxAmount(), InterestRateModeVariable, user))
	require.Nil(t, repaid)
	require.ErrorIs(t, err, ErrNoExplicitAmountToRepayOnBehalf)
	require.EqualError(t, err, "aavev3: callRepay: no explicit amount to repay on behalf: caller "+sender.String()+" repays "+user.String())

	sig, err := types.NewSignatureFromHex("0x1111111111111111111111111111111111111111111111111111111111111111222222222222222222222222222222222222222222222222222222222222222201")
	require.NoError(t, err)
	signed, err = p.SupplyWithPermit(ctx, paid, NewSupplyWithPermitRequest(pool, weth, big.NewInt(1), user, 0, big.NewInt(1), sig))
	require.Nil(t, signed)
	require.EqualError(t, err, "aavev3: supplyWithPermit: invalid request: value 1 sent to a nonpayable function")
	signed, err = p.RepayWithPermit(ctx, paid, NewRepayWithPermitRequest(pool, weth, big.NewInt(1), InterestRateModeVariable, user, big.NewInt(1), sig))
	require.Nil(t, signed)
	require.EqualError(t, err, "aavev3: repayWithPermit: invalid request: value 1 sent to a nonpayable function")
	signed, err = p.RepayWithATokens(ctx, paid, NewRepayWithATokensRequest(pool, weth, big.NewInt(1), InterestRateModeVariable))
	require.Nil(t, signed)
	require.EqualError(t, err, "aavev3: repayWithATokens: invalid request: value 1 sent to a nonpayable function")
	repaid, err = p.CallRepayWithPermit(ctx, bind.NewCallOptions().WithFrom(user).WithValue(big.NewInt(1)), NewRepayWithPermitRequest(pool, weth, big.NewInt(1), InterestRateModeVariable, user, big.NewInt(1), sig))
	require.Nil(t, repaid)
	require.EqualError(t, err, "aavev3: callRepayWithPermit: invalid request: value 1 sent to a nonpayable function")
	repaid, err = p.CallRepayWithATokens(ctx, bind.NewCallOptions().WithFrom(user).WithValue(big.NewInt(1)), NewRepayWithATokensRequest(pool, weth, big.NewInt(1), InterestRateModeVariable))
	require.Nil(t, repaid)
	require.EqualError(t, err, "aavev3: callRepayWithATokens: invalid request: value 1 sent to a nonpayable function")
	repaid, err = p.CallRepayWithPermit(ctx, nil, NewRepayWithPermitRequest(pool, weth, big.NewInt(1), InterestRateModeVariable, user, big.NewInt(1), sig))
	require.Nil(t, repaid)
	require.EqualError(t, err, "aavev3: callRepayWithPermit: invalid request: opts.From is unset, and the Pool would simulate for the zero address")
	repaid, err = p.CallRepayWithPermit(ctx, bind.NewCallOptions().WithFrom(types.ZeroAddress()), NewRepayWithPermitRequest(pool, weth, big.NewInt(1), InterestRateModeVariable, user, big.NewInt(1), sig))
	require.Nil(t, repaid)
	require.EqualError(t, err, "aavev3: callRepayWithPermit: invalid request: opts.From is unset, and the Pool would simulate for the zero address")
	repaid, err = p.CallRepayWithATokens(ctx, nil, NewRepayWithATokensRequest(pool, weth, big.NewInt(1), InterestRateModeVariable))
	require.Nil(t, repaid)
	require.EqualError(t, err, "aavev3: callRepayWithATokens: invalid request: opts.From is unset, and the Pool would simulate for the zero address")
	repaid, err = p.CallRepayWithATokens(ctx, bind.NewCallOptions(), NewRepayWithATokensRequest(pool, weth, big.NewInt(1), InterestRateModeVariable))
	require.Nil(t, repaid)
	require.EqualError(t, err, "aavev3: callRepayWithATokens: invalid request: opts.From is unset, and the Pool would simulate for the zero address")
	repaid, err = p.CallRepayWithPermit(ctx, bind.NewCallOptions().WithFrom(sender), NewRepayWithPermitRequest(pool, weth, MaxAmount(), InterestRateModeVariable, user, big.NewInt(1), sig))
	require.Nil(t, repaid)
	require.ErrorIs(t, err, ErrNoExplicitAmountToRepayOnBehalf)
	require.EqualError(t, err, "aavev3: callRepayWithPermit: no explicit amount to repay on behalf: caller "+sender.String()+" repays "+user.String())
}

func TestPoolCallsPropagateContext(t *testing.T) {
	type marker struct{}
	ctx := context.WithValue(t.Context(), marker{}, "aavev3")
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	pool := types.MustNewAddressFromHex("0x8bAB6d1b75f19e9eD9fCe8b9BD338844fF79aE27")
	weth := types.MustNewAddressFromHex("0x4200000000000000000000000000000000000006")
	word, err := abi.Pack(abi.NewTypes(abi.Address), weth)
	require.NoError(t, err)

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(got context.Context, e rpc.Element) error {
		require.Equal(t, "aavev3", got.Value(marker{}))
		if e.Method == rpc.MethodETHSendRawTransaction {
			raw, err := encoding.Hex.Decode(e.Params.([]any)[0].(string))
			require.NoError(t, err)
			*e.Result.(*string) = core.Keccak256(raw).String()
			return nil
		}
		*e.Result.(*string) = encoding.Hex.EncodePrefixed(word)
		return nil
	}).Twice()

	_, err = NewPool(c).GetReserveAddressByID(ctx, nil, NewGetReserveAddressByIDRequest(pool, 3))
	require.NoError(t, err)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(84532)).
		WithNonce(1).
		WithGasLimit(400_000).
		WithGasFeeCap(big.NewInt(2)).
		WithGasTipCap(big.NewInt(1))
	_, err = NewPool(c).SetUserUseReserveAsCollateral(ctx, bind.NewTransactOptions(key, tmpl), NewSetUserUseReserveAsCollateralRequest(pool, weth, true))
	require.NoError(t, err)
}
