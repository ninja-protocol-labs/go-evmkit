package kinetiq

import (
	"context"
	"encoding/json/jsontext"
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

func TestReadsSendCallAndDecode(t *testing.T) {
	manager := types.MustNewAddressFromHex("0x393D0B87Ed38fc779FD9611144aE649BA6082109")
	accountant := types.MustNewAddressFromHex("0x9209648Ec9D448EF57116B73A2f081835643dc7A")
	pool := types.MustNewAddressFromHex("0x665b67793594fc5C251a3C95cbEb4B6245Cd2123")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")

	for _, tc := range []struct {
		name     string
		to       *types.Address
		calldata string
		call     func(c rpc.Client) (*big.Int, error)
	}{
		{"minStakeAmount", manager, "0xf1887684", func(c rpc.Client) (*big.Int, error) {
			return NewStakingManager(c).MinStakeAmount(t.Context(), nil, NewStakingManagerRequest(manager))
		}},
		{"nextWithdrawalId", manager, "0xe3dba480000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d52", func(c rpc.Client) (*big.Int, error) {
			return NewStakingManager(c).NextWithdrawalID(t.Context(), nil, NewUserRequest(manager, user))
		}},
		{"HYPEToKHYPE", accountant, "0xbb7878440000000000000000000000000000000000000000000000004563918244f40000", func(c rpc.Client) (*big.Int, error) {
			return NewStakingAccountant(c).HYPEToKHYPE(t.Context(), nil, NewAmountRequest(accountant, big.NewInt(5_000_000_000_000_000_000)))
		}},
		{"totalRewards", accountant, "0x0e15561a", func(c rpc.Client) (*big.Int, error) {
			return NewStakingAccountant(c).TotalRewards(t.Context(), nil, NewStakingAccountantRequest(accountant))
		}},
		{"instantUnstakeFeeRate", pool, "0x442f1871", func(c rpc.Client) (*big.Int, error) {
			return NewInstantUnstakePool(c).InstantUnstakeFeeRate(t.Context(), nil, NewInstantUnstakePoolRequest(pool))
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				require.Equal(t, rpc.MethodETHCall, e.Method)
				params, ok := e.Params.([]any)
				require.True(t, ok)
				call, ok := params[0].(*rpc.CallArgs)
				require.True(t, ok)
				require.Equal(t, tc.to.String(), call.To)
				require.Equal(t, tc.calldata, call.Data)
				require.Empty(t, call.Value)
				require.Equal(t, "latest", params[1])
				*e.Result.(*string) = "0x00000000000000000000000000000000000000000000000000000000000004d2"
				return nil
			}).Once()

			got, err := tc.call(c)
			require.NoError(t, err)
			require.Equal(t, "1234", got.String())
		})
	}
}

func TestStructReadsSendCallAndDecode(t *testing.T) {
	manager := types.MustNewAddressFromHex("0x393D0B87Ed38fc779FD9611144aE649BA6082109")
	pool := types.MustNewAddressFromHex("0x665b67793594fc5C251a3C95cbEb4B6245Cd2123")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	request, err := abi.Pack(abi.NewTypes(abi.Tuple(abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256)), []any{big.NewInt(5), big.NewInt(4), big.NewInt(1), big.NewInt(2), big.NewInt(1_767_000_000)})
	require.NoError(t, err)
	preview, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint256, abi.Uint256, abi.Bool), big.NewInt(9), big.NewInt(3), big.NewInt(10), true)
	require.NoError(t, err)
	var calls []string
	results := []string{encoding.Hex.EncodePrefixed(request), encoding.Hex.EncodePrefixed(preview)}
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		call, ok := e.Params.([]any)[0].(*rpc.CallArgs)
		require.True(t, ok)
		calls = append(calls, call.To+" "+call.Data)
		*e.Result.(*string) = results[len(calls)-1]
		return nil
	}).Times(2)

	withdrawal, err := NewStakingManager(c).WithdrawalRequest(t.Context(), nil, NewWithdrawalIDRequest(manager, user, big.NewInt(2)))
	require.NoError(t, err)
	require.Equal(t, NewWithdrawalRequest(big.NewInt(5), big.NewInt(4), big.NewInt(1), big.NewInt(2), big.NewInt(1_767_000_000)), withdrawal)
	quote, err := NewInstantUnstakePool(c).PreviewInstantUnstake(t.Context(), nil, NewAmountRequest(pool, big.NewInt(5_000_000_000_000_000_000)))
	require.NoError(t, err)
	require.Equal(t, NewInstantUnstakePreview(big.NewInt(9), big.NewInt(3), big.NewInt(10), true), quote)
	require.Equal(t, []string{
		manager.String() + " 0x4e5a2328000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d520000000000000000000000000000000000000000000000000000000000000002",
		pool.String() + " 0xc12d8f680000000000000000000000000000000000000000000000004563918244f40000",
	}, calls)
}

