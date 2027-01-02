package ethena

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
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc2612"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc4626"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestStakedVaultUintReadsSendCallAndDecode(t *testing.T) {
	susde := types.MustNewAddressFromHex("0x9D39A5DE30e57443BfF2A8307A4256c8797A3497")
	user := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	opts := bind.NewCallOptions().WithFrom(user).WithBlock("latest")
	word, err := abi.Pack(abi.NewTypes(abi.Uint256), big.NewInt(1234))
	require.NoError(t, err)

	for _, tc := range []struct {
		name     string
		calldata string
		call     func(r *StakedVaultReader) (*big.Int, error)
	}{
		{"cooldownDuration", "0x35269315", func(r *StakedVaultReader) (*big.Int, error) {
			return r.CooldownDuration(t.Context(), opts, NewStakedVaultRequest(susde))
		}},
		{"maxCooldownDuration", "0x1e9049cf", func(r *StakedVaultReader) (*big.Int, error) {
			return r.MaxCooldownDuration(t.Context(), opts, NewStakedVaultRequest(susde))
		}},
		{"getUnvestedAmount", "0xe7c2a608", func(r *StakedVaultReader) (*big.Int, error) {
			return r.GetUnvestedAmount(t.Context(), opts, NewStakedVaultRequest(susde))
		}},
		{"vestingAmount", "0x00728f76", func(r *StakedVaultReader) (*big.Int, error) {
			return r.VestingAmount(t.Context(), opts, NewStakedVaultRequest(susde))
		}},
		{"lastDistributionTimestamp", "0x20950933", func(r *StakedVaultReader) (*big.Int, error) {
			return r.LastDistributionTimestamp(t.Context(), opts, NewStakedVaultRequest(susde))
		}},
		{"callDeposit", "0x6e553f6500000000000000000000000000000000000000000000000000000000000003e8000000000000000000000000000000000000000000000000000000000000dead", func(r *StakedVaultReader) (*big.Int, error) {
			return r.CallDeposit(t.Context(), opts, erc4626.NewDepositRequest(susde, big.NewInt(1000), user))
		}},
		{"callMint", "0x94bf804d00000000000000000000000000000000000000000000000000000000000003e8000000000000000000000000000000000000000000000000000000000000dead", func(r *StakedVaultReader) (*big.Int, error) {
			return r.CallMint(t.Context(), opts, erc4626.NewMintRequest(susde, big.NewInt(1000), user))
		}},
		{"callWithdraw", "0xb460af9400000000000000000000000000000000000000000000000000000000000003e8000000000000000000000000000000000000000000000000000000000000dead000000000000000000000000000000000000000000000000000000000000dead", func(r *StakedVaultReader) (*big.Int, error) {
			return r.CallWithdraw(t.Context(), opts, erc4626.NewWithdrawRequest(susde, big.NewInt(1000), user, user))
		}},
		{"callRedeem", "0xba08765200000000000000000000000000000000000000000000000000000000000003e8000000000000000000000000000000000000000000000000000000000000dead000000000000000000000000000000000000000000000000000000000000dead", func(r *StakedVaultReader) (*big.Int, error) {
			return r.CallRedeem(t.Context(), opts, erc4626.NewRedeemRequest(susde, big.NewInt(1000), user, user))
		}},
		{"callCooldownAssets", "0xcdac52ed00000000000000000000000000000000000000000000000000000000000003e8", func(r *StakedVaultReader) (*big.Int, error) {
			return r.CallCooldownAssets(t.Context(), opts, NewCooldownAssetsRequest(susde, big.NewInt(1000)))
		}},
		{"callCooldownShares", "0x9343d9e100000000000000000000000000000000000000000000000000000000000003e8", func(r *StakedVaultReader) (*big.Int, error) {
			return r.CallCooldownShares(t.Context(), opts, NewCooldownSharesRequest(susde, big.NewInt(1000)))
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
				require.Equal(t, susde.String(), call.To)
				require.Equal(t, user.String(), call.From)
				require.Equal(t, tc.calldata, call.Data)
				require.Equal(t, "latest", params[1])
				*e.Result.(*string) = encoding.Hex.EncodePrefixed(word)
				return nil
			}).Once()

			got, err := tc.call(NewStakedVaultReader(c))
			require.NoError(t, err)
			require.Equal(t, "1234", got.String())
		})
	}
}

