package stakehub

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
	hub := types.MustNewAddressFromHex("0x0000000000000000000000000000000000002002")
	credit := types.MustNewAddressFromHex("0x4AFc633E7B6bEB8e552ccddbE06Cca3754991E9A")
	operator := types.MustNewAddressFromHex("0x773760b0708a5Cc369c346993a0c225D8e4043B1")
	delegator := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")

	for _, tc := range []struct {
		name     string
		to       *types.Address
		calldata string
		call     func(c rpc.Client) (*big.Int, error)
	}{
		{"minDelegationBNBChange", hub, "0x38409988", func(c rpc.Client) (*big.Int, error) {
			return NewStakeHub(c).MinDelegationBNBChange(t.Context(), nil, NewStakeHubRequest(hub))
		}},
		{"unbondPeriod", hub, "0xfc0c5ff1", func(c rpc.Client) (*big.Int, error) {
			return NewStakeHub(c).UnbondPeriod(t.Context(), nil, NewStakeHubRequest(hub))
		}},
		{"redelegateFeeRate", hub, "0xe992aaf5", func(c rpc.Client) (*big.Int, error) {
			return NewStakeHub(c).RedelegateFeeRate(t.Context(), nil, NewStakeHubRequest(hub))
		}},
		{"getValidatorUpdateTime", hub, "0xbfff0475000000000000000000000000773760b0708a5cc369c346993a0c225d8e4043b1", func(c rpc.Client) (*big.Int, error) {
			return NewStakeHub(c).ValidatorUpdateTime(t.Context(), nil, NewValidatorRequest(hub, operator))
		}},
		{"getValidatorRewardRecord", hub, "0xf80a3402000000000000000000000000773760b0708a5cc369c346993a0c225d8e4043b10000000000000000000000000000000000000000000000000000000000004e20", func(c rpc.Client) (*big.Int, error) {
			return NewStakeHub(c).ValidatorRewardRecord(t.Context(), nil, NewValidatorRecordRequest(hub, operator, big.NewInt(20000)))
		}},
		{"totalPooledBNB", credit, "0x15d1f898", func(c rpc.Client) (*big.Int, error) {
			return NewStakeCredit(c).TotalPooledBNB(t.Context(), nil, NewStakeCreditRequest(credit))
		}},
		{"getPooledBNB", credit, "0x0913db47000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d52", func(c rpc.Client) (*big.Int, error) {
			return NewStakeCredit(c).PooledBNB(t.Context(), nil, NewDelegatorRequest(credit, delegator))
		}},
		{"getSharesByPooledBNB", credit, "0x647df7590000000000000000000000000000000000000000000000000000000000000007", func(c rpc.Client) (*big.Int, error) {
			return NewStakeCredit(c).SharesByPooledBNB(t.Context(), nil, NewPooledBNBRequest(credit, big.NewInt(7)))
		}},
		{"lockedBNBs", credit, "0xa9664feb000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d520000000000000000000000000000000000000000000000000000000000000000", func(c rpc.Client) (*big.Int, error) {
			return NewStakeCredit(c).LockedBNBs(t.Context(), nil, NewLockedBNBsRequest(credit, delegator, big.NewInt(0)))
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
	hub := types.MustNewAddressFromHex("0x0000000000000000000000000000000000002002")
	a := types.MustNewAddressFromHex("0x773760b0708a5Cc369c346993a0c225D8e4043B1")
	credit := types.MustNewAddressFromHex("0x4AFc633E7B6bEB8e552ccddbE06Cca3754991E9A")
	page, err := abi.Pack(abi.NewTypes(abi.Slice(abi.Address), abi.Slice(abi.Address), abi.Uint256), []types.Address{*a}, []types.Address{*credit}, big.NewInt(56))
	require.NoError(t, err)
	commission, err := abi.Pack(abi.NewTypes(abi.Tuple(abi.Uint64, abi.Uint64, abi.Uint64)), []any{uint64(900), uint64(3000), uint64(700)})
	require.NoError(t, err)
	unbond, err := abi.Pack(abi.NewTypes(abi.Tuple(abi.Uint256, abi.Uint256, abi.Uint256)), []any{big.NewInt(3), big.NewInt(4), big.NewInt(5)})
	require.NoError(t, err)
	var calls []string
	results := []string{encoding.Hex.EncodePrefixed(page), encoding.Hex.EncodePrefixed(commission), "0x0000000000000000000000004afc633e7b6beb8e552ccddbe06cca3754991e9a", encoding.Hex.EncodePrefixed(unbond), "0x0000000000000000000000000000000000000000000000000000000000000001"}
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		call, ok := e.Params.([]any)[0].(*rpc.CallArgs)
		require.True(t, ok)
		calls = append(calls, call.To+" "+call.Data)
		*e.Result.(*string) = results[len(calls)-1]
		return nil
	}).Times(5)
	hubClient := NewStakeHub(c)
	creditClient := NewStakeCredit(c)

	validators, err := hubClient.Validators(t.Context(), nil, NewPageRequest(hub, big.NewInt(0), big.NewInt(1)))
	require.NoError(t, err)
	require.Equal(t, []types.Address{*a}, validators.Operators)
	require.Equal(t, []types.Address{*credit}, validators.Credits)
	require.Equal(t, "56", validators.Total.String())
	gotCommission, err := hubClient.ValidatorCommission(t.Context(), nil, NewValidatorRequest(hub, a))
	require.NoError(t, err)
	require.Equal(t, NewCommission(900, 3000, 700), gotCommission)
	gotCredit, err := hubClient.ValidatorCreditContract(t.Context(), nil, NewValidatorRequest(hub, a))
	require.NoError(t, err)
	require.True(t, gotCredit.Equal(credit))
	request, err := creditClient.UnbondRequest(t.Context(), nil, NewUnbondRequestAtRequest(credit, a, big.NewInt(0)))
	require.NoError(t, err)
	require.Equal(t, "3 4 5", request.Shares.String()+" "+request.BNBAmount.String()+" "+request.UnlockTime.String())
	balance, err := creditClient.BalanceOf(t.Context(), nil, erc20.NewBalanceOfRequest(credit, a))
	require.NoError(t, err)
	require.Equal(t, "1", balance.String())

	require.Equal(t, []string{
		"0x0000000000000000000000000000000000002002 0xbff02e2000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000001",
		"0x0000000000000000000000000000000000002002 0x6ec01b27000000000000000000000000773760b0708a5cc369c346993a0c225d8e4043b1",
		"0x0000000000000000000000000000000000002002 0xdbda7fb3000000000000000000000000773760b0708a5cc369c346993a0c225d8e4043b1",
		"0x4AFc633E7B6bEB8e552ccddbE06Cca3754991E9A 0xd241c1ea000000000000000000000000773760b0708a5cc369c346993a0c225d8e4043b10000000000000000000000000000000000000000000000000000000000000000",
		"0x4AFc633E7B6bEB8e552ccddbE06Cca3754991E9A 0x70a08231000000000000000000000000773760b0708a5cc369c346993a0c225d8e4043b1",
	}, calls)
}

