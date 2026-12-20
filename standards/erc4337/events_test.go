package erc4337

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestExtractRealSepoliaDeploymentBundle(t *testing.T) {
	deployedData, err := encoding.Hex.Decode("0x000000000000000000000000fcfa6dfeba7f3b9f66065e53d627189f8db5d72a0000000000000000000000005acb6c640a1e825180bcd73aab67d12e2f27fd15")
	require.NoError(t, err)
	eventData, err := encoding.Hex.Decode("0x000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000010000000000000000000000000000000000000000000000000000979efff15ac60000000000000000000000000000000000000000000000000000000000196a62")
	require.NoError(t, err)
	entryPoint := types.MustNewAddressFromHex("0x4337084D9E255Ff0702461CF8895CE9E3b5Ff108")
	txHash := types.MustNewHashFromHex("0x6fc2813f05b37000f568fcd7c3d2b49c726fcd17cf82e15d61a5d3748d276ce4")
	logs := []core.Log{
		{
			Address: entryPoint,
			Topics: []types.Hash{
				*types.MustNewHashFromHex("0xd51a9c61267aa6196961883ecf5ff2da6619c37dac0fa92122513fb32c032d2d"),
				*types.MustNewHashFromHex("0xdd2a95ee82d325baa0c3ac0b77fd76c9264fd08aa5e4c5c0ff05c57acb241893"),
				*types.MustNewHashFromHex("0x000000000000000000000000d0787cada23ef5999b43fa50e862829cc684e52a"),
			},
			Data:        deployedData,
			BlockNumber: 12301770,
			TxHash:      txHash,
			LogIndex:    51,
		},
		{
			Address:     entryPoint,
			Topics:      []types.Hash{*types.MustNewHashFromHex("0xbb47ee3e183a558b1a2ff0874b079f3fc5478b7454eacf2bfc5af2ff5878f972")},
			Data:        []byte{},
			BlockNumber: 12301770,
			TxHash:      txHash,
			LogIndex:    53,
		},
		{
			Address: entryPoint,
			Topics: []types.Hash{
				*types.MustNewHashFromHex("0x49628fd1471006c1482da88028e9ce4dbb080b815c9b0344d39e5a8e6ec1419f"),
				*types.MustNewHashFromHex("0xdd2a95ee82d325baa0c3ac0b77fd76c9264fd08aa5e4c5c0ff05c57acb241893"),
				*types.MustNewHashFromHex("0x000000000000000000000000d0787cada23ef5999b43fa50e862829cc684e52a"),
				*types.MustNewHashFromHex("0x0000000000000000000000005acb6c640a1e825180bcd73aab67d12e2f27fd15"),
			},
			Data:        eventData,
			BlockNumber: 12301770,
			TxHash:      txHash,
			LogIndex:    57,
		},
	}

	deployments, err := ExtractAccountDeployments(logs)
	require.NoError(t, err)
	require.Len(t, deployments, 1)
	require.Equal(t, entryPoint.String(), deployments[0].Contract.String())
	require.Equal(t, "0xdd2a95ee82d325baa0c3ac0b77fd76c9264fd08aa5e4c5c0ff05c57acb241893", deployments[0].UserOpHash.String())
	require.Equal(t, "0xD0787CadA23Ef5999b43fA50e862829cc684e52A", deployments[0].Sender.String())
	require.Equal(t, "0xFCfa6DfEBA7F3b9f66065e53d627189F8Db5D72A", deployments[0].Factory.String())
	require.Equal(t, "0x5acb6C640A1E825180bCD73AAb67d12E2F27Fd15", deployments[0].Paymaster.String())

	befores, err := ExtractBeforeExecutions(logs)
	require.NoError(t, err)
	require.Len(t, befores, 1)
	require.Equal(t, entryPoint.String(), befores[0].Contract.String())

	events, err := ExtractUserOperationEvents(logs)
	require.NoError(t, err)
	require.Len(t, events, 1)
	require.Equal(t, entryPoint.String(), events[0].Contract.String())
	require.Equal(t, "0xdd2a95ee82d325baa0c3ac0b77fd76c9264fd08aa5e4c5c0ff05c57acb241893", events[0].UserOpHash.String())
	require.Equal(t, "0xD0787CadA23Ef5999b43fA50e862829cc684e52A", events[0].Sender.String())
	require.Equal(t, "0x5acb6C640A1E825180bCD73AAb67d12E2F27Fd15", events[0].Paymaster.String())
	require.Zero(t, events[0].Nonce.Sign())
	require.True(t, events[0].Success)
	require.Equal(t, "166709154634438", events[0].ActualGasCost.String())
	require.Equal(t, "1665634", events[0].ActualGasUsed.String())

	for _, extract := range []func([]core.Log) (int, error){
		func(l []core.Log) (int, error) {
			got, err := ExtractUserOperationRevertReasons(l)
			return len(got), err
		},
		func(l []core.Log) (int, error) { got, err := ExtractPostOpRevertReasons(l); return len(got), err },
		func(l []core.Log) (int, error) {
			got, err := ExtractUserOperationPrefundTooLows(l)
			return len(got), err
		},
		func(l []core.Log) (int, error) {
			got, err := ExtractSignatureAggregatorChanges(l)
			return len(got), err
		},
		func(l []core.Log) (int, error) { got, err := ExtractDeposits(l); return len(got), err },
		func(l []core.Log) (int, error) { got, err := ExtractWithdrawals(l); return len(got), err },
		func(l []core.Log) (int, error) { got, err := ExtractStakeLocks(l); return len(got), err },
		func(l []core.Log) (int, error) { got, err := ExtractStakeUnlocks(l); return len(got), err },
		func(l []core.Log) (int, error) { got, err := ExtractStakeWithdrawals(l); return len(got), err },
	} {
		n, err := extract(logs)
		require.NoError(t, err)
		require.Zero(t, n)
	}
}

