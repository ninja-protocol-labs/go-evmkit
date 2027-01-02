package staking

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
	staking := types.MustNewAddressFromHex("0x0000000000000000000000000000000000001000")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	epoch, err := abi.Pack(abi.NewTypes(abi.Uint64, abi.Bool), uint64(2724), false)
	require.NoError(t, err)
	delegator, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint64, abi.Uint64), big.NewInt(1_000), big.NewInt(2), big.NewInt(3), big.NewInt(4), big.NewInt(5), uint64(2725), uint64(2726))
	require.NoError(t, err)
	withdrawal, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint256, abi.Uint64), big.NewInt(500), big.NewInt(2), uint64(2725))
	require.NoError(t, err)
	set, err := abi.Pack(abi.NewTypes(abi.Bool, abi.Uint32, abi.Slice(abi.Uint64)), true, uint32(0), []uint64{1, 9})
	require.NoError(t, err)
	delegations, err := abi.Pack(abi.NewTypes(abi.Bool, abi.Uint64, abi.Slice(abi.Uint64)), true, uint64(0), []uint64{9})
	require.NoError(t, err)

	var calls []string
	results := []string{
		encoding.Hex.EncodePrefixed(epoch),
		encoding.Hex.EncodePrefixed(delegator),
		encoding.Hex.EncodePrefixed(withdrawal),
		encoding.Hex.EncodePrefixed(set),
		encoding.Hex.EncodePrefixed(delegations),
	}
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		require.Equal(t, rpc.MethodETHCall, e.Method)
		params, ok := e.Params.([]any)
		require.True(t, ok)
		call, ok := params[0].(*rpc.CallArgs)
		require.True(t, ok)
		require.Equal(t, staking.String(), call.To)
		require.Empty(t, call.Value)
		require.Equal(t, "latest", params[1])
		calls = append(calls, call.Data)
		*e.Result.(*string) = results[len(calls)-1]
		return nil
	}).Times(5)
	s := NewStaking(c)

	gotEpoch, err := s.Epoch(t.Context(), nil, NewStakingRequest(staking))
	require.NoError(t, err)
	require.Equal(t, NewEpoch(2724, false), gotEpoch)
	gotDelegator, err := s.Delegator(t.Context(), nil, NewDelegatorRequest(staking, 1, user))
	require.NoError(t, err)
	require.Equal(t, NewDelegator(big.NewInt(1_000), big.NewInt(2), big.NewInt(3), big.NewInt(4), big.NewInt(5), 2725, 2726), gotDelegator)
	gotWithdrawal, err := s.Withdrawal(t.Context(), nil, NewWithdrawalIDRequest(staking, 1, user, 3))
	require.NoError(t, err)
	require.Equal(t, NewWithdrawal(big.NewInt(500), big.NewInt(2), 2725), gotWithdrawal)
	gotSet, err := s.SnapshotValidatorSet(t.Context(), nil, NewValidatorSetRequest(staking, 100))
	require.NoError(t, err)
	require.Equal(t, NewValidatorSetPage(true, 0, []uint64{1, 9}), gotSet)
	gotDelegations, err := s.Delegations(t.Context(), nil, NewDelegationsRequest(staking, user, 5))
	require.NoError(t, err)
	require.Equal(t, NewDelegationsPage(true, 0, []uint64{9}), gotDelegations)
	require.Equal(t, []string{
		"0x757991a8",
		"0x573c1ce00000000000000000000000000000000000000000000000000000000000000001000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d52",
		"0x56fa20450000000000000000000000000000000000000000000000000000000000000001000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d520000000000000000000000000000000000000000000000000000000000000003",
		"0xde66a3680000000000000000000000000000000000000000000000000000000000000064",
		"0x4fd66050000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d520000000000000000000000000000000000000000000000000000000000000005",
	}, calls)
}

