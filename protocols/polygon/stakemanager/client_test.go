package stakemanager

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
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestUintReadsSendCallAndDecode(t *testing.T) {
	sm := types.MustNewAddressFromHex("0x5e3Ef299fDDf15eAa0432E6e66473ace8c13D908")
	vs := types.MustNewAddressFromHex("0x13239ae75da684c73C23712B7Da385D130D3EAa1")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")

	for _, tc := range []struct {
		name     string
		to       *types.Address
		calldata string
		call     func(c rpc.Client) (*big.Int, error)
	}{
		{"epoch", sm, "0x900cf0cf", func(c rpc.Client) (*big.Int, error) {
			return NewStakeManager(c).Epoch(t.Context(), nil, NewStakeManagerRequest(sm))
		}},
		{"withdrawalDelay", sm, "0xa7ab6961", func(c rpc.Client) (*big.Int, error) {
			return NewStakeManager(c).WithdrawalDelay(t.Context(), nil, NewStakeManagerRequest(sm))
		}},
		{"delegatedAmount", sm, "0x7f4b43230000000000000000000000000000000000000000000000000000000000000007", func(c rpc.Client) (*big.Int, error) {
			return NewStakeManager(c).DelegatedAmount(t.Context(), nil, NewValidatorIDRequest(sm, big.NewInt(7)))
		}},
		{"getValidatorId", sm, "0x174e6832000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d52", func(c rpc.Client) (*big.Int, error) {
			return NewStakeManager(c).ValidatorIDOf(t.Context(), nil, NewValidatorOwnerRequest(sm, user))
		}},
		{"exchangeRate", vs, "0x3ba0b9a9", func(c rpc.Client) (*big.Int, error) {
			return NewValidatorShare(c).ExchangeRate(t.Context(), nil, NewValidatorShareRequest(vs))
		}},
		{"getLiquidRewards", vs, "0x676e5550000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d52", func(c rpc.Client) (*big.Int, error) {
			return NewValidatorShare(c).LiquidRewards(t.Context(), nil, NewDelegatorRequest(vs, user))
		}},
		{"unbondNonces", vs, "0x3046c204000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d52", func(c rpc.Client) (*big.Int, error) {
			return NewValidatorShare(c).UnbondNonce(t.Context(), nil, NewDelegatorRequest(vs, user))
		}},
		{"balanceOf", vs, "0x70a08231000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d52", func(c rpc.Client) (*big.Int, error) {
			return NewValidatorShare(c).BalanceOf(t.Context(), nil, erc20.NewBalanceOfRequest(vs, user))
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
	sm := types.MustNewAddressFromHex("0x5e3Ef299fDDf15eAa0432E6e66473ace8c13D908")
	vs := types.MustNewAddressFromHex("0x13239ae75da684c73C23712B7Da385D130D3EAa1")
	signer := types.MustNewAddressFromHex("0x773760b0708a5Cc369c346993a0c225D8e4043B1")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	validator, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256, abi.Address, abi.Address, abi.Uint8, abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256),
		big.NewInt(1), big.NewInt(2), big.NewInt(3), big.NewInt(0), big.NewInt(0), signer, vs, uint8(1), big.NewInt(5), big.NewInt(6), big.NewInt(7), big.NewInt(8), big.NewInt(9))
	require.NoError(t, err)
	pair, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint256), big.NewInt(40), big.NewInt(100))
	require.NoError(t, err)
	var calls []string
	results := []string{encoding.Hex.EncodePrefixed(validator), encoding.Hex.EncodePrefixed(pair), encoding.Hex.EncodePrefixed(pair), "0x0000000000000000000000000000000000000000000000000000000000000012"}
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		call, ok := e.Params.([]any)[0].(*rpc.CallArgs)
		require.True(t, ok)
		calls = append(calls, call.To+" "+call.Data)
		*e.Result.(*string) = results[len(calls)-1]
		return nil
	}).Times(4)

	got, err := NewStakeManager(c).Validator(t.Context(), nil, NewValidatorIDRequest(sm, big.NewInt(7)))
	require.NoError(t, err)
	require.True(t, got.ContractAddress.Equal(vs))
	require.Equal(t, ValidatorActive, got.Status)
	require.Equal(t, "8", got.DelegatedAmount.String())
	stake, err := NewValidatorShare(c).TotalStake(t.Context(), nil, NewDelegatorRequest(vs, user))
	require.NoError(t, err)
	require.Equal(t, "40 100", stake.Amount.String()+" "+stake.ExchangeRate.String())
	unbond, err := NewValidatorShare(c).Unbond(t.Context(), nil, NewUnbondRequest(vs, user, big.NewInt(2)))
	require.NoError(t, err)
	require.Equal(t, "40 100", unbond.Shares.String()+" "+unbond.WithdrawEpoch.String())
	decimals, err := NewValidatorShare(c).Decimals(t.Context(), nil, erc20.NewDecimalsRequest(vs))
	require.NoError(t, err)
	require.Equal(t, uint8(18), decimals)

	require.Equal(t, []string{
		"0x5e3Ef299fDDf15eAa0432E6e66473ace8c13D908 0x35aa2e440000000000000000000000000000000000000000000000000000000000000007",
		"0x13239ae75da684c73C23712B7Da385D130D3EAa1 0x1e7ff8f6000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d52",
		"0x13239ae75da684c73C23712B7Da385D130D3EAa1 0x795be587000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d520000000000000000000000000000000000000000000000000000000000000002",
		"0x13239ae75da684c73C23712B7Da385D130D3EAa1 0x313ce567",
	}, calls)
}

