package rocketpool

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

func TestRocketPoolUintReadsSendCallAndDecode(t *testing.T) {
	pool := types.MustNewAddressFromHex("0xCE15294273CFb9D9b628F4D61636623decDF4fdC")
	settings := types.MustNewAddressFromHex("0x227BE8dD01DF8ad9BED0178e4F8cEC2996C5c365")
	reth := types.MustNewAddressFromHex("0xae78736Cd615f374D3085123A210448E74Fc6393")
	word, err := abi.Pack(abi.NewTypes(abi.Uint256), big.NewInt(1234))
	require.NoError(t, err)

	for _, tc := range []struct {
		name     string
		to       *types.Address
		calldata string
		call     func(c rpc.Client) (*big.Int, error)
	}{
		{"getBalance", pool, "0x12065fe0", func(c rpc.Client) (*big.Int, error) {
			return NewDepositPool(c).GetBalance(t.Context(), nil, NewRocketPoolRequest(pool))
		}},
		{"getExcessBalance", pool, "0x888b042f", func(c rpc.Client) (*big.Int, error) {
			return NewDepositPool(c).GetExcessBalance(t.Context(), nil, NewRocketPoolRequest(pool))
		}},
		{"getMaximumDepositAmount", pool, "0x1eddb626", func(c rpc.Client) (*big.Int, error) {
			return NewDepositPool(c).GetMaximumDepositAmount(t.Context(), nil, NewRocketPoolRequest(pool))
		}},
		{"getMinimumDeposit", settings, "0x035cf142", func(c rpc.Client) (*big.Int, error) {
			return NewDepositSettings(c).GetMinimumDeposit(t.Context(), nil, NewRocketPoolRequest(settings))
		}},
		{"getMaximumDepositPoolSize", settings, "0xfd6ce89e", func(c rpc.Client) (*big.Int, error) {
			return NewDepositSettings(c).GetMaximumDepositPoolSize(t.Context(), nil, NewRocketPoolRequest(settings))
		}},
		{"getDepositFee", settings, "0x0de705b5", func(c rpc.Client) (*big.Int, error) {
			return NewDepositSettings(c).GetDepositFee(t.Context(), nil, NewRocketPoolRequest(settings))
		}},
		{"getEthValue", reth, "0x8b32fa2300000000000000000000000000000000000000000000000000000000000003e8", func(c rpc.Client) (*big.Int, error) {
			return NewRETH(c).GetEthValue(t.Context(), nil, NewRethAmountRequest(reth, big.NewInt(1000)))
		}},
		{"getRethValue", reth, "0x4346f03e00000000000000000000000000000000000000000000000000000000000003e8", func(c rpc.Client) (*big.Int, error) {
			return NewRETH(c).GetRethValue(t.Context(), nil, NewEthAmountRequest(reth, big.NewInt(1000)))
		}},
		{"getExchangeRate", reth, "0xe6aa216c", func(c rpc.Client) (*big.Int, error) {
			return NewRETH(c).GetExchangeRate(t.Context(), nil, NewRocketPoolRequest(reth))
		}},
		{"getTotalCollateral", reth, "0xd6eb5910", func(c rpc.Client) (*big.Int, error) {
			return NewRETH(c).GetTotalCollateral(t.Context(), nil, NewRocketPoolRequest(reth))
		}},
		{"getCollateralRate", reth, "0x852185fc", func(c rpc.Client) (*big.Int, error) {
			return NewRETH(c).GetCollateralRate(t.Context(), nil, NewRocketPoolRequest(reth))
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
				require.Equal(t, tc.to.String(), call.To)
				require.Equal(t, tc.calldata, call.Data)
				require.Empty(t, call.Value)
				require.Equal(t, "latest", params[1])
				*e.Result.(*string) = encoding.Hex.EncodePrefixed(word)
				return nil
			}).Once()

			got, err := tc.call(c)
			require.NoError(t, err)
			require.Equal(t, "1234", got.String())
		})
	}
}

