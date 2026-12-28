package erc4337

import (
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"testing"

	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip712"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestSelectorsAndTopics(t *testing.T) {
	for _, tc := range []struct {
		fn   *abi.Function
		want string
	}{
		{handleOpsFn, "765e827f"},
		{handleAggregatedOpsFn, "dbed18e0"},
		{getUserOpHashFn, "22cdde4c"},
		{getSenderAddressFn, "9b249f69"},
		{delegateAndRevertFn, "850aaf62"},
		{senderCreatorFn, "09ccb880"},
		{getPackedUserOpTypeHashFn, "154e58dc"},
		{getDomainSeparatorV4Fn, "13c65a6e"},
		{getDepositInfoFn, "5287ce12"},
		{balanceOfFn, "70a08231"},
		{depositToFn, "b760faf9"},
		{addStakeFn, "0396cb60"},
		{unlockStakeFn, "bb9fe6bf"},
		{withdrawStakeFn, "c23a5cea"},
		{withdrawToFn, "205c2878"},
		{getNonceFn, "35567e1a"},
		{incrementNonceFn, "0bd28e3b"},
		{nonceSequenceNumberFn, "1b2e01b8"},
		{simulateValidationFn, "c3bce009"},
		{simulateHandleOpFn, "97b2dcb9"},
		{executeUserOpFn, "8dd7712f"},
		{getCurrentUserOpHashFn, "b0a398d1"},
	} {
		require.Equal(t, tc.want, encoding.Hex.Encode(tc.fn.SelectorBytes()), tc.fn.Signature())
	}

	for _, tc := range []struct {
		err  *abi.Error
		want string
	}{
		{errFailedOp, "220266b6"},
		{errFailedOpWithRevert, "65c8fd4d"},
		{errPostOpReverted, "ad7954bc"},
		{errSignatureValidationFailed, "86a9f750"},
		{errSenderAddressResult, "6ca7b806"},
		{errDelegateAndRevert, "99410554"},
		{errReentrantCall, "3ee5aeb5"},
		{errReason, "08c379a0"},
	} {
		sel := tc.err.Selector()
		require.Equal(t, tc.want, encoding.Hex.Encode(sel[:]), tc.err.Signature())
	}

	for _, tc := range []struct {
		event *abi.Event
		want  string
		count int
	}{
		{userOperationEvent, "0x49628fd1471006c1482da88028e9ce4dbb080b815c9b0344d39e5a8e6ec1419f", 4},
		{accountDeployedEvent, "0xd51a9c61267aa6196961883ecf5ff2da6619c37dac0fa92122513fb32c032d2d", 3},
		{userOperationRevertReasonEvent, "0x1c4fada7374c0a9ee8841fc38afe82932dc0f8e69012e927f061a8bae611a201", 3},
		{postOpRevertReasonEvent, "0xf62676f440ff169a3a9afdbf812e89e7f95975ee8e5c31214ffdef631c5f4792", 3},
		{userOperationPrefundTooLowEvent, "0x67b4fa9642f42120bf031f3051d1824b0fe25627945b27b8a6a65d5761d5482e", 3},
		{beforeExecutionEvent, "0xbb47ee3e183a558b1a2ff0874b079f3fc5478b7454eacf2bfc5af2ff5878f972", 1},
		{signatureAggregatorChangedEvent, "0x575ff3acadd5ab348fe1855e217e0f3678f8d767d7494c9f9fefbee2e17cca4d", 2},
		{depositedEvent, "0x2da466a7b24304f47e87fa2e1e5a81b9831ce54fec19055ce277ca2f39ba42c4", 2},
		{withdrawnEvent, "0xd1c19fbcd4551a5edfb66d43d2e337c04837afda3482b42bdf569a8fccdae5fb", 2},
		{stakeLockedEvent, "0xa5ae833d0bb1dcd632d98a8b70973e8516812898e19bf27b70071ebc8dc52c01", 2},
		{stakeUnlockedEvent, "0xfa9b3c14cc825c412c9ed81b3ba365a5b459439403f18829e572ed53a4180f0a", 2},
		{stakeWithdrawnEvent, "0xb7c918e0e249f999e965cafeb6c664271b3f4317d296461500e71da39f0cbda3", 2},
		{ignoredInitCodeEvent, "0xa39bcda08ffd11bafb11c4f170ef24fc6dc1a9d1b0394d90dbd19e0b919050e9", 3},
		{eip7702AccountInitializedEvent, "0x7c9f9ade6a03a0bba484e52df872467a270e798ffc1adab9dfaa8d0e627f0544", 4},
	} {
		topic0, ok := tc.event.Topic0()
		require.True(t, ok)
		require.Equal(t, tc.want, topic0.String(), tc.event.Signature())
		require.Equal(t, tc.count, tc.event.TopicCount(), tc.event.Signature())
	}
}

func TestInterfaceIDs(t *testing.T) {
	entryPoint := erc165.NewInterfaceID(handleOpsFn.Selector(), handleAggregatedOpsFn.Selector(), getUserOpHashFn.Selector(), getSenderAddressFn.Selector(), delegateAndRevertFn.Selector(), senderCreatorFn.Selector())
	stakeManager := erc165.NewInterfaceID(getDepositInfoFn.Selector(), balanceOfFn.Selector(), depositToFn.Selector(), addStakeFn.Selector(), unlockStakeFn.Selector(), withdrawStakeFn.Selector(), withdrawToFn.Selector())
	nonceManager := erc165.NewInterfaceID(getNonceFn.Selector(), incrementNonceFn.Selector())

	require.Equal(t, InterfaceIDIEntryPoint, entryPoint)
	require.Equal(t, InterfaceIDIStakeManager, stakeManager)
	require.Equal(t, InterfaceIDINonceManager, nonceManager)
	require.Equal(t, InterfaceIDEntryPoint, erc165.NewInterfaceID(abi.Selector(entryPoint), abi.Selector(stakeManager), abi.Selector(nonceManager)))

	current := getCurrentUserOpHashFn.Selector()
	require.Equal(t, InterfaceIDIEntryPointV09, erc165.NewInterfaceID(abi.Selector(entryPoint), current))
	require.Equal(t, InterfaceIDEntryPointV09, erc165.NewInterfaceID(abi.Selector(InterfaceIDEntryPoint), current))
}

func TestDomainSeparatorMatchesSepolia(t *testing.T) {
	separator, err := eip712.DomainSeparator(eip712.NewDomain("ERC4337", "1", big.NewInt(11155111), DefaultEntryPointV08(), nil))
	require.NoError(t, err)
	require.Equal(t, "0x4d7b6e388fd8f308af00129bbf24b290504b1497ea8ea3983bd9c64b20d18f70", separator.String())
}