func TestCallsSimulateAndDecodeResults(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0x5afe))
	require.NoError(t, err)
	sender := core.PubkeyToAddress(key.PublicKey())
	vs := types.MustNewAddressFromHex("0x13239ae75da684c73C23712B7Da385D130D3EAa1")
	pair, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint256), big.NewInt(30), big.NewInt(3))
	require.NoError(t, err)
	var calls []string
	results := []string{"0x0000000000000000000000000000000000000000000000000de0b6b3a7640000", encoding.Hex.EncodePrefixed(pair), "0x", "0x0000000000000000000000000000000000000000000000000000000000000001"}
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		call, ok := e.Params.([]any)[0].(*rpc.CallArgs)
		require.True(t, ok)
		require.Equal(t, sender.String(), call.From)
		require.Empty(t, call.Value)
		calls = append(calls, call.Data)
		*e.Result.(*string) = results[len(calls)-1]
		return nil
	}).Times(4)
	from := bind.NewCallOptions().WithFrom(sender)
	share := NewValidatorShare(c)

	deposited, err := share.CallBuyVoucherPOL(t.Context(), from, NewBuyVoucherRequest(vs, big.NewInt(1_000_000_000_000_000_000), big.NewInt(900_000_000_000_000_000)))
	require.NoError(t, err)
	require.Equal(t, "1000000000000000000", deposited.String())
	restake, err := share.CallRestakePOL(t.Context(), from, NewValidatorShareRequest(vs))
	require.NoError(t, err)
	require.Equal(t, "30 3", restake.Amount.String()+" "+restake.Reward.String())
	require.NoError(t, share.CallSellVoucherNewPOL(t.Context(), from, NewSellVoucherRequest(vs, big.NewInt(500_000_000_000_000_000), big.NewInt(600_000_000_000_000_000))))
	moved, err := share.CallTransferPOL(t.Context(), from, NewTransferSharesRequest(vs, types.MustNewAddressFromHex("0x773760b0708a5Cc369c346993a0c225D8e4043B1"), big.NewInt(5)))
	require.NoError(t, err)
	require.True(t, moved)
	require.Equal(t, []string{
		"0xe4457a8a0000000000000000000000000000000000000000000000000de0b6b3a76400000000000000000000000000000000000000000000000000000c7d713b49da0000",
		"0x9ad5f5a4",
		"0xe570b78b00000000000000000000000000000000000000000000000006f05b59d3b200000000000000000000000000000000000000000000000000000853a0d2313c0000",
		"0xb60c76fa000000000000000000000000773760b0708a5cc369c346993a0c225d8e4043b10000000000000000000000000000000000000000000000000000000000000005",
	}, calls)

	_, err = NewValidatorShare(mocks.NewClient(t)).CallBuyVoucherPOL(t.Context(), nil, NewBuyVoucherRequest(vs, big.NewInt(1), big.NewInt(0)))
	require.EqualError(t, err, "stakemanager: callBuyVoucherPOL: invalid request: opts.From is unset, and ValidatorShare acts for msg.sender")
	err = NewValidatorShare(mocks.NewClient(t)).CallWithdrawRewardsPOL(t.Context(), bind.NewCallOptions().WithFrom(sender).WithValue(big.NewInt(1)), NewValidatorShareRequest(vs))
	require.EqualError(t, err, "stakemanager: callWithdrawRewardsPOL: invalid request: value 1 sent to a nonpayable function")
	_, err = NewValidatorShare(mocks.NewClient(t)).CallRestakePOL(t.Context(), bind.NewCallOptions().WithFrom(types.ZeroAddress()), NewValidatorShareRequest(vs))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
}