func TestStakedVaultSiloCooldownsAndUnstake(t *testing.T) {
	susde := types.MustNewAddressFromHex("0x9D39A5DE30e57443BfF2A8307A4256c8797A3497")
	silo := types.MustNewAddressFromHex("0x7FC7c91D556B400AFa565013E3F32055a0713425")
	user := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	siloWord, err := abi.Pack(abi.NewTypes(abi.Address), silo)
	require.NoError(t, err)
	pair, err := abi.Pack(abi.NewTypes(abi.Uint104, abi.Uint152), big.NewInt(1767100000), big.NewInt(250))
	require.NoError(t, err)

	c := mocks.NewClient(t)
	for _, tc := range []struct {
		calldata string
		result   []byte
	}{
		{"0xeb3beb29", siloWord},
		{"0x01320fe2000000000000000000000000000000000000000000000000000000000000dead", pair},
		{"0xf2888dbb000000000000000000000000000000000000000000000000000000000000dead", nil},
	} {
		c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
			call := e.Params.([]any)[0].(*rpc.CallArgs)
			require.Equal(t, susde.String(), call.To)
			require.Equal(t, tc.calldata, call.Data)
			*e.Result.(*string) = encoding.Hex.EncodePrefixed(tc.result)
			return nil
		}).Once()
	}
	r := NewStakedVaultReader(c)

	gotSilo, err := r.Silo(t.Context(), nil, NewStakedVaultRequest(susde))
	require.NoError(t, err)
	require.Equal(t, silo, gotSilo)

	cooldown, err := r.Cooldowns(t.Context(), nil, NewCooldownsRequest(susde, user))
	require.NoError(t, err)
	require.Equal(t, NewUserCooldown(big.NewInt(1767100000), big.NewInt(250)), cooldown)

	require.NoError(t, r.CallUnstake(t.Context(), bind.NewCallOptions().WithFrom(user), NewUnstakeRequest(susde, user)))
}

func TestStakedVaultReadsRejectInvalidRequestWithoutRPC(t *testing.T) {
	user := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	opts := bind.NewCallOptions().WithFrom(user)
	r := NewStakedVaultReader(mocks.NewClient(t))
	ctx := t.Context()

	for name, call := range map[string]func() (any, error){
		"silo":                      func() (any, error) { return r.Silo(ctx, nil, &StakedVaultRequest{}) },
		"cooldownDuration":          func() (any, error) { return r.CooldownDuration(ctx, nil, &StakedVaultRequest{}) },
		"maxCooldownDuration":       func() (any, error) { return r.MaxCooldownDuration(ctx, nil, &StakedVaultRequest{}) },
		"cooldowns":                 func() (any, error) { return r.Cooldowns(ctx, nil, &CooldownsRequest{}) },
		"getUnvestedAmount":         func() (any, error) { return r.GetUnvestedAmount(ctx, nil, &StakedVaultRequest{}) },
		"vestingAmount":             func() (any, error) { return r.VestingAmount(ctx, nil, &StakedVaultRequest{}) },
		"lastDistributionTimestamp": func() (any, error) { return r.LastDistributionTimestamp(ctx, nil, &StakedVaultRequest{}) },
		"callDeposit":               func() (any, error) { return r.CallDeposit(ctx, opts, &erc4626.DepositRequest{}) },
		"callMint":                  func() (any, error) { return r.CallMint(ctx, opts, &erc4626.MintRequest{}) },
		"callWithdraw":              func() (any, error) { return r.CallWithdraw(ctx, opts, &erc4626.WithdrawRequest{}) },
		"callRedeem":                func() (any, error) { return r.CallRedeem(ctx, opts, &erc4626.RedeemRequest{}) },
		"callCooldownAssets":        func() (any, error) { return r.CallCooldownAssets(ctx, opts, &CooldownAssetsRequest{}) },
		"callCooldownShares":        func() (any, error) { return r.CallCooldownShares(ctx, opts, &CooldownSharesRequest{}) },
		"callUnstake":               func() (any, error) { return nil, r.CallUnstake(ctx, opts, &UnstakeRequest{}) },
	} {
		_, err := call()
		require.ErrorIs(t, err, bind.ErrInvalidRequest, name)
		require.EqualError(t, err, "ethena: "+name+": invalid request: contract is nil", name)
	}
}