func TestRocketPoolAddressAndBoolReads(t *testing.T) {
	storage := types.MustNewAddressFromHex("0x1d8f8f00cfa6758d7bE78336684788Fb0ee0Fa46")
	settings := types.MustNewAddressFromHex("0x227BE8dD01DF8ad9BED0178e4F8cEC2996C5c365")
	pool := types.MustNewAddressFromHex("0xCE15294273CFb9D9b628F4D61636623decDF4fdC")
	poolWord, err := abi.Pack(abi.NewTypes(abi.Address), pool)
	require.NoError(t, err)
	yes, err := abi.Pack(abi.NewTypes(abi.Bool), true)
	require.NoError(t, err)

	c := mocks.NewClient(t)
	for _, tc := range []struct {
		to       *types.Address
		calldata string
		result   []byte
	}{
		{storage, "0x21f8a72165dd923ddfc8d8ae6088f80077201d2403cbd565f0ba25e09841e2799ec90bb2", poolWord},
		{settings, "0x6ada7847", yes},
		{settings, "0x47fa434a", yes},
	} {
		c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
			call := e.Params.([]any)[0].(*rpc.CallArgs)
			require.Equal(t, tc.to.String(), call.To)
			require.Equal(t, tc.calldata, call.Data)
			*e.Result.(*string) = encoding.Hex.EncodePrefixed(tc.result)
			return nil
		}).Once()
	}

	got, err := NewStorage(c).GetAddress(t.Context(), nil, NewGetAddressRequest(storage, ContractAddressKey(ContractDepositPool)))
	require.NoError(t, err)
	require.Equal(t, pool, got)

	s := NewDepositSettings(c)
	enabled, err := s.GetDepositEnabled(t.Context(), nil, NewRocketPoolRequest(settings))
	require.NoError(t, err)
	require.True(t, enabled)
	assign, err := s.GetAssignDepositsEnabled(t.Context(), nil, NewRocketPoolRequest(settings))
	require.NoError(t, err)
	require.True(t, assign)
}

func TestRocketPoolReadsRejectInvalidRequestWithoutRPC(t *testing.T) {
	user := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	opts := bind.NewCallOptions().WithFrom(user)
	c := mocks.NewClient(t)
	storage, settings, pool, reth := NewStorage(c), NewDepositSettings(c), NewDepositPool(c), NewRETH(c)
	ctx := t.Context()

	for name, call := range map[string]func() (any, error){
		"getAddress":                func() (any, error) { return storage.GetAddress(ctx, nil, &GetAddressRequest{}) },
		"getDepositEnabled":         func() (any, error) { return settings.GetDepositEnabled(ctx, nil, &RocketPoolRequest{}) },
		"getAssignDepositsEnabled":  func() (any, error) { return settings.GetAssignDepositsEnabled(ctx, nil, &RocketPoolRequest{}) },
		"getMinimumDeposit":         func() (any, error) { return settings.GetMinimumDeposit(ctx, nil, &RocketPoolRequest{}) },
		"getMaximumDepositPoolSize": func() (any, error) { return settings.GetMaximumDepositPoolSize(ctx, nil, &RocketPoolRequest{}) },
		"getDepositFee":             func() (any, error) { return settings.GetDepositFee(ctx, nil, &RocketPoolRequest{}) },
		"getBalance":                func() (any, error) { return pool.GetBalance(ctx, nil, &RocketPoolRequest{}) },
		"getExcessBalance":          func() (any, error) { return pool.GetExcessBalance(ctx, nil, &RocketPoolRequest{}) },
		"getMaximumDepositAmount":   func() (any, error) { return pool.GetMaximumDepositAmount(ctx, nil, &RocketPoolRequest{}) },
		"callDeposit":               func() (any, error) { return nil, pool.CallDeposit(ctx, opts, &DepositRequest{}) },
		"getEthValue":               func() (any, error) { return reth.GetEthValue(ctx, nil, &RethAmountRequest{}) },
		"getRethValue":              func() (any, error) { return reth.GetRethValue(ctx, nil, &EthAmountRequest{}) },
		"getExchangeRate":           func() (any, error) { return reth.GetExchangeRate(ctx, nil, &RocketPoolRequest{}) },
		"getTotalCollateral":        func() (any, error) { return reth.GetTotalCollateral(ctx, nil, &RocketPoolRequest{}) },
		"getCollateralRate":         func() (any, error) { return reth.GetCollateralRate(ctx, nil, &RocketPoolRequest{}) },
		"callBurn":                  func() (any, error) { return nil, reth.CallBurn(ctx, opts, &BurnRequest{}) },
	} {
		_, err := call()
		require.ErrorIs(t, err, bind.ErrInvalidRequest, name)
		require.EqualError(t, err, "rocketpool: "+name+": invalid request: contract is nil", name)
	}
}