func TestExtractRealSepoliaRevertReasons(t *testing.T) {
	revertData, err := encoding.Hex.Decode("0x0000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000004000000000000000000000000000000000000000000000000000000000000000c45a154675000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000400000000000000000000000000000000000000000000000000000000000000044fd71c2d400000000000000000000000000000000000000000000000000000000000006b000000000000000000000000000000000000000000000000000000000000000290000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000")
	require.NoError(t, err)
	failedData, err := encoding.Hex.Decode("0x0000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000f9b30f9553400000000000000000000000000000000000000000000000000000000000c7d74")
	require.NoError(t, err)
	postOpData, err := encoding.Hex.Decode("0x000000000000000000000000000000000000000000000000000000000000001b00000000000000000000000000000000000000000000000000000000000000400000000000000000000000000000000000000000000000000000000000000064ad7954bc000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000047939f4240000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000")
	require.NoError(t, err)
	entryPoint := types.MustNewAddressFromHex("0x4337084D9E255Ff0702461CF8895CE9E3b5Ff108")
	logs := []core.Log{
		{
			Address: entryPoint,
			Topics: []types.Hash{
				*types.MustNewHashFromHex("0x1c4fada7374c0a9ee8841fc38afe82932dc0f8e69012e927f061a8bae611a201"),
				*types.MustNewHashFromHex("0x6d3c2ad357e92eeec11ee032ecfeb8757943c81ebda38a8f489d75bf13b3374a"),
				*types.MustNewHashFromHex("0x0000000000000000000000008961cbbc4d01347f6b6f4e21a7780d33817a78a9"),
			},
			Data:        revertData,
			BlockNumber: 12286374,
			TxHash:      types.MustNewHashFromHex("0xf128007315e48d44bfa727dae0a85d2e4e4c9f5c775a54402ff5de8091f82a8a"),
			LogIndex:    281,
		},
		{
			Address: entryPoint,
			Topics: []types.Hash{
				*types.MustNewHashFromHex("0x49628fd1471006c1482da88028e9ce4dbb080b815c9b0344d39e5a8e6ec1419f"),
				*types.MustNewHashFromHex("0x6d3c2ad357e92eeec11ee032ecfeb8757943c81ebda38a8f489d75bf13b3374a"),
				*types.MustNewHashFromHex("0x0000000000000000000000008961cbbc4d01347f6b6f4e21a7780d33817a78a9"),
				*types.MustNewHashFromHex("0x0000000000000000000000003ba9a96ee3eff3a69e2b18886acf52027eff8966"),
			},
			Data:        failedData,
			BlockNumber: 12286374,
			TxHash:      types.MustNewHashFromHex("0xf128007315e48d44bfa727dae0a85d2e4e4c9f5c775a54402ff5de8091f82a8a"),
			LogIndex:    284,
		},
		{
			Address: entryPoint,
			Topics: []types.Hash{
				*types.MustNewHashFromHex("0xf62676f440ff169a3a9afdbf812e89e7f95975ee8e5c31214ffdef631c5f4792"),
				*types.MustNewHashFromHex("0x5d2539e8ec262e59056c07f200e357430e19a32987fa7ad1898eada644b7590f"),
				*types.MustNewHashFromHex("0x000000000000000000000000391619c39b3a7259a46b4f763fa0aaa9a12bffd5"),
			},
			Data:        postOpData,
			BlockNumber: 12299616,
			TxHash:      types.MustNewHashFromHex("0xe85f21a0027ee170344416b7517836274aa8f0eb8829e71deb3a3e006ee2bbf2"),
			LogIndex:    55,
		},
	}

	reverts, err := ExtractUserOperationRevertReasons(logs)
	require.NoError(t, err)
	require.Len(t, reverts, 1)
	require.Equal(t, "0x6d3c2ad357e92eeec11ee032ecfeb8757943c81ebda38a8f489d75bf13b3374a", reverts[0].UserOpHash.String())
	require.Equal(t, "0x8961CBBC4D01347F6B6f4e21a7780d33817a78A9", reverts[0].Sender.String())
	require.Zero(t, reverts[0].Nonce.Sign())
	require.Len(t, reverts[0].RevertReason, 196)
	require.Equal(t, "0x5a154675", encoding.Hex.EncodePrefixed(reverts[0].RevertReason[:4]))

	events, err := ExtractUserOperationEvents(logs)
	require.NoError(t, err)
	require.Len(t, events, 1)
	require.False(t, events[0].Success)
	require.Equal(t, "0x3BA9A96eE3eFf3A69E2B18886AcF52027EFF8966", events[0].Paymaster.String())
	require.Equal(t, "17159215994164", events[0].ActualGasCost.String())
	require.Equal(t, "818548", events[0].ActualGasUsed.String())

	postOps, err := ExtractPostOpRevertReasons(logs)
	require.NoError(t, err)
	require.Len(t, postOps, 1)
	require.Equal(t, "0x5d2539e8ec262e59056c07f200e357430e19a32987fa7ad1898eada644b7590f", postOps[0].UserOpHash.String())
	require.Equal(t, "0x391619C39B3a7259A46B4f763Fa0AAA9A12BFfd5", postOps[0].Sender.String())
	require.Equal(t, int64(27), postOps[0].Nonce.Int64())
	mapped := DecodeError(postOps[0].RevertReason)
	require.ErrorIs(t, mapped, ErrPostOpReverted)
}