func TestStakedVaultCallsRequireFromAndRejectValue(t *testing.T) {
	susde := types.MustNewAddressFromHex("0x9D39A5DE30e57443BfF2A8307A4256c8797A3497")
	user := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	r := NewStakedVaultReader(mocks.NewClient(t))

	for name, call := range map[string]func(opts *bind.CallOptions) error{
		"callDeposit": func(opts *bind.CallOptions) error {
			_, err := r.CallDeposit(t.Context(), opts, erc4626.NewDepositRequest(susde, big.NewInt(1), user))
			return err
		},
		"callMint": func(opts *bind.CallOptions) error {
			_, err := r.CallMint(t.Context(), opts, erc4626.NewMintRequest(susde, big.NewInt(1), user))
			return err
		},
		"callWithdraw": func(opts *bind.CallOptions) error {
			_, err := r.CallWithdraw(t.Context(), opts, erc4626.NewWithdrawRequest(susde, big.NewInt(1), user, user))
			return err
		},
		"callRedeem": func(opts *bind.CallOptions) error {
			_, err := r.CallRedeem(t.Context(), opts, erc4626.NewRedeemRequest(susde, big.NewInt(1), user, user))
			return err
		},
		"callCooldownAssets": func(opts *bind.CallOptions) error {
			_, err := r.CallCooldownAssets(t.Context(), opts, NewCooldownAssetsRequest(susde, big.NewInt(1)))
			return err
		},
		"callCooldownShares": func(opts *bind.CallOptions) error {
			_, err := r.CallCooldownShares(t.Context(), opts, NewCooldownSharesRequest(susde, big.NewInt(1)))
			return err
		},
		"callUnstake": func(opts *bind.CallOptions) error {
			return r.CallUnstake(t.Context(), opts, NewUnstakeRequest(susde, user))
		},
	} {
		for _, opts := range []*bind.CallOptions{nil, bind.NewCallOptions(), bind.NewCallOptions().WithFrom(types.ZeroAddress())} {
			err := call(opts)
			require.ErrorIs(t, err, bind.ErrInvalidRequest, name)
			require.ErrorContains(t, err, "ethena: "+name+": invalid request: opts.From is unset", name)
		}
		err := call(bind.NewCallOptions().WithFrom(user).WithValue(big.NewInt(1)))
		require.ErrorIs(t, err, bind.ErrInvalidRequest, name)
		require.EqualError(t, err, "ethena: "+name+": invalid request: value 1 sent to a nonpayable function", name)
	}
}

func TestStakedVaultReadsRejectMalformedResult(t *testing.T) {
	susde := types.MustNewAddressFromHex("0x9D39A5DE30e57443BfF2A8307A4256c8797A3497")
	user := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	opts := bind.NewCallOptions().WithFrom(user)

	for _, result := range []string{"0x", "0xzz", "0x01", "not hex"} {
		t.Run(result, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				*e.Result.(*string) = result
				return nil
			}).Times(5)
			r := NewStakedVaultReader(c)

			for name, call := range map[string]func() (any, error){
				"silo":             func() (any, error) { return r.Silo(t.Context(), nil, NewStakedVaultRequest(susde)) },
				"cooldownDuration": func() (any, error) { return r.CooldownDuration(t.Context(), nil, NewStakedVaultRequest(susde)) },
				"cooldowns":        func() (any, error) { return r.Cooldowns(t.Context(), nil, NewCooldownsRequest(susde, user)) },
				"callDeposit": func() (any, error) {
					return r.CallDeposit(t.Context(), opts, erc4626.NewDepositRequest(susde, big.NewInt(1), user))
				},
				"callCooldownShares": func() (any, error) {
					return r.CallCooldownShares(t.Context(), opts, NewCooldownSharesRequest(susde, big.NewInt(1)))
				},
			} {
				_, err := call()
				require.ErrorContains(t, err, "ethena: "+name+": ", name)
			}
		})
	}
}