func TestCallDepositSendsAmountAsValue(t *testing.T) {
	pool := types.MustNewAddressFromHex("0xCE15294273CFb9D9b628F4D61636623decDF4fdC")
	user := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	opts := bind.NewCallOptions().WithFrom(user)

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		call := e.Params.([]any)[0].(*rpc.CallArgs)
		require.Equal(t, pool.String(), call.To)
		require.Equal(t, user.String(), call.From)
		require.Equal(t, "0x2386f26fc10000", call.Value)
		require.Equal(t, "0xd0e30db0", call.Data)
		*e.Result.(*string) = "0x"
		return nil
	}).Once()

	require.NoError(t, NewDepositPool(c).CallDeposit(t.Context(), opts, NewDepositRequest(pool, big.NewInt(1e16))))
	require.Nil(t, opts.Value)

	err := NewDepositPool(mocks.NewClient(t)).CallDeposit(t.Context(), bind.NewCallOptions().WithFrom(user).WithValue(big.NewInt(1)), NewDepositRequest(pool, big.NewInt(1)))
	require.ErrorIs(t, err, bind.ErrInvalidOptions)
	require.EqualError(t, err, "rocketpool: callDeposit: invalid options: value must be nil, the request amount is sent")

	for _, o := range []*bind.CallOptions{nil, bind.NewCallOptions(), bind.NewCallOptions().WithFrom(types.ZeroAddress())} {
		err := NewDepositPool(mocks.NewClient(t)).CallDeposit(t.Context(), o, NewDepositRequest(pool, big.NewInt(1)))
		require.ErrorIs(t, err, bind.ErrInvalidRequest)
		require.EqualError(t, err, "rocketpool: callDeposit: invalid request: opts.From is unset, and rETH would mint to the zero address")
	}
}

func TestCallBurnRequiresFromAndRejectsValue(t *testing.T) {
	reth := types.MustNewAddressFromHex("0xae78736Cd615f374D3085123A210448E74Fc6393")
	user := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		call := e.Params.([]any)[0].(*rpc.CallArgs)
		require.Equal(t, reth.String(), call.To)
		require.Equal(t, user.String(), call.From)
		require.Equal(t, "0x42966c6800000000000000000000000000000000000000000000000000000000000003e8", call.Data)
		*e.Result.(*string) = "0x"
		return nil
	}).Once()
	require.NoError(t, NewRETH(c).CallBurn(t.Context(), bind.NewCallOptions().WithFrom(user), NewBurnRequest(reth, big.NewInt(1000))))

	r := NewRETH(mocks.NewClient(t))
	for _, o := range []*bind.CallOptions{nil, bind.NewCallOptions(), bind.NewCallOptions().WithFrom(types.ZeroAddress())} {
		err := r.CallBurn(t.Context(), o, NewBurnRequest(reth, big.NewInt(1)))
		require.ErrorIs(t, err, bind.ErrInvalidRequest)
		require.EqualError(t, err, "rocketpool: callBurn: invalid request: opts.From is unset, and rETH would burn the zero address's balance")
	}
	err := r.CallBurn(t.Context(), bind.NewCallOptions().WithFrom(user).WithValue(big.NewInt(1)), NewBurnRequest(reth, big.NewInt(1)))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.EqualError(t, err, "rocketpool: callBurn: invalid request: value 1 sent to a nonpayable function")
}

