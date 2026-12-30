package erc4337

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"math/big"
	"strings"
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
	entryPoint := types.MustNewAddressFromHex("0x4337084D9E255Ff0702461CF8895CE9E3b5Ff108")
	account := types.MustNewAddressFromHex("0x70997970C51812dc3A010C7d01b50e0d17dc79C8")
	op := UserOperation{
		Sender:               account,
		Nonce:                big.NewInt(7),
		CallData:             []byte{0xb6, 0x1d, 0x27, 0xf6},
		CallGasLimit:         big.NewInt(80000),
		VerificationGasLimit: big.NewInt(150000),
		PreVerificationGas:   big.NewInt(55000),
		MaxFeePerGas:         big.NewInt(30000000000),
		MaxPriorityFeePerGas: big.NewInt(1000000000),
		Signature:            []byte{0x12, 0x34},
	}
	word := "0x0000000000000000000000000000000000000000000000050000000000000007"
	hashWord := "0x4d7b6e388fd8f308af00129bbf24b290504b1497ea8ea3983bd9c64b20d18f70"
	addressWord := "0x000000000000000000000000449ed7c3e6fee6a97311d4b55475df59c44add33"
	depositInfoWord := "0x00000000000000000000000000000000000000000000000000038d7ea4c68000000000000000000000000000000000000000000000000000000000000000000100000000000000000000000000000000000000000000000000000000000001f40000000000000000000000000000000000000000000000000000000000015180000000000000000000000000000000000000000000000000000000006955b900"

	getNonceData, err := EncodeGetNonce(account, big.NewInt(5))
	require.NoError(t, err)
	sequenceData, err := EncodeNonceSequenceNumber(account, big.NewInt(5))
	require.NoError(t, err)
	userOpHashData, err := EncodeGetUserOpHash(&op)
	require.NoError(t, err)
	depositInfoData, err := EncodeGetDepositInfo(account)
	require.NoError(t, err)
	balanceOfData, err := EncodeBalanceOf(account)
	require.NoError(t, err)

	for _, tc := range []struct {
		name     string
		calldata []byte
		result   string
		call     func(e *EntryPoint, opts *bind.CallOptions) (string, error)
		want     string
	}{
		{
			"getNonce",
			getNonceData,
			word,
			func(e *EntryPoint, opts *bind.CallOptions) (string, error) {
				got, err := e.GetNonce(t.Context(), opts, NewGetNonceRequest(entryPoint, account, big.NewInt(5)))
				if err != nil {
					return "", err
				}
				return "0x" + got.Text(16), nil
			},
			"0x50000000000000007",
		},
		{
			"nonceSequenceNumber",
			sequenceData,
			word,
			func(e *EntryPoint, opts *bind.CallOptions) (string, error) {
				got, err := e.NonceSequenceNumber(t.Context(), opts, NewNonceSequenceNumberRequest(entryPoint, account, big.NewInt(5)))
				if err != nil {
					return "", err
				}
				return "0x" + got.Text(16), nil
			},
			"0x50000000000000007",
		},
		{
			"getUserOpHash",
			userOpHashData,
			hashWord,
			func(e *EntryPoint, opts *bind.CallOptions) (string, error) {
				got, err := e.GetUserOpHash(t.Context(), opts, NewGetUserOpHashRequest(entryPoint, &op))
				if err != nil {
					return "", err
				}
				return got.String(), nil
			},
			hashWord,
		},
		{
			"senderCreator",
			EncodeSenderCreator(),
			addressWord,
			func(e *EntryPoint, opts *bind.CallOptions) (string, error) {
				got, err := e.SenderCreator(t.Context(), opts, NewEntryPointRequest(entryPoint))
				if err != nil {
					return "", err
				}
				return got.String(), nil
			},
			"0x449ED7C3e6Fee6a97311d4b55475DF59C44AdD33",
		},
		{
			"getPackedUserOpTypeHash",
			EncodeGetPackedUserOpTypeHash(),
			hashWord,
			func(e *EntryPoint, opts *bind.CallOptions) (string, error) {
				got, err := e.GetPackedUserOpTypeHash(t.Context(), opts, NewEntryPointRequest(entryPoint))
				if err != nil {
					return "", err
				}
				return got.String(), nil
			},
			hashWord,
		},
		{
			"getDomainSeparatorV4",
			EncodeGetDomainSeparatorV4(),
			hashWord,
			func(e *EntryPoint, opts *bind.CallOptions) (string, error) {
				got, err := e.GetDomainSeparatorV4(t.Context(), opts, NewEntryPointRequest(entryPoint))
				if err != nil {
					return "", err
				}
				return got.String(), nil
			},
			hashWord,
		},
		{
			"getDepositInfo",
			depositInfoData,
			depositInfoWord,
			func(e *EntryPoint, opts *bind.CallOptions) (string, error) {
				got, err := e.GetDepositInfo(t.Context(), opts, NewAccountRequest(entryPoint, account))
				if err != nil {
					return "", err
				}
				return fmt.Sprintf("%s %t %s %d %d", got.Deposit, got.Staked, got.Stake, got.UnstakeDelaySec, got.WithdrawTime), nil
			},
			"1000000000000000 true 500 86400 1767225600",
		},
		{
			"balanceOf",
			balanceOfData,
			word,
			func(e *EntryPoint, opts *bind.CallOptions) (string, error) {
				got, err := e.BalanceOf(t.Context(), opts, NewAccountRequest(entryPoint, account))
				if err != nil {
					return "", err
				}
				return got.String(), nil
			},
			"92233720368547758087",
		},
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
				require.Equal(t, entryPoint.String(), call.To)
				require.Equal(t, encoding.Hex.EncodePrefixed(tc.calldata), call.Data)
				require.Equal(t, "0x10", params[1])
				*e.Result.(*string) = tc.result
				return nil
			}).Once()

			got, err := tc.call(New(c), bind.NewCallOptions().WithBlock("0x10"))
			require.NoError(t, err)
			require.Equal(t, tc.want, got)
		})
	}
}

func TestReadsRejectInvalidRequest(t *testing.T) {
	e := NewEntryPointReader(mocks.NewClient(t))

	nonce, err := e.GetNonce(t.Context(), nil, NewGetNonceRequest(DefaultEntryPointV08(), nil, big.NewInt(0)))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.EqualError(t, err, "erc4337: getNonce: invalid request: sender is nil")
	require.Nil(t, nonce)
	sequence, err := e.NonceSequenceNumber(t.Context(), nil, NewNonceSequenceNumberRequest(nil, nil, nil))
	require.EqualError(t, err, "erc4337: nonceSequenceNumber: invalid request: contract is nil")
	require.Nil(t, sequence)
	hash, err := e.GetUserOpHash(t.Context(), nil, NewGetUserOpHashRequest(DefaultEntryPointV08(), nil))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.EqualError(t, err, "erc4337: getUserOpHash: op: invalid request: user operation is nil")
	require.Nil(t, hash)
	sender, err := e.GetSenderAddress(t.Context(), nil, NewGetSenderAddressRequest(DefaultEntryPointV08(), make([]byte, 19)))
	require.EqualError(t, err, "erc4337: getSenderAddress: invalid request: init code is shorter than a factory address")
	require.Nil(t, sender)
	result, err := e.DelegateAndRevert(t.Context(), nil, NewDelegateAndRevertRequest(DefaultEntryPointV08(), nil, nil))
	require.EqualError(t, err, "erc4337: delegateAndRevert: invalid request: target is nil")
	require.Nil(t, result)
	creator, err := e.SenderCreator(t.Context(), nil, NewEntryPointRequest(nil))
	require.EqualError(t, err, "erc4337: senderCreator: invalid request: contract is nil or zero")
	require.Nil(t, creator)
	typehash, err := e.GetPackedUserOpTypeHash(t.Context(), nil, NewEntryPointRequest(nil))
	require.EqualError(t, err, "erc4337: getPackedUserOpTypeHash: invalid request: contract is nil or zero")
	require.Nil(t, typehash)
	separator, err := e.GetDomainSeparatorV4(t.Context(), nil, NewEntryPointRequest(nil))
	require.EqualError(t, err, "erc4337: getDomainSeparatorV4: invalid request: contract is nil or zero")
	require.Nil(t, separator)
	info, err := e.GetDepositInfo(t.Context(), nil, NewAccountRequest(DefaultEntryPointV08(), nil))
	require.EqualError(t, err, "erc4337: getDepositInfo: invalid request: account is nil")
	require.Nil(t, info)
	balance, err := e.BalanceOf(t.Context(), nil, NewAccountRequest(DefaultEntryPointV08(), nil))
	require.EqualError(t, err, "erc4337: balanceOf: invalid request: account is nil")
	require.Nil(t, balance)
}

func TestReadsRejectMalformedResult(t *testing.T) {
	account := types.MustNewAddressFromHex("0x70997970C51812dc3A010C7d01b50e0d17dc79C8")
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		*e.Result.(*string) = "0x01"
		return nil
	}).Times(5)
	e := NewEntryPointReader(c)

	nonce, err := e.GetNonce(t.Context(), nil, NewGetNonceRequest(DefaultEntryPointV08(), account, big.NewInt(0)))
	require.ErrorContains(t, err, "erc4337: getNonce: erc4337: decodeGetNonce: ")
	require.Nil(t, nonce)
	hash, err := e.GetUserOpHash(t.Context(), nil, NewGetUserOpHashRequest(DefaultEntryPointV08(), &UserOperation{Sender: account, Nonce: big.NewInt(0), CallGasLimit: big.NewInt(0), VerificationGasLimit: big.NewInt(0), PreVerificationGas: big.NewInt(0), MaxFeePerGas: big.NewInt(0), MaxPriorityFeePerGas: big.NewInt(0)}))
	require.ErrorContains(t, err, "erc4337: getUserOpHash: erc4337: decodeGetUserOpHash: ")
	require.Nil(t, hash)
	creator, err := e.SenderCreator(t.Context(), nil, NewEntryPointRequest(DefaultEntryPointV08()))
	require.ErrorContains(t, err, "erc4337: senderCreator: erc4337: decodeSenderCreator: ")
	require.Nil(t, creator)
	info, err := e.GetDepositInfo(t.Context(), nil, NewAccountRequest(DefaultEntryPointV08(), account))
	require.ErrorContains(t, err, "erc4337: getDepositInfo: erc4337: decodeGetDepositInfo: ")
	require.Nil(t, info)
	balance, err := e.BalanceOf(t.Context(), nil, NewAccountRequest(DefaultEntryPointV08(), account))
	require.ErrorContains(t, err, "erc4337: balanceOf: erc4337: decodeBalanceOf: ")
	require.Nil(t, balance)
}