func TestWritesSignCalldata(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0x5afe))
	require.NoError(t, err)
	sender := core.PubkeyToAddress(key.PublicKey())
	vs := types.MustNewAddressFromHex("0x13239ae75da684c73C23712B7Da385D130D3EAa1")
	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(1)).
		WithNonce(9).
		WithGasLimit(400_000).
		WithGasFeeCap(big.NewInt(1_000_000_000)).
		WithGasTipCap(big.NewInt(1_000_000_000))

	for _, tc := range []struct {
		name string
		send func(w *ValidatorShare) (core.Transaction, error)
		want string
	}{
		{"buyVoucherPOL", func(w *ValidatorShare) (core.Transaction, error) {
			return w.BuyVoucherPOL(t.Context(), bind.NewTransactOptions(key, tmpl), NewBuyVoucherRequest(vs, big.NewInt(1_000_000_000_000_000_000), big.NewInt(900_000_000_000_000_000)))
		}, "0xe4457a8a0000000000000000000000000000000000000000000000000de0b6b3a76400000000000000000000000000000000000000000000000000000c7d713b49da0000"},
		{"unstakeClaimTokens_newPOL", func(w *ValidatorShare) (core.Transaction, error) {
			return w.UnstakeClaimTokensNewPOL(t.Context(), bind.NewTransactOptions(key, tmpl), NewUnstakeClaimRequest(vs, big.NewInt(3)))
		}, "0x8759c2340000000000000000000000000000000000000000000000000000000000000003"},
		{"withdrawRewardsPOL", func(w *ValidatorShare) (core.Transaction, error) {
			return w.WithdrawRewardsPOL(t.Context(), bind.NewTransactOptions(key, tmpl), NewValidatorShareRequest(vs))
		}, "0xe0db556b"},
		{"restakeAndUnstakePOL", func(w *ValidatorShare) (core.Transaction, error) {
			return w.RestakeAndUnstakePOL(t.Context(), bind.NewTransactOptions(key, tmpl), NewRestakeAndUnstakeRequest(vs, big.NewInt(7)))
		}, "0x83f3962a0000000000000000000000000000000000000000000000000000000000000007"},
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

			signed, err := tc.send(NewValidatorShare(c))
			require.NoError(t, err)
			require.Equal(t, uint64(9), signed.AddressNonce())
			decoded, err := core.DecodeTransaction(raw)
			require.NoError(t, err)
			dyn, ok := decoded.(*core.DynamicFeeTx)
			require.True(t, ok)
			require.True(t, dyn.To.Equal(vs))
			require.Equal(t, "0", dyn.Value.String())
			require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(dyn.Data))
			from, err := decoded.Sender()
			require.NoError(t, err)
			require.True(t, from.Equal(sender))
		})
	}

	signed, err := NewValidatorShare(mocks.NewClient(t)).TransferPOL(t.Context(), bind.NewTransactOptions(key, tmpl).WithValue(big.NewInt(1)), NewTransferSharesRequest(vs, sender, big.NewInt(1)))
	require.Nil(t, signed)
	require.EqualError(t, err, "stakemanager: transferPOL: invalid request: value 1 sent to a nonpayable function")
	signed, err = NewValidatorShare(mocks.NewClient(t)).SellVoucherNewPOL(t.Context(), nil, NewSellVoucherRequest(vs, big.NewInt(1), big.NewInt(1)))
	require.Nil(t, signed)
	require.ErrorIs(t, err, bind.ErrInvalidOptions)
}