func TestStakedVaultReadsMapRevertAndKeepTransportErrors(t *testing.T) {
	susde := types.MustNewAddressFromHex("0x9D39A5DE30e57443BfF2A8307A4256c8797A3497")
	user := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	opts := bind.NewCallOptions().WithFrom(user)

	for _, tc := range []struct {
		data string
		want error
		call func(r *StakedVaultReader) error
	}{
		{"0xf50a3b52", ErrOperationNotAllowed, func(r *StakedVaultReader) error {
			_, err := r.CallRedeem(t.Context(), opts, erc4626.NewRedeemRequest(susde, big.NewInt(1), user, user))
			return err
		}},
		{"0xf50a3b52", ErrOperationNotAllowed, func(r *StakedVaultReader) error {
			_, err := r.CallCooldownShares(t.Context(), opts, NewCooldownSharesRequest(susde, big.NewInt(1)))
			return err
		}},
		{"0x63345388", ErrExcessiveRedeemAmount, func(r *StakedVaultReader) error {
			_, err := r.CallCooldownShares(t.Context(), opts, NewCooldownSharesRequest(susde, big.NewInt(1)))
			return err
		}},
		{"0xdf53dde2", ErrExcessiveWithdrawAmount, func(r *StakedVaultReader) error {
			_, err := r.CallCooldownAssets(t.Context(), opts, NewCooldownAssetsRequest(susde, big.NewInt(1)))
			return err
		}},
		{"0x2c5211c6", ErrInvalidAmount, func(r *StakedVaultReader) error {
			_, err := r.CallDeposit(t.Context(), opts, erc4626.NewDepositRequest(susde, big.NewInt(0), user))
			return err
		}},
		{"0xb4b836aa", ErrMinSharesViolation, func(r *StakedVaultReader) error {
			_, err := r.CallWithdraw(t.Context(), opts, erc4626.NewWithdrawRequest(susde, big.NewInt(1), user, user))
			return err
		}},
		{"0xe8ebb09a", ErrInvalidCooldown, func(r *StakedVaultReader) error {
			return r.CallUnstake(t.Context(), opts, NewUnstakeRequest(susde, user))
		}},
	} {
		revert := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"` + tc.data + `"`)}
		c := mocks.NewClient(t)
		c.EXPECT().Call(mock.Anything, mock.Anything).Return(fmt.Errorf("rpc: eth_call: %w", revert)).Once()
		err := tc.call(NewStakedVaultReader(c))
		require.ErrorIs(t, err, tc.want, tc.data)
		require.ErrorIs(t, err, revert, tc.data)
	}

	packed, err := abi.Pack(abi.NewTypes(abi.String), "ERC20: insufficient allowance")
	require.NoError(t, err)
	reason := &rpc.ResponseError{Code: 3, Message: "execution reverted: ERC20: insufficient allowance", Data: jsontext.Value(`"` + encoding.Hex.EncodePrefixed(append([]byte{0x08, 0xc3, 0x79, 0xa0}, packed...)) + `"`)}
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(reason).Once()
	shares, err := NewStakedVaultReader(c).CallDeposit(t.Context(), opts, erc4626.NewDepositRequest(susde, big.NewInt(1), user))
	require.Nil(t, shares)
	require.ErrorIs(t, err, erc20.ErrInsufficientAllowance)
	require.ErrorContains(t, err, "ethena: callDeposit: insufficient allowance: ")

	dial := errors.New("dial tcp: connection refused")
	c = mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(dial).Once()
	duration, err := NewStakedVaultReader(c).CooldownDuration(t.Context(), nil, NewStakedVaultRequest(susde))
	require.Nil(t, duration)
	require.ErrorIs(t, err, dial)
	require.NotErrorIs(t, err, ErrUnknown)
}

func TestStakedVaultWritesSignAndSend(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0x11d0))
	require.NoError(t, err)
	susde := types.MustNewAddressFromHex("0x9D39A5DE30e57443BfF2A8307A4256c8797A3497")
	user := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(1)).
		WithNonce(4).
		WithGasLimit(150_000).
		WithGasFeeCap(big.NewInt(2_000_000_000)).
		WithGasTipCap(big.NewInt(100_000_000))

	for _, tc := range []struct {
		name string
		data string
		send func(w *StakedVaultWriter) (core.Transaction, error)
	}{
		{"deposit", "0x6e553f6500000000000000000000000000000000000000000000000000000000000003e8000000000000000000000000000000000000000000000000000000000000dead", func(w *StakedVaultWriter) (core.Transaction, error) {
			return w.Deposit(t.Context(), bind.NewTransactOptions(key, tmpl), erc4626.NewDepositRequest(susde, big.NewInt(1000), user))
		}},
		{"mint", "0x94bf804d00000000000000000000000000000000000000000000000000000000000003e8000000000000000000000000000000000000000000000000000000000000dead", func(w *StakedVaultWriter) (core.Transaction, error) {
			return w.Mint(t.Context(), bind.NewTransactOptions(key, tmpl), erc4626.NewMintRequest(susde, big.NewInt(1000), user))
		}},
		{"withdraw", "0xb460af9400000000000000000000000000000000000000000000000000000000000003e8000000000000000000000000000000000000000000000000000000000000dead000000000000000000000000000000000000000000000000000000000000dead", func(w *StakedVaultWriter) (core.Transaction, error) {
			return w.Withdraw(t.Context(), bind.NewTransactOptions(key, tmpl), erc4626.NewWithdrawRequest(susde, big.NewInt(1000), user, user))
		}},
		{"redeem", "0xba08765200000000000000000000000000000000000000000000000000000000000003e8000000000000000000000000000000000000000000000000000000000000dead000000000000000000000000000000000000000000000000000000000000dead", func(w *StakedVaultWriter) (core.Transaction, error) {
			return w.Redeem(t.Context(), bind.NewTransactOptions(key, tmpl), erc4626.NewRedeemRequest(susde, big.NewInt(1000), user, user))
		}},
		{"cooldownAssets", "0xcdac52ed00000000000000000000000000000000000000000000000000000000000003e8", func(w *StakedVaultWriter) (core.Transaction, error) {
			return w.CooldownAssets(t.Context(), bind.NewTransactOptions(key, tmpl), NewCooldownAssetsRequest(susde, big.NewInt(1000)))
		}},
		{"cooldownShares", "0x9343d9e100000000000000000000000000000000000000000000000000000000000003e8", func(w *StakedVaultWriter) (core.Transaction, error) {
			return w.CooldownShares(t.Context(), bind.NewTransactOptions(key, tmpl), NewCooldownSharesRequest(susde, big.NewInt(1000)))
		}},
		{"unstake", "0xf2888dbb000000000000000000000000000000000000000000000000000000000000dead", func(w *StakedVaultWriter) (core.Transaction, error) {
			return w.Unstake(t.Context(), bind.NewTransactOptions(key, tmpl), NewUnstakeRequest(susde, user))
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

			signed, err := tc.send(NewStakedVaultWriter(c))
			require.NoError(t, err)
			require.Equal(t, uint64(4), signed.AddressNonce())

			decoded, err := core.DecodeTransaction(raw)
			require.NoError(t, err)
			dyn, ok := decoded.(*core.DynamicFeeTx)
			require.True(t, ok)
			require.True(t, dyn.To.Equal(susde))
			require.Equal(t, "0", dyn.Value.String())
			require.Equal(t, tc.data, encoding.Hex.EncodePrefixed(dyn.Data))
		})
	}
}

func TestStakedVaultWritesRejectWithoutRPC(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0x11d0))
	require.NoError(t, err)
	susde := types.MustNewAddressFromHex("0x9D39A5DE30e57443BfF2A8307A4256c8797A3497")
	user := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	withValue := bind.NewTransactOptions(key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)).WithValue(big.NewInt(1))
	w := NewStakedVaultWriter(mocks.NewClient(t))
	ctx := t.Context()

	for name, send := range map[string]func(opts *bind.TransactOptions) (core.Transaction, error){
		"deposit": func(opts *bind.TransactOptions) (core.Transaction, error) {
			return w.Deposit(ctx, opts, erc4626.NewDepositRequest(susde, big.NewInt(1), user))
		},
		"mint": func(opts *bind.TransactOptions) (core.Transaction, error) {
			return w.Mint(ctx, opts, erc4626.NewMintRequest(susde, big.NewInt(1), user))
		},
		"withdraw": func(opts *bind.TransactOptions) (core.Transaction, error) {
			return w.Withdraw(ctx, opts, erc4626.NewWithdrawRequest(susde, big.NewInt(1), user, user))
		},
		"redeem": func(opts *bind.TransactOptions) (core.Transaction, error) {
			return w.Redeem(ctx, opts, erc4626.NewRedeemRequest(susde, big.NewInt(1), user, user))
		},
		"cooldownAssets": func(opts *bind.TransactOptions) (core.Transaction, error) {
			return w.CooldownAssets(ctx, opts, NewCooldownAssetsRequest(susde, big.NewInt(1)))
		},
		"cooldownShares": func(opts *bind.TransactOptions) (core.Transaction, error) {
			return w.CooldownShares(ctx, opts, NewCooldownSharesRequest(susde, big.NewInt(1)))
		},
		"unstake": func(opts *bind.TransactOptions) (core.Transaction, error) {
			return w.Unstake(ctx, opts, NewUnstakeRequest(susde, user))
		},
	} {
		signed, err := send(withValue)
		require.Nil(t, signed, name)
		require.ErrorIs(t, err, bind.ErrInvalidRequest, name)
		require.EqualError(t, err, "ethena: "+name+": invalid request: value 1 sent to a nonpayable function", name)

		signed, err = send(nil)
		require.Nil(t, signed, name)
		require.ErrorIs(t, err, bind.ErrInvalidOptions, name)
	}

	for name, send := range map[string]func() (core.Transaction, error){
		"cooldownAssets": func() (core.Transaction, error) {
			return w.CooldownAssets(ctx, nil, NewCooldownAssetsRequest(types.ZeroAddress(), big.NewInt(1)))
		},
		"cooldownShares": func() (core.Transaction, error) {
			return w.CooldownShares(ctx, nil, NewCooldownSharesRequest(susde, nil))
		},
		"unstake": func() (core.Transaction, error) { return w.Unstake(ctx, nil, NewUnstakeRequest(susde, nil)) },
		"deposit": func() (core.Transaction, error) { return w.Deposit(ctx, nil, &erc4626.DepositRequest{}) },
	} {
		signed, err := send()
		require.Nil(t, signed, name)
		require.ErrorIs(t, err, bind.ErrInvalidRequest, name)
		require.ErrorContains(t, err, "ethena: "+name+": invalid request: ", name)
	}
}

func TestStakedVaultWritesMapEstimateRevert(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0x11d0))
	require.NoError(t, err)
	susde := types.MustNewAddressFromHex("0x9D39A5DE30e57443BfF2A8307A4256c8797A3497")
	user := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(1)).
		WithNonce(5).
		WithGasFeeCap(big.NewInt(2_000_000_000)).
		WithGasTipCap(big.NewInt(100_000_000))

	for _, tc := range []struct {
		data string
		want error
		send func(w *StakedVaultWriter) (core.Transaction, error)
	}{
		{"0xf50a3b52", ErrOperationNotAllowed, func(w *StakedVaultWriter) (core.Transaction, error) {
			return w.Redeem(t.Context(), bind.NewTransactOptions(key, tmpl), erc4626.NewRedeemRequest(susde, big.NewInt(1), user, user))
		}},
		{"0xf50a3b52", ErrOperationNotAllowed, func(w *StakedVaultWriter) (core.Transaction, error) {
			return w.CooldownShares(t.Context(), bind.NewTransactOptions(key, tmpl), NewCooldownSharesRequest(susde, big.NewInt(1)))
		}},
		{"0x2c5211c6", ErrInvalidAmount, func(w *StakedVaultWriter) (core.Transaction, error) {
			return w.Deposit(t.Context(), bind.NewTransactOptions(key, tmpl), erc4626.NewDepositRequest(susde, big.NewInt(0), user))
		}},
		{"0xe8ebb09a", ErrInvalidCooldown, func(w *StakedVaultWriter) (core.Transaction, error) {
			return w.Unstake(t.Context(), bind.NewTransactOptions(key, tmpl), NewUnstakeRequest(susde, user))
		}},
	} {
		revert := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"` + tc.data + `"`)}
		c := mocks.NewClient(t)
		c.EXPECT().Batch(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, elems rpc.Elements) error {
			require.Equal(t, rpc.MethodETHEstimateGas, elems.GetMethod(0))
			return fmt.Errorf("rpc: %s: %w", rpc.MethodETHEstimateGas, revert)
		}).Once()

		signed, err := tc.send(NewStakedVaultWriter(c))
		require.Nil(t, signed, tc.data)
		require.ErrorIs(t, err, tc.want, tc.data)
		require.ErrorIs(t, err, revert, tc.data)
	}
}