func TestReadsMapRevertAndKeepNodeErrors(t *testing.T) {
	account := types.MustNewAddressFromHex("0x70997970C51812dc3A010C7d01b50e0d17dc79C8")

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x3ee5aeb5"`)}).Once()
	balance, err := NewEntryPointReader(c).BalanceOf(t.Context(), nil, NewAccountRequest(DefaultEntryPointV08(), account))
	require.ErrorIs(t, err, ErrReentrantCall)
	require.ErrorContains(t, err, "erc4337: balanceOf: ")
	rpcErr, ok := errors.AsType[*rpc.ResponseError](err)
	require.True(t, ok)
	require.Equal(t, 3, rpcErr.Code)
	require.Nil(t, balance)

	node := &rpc.ResponseError{Code: -32000, Message: "header not found"}
	c = mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(node).Once()
	nonce, err := NewEntryPointReader(c).GetNonce(t.Context(), bind.NewCallOptions().WithBlock("0xffffffffff"), NewGetNonceRequest(DefaultEntryPointV08(), account, big.NewInt(0)))
	require.ErrorIs(t, err, node)
	require.NotErrorIs(t, err, ErrUnknown)
	require.EqualError(t, err, "erc4337: getNonce: rpc error -32000: header not found")
	require.Nil(t, nonce)
}

func TestGetSenderAddressDecodesRevert(t *testing.T) {
	initCode := []byte{0x13, 0xe9, 0xed, 0x32, 0x15, 0x58, 0x10, 0xfd, 0xbd, 0x06, 0x7d, 0x45, 0x22, 0xc4, 0x92, 0xd6, 0xf6, 0x8e, 0x59, 0x44, 0x5f, 0xbf, 0xb9, 0xcf}
	calldata, err := EncodeGetSenderAddress(initCode)
	require.NoError(t, err)

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		require.Equal(t, rpc.MethodETHCall, e.Method)
		params, ok := e.Params.([]any)
		require.True(t, ok)
		call, ok := params[0].(*rpc.CallArgs)
		require.True(t, ok)
		require.Equal(t, DefaultEntryPointV08().String(), call.To)
		require.Equal(t, encoding.Hex.EncodePrefixed(calldata), call.Data)
		return fmt.Errorf("rpc: eth_call: %w", &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x6ca7b80600000000000000000000000090f79bf6eb2c4f870365e785982e1f101e93b906"`)})
	}).Once()

	sender, err := NewEntryPointReader(c).GetSenderAddress(t.Context(), nil, NewGetSenderAddressRequest(DefaultEntryPointV08(), initCode))
	require.NoError(t, err)
	require.Equal(t, "0x90F79bf6EB2c4f870365E785982E1f101E93b906", sender.String())
}

func TestGetSenderAddressRejectsOtherOutcomes(t *testing.T) {
	initCode := make([]byte, 20)
	node := &rpc.ResponseError{Code: -32603, Message: "internal error"}

	for _, tc := range []struct {
		name   string
		err    error
		result string
		want   []error
		msg    string
	}{
		{"no revert", nil, "0x", []error{ErrNoRevert}, "erc4337: getSenderAddress: call returned instead of reverting with its result"},
		{"FailedOp AA13", &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x220266b600000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000040000000000000000000000000000000000000000000000000000000000000001941413133206e6577206163636f756e7420726576657274656400000000000000"`)}, "", []error{ErrFailedOp, ErrInitCodeFailed}, `erc4337: getSenderAddress: failed op: AA13 init code failed: op 0: "AA13 new account reverted": rpc error 3: execution reverted: "0x220266b600000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000040000000000000000000000000000000000000000000000000000000000000001941413133206e6577206163636f756e74207265766572746564000... (268 bytes)`},
		{"DelegateAndRevert selector", &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x994105540000000000000000000000000000000000000000000000000000000000000001000000000000000000000000000000000000000000000000000000000000004000000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000063"`)}, "", []error{ErrUnknown}, ""},
		{"truncated SenderAddressResult", &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x6ca7b806"`)}, "", nil, ""},
		{"short revert", &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x6ca7"`)}, "", nil, `erc4337: getSenderAddress: rpc error 3: execution reverted: "0x6ca7"`},
		{"node error", node, "", []error{node}, "erc4337: getSenderAddress: rpc error -32603: internal error"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				if tc.err != nil {
					return tc.err
				}
				*e.Result.(*string) = tc.result
				return nil
			}).Once()

			sender, err := NewEntryPointReader(c).GetSenderAddress(t.Context(), nil, NewGetSenderAddressRequest(DefaultEntryPointV08(), initCode))
			require.Error(t, err)
			require.ErrorContains(t, err, "erc4337: getSenderAddress: ")
			for _, want := range tc.want {
				require.ErrorIs(t, err, want)
			}
			if tc.msg != "" {
				require.EqualError(t, err, tc.msg)
			}
			require.Nil(t, sender)
		})
	}
}

func TestDelegateAndRevertDecodesRevert(t *testing.T) {
	target := types.MustNewAddressFromHex("0xcA11bde05977b3631167028862bE2a173976CA11")
	calldata, err := EncodeDelegateAndRevert(target, []byte{0x42, 0xcb, 0xb1, 0x5c})
	require.NoError(t, err)

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		params, ok := e.Params.([]any)
		require.True(t, ok)
		call, ok := params[0].(*rpc.CallArgs)
		require.True(t, ok)
		require.Equal(t, DefaultEntryPointV08().String(), call.To)
		require.Equal(t, encoding.Hex.EncodePrefixed(calldata), call.Data)
		return &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x994105540000000000000000000000000000000000000000000000000000000000000001000000000000000000000000000000000000000000000000000000000000004000000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000063"`)}
	}).Once()

	result, err := NewEntryPointReader(c).DelegateAndRevert(t.Context(), nil, NewDelegateAndRevertRequest(DefaultEntryPointV08(), target, []byte{0x42, 0xcb, 0xb1, 0x5c}))
	require.NoError(t, err)
	require.True(t, result.Success)
	require.Equal(t, "0x0000000000000000000000000000000000000000000000000000000000000063", encoding.Hex.EncodePrefixed(result.Ret))

	c = mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		*e.Result.(*string) = "0x"
		return nil
	}).Once()
	result, err = NewEntryPointReader(c).DelegateAndRevert(t.Context(), nil, NewDelegateAndRevertRequest(DefaultEntryPointV08(), target, nil))
	require.ErrorIs(t, err, ErrNoRevert)
	require.Nil(t, result)

	c = mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x6ca7b80600000000000000000000000090f79bf6eb2c4f870365e785982e1f101e93b906"`)}).Once()
	result, err = NewEntryPointReader(c).DelegateAndRevert(t.Context(), nil, NewDelegateAndRevertRequest(DefaultEntryPointV08(), target, nil))
	require.ErrorIs(t, err, ErrUnknown)
	require.Nil(t, result)

	c = mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x99410554"`)}).Once()
	result, err = NewEntryPointReader(c).DelegateAndRevert(t.Context(), nil, NewDelegateAndRevertRequest(DefaultEntryPointV08(), target, nil))
	require.ErrorContains(t, err, "erc4337: delegateAndRevert: erc4337: decodeDelegateAndRevertResult: ")
	require.Nil(t, result)
}