func TestCallDelegateSendsTheAmount(t *testing.T) {
	staking := types.MustNewAddressFromHex("0x0000000000000000000000000000000000001000")
	sender := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	req := NewDelegateRequest(staking, 7, big.NewInt(1_000_000_000_000_000_000))
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		call, ok := e.Params.([]any)[0].(*rpc.CallArgs)
		require.True(t, ok)
		require.Equal(t, sender.String(), call.From)
		require.Equal(t, "0x84994fec0000000000000000000000000000000000000000000000000000000000000007", call.Data)
		require.Equal(t, "0xde0b6b3a7640000", call.Value)
		*e.Result.(*string) = "0x0000000000000000000000000000000000000000000000000000000000000001"
		return nil
	}).Once()

	require.NoError(t, NewStaking(c).CallDelegate(t.Context(), bind.NewCallOptions().WithFrom(sender), req))

	err := NewStaking(mocks.NewClient(t)).CallDelegate(t.Context(), nil, req)
	require.EqualError(t, err, "staking: callDelegate: invalid request: opts.From is unset, and the staking precompile acts for msg.sender")
	err = NewStaking(mocks.NewClient(t)).CallDelegate(t.Context(), bind.NewCallOptions().WithFrom(sender).WithValue(big.NewInt(1)), req)
	require.ErrorIs(t, err, bind.ErrInvalidOptions)
	require.ErrorContains(t, err, "value must be nil, the request amount is sent")
	err = NewStaking(mocks.NewClient(t)).CallClaimRewards(t.Context(), bind.NewCallOptions().WithFrom(sender).WithValue(big.NewInt(1)), NewValidatorRequest(staking, 7))
	require.EqualError(t, err, "staking: callClaimRewards: invalid request: value 1 sent to a nonpayable function")
}

func TestWritesSignCalldata(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0x5afe))
	require.NoError(t, err)
	sender := core.PubkeyToAddress(key.PublicKey())
	staking := types.MustNewAddressFromHex("0x0000000000000000000000000000000000001000")
	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(143)).
		WithNonce(4).
		WithGasLimit(300_000).
		WithGasFeeCap(big.NewInt(110_000_000_000)).
		WithGasTipCap(big.NewInt(1_000_000_000))

	for _, tc := range []struct {
		name  string
		send  func(s *Staking) (core.Transaction, error)
		data  string
		value string
	}{
		{"delegate", func(s *Staking) (core.Transaction, error) {
			return s.Delegate(t.Context(), bind.NewTransactOptions(key, tmpl), NewDelegateRequest(staking, 7, big.NewInt(1_000_000_000_000_000_000)))
		}, "0x84994fec0000000000000000000000000000000000000000000000000000000000000007", "1000000000000000000"},
		{"undelegate", func(s *Staking) (core.Transaction, error) {
			return s.Undelegate(t.Context(), bind.NewTransactOptions(key, tmpl), NewUndelegateRequest(staking, 7, big.NewInt(1_000_000_000_000_000_000), 2))
		}, "0x5cf4151400000000000000000000000000000000000000000000000000000000000000070000000000000000000000000000000000000000000000000de0b6b3a76400000000000000000000000000000000000000000000000000000000000000000002", "0"},
		{"compound", func(s *Staking) (core.Transaction, error) {
			return s.Compound(t.Context(), bind.NewTransactOptions(key, tmpl), NewValidatorRequest(staking, 7))
		}, "0xb34fea670000000000000000000000000000000000000000000000000000000000000007", "0"},
		{"withdraw", func(s *Staking) (core.Transaction, error) {
			return s.Withdraw(t.Context(), bind.NewTransactOptions(key, tmpl), NewWithdrawRequest(staking, 7, 2))
		}, "0xaed2ee7300000000000000000000000000000000000000000000000000000000000000070000000000000000000000000000000000000000000000000000000000000002", "0"},
		{"claimRewards", func(s *Staking) (core.Transaction, error) {
			return s.ClaimRewards(t.Context(), bind.NewTransactOptions(key, tmpl), NewValidatorRequest(staking, 7))
		}, "0xa76e2ca50000000000000000000000000000000000000000000000000000000000000007", "0"},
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

			signed, err := tc.send(NewStaking(c))
			require.NoError(t, err)
			require.Equal(t, uint64(4), signed.AddressNonce())
			decoded, err := core.DecodeTransaction(raw)
			require.NoError(t, err)
			dyn, ok := decoded.(*core.DynamicFeeTx)
			require.True(t, ok)
			require.True(t, dyn.To.Equal(staking))
			require.Equal(t, tc.value, dyn.Value.String())
			require.Equal(t, tc.data, encoding.Hex.EncodePrefixed(dyn.Data))
			from, err := decoded.Sender()
			require.NoError(t, err)
			require.True(t, from.Equal(sender))
		})
	}

	signed, err := NewStaking(mocks.NewClient(t)).Delegate(t.Context(), nil, NewDelegateRequest(staking, 7, big.NewInt(1)))
	require.Nil(t, signed)
	require.EqualError(t, err, "staking: delegate: invalid options: options are nil")
	signed, err = NewStaking(mocks.NewClient(t)).Delegate(t.Context(), bind.NewTransactOptions(key, tmpl).WithValue(big.NewInt(1)), NewDelegateRequest(staking, 7, big.NewInt(1)))
	require.Nil(t, signed)
	require.ErrorContains(t, err, "value must be nil, the request amount is sent")
	signed, err = NewStaking(mocks.NewClient(t)).Withdraw(t.Context(), bind.NewTransactOptions(key, tmpl).WithValue(big.NewInt(1)), NewWithdrawRequest(staking, 7, 0))
	require.Nil(t, signed)
	require.EqualError(t, err, "staking: withdraw: invalid request: value 1 sent to a nonpayable function")
}