func TestDelegateSimulatesAndSendsValue(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0x5afe))
	require.NoError(t, err)
	sender := core.PubkeyToAddress(key.PublicKey())
	hub := types.MustNewAddressFromHex("0x0000000000000000000000000000000000002002")
	operator := types.MustNewAddressFromHex("0x773760b0708a5Cc369c346993a0c225D8e4043B1")
	req := NewDelegateRequest(hub, operator, big.NewInt(1_000_000_000_000_000_000), true)
	want := "0x982ef0a7000000000000000000000000773760b0708a5cc369c346993a0c225d8e4043b10000000000000000000000000000000000000000000000000000000000000001"
	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(97)).
		WithNonce(4).
		WithGasLimit(300_000).
		WithGasFeeCap(big.NewInt(1_000_000_000)).
		WithGasTipCap(big.NewInt(1_000_000_000))

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		call, ok := e.Params.([]any)[0].(*rpc.CallArgs)
		require.True(t, ok)
		require.Equal(t, sender.String(), call.From)
		require.Equal(t, want, call.Data)
		require.Equal(t, "0xde0b6b3a7640000", call.Value)
		*e.Result.(*string) = "0x"
		return nil
	}).Once()
	require.NoError(t, NewStakeHub(c).CallDelegate(t.Context(), bind.NewCallOptions().WithFrom(sender), req))

	err = NewStakeHub(mocks.NewClient(t)).CallDelegate(t.Context(), nil, req)
	require.EqualError(t, err, "stakehub: callDelegate: invalid request: opts.From is unset, and StakeHub acts for msg.sender")
	err = NewStakeHub(mocks.NewClient(t)).CallDelegate(t.Context(), bind.NewCallOptions().WithFrom(sender).WithValue(big.NewInt(1)), req)
	require.ErrorIs(t, err, bind.ErrInvalidOptions)
	require.ErrorContains(t, err, "value must be nil, the request amount is sent")

	var raw []byte
	c = mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		require.Equal(t, rpc.MethodETHSendRawTransaction, e.Method)
		raw, err = encoding.Hex.Decode(e.Params.([]any)[0].(string))
		require.NoError(t, err)
		*e.Result.(*string) = core.Keccak256(raw).String()
		return nil
	}).Once()
	signed, err := NewStakeHub(c).Delegate(t.Context(), bind.NewTransactOptions(key, tmpl), req)
	require.NoError(t, err)
	require.Equal(t, uint64(4), signed.AddressNonce())
	decoded, err := core.DecodeTransaction(raw)
	require.NoError(t, err)
	dyn, ok := decoded.(*core.DynamicFeeTx)
	require.True(t, ok)
	require.True(t, dyn.To.Equal(hub))
	require.Equal(t, "1000000000000000000", dyn.Value.String())
	require.Equal(t, want, encoding.Hex.EncodePrefixed(dyn.Data))
	from, err := decoded.Sender()
	require.NoError(t, err)
	require.True(t, from.Equal(sender))

	signed, err = NewStakeHub(mocks.NewClient(t)).Delegate(t.Context(), bind.NewTransactOptions(key, tmpl).WithValue(big.NewInt(1)), req)
	require.Nil(t, signed)
	require.ErrorIs(t, err, bind.ErrInvalidOptions)
	signed, err = NewStakeHub(mocks.NewClient(t)).Delegate(t.Context(), nil, req)
	require.Nil(t, signed)
	require.EqualError(t, err, "stakehub: delegate: invalid options: options are nil")
}