func TestWritesSignAndSend(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	bundler := core.PubkeyToAddress(key.PublicKey())
	account := types.MustNewAddressFromHex("0x70997970C51812dc3A010C7d01b50e0d17dc79C8")
	beneficiary := types.MustNewAddressFromHex("0x3C44CdDdB6a900fa2b585dd299e03d12FA4293BC")
	aggregator := types.MustNewAddressFromHex("0x90F79bf6EB2c4f870365E785982E1f101E93b906")
	op := UserOperation{
		Sender:               account,
		Nonce:                big.NewInt(7),
		CallData:             []byte{0xb6, 0x1d, 0x27, 0xf6},
		CallGasLimit:         big.NewInt(80000),
		VerificationGasLimit: big.NewInt(150000),
		PreVerificationGas:   big.NewInt(55000),
		MaxFeePerGas:         big.NewInt(30000000000),
		MaxPriorityFeePerGas: big.NewInt(1000000000),
		Signature:            []byte{0x12, 0x34},
	}

	handleOpsData, err := EncodeHandleOps([]UserOperation{op, op}, beneficiary)
	require.NoError(t, err)
	handleAggregatedOpsData, err := EncodeHandleAggregatedOps([]UserOpsPerAggregator{*NewUserOpsPerAggregator([]UserOperation{op}, aggregator, []byte{0xab})}, beneficiary)
	require.NoError(t, err)
	depositToData, err := EncodeDepositTo(account)
	require.NoError(t, err)
	addStakeData, err := EncodeAddStake(86400)
	require.NoError(t, err)
	withdrawStakeData, err := EncodeWithdrawStake(beneficiary)
	require.NoError(t, err)
	withdrawToData, err := EncodeWithdrawTo(beneficiary, big.NewInt(1000))
	require.NoError(t, err)
	incrementNonceData, err := EncodeIncrementNonce(big.NewInt(5))
	require.NoError(t, err)

	for _, tc := range []struct {
		name     string
		calldata []byte
		value    int64
		send     func(e *EntryPoint, opts *bind.TransactOptions) (core.Transaction, error)
	}{
		{"handleOps", handleOpsData, 0, func(e *EntryPoint, opts *bind.TransactOptions) (core.Transaction, error) {
			return e.HandleOps(t.Context(), opts, NewHandleOpsRequest(DefaultEntryPointV08(), []UserOperation{op, op}, beneficiary))
		}},
		{"handleAggregatedOps", handleAggregatedOpsData, 0, func(e *EntryPoint, opts *bind.TransactOptions) (core.Transaction, error) {
			return e.HandleAggregatedOps(t.Context(), opts, NewHandleAggregatedOpsRequest(DefaultEntryPointV08(), []UserOpsPerAggregator{*NewUserOpsPerAggregator([]UserOperation{op}, aggregator, []byte{0xab})}, beneficiary))
		}},
		{"depositTo", depositToData, 9, func(e *EntryPoint, opts *bind.TransactOptions) (core.Transaction, error) {
			return e.DepositTo(t.Context(), opts.WithValue(big.NewInt(9)), NewDepositToRequest(DefaultEntryPointV08(), account))
		}},
		{"addStake", addStakeData, 9, func(e *EntryPoint, opts *bind.TransactOptions) (core.Transaction, error) {
			return e.AddStake(t.Context(), opts.WithValue(big.NewInt(9)), NewAddStakeRequest(DefaultEntryPointV08(), 86400))
		}},
		{"unlockStake", EncodeUnlockStake(), 0, func(e *EntryPoint, opts *bind.TransactOptions) (core.Transaction, error) {
			return e.UnlockStake(t.Context(), opts, NewEntryPointRequest(DefaultEntryPointV08()))
		}},
		{"withdrawStake", withdrawStakeData, 0, func(e *EntryPoint, opts *bind.TransactOptions) (core.Transaction, error) {
			return e.WithdrawStake(t.Context(), opts, NewWithdrawStakeRequest(DefaultEntryPointV08(), beneficiary))
		}},
		{"withdrawTo", withdrawToData, 0, func(e *EntryPoint, opts *bind.TransactOptions) (core.Transaction, error) {
			return e.WithdrawTo(t.Context(), opts, NewWithdrawToRequest(DefaultEntryPointV08(), beneficiary, big.NewInt(1000)))
		}},
		{"incrementNonce", incrementNonceData, 0, func(e *EntryPoint, opts *bind.TransactOptions) (core.Transaction, error) {
			return e.IncrementNonce(t.Context(), opts, NewIncrementNonceRequest(DefaultEntryPointV08(), big.NewInt(5)))
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
				WithChainID(big.NewInt(11155111)).
				WithNonce(7).
				WithGasLimit(500_000).
				WithGasFeeCap(big.NewInt(30_000_000_000)).
				WithGasTipCap(big.NewInt(1_000_000_000))

			var raw []byte
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				require.Equal(t, rpc.MethodETHSendRawTransaction, e.Method)
				params, ok := e.Params.([]any)
				require.True(t, ok)
				require.Len(t, params, 1)
				rawHex, ok := params[0].(string)
				require.True(t, ok)
				raw, err = encoding.Hex.Decode(rawHex)
				require.NoError(t, err)
				*e.Result.(*string) = core.Keccak256(raw).String()
				return nil
			}).Once()

			signed, err := tc.send(New(c), bind.NewTransactOptions(key, tmpl))
			require.NoError(t, err)
			hash, err := signed.Hash()
			require.NoError(t, err)
			require.True(t, hash.Equal(core.Keccak256(raw)))
			require.Equal(t, uint64(7), signed.AddressNonce())

			decoded, err := core.DecodeTransaction(raw)
			require.NoError(t, err)
			dyn, ok := decoded.(*core.DynamicFeeTx)
			require.True(t, ok)
			require.Equal(t, int64(11155111), dyn.ChainID.Int64())
			require.True(t, dyn.To.Equal(DefaultEntryPointV08()))
			require.Equal(t, tc.value, dyn.Value.Int64())
			require.Equal(t, tc.calldata, dyn.Data)
			from, err := decoded.Sender()
			require.NoError(t, err)
			require.True(t, from.Equal(bundler))
		})
	}
}

func TestHandleOpsCalldataDecodesBack(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	beneficiary := types.MustNewAddressFromHex("0x3C44CdDdB6a900fa2b585dd299e03d12FA4293BC")
	ops := []UserOperation{
		{
			Sender:               types.MustNewAddressFromHex("0x70997970C51812dc3A010C7d01b50e0d17dc79C8"),
			Nonce:                big.NewInt(0),
			Factory:              types.MustNewAddressFromHex("0x7702000000000000000000000000000000000000"),
			FactoryData:          []byte{0xc4, 0xd6, 0x6d, 0xe8},
			CallData:             []byte{0xb6, 0x1d, 0x27, 0xf6},
			CallGasLimit:         big.NewInt(80000),
			VerificationGasLimit: big.NewInt(150000),
			PreVerificationGas:   big.NewInt(55000),
			MaxFeePerGas:         big.NewInt(30000000000),
			MaxPriorityFeePerGas: big.NewInt(1000000000),
			Signature:            make([]byte, 65),
		},
		{
			Sender:                        types.MustNewAddressFromHex("0x90F79bf6EB2c4f870365E785982E1f101E93b906"),
			Nonce:                         big.NewInt(1),
			Factory:                       types.MustNewAddressFromHex("0x13E9ed32155810FDbd067D4522C492D6f68E5944"),
			FactoryData:                   []byte{0x5f, 0xbf, 0xb9, 0xcf},
			CallGasLimit:                  new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), MaxGasValueBits), big.NewInt(1)),
			VerificationGasLimit:          big.NewInt(1),
			PreVerificationGas:            big.NewInt(2),
			MaxFeePerGas:                  big.NewInt(3),
			MaxPriorityFeePerGas:          big.NewInt(4),
			Paymaster:                     types.MustNewAddressFromHex("0x888888888888Ec68A58AB8094Cc1AD20Ba3D2402"),
			PaymasterVerificationGasLimit: big.NewInt(5),
			PaymasterPostOpGasLimit:       big.NewInt(6),
			PaymasterData:                 []byte{0xff},
		},
	}

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(11155111)).
		WithNonce(1).
		WithGasLimit(1_000_000).
		WithGasFeeCap(big.NewInt(2)).
		WithGasTipCap(big.NewInt(1))

	var raw []byte
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		raw, err = encoding.Hex.Decode(e.Params.([]any)[0].(string))
		require.NoError(t, err)
		*e.Result.(*string) = core.Keccak256(raw).String()
		return nil
	}).Once()

	_, err = NewEntryPointWriter(c).HandleOps(t.Context(), bind.NewTransactOptions(key, tmpl), NewHandleOpsRequest(DefaultEntryPointV08(), ops, beneficiary))
	require.NoError(t, err)

	decoded, err := core.DecodeTransaction(raw)
	require.NoError(t, err)
	dyn, ok := decoded.(*core.DynamicFeeTx)
	require.True(t, ok)
	packed, gotBeneficiary, err := DecodeHandleOps(dyn.Data)
	require.NoError(t, err)
	require.True(t, gotBeneficiary.Equal(beneficiary))
	require.Len(t, packed, 2)
	for i := range ops {
		want, err := ops[i].Pack()
		require.NoError(t, err)
		require.True(t, want.Sender.Equal(packed[i].Sender))
		require.Zero(t, want.Nonce.Cmp(packed[i].Nonce))
		require.Equal(t, want.InitCode, packed[i].InitCode)
		require.Equal(t, want.CallData, packed[i].CallData)
		require.Equal(t, want.AccountGasLimits, packed[i].AccountGasLimits)
		require.Zero(t, want.PreVerificationGas.Cmp(packed[i].PreVerificationGas))
		require.Equal(t, want.GasFees, packed[i].GasFees)
		require.Equal(t, want.PaymasterAndData, packed[i].PaymasterAndData)
		require.Equal(t, want.Signature, packed[i].Signature)
		got, err := packed[i].Unpack()
		require.NoError(t, err)
		require.Equal(t, ops[i].Sender.String(), got.Sender.String())
		require.Zero(t, ops[i].CallGasLimit.Cmp(got.CallGasLimit))
		require.Equal(t, ops[i].Factory.String(), got.Factory.String())
		require.Equal(t, ops[i].FactoryData, got.FactoryData)
	}
	require.True(t, packed[0].InitCode[0] == 0x77 && packed[0].InitCode[1] == 0x02)
	require.Len(t, packed[1].PaymasterAndData, PaymasterDataOffset+1)
}