func TestCallStakeSendsTheAmount(t *testing.T) {
	manager := types.MustNewAddressFromHex("0x393D0B87Ed38fc779FD9611144aE649BA6082109")
	sender := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	req := NewStakeRequest(manager, big.NewInt(5_000_000_000_000_000_000))
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		call, ok := e.Params.([]any)[0].(*rpc.CallArgs)
		require.True(t, ok)
		require.Equal(t, sender.String(), call.From)
		require.Equal(t, "0x3a4b66f1", call.Data)
		require.Equal(t, "0x4563918244f40000", call.Value)
		*e.Result.(*string) = "0x"
		return nil
	}).Once()

	require.NoError(t, NewStakingManager(c).CallStake(t.Context(), bind.NewCallOptions().WithFrom(sender), req))
	require.EqualError(t, NewStakingManager(mocks.NewClient(t)).CallStake(t.Context(), nil, req), "kinetiq: callStake: invalid request: opts.From is unset, and StakingManager acts for msg.sender")
	err := NewStakingManager(mocks.NewClient(t)).CallStake(t.Context(), bind.NewCallOptions().WithFrom(sender).WithValue(big.NewInt(1)), req)
	require.ErrorIs(t, err, bind.ErrInvalidOptions)
	require.ErrorContains(t, err, "value must be nil, the request amount is sent")
	err = NewStakingManager(mocks.NewClient(t)).CallQueueWithdrawal(t.Context(), bind.NewCallOptions().WithFrom(sender).WithValue(big.NewInt(1)), NewQueueWithdrawalRequest(manager, big.NewInt(1)))
	require.EqualError(t, err, "kinetiq: callQueueWithdrawal: invalid request: value 1 sent to a nonpayable function")
}

func TestWritesSignCalldata(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0x5afe))
	require.NoError(t, err)
	sender := core.PubkeyToAddress(key.PublicKey())
	manager := types.MustNewAddressFromHex("0x393D0B87Ed38fc779FD9611144aE649BA6082109")
	validator := types.MustNewAddressFromHex("0x4b797A93DfC3D18Cf98B7322a2b142FA8007508f")
	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(999)).
		WithNonce(4).
		WithGasLimit(300_000).
		WithGasFeeCap(big.NewInt(1_000_000_000)).
		WithGasTipCap(big.NewInt(100_000_000))

	for _, tc := range []struct {
		name  string
		send  func(w *StakingManager) (core.Transaction, error)
		data  string
		value string
	}{
		{"stake", func(w *StakingManager) (core.Transaction, error) {
			return w.Stake(t.Context(), bind.NewTransactOptions(key, tmpl), NewStakeRequest(manager, big.NewInt(5_000_000_000_000_000_000)))
		}, "0x3a4b66f1", "5000000000000000000"},
		{"stake(address)", func(w *StakingManager) (core.Transaction, error) {
			return w.StakeToValidator(t.Context(), bind.NewTransactOptions(key, tmpl), NewStakeToValidatorRequest(manager, validator, big.NewInt(5_000_000_000_000_000_000)))
		}, "0x264762040000000000000000000000004b797a93dfc3d18cf98b7322a2b142fa8007508f", "5000000000000000000"},
		{"queueWithdrawal", func(w *StakingManager) (core.Transaction, error) {
			return w.QueueWithdrawal(t.Context(), bind.NewTransactOptions(key, tmpl), NewQueueWithdrawalRequest(manager, big.NewInt(7)))
		}, "0x6b174f350000000000000000000000000000000000000000000000000000000000000007", "0"},
		{"confirmWithdrawal", func(w *StakingManager) (core.Transaction, error) {
			return w.ConfirmWithdrawal(t.Context(), bind.NewTransactOptions(key, tmpl), NewConfirmWithdrawalRequest(manager, big.NewInt(3)))
		}, "0xf3b386900000000000000000000000000000000000000000000000000000000000000003", "0"},
		{"batchConfirmWithdrawals", func(w *StakingManager) (core.Transaction, error) {
			return w.BatchConfirmWithdrawals(t.Context(), bind.NewTransactOptions(key, tmpl), NewBatchConfirmWithdrawalsRequest(manager, []*big.Int{big.NewInt(1), big.NewInt(2)}))
		}, "0x0e6d45ce0000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000010000000000000000000000000000000000000000000000000000000000000002", "0"},
		{"instantUnstake", func(w *StakingManager) (core.Transaction, error) {
			return w.InstantUnstake(t.Context(), bind.NewTransactOptions(key, tmpl), NewInstantUnstakeRequest(manager, big.NewInt(7), big.NewInt(6)))
		}, "0xbd0461aa00000000000000000000000000000000000000000000000000000000000000070000000000000000000000000000000000000000000000000000000000000006", "0"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var raw []byte
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				require.Equal(t, rpc.MethodETHSendRawTransaction, e.Method)
				var err error
				raw, err = encoding.Hex.Decode(e.Params.([]any)[0].(string))
				require.NoError(t, err)
				*e.Result.(*string) = core.Keccak256(raw).String()
				return nil
			}).Once()

			signed, err := tc.send(NewStakingManager(c))
			require.NoError(t, err)
			require.Equal(t, uint64(4), signed.AddressNonce())
			decoded, err := core.DecodeTransaction(raw)
			require.NoError(t, err)
			dyn, ok := decoded.(*core.DynamicFeeTx)
			require.True(t, ok)
			require.True(t, dyn.To.Equal(manager))
			require.Equal(t, tc.value, dyn.Value.String())
			require.Equal(t, tc.data, encoding.Hex.EncodePrefixed(dyn.Data))
			from, err := decoded.Sender()
			require.NoError(t, err)
			require.True(t, from.Equal(sender))
		})
	}

	signed, err := NewStakingManager(mocks.NewClient(t)).Stake(t.Context(), nil, NewStakeRequest(manager, big.NewInt(1)))
	require.Nil(t, signed)
	require.EqualError(t, err, "kinetiq: stake: invalid options: options are nil")
	signed, err = NewStakingManager(mocks.NewClient(t)).StakeToValidator(t.Context(), bind.NewTransactOptions(key, tmpl).WithValue(big.NewInt(1)), NewStakeToValidatorRequest(manager, validator, big.NewInt(1)))
	require.Nil(t, signed)
	require.ErrorContains(t, err, "value must be nil, the request amount is sent")
	signed, err = NewStakingManager(mocks.NewClient(t)).InstantUnstake(t.Context(), bind.NewTransactOptions(key, tmpl).WithValue(big.NewInt(1)), NewInstantUnstakeRequest(manager, big.NewInt(1), big.NewInt(0)))
	require.Nil(t, signed)
	require.EqualError(t, err, "kinetiq: instantUnstake: invalid request: value 1 sent to a nonpayable function")
}