func TestEncodeCalls(t *testing.T) {
	sender := types.MustNewAddressFromHex("0x70997970C51812dc3A010C7d01b50e0d17dc79C8")
	beneficiary := types.MustNewAddressFromHex("0x3C44CdDdB6a900fa2b585dd299e03d12FA4293BC")
	op := UserOperation{
		Sender:               sender,
		Nonce:                big.NewInt(7),
		CallData:             []byte{0xb6, 0x1d, 0x27, 0xf6},
		CallGasLimit:         big.NewInt(80000),
		VerificationGasLimit: big.NewInt(150000),
		PreVerificationGas:   big.NewInt(55000),
		MaxFeePerGas:         big.NewInt(30000000000),
		MaxPriorityFeePerGas: big.NewInt(1000000000),
		Signature:            []byte{0x12, 0x34},
	}

	getUserOpHash, err := EncodeGetUserOpHash(&op)
	require.NoError(t, err)
	handleOps, err := EncodeHandleOps([]UserOperation{op}, beneficiary)
	require.NoError(t, err)
	handleAggregatedOps, err := EncodeHandleAggregatedOps([]UserOpsPerAggregator{*NewUserOpsPerAggregator([]UserOperation{op}, types.MustNewAddressFromHex("0x90F79bf6EB2c4f870365E785982E1f101E93b906"), []byte{0xab, 0xcd})}, beneficiary)
	require.NoError(t, err)
	getNonce, err := EncodeGetNonce(sender, big.NewInt(5))
	require.NoError(t, err)
	nonceSequenceNumber, err := EncodeNonceSequenceNumber(sender, big.NewInt(5))
	require.NoError(t, err)
	getSenderAddress, err := EncodeGetSenderAddress([]byte{0x13, 0xe9, 0xed, 0x32, 0x15, 0x58, 0x10, 0xfd, 0xbd, 0x06, 0x7d, 0x45, 0x22, 0xc4, 0x92, 0xd6, 0xf6, 0x8e, 0x59, 0x44, 0x5f, 0xbf, 0xb9, 0xcf})
	require.NoError(t, err)
	delegateAndRevert, err := EncodeDelegateAndRevert(types.MustNewAddressFromHex("0xcA11bde05977b3631167028862bE2a173976CA11"), []byte{0x42, 0xcb, 0xb1, 0x5c})
	require.NoError(t, err)
	getDepositInfo, err := EncodeGetDepositInfo(sender)
	require.NoError(t, err)
	balanceOf, err := EncodeBalanceOf(sender)
	require.NoError(t, err)
	depositTo, err := EncodeDepositTo(sender)
	require.NoError(t, err)
	addStake, err := EncodeAddStake(86400)
	require.NoError(t, err)
	withdrawStake, err := EncodeWithdrawStake(beneficiary)
	require.NoError(t, err)
	withdrawTo, err := EncodeWithdrawTo(beneficiary, big.NewInt(1000))
	require.NoError(t, err)
	incrementNonce, err := EncodeIncrementNonce(big.NewInt(5))
	require.NoError(t, err)

	for _, tc := range []struct {
		name string
		got  []byte
		want string
	}{
		{"getUserOpHash", getUserOpHash, "0x22cdde4c000000000000000000000000000000000000000000000000000000000000002000000000000000000000000070997970c51812dc3a010c7d01b50e0d17dc79c8000000000000000000000000000000000000000000000000000000000000000700000000000000000000000000000000000000000000000000000000000001200000000000000000000000000000000000000000000000000000000000000140000000000000000000000000000249f000000000000000000000000000013880000000000000000000000000000000000000000000000000000000000000d6d80000000000000000000000003b9aca00000000000000000000000006fc23ac00000000000000000000000000000000000000000000000000000000000000018000000000000000000000000000000000000000000000000000000000000001a000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000004b61d27f600000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000021234000000000000000000000000000000000000000000000000000000000000"},
		{"handleOps", handleOps, "0x765e827f00000000000000000000000000000000000000000000000000000000000000400000000000000000000000003c44cdddb6a900fa2b585dd299e03d12fa4293bc0000000000000000000000000000000000000000000000000000000000000001000000000000000000000000000000000000000000000000000000000000002000000000000000000000000070997970c51812dc3a010c7d01b50e0d17dc79c8000000000000000000000000000000000000000000000000000000000000000700000000000000000000000000000000000000000000000000000000000001200000000000000000000000000000000000000000000000000000000000000140000000000000000000000000000249f000000000000000000000000000013880000000000000000000000000000000000000000000000000000000000000d6d80000000000000000000000003b9aca00000000000000000000000006fc23ac00000000000000000000000000000000000000000000000000000000000000018000000000000000000000000000000000000000000000000000000000000001a000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000004b61d27f600000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000021234000000000000000000000000000000000000000000000000000000000000"},
		{"handleAggregatedOps", handleAggregatedOps, "0xdbed18e000000000000000000000000000000000000000000000000000000000000000400000000000000000000000003c44cdddb6a900fa2b585dd299e03d12fa4293bc00000000000000000000000000000000000000000000000000000000000000010000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000006000000000000000000000000090f79bf6eb2c4f870365e785982e1f101e93b90600000000000000000000000000000000000000000000000000000000000002800000000000000000000000000000000000000000000000000000000000000001000000000000000000000000000000000000000000000000000000000000002000000000000000000000000070997970c51812dc3a010c7d01b50e0d17dc79c8000000000000000000000000000000000000000000000000000000000000000700000000000000000000000000000000000000000000000000000000000001200000000000000000000000000000000000000000000000000000000000000140000000000000000000000000000249f000000000000000000000000000013880000000000000000000000000000000000000000000000000000000000000d6d80000000000000000000000003b9aca00000000000000000000000006fc23ac00000000000000000000000000000000000000000000000000000000000000018000000000000000000000000000000000000000000000000000000000000001a000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000004b61d27f6000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000212340000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000002abcd000000000000000000000000000000000000000000000000000000000000"},
		{"getNonce", getNonce, "0x35567e1a00000000000000000000000070997970c51812dc3a010c7d01b50e0d17dc79c80000000000000000000000000000000000000000000000000000000000000005"},
		{"nonceSequenceNumber", nonceSequenceNumber, "0x1b2e01b800000000000000000000000070997970c51812dc3a010c7d01b50e0d17dc79c80000000000000000000000000000000000000000000000000000000000000005"},
		{"getSenderAddress", getSenderAddress, "0x9b249f690000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000001813e9ed32155810fdbd067d4522c492d6f68e59445fbfb9cf0000000000000000"},
		{"delegateAndRevert", delegateAndRevert, "0x850aaf62000000000000000000000000ca11bde05977b3631167028862be2a173976ca110000000000000000000000000000000000000000000000000000000000000040000000000000000000000000000000000000000000000000000000000000000442cbb15c00000000000000000000000000000000000000000000000000000000"},
		{"getDepositInfo", getDepositInfo, "0x5287ce1200000000000000000000000070997970c51812dc3a010c7d01b50e0d17dc79c8"},
		{"balanceOf", balanceOf, "0x70a0823100000000000000000000000070997970c51812dc3a010c7d01b50e0d17dc79c8"},
		{"depositTo", depositTo, "0xb760faf900000000000000000000000070997970c51812dc3a010c7d01b50e0d17dc79c8"},
		{"addStake", addStake, "0x0396cb600000000000000000000000000000000000000000000000000000000000015180"},
		{"unlockStake", EncodeUnlockStake(), "0xbb9fe6bf"},
		{"withdrawStake", withdrawStake, "0xc23a5cea0000000000000000000000003c44cdddb6a900fa2b585dd299e03d12fa4293bc"},
		{"withdrawTo", withdrawTo, "0x205c28780000000000000000000000003c44cdddb6a900fa2b585dd299e03d12fa4293bc00000000000000000000000000000000000000000000000000000000000003e8"},
		{"incrementNonce", incrementNonce, "0x0bd28e3b0000000000000000000000000000000000000000000000000000000000000005"},
		{"senderCreator", EncodeSenderCreator(), "0x09ccb880"},
		{"getPackedUserOpTypeHash", EncodeGetPackedUserOpTypeHash(), "0x154e58dc"},
		{"getDomainSeparatorV4", EncodeGetDomainSeparatorV4(), "0x13c65a6e"},
	} {
		require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(tc.got), tc.name)
	}

	data, err := EncodeHandleOps([]UserOperation{op, {Sender: sender}}, beneficiary)
	require.ErrorContains(t, err, "erc4337: encodeHandleOps: ops[1]: erc4337: pack: invalid request: nonce is nil or out of uint256 range")
	require.Nil(t, data)
	data, err = EncodeHandleAggregatedOps([]UserOpsPerAggregator{{UserOps: []UserOperation{{}}}}, beneficiary)
	require.ErrorContains(t, err, "erc4337: encodeHandleAggregatedOps: opsPerAggregator[0].userOps[0]: erc4337: pack: invalid request: sender is nil or zero")
	require.Nil(t, data)
	data, err = EncodeGetUserOpHash(&UserOperation{})
	require.ErrorContains(t, err, "erc4337: encodeGetUserOpHash: erc4337: pack: invalid request: sender is nil or zero")
	require.Nil(t, data)
	data, err = EncodeGetNonce(sender, new(big.Int).Lsh(big.NewInt(1), MaxNonceKeyBits))
	require.ErrorContains(t, err, "erc4337: encodeGetNonce: ")
	require.Nil(t, data)
}