func TestWritesMapEstimateRevertToSentinel(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	account := types.MustNewAddressFromHex("0x70997970C51812dc3A010C7d01b50e0d17dc79C8")
	op := UserOperation{
		Sender:               account,
		Nonce:                big.NewInt(0),
		CallGasLimit:         big.NewInt(0),
		VerificationGasLimit: big.NewInt(0),
		PreVerificationGas:   big.NewInt(0),
		MaxFeePerGas:         big.NewInt(0),
		MaxPriorityFeePerGas: big.NewInt(0),
	}

	for _, tc := range []struct {
		name string
		e    *abi.Error
		args []any
		want []error
		send func(e *EntryPoint, opts *bind.TransactOptions) (core.Transaction, error)
	}{
		{"handleOps AA25", errFailedOp, []any{big.NewInt(0), "AA25 invalid account nonce"}, []error{ErrFailedOp, ErrInvalidAccountNonce}, func(e *EntryPoint, opts *bind.TransactOptions) (core.Transaction, error) {
			return e.HandleOps(t.Context(), opts, NewHandleOpsRequest(DefaultEntryPointV08(), []UserOperation{op}, account))
		}},
		{"handleOps AA23 with revert", errFailedOpWithRevert, []any{big.NewInt(1), "AA23 reverted", []byte{0xde, 0xad}}, []error{ErrFailedOp, ErrAccountReverted}, func(e *EntryPoint, opts *bind.TransactOptions) (core.Transaction, error) {
			return e.HandleOps(t.Context(), opts, NewHandleOpsRequest(DefaultEntryPointV08(), []UserOperation{op, op}, account))
		}},
		{"handleOps AA90", errFailedOp, []any{big.NewInt(0), "AA90 invalid beneficiary"}, []error{ErrFailedOp, ErrInvalidBeneficiary}, func(e *EntryPoint, opts *bind.TransactOptions) (core.Transaction, error) {
			return e.HandleOps(t.Context(), opts, NewHandleOpsRequest(DefaultEntryPointV08(), []UserOperation{op}, account))
		}},
		{"handleOps reentrancy", errReentrantCall, nil, []error{ErrReentrantCall}, func(e *EntryPoint, opts *bind.TransactOptions) (core.Transaction, error) {
			return e.HandleOps(t.Context(), opts, NewHandleOpsRequest(DefaultEntryPointV08(), []UserOperation{op}, account))
		}},
		{"handleAggregatedOps signature", errSignatureValidationFailed, []any{account}, []error{ErrSignatureValidationFailed}, func(e *EntryPoint, opts *bind.TransactOptions) (core.Transaction, error) {
			return e.HandleAggregatedOps(t.Context(), opts, NewHandleAggregatedOpsRequest(DefaultEntryPointV08(), []UserOpsPerAggregator{{UserOps: []UserOperation{op}, Aggregator: account}}, account))
		}},
		{"addStake no delay", errReason, []any{"must specify unstake delay"}, []error{ErrUnstakeDelayRequired}, func(e *EntryPoint, opts *bind.TransactOptions) (core.Transaction, error) {
			return e.AddStake(t.Context(), opts, NewAddStakeRequest(DefaultEntryPointV08(), 0))
		}},
		{"addStake decrease", errReason, []any{"cannot decrease unstake time"}, []error{ErrCannotDecreaseUnstakeTime}, func(e *EntryPoint, opts *bind.TransactOptions) (core.Transaction, error) {
			return e.AddStake(t.Context(), opts, NewAddStakeRequest(DefaultEntryPointV08(), 1))
		}},
		{"addStake zero", errReason, []any{"no stake specified"}, []error{ErrNoStakeSpecified}, func(e *EntryPoint, opts *bind.TransactOptions) (core.Transaction, error) {
			return e.AddStake(t.Context(), opts, NewAddStakeRequest(DefaultEntryPointV08(), 60))
		}},
		{"unlockStake not staked", errReason, []any{"not staked"}, []error{ErrNotStaked}, func(e *EntryPoint, opts *bind.TransactOptions) (core.Transaction, error) {
			return e.UnlockStake(t.Context(), opts, NewEntryPointRequest(DefaultEntryPointV08()))
		}},
		{"unlockStake twice", errReason, []any{"already unstaking"}, []error{ErrAlreadyUnstaking}, func(e *EntryPoint, opts *bind.TransactOptions) (core.Transaction, error) {
			return e.UnlockStake(t.Context(), opts, NewEntryPointRequest(DefaultEntryPointV08()))
		}},
		{"withdrawStake empty", errReason, []any{"No stake to withdraw"}, []error{ErrNoStakeToWithdraw}, func(e *EntryPoint, opts *bind.TransactOptions) (core.Transaction, error) {
			return e.WithdrawStake(t.Context(), opts, NewWithdrawStakeRequest(DefaultEntryPointV08(), account))
		}},
		{"withdrawStake locked", errReason, []any{"must call unlockStake() first"}, []error{ErrStakeNotUnlocked}, func(e *EntryPoint, opts *bind.TransactOptions) (core.Transaction, error) {
			return e.WithdrawStake(t.Context(), opts, NewWithdrawStakeRequest(DefaultEntryPointV08(), account))
		}},
		{"withdrawStake early", errReason, []any{"Stake withdrawal is not due"}, []error{ErrStakeWithdrawalNotDue}, func(e *EntryPoint, opts *bind.TransactOptions) (core.Transaction, error) {
			return e.WithdrawStake(t.Context(), opts, NewWithdrawStakeRequest(DefaultEntryPointV08(), account))
		}},
		{"withdrawStake send failed", errReason, []any{"failed to withdraw stake"}, []error{ErrStakeWithdrawFailed}, func(e *EntryPoint, opts *bind.TransactOptions) (core.Transaction, error) {
			return e.WithdrawStake(t.Context(), opts, NewWithdrawStakeRequest(DefaultEntryPointV08(), account))
		}},
		{"withdrawTo too large", errReason, []any{"Withdraw amount too large"}, []error{ErrWithdrawAmountTooLarge}, func(e *EntryPoint, opts *bind.TransactOptions) (core.Transaction, error) {
			return e.WithdrawTo(t.Context(), opts, NewWithdrawToRequest(DefaultEntryPointV08(), account, big.NewInt(1)))
		}},
		{"withdrawTo send failed", errReason, []any{"failed to withdraw"}, []error{ErrWithdrawFailed}, func(e *EntryPoint, opts *bind.TransactOptions) (core.Transaction, error) {
			return e.WithdrawTo(t.Context(), opts, NewWithdrawToRequest(DefaultEntryPointV08(), account, big.NewInt(1)))
		}},
		{"depositTo overflow", errReason, []any{"stake overflow"}, []error{ErrStakeOverflow}, func(e *EntryPoint, opts *bind.TransactOptions) (core.Transaction, error) {
			return e.DepositTo(t.Context(), opts, NewDepositToRequest(DefaultEntryPointV08(), account))
		}},
		{"incrementNonce unknown", errReason, []any{"nope"}, []error{ErrUnknown}, func(e *EntryPoint, opts *bind.TransactOptions) (core.Transaction, error) {
			return e.IncrementNonce(t.Context(), opts, NewIncrementNonceRequest(DefaultEntryPointV08(), big.NewInt(0)))
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sel := tc.e.Selector()
			revert := append([]byte{}, sel[:]...)
			if len(tc.args) > 0 {
				args, err := abi.Pack(tc.e.Inputs(), tc.args...)
				require.NoError(t, err)
				revert = append(revert, args...)
			}

			tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
				WithChainID(big.NewInt(11155111)).
				WithNonce(7).
				WithGasFeeCap(big.NewInt(30_000_000_000)).
				WithGasTipCap(big.NewInt(1_000_000_000))

			c := mocks.NewClient(t)
			c.EXPECT().Batch(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, elems rpc.Elements) error {
				require.Equal(t, 1, elems.Len())
				require.Equal(t, rpc.MethodETHEstimateGas, elems.GetMethod(0))
				return fmt.Errorf("rpc: %s: %w", rpc.MethodETHEstimateGas, &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"` + encoding.Hex.EncodePrefixed(revert) + `"`)})
			}).Once()

			signed, err := tc.send(New(c), bind.NewTransactOptions(key, tmpl))
			for _, want := range tc.want {
				require.ErrorIs(t, err, want)
			}
			rpcErr, ok := errors.AsType[*rpc.ResponseError](err)
			require.True(t, ok)
			require.Equal(t, 3, rpcErr.Code)
			require.Nil(t, signed)
		})
	}
}

func TestWritesRejectInvalidRequestAndOptions(t *testing.T) {
	e := NewEntryPointWriter(mocks.NewClient(t))
	account := types.MustNewAddressFromHex("0x70997970C51812dc3A010C7d01b50e0d17dc79C8")

	for _, tc := range []struct {
		name string
		msg  string
		send func() (core.Transaction, error)
	}{
		{"handleOps", "erc4337: handleOps: invalid request: ops is empty", func() (core.Transaction, error) {
			return e.HandleOps(t.Context(), nil, NewHandleOpsRequest(DefaultEntryPointV08(), nil, account))
		}},
		{"handleOps op", "erc4337: handleOps: ops[0]: invalid request: sender is nil or zero", func() (core.Transaction, error) {
			return e.HandleOps(t.Context(), nil, NewHandleOpsRequest(DefaultEntryPointV08(), []UserOperation{{}}, account))
		}},
		{"handleAggregatedOps", "erc4337: handleAggregatedOps: invalid request: ops per aggregator[0].aggregator is nil", func() (core.Transaction, error) {
			return e.HandleAggregatedOps(t.Context(), nil, NewHandleAggregatedOpsRequest(DefaultEntryPointV08(), []UserOpsPerAggregator{{}}, account))
		}},
		{"depositTo", "erc4337: depositTo: invalid request: account is nil or zero", func() (core.Transaction, error) {
			return e.DepositTo(t.Context(), nil, NewDepositToRequest(DefaultEntryPointV08(), nil))
		}},
		{"addStake", "erc4337: addStake: invalid request: contract is nil or zero", func() (core.Transaction, error) {
			return e.AddStake(t.Context(), nil, NewAddStakeRequest(nil, 1))
		}},
		{"unlockStake", "erc4337: unlockStake: invalid request: contract is nil or zero", func() (core.Transaction, error) {
			return e.UnlockStake(t.Context(), nil, NewEntryPointRequest(nil))
		}},
		{"withdrawStake", "erc4337: withdrawStake: invalid request: withdraw address is nil or zero", func() (core.Transaction, error) {
			return e.WithdrawStake(t.Context(), nil, NewWithdrawStakeRequest(DefaultEntryPointV08(), nil))
		}},
		{"withdrawTo", "erc4337: withdrawTo: invalid request: withdraw amount is nil or out of uint256 range", func() (core.Transaction, error) {
			return e.WithdrawTo(t.Context(), nil, NewWithdrawToRequest(DefaultEntryPointV08(), account, big.NewInt(-1)))
		}},
		{"incrementNonce", "erc4337: incrementNonce: invalid request: key is nil or out of uint192 range", func() (core.Transaction, error) {
			return e.IncrementNonce(t.Context(), nil, NewIncrementNonceRequest(DefaultEntryPointV08(), nil))
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			signed, err := tc.send()
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			require.EqualError(t, err, tc.msg)
			require.Nil(t, signed)
		})
	}

	signed, err := e.UnlockStake(t.Context(), nil, NewEntryPointRequest(DefaultEntryPointV08()))
	require.ErrorIs(t, err, bind.ErrInvalidOptions)
	require.ErrorContains(t, err, "erc4337: unlockStake: ")
	require.Nil(t, signed)
}

func TestCallsPropagateContext(t *testing.T) {
	type marker struct{}
	ctx := context.WithValue(t.Context(), marker{}, "erc4337")
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(got context.Context, e rpc.Element) error {
		require.Equal(t, "erc4337", got.Value(marker{}))
		if e.Method == rpc.MethodETHSendRawTransaction {
			raw, err := encoding.Hex.Decode(e.Params.([]any)[0].(string))
			require.NoError(t, err)
			*e.Result.(*string) = core.Keccak256(raw).String()
			return nil
		}
		return &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x6ca7b80600000000000000000000000090f79bf6eb2c4f870365e785982e1f101e93b906"`)}
	}).Twice()

	_, err = NewEntryPointReader(c).GetSenderAddress(ctx, nil, NewGetSenderAddressRequest(DefaultEntryPointV08(), make([]byte, 20)))
	require.NoError(t, err)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(11155111)).
		WithNonce(1).
		WithGasLimit(100_000).
		WithGasFeeCap(big.NewInt(2)).
		WithGasTipCap(big.NewInt(1))
	_, err = NewEntryPointWriter(c).IncrementNonce(ctx, bind.NewTransactOptions(key, tmpl), NewIncrementNonceRequest(DefaultEntryPointV08(), big.NewInt(1)))
	require.NoError(t, err)
}