func TestRocketPoolReadsRejectMalformedResult(t *testing.T) {
	storage := types.MustNewAddressFromHex("0x1d8f8f00cfa6758d7bE78336684788Fb0ee0Fa46")
	reth := types.MustNewAddressFromHex("0xae78736Cd615f374D3085123A210448E74Fc6393")

	for _, result := range []string{"0x", "0xzz", "0x01", "not hex"} {
		t.Run(result, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				*e.Result.(*string) = result
				return nil
			}).Times(5)

			for name, call := range map[string]func() (any, error){
				"getAddress": func() (any, error) {
					return NewStorage(c).GetAddress(t.Context(), nil, NewGetAddressRequest(storage, ContractAddressKey(ContractTokenRETH)))
				},
				"getDepositEnabled": func() (any, error) {
					return NewDepositSettings(c).GetDepositEnabled(t.Context(), nil, NewRocketPoolRequest(storage))
				},
				"getBalance": func() (any, error) {
					return NewDepositPool(c).GetBalance(t.Context(), nil, NewRocketPoolRequest(storage))
				},
				"getExchangeRate": func() (any, error) {
					return NewRETH(c).GetExchangeRate(t.Context(), nil, NewRocketPoolRequest(reth))
				},
				"getEthValue": func() (any, error) {
					return NewRETH(c).GetEthValue(t.Context(), nil, NewRethAmountRequest(reth, big.NewInt(1)))
				},
			} {
				_, err := call()
				require.ErrorContains(t, err, "rocketpool: "+name+": ", name)
			}
		})
	}
}

func TestRocketPoolReadsMapRevertAndKeepTransportErrors(t *testing.T) {
	pool := types.MustNewAddressFromHex("0xCE15294273CFb9D9b628F4D61636623decDF4fdC")
	reth := types.MustNewAddressFromHex("0xae78736Cd615f374D3085123A210448E74Fc6393")
	user := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	opts := bind.NewCallOptions().WithFrom(user)

	for _, tc := range []struct {
		reason string
		want   error
		call   func(c rpc.Client) error
	}{
		{"The deposited amount is less than the minimum deposit size", ErrBelowMinimumDeposit, func(c rpc.Client) error {
			return NewDepositPool(c).CallDeposit(t.Context(), opts, NewDepositRequest(pool, big.NewInt(1)))
		}},
		{"Deposits into Rocket Pool are currently disabled", ErrDepositsDisabled, func(c rpc.Client) error {
			return NewDepositPool(c).CallDeposit(t.Context(), opts, NewDepositRequest(pool, big.NewInt(1e16)))
		}},
		{"Invalid or outdated contract", ErrOutdatedContract, func(c rpc.Client) error {
			return NewDepositPool(c).CallDeposit(t.Context(), opts, NewDepositRequest(pool, big.NewInt(1e16)))
		}},
		{"Insufficient ETH balance for exchange", ErrInsufficientCollateral, func(c rpc.Client) error {
			return NewRETH(c).CallBurn(t.Context(), opts, NewBurnRequest(reth, big.NewInt(1e18)))
		}},
		{"Insufficient rETH balance", erc20.ErrInsufficientBalance, func(c rpc.Client) error {
			return NewRETH(c).CallBurn(t.Context(), opts, NewBurnRequest(reth, big.NewInt(1e18)))
		}},
		{"Invalid token burn amount", ErrInvalidBurnAmount, func(c rpc.Client) error {
			return NewRETH(c).CallBurn(t.Context(), opts, NewBurnRequest(reth, big.NewInt(0)))
		}},
		{"Cannot calculate rETH token amount while total network balance is zero", ErrZeroNetworkBalance, func(c rpc.Client) error {
			_, err := NewRETH(c).GetRethValue(t.Context(), nil, NewEthAmountRequest(reth, big.NewInt(1)))
			return err
		}},
	} {
		packed, err := abi.Pack(abi.NewTypes(abi.String), tc.reason)
		require.NoError(t, err)
		revert := &rpc.ResponseError{Code: 3, Message: "execution reverted: " + tc.reason, Data: jsontext.Value(`"` + encoding.Hex.EncodePrefixed(append([]byte{0x08, 0xc3, 0x79, 0xa0}, packed...)) + `"`)}
		c := mocks.NewClient(t)
		c.EXPECT().Call(mock.Anything, mock.Anything).Return(fmt.Errorf("rpc: eth_call: %w", revert)).Once()
		err = tc.call(c)
		require.ErrorIs(t, err, tc.want, tc.reason)
		require.ErrorIs(t, err, revert, tc.reason)
	}

	dial := errors.New("dial tcp: connection refused")
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(dial).Once()
	rate, err := NewRETH(c).GetExchangeRate(t.Context(), nil, NewRocketPoolRequest(reth))
	require.Nil(t, rate)
	require.ErrorIs(t, err, dial)
	require.NotErrorIs(t, err, ErrUnknown)
}