func TestDecodeHandleOps(t *testing.T) {
	calldata, err := encoding.Hex.Decode("0x765e827f00000000000000000000000000000000000000000000000000000000000000400000000000000000000000003c44cdddb6a900fa2b585dd299e03d12fa4293bc0000000000000000000000000000000000000000000000000000000000000001000000000000000000000000000000000000000000000000000000000000002000000000000000000000000070997970c51812dc3a010c7d01b50e0d17dc79c8000000000000000000000000000000000000000000000000000000000000000700000000000000000000000000000000000000000000000000000000000001200000000000000000000000000000000000000000000000000000000000000140000000000000000000000000000249f000000000000000000000000000013880000000000000000000000000000000000000000000000000000000000000d6d80000000000000000000000003b9aca00000000000000000000000006fc23ac00000000000000000000000000000000000000000000000000000000000000018000000000000000000000000000000000000000000000000000000000000001a000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000004b61d27f600000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000021234000000000000000000000000000000000000000000000000000000000000")
	require.NoError(t, err)

	ops, beneficiary, err := DecodeHandleOps(calldata)
	require.NoError(t, err)
	require.Equal(t, "0x3C44CdDdB6a900fa2b585dd299e03d12FA4293BC", beneficiary.String())
	require.Len(t, ops, 1)
	require.Equal(t, "0x70997970C51812dc3A010C7d01b50e0d17dc79C8", ops[0].Sender.String())
	require.Equal(t, int64(7), ops[0].Nonce.Int64())
	require.Empty(t, ops[0].InitCode)
	require.Equal(t, []byte{0xb6, 0x1d, 0x27, 0xf6}, ops[0].CallData)
	require.Equal(t, "0x000000000000000000000000000249f000000000000000000000000000013880", encoding.Hex.EncodePrefixed(ops[0].AccountGasLimits[:]))
	require.Equal(t, int64(55000), ops[0].PreVerificationGas.Int64())
	require.Equal(t, "0x0000000000000000000000003b9aca00000000000000000000000006fc23ac00", encoding.Hex.EncodePrefixed(ops[0].GasFees[:]))
	require.Empty(t, ops[0].PaymasterAndData)
	require.Equal(t, []byte{0x12, 0x34}, ops[0].Signature)

	op, err := ops[0].Unpack()
	require.NoError(t, err)
	again, err := EncodeHandleOps([]UserOperation{*op}, beneficiary)
	require.NoError(t, err)
	require.Equal(t, calldata, again)

	for _, bad := range [][]byte{nil, {0x76, 0x5e, 0x82}, {0xde, 0xad, 0xbe, 0xef}, calldata[:100]} {
		ops, beneficiary, err = DecodeHandleOps(bad)
		require.ErrorContains(t, err, "erc4337: decodeHandleOps: ")
		require.Nil(t, ops)
		require.Nil(t, beneficiary)
	}
}

func TestDecodeReturns(t *testing.T) {
	word := "0x0000000000000000000000000000000000000000000000000000000000000063"
	hashWord := "0x4d7b6e388fd8f308af00129bbf24b290504b1497ea8ea3983bd9c64b20d18f70"
	addressWord := "0x000000000000000000000000449ed7c3e6fee6a97311d4b55475df59c44add33"

	data, err := encoding.Hex.Decode(word)
	require.NoError(t, err)
	nonce, err := DecodeGetNonce(data)
	require.NoError(t, err)
	require.Equal(t, int64(99), nonce.Int64())
	sequence, err := DecodeNonceSequenceNumber(data)
	require.NoError(t, err)
	require.Equal(t, int64(99), sequence.Int64())
	balance, err := DecodeBalanceOf(data)
	require.NoError(t, err)
	require.Equal(t, int64(99), balance.Int64())

	data, err = encoding.Hex.Decode(hashWord)
	require.NoError(t, err)
	hash, err := DecodeGetUserOpHash(data)
	require.NoError(t, err)
	require.Equal(t, hashWord, hash.String())
	typehash, err := DecodeGetPackedUserOpTypeHash(data)
	require.NoError(t, err)
	require.Equal(t, hashWord, typehash.String())
	separator, err := DecodeGetDomainSeparatorV4(data)
	require.NoError(t, err)
	require.Equal(t, hashWord, separator.String())

	data, err = encoding.Hex.Decode(addressWord)
	require.NoError(t, err)
	creator, err := DecodeSenderCreator(data)
	require.NoError(t, err)
	require.Equal(t, "0x449ED7C3e6Fee6a97311d4b55475DF59C44AdD33", creator.String())

	data, err = encoding.Hex.Decode("0x00000000000000000000000000000000000000000000000000038d7ea4c68000000000000000000000000000000000000000000000000000000000000000000100000000000000000000000000000000000000000000000000000000000001f40000000000000000000000000000000000000000000000000000000000015180000000000000000000000000000000000000000000000000000000006955b900")
	require.NoError(t, err)
	info, err := DecodeGetDepositInfo(data)
	require.NoError(t, err)
	require.Equal(t, "1000000000000000", info.Deposit.String())
	require.True(t, info.Staked)
	require.Equal(t, int64(500), info.Stake.Int64())
	require.Equal(t, uint32(86400), info.UnstakeDelaySec)
	require.Equal(t, uint64(1767225600), info.WithdrawTime)

	for _, bad := range []string{"0x", "0x01", "0x" + "ff"} {
		data, err := encoding.Hex.Decode(bad)
		require.NoError(t, err)
		_, err = DecodeGetNonce(data)
		require.ErrorContains(t, err, "erc4337: decodeGetNonce: ")
		_, err = DecodeNonceSequenceNumber(data)
		require.ErrorContains(t, err, "erc4337: decodeNonceSequenceNumber: ")
		_, err = DecodeBalanceOf(data)
		require.ErrorContains(t, err, "erc4337: decodeBalanceOf: ")
		_, err = DecodeGetUserOpHash(data)
		require.ErrorContains(t, err, "erc4337: decodeGetUserOpHash: ")
		_, err = DecodeGetPackedUserOpTypeHash(data)
		require.ErrorContains(t, err, "erc4337: decodeGetPackedUserOpTypeHash: ")
		_, err = DecodeGetDomainSeparatorV4(data)
		require.ErrorContains(t, err, "erc4337: decodeGetDomainSeparatorV4: ")
		_, err = DecodeSenderCreator(data)
		require.ErrorContains(t, err, "erc4337: decodeSenderCreator: ")
		_, err = DecodeGetDepositInfo(data)
		require.ErrorContains(t, err, "erc4337: decodeGetDepositInfo: ")
	}

	data, err = encoding.Hex.Decode("0x00000000000000000000000000000000000000000000000000038d7ea4c68000000000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000001f40000000000000000000000000000000000000000000000000000000000015180000000000000000000000000000000000000000000000000000000006955b900")
	require.NoError(t, err)
	info, err = DecodeGetDepositInfo(data)
	require.ErrorContains(t, err, "erc4337: decodeGetDepositInfo: ")
	require.Nil(t, info)
}