func TestNonpayableWritesSimulateAndSend(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0x5afe))
	require.NoError(t, err)
	sender := core.PubkeyToAddress(key.PublicKey())
	hub := types.MustNewAddressFromHex("0x0000000000000000000000000000000000002002")
	a := types.MustNewAddressFromHex("0x773760b0708a5Cc369c346993a0c225D8e4043B1")
	b := types.MustNewAddressFromHex("0x696606f04f7597F444265657C8c13039Fd759b14")
	redelegate := NewRedelegateRequest(hub, a, b, big.NewInt(5), false)
	want := "0x59491871000000000000000000000000773760b0708a5cc369c346993a0c225d8e4043b1000000000000000000000000696606f04f7597f444265657c8c13039fd759b1400000000000000000000000000000000000000000000000000000000000000050000000000000000000000000000000000000000000000000000000000000000"
	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(97)).
		WithNonce(7).
		WithGasLimit(300_000).
		WithGasFeeCap(big.NewInt(1_000_000_000)).
		WithGasTipCap(big.NewInt(1_000_000_000))

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		call, ok := e.Params.([]any)[0].(*rpc.CallArgs)
		require.True(t, ok)
		require.Equal(t, sender.String(), call.From)
		require.Equal(t, want, call.Data)
		require.Empty(t, call.Value)
		*e.Result.(*string) = "0x"
		return nil
	}).Once()
	require.NoError(t, NewStakeHub(c).CallRedelegate(t.Context(), bind.NewCallOptions().WithFrom(sender), redelegate))

	err = NewStakeHub(mocks.NewClient(t)).CallUndelegate(t.Context(), bind.NewCallOptions().WithFrom(types.ZeroAddress()), NewUndelegateRequest(hub, a, big.NewInt(1)))
	require.EqualError(t, err, "stakehub: callUndelegate: invalid request: opts.From is unset, and StakeHub acts for msg.sender")
	err = NewStakeHub(mocks.NewClient(t)).CallClaim(t.Context(), bind.NewCallOptions().WithFrom(sender).WithValue(big.NewInt(1)), NewClaimRequest(hub, a, big.NewInt(0)))
	require.EqualError(t, err, "stakehub: callClaim: invalid request: value 1 sent to a nonpayable function")

	var raw []byte
	c = mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		raw, err = encoding.Hex.Decode(e.Params.([]any)[0].(string))
		require.NoError(t, err)
		*e.Result.(*string) = core.Keccak256(raw).String()
		return nil
	}).Once()
	_, err = NewStakeHub(c).Redelegate(t.Context(), bind.NewTransactOptions(key, tmpl), redelegate)
	require.NoError(t, err)
	decoded, err := core.DecodeTransaction(raw)
	require.NoError(t, err)
	dyn, ok := decoded.(*core.DynamicFeeTx)
	require.True(t, ok)
	require.True(t, dyn.To.Equal(hub))
	require.Equal(t, "0", dyn.Value.String())
	require.Equal(t, want, encoding.Hex.EncodePrefixed(dyn.Data))

	signed, err := NewStakeHub(mocks.NewClient(t)).ClaimBatch(t.Context(), bind.NewTransactOptions(key, tmpl).WithValue(big.NewInt(1)), NewClaimBatchRequest(hub, []*types.Address{a}, []*big.Int{big.NewInt(0)}))
	require.Nil(t, signed)
	require.EqualError(t, err, "stakehub: claimBatch: invalid request: value 1 sent to a nonpayable function")
	signed, err = NewStakeHub(mocks.NewClient(t)).Undelegate(t.Context(), nil, NewUndelegateRequest(hub, a, big.NewInt(1)))
	require.Nil(t, signed)
	require.ErrorIs(t, err, bind.ErrInvalidOptions)
}

