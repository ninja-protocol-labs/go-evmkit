package staking

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestEncodersMatchCast(t *testing.T) {
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	for _, tc := range []struct {
		name   string
		encode func() ([]byte, error)
		want   string
	}{
		{"getEpoch", func() ([]byte, error) { return EncodeEpoch(), nil }, "0x757991a8"},
		{"getProposerValId", func() ([]byte, error) { return EncodeProposerValidatorID(), nil }, "0xfbacb0be"},
		{"getValidator", func() ([]byte, error) { return EncodeValidator(1) }, "0x2b6d639a0000000000000000000000000000000000000000000000000000000000000001"},
		{"getDelegator", func() ([]byte, error) { return EncodeDelegator(1, user) }, "0x573c1ce00000000000000000000000000000000000000000000000000000000000000001000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d52"},
		{"getWithdrawalRequest", func() ([]byte, error) { return EncodeWithdrawal(1, user, 3) }, "0x56fa20450000000000000000000000000000000000000000000000000000000000000001000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d520000000000000000000000000000000000000000000000000000000000000003"},
		{"getConsensusValidatorSet", func() ([]byte, error) { return EncodeConsensusValidatorSet(100) }, "0xfb29b7290000000000000000000000000000000000000000000000000000000000000064"},
		{"getSnapshotValidatorSet", func() ([]byte, error) { return EncodeSnapshotValidatorSet(100) }, "0xde66a3680000000000000000000000000000000000000000000000000000000000000064"},
		{"getExecutionValidatorSet", func() ([]byte, error) { return EncodeExecutionValidatorSet(100) }, "0x7cb074df0000000000000000000000000000000000000000000000000000000000000064"},
		{"getDelegations", func() ([]byte, error) { return EncodeDelegations(user, 5) }, "0x4fd66050000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d520000000000000000000000000000000000000000000000000000000000000005"},
		{"getDelegators", func() ([]byte, error) { return EncodeDelegators(1, types.ZeroAddress()) }, "0xa0843a2600000000000000000000000000000000000000000000000000000000000000010000000000000000000000000000000000000000000000000000000000000000"},
		{"delegate", func() ([]byte, error) { return EncodeDelegate(7) }, "0x84994fec0000000000000000000000000000000000000000000000000000000000000007"},
		{"undelegate", func() ([]byte, error) { return EncodeUndelegate(7, big.NewInt(1_000_000_000_000_000_000), 2) }, "0x5cf4151400000000000000000000000000000000000000000000000000000000000000070000000000000000000000000000000000000000000000000de0b6b3a76400000000000000000000000000000000000000000000000000000000000000000002"},
		{"compound", func() ([]byte, error) { return EncodeCompound(7) }, "0xb34fea670000000000000000000000000000000000000000000000000000000000000007"},
		{"withdraw", func() ([]byte, error) { return EncodeWithdraw(7, 2) }, "0xaed2ee7300000000000000000000000000000000000000000000000000000000000000070000000000000000000000000000000000000000000000000000000000000002"},
		{"claimRewards", func() ([]byte, error) { return EncodeClaimRewards(7) }, "0xa76e2ca50000000000000000000000000000000000000000000000000000000000000007"},
	} {
		data, err := tc.encode()
		require.NoError(t, err, tc.name)
		require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(data), tc.name)
	}

	_, err := EncodeUndelegate(7, big.NewInt(-1), 2)
	require.ErrorContains(t, err, "staking: encodeUndelegate: ")
	_, err = EncodeDelegator(1, nil)
	require.ErrorContains(t, err, "staking: encodeDelegator: ")
}

