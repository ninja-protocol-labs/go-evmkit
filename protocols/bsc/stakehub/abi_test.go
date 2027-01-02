package stakehub

import (
	"errors"
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestSelectorsMatchCast(t *testing.T) {
	for _, tc := range []struct {
		name string
		data []byte
		want string
	}{
		{"BREATHE_BLOCK_INTERVAL", EncodeBreatheBlockInterval(), "0x1fa8882b"},
		{"DEAD_ADDRESS", EncodeDeadAddress(), "0x4e6fd6c4"},
		{"INIT_MAX_NUMBER_NODE_ID", EncodeInitMaxNumberNodeID(), "0xc166f58a"},
		{"LOCK_AMOUNT", EncodeLockAmount(), "0x8a4d3fa8"},
		{"REDELEGATE_FEE_RATE_BASE", EncodeRedelegateFeeRateBase(), "0xd115a206"},
		{"downtimeJailTime", EncodeDowntimeJailTime(), "0x76e7d6d6"},
		{"downtimeSlashAmount", EncodeDowntimeSlashAmount(), "0xd8ca511f"},
		{"felonyJailTime", EncodeFelonyJailTime(), "0xf1f74d84"},
		{"felonySlashAmount", EncodeFelonySlashAmount(), "0xbdceadf3"},
		{"getProtector", EncodeProtector(), "0xdd42a1dd"},
		{"isPaused", EncodeIsPaused(), "0xb187bd26"},
		{"maxElectedValidators", EncodeMaxElectedValidators(), "0xc473318f"},
		{"maxFelonyBetweenBreatheBlock", EncodeMaxFelonyBetweenBreatheBlock(), "0xff69ab61"},
		{"maxNodeIDs", EncodeMaxNodeIDs(), "0xca47908f"},
		{"minDelegationBNBChange", EncodeMinDelegationBNBChange(), "0x38409988"},
		{"minSelfDelegationBNB", EncodeMinSelfDelegationBNB(), "0x0661806e"},
		{"numOfJailed", EncodeNumOfJailed(), "0xdaacdb66"},
		{"redelegateFeeRate", EncodeRedelegateFeeRate(), "0xe992aaf5"},
		{"transferGasLimit", EncodeTransferGasLimit(), "0xe8f67c3b"},
		{"unbondPeriod", EncodeUnbondPeriod(), "0xfc0c5ff1"},
		{"totalPooledBNB", EncodeTotalPooledBNB(), "0x15d1f898"},
		{"validator", EncodeValidator(), "0x3a5381b5"},
	} {
		require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(tc.data), tc.name)
	}
}