func TestExtractRealSepoliaStakeManagerLogs(t *testing.T) {
	withdrawnData, err := encoding.Hex.Decode("0x0000000000000000000000003ea83ddbdecd283d5782f723e186a86f79c1334600000000000000000000000000000000000000000000000000d0e88ff0a68db4")
	require.NoError(t, err)
	lockedData, err := encoding.Hex.Decode("0x0000000000000000000000000000000000000000000000000de0b6b3a76400000000000000000000000000000000000000000000000000000000000000015180")
	require.NoError(t, err)
	depositedData, err := encoding.Hex.Decode("0x00000000000000000000000000000000000000000000000025539773f0495bb8")
	require.NoError(t, err)
	entryPoint := types.MustNewAddressFromHex("0x4337084D9E255Ff0702461CF8895CE9E3b5Ff108")
	logs := []core.Log{
		{
			Address:     entryPoint,
			Topics:      []types.Hash{*types.MustNewHashFromHex("0xd1c19fbcd4551a5edfb66d43d2e337c04837afda3482b42bdf569a8fccdae5fb"), *types.MustNewHashFromHex("0x000000000000000000000000cb40972a8c75ffd2cb9baff60acb21427de66162")},
			Data:        withdrawnData,
			BlockNumber: 12256400,
			TxHash:      types.MustNewHashFromHex("0x4137a74027bdb5ead7ad2039dceb1f669f714c6c70ce7bd8d8033ced83fb8041"),
			LogIndex:    206,
		},
		{
			Address:     entryPoint,
			Topics:      []types.Hash{*types.MustNewHashFromHex("0xa5ae833d0bb1dcd632d98a8b70973e8516812898e19bf27b70071ebc8dc52c01"), *types.MustNewHashFromHex("0x000000000000000000000000fafa252ee2829a9d61100d9252706eb75f23bf14")},
			Data:        lockedData,
			BlockNumber: 12277940,
			TxHash:      types.MustNewHashFromHex("0xd788f9180071d973c1c3ac919e05fcc3a08fb7a1fa07c75f22f34c2122de648d"),
			LogIndex:    46,
		},
		{
			Address:     entryPoint,
			Topics:      []types.Hash{*types.MustNewHashFromHex("0x2da466a7b24304f47e87fa2e1e5a81b9831ce54fec19055ce277ca2f39ba42c4"), *types.MustNewHashFromHex("0x000000000000000000000000b93f01d3e3dd2ad02655d7daa212901b784d7410")},
			Data:        depositedData,
			BlockNumber: 12301518,
			TxHash:      types.MustNewHashFromHex("0x421ac969925e8d1f0fcdb2203258510097bf4fb237517131d56242a381670a14"),
			LogIndex:    178,
		},
	}

	withdrawals, err := ExtractWithdrawals(logs)
	require.NoError(t, err)
	require.Len(t, withdrawals, 1)
	require.Equal(t, entryPoint.String(), withdrawals[0].Contract.String())
	require.Equal(t, "0xcB40972A8c75Ffd2cB9baFf60AcB21427De66162", withdrawals[0].Account.String())
	require.Equal(t, "0x3EA83DDbdECd283D5782f723E186a86F79C13346", withdrawals[0].WithdrawAddress.String())
	require.Equal(t, "58802500071230900", withdrawals[0].Amount.String())

	locks, err := ExtractStakeLocks(logs)
	require.NoError(t, err)
	require.Len(t, locks, 1)
	require.Equal(t, "0xfaFA252eE2829A9d61100d9252706EB75f23bF14", locks[0].Account.String())
	require.Equal(t, "1000000000000000000", locks[0].TotalStaked.String())
	require.Equal(t, int64(86400), locks[0].UnstakeDelaySec.Int64())

	deposits, err := ExtractDeposits(logs)
	require.NoError(t, err)
	require.Len(t, deposits, 1)
	require.Equal(t, "0xB93F01D3e3dd2AD02655d7dAa212901B784d7410", deposits[0].Account.String())
	require.Equal(t, "2689659926678690744", deposits[0].TotalDeposit.String())

	stakeWithdrawals, err := ExtractStakeWithdrawals(logs)
	require.NoError(t, err)
	require.Empty(t, stakeWithdrawals)
}