func TestRequestsRejectedWithoutRPC(t *testing.T) {
	sm := types.MustNewAddressFromHex("0x5e3Ef299fDDf15eAa0432E6e66473ace8c13D908")
	vs := types.MustNewAddressFromHex("0x13239ae75da684c73C23712B7Da385D130D3EAa1")
	c := mocks.NewClient(t)

	_, err := NewStakeManager(c).Epoch(t.Context(), nil, nil)
	require.EqualError(t, err, "stakemanager: epoch: invalid request: request is nil")
	_, err = NewStakeManager(c).Validator(t.Context(), nil, NewValidatorIDRequest(sm, nil))
	require.EqualError(t, err, "stakemanager: validator: invalid request: validatorID is nil")
	_, err = NewValidatorShare(c).Unbond(t.Context(), nil, NewUnbondRequest(vs, nil, big.NewInt(1)))
	require.EqualError(t, err, "stakemanager: unbond: invalid request: delegator is nil")
	_, err = NewValidatorShare(c).CallBuyVoucherWithPermit(t.Context(), nil, NewBuyVoucherWithPermitRequest(vs, big.NewInt(1), big.NewInt(0), big.NewInt(1), nil))
	require.EqualError(t, err, "stakemanager: callBuyVoucherWithPermit: invalid request: signature is nil or empty")
	signed, err := NewValidatorShare(c).BuyVoucherPOL(t.Context(), nil, NewBuyVoucherRequest(vs, nil, big.NewInt(0)))
	require.Nil(t, signed)
	require.EqualError(t, err, "stakemanager: buyVoucherPOL: invalid request: amount is nil")
}

func TestReadsRejectMalformedResult(t *testing.T) {
	sm := types.MustNewAddressFromHex("0x5e3Ef299fDDf15eAa0432E6e66473ace8c13D908")
	vs := types.MustNewAddressFromHex("0x13239ae75da684c73C23712B7Da385D130D3EAa1")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		*e.Result.(*string) = "0x01"
		return nil
	}).Times(3)

	_, err := NewStakeManager(c).Validator(t.Context(), nil, NewValidatorIDRequest(sm, big.NewInt(7)))
	require.ErrorContains(t, err, "stakemanager: validator: stakemanager: decodeValidator: ")
	_, err = NewValidatorShare(c).StakeAndRewards(t.Context(), nil, NewDelegatorRequest(vs, user))
	require.ErrorContains(t, err, "stakemanager: stakeAndRewards: stakemanager: decodeStakeAndRewards: ")
	_, err = NewValidatorShare(mocks.NewClient(t)).CallRestakePOL(t.Context(), nil, NewValidatorShareRequest(vs))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	_, err = NewValidatorShare(c).CallRestakePOL(t.Context(), bind.NewCallOptions().WithFrom(user), NewValidatorShareRequest(vs))
	require.ErrorContains(t, err, "stakemanager: callRestakePOL: stakemanager: decodeRestakePOL: ")
}

func TestReadsAndWritesMapReverts(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0x5afe))
	require.NoError(t, err)
	sender := core.PubkeyToAddress(key.PublicKey())
	vs := types.MustNewAddressFromHex("0x13239ae75da684c73C23712B7Da385D130D3EAa1")
	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(1)).
		WithNonce(5).
		WithGasFeeCap(big.NewInt(1_000_000_000)).
		WithGasTipCap(big.NewInt(1_000_000_000))
	pending, err := abi.Pack(abi.NewTypes(abi.String), "Incomplete withdrawal period")
	require.NoError(t, err)
	allowance, err := abi.Pack(abi.NewTypes(abi.String), "ERC20: insufficient allowance")
	require.NoError(t, err)
	early := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x08c379a0` + encoding.Hex.Encode(pending) + `"`)}
	short := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x08c379a0` + encoding.Hex.Encode(allowance) + `"`)}

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(fmt.Errorf("bind: call: %w", early)).Once()
	err = NewValidatorShare(c).CallUnstakeClaimTokensNewPOL(t.Context(), bind.NewCallOptions().WithFrom(sender), NewUnstakeClaimRequest(vs, big.NewInt(1)))
	require.ErrorIs(t, err, ErrWithdrawalPending)
	require.ErrorIs(t, err, early)

	c = mocks.NewClient(t)
	c.EXPECT().Batch(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, elems rpc.Elements) error {
		require.Equal(t, rpc.MethodETHEstimateGas, elems.GetMethod(0))
		return fmt.Errorf("rpc: %s: %w", rpc.MethodETHEstimateGas, short)
	}).Once()
	signed, err := NewValidatorShare(c).BuyVoucherPOL(t.Context(), bind.NewTransactOptions(key, tmpl), NewBuyVoucherRequest(vs, big.NewInt(1), big.NewInt(0)))
	require.Nil(t, signed)
	require.ErrorIs(t, err, erc20.ErrInsufficientAllowance)
	require.ErrorIs(t, err, short)

	c = mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x"`)}).Once()
	_, err = NewValidatorShare(c).CallTransferPOL(t.Context(), bind.NewCallOptions().WithFrom(sender), NewTransferSharesRequest(vs, sender, big.NewInt(1)))
	require.ErrorContains(t, err, "stakemanager: callTransferPOL: ")
}