func TestWritesReturnSignedTxOnBroadcastFailure(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	account := types.MustNewAddressFromHex("0x70997970C51812dc3A010C7d01b50e0d17dc79C8")

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(11155111)).
		WithNonce(9).
		WithGasLimit(300_000).
		WithGasFeeCap(big.NewInt(30_000_000_000)).
		WithGasTipCap(big.NewInt(1_000_000_000))

	var raw []byte
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		if e.Method == rpc.MethodETHGetTransactionByHash {
			return nil
		}
		raw, err = encoding.Hex.Decode(e.Params.([]any)[0].(string))
		require.NoError(t, err)
		return &rpc.ResponseError{Code: -32000, Message: "nonce too low"}
	}).Twice()

	signed, err := NewEntryPointWriter(c).HandleOps(t.Context(), bind.NewTransactOptions(key, tmpl), NewHandleOpsRequest(DefaultEntryPointV08(), []UserOperation{{
		Sender:               account,
		Nonce:                big.NewInt(0),
		CallGasLimit:         big.NewInt(0),
		VerificationGasLimit: big.NewInt(0),
		PreVerificationGas:   big.NewInt(0),
		MaxFeePerGas:         big.NewInt(0),
		MaxPriorityFeePerGas: big.NewInt(0),
	}}, account))
	require.ErrorContains(t, err, "erc4337: handleOps: ")
	require.ErrorContains(t, err, "nonce too low")
	require.NotErrorIs(t, err, ErrUnknown)
	require.NotErrorIs(t, err, ErrFailedOp)
	require.NotNil(t, signed)
	require.Equal(t, uint64(9), signed.AddressNonce())
	signedHash, err := signed.Hash()
	require.NoError(t, err)
	require.True(t, signedHash.Equal(core.Keccak256(raw)))
}

func TestSimulateCallsOverrideEntryPointCode(t *testing.T) {
	account := types.MustNewAddressFromHex("0x70997970C51812dc3A010C7d01b50e0d17dc79C8")
	delegate := types.MustNewAddressFromHex("0x4Cd241E8d1510e30b2076397afc7508Ae59C66c9")
	op := UserOperation{
		Sender:               account,
		Nonce:                big.NewInt(7),
		Factory:              EIP7702Marker(),
		CallData:             []byte{0xb6, 0x1d, 0x27, 0xf6},
		CallGasLimit:         big.NewInt(80000),
		VerificationGasLimit: big.NewInt(150000),
		PreVerificationGas:   big.NewInt(55000),
		MaxFeePerGas:         big.NewInt(30000000000),
		MaxPriorityFeePerGas: big.NewInt(1000000000),
		Signature:            []byte{0x12, 0x34},
	}
	override := rpc.NewStateOverride().WithCode(account, append([]byte{0xef, 0x01, 0x00}, delegate.Bytes()...))
	before, err := json.Marshal(override)
	require.NoError(t, err)
	validationData, err := EncodeSimulateValidation(&op)
	require.NoError(t, err)
	handleOpData, err := EncodeSimulateHandleOp(&op, delegate, []byte{0x01})
	require.NoError(t, err)
	wantOverride := `{"0x4337084d9e255ff0702461cf8895ce9e3b5ff108":{"code":"` + encoding.Hex.EncodePrefixed(EntryPointSimulationsCode()) + `"},` +
		`"0x70997970c51812dc3a010c7d01b50e0d17dc79c8":{"code":"0xef01004cd241e8d1510e30b2076397afc7508ae59c66c9"}}`

	c := mocks.NewClient(t)
	for _, tc := range []struct {
		calldata []byte
		result   string
	}{
		{validationData, "0x0000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000014000000000000000000000000000000000000000000000000000000000000003e8000000000000000000000000000000000000000000000000000000000001518000000000000000000000000000000000000000000000000000000000000007d0000000000000000000000000000000000000000000000000000000000002a3000000000000000000000000000000000000000000000000000000000000000bb8000000000000000000000000000000000000000000000000000000000003f48000000000000000000000000090f79bf6eb2c4f870365e785982e1f101e93b9060000000000000000000000000000000000000000000000000000000000000fa000000000000000000000000000000000000000000000000000000000000546000000000000000000000000000000000000000000000000000000000000034ea000000000000000000000000000000000000000000000000000020f81c5f840000000000000000000000000000000000000000000000000000000000000000001010000000000000000000000000000000000000000000000000000000000000100000000000000000000000000000000000000000000000000000000000000a00000000000000000000000000000000000000000000000000000000000000003c0ffee0000000000000000000000000000000000000000000000000000000000"},
		{handleOpData, "0x000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000330200000000000000000000000000000000000000000000000000000c9140fb4400000000000000000000000000000000000000000000000000000000000000000010000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000100000000000000000000000000000000000000000000000000000000000000c000000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000001"},
	} {
		c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
			require.Equal(t, rpc.MethodETHCall, e.Method)
			params, ok := e.Params.([]any)
			require.True(t, ok)
			require.Len(t, params, 3)
			call, ok := params[0].(*rpc.CallArgs)
			require.True(t, ok)
			require.Equal(t, DefaultEntryPointV08().String(), call.To)
			require.Equal(t, account.String(), call.From)
			require.Equal(t, encoding.Hex.EncodePrefixed(tc.calldata), call.Data)
			require.Equal(t, "0x10", params[1])
			got, err := json.Marshal(params[2])
			require.NoError(t, err)
			require.JSONEq(t, wantOverride, string(got))
			*e.Result.(*string) = tc.result
			return nil
		}).Once()
	}

	opts := bind.NewCallOptions().WithBlock("0x10").WithFrom(account).WithStateOverride(override)
	validation, err := NewEntryPointSimulatorReader(c).SimulateValidation(t.Context(), opts, NewSimulateValidationRequest(DefaultEntryPointV08(), &op))
	require.NoError(t, err)
	require.Equal(t, "216736", validation.ReturnInfo.PreOpGas.String())
	require.Equal(t, "0x90F79bf6EB2c4f870365E785982E1f101E93b906", validation.AggregatorInfo.Aggregator.String())

	execution, err := NewEntryPointSimulatorReader(c).SimulateHandleOp(t.Context(), opts, NewSimulateHandleOpRequest(DefaultEntryPointV08(), &op, delegate, []byte{0x01}))
	require.NoError(t, err)
	require.Equal(t, "208928 221088000000000 true", fmt.Sprint(execution.PreOpGas, execution.Paid, execution.TargetSuccess))

	after, err := json.Marshal(override)
	require.NoError(t, err)
	require.Equal(t, string(before), string(after))
	require.Same(t, override, opts.StateOverride)
}

func TestSimulateCallsMapRevertsAndRejectInvalid(t *testing.T) {
	account := types.MustNewAddressFromHex("0x70997970C51812dc3A010C7d01b50e0d17dc79C8")
	op := UserOperation{
		Sender:               account,
		Nonce:                big.NewInt(0),
		CallGasLimit:         big.NewInt(0),
		VerificationGasLimit: big.NewInt(0),
		PreVerificationGas:   big.NewInt(0),
		MaxFeePerGas:         big.NewInt(0),
		MaxPriorityFeePerGas: big.NewInt(0),
	}
	aa21 := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x220266b600000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000040000000000000000000000000000000000000000000000000000000000000001741413231206469646e2774207061792070726566756e64000000000000000000"`)}

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(aa21).Twice()
	validation, err := NewEntryPointSimulatorReader(c).SimulateValidation(t.Context(), nil, NewSimulateValidationRequest(DefaultEntryPointV08(), &op))
	require.ErrorIs(t, err, ErrFailedOp)
	require.ErrorIs(t, err, ErrPrefundNotPaid)
	require.ErrorContains(t, err, "erc4337: simulateValidation: ")
	require.Nil(t, validation)
	execution, err := NewEntryPointSimulatorReader(c).SimulateHandleOp(t.Context(), nil, NewSimulateHandleOpRequest(DefaultEntryPointV08(), &op, nil, nil))
	require.ErrorIs(t, err, ErrPrefundNotPaid)
	require.ErrorContains(t, err, "erc4337: simulateHandleOp: ")
	require.Nil(t, execution)

	c = mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		*e.Result.(*string) = "0x1234"
		return nil
	}).Twice()
	_, err = NewEntryPointSimulatorReader(c).SimulateValidation(t.Context(), nil, NewSimulateValidationRequest(DefaultEntryPointV08(), &op))
	require.ErrorContains(t, err, "erc4337: simulateValidation: erc4337: decodeSimulateValidation: ")
	_, err = NewEntryPointSimulatorReader(c).SimulateHandleOp(t.Context(), nil, NewSimulateHandleOpRequest(DefaultEntryPointV08(), &op, nil, nil))
	require.ErrorContains(t, err, "erc4337: simulateHandleOp: erc4337: decodeSimulateHandleOp: ")

	e := NewEntryPointSimulatorReader(mocks.NewClient(t))
	_, err = e.SimulateValidation(t.Context(), nil, NewSimulateValidationRequest(nil, &op))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.EqualError(t, err, "erc4337: simulateValidation: invalid request: contract is nil")
	_, err = e.SimulateHandleOp(t.Context(), nil, NewSimulateHandleOpRequest(DefaultEntryPointV08(), &op, nil, []byte{0x01}))
	require.EqualError(t, err, "erc4337: simulateHandleOp: invalid request: target call data is set without a target")
	_, err = e.EstimateUserOperationGas(t.Context(), nil, NewEstimateUserOperationGasRequest(DefaultEntryPointV08(), &UserOperation{Sender: account, Nonce: big.NewInt(0)}, nil, false))
	require.EqualError(t, err, "erc4337: estimateUserOperationGas: op: invalid request: max fee per gas is nil or out of uint120 range")
	_, err = e.SimulateValidation(t.Context(), bind.NewCallOptions().WithStateOverride(rpc.NewStateOverride().WithBalance(nil, big.NewInt(1))), NewSimulateValidationRequest(DefaultEntryPointV08(), &op))
	require.ErrorIs(t, err, bind.ErrInvalidOptions)
}