func TestDecodeRevertResults(t *testing.T) {
	data, err := encoding.Hex.Decode("0x6ca7b80600000000000000000000000090f79bf6eb2c4f870365e785982e1f101e93b906")
	require.NoError(t, err)
	sender, err := DecodeSenderAddressResult(data)
	require.NoError(t, err)
	require.Equal(t, "0x90F79bf6EB2c4f870365E785982E1f101E93b906", sender.String())
	result, err := DecodeDelegateAndRevertResult(data)
	require.ErrorIs(t, err, abi.ErrSelectorMismatch)
	require.ErrorContains(t, err, "erc4337: decodeDelegateAndRevertResult: ")
	require.Nil(t, result)

	data, err = encoding.Hex.Decode("0x994105540000000000000000000000000000000000000000000000000000000000000001000000000000000000000000000000000000000000000000000000000000004000000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000063")
	require.NoError(t, err)
	result, err = DecodeDelegateAndRevertResult(data)
	require.NoError(t, err)
	require.True(t, result.Success)
	require.Equal(t, "0x0000000000000000000000000000000000000000000000000000000000000063", encoding.Hex.EncodePrefixed(result.Ret))
	sender, err = DecodeSenderAddressResult(data)
	require.ErrorIs(t, err, abi.ErrSelectorMismatch)
	require.ErrorContains(t, err, "erc4337: decodeSenderAddressResult: ")
	require.Nil(t, sender)

	for _, bad := range [][]byte{nil, {0x6c, 0xa7, 0xb8}, {0x6c, 0xa7, 0xb8, 0x06}, {0x99, 0x41, 0x05, 0x54, 0x01}} {
		_, err = DecodeSenderAddressResult(bad)
		require.ErrorContains(t, err, "erc4337: decodeSenderAddressResult: ")
		_, err = DecodeDelegateAndRevertResult(bad)
		require.ErrorContains(t, err, "erc4337: decodeDelegateAndRevertResult: ")
	}
}

func TestDecodeFailedOp(t *testing.T) {
	data, err := encoding.Hex.Decode("0x220266b600000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000040000000000000000000000000000000000000000000000000000000000000001441413234207369676e6174757265206572726f72000000000000000000000000")
	require.NoError(t, err)
	failed, err := DecodeFailedOp(data)
	require.NoError(t, err)
	require.Equal(t, int64(2), failed.OpIndex.Int64())
	require.Equal(t, "AA24 signature error", failed.Reason)
	require.Nil(t, failed.Inner)

	data, err = encoding.Hex.Decode("0x65c8fd4d0000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000006000000000000000000000000000000000000000000000000000000000000000a0000000000000000000000000000000000000000000000000000000000000000d41413233207265766572746564000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000004deadbeef00000000000000000000000000000000000000000000000000000000")
	require.NoError(t, err)
	failed, err = DecodeFailedOp(data)
	require.NoError(t, err)
	require.Zero(t, failed.OpIndex.Sign())
	require.Equal(t, "AA23 reverted", failed.Reason)
	require.Equal(t, []byte{0xde, 0xad, 0xbe, 0xef}, failed.Inner)

	for _, bad := range [][]byte{nil, {0x22, 0x02, 0x66}, {0x22, 0x02, 0x66, 0xb6}, {0x65, 0xc8, 0xfd, 0x4d, 0x00}, {0xad, 0x79, 0x54, 0xbc}} {
		failed, err = DecodeFailedOp(bad)
		require.ErrorContains(t, err, "erc4337: decodeFailedOp: ")
		require.Nil(t, failed)
	}
}