func TestStakedVaultWritesReturnSignedTxOnBroadcastFailure(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0x11d0))
	require.NoError(t, err)
	susde := types.MustNewAddressFromHex("0x9D39A5DE30e57443BfF2A8307A4256c8797A3497")
	user := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(1)).
		WithNonce(9).
		WithGasLimit(120_000).
		WithGasFeeCap(big.NewInt(2_000_000_000)).
		WithGasTipCap(big.NewInt(100_000_000))

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{Code: -32000, Message: "insufficient funds for gas * price + value"}).Twice()

	signed, err := NewStakedVaultWriter(c).Deposit(t.Context(), bind.NewTransactOptions(key, tmpl), erc4626.NewDepositRequest(susde, big.NewInt(1), user))
	require.ErrorContains(t, err, "ethena: deposit: ")
	require.ErrorContains(t, err, "insufficient funds")
	require.NotErrorIs(t, err, ErrUnknown)
	require.NotNil(t, signed)
	require.Equal(t, uint64(9), signed.AddressNonce())
}

func TestStakedUSDePromotesERC4626AndPermit(t *testing.T) {
	susde := types.MustNewAddressFromHex("0x9D39A5DE30e57443BfF2A8307A4256c8797A3497")
	owner := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	word, err := abi.Pack(abi.NewTypes(abi.Uint256), big.NewInt(42))
	require.NoError(t, err)

	c := mocks.NewClient(t)
	for _, calldata := range []string{
		"0x70a08231000000000000000000000000000000000000000000000000000000000000dead",
		"0x4cdad506000000000000000000000000000000000000000000000000000000000000002a",
		"0x7ecebe00000000000000000000000000000000000000000000000000000000000000dead",
	} {
		c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
			call := e.Params.([]any)[0].(*rpc.CallArgs)
			require.Equal(t, susde.String(), call.To)
			require.Equal(t, calldata, call.Data)
			*e.Result.(*string) = encoding.Hex.EncodePrefixed(word)
			return nil
		}).Once()
	}
	s := NewStakedUSDe(c)

	balance, err := s.BalanceOf(t.Context(), nil, erc20.NewBalanceOfRequest(susde, owner))
	require.NoError(t, err)
	require.Equal(t, "42", balance.String())
	assets, err := s.PreviewRedeem(t.Context(), nil, erc4626.NewPreviewRedeemRequest(susde, big.NewInt(42)))
	require.NoError(t, err)
	require.Equal(t, "42", assets.String())
	nonce, err := s.Nonces(t.Context(), nil, erc2612.NewNoncesRequest(susde, owner))
	require.NoError(t, err)
	require.Equal(t, "42", nonce.String())

	_, err = s.CallDeposit(t.Context(), nil, erc4626.NewDepositRequest(susde, big.NewInt(1), owner))
	require.EqualError(t, err, "ethena: callDeposit: invalid request: opts.From is unset, and the vault would pull the asset from the zero address")
}