func TestRequestsRejectedWithoutRPC(t *testing.T) {
	manager := types.MustNewAddressFromHex("0x393D0B87Ed38fc779FD9611144aE649BA6082109")
	c := mocks.NewClient(t)

	_, err := NewStakingManager(c).TotalStaked(t.Context(), nil, nil)
	require.EqualError(t, err, "kinetiq: totalStaked: invalid request: request is nil")
	_, err = NewStakingManager(c).WithdrawalRequest(t.Context(), nil, NewWithdrawalIDRequest(manager, nil, big.NewInt(0)))
	require.EqualError(t, err, "kinetiq: withdrawalRequest: invalid request: user is nil")
	_, err = NewStakingAccountant(c).KHYPEToHYPE(t.Context(), nil, NewAmountRequest(manager, nil))
	require.EqualError(t, err, "kinetiq: kHYPEToHYPE: invalid request: amount is nil")
	signed, err := NewStakingManager(c).BatchConfirmWithdrawals(t.Context(), nil, NewBatchConfirmWithdrawalsRequest(manager, nil))
	require.Nil(t, signed)
	require.EqualError(t, err, "kinetiq: batchConfirmWithdrawals: invalid request: withdrawalIDs is empty")
}

func TestCallsAndWritesMapReverts(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0x5afe))
	require.NoError(t, err)
	sender := core.PubkeyToAddress(key.PublicKey())
	manager := types.MustNewAddressFromHex("0x393D0B87Ed38fc779FD9611144aE649BA6082109")
	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(999)).
		WithNonce(5).
		WithGasFeeCap(big.NewInt(1_000_000_000)).
		WithGasTipCap(big.NewInt(100_000_000))
	below := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x860b82a9"`)}
	early := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0xc945242d"`)}

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(fmt.Errorf("bind: call: %w", below)).Once()
	err = NewStakingManager(c).CallStake(t.Context(), bind.NewCallOptions().WithFrom(sender), NewStakeRequest(manager, big.NewInt(1)))
	require.ErrorIs(t, err, ErrBelowMinimum)
	require.ErrorIs(t, err, below)

	c = mocks.NewClient(t)
	c.EXPECT().Batch(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, elems rpc.Elements) error {
		require.Equal(t, rpc.MethodETHEstimateGas, elems.GetMethod(0))
		return fmt.Errorf("rpc: %s: %w", rpc.MethodETHEstimateGas, early)
	}).Once()
	signed, err := NewStakingManager(c).ConfirmWithdrawal(t.Context(), bind.NewTransactOptions(key, tmpl), NewConfirmWithdrawalRequest(manager, big.NewInt(0)))
	require.Nil(t, signed)
	require.ErrorIs(t, err, ErrInvalidWithdrawal)
	require.ErrorIs(t, err, early)

	c = mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		*e.Result.(*string) = "0x01"
		return nil
	}).Once()
	_, err = NewStakingManager(c).WithdrawalRequest(t.Context(), nil, NewWithdrawalIDRequest(manager, sender, big.NewInt(0)))
	require.ErrorContains(t, err, "kinetiq: withdrawalRequest: kinetiq: decodeWithdrawalRequest: ")
}