func TestDecoders(t *testing.T) {
	auth := types.MustNewAddressFromHex("0x675130b3CBb3e5575959aec01978390b5EC4971a")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")

	epoch, err := abi.Pack(abi.NewTypes(abi.Uint64, abi.Bool), uint64(2724), true)
	require.NoError(t, err)
	gotEpoch, err := DecodeEpoch(epoch)
	require.NoError(t, err)
	require.Equal(t, NewEpoch(2724, true), gotEpoch)

	proposer, err := abi.Pack(abi.NewTypes(abi.Uint64), uint64(9))
	require.NoError(t, err)
	gotProposer, err := DecodeProposerValidatorID(proposer)
	require.NoError(t, err)
	require.Equal(t, uint64(9), gotProposer)

	validator, err := abi.Pack(abi.NewTypes(abi.Address, abi.Uint64, abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256, abi.Bytes, abi.Bytes),
		auth, uint64(1), big.NewInt(3), big.NewInt(4), big.NewInt(5), big.NewInt(6), big.NewInt(7), big.NewInt(8), big.NewInt(9), big.NewInt(10), []byte{0x02, 0x01}, []byte{0x0b})
	require.NoError(t, err)
	gotValidator, err := DecodeValidator(validator)
	require.NoError(t, err)
	require.Equal(t, NewValidator(auth, 1, big.NewInt(3), big.NewInt(4), big.NewInt(5), big.NewInt(6), big.NewInt(7), big.NewInt(8), big.NewInt(9), big.NewInt(10), []byte{0x02, 0x01}, []byte{0x0b}), gotValidator)

	delegator, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint64, abi.Uint64), big.NewInt(1), big.NewInt(2), big.NewInt(3), big.NewInt(4), big.NewInt(5), uint64(6), uint64(7))
	require.NoError(t, err)
	gotDelegator, err := DecodeDelegator(delegator)
	require.NoError(t, err)
	require.Equal(t, NewDelegator(big.NewInt(1), big.NewInt(2), big.NewInt(3), big.NewInt(4), big.NewInt(5), 6, 7), gotDelegator)

	withdrawal, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint256, abi.Uint64), big.NewInt(1_000), big.NewInt(2), uint64(2725))
	require.NoError(t, err)
	gotWithdrawal, err := DecodeWithdrawal(withdrawal)
	require.NoError(t, err)
	require.Equal(t, NewWithdrawal(big.NewInt(1_000), big.NewInt(2), 2725), gotWithdrawal)

	set, err := abi.Pack(abi.NewTypes(abi.Bool, abi.Uint32, abi.Slice(abi.Uint64)), false, uint32(100), []uint64{1, 2, 3})
	require.NoError(t, err)
	gotSet, err := DecodeValidatorSetPage(set)
	require.NoError(t, err)
	require.Equal(t, NewValidatorSetPage(false, 100, []uint64{1, 2, 3}), gotSet)

	delegations, err := abi.Pack(abi.NewTypes(abi.Bool, abi.Uint64, abi.Slice(abi.Uint64)), true, uint64(0), []uint64{})
	require.NoError(t, err)
	gotDelegations, err := DecodeDelegations(delegations)
	require.NoError(t, err)
	require.Equal(t, NewDelegationsPage(true, 0, []uint64{}), gotDelegations)

	delegators, err := abi.Pack(abi.NewTypes(abi.Bool, abi.Address, abi.Slice(abi.Address)), false, user, []*types.Address{auth, user})
	require.NoError(t, err)
	gotDelegators, err := DecodeDelegators(delegators)
	require.NoError(t, err)
	require.Equal(t, NewDelegatorsPage(false, user, []*types.Address{auth, user}), gotDelegators)

	_, err = DecodeEpoch([]byte{0x01})
	require.ErrorContains(t, err, "staking: decodeEpoch: ")
	_, err = DecodeValidator(epoch)
	require.ErrorContains(t, err, "staking: decodeValidator: ")
	_, err = DecodeDelegator(withdrawal)
	require.ErrorContains(t, err, "staking: decodeDelegator: ")
	_, err = DecodeValidatorSetPage(withdrawal)
	require.ErrorContains(t, err, "staking: decodeValidatorSetPage: ")
	_, err = DecodeDelegators([]byte{})
	require.ErrorContains(t, err, "staking: decodeDelegators: ")
}

func TestDecodeErrorMapsRevertMessages(t *testing.T) {
	for _, tc := range []struct {
		reason string
		want   error
	}{
		{"internal error", ErrInternal},
		{"method not supported", ErrMethodNotSupported},
		{"invalid input", ErrInvalidInput},
		{"validator exists", ErrValidatorExists},
		{"unknown validator", ErrUnknownValidator},
		{"unknown delegator", ErrUnknownDelegator},
		{"withdrawal id exists", ErrWithdrawalIDExists},
		{"unknown withdrawal id", ErrUnknownWithdrawalID},
		{"withdrawal not ready", ErrWithdrawalNotReady},
		{"insufficient stake", ErrInsufficientStake},
		{"invalid secp pubkey", ErrInvalidSecpPubkey},
		{"invalid bls pubkey", ErrInvalidBlsPubkey},
		{"invalid secp signature", ErrInvalidSecpSignature},
		{"invalid bls signature", ErrInvalidBlsSignature},
		{"secp signature verification failed", ErrSecpVerificationFailed},
		{"bls signature verification failed", ErrBlsVerificationFailed},
		{"not in validator set", ErrNotInValidatorSet},
		{"solvency error", ErrSolvency},
		{"called snapshot while in boundary", ErrSnapshotInBoundary},
		{"invalid epoch change", ErrInvalidEpochChange},
		{"requires auth address", ErrRequiresAuthAddress},
		{"commission too high", ErrCommissionTooHigh},
		{"value is nonzero", ErrValueNonZero},
		{"delegation is too small", ErrDelegationTooSmall},
		{"external reward too small", ErrExternalRewardTooSmall},
		{"external reward too large", ErrExternalRewardTooLarge},
	} {
		err := DecodeError([]byte(tc.reason))
		require.ErrorIs(t, err, tc.want, tc.reason)
		require.NotErrorIs(t, err, ErrUnknown, tc.reason)
	}
	require.Len(t, revertReasons, 26)

	err := DecodeError([]byte("insufficient stake!"))
	require.EqualError(t, err, "unknown revert: 0x696e73756666696369656e74207374616b6521")
	packed, err := abi.Pack(abi.NewTypes(abi.String), "insufficient stake")
	require.NoError(t, err)
	err = DecodeError(append([]byte{0x08, 0xc3, 0x79, 0xa0}, packed...))
	require.ErrorIs(t, err, ErrUnknown)
}