func TestRequestsRejectedWithoutRPC(t *testing.T) {
	hub := types.MustNewAddressFromHex("0x0000000000000000000000000000000000002002")
	a := types.MustNewAddressFromHex("0x773760b0708a5Cc369c346993a0c225D8e4043B1")
	c := mocks.NewClient(t)

	_, err := NewStakeHub(c).IsPaused(t.Context(), nil, nil)
	require.EqualError(t, err, "stakehub: isPaused: invalid request: request is nil")
	_, err = NewStakeHub(c).ValidatorBasicInfo(t.Context(), nil, NewValidatorRequest(hub, nil))
	require.EqualError(t, err, "stakehub: validatorBasicInfo: invalid request: operator is nil")
	_, err = NewStakeHub(c).Validators(t.Context(), nil, NewPageRequest(hub, nil, big.NewInt(0)))
	require.EqualError(t, err, "stakehub: validators: invalid request: offset is nil")
	err = NewStakeHub(c).CallClaimBatch(t.Context(), nil, NewClaimBatchRequest(hub, []*types.Address{a}, nil))
	require.EqualError(t, err, "stakehub: callClaimBatch: invalid request: 0 requestNumbers for 1 operators")
	signed, err := NewStakeHub(c).Delegate(t.Context(), nil, NewDelegateRequest(hub, a, nil, false))
	require.Nil(t, signed)
	require.EqualError(t, err, "stakehub: delegate: invalid request: amount is nil")
	_, err = NewStakeCredit(c).UnbondRequest(t.Context(), nil, NewUnbondRequestAtRequest(a, a, nil))
	require.EqualError(t, err, "stakehub: unbondRequest: invalid request: index is nil")
}