func TestExtractEncodedLogs(t *testing.T) {
	entryPoint := types.MustNewAddressFromHex("0x4337084D9E255Ff0702461CF8895CE9E3b5Ff108")
	account := types.MustNewAddressFromHex("0x70997970C51812dc3A010C7d01b50e0d17dc79C8")
	other := types.MustNewAddressFromHex("0x3C44CdDdB6a900fa2b585dd299e03d12FA4293BC")
	accountTopic := types.MustNewHashFromHex("0x00000000000000000000000070997970c51812dc3a010c7d01b50e0d17dc79c8")
	userOpHash := types.MustNewHashFromHex("0x6d3c2ad357e92eeec11ee032ecfeb8757943c81ebda38a8f489d75bf13b3374a")
	prefundData, err := abi.Pack(abi.NewTypes(abi.Uint256), big.NewInt(4))
	require.NoError(t, err)
	unlockData, err := abi.Pack(abi.NewTypes(abi.Uint256), big.NewInt(1767225600))
	require.NoError(t, err)
	stakeWithdrawnData, err := abi.Pack(abi.NewTypes(abi.Address, abi.Uint256), other, big.NewInt(500))
	require.NoError(t, err)
	logs := []core.Log{
		{Address: entryPoint, Topics: []types.Hash{*types.MustNewHashFromHex("0x67b4fa9642f42120bf031f3051d1824b0fe25627945b27b8a6a65d5761d5482e"), *userOpHash, *accountTopic}, Data: prefundData},
		{Address: entryPoint, Topics: []types.Hash{*types.MustNewHashFromHex("0x575ff3acadd5ab348fe1855e217e0f3678f8d767d7494c9f9fefbee2e17cca4d"), *accountTopic}, Data: []byte{}},
		{Address: entryPoint, Topics: []types.Hash{*types.MustNewHashFromHex("0xfa9b3c14cc825c412c9ed81b3ba365a5b459439403f18829e572ed53a4180f0a"), *accountTopic}, Data: unlockData},
		{Address: entryPoint, Topics: []types.Hash{*types.MustNewHashFromHex("0xb7c918e0e249f999e965cafeb6c664271b3f4317d296461500e71da39f0cbda3"), *accountTopic}, Data: stakeWithdrawnData},
	}

	prefunds, err := ExtractUserOperationPrefundTooLows(logs)
	require.NoError(t, err)
	require.Len(t, prefunds, 1)
	require.Equal(t, userOpHash.String(), prefunds[0].UserOpHash.String())
	require.Equal(t, account.String(), prefunds[0].Sender.String())
	require.Equal(t, int64(4), prefunds[0].Nonce.Int64())

	changes, err := ExtractSignatureAggregatorChanges(logs)
	require.NoError(t, err)
	require.Len(t, changes, 1)
	require.Equal(t, account.String(), changes[0].Aggregator.String())

	unlocks, err := ExtractStakeUnlocks(logs)
	require.NoError(t, err)
	require.Len(t, unlocks, 1)
	require.Equal(t, account.String(), unlocks[0].Account.String())
	require.Equal(t, int64(1767225600), unlocks[0].WithdrawTime.Int64())

	stakeWithdrawals, err := ExtractStakeWithdrawals(logs)
	require.NoError(t, err)
	require.Len(t, stakeWithdrawals, 1)
	require.Equal(t, account.String(), stakeWithdrawals[0].Account.String())
	require.Equal(t, other.String(), stakeWithdrawals[0].WithdrawAddress.String())
	require.Equal(t, int64(500), stakeWithdrawals[0].Amount.Int64())
}