func TestEstimateUserOperationGasFlows(t *testing.T) {
	sender := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	delegate := types.MustNewAddressFromHex("0x4Cd241E8d1510e30b2076397afc7508Ae59C66c9")
	factory := types.MustNewAddressFromHex("0x13E9ed32155810FDbd067D4522C492D6f68E5944")
	signature := make([]byte, 65)
	signature[31], signature[63], signature[64] = 1, 1, 27
	callData := []byte{0xb6, 0x1d, 0x27, 0xf6, 0x01}
	validationResult := "0x0000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000014000000000000000000000000000000000000000000000000000000000000003e8000000000000000000000000000000000000000000000000000000000001518000000000000000000000000000000000000000000000000000000000000007d0000000000000000000000000000000000000000000000000000000000002a3000000000000000000000000000000000000000000000000000000000000000bb8000000000000000000000000000000000000000000000000000000000003f48000000000000000000000000090f79bf6eb2c4f870365e785982e1f101e93b9060000000000000000000000000000000000000000000000000000000000000fa000000000000000000000000000000000000000000000000000000000000546000000000000000000000000000000000000000000000000000000000000034ea000000000000000000000000000000000000000000000000000020f81c5f840000000000000000000000000000000000000000000000000000000000000000001010000000000000000000000000000000000000000000000000000000000000100000000000000000000000000000000000000000000000000000000000000a00000000000000000000000000000000000000000000000000000000000000003c0ffee0000000000000000000000000000000000000000000000000000000000"
	executionResult := "0x000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000330200000000000000000000000000000000000000000000000000000c9140fb4400000000000000000000000000000000000000000000000000000000000000000010000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000100000000000000000000000000000000000000000000000000000000000000c000000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000001"
	boom := "0x00000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000040000000000000000000000000000000000000000000000000000000000000006408c379a000000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000004626f6f6d0000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000"
	designator := rpc.NewStateOverride().WithCode(sender, append([]byte{0xef, 0x01, 0x00}, delegate.Bytes()...))
	callerOverride, err := json.Marshal(designator)
	require.NoError(t, err)
	hintOverride, err := json.Marshal(designator.Clone().WithBalance(sender, new(big.Int).Lsh(big.NewInt(1), 128)))
	require.NoError(t, err)
	inputTypes := abi.NewTypes(packedUserOperationType, abi.Address, abi.Bytes)

	for _, tc := range []struct {
		name          string
		factory       bool
		executeUserOp bool
		estimateGas   func() (string, error)
		threshold     uint64
		mode          string
		wantLow       uint64
		wantHigh      uint64
		wantCalls     int
		wantIs        []error
		wantMsg       string
	}{
		{"hint succeeds", false, false, func() (string, error) { return "0x5ce9", nil }, 2785, "ok", 2785, 2785, 3, nil, ""},
		{"hint fails then search", false, false, func() (string, error) { return "0x5ce9", nil }, 4321, "ok", 4321, 4321 + callGasTolerance, 0, nil, ""},
		{"hint below base gas", false, false, func() (string, error) { return "0x5208", nil }, 0, "ok", 0, 0, 3, nil, ""},
		{"hint above ceiling", false, false, func() (string, error) { return "0xa82ac8", nil }, 10_000, "ok", EstimationGasLimit, EstimationGasLimit, 3, nil, ""},
		{"hint above ceiling reverts", false, false, func() (string, error) { return "0xa82ac8", nil }, EstimationGasLimit + 1, "ok", 0, 0, 3, []error{ErrUserOperationReverted, ErrUnknown}, "erc4337: estimateUserOperationGas: user operation reverted: at call gas limit 10000000: "},
		{"executeUserOp search", false, true, nil, 4321, "ok", 4321, 4321 + callGasTolerance, 0, nil, ""},
		{"factory search", true, false, nil, 61234, "ok", 61234, 61234 + callGasTolerance, 0, nil, ""},
		{"factory reverts at ceiling", true, false, nil, EstimationGasLimit + 1, "ok", 0, 0, 2, []error{ErrUserOperationReverted, ErrUnknown}, "erc4337: estimateUserOperationGas: user operation reverted: "},
		{"factory no event", true, false, nil, 0, "noevent", 0, 0, 2, []error{rpc.ErrInvalidResponse}, "erc4337: estimateUserOperationGas: simulateHandleOp: rpc: invalid response: no UserOperationEvent for 0x1111111111111111111111111111111111111111 nonce 0"},
		{"factory other nonce", true, false, nil, 0, "othernonce", 0, 0, 2, []error{rpc.ErrInvalidResponse}, "erc4337: estimateUserOperationGas: simulateHandleOp: rpc: invalid response: no UserOperationEvent for 0x1111111111111111111111111111111111111111 nonce 0"},
		{"factory duplicate event", true, false, nil, 0, "duplicate", 0, 0, 2, []error{rpc.ErrInvalidResponse}, "erc4337: estimateUserOperationGas: simulateHandleOp: rpc: invalid response: more than one UserOperationEvent for 0x1111111111111111111111111111111111111111 nonce 0"},
		{"factory reason of another op", true, false, nil, EstimationGasLimit + 1, "otherreason", 0, 0, 2, []error{ErrUserOperationReverted, ErrUnknown}, "erc4337: estimateUserOperationGas: user operation reverted: at call gas limit 10000000: unknown revert: 0x"},
		{"factory outer revert", true, false, nil, 0, "outer", 0, 0, 2, []error{ErrFailedOp, ErrAccountReverted}, "erc4337: estimateUserOperationGas: simulateHandleOp: "},
		{"estimateGas revert data", false, false, func() (string, error) {
			return "", &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x08c379a000000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000004626f6f6d00000000000000000000000000000000000000000000000000000000"`)}
		}, 0, "ok", 0, 0, 2, []error{ErrUserOperationReverted, ErrUnknown}, "erc4337: estimateUserOperationGas: user operation reverted: "},
		{"estimateGas revert empty", false, false, func() (string, error) {
			return "", &rpc.ResponseError{Code: 3, Message: "execution reverted"}
		}, 0, "ok", 0, 0, 2, []error{ErrUserOperationReverted}, "erc4337: estimateUserOperationGas: user operation reverted: rpc error 3: execution reverted"},
		{"estimateGas node error", false, false, func() (string, error) {
			return "", &rpc.ResponseError{Code: -32000, Message: "header not found"}
		}, 0, "ok", 0, 0, 2, nil, "erc4337: estimateUserOperationGas: callGasLimit: rpc error -32000: header not found"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			op := &UserOperation{
				Sender:               sender,
				Nonce:                big.NewInt(0),
				Factory:              EIP7702Marker(),
				CallData:             callData,
				MaxFeePerGas:         big.NewInt(2000000000),
				MaxPriorityFeePerGas: big.NewInt(1000000000),
				Signature:            signature,
			}
			if tc.executeUserOp {
				op.CallData = append([]byte{0x8d, 0xd7, 0x71, 0x2f}, callData...)
			}
			if tc.factory {
				op.Factory = factory
				op.FactoryData = []byte{0x5f, 0xbf, 0xb9, 0xcf}
			}
			calls, heads := 0, 0
			head := uint64(0x20)
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				n := head
				head++
				if e.Method == rpc.MethodETHBlockNumber {
					heads++
					*e.Result.(*string) = encoding.Hex.EncodeUint64(n)
					return nil
				}
				calls++
				params, ok := e.Params.([]any)
				require.True(t, ok)
				switch e.Method {
				case rpc.MethodETHCall:
					require.Equal(t, 1, calls)
					require.Len(t, params, 3)
					require.Equal(t, "0x20", params[1])
					override, err := json.Marshal(params[2])
					require.NoError(t, err)
					require.Contains(t, string(override), `"0x4337084d9e255ff0702461cf8895ce9e3b5ff108":{"code":"0x608060405260043610`)
					require.Contains(t, string(override), `"0x1111111111111111111111111111111111111111":{"balance":"0x100000000000000000000000000000000"`)
					call, ok := params[0].(*rpc.CallArgs)
					require.True(t, ok)
					data, err := encoding.Hex.Decode(call.Data)
					require.NoError(t, err)
					require.Equal(t, "c3bce009", encoding.Hex.Encode(data[:4]))
					*e.Result.(*string) = validationResult
					return nil
				case rpc.MethodETHEstimateGas:
					require.False(t, tc.factory)
					require.False(t, tc.executeUserOp)
					require.Equal(t, 2, calls)
					require.Len(t, params, 3)
					want := rpc.NewCallArgs(DefaultEntryPointV08().String(), "", encoding.Hex.EncodePrefixed(callData)).WithTo(sender.String())
					require.Equal(t, want, params[0])
					require.Equal(t, "0x20", params[1])
					override, err := json.Marshal(params[2])
					require.NoError(t, err)
					require.Equal(t, string(hintOverride), string(override))
					require.NotContains(t, string(override), `"0x4337084d9e255ff0702461cf8895ce9e3b5ff108"`)
					gas, err := tc.estimateGas()
					if err != nil {
						return err
					}
					*e.Result.(*string) = gas
					return nil
				case rpc.MethodETHSimulateV1:
					require.Equal(t, "0x20", params[1])
					payload, err := json.Marshal(params[0])
					require.NoError(t, err)
					require.Contains(t, string(payload), `"stateOverrides":{"0x1111111111111111111111111111111111111111":{"balance":"0x100000000000000000000000000000000"`)
					var request struct {
						BlockStateCalls []struct {
							Calls []map[string]string `json:"calls"`
						} `json:"blockStateCalls"`
					}
					require.NoError(t, json.Unmarshal(payload, &request))
					require.Len(t, request.BlockStateCalls, 1)
					require.Len(t, request.BlockStateCalls[0].Calls, 1)
					require.Equal(t, DefaultEntryPointV08().String(), request.BlockStateCalls[0].Calls[0]["to"])
					require.Equal(t, sender.String(), request.BlockStateCalls[0].Calls[0]["from"])
					data, err := encoding.Hex.Decode(request.BlockStateCalls[0].Calls[0]["data"])
					require.NoError(t, err)
					require.Equal(t, "97b2dcb9", encoding.Hex.Encode(data[:4]))
					fields, err := abi.Unpack(inputTypes, data[4:])
					require.NoError(t, err)
					packed, ok := fields[0].([]any)
					require.True(t, ok)
					limits, ok := packed[4].([]byte)
					require.True(t, ok)
					limit := new(big.Int).SetBytes(limits[16:]).Uint64()

					var response string
					switch tc.mode {
					case "outer":
						response = `[{"number":"0x11","hash":"0xabababababababababababababababababababababababababababababababab","parentHash":"0x4444444444444444444444444444444444444444444444444444444444444444","timestamp":"0x1","gasLimit":"0x1c9c380","gasUsed":"0x0","transactions":[],"calls":[{"status":"0x0","gasUsed":"0x1","returnData":"0x","error":{"code":3,"message":"execution reverted","data":"0x65c8fd4d0000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000006000000000000000000000000000000000000000000000000000000000000000a0000000000000000000000000000000000000000000000000000000000000000d4141323320726576657274656400000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000"}}]}]`
					case "othernonce", "duplicate":
						event := `{"address":"0x4337084D9E255Ff0702461CF8895CE9E3b5Ff108","topics":["0x49628fd1471006c1482da88028e9ce4dbb080b815c9b0344d39e5a8e6ec1419f","0x00000000000000000000000000000000000000000000000000000000000000aa","0x0000000000000000000000001111111111111111111111111111111111111111","0x0000000000000000000000000000000000000000000000000000000000000000"],"data":"0x0000000000000000000000000000000000000000000000000000000000000NONCE000000000000000000000000000000000000000000000000000000000000000100000000000000000000000000000000000000000000000000000000000000010000000000000000000000000000000000000000000000000000000000000001","blockNumber":"0x21","transactionHash":"0x00000000000000000000000000000000000000000000000000000000000000bb","logIndex":"0x1"}`
						logs := strings.ReplaceAll(event, "NONCE", "001")
						if tc.mode == "duplicate" {
							logs = strings.ReplaceAll(event, "NONCE", "000") + "," + strings.ReplaceAll(event, "NONCE", "000")
						}
						response = `[{"number":"0x11","hash":"0xabababababababababababababababababababababababababababababababab","parentHash":"0x4444444444444444444444444444444444444444444444444444444444444444","timestamp":"0x1","gasLimit":"0x1c9c380","gasUsed":"0x0","transactions":[],"calls":[{"status":"0x1","gasUsed":"0x1","returnData":"` + executionResult + `","logs":[` + logs + `]}]}]`
					case "noevent":
						response = `[{"number":"0x11","hash":"0xabababababababababababababababababababababababababababababababab","parentHash":"0x4444444444444444444444444444444444444444444444444444444444444444","timestamp":"0x1","gasLimit":"0x1c9c380","gasUsed":"0x0","transactions":[],"calls":[{"status":"0x1","gasUsed":"0x1","returnData":"` + executionResult + `","logs":[]}]}]`
					default:
						success := "0000000000000000000000000000000000000000000000000000000000000000"
						logs := ""
						reasonHash := "0x00000000000000000000000000000000000000000000000000000000000000aa"
						if tc.mode == "otherreason" {
							reasonHash = "0x00000000000000000000000000000000000000000000000000000000000000ab"
						}
						if limit >= tc.threshold {
							success = "0000000000000000000000000000000000000000000000000000000000000001"
						} else {
							logs = `{"address":"0x4337084D9E255Ff0702461CF8895CE9E3b5Ff108","topics":["0x1c4fada7374c0a9ee8841fc38afe82932dc0f8e69012e927f061a8bae611a201","` + reasonHash + `","0x0000000000000000000000001111111111111111111111111111111111111111"],"data":"` + boom + `","blockNumber":"0x21","transactionHash":"0x00000000000000000000000000000000000000000000000000000000000000bb","logIndex":"0x0"},`
						}
						logs += `{"address":"0x4337084D9E255Ff0702461CF8895CE9E3b5Ff108","topics":["0x49628fd1471006c1482da88028e9ce4dbb080b815c9b0344d39e5a8e6ec1419f","0x00000000000000000000000000000000000000000000000000000000000000aa","0x0000000000000000000000001111111111111111111111111111111111111111","0x0000000000000000000000000000000000000000000000000000000000000000"],"data":"0x0000000000000000000000000000000000000000000000000000000000000000` + success + `00000000000000000000000000000000000000000000000000000000000000010000000000000000000000000000000000000000000000000000000000000001","blockNumber":"0x21","transactionHash":"0x00000000000000000000000000000000000000000000000000000000000000bb","logIndex":"0x1"}`
						response = `[{"number":"0x11","hash":"0xabababababababababababababababababababababababababababababababab","parentHash":"0x4444444444444444444444444444444444444444444444444444444444444444","timestamp":"0x1","gasLimit":"0x1c9c380","gasUsed":"0x0","transactions":[],"calls":[{"status":"0x1","gasUsed":"0x1","returnData":"` + executionResult + `","logs":[` + logs + `]}]}]`
					}
					return json.Unmarshal([]byte(response), e.Result)
				}
				return fmt.Errorf("unexpected method %s", e.Method)
			})

			opts := bind.NewCallOptions().WithFrom(sender).WithStateOverride(designator)
			req := NewEstimateUserOperationGasRequest(DefaultEntryPointV08(), op, nil, true)
			req.VerificationGasUsed = tc.threshold
			got, err := NewEntryPointSimulatorReader(c).EstimateUserOperationGas(t.Context(), opts, req)
			require.Equal(t, 1, heads)
			require.Empty(t, opts.Block)
			after, marshalErr := json.Marshal(designator)
			require.NoError(t, marshalErr)
			require.Equal(t, string(callerOverride), string(after))
			require.Nil(t, op.CallGasLimit)
			require.Nil(t, op.VerificationGasLimit)
			require.Nil(t, op.PreVerificationGas)
			if tc.wantCalls != 0 {
				require.Equal(t, tc.wantCalls, calls)
			}
			if tc.wantMsg != "" {
				require.ErrorContains(t, err, tc.wantMsg)
				for _, target := range tc.wantIs {
					require.ErrorIs(t, err, target)
				}
				require.Nil(t, got)
				return
			}

			require.NoError(t, err)
			require.Equal(t, "216736", got.VerificationGasLimit.String())
			require.GreaterOrEqual(t, got.CallGasLimit.Uint64(), tc.wantLow)
			require.LessOrEqual(t, got.CallGasLimit.Uint64(), tc.wantHigh)
			priced := *op
			priced.VerificationGasLimit = got.VerificationGasLimit
			priced.CallGasLimit = got.CallGasLimit
			priced.PreVerificationGas = big.NewInt(21000)
			want, err := EstimatePreVerificationGas(&priced, DefaultPreVerificationGasConfig(), tc.threshold, true)
			require.NoError(t, err)
			require.Equal(t, want.String(), got.PreVerificationGas.String())
			require.Equal(t, tc.threshold, got.VerificationGasUsed)
		})
	}
}