func TestReadsRejectMalformedResult(t *testing.T) {
	hub := types.MustNewAddressFromHex("0x0000000000000000000000000000000000002002")
	a := types.MustNewAddressFromHex("0x773760b0708a5Cc369c346993a0c225D8e4043B1")
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		*e.Result.(*string) = "0x01"
		return nil
	}).Times(3)

	_, err := NewStakeHub(c).ValidatorDescription(t.Context(), nil, NewValidatorRequest(hub, a))
	require.ErrorContains(t, err, "stakehub: validatorDescription: stakehub: decodeValidatorDescription: ")
	_, err = NewStakeHub(c).ValidatorElectionInfo(t.Context(), nil, NewPageRequest(hub, big.NewInt(0), big.NewInt(0)))
	require.ErrorContains(t, err, "stakehub: validatorElectionInfo: stakehub: decodeValidatorElectionInfo: ")
	_, err = NewStakeCredit(c).Validator(t.Context(), nil, NewStakeCreditRequest(a))
	require.ErrorContains(t, err, "stakehub: validator: stakehub: decodeValidator: ")
}

func TestReadsAndWritesMapReverts(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0x5afe))
	require.NoError(t, err)
	sender := core.PubkeyToAddress(key.PublicKey())
	hub := types.MustNewAddressFromHex("0x0000000000000000000000000000000000002002")
	a := types.MustNewAddressFromHex("0x773760b0708a5Cc369c346993a0c225D8e4043B1")
	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(97)).
		WithNonce(5).
		WithGasFeeCap(big.NewInt(1_000_000_000)).
		WithGasTipCap(big.NewInt(1_000_000_000))
	small := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0xdc6f0bdd"`)}
	none := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0xad418937"`)}
	bounds := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0xb4120f14"`)}

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(fmt.Errorf("bind: call: %w", small)).Once()
	err = NewStakeHub(c).CallDelegate(t.Context(), bind.NewCallOptions().WithFrom(sender), NewDelegateRequest(hub, a, big.NewInt(1), false))
	require.ErrorIs(t, err, ErrDelegationAmountTooSmall)
	require.ErrorIs(t, err, small)

	c = mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(fmt.Errorf("bind: call: %w", bounds)).Once()
	_, err = NewStakeCredit(c).UnbondRequest(t.Context(), nil, NewUnbondRequestAtRequest(a, sender, big.NewInt(9)))
	require.ErrorIs(t, err, ErrIndexOutOfRange)

	c = mocks.NewClient(t)
	c.EXPECT().Batch(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, elems rpc.Elements) error {
		require.Equal(t, rpc.MethodETHEstimateGas, elems.GetMethod(0))
		return fmt.Errorf("rpc: %s: %w", rpc.MethodETHEstimateGas, none)
	}).Once()
	signed, err := NewStakeHub(c).Claim(t.Context(), bind.NewTransactOptions(key, tmpl), NewClaimRequest(hub, a, big.NewInt(0)))
	require.Nil(t, signed)
	require.ErrorIs(t, err, ErrNoUnbondRequest)
	require.ErrorIs(t, err, none)

	c = mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{Code: -32000, Message: "insufficient funds for gas * price + value"}).Twice()
	signed, err = NewStakeHub(c).Delegate(t.Context(), bind.NewTransactOptions(key, tmpl.WithGasLimit(300_000)), NewDelegateRequest(hub, a, big.NewInt(1), false))
	require.ErrorContains(t, err, "stakehub: delegate: ")
	require.ErrorContains(t, err, "insufficient funds")
	require.NotErrorIs(t, err, ErrUnknown)
	require.NotNil(t, signed)
}