func TestExtractSkipsAndRejects(t *testing.T) {
	entryPoint := types.MustNewAddressFromHex("0x4337084D9E255Ff0702461CF8895CE9E3b5Ff108")
	userOperationTopic := types.MustNewHashFromHex("0x49628fd1471006c1482da88028e9ce4dbb080b815c9b0344d39e5a8e6ec1419f")
	depositedTopic := types.MustNewHashFromHex("0x2da466a7b24304f47e87fa2e1e5a81b9831ce54fec19055ce277ca2f39ba42c4")
	word := types.MustNewHashFromHex("0x000000000000000000000000b93f01d3e3dd2ad02655d7daa212901b784d7410")

	skipped := []core.Log{
		{Address: entryPoint},
		{Address: entryPoint, Topics: []types.Hash{{}}},
		{Address: entryPoint, Topics: []types.Hash{*depositedTopic}, Data: make([]byte, 32)},
		{Address: entryPoint, Topics: []types.Hash{*depositedTopic, *word, *word}, Data: make([]byte, 32)},
		{Address: entryPoint, Topics: []types.Hash{*userOperationTopic, *word, *word}, Data: make([]byte, 128)},
		{Address: entryPoint, Topics: []types.Hash{*word, *word}, Data: make([]byte, 32)},
	}
	deposits, err := ExtractDeposits(skipped)
	require.NoError(t, err)
	require.Empty(t, deposits)
	events, err := ExtractUserOperationEvents(skipped)
	require.NoError(t, err)
	require.Empty(t, events)

	deposits, err = ExtractDeposits([]core.Log{{Address: entryPoint, Topics: []types.Hash{*depositedTopic, *word}, Data: make([]byte, 31)}})
	require.ErrorContains(t, err, "erc4337: extractDeposits: logs[0]: ")
	require.Nil(t, deposits)
	badBool := make([]byte, 128)
	badBool[63] = 2
	events, err = ExtractUserOperationEvents([]core.Log{{Address: entryPoint, Topics: []types.Hash{*userOperationTopic, *word, *word, *word}, Data: badBool}})
	require.ErrorContains(t, err, "erc4337: extractUserOperationEvents: logs[0]: ")
	require.Nil(t, events)
	dirtyAddress := types.MustNewHashFromHex("0x010000000000000000000000b93f01d3e3dd2ad02655d7daa212901b784d7410")
	deposits, err = ExtractDeposits([]core.Log{{Address: entryPoint, Topics: []types.Hash{*depositedTopic, *dirtyAddress}, Data: make([]byte, 32)}})
	require.ErrorContains(t, err, "erc4337: extractDeposits: logs[0]: ")
	require.Nil(t, deposits)
}