func TestAggregatorCallsSendAndDecode(t *testing.T) {
	aggregator := types.MustNewAddressFromHex("0x5FbDB2315678afecb367f032d93F642f64180aa3")
	op := UserOperation{
		Sender:               types.MustNewAddressFromHex("0x70997970C51812dc3A010C7d01b50e0d17dc79C8"),
		Nonce:                big.NewInt(7),
		CallGasLimit:         big.NewInt(80000),
		VerificationGasLimit: big.NewInt(150000),
		PreVerificationGas:   big.NewInt(55000),
		MaxFeePerGas:         big.NewInt(30000000000),
		MaxPriorityFeePerGas: big.NewInt(1000000000),
	}
	validate, err := EncodeValidateSignatures([]UserOperation{op}, []byte{0xab, 0xcd})
	require.NoError(t, err)
	single, err := EncodeValidateUserOpSignature(&op)
	require.NoError(t, err)
	aggregate, err := EncodeAggregateSignatures([]UserOperation{op})
	require.NoError(t, err)

	c := mocks.NewClient(t)
	for _, want := range []struct {
		calldata []byte
		result   string
	}{{validate, "0x"}, {single, "0x00000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000002abcd000000000000000000000000000000000000000000000000000000000000"}, {aggregate, "0x00000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000002abcd000000000000000000000000000000000000000000000000000000000000"}} {
		c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
			require.Equal(t, rpc.MethodETHCall, e.Method)
			params, ok := e.Params.([]any)
			require.True(t, ok)
			call, ok := params[0].(*rpc.CallArgs)
			require.True(t, ok)
			require.Equal(t, aggregator.String(), call.To)
			require.Equal(t, encoding.Hex.EncodePrefixed(want.calldata), call.Data)
			*e.Result.(*string) = want.result
			return nil
		}).Once()
	}
	e := NewAggregatorReader(c)

	require.NoError(t, e.ValidateSignatures(t.Context(), nil, NewValidateSignaturesRequest(aggregator, []UserOperation{op}, []byte{0xab, 0xcd})))
	sig, err := e.ValidateUserOpSignature(t.Context(), nil, NewValidateUserOpSignatureRequest(aggregator, &op))
	require.NoError(t, err)
	require.Equal(t, []byte{0xab, 0xcd}, sig)
	sig, err = e.AggregateSignatures(t.Context(), nil, NewAggregateSignaturesRequest(aggregator, []UserOperation{op}))
	require.NoError(t, err)
	require.Equal(t, []byte{0xab, 0xcd}, sig)
}