func TestRocketPoolWritesSignAndSend(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0x11d0))
	require.NoError(t, err)
	sender := core.PubkeyToAddress(key.PublicKey())
	pool := types.MustNewAddressFromHex("0xCE15294273CFb9D9b628F4D61636623decDF4fdC")
	reth := types.MustNewAddressFromHex("0xae78736Cd615f374D3085123A210448E74Fc6393")

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(1)).
		WithNonce(4).
		WithGasLimit(250_000).
		WithGasFeeCap(big.NewInt(2_000_000_000)).
		WithGasTipCap(big.NewInt(100_000_000))

	for _, tc := range []struct {
		name  string
		to    *types.Address
		value string
		data  string
		send  func(c rpc.Client, opts *bind.TransactOptions) (core.Transaction, error)
	}{
		{"deposit", pool, "10000000000000000", "0xd0e30db0", func(c rpc.Client, opts *bind.TransactOptions) (core.Transaction, error) {
			return NewDepositPool(c).Deposit(t.Context(), opts, NewDepositRequest(pool, big.NewInt(1e16)))
		}},
		{"burn", reth, "0", "0x42966c6800000000000000000000000000000000000000000000000000000000000003e8", func(c rpc.Client, opts *bind.TransactOptions) (core.Transaction, error) {
			return NewRETH(c).Burn(t.Context(), opts, NewBurnRequest(reth, big.NewInt(1000)))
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

			opts := bind.NewTransactOptions(key, tmpl)
			signed, err := tc.send(c, opts)
			require.NoError(t, err)
			require.Equal(t, uint64(4), signed.AddressNonce())
			require.Nil(t, opts.Value)

			decoded, err := core.DecodeTransaction(raw)
			require.NoError(t, err)
			dyn, ok := decoded.(*core.DynamicFeeTx)
			require.True(t, ok)
			require.True(t, dyn.To.Equal(tc.to))
			require.Equal(t, tc.value, dyn.Value.String())
			require.Equal(t, tc.data, encoding.Hex.EncodePrefixed(dyn.Data))
			got, err := decoded.Sender()
			require.NoError(t, err)
			require.True(t, got.Equal(sender))
		})
	}
}

func TestRocketPoolWritesRejectWithoutRPC(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0x11d0))
	require.NoError(t, err)
	pool := types.MustNewAddressFromHex("0xCE15294273CFb9D9b628F4D61636623decDF4fdC")
	reth := types.MustNewAddressFromHex("0xae78736Cd615f374D3085123A210448E74Fc6393")
	withValue := bind.NewTransactOptions(key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)).WithValue(big.NewInt(1))
	c := mocks.NewClient(t)
	ctx := t.Context()

	signed, err := NewDepositPool(c).Deposit(ctx, withValue, NewDepositRequest(pool, big.NewInt(1)))
	require.Nil(t, signed)
	require.ErrorIs(t, err, bind.ErrInvalidOptions)
	require.EqualError(t, err, "rocketpool: deposit: invalid options: value must be nil, the request amount is sent")

	signed, err = NewDepositPool(c).Deposit(ctx, nil, NewDepositRequest(pool, big.NewInt(1)))
	require.Nil(t, signed)
	require.ErrorIs(t, err, bind.ErrInvalidOptions)
	require.EqualError(t, err, "rocketpool: deposit: invalid options: options are nil")

	signed, err = NewRETH(c).Burn(ctx, withValue, NewBurnRequest(reth, big.NewInt(1)))
	require.Nil(t, signed)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.EqualError(t, err, "rocketpool: burn: invalid request: value 1 sent to a nonpayable function")

	signed, err = NewRETH(c).Burn(ctx, nil, NewBurnRequest(reth, big.NewInt(1)))
	require.Nil(t, signed)
	require.ErrorIs(t, err, bind.ErrInvalidOptions)

	for name, send := range map[string]func() (core.Transaction, error){
		"deposit": func() (core.Transaction, error) {
			return NewDepositPool(c).Deposit(ctx, nil, NewDepositRequest(types.ZeroAddress(), big.NewInt(1)))
		},
		"burn": func() (core.Transaction, error) { return NewRETH(c).Burn(ctx, nil, NewBurnRequest(reth, nil)) },
	} {
		signed, err := send()
		require.Nil(t, signed, name)
		require.ErrorIs(t, err, bind.ErrInvalidRequest, name)
		require.ErrorContains(t, err, "rocketpool: "+name+": invalid request: ", name)
	}
}