func TestExtractV09InitCodeEvents(t *testing.T) {
	entryPoint := types.MustNewAddressFromHex("0x433709009B8330FDa32311DF1C2AFA402eD8D009")
	opHash := types.MustNewHashFromHex("0xdd2a95ee82d325baa0c3ac0b77fd76c9264fd08aa5e4c5c0ff05c57acb241893")
	sender := types.MustNewAddressFromHex("0xd0787cada23ef5999b43fa50e862829cc684e52a")
	factory := types.MustNewAddressFromHex("0xfcfa6dfeba7f3b9f66065e53d627189f8db5d72a")
	factoryWord, err := encoding.Hex.Decode("0x000000000000000000000000fcfa6dfeba7f3b9f66065e53d627189f8db5d72a")
	require.NoError(t, err)
	ignoredTopic := types.MustNewHashFromHex("0xa39bcda08ffd11bafb11c4f170ef24fc6dc1a9d1b0394d90dbd19e0b919050e9")
	initializedTopic := types.MustNewHashFromHex("0x7c9f9ade6a03a0bba484e52df872467a270e798ffc1adab9dfaa8d0e627f0544")
	senderTopic := types.MustNewHashFromHex("0x000000000000000000000000d0787cada23ef5999b43fa50e862829cc684e52a")
	factoryTopic := types.MustNewHashFromHex("0x000000000000000000000000fcfa6dfeba7f3b9f66065e53d627189f8db5d72a")

	logs := []core.Log{
		{Address: entryPoint, Topics: []types.Hash{*ignoredTopic, *opHash, *senderTopic}, Data: factoryWord},
		{Address: entryPoint, Topics: []types.Hash{*initializedTopic, *opHash, *senderTopic, *factoryTopic}},
		{Address: entryPoint, Topics: []types.Hash{*ignoredTopic, *opHash}, Data: factoryWord},
		{Address: entryPoint, Topics: []types.Hash{*initializedTopic, *opHash, *senderTopic}},
		{Address: entryPoint},
	}

	ignored, err := ExtractIgnoredInitCodes(logs)
	require.NoError(t, err)
	require.Len(t, ignored, 1)
	require.True(t, ignored[0].Contract.Equal(entryPoint))
	require.True(t, ignored[0].UserOpHash.Equal(opHash))
	require.True(t, ignored[0].Sender.Equal(sender))
	require.True(t, ignored[0].UnusedFactory.Equal(factory))

	initialized, err := ExtractEIP7702AccountInitializations(logs)
	require.NoError(t, err)
	require.Len(t, initialized, 1)
	require.True(t, initialized[0].Contract.Equal(entryPoint))
	require.True(t, initialized[0].UserOpHash.Equal(opHash))
	require.True(t, initialized[0].Sender.Equal(sender))
	require.True(t, initialized[0].Delegate.Equal(factory))

	_, err = ExtractIgnoredInitCodes([]core.Log{{Address: entryPoint, Topics: []types.Hash{*ignoredTopic, *opHash, *senderTopic}, Data: factoryWord[:31]}})
	require.ErrorContains(t, err, "erc4337: extractIgnoredInitCodes: logs[0]: ")
	_, err = ExtractEIP7702AccountInitializations([]core.Log{{Address: entryPoint, Topics: []types.Hash{*initializedTopic, *opHash, *opHash, *factoryTopic}}})
	require.ErrorContains(t, err, "erc4337: extractEIP7702AccountInitializations: logs[0]: ")
}