func TestDecodeError(t *testing.T) {
	for _, tc := range []struct {
		name   string
		data   string
		want   []error
		wantNo error
		msg    string
	}{
		{"FailedOp AA24", "0x220266b600000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000040000000000000000000000000000000000000000000000000000000000000001441413234207369676e6174757265206572726f72000000000000000000000000", []error{ErrFailedOp, ErrSignatureError}, ErrInvalidAccountNonce, `failed op: AA24 signature error: op 2: "AA24 signature error"`},
		{"FailedOpWithRevert AA23", "0x65c8fd4d0000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000006000000000000000000000000000000000000000000000000000000000000000a0000000000000000000000000000000000000000000000000000000000000000d41413233207265766572746564000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000004deadbeef00000000000000000000000000000000000000000000000000000000", []error{ErrFailedOp, ErrAccountReverted}, ErrPaymasterReverted, `failed op: AA23 account reverted: op 0: "AA23 reverted"`},
		{"FailedOp unknown code", "0x220266b6000000000000000000000000000000000000000000000000000000000000000100000000000000000000000000000000000000000000000000000000000000400000000000000000000000000000000000000000000000000000000000000010414138382066757475726520636f646500000000000000000000000000000000", []error{ErrFailedOp}, ErrUnknown, `failed op: op 1: "AA88 future code"`},
		{"PostOpReverted", "0xad7954bc000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000010100000000000000000000000000000000000000000000000000000000000000", []error{ErrPostOpReverted}, ErrFailedOp, "post op reverted: 0xad7954bc000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000010100000000000000000000000000000000000000000000000000000000000000"},
		{"SignatureValidationFailed", "0x86a9f75000000000000000000000000090f79bf6eb2c4f870365e785982e1f101e93b906", []error{ErrSignatureValidationFailed}, ErrSignatureError, "signature validation failed: 0x86a9f75000000000000000000000000090f79bf6eb2c4f870365e785982e1f101e93b906"},
		{"ReentrancyGuardReentrantCall", "0x3ee5aeb5", []error{ErrReentrantCall}, ErrUnknown, "reentrant call"},
		{"withdraw amount too large", "0x08c379a000000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000019576974686472617720616d6f756e7420746f6f206c6172676500000000000000", []error{ErrWithdrawAmountTooLarge}, ErrWithdrawFailed, `withdraw amount too large: "Withdraw amount too large"`},
		{"must call unlockStake first", "0x08c379a00000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000001d6d7573742063616c6c20756e6c6f636b5374616b652829206669727374000000", []error{ErrStakeNotUnlocked}, ErrNotStaked, `must call unlockStake first: "must call unlockStake() first"`},
		{"AA92 as Error(string)", "0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000174141393220696e7465726e616c2063616c6c206f6e6c79000000000000000000", []error{ErrInternalCallOnly}, ErrFailedOp, `AA92 internal call only: "AA92 internal call only"`},
		{"other reason", "0x08c379a00000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000000e736f6d657468696e6720656c7365000000000000000000000000000000000000", []error{ErrUnknown}, ErrFailedOp, `unknown revert: "something else"`},
		{"SenderAddressResult outside getSenderAddress", "0x6ca7b80600000000000000000000000090f79bf6eb2c4f870365e785982e1f101e93b906", []error{ErrUnknown}, ErrFailedOp, "unknown revert: 0x6ca7b80600000000000000000000000090f79bf6eb2c4f870365e785982e1f101e93b906"},
		{"malformed FailedOp", "0x220266b6", []error{ErrUnknown}, ErrFailedOp, "unknown revert: 0x220266b6"},
		{"malformed Error(string)", "0x08c379a0", []error{ErrUnknown}, ErrFailedOp, "unknown revert: 0x08c379a0"},
		{"short", "0x0102", []error{ErrUnknown}, ErrFailedOp, "unknown revert: 0x0102"},
		{"unknown selector", "0xdeadbeef", []error{ErrUnknown}, ErrFailedOp, "unknown revert: 0xdeadbeef"},
		{"FailedOp AA27", "0x220266b600000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000040000000000000000000000000000000000000000000000000000000000000001e41413237206f7574736964652076616c696420626c6f636b2072616e67650000", []error{ErrFailedOp, ErrOutsideValidBlockRange}, ErrExpiredOrNotDue, `failed op: AA27 outside valid block range: op 0: "AA27 outside valid block range"`},
		{"FailedOp AA35", "0x220266b600000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000040000000000000000000000000000000000000000000000000000000000000001d41413335206d616c666f726d6564207061796d61737465722064617461000000", []error{ErrFailedOp, ErrMalformedPaymasterData}, ErrPaymasterReverted, `failed op: AA35 malformed paymaster data: op 0: "AA35 malformed paymaster data"`},
		{"FailedOp AA37", "0x220266b600000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000040000000000000000000000000000000000000000000000000000000000000002041413337207061796d617374657220696e76616c20626c6f636b2072616e6765", []error{ErrFailedOp, ErrPaymasterOutsideValidBlockRange}, ErrPaymasterExpiredOrNotDue, `failed op: AA37 paymaster outside valid block range: op 0: "AA37 paymaster inval block range"`},
		{"v0.9 InvalidPaymasterSignatureLength", "0x07b9a19100000000000000000000000000000000000000000000000000000000000000420000000000000000000000000000000000000000000000000000000000000005", []error{ErrInvalidPaymasterSignatureLength}, ErrUnknown, "invalid paymaster signature length: 0x07b9a19100000000000000000000000000000000000000000000000000000000000000420000000000000000000000000000000000000000000000000000000000000005"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data, err := encoding.Hex.Decode(tc.data)
			require.NoError(t, err)
			got := DecodeError(data)
			for _, want := range tc.want {
				require.ErrorIs(t, got, want)
			}
			require.NotErrorIs(t, got, tc.wantNo)
			require.EqualError(t, got, tc.msg)
		})
	}
}

func TestDecodeErrorV09CustomErrors(t *testing.T) {
	for _, tc := range []struct {
		signature string
		selector  string
		want      error
	}{
		{"InvalidBeneficiary(address)", "0x1a3b45fd", ErrInvalidBeneficiary},
		{"FailedSendToBeneficiary(address,uint256,bytes)", "0x40848e61", ErrFailedSendToBeneficiary},
		{"InternalFunction()", "0x9fbdaa09", ErrInternalCallOnly},
		{"InvalidPaymasterData(uint256)", "0x120aaab5", ErrInvalidPaymasterAndData},
		{"InvalidPaymaster(address)", "0xd8ccb292", ErrInvalidPaymaster},
		{"Reentrancy()", "0xab143c06", ErrReentrantCall},
		{"InvalidPaymasterSignatureLength(uint256,uint256)", "0x07b9a191", ErrInvalidPaymasterSignatureLength},
		{"Eip7702SenderWithoutCode(address)", "0xe5819b95", ErrEIP7702SenderWithoutCode},
		{"Eip7702SenderNotDelegate(address)", "0x9f4e4cc9", ErrEIP7702SenderNotDelegate},
		{"NotFromEntryPoint(address,address,address)", "0xfe34a6d3", ErrShouldCallFromEntryPoint},
		{"InvalidUnstakeDelay(uint256,uint256)", "0xe1823bce", ErrInvalidUnstakeDelay},
		{"InvalidStake(uint256,uint256)", "0x0e10009c", ErrInvalidStake},
		{"NotStaked(uint256,uint256,bool)", "0x8421e8e5", ErrNotStaked},
		{"InsufficientDeposit(uint256,uint256)", "0x25c3f46e", ErrWithdrawAmountTooLarge},
		{"StakeNotUnlocked(uint256,uint256)", "0xfbd021d6", ErrStakeNotUnlocked},
		{"WithdrawalNotDue(uint256,uint256)", "0x561d3312", ErrStakeWithdrawalNotDue},
		{"StakeWithdrawalFailed(address,address,uint256,bytes)", "0x0dcf087c", ErrStakeWithdrawFailed},
		{"DepositWithdrawalFailed(address,address,uint256,bytes)", "0x9f3d6933", ErrWithdrawFailed},
		{"PaymasterNotDeployed(address)", "0x1187da2c", ErrPaymasterNotDeployed},
		{"NotImplemented()", "0xd6234725", ErrNotImplemented},
	} {
		t.Run(tc.signature, func(t *testing.T) {
			sel, err := encoding.Hex.Decode(tc.selector)
			require.NoError(t, err)
			got := DecodeError(append(sel, make([]byte, 32)...))
			require.ErrorIs(t, got, tc.want)
			require.NotErrorIs(t, got, ErrUnknown)
		})
	}
	require.Len(t, errV09Sentinels, 20)
}