func TestAddressEncodersMatchCast(t *testing.T) {
	operator := types.MustNewAddressFromHex("0x773760b0708a5Cc369c346993a0c225D8e4043B1")
	delegator := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")

	for _, tc := range []struct {
		name   string
		encode func(*types.Address) ([]byte, error)
		arg    *types.Address
		want   string
	}{
		{"agentToOperator", EncodeAgentToOperator, operator, "0x2e8e8c71000000000000000000000000773760b0708a5cc369c346993a0c225d8e4043b1"},
		{"blackList", EncodeIsBlackListed, operator, "0x4838d165000000000000000000000000773760b0708a5cc369c346993a0c225d8e4043b1"},
		{"consensusExpiration", EncodeConsensusExpiration, operator, "0x663706d3000000000000000000000000773760b0708a5cc369c346993a0c225d8e4043b1"},
		{"consensusToOperator", EncodeConsensusToOperator, operator, "0x86d54506000000000000000000000000773760b0708a5cc369c346993a0c225d8e4043b1"},
		{"getValidatorAgent", EncodeValidatorAgent, operator, "0x2b727c86000000000000000000000000773760b0708a5cc369c346993a0c225d8e4043b1"},
		{"getValidatorBasicInfo", EncodeValidatorBasicInfo, operator, "0xcbb04d9d000000000000000000000000773760b0708a5cc369c346993a0c225d8e4043b1"},
		{"getValidatorCommission", EncodeValidatorCommission, operator, "0x6ec01b27000000000000000000000000773760b0708a5cc369c346993a0c225d8e4043b1"},
		{"getValidatorConsensusAddress", EncodeValidatorConsensusAddress, operator, "0x059ddd22000000000000000000000000773760b0708a5cc369c346993a0c225d8e4043b1"},
		{"getValidatorCreditContract", EncodeValidatorCreditContract, operator, "0xdbda7fb3000000000000000000000000773760b0708a5cc369c346993a0c225d8e4043b1"},
		{"getValidatorDescription", EncodeValidatorDescription, operator, "0xa43569b3000000000000000000000000773760b0708a5cc369c346993a0c225d8e4043b1"},
		{"getValidatorUpdateTime", EncodeValidatorUpdateTime, operator, "0xbfff0475000000000000000000000000773760b0708a5cc369c346993a0c225d8e4043b1"},
		{"getValidatorVoteAddress", EncodeValidatorVoteAddress, operator, "0x6f8e2fa4000000000000000000000000773760b0708a5cc369c346993a0c225d8e4043b1"},
		{"claimableUnbondRequest", EncodeClaimableUnbondRequest, delegator, "0x2f2d448a000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d52"},
		{"getPooledBNB", EncodePooledBNB, delegator, "0x0913db47000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d52"},
		{"pendingUnbondRequest", EncodePendingUnbondRequest, delegator, "0x038c0023000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d52"},
		{"unbondSequence", EncodeUnbondSequence, delegator, "0xc2cde2b2000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d52"},
	} {
		data, err := tc.encode(tc.arg)
		require.NoError(t, err, tc.name)
		require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(data), tc.name)
	}

	for _, tc := range []struct {
		name   string
		encode func(*big.Int) ([]byte, error)
		want   string
	}{
		{"getPooledBNBByShares", EncodePooledBNBByShares, "0x91faf0b40000000000000000000000000000000000000000000000000000000000000007"},
		{"getSharesByPooledBNB", EncodeSharesByPooledBNB, "0x647df7590000000000000000000000000000000000000000000000000000000000000007"},
		{"rewardRecord", EncodeRewardRecord, "0xaa1966cd0000000000000000000000000000000000000000000000000000000000000007"},
		{"totalPooledBNBRecord", EncodeTotalPooledBNBRecord, "0x6bbf22490000000000000000000000000000000000000000000000000000000000000007"},
	} {
		data, err := tc.encode(big.NewInt(7))
		require.NoError(t, err, tc.name)
		require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(data), tc.name)
	}
}