func TestRequestsRejectedWithoutRPC(t *testing.T) {
	staking := types.MustNewAddressFromHex("0x0000000000000000000000000000000000001000")
	c := mocks.NewClient(t)

	_, err := NewStaking(c).Epoch(t.Context(), nil, nil)
	require.EqualError(t, err, "staking: epoch: invalid request: request is nil")
	_, err = NewStaking(c).Delegators(t.Context(), nil, NewDelegatorsRequest(staking, 1, nil))
	require.EqualError(t, err, "staking: delegators: invalid request: startDelegator is nil")
	signed, err := NewStaking(c).Undelegate(t.Context(), nil, NewUndelegateRequest(staking, 1, nil, 0))
	require.Nil(t, signed)
	require.EqualError(t, err, "staking: undelegate: invalid request: amount is nil")
}

func TestCallsAndWritesMapReverts(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0x5afe))
	require.NoError(t, err)
	sender := core.PubkeyToAddress(key.PublicKey())
	staking := types.MustNewAddressFromHex("0x0000000000000000000000000000000000001000")
	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(143)).
		WithNonce(5).
		WithGasFeeCap(big.NewInt(110_000_000_000)).
		WithGasTipCap(big.NewInt(1_000_000_000))
	notReady := &rpc.ResponseError{Code: 3, Message: "execution reverted: withdrawal not ready", Data: jsontext.Value(`"0x` + encoding.Hex.Encode([]byte("withdrawal not ready")) + `"`)}
	short := &rpc.ResponseError{Code: 3, Message: "execution reverted: insufficient stake", Data: jsontext.Value(`"0x` + encoding.Hex.Encode([]byte("insufficient stake")) + `"`)}

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(fmt.Errorf("bind: call: %w", notReady)).Once()
	err = NewStaking(c).CallWithdraw(t.Context(), bind.NewCallOptions().WithFrom(sender), NewWithdrawRequest(staking, 1, 0))
	require.ErrorIs(t, err, ErrWithdrawalNotReady)
	require.ErrorIs(t, err, notReady)

	c = mocks.NewClient(t)
	c.EXPECT().Batch(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, elems rpc.Elements) error {
		require.Equal(t, rpc.MethodETHEstimateGas, elems.GetMethod(0))
		return fmt.Errorf("rpc: %s: %w", rpc.MethodETHEstimateGas, short)
	}).Once()
	signed, err := NewStaking(c).Undelegate(t.Context(), bind.NewTransactOptions(key, tmpl), NewUndelegateRequest(staking, 1, big.NewInt(1), 0))
	require.Nil(t, signed)
	require.ErrorIs(t, err, ErrInsufficientStake)
	require.ErrorIs(t, err, short)

	c = mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		*e.Result.(*string) = "0x01"
		return nil
	}).Once()
	_, err = NewStaking(c).Validator(t.Context(), nil, NewValidatorRequest(staking, 1))
	require.ErrorContains(t, err, "staking: validator: staking: decodeValidator: ")
}