func TestMapRevertError(t *testing.T) {
	require.NoError(t, MapRevertError(nil))
	require.NoError(t, MapRevertError((*rpc.ResponseError)(nil)))

	plain := errors.New("dial tcp: connection refused")
	require.Same(t, plain, MapRevertError(plain))

	for _, node := range []*rpc.ResponseError{
		{Code: -32603, Message: "internal error"},
		{Code: -32005, Message: "limit exceeded"},
		{Code: -32000, Message: "header not found"},
		{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x"`)},
		{Code: 3, Message: "execution reverted", Data: jsontext.Value(`12`)},
		{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0xzz"`)},
	} {
		wrapped := fmt.Errorf("rpc: eth_call: %w", node)
		got := MapRevertError(wrapped)
		require.Same(t, wrapped, got)
		require.NotErrorIs(t, got, ErrUnknown)
		require.NotErrorIs(t, got, ErrFailedOp)
	}

	wrapped := fmt.Errorf("rpc: eth_estimateGas: %w", &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x220266b600000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000040000000000000000000000000000000000000000000000000000000000000001a4141323520696e76616c6964206163636f756e74206e6f6e6365000000000000"`)})
	got := MapRevertError(wrapped)
	require.ErrorIs(t, got, ErrFailedOp)
	require.ErrorIs(t, got, ErrInvalidAccountNonce)
	require.ErrorIs(t, got, wrapped)
	rpcErr, ok := errors.AsType[*rpc.ResponseError](got)
	require.True(t, ok)
	require.Equal(t, 3, rpcErr.Code)
	data, ok := RevertData(got)
	require.True(t, ok)
	failed, err := DecodeFailedOp(data)
	require.NoError(t, err)
	require.Equal(t, "AA25 invalid account nonce", failed.Reason)

	data, ok = RevertData(plain)
	require.False(t, ok)
	require.Nil(t, data)
}

func TestPackNonce(t *testing.T) {
	nonce, err := PackNonce(big.NewInt(5), 7)
	require.NoError(t, err)
	require.Equal(t, "0x50000000000000007", "0x"+nonce.Text(16))
	key, sequence, err := UnpackNonce(nonce)
	require.NoError(t, err)
	require.Equal(t, int64(5), key.Int64())
	require.Equal(t, uint64(7), sequence)

	maxKey := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), MaxNonceKeyBits), big.NewInt(1))
	nonce, err = PackNonce(maxKey, ^uint64(0))
	require.NoError(t, err)
	require.Equal(t, 256, nonce.BitLen())
	key, sequence, err = UnpackNonce(nonce)
	require.NoError(t, err)
	require.Zero(t, maxKey.Cmp(key))
	require.Equal(t, ^uint64(0), sequence)

	for _, bad := range []*big.Int{nil, big.NewInt(-1), new(big.Int).Lsh(big.NewInt(1), MaxNonceKeyBits)} {
		nonce, err = PackNonce(bad, 0)
		require.EqualError(t, err, "erc4337: packNonce: key is nil or out of uint192 range")
		require.Nil(t, nonce)
	}
	for _, bad := range []*big.Int{nil, big.NewInt(-1), new(big.Int).Lsh(big.NewInt(1), 256)} {
		key, sequence, err = UnpackNonce(bad)
		require.EqualError(t, err, "erc4337: unpackNonce: nonce is nil or out of uint256 range")
		require.Nil(t, key)
		require.Zero(t, sequence)
	}
}

func TestEntryPointSimulationsCode(t *testing.T) {
	require.Len(t, EntryPointSimulationsCode(), 23785)
	require.Equal(t, "0x360d9189b21a7343220dedd8c7e62a014362af30d1f666da1466cf743eeff60a", core.Keccak256(EntryPointSimulationsCode()).String())
	require.Equal(t, "608060405260043610", encoding.Hex.Encode(entryPointSimulationsCode[:9]))
}

func TestEntryPointSimulationsV09Code(t *testing.T) {
	require.Len(t, EntryPointSimulationsV09Code(), 23627)
	require.Equal(t, "0x3711b5e05b97cb10a97aebbd82d878d076674b749f12cf2b8066e6bfa7e447b1", core.Keccak256(EntryPointSimulationsV09Code()).String())
	require.Equal(t, "60e06040526004361015", encoding.Hex.Encode(entryPointSimulationsV09Code[:10]))
	require.NotEqual(t, EntryPointSimulationsCode(), EntryPointSimulationsV09Code())
}