func TestAggregatorCallsRejectAndMapReverts(t *testing.T) {
	aggregator := types.MustNewAddressFromHex("0x5FbDB2315678afecb367f032d93F642f64180aa3")
	op := UserOperation{
		Sender:               types.MustNewAddressFromHex("0x70997970C51812dc3A010C7d01b50e0d17dc79C8"),
		Nonce:                big.NewInt(0),
		CallGasLimit:         big.NewInt(0),
		VerificationGasLimit: big.NewInt(0),
		PreVerificationGas:   big.NewInt(0),
		MaxFeePerGas:         big.NewInt(0),
		MaxPriorityFeePerGas: big.NewInt(0),
	}
	e := New(mocks.NewClient(t))

	err := e.ValidateSignatures(t.Context(), nil, NewValidateSignaturesRequest(types.ZeroAddress(), nil, nil))
	require.EqualError(t, err, "erc4337: validateSignatures: invalid request: contract is nil or zero")
	err = e.ValidateSignatures(t.Context(), nil, NewValidateSignaturesRequest(aggregator, []UserOperation{{}}, nil))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.ErrorContains(t, err, "erc4337: validateSignatures: userOps[0]: ")
	sig, err := e.ValidateUserOpSignature(t.Context(), nil, NewValidateUserOpSignatureRequest(aggregator, &UserOperation{}))
	require.EqualError(t, err, "erc4337: validateUserOpSignature: userOp: invalid request: sender is nil or zero")
	require.Nil(t, sig)
	sig, err = e.AggregateSignatures(t.Context(), nil, NewAggregateSignaturesRequest(nil, nil))
	require.EqualError(t, err, "erc4337: aggregateSignatures: invalid request: contract is nil or zero")
	require.Nil(t, sig)
	var nilReq *AggregateSignaturesRequest
	require.EqualError(t, nilReq.Validate(), "invalid request: request is nil")

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x3ee5aeb5"`)}).Times(2)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		*e.Result.(*string) = "0x01"
		return nil
	}).Times(2)
	e = New(c)
	err = e.ValidateSignatures(t.Context(), nil, NewValidateSignaturesRequest(aggregator, []UserOperation{op}, nil))
	require.ErrorIs(t, err, ErrReentrantCall)
	sig, err = e.AggregateSignatures(t.Context(), nil, NewAggregateSignaturesRequest(aggregator, []UserOperation{op}))
	require.ErrorIs(t, err, ErrReentrantCall)
	require.Nil(t, sig)
	sig, err = e.ValidateUserOpSignature(t.Context(), nil, NewValidateUserOpSignatureRequest(aggregator, &op))
	require.ErrorContains(t, err, "erc4337: validateUserOpSignature: erc4337: decodeValidateUserOpSignature: ")
	require.Nil(t, sig)
	sig, err = e.AggregateSignatures(t.Context(), nil, NewAggregateSignaturesRequest(aggregator, []UserOperation{op}))
	require.ErrorContains(t, err, "erc4337: aggregateSignatures: erc4337: decodeAggregateSignatures: ")
	require.Nil(t, sig)
}

func TestSimulateCallsV09OverrideCode(t *testing.T) {
	account := types.MustNewAddressFromHex("0x70997970C51812dc3A010C7d01b50e0d17dc79C8")
	op := UserOperation{
		Sender:               account,
		Nonce:                big.NewInt(7),
		CallGasLimit:         big.NewInt(80000),
		VerificationGasLimit: big.NewInt(150000),
		PreVerificationGas:   big.NewInt(55000),
		MaxFeePerGas:         big.NewInt(30000000000),
		MaxPriorityFeePerGas: big.NewInt(1000000000),
	}
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		params, ok := e.Params.([]any)
		require.True(t, ok)
		require.Len(t, params, 3)
		call, ok := params[0].(*rpc.CallArgs)
		require.True(t, ok)
		require.Equal(t, DefaultEntryPointV09().String(), call.To)
		got, err := json.Marshal(params[2])
		require.NoError(t, err)
		require.JSONEq(t, `{"0x433709009b8330fda32311df1c2afa402ed8d009":{"code":"`+encoding.Hex.EncodePrefixed(EntryPointSimulationsV09Code())+`"}}`, string(got))
		return &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x1187da2c0000000000000000000000004444444444444444444444444444444444444444"`)}
	}).Twice()
	e := NewEntryPointSimulatorReader(c)

	validate := NewSimulateValidationRequest(DefaultEntryPointV09(), &op)
	validate.Version = V09
	result, err := e.SimulateValidation(t.Context(), nil, validate)
	require.ErrorIs(t, err, ErrPaymasterNotDeployed)
	require.Nil(t, result)
	handle := NewSimulateHandleOpRequest(DefaultEntryPointV09(), &op, nil, nil)
	handle.Version = V09
	execution, err := e.SimulateHandleOp(t.Context(), nil, handle)
	require.ErrorIs(t, err, ErrPaymasterNotDeployed)
	require.Nil(t, execution)

	validate.Version = V09 + 1
	_, err = e.SimulateValidation(t.Context(), nil, validate)
	require.EqualError(t, err, "erc4337: simulateValidation: invalid request: unknown entry point version 2")
	handle.Version = V09 + 1
	_, err = e.SimulateHandleOp(t.Context(), nil, handle)
	require.EqualError(t, err, "erc4337: simulateHandleOp: invalid request: unknown entry point version 2")
	estimate := NewEstimateUserOperationGasRequest(DefaultEntryPointV09(), &op, nil, false)
	estimate.Version = V09 + 1
	_, err = e.EstimateUserOperationGas(t.Context(), nil, estimate)
	require.EqualError(t, err, "erc4337: estimateUserOperationGas: invalid request: unknown entry point version 2")
}

func TestGetCurrentUserOpHash(t *testing.T) {
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		params, ok := e.Params.([]any)
		require.True(t, ok)
		call, ok := params[0].(*rpc.CallArgs)
		require.True(t, ok)
		require.Equal(t, DefaultEntryPointV09().String(), call.To)
		require.Equal(t, "0xb0a398d1", call.Data)
		*e.Result.(*string) = "0x57faa2ddca2e32f5bccf5e00a97fb9a3e6613796016438dd87aebe5321ab3ed2"
		return nil
	}).Once()
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x"`)}).Once()
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		*e.Result.(*string) = "0x01"
		return nil
	}).Once()
	e := NewEntryPointReader(c)

	hash, err := e.GetCurrentUserOpHash(t.Context(), nil, NewEntryPointRequest(DefaultEntryPointV09()))
	require.NoError(t, err)
	require.Equal(t, "0x57faa2ddca2e32f5bccf5e00a97fb9a3e6613796016438dd87aebe5321ab3ed2", hash.String())
	hash, err = e.GetCurrentUserOpHash(t.Context(), nil, NewEntryPointRequest(DefaultEntryPointV08()))
	require.EqualError(t, err, `erc4337: getCurrentUserOpHash: rpc error 3: execution reverted: "0x"`)
	require.Nil(t, hash)
	hash, err = e.GetCurrentUserOpHash(t.Context(), nil, NewEntryPointRequest(DefaultEntryPointV09()))
	require.ErrorContains(t, err, "erc4337: getCurrentUserOpHash: erc4337: decodeGetCurrentUserOpHash: ")
	require.Nil(t, hash)
	hash, err = e.GetCurrentUserOpHash(t.Context(), nil, NewEntryPointRequest(nil))
	require.EqualError(t, err, "erc4337: getCurrentUserOpHash: invalid request: contract is nil or zero")
	require.Nil(t, hash)
}

func TestEstimateUserOperationGasKeepsCanonicalPinOnEveryStep(t *testing.T) {
	sender := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	hash := "0x00000000000000000000000000000000000000000000000000000000000000cc"
	signature := make([]byte, 65)
	signature[31], signature[63], signature[64] = 1, 1, 27
	seen := map[string]any{}
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		params, ok := e.Params.([]any)
		require.True(t, ok)
		seen[e.Method] = params[1]
		switch e.Method {
		case rpc.MethodETHCall:
			*e.Result.(*string) = "0x0000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000014000000000000000000000000000000000000000000000000000000000000003e8000000000000000000000000000000000000000000000000000000000001518000000000000000000000000000000000000000000000000000000000000007d0000000000000000000000000000000000000000000000000000000000002a3000000000000000000000000000000000000000000000000000000000000000bb8000000000000000000000000000000000000000000000000000000000003f48000000000000000000000000090f79bf6eb2c4f870365e785982e1f101e93b9060000000000000000000000000000000000000000000000000000000000000fa000000000000000000000000000000000000000000000000000000000000546000000000000000000000000000000000000000000000000000000000000034ea000000000000000000000000000000000000000000000000000020f81c5f840000000000000000000000000000000000000000000000000000000000000000001010000000000000000000000000000000000000000000000000000000000000100000000000000000000000000000000000000000000000000000000000000a00000000000000000000000000000000000000000000000000000000000000003c0ffee0000000000000000000000000000000000000000000000000000000000"
			return nil
		case rpc.MethodETHEstimateGas:
			*e.Result.(*string) = "0x5ce9"
			return nil
		}
		return &rpc.ResponseError{Code: -32000, Message: "stop"}
	})

	op := &UserOperation{
		Sender:               sender,
		Nonce:                big.NewInt(0),
		Factory:              EIP7702Marker(),
		CallData:             []byte{0xb6, 0x1d, 0x27, 0xf6, 0x01},
		MaxFeePerGas:         big.NewInt(2000000000),
		MaxPriorityFeePerGas: big.NewInt(1000000000),
		Signature:            signature,
	}
	opts := bind.NewCallOptions().WithFrom(sender).WithBlock(hash).WithRequireCanonical().WithStateOverride(rpc.NewStateOverride().WithCode(sender, append([]byte{0xef, 0x01, 0x00}, types.MustNewAddressFromHex("0x4Cd241E8d1510e30b2076397afc7508Ae59C66c9").Bytes()...)))
	_, err := NewEntryPointSimulatorReader(c).EstimateUserOperationGas(t.Context(), opts, NewEstimateUserOperationGasRequest(DefaultEntryPointV08(), op, nil, true))
	require.ErrorContains(t, err, "stop")
	require.Len(t, seen, 3)
	for method, block := range seen {
		require.Equal(t, rpc.NewCanonicalBlockRef(hash), block, method)
	}
}