func TestMultiArgEncodersMatchCast(t *testing.T) {
	a := types.MustNewAddressFromHex("0x773760b0708a5Cc369c346993a0c225D8e4043B1")
	b := types.MustNewAddressFromHex("0x696606f04f7597F444265657C8c13039Fd759b14")
	delegator := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	vote, err := encoding.Hex.Decode("0xabababababababababababababababababababababababababababababababababababababababababababababababab")
	require.NoError(t, err)

	data, err := EncodeDelegate(a, true)
	require.NoError(t, err)
	require.Equal(t, "0x982ef0a7000000000000000000000000773760b0708a5cc369c346993a0c225d8e4043b10000000000000000000000000000000000000000000000000000000000000001", encoding.Hex.EncodePrefixed(data))
	data, err = EncodeUndelegate(a, big.NewInt(1_000_000_000_000_000_000))
	require.NoError(t, err)
	require.Equal(t, "0x4d99dd16000000000000000000000000773760b0708a5cc369c346993a0c225d8e4043b10000000000000000000000000000000000000000000000000de0b6b3a7640000", encoding.Hex.EncodePrefixed(data))
	data, err = EncodeRedelegate(a, b, big.NewInt(5), false)
	require.NoError(t, err)
	require.Equal(t, "0x59491871000000000000000000000000773760b0708a5cc369c346993a0c225d8e4043b1000000000000000000000000696606f04f7597f444265657c8c13039fd759b1400000000000000000000000000000000000000000000000000000000000000050000000000000000000000000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(data))
	data, err = EncodeClaim(a, big.NewInt(0))
	require.NoError(t, err)
	require.Equal(t, "0xaad3ec96000000000000000000000000773760b0708a5cc369c346993a0c225d8e4043b10000000000000000000000000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(data))
	data, err = EncodeClaimBatch([]*types.Address{a, b}, []*big.Int{big.NewInt(0), big.NewInt(2)})
	require.NoError(t, err)
	require.Equal(t, "0xd7c2dfc8000000000000000000000000000000000000000000000000000000000000004000000000000000000000000000000000000000000000000000000000000000a00000000000000000000000000000000000000000000000000000000000000002000000000000000000000000773760b0708a5cc369c346993a0c225d8e4043b1000000000000000000000000696606f04f7597f444265657c8c13039fd759b14000000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000002", encoding.Hex.EncodePrefixed(data))
	data, err = EncodeValidators(big.NewInt(0), big.NewInt(10))
	require.NoError(t, err)
	require.Equal(t, "0xbff02e200000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000a", encoding.Hex.EncodePrefixed(data))
	data, err = EncodeValidatorElectionInfo(big.NewInt(5), big.NewInt(0))
	require.NoError(t, err)
	require.Equal(t, "0x63a036b500000000000000000000000000000000000000000000000000000000000000050000000000000000000000000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(data))
	data, err = EncodeNodeIDs([]*types.Address{a})
	require.NoError(t, err)
	require.Equal(t, "0x367dad4900000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000001000000000000000000000000773760b0708a5cc369c346993a0c225d8e4043b1", encoding.Hex.EncodePrefixed(data))
	data, err = EncodeVoteToOperator(vote)
	require.NoError(t, err)
	require.Equal(t, "0x17b4f35300000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000030abababababababababababababababababababababababababababababababababababababababababababababababab00000000000000000000000000000000", encoding.Hex.EncodePrefixed(data))
	data, err = EncodeVoteExpiration(vote)
	require.NoError(t, err)
	require.Equal(t, "0xefdbf0e100000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000030abababababababababababababababababababababababababababababababababababababababababababababababab00000000000000000000000000000000", encoding.Hex.EncodePrefixed(data))
	data, err = EncodeValidatorRewardRecord(a, big.NewInt(20000))
	require.NoError(t, err)
	require.Equal(t, "0xf80a3402000000000000000000000000773760b0708a5cc369c346993a0c225d8e4043b10000000000000000000000000000000000000000000000000000000000004e20", encoding.Hex.EncodePrefixed(data))
	data, err = EncodeValidatorTotalPooledBNBRecord(a, big.NewInt(20000))
	require.NoError(t, err)
	require.Equal(t, "0x8cd22b22000000000000000000000000773760b0708a5cc369c346993a0c225d8e4043b10000000000000000000000000000000000000000000000000000000000004e20", encoding.Hex.EncodePrefixed(data))
	data, err = EncodeUnbondRequest(delegator, big.NewInt(1))
	require.NoError(t, err)
	require.Equal(t, "0xd241c1ea000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d520000000000000000000000000000000000000000000000000000000000000001", encoding.Hex.EncodePrefixed(data))
	data, err = EncodeLockedBNBs(delegator, big.NewInt(0))
	require.NoError(t, err)
	require.Equal(t, "0xa9664feb000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d520000000000000000000000000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(data))

	_, err = EncodeUndelegate(a, big.NewInt(-1))
	require.ErrorContains(t, err, "stakehub: encodeUndelegate: ")
	_, err = EncodeValidators(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(0))
	require.ErrorContains(t, err, "stakehub: encodeValidators: ")
}

func TestStructDecoders(t *testing.T) {
	a := types.MustNewAddressFromHex("0x773760b0708a5Cc369c346993a0c225D8e4043B1")
	b := types.MustNewAddressFromHex("0x696606f04f7597F444265657C8c13039Fd759b14")
	ca := types.MustNewAddressFromHex("0x4AFc633E7B6bEB8e552ccddbE06Cca3754991E9A")
	cb := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	vote, err := encoding.Hex.Decode("0xabababababababababababababababababababababababababababababababababababababababababababababababab")
	require.NoError(t, err)
	id := types.MustNewHashFromHex("0x1111111111111111111111111111111111111111111111111111111111111111")

	basic, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Bool, abi.Uint256), big.NewInt(1700000000), true, big.NewInt(1800000000))
	require.NoError(t, err)
	gotBasic, err := DecodeValidatorBasicInfo(basic)
	require.NoError(t, err)
	require.Equal(t, "1700000000", gotBasic.CreatedTime.String())
	require.True(t, gotBasic.Jailed)
	require.Equal(t, "1800000000", gotBasic.JailUntil.String())

	commission, err := abi.Pack(abi.NewTypes(abi.Tuple(abi.Uint64, abi.Uint64, abi.Uint64)), []any{uint64(900), uint64(3000), uint64(700)})
	require.NoError(t, err)
	gotCommission, err := DecodeValidatorCommission(commission)
	require.NoError(t, err)
	require.Equal(t, NewCommission(900, 3000, 700), gotCommission)

	description, err := abi.Pack(abi.NewTypes(abi.Tuple(abi.String, abi.String, abi.String, abi.String)), []any{"Legend", "id", "https://example.org", ""})
	require.NoError(t, err)
	gotDescription, err := DecodeValidatorDescription(description)
	require.NoError(t, err)
	require.Equal(t, NewDescription("Legend", "id", "https://example.org", ""), gotDescription)

	page, err := abi.Pack(abi.NewTypes(abi.Slice(abi.Address), abi.Slice(abi.Address), abi.Uint256), []types.Address{*a, *b}, []types.Address{*ca, *cb}, big.NewInt(56))
	require.NoError(t, err)
	gotPage, err := DecodeValidators(page)
	require.NoError(t, err)
	require.Equal(t, []types.Address{*a, *b}, gotPage.Operators)
	require.Equal(t, []types.Address{*ca, *cb}, gotPage.Credits)
	require.Equal(t, "56", gotPage.Total.String())

	election, err := abi.Pack(abi.NewTypes(abi.Slice(abi.Address), abi.Slice(abi.Uint256), abi.Slice(abi.Bytes), abi.Uint256), []types.Address{*ca}, []*big.Int{big.NewInt(42)}, [][]byte{vote}, big.NewInt(56))
	require.NoError(t, err)
	gotElection, err := DecodeValidatorElectionInfo(election)
	require.NoError(t, err)
	require.Equal(t, []types.Address{*ca}, gotElection.ConsensusAddresses)
	require.Equal(t, "42", gotElection.VotingPowers[0].String())
	require.Equal(t, [][]byte{vote}, gotElection.VoteAddresses)
	require.Equal(t, "56", gotElection.Total.String())

	nodes, err := abi.Pack(abi.NewTypes(abi.Slice(abi.Address), abi.Slice(abi.Slice(abi.Bytes32))), []types.Address{*ca, *cb}, [][][]byte{{id.Bytes()}, {}})
	require.NoError(t, err)
	gotNodes, err := DecodeNodeIDs(nodes)
	require.NoError(t, err)
	require.Equal(t, []types.Address{*ca, *cb}, gotNodes.ConsensusAddresses)
	require.Equal(t, [][]types.Hash{{*id}, {}}, gotNodes.NodeIDs)

	unbond, err := abi.Pack(abi.NewTypes(abi.Tuple(abi.Uint256, abi.Uint256, abi.Uint256)), []any{big.NewInt(3), big.NewInt(4), big.NewInt(1800000000)})
	require.NoError(t, err)
	gotUnbond, err := DecodeUnbondRequest(unbond)
	require.NoError(t, err)
	require.Equal(t, "3", gotUnbond.Shares.String())
	require.Equal(t, "4", gotUnbond.BNBAmount.String())
	require.Equal(t, "1800000000", gotUnbond.UnlockTime.String())

	short, err := abi.Pack(abi.NewTypes(abi.Uint256), big.NewInt(1))
	require.NoError(t, err)
	_, err = DecodeValidatorBasicInfo(short)
	require.ErrorContains(t, err, "stakehub: decodeValidatorBasicInfo: ")
	_, err = DecodeValidatorDescription(short)
	require.ErrorContains(t, err, "stakehub: decodeValidatorDescription: ")
	_, err = DecodeValidators(short)
	require.ErrorContains(t, err, "stakehub: decodeValidators: ")
	_, err = DecodeValidatorElectionInfo(short)
	require.ErrorContains(t, err, "stakehub: decodeValidatorElectionInfo: ")
	_, err = DecodeNodeIDs(short)
	require.ErrorContains(t, err, "stakehub: decodeNodeIDs: ")
	_, err = DecodeUnbondRequest(short)
	require.ErrorContains(t, err, "stakehub: decodeUnbondRequest: ")
	_, err = DecodeValidatorCommission([]byte{0x01})
	require.ErrorContains(t, err, "stakehub: decodeValidatorCommission: ")
}

func TestSimpleDecoders(t *testing.T) {
	word, err := encoding.Hex.Decode("0x00000000000000000000000000000000000000000000000000000000000004d2")
	require.NoError(t, err)
	addr, err := encoding.Hex.Decode("0x000000000000000000000000000000000000000000000000000000000000dead")
	require.NoError(t, err)
	one, err := encoding.Hex.Decode("0x0000000000000000000000000000000000000000000000000000000000000001")
	require.NoError(t, err)
	dead := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")

	for _, decode := range []func([]byte) (*big.Int, error){DecodeBreatheBlockInterval, DecodeLockAmount, DecodeUnbondPeriod, DecodeMinDelegationBNBChange, DecodeRedelegateFeeRate, DecodeValidatorRewardRecord, DecodeTotalPooledBNB, DecodePooledBNB, DecodeLockedBNBs, DecodeClaimableUnbondRequest} {
		got, err := decode(word)
		require.NoError(t, err)
		require.Equal(t, "1234", got.String())
	}
	for _, decode := range []func([]byte) (*types.Address, error){DecodeDeadAddress, DecodeValidatorCreditContract, DecodeValidatorAgent, DecodeVoteToOperator, DecodeValidator} {
		got, err := decode(addr)
		require.NoError(t, err)
		require.True(t, got.Equal(dead))
	}
	for _, decode := range []func([]byte) (bool, error){DecodeIsPaused, DecodeIsBlackListed} {
		got, err := decode(one)
		require.NoError(t, err)
		require.True(t, got)
	}
	vote, err := abi.Pack(abi.NewTypes(abi.Bytes), []byte{0xab, 0xcd})
	require.NoError(t, err)
	gotVote, err := DecodeValidatorVoteAddress(vote)
	require.NoError(t, err)
	require.Equal(t, []byte{0xab, 0xcd}, gotVote)

	_, err = DecodeIsPaused(word)
	require.ErrorContains(t, err, "stakehub: decodeIsPaused: ")
	_, err = DecodeUnbondPeriod([]byte{0x01})
	require.ErrorContains(t, err, "stakehub: decodeUnbondPeriod: ")
	_, err = DecodeValidator(word[:31])
	require.ErrorContains(t, err, "stakehub: decodeValidator: ")
}

func TestDecodeErrorMapsCustomErrors(t *testing.T) {
	for _, tc := range []struct {
		selector string
		want     error
	}{
		{"0x1785c681", ErrPaused},
		{"0xb1d02c3d", ErrBlackListed},
		{"0xdc6f0bdd", ErrDelegationAmountTooSmall},
		{"0x64689203", ErrValidatorJailed},
		{"0x056e8811", ErrValidatorNotExisted},
		{"0x9811e0c7", ErrZeroShares},
		{"0xf0e3e629", ErrSameValidator},
		{"0x41abc801", ErrInvalidRequest},
		{"0xf4d678b8", ErrInsufficientBalance},
		{"0xad418937", ErrNoUnbondRequest},
		{"0x0f363824", ErrNoClaimableUnbondRequest},
		{"0x8cd22d19", ErrNotTransferable},
		{"0x20287471", ErrNotTransferable},
		{"0xb4120f14", ErrIndexOutOfRange},
	} {
		data, err := encoding.Hex.Decode(tc.selector)
		require.NoError(t, err)
		err = DecodeError(data)
		require.ErrorIs(t, err, tc.want, tc.selector)
		require.NotErrorIs(t, err, ErrUnknown, tc.selector)
	}
	require.Equal(t, 20, len(customErrors))
}

func TestDecodeErrorFallsBackToUnknown(t *testing.T) {
	protector, err := encoding.Hex.Decode("0xb3b5d6e1")
	require.NoError(t, err)
	reason, err := encoding.Hex.Decode("0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000036261640000000000000000000000000000000000000000000000000000000000")
	require.NoError(t, err)

	err = DecodeError(protector)
	require.ErrorIs(t, err, ErrUnknown)
	require.EqualError(t, err, "unknown revert: 0xb3b5d6e1")
	err = DecodeError(reason)
	require.ErrorIs(t, err, ErrUnknown)
	require.EqualError(t, err, "unknown revert: bad")
	require.True(t, errors.Is(DecodeError(nil), ErrUnknown))
}