func TestEncodeSimulateCalls(t *testing.T) {
	op := &UserOperation{
		Sender:               types.MustNewAddressFromHex("0x70997970C51812dc3A010C7d01b50e0d17dc79C8"),
		Nonce:                big.NewInt(7),
		CallData:             []byte{0xb6, 0x1d, 0x27, 0xf6},
		CallGasLimit:         big.NewInt(80000),
		VerificationGasLimit: big.NewInt(150000),
		PreVerificationGas:   big.NewInt(55000),
		MaxFeePerGas:         big.NewInt(30000000000),
		MaxPriorityFeePerGas: big.NewInt(1000000000),
		Signature:            []byte{0x12, 0x34},
	}
	tuple := "00000000000000000000000070997970c51812dc3a010c7d01b50e0d17dc79c8000000000000000000000000000000000000000000000000000000000000000700000000000000000000000000000000000000000000000000000000000001200000000000000000000000000000000000000000000000000000000000000140000000000000000000000000000249f000000000000000000000000000013880000000000000000000000000000000000000000000000000000000000000d6d80000000000000000000000003b9aca00000000000000000000000006fc23ac00000000000000000000000000000000000000000000000000000000000000018000000000000000000000000000000000000000000000000000000000000001a000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000004b61d27f600000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000021234000000000000000000000000000000000000000000000000000000000000"

	data, err := EncodeSimulateValidation(op)
	require.NoError(t, err)
	require.Equal(t, "0xc3bce0090000000000000000000000000000000000000000000000000000000000000020"+tuple, encoding.Hex.EncodePrefixed(data))

	data, err = EncodeSimulateHandleOp(op, types.MustNewAddressFromHex("0x90F79bf6EB2c4f870365E785982E1f101E93b906"), []byte{0xde, 0xad, 0xbe, 0xef})
	require.NoError(t, err)
	require.Equal(t, "0x97b2dcb9"+
		"0000000000000000000000000000000000000000000000000000000000000060"+
		"00000000000000000000000090f79bf6eb2c4f870365e785982e1f101e93b906"+
		"0000000000000000000000000000000000000000000000000000000000000240"+
		tuple+
		"0000000000000000000000000000000000000000000000000000000000000004deadbeef00000000000000000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(data))

	data, err = EncodeSimulateHandleOp(op, nil, nil)
	require.NoError(t, err)
	require.Equal(t, "0x97b2dcb9"+
		"0000000000000000000000000000000000000000000000000000000000000060"+
		"0000000000000000000000000000000000000000000000000000000000000000"+
		"0000000000000000000000000000000000000000000000000000000000000240"+
		tuple+
		"0000000000000000000000000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(data))

	_, err = EncodeSimulateValidation(&UserOperation{})
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.EqualError(t, err, "erc4337: encodeSimulateValidation: erc4337: pack: invalid request: sender is nil or zero")
	_, err = EncodeSimulateHandleOp(&UserOperation{Sender: op.Sender}, nil, nil)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.EqualError(t, err, "erc4337: encodeSimulateHandleOp: erc4337: pack: invalid request: nonce is nil or out of uint256 range")
}

func TestDecodeSimulateResults(t *testing.T) {
	validation, err := encoding.Hex.Decode("0x0000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000014000000000000000000000000000000000000000000000000000000000000003e8000000000000000000000000000000000000000000000000000000000001518000000000000000000000000000000000000000000000000000000000000007d0000000000000000000000000000000000000000000000000000000000002a3000000000000000000000000000000000000000000000000000000000000000bb8000000000000000000000000000000000000000000000000000000000003f48000000000000000000000000090f79bf6eb2c4f870365e785982e1f101e93b9060000000000000000000000000000000000000000000000000000000000000fa000000000000000000000000000000000000000000000000000000000000546000000000000000000000000000000000000000000000000000000000000034ea000000000000000000000000000000000000000000000000000020f81c5f840000000000000000000000000000000000000000000000000000000000000000001010000000000000000000000000000000000000000000000000000000000000100000000000000000000000000000000000000000000000000000000000000a00000000000000000000000000000000000000000000000000000000000000003c0ffee0000000000000000000000000000000000000000000000000000000000")
	require.NoError(t, err)
	got, err := DecodeSimulateValidation(validation)
	require.NoError(t, err)
	require.Equal(t, "216736", got.ReturnInfo.PreOpGas.String())
	require.Equal(t, "580000000000000", got.ReturnInfo.Prefund.String())
	require.Equal(t, "1", got.ReturnInfo.AccountValidationData.String())
	require.Equal(t, "0x0100000000000000000000000000000000000000000000000000000000000001", encoding.Hex.EncodePrefixed(got.ReturnInfo.PaymasterValidationData.FillBytes(make([]byte, 32))))
	require.Equal(t, []byte{0xc0, 0xff, 0xee}, got.ReturnInfo.PaymasterContext)
	require.Equal(t, "1000 86400", got.SenderInfo.Stake.String()+" "+got.SenderInfo.UnstakeDelaySec.String())
	require.Equal(t, "2000 172800", got.FactoryInfo.Stake.String()+" "+got.FactoryInfo.UnstakeDelaySec.String())
	require.Equal(t, "3000 259200", got.PaymasterInfo.Stake.String()+" "+got.PaymasterInfo.UnstakeDelaySec.String())
	require.Equal(t, "0x90F79bf6EB2c4f870365E785982E1f101E93b906", got.AggregatorInfo.Aggregator.String())
	require.Equal(t, "4000 345600", got.AggregatorInfo.StakeInfo.Stake.String()+" "+got.AggregatorInfo.StakeInfo.UnstakeDelaySec.String())

	execution, err := encoding.Hex.Decode("0x000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000330200000000000000000000000000000000000000000000000000000c9140fb4400000000000000000000000000000000000000000000000000000000000000000010000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000100000000000000000000000000000000000000000000000000000000000000c000000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000001")
	require.NoError(t, err)
	result, err := DecodeSimulateHandleOp(execution)
	require.NoError(t, err)
	require.Equal(t, NewExecutionResult(big.NewInt(208928), big.NewInt(221088000000000), big.NewInt(1), big.NewInt(0), true, append(make([]byte, 31), 1)).TargetResult, result.TargetResult)
	require.Equal(t, "208928 221088000000000 1 0 true", fmt.Sprint(result.PreOpGas, result.Paid, result.AccountValidationData, result.PaymasterValidationData, result.TargetSuccess))

	for _, data := range [][]byte{nil, {0x00}, validation[:len(validation)-32], execution[:96]} {
		_, err = DecodeSimulateValidation(data)
		require.Error(t, err)
		require.ErrorContains(t, err, "erc4337: decodeSimulateValidation: ")
		_, err = DecodeSimulateHandleOp(data)
		require.Error(t, err)
		require.ErrorContains(t, err, "erc4337: decodeSimulateHandleOp: ")
	}
}

func TestParseValidationData(t *testing.T) {
	for _, tc := range []struct {
		name       string
		word       string
		aggregator string
		validAfter uint64
		validUntil uint64
		sigFailed  bool
	}{
		{"success no expiry", "0x0", "0x0000000000000000000000000000000000000000", 0, MaxValidUntil, false},
		{"signature failed", "0x1", "0x0000000000000000000000000000000000000001", 0, MaxValidUntil, true},
		{"aggregator with window", "0x6592008000006955b90090f79bf6eb2c4f870365e785982e1f101e93b906", "0x90F79bf6EB2c4f870365E785982E1f101E93b906", 1704067200, 1767225600, false},
		{"failed with validAfter only", "0x0100000000000000000000000000000000000000000000000000000000000001", "0x0000000000000000000000000000000000000001", 1 << 40, MaxValidUntil, true},
		{"all ones", "0x" + strings.Repeat("ff", 32), "0xFFfFfFffFFfffFFfFFfFFFFFffFFFffffFfFFFfF", MaxValidUntil, MaxValidUntil, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			word, err := encoding.Hex.DecodeBig(tc.word)
			require.NoError(t, err)
			got, err := ParseValidationData(word)
			require.NoError(t, err)
			require.Equal(t, tc.aggregator, got.Aggregator.String())
			require.Equal(t, tc.validAfter, got.ValidAfter)
			require.Equal(t, tc.validUntil, got.ValidUntil)
			require.Equal(t, tc.sigFailed, got.SigFailed())
		})
	}

	for _, word := range []*big.Int{nil, big.NewInt(-1), new(big.Int).Lsh(big.NewInt(1), 256)} {
		got, err := ParseValidationData(word)
		require.ErrorIs(t, err, bind.ErrInvalidRequest)
		require.EqualError(t, err, "erc4337: parseValidationData: invalid request: validation data is nil or out of uint256 range")
		require.Nil(t, got)
	}
	require.False(t, (*ValidationData)(nil).SigFailed())
}

func TestFailedOpReasonError(t *testing.T) {
	for _, tc := range []struct {
		reason   string
		sentinel error
		message  string
	}{
		{"AA21 didn't pay prefund", ErrPrefundNotPaid, `failed op: AA21 didn't pay prefund: "AA21 didn't pay prefund"`},
		{"UserOperation reverted during simulation with reason: AA23 reverted", ErrAccountReverted, `failed op: AA23 account reverted: "UserOperation reverted during simulation with reason: AA23 reverted"`},
		{"AA34 signature error", ErrPaymasterSignatureError, `failed op: AA34 paymaster signature error: "AA34 signature error"`},
		{"AA2 short", nil, `failed op: "AA2 short"`},
		{"", nil, `failed op: ""`},
	} {
		err := FailedOpReasonError(tc.reason)
		require.ErrorIs(t, err, ErrFailedOp)
		if tc.sentinel != nil {
			require.ErrorIs(t, err, tc.sentinel)
		}
		require.EqualError(t, err, tc.message)
	}
}

func TestAggregatorSelectors(t *testing.T) {
	require.Equal(t, "0x2dd81133", validateSignaturesFn.Selector().String())
	require.Equal(t, "0x062a422b", validateUserOpSignatureFn.Selector().String())
	require.Equal(t, "0xae574a43", aggregateSignaturesFn.Selector().String())
}

func TestAggregatorCalldataGoldens(t *testing.T) {
	op := UserOperation{
		Sender:               types.MustNewAddressFromHex("0x70997970C51812dc3A010C7d01b50e0d17dc79C8"),
		Nonce:                big.NewInt(7),
		CallData:             []byte{0xb6, 0x1d, 0x27, 0xf6},
		CallGasLimit:         big.NewInt(80000),
		VerificationGasLimit: big.NewInt(150000),
		PreVerificationGas:   big.NewInt(55000),
		MaxFeePerGas:         big.NewInt(30000000000),
		MaxPriorityFeePerGas: big.NewInt(1000000000),
		Signature:            []byte{0x12, 0x34},
	}

	validate, err := EncodeValidateSignatures([]UserOperation{op}, []byte{0xab, 0xcd})
	require.NoError(t, err)
	require.Equal(t, "0x2dd81133000000000000000000000000000000000000000000000000000000000000004000000000000000000000000000000000000000000000000000000000000002600000000000000000000000000000000000000000000000000000000000000001000000000000000000000000000000000000000000000000000000000000002000000000000000000000000070997970c51812dc3a010c7d01b50e0d17dc79c8000000000000000000000000000000000000000000000000000000000000000700000000000000000000000000000000000000000000000000000000000001200000000000000000000000000000000000000000000000000000000000000140000000000000000000000000000249f000000000000000000000000000013880000000000000000000000000000000000000000000000000000000000000d6d80000000000000000000000003b9aca00000000000000000000000006fc23ac00000000000000000000000000000000000000000000000000000000000000018000000000000000000000000000000000000000000000000000000000000001a000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000004b61d27f6000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000212340000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000002abcd000000000000000000000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(validate))
	single, err := EncodeValidateUserOpSignature(&op)
	require.NoError(t, err)
	require.Equal(t, "0x062a422b000000000000000000000000000000000000000000000000000000000000002000000000000000000000000070997970c51812dc3a010c7d01b50e0d17dc79c8000000000000000000000000000000000000000000000000000000000000000700000000000000000000000000000000000000000000000000000000000001200000000000000000000000000000000000000000000000000000000000000140000000000000000000000000000249f000000000000000000000000000013880000000000000000000000000000000000000000000000000000000000000d6d80000000000000000000000003b9aca00000000000000000000000006fc23ac00000000000000000000000000000000000000000000000000000000000000018000000000000000000000000000000000000000000000000000000000000001a000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000004b61d27f600000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000021234000000000000000000000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(single))
	aggregate, err := EncodeAggregateSignatures([]UserOperation{op})
	require.NoError(t, err)
	require.Equal(t, "0xae574a4300000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000001000000000000000000000000000000000000000000000000000000000000002000000000000000000000000070997970c51812dc3a010c7d01b50e0d17dc79c8000000000000000000000000000000000000000000000000000000000000000700000000000000000000000000000000000000000000000000000000000001200000000000000000000000000000000000000000000000000000000000000140000000000000000000000000000249f000000000000000000000000000013880000000000000000000000000000000000000000000000000000000000000d6d80000000000000000000000003b9aca00000000000000000000000006fc23ac00000000000000000000000000000000000000000000000000000000000000018000000000000000000000000000000000000000000000000000000000000001a000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000004b61d27f600000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000021234000000000000000000000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(aggregate))

	empty, err := EncodeValidateSignatures(nil, nil)
	require.NoError(t, err)
	explicit, err := EncodeValidateSignatures([]UserOperation{}, []byte{})
	require.NoError(t, err)
	require.Equal(t, explicit, empty)

	_, err = EncodeValidateSignatures([]UserOperation{{}}, nil)
	require.ErrorContains(t, err, "erc4337: encodeValidateSignatures: userOps[0]: ")
	_, err = EncodeValidateUserOpSignature(&UserOperation{})
	require.ErrorContains(t, err, "erc4337: encodeValidateUserOpSignature: ")
	_, err = EncodeAggregateSignatures([]UserOperation{{}})
	require.ErrorContains(t, err, "erc4337: encodeAggregateSignatures: userOps[0]: ")
}

func TestAggregatorDecoders(t *testing.T) {
	data, err := encoding.Hex.Decode("0x00000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000002abcd000000000000000000000000000000000000000000000000000000000000")
	require.NoError(t, err)
	sig, err := DecodeValidateUserOpSignature(data)
	require.NoError(t, err)
	require.Equal(t, []byte{0xab, 0xcd}, sig)
	sig, err = DecodeAggregateSignatures(data)
	require.NoError(t, err)
	require.Equal(t, []byte{0xab, 0xcd}, sig)

	_, err = DecodeValidateUserOpSignature([]byte{0x01})
	require.ErrorContains(t, err, "erc4337: decodeValidateUserOpSignature: ")
	_, err = DecodeAggregateSignatures([]byte{0x01})
	require.ErrorContains(t, err, "erc4337: decodeAggregateSignatures: ")
}

func TestDecodePostOpReverted(t *testing.T) {
	data, err := encoding.Hex.Decode("0xad7954bc00000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000004deadbeef00000000000000000000000000000000000000000000000000000000")
	require.NoError(t, err)
	reason, ok := DecodePostOpReverted(data)
	require.True(t, ok)
	require.Equal(t, []byte{0xde, 0xad, 0xbe, 0xef}, reason)

	for _, bad := range [][]byte{nil, data[:4], data[:40], {0xde, 0xad, 0xbe, 0xef}} {
		reason, ok := DecodePostOpReverted(bad)
		require.False(t, ok)
		require.Nil(t, reason)
	}
}

func TestConstantsReturnCopies(t *testing.T) {
	defaultEntryPointV08Copy := DefaultEntryPointV08()
	*defaultEntryPointV08Copy = types.Address{}
	require.NotEqual(t, defaultEntryPointV08Copy.String(), DefaultEntryPointV08().String())
	defaultEntryPointV09Copy := DefaultEntryPointV09()
	*defaultEntryPointV09Copy = types.Address{}
	require.NotEqual(t, defaultEntryPointV09Copy.String(), DefaultEntryPointV09().String())
	markerCopy := EIP7702Marker()
	*markerCopy = types.Address{}
	require.NotEqual(t, markerCopy.String(), EIP7702Marker().String())
	packedUserOperationTypehashCopy := PackedUserOperationTypehash()
	*packedUserOperationTypehashCopy = types.Hash{}
	require.NotEqual(t, packedUserOperationTypehashCopy.String(), PackedUserOperationTypehash().String())
	paymasterSignatureMagicCopy := PaymasterSignatureMagic()
	paymasterSignatureMagicCopy[0] ^= 0xff
	require.NotEqual(t, paymasterSignatureMagicCopy, PaymasterSignatureMagic())
	entryPointSimulationsCodeCopy := EntryPointSimulationsCode()
	entryPointSimulationsCodeCopy[0] ^= 0xff
	require.NotEqual(t, entryPointSimulationsCodeCopy, EntryPointSimulationsCode())
	entryPointSimulationsV09CodeCopy := EntryPointSimulationsV09Code()
	entryPointSimulationsV09CodeCopy[0] ^= 0xff
	require.NotEqual(t, entryPointSimulationsV09CodeCopy, EntryPointSimulationsV09Code())
}