func TestRocketPoolWritesMapEstimateRevert(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0x11d0))
	require.NoError(t, err)
	pool := types.MustNewAddressFromHex("0xCE15294273CFb9D9b628F4D61636623decDF4fdC")
	reth := types.MustNewAddressFromHex("0xae78736Cd615f374D3085123A210448E74Fc6393")

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(1)).
		WithNonce(5).
		WithGasFeeCap(big.NewInt(2_000_000_000)).
		WithGasTipCap(big.NewInt(100_000_000))

	for _, tc := range []struct {
		reason string
		want   error
		send   func(c rpc.Client) (core.Transaction, error)
	}{
		{"The deposit pool size after depositing exceeds the maximum size", ErrDepositPoolFull, func(c rpc.Client) (core.Transaction, error) {
			return NewDepositPool(c).Deposit(t.Context(), bind.NewTransactOptions(key, tmpl), NewDepositRequest(pool, big.NewInt(1e16)))
		}},
		{"Insufficient ETH balance for exchange", ErrInsufficientCollateral, func(c rpc.Client) (core.Transaction, error) {
			return NewRETH(c).Burn(t.Context(), bind.NewTransactOptions(key, tmpl), NewBurnRequest(reth, big.NewInt(1e18)))
		}},
	} {
		packed, err := abi.Pack(abi.NewTypes(abi.String), tc.reason)
		require.NoError(t, err)
		revert := &rpc.ResponseError{Code: 3, Message: "execution reverted: " + tc.reason, Data: jsontext.Value(`"` + encoding.Hex.EncodePrefixed(append([]byte{0x08, 0xc3, 0x79, 0xa0}, packed...)) + `"`)}
		c := mocks.NewClient(t)
		c.EXPECT().Batch(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, elems rpc.Elements) error {
			require.Equal(t, rpc.MethodETHEstimateGas, elems.GetMethod(0))
			return fmt.Errorf("rpc: %s: %w", rpc.MethodETHEstimateGas, revert)
		}).Once()

		signed, err := tc.send(c)
		require.Nil(t, signed, tc.reason)
		require.ErrorIs(t, err, tc.want, tc.reason)
		require.ErrorIs(t, err, revert, tc.reason)
	}
}

func TestRocketPoolWritesReturnSignedTxOnBroadcastFailure(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0x11d0))
	require.NoError(t, err)
	pool := types.MustNewAddressFromHex("0xCE15294273CFb9D9b628F4D61636623decDF4fdC")

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(1)).
		WithNonce(9).
		WithGasLimit(250_000).
		WithGasFeeCap(big.NewInt(2_000_000_000)).
		WithGasTipCap(big.NewInt(100_000_000))

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{Code: -32000, Message: "insufficient funds for gas * price + value"}).Twice()

	signed, err := NewDepositPool(c).Deposit(t.Context(), bind.NewTransactOptions(key, tmpl), NewDepositRequest(pool, big.NewInt(1e16)))
	require.ErrorContains(t, err, "rocketpool: deposit: ")
	require.ErrorContains(t, err, "insufficient funds")
	require.NotErrorIs(t, err, ErrUnknown)
	require.NotNil(t, signed)
	require.Equal(t, uint64(9), signed.AddressNonce())
}

func TestRETHPromotesERC20(t *testing.T) {
	reth := types.MustNewAddressFromHex("0xae78736Cd615f374D3085123A210448E74Fc6393")
	owner := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	word, err := abi.Pack(abi.NewTypes(abi.Uint256), big.NewInt(42))
	require.NoError(t, err)

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		call := e.Params.([]any)[0].(*rpc.CallArgs)
		require.Equal(t, reth.String(), call.To)
		require.Equal(t, "0x70a08231000000000000000000000000000000000000000000000000000000000000dead", call.Data)
		*e.Result.(*string) = encoding.Hex.EncodePrefixed(word)
		return nil
	}).Once()

	balance, err := NewRETH(c).BalanceOf(t.Context(), nil, erc20.NewBalanceOfRequest(reth, owner))
	require.NoError(t, err)
	require.Equal(t, "42", balance.String())
}
