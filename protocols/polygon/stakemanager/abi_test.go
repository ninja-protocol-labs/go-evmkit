package stakemanager

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestSelectorsMatchCast(t *testing.T) {
	for _, tc := range []struct {
		name string
		data []byte
		want string
	}{
		{"unstakeClaimTokensPOL", EncodeUnstakeClaimTokensPOL(), "0x232e5415"},
		{"withdrawRewardsPOL", EncodeWithdrawRewardsPOL(), "0xe0db556b"},
		{"restakePOL", EncodeRestakePOL(), "0x9ad5f5a4"},
		{"activeAmount", EncodeActiveAmount(), "0x3a09bf44"},
		{"delegation", EncodeDelegation(), "0xdf5cf723"},
		{"exchangeRate", EncodeExchangeRate(), "0x3ba0b9a9"},
		{"getRewardPerShare", EncodeRewardPerShare(), "0x1bf494a7"},
		{"locked", EncodeIsLocked(), "0xcf309012"},
		{"minAmount", EncodeMinAmount(), "0x9b2cb5d8"},
		{"rewardPerShare", EncodeLastRewardPerShare(), "0x446a2ec8"},
		{"stakeManager", EncodeStakeManager(), "0x7542ff95"},
		{"stakingLogger", EncodeStakingLogger(), "0x3d94eb05"},
		{"validatorId", EncodeValidatorID(), "0x5c5f7dae"},
		{"withdrawExchangeRate", EncodeWithdrawExchangeRate(), "0xbfb18f29"},
		{"withdrawPool", EncodeWithdrawPool(), "0x5c42c733"},
		{"withdrawShares", EncodeWithdrawShares(), "0x8d086da4"},
		{"CHECKPOINT_REWARD", EncodeCheckpointReward(), "0x7d669752"},
		{"NFTContract", EncodeNFTContract(), "0x31c2273b"},
		{"NFTCounter", EncodeNFTCounter(), "0x5508d8e1"},
		{"checkPointBlockInterval", EncodeCheckpointBlockInterval(), "0x25316411"},
		{"currentValidatorSetSize", EncodeCurrentValidatorSetSize(), "0x7f952d95"},
		{"currentValidatorSetTotalStake", EncodeCurrentValidatorSetTotalStake(), "0xa4769071"},
		{"delegationEnabled", EncodeDelegationEnabled(), "0x54b8c601"},
		{"dynasty", EncodeDynasty(), "0x7060054d"},
		{"epoch", EncodeEpoch(), "0x900cf0cf"},
		{"eventsHub", EncodeEventsHub(), "0x883b455f"},
		{"getRegistry", EncodeRegistry(), "0x5ab1bd53"},
		{"logger", EncodeLogger(), "0xf24ccbfe"},
		{"minDeposit", EncodeMinDeposit(), "0x41b3d185"},
		{"token", EncodeToken(), "0xfc0c546a"},
		{"tokenMatic", EncodeTokenMatic(), "0xf1674fdf"},
		{"totalRewards", EncodeTotalRewards(), "0x0e15561a"},
		{"totalRewardsLiquidated", EncodeTotalRewardsLiquidated(), "0xcd6b8388"},
		{"totalStaked", EncodeTotalStaked(), "0x817b1cd2"},
		{"validatorShareFactory", EncodeValidatorShareFactory(), "0x1ae4818f"},
		{"validatorState", EncodeValidatorState(), "0xe59ee0c6"},
		{"validatorThreshold", EncodeValidatorThreshold(), "0x4fd101d7"},
		{"withdrawalDelay", EncodeWithdrawalDelay(), "0xa7ab6961"},
	} {
		require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(tc.data), tc.name)
	}
}

func TestKeyedEncodersMatchCast(t *testing.T) {
	delegator := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	dword := "000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d52"
	seven := "0000000000000000000000000000000000000000000000000000000000000007"

	for _, tc := range []struct {
		name   string
		encode func(*types.Address) ([]byte, error)
		want   string
	}{
		{"getLiquidRewards", EncodeLiquidRewards, "0x676e5550" + dword},
		{"getStakeAndRewards", EncodeStakeAndRewards, "0x533573b7" + dword},
		{"getTotalStake", EncodeTotalStake, "0x1e7ff8f6" + dword},
		{"initalRewardPerShare", EncodeInitialRewardPerShare, "0xe4cd1aec" + dword},
		{"unbondNonces", EncodeUnbondNonce, "0x3046c204" + dword},
		{"unbonds", EncodeLegacyUnbond, "0x653ec134" + dword},
		{"getValidatorId", EncodeValidatorIDOf, "0x174e6832" + dword},
		{"signerToValidator", EncodeSignerToValidator, "0x3862da0b" + dword},
	} {
		data, err := tc.encode(delegator)
		require.NoError(t, err, tc.name)
		require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(data), tc.name)
	}

	for _, tc := range []struct {
		name   string
		encode func(*big.Int) ([]byte, error)
		want   string
	}{
		{"delegatedAmount", EncodeDelegatedAmount, "0x7f4b4323" + seven},
		{"delegatorsReward", EncodeDelegatorsReward, "0x39610f78" + seven},
		{"getValidatorContract", EncodeValidatorContract, "0x56342d8c" + seven},
		{"isValidator", EncodeIsValidator, "0x2649263a" + seven},
		{"ownerOf", EncodeOwnerOf, "0x6352211e" + seven},
		{"validatorReward", EncodeValidatorReward, "0xb65de35e" + seven},
		{"validatorStake", EncodeValidatorStake, "0xeceec1d3" + seven},
		{"validators", EncodeValidator, "0x35aa2e44" + seven},
		{"unstakeClaimTokens_newPOL", EncodeUnstakeClaimTokensNewPOL, "0x8759c234" + seven},
		{"restakeAndStakePOL", EncodeRestakeAndStakePOL, "0x75cbee12" + seven},
		{"restakeAndUnstakePOL", EncodeRestakeAndUnstakePOL, "0x83f3962a" + seven},
	} {
		data, err := tc.encode(big.NewInt(7))
		require.NoError(t, err, tc.name)
		require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(data), tc.name)
	}

	_, err := EncodeValidator(big.NewInt(-1))
	require.ErrorContains(t, err, "stakemanager: encodeValidator: ")
	_, err = EncodeLiquidRewards(nil)
	require.ErrorContains(t, err, "stakemanager: encodeLiquidRewards: ")
}

func TestWriteEncodersMatchCast(t *testing.T) {
	to := types.MustNewAddressFromHex("0x773760b0708a5Cc369c346993a0c225D8e4043B1")
	delegator := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	r, ok := new(big.Int).SetString("1111111111111111111111111111111111111111111111111111111111111111", 16)
	require.True(t, ok)
	s, ok := new(big.Int).SetString("2222222222222222222222222222222222222222222222222222222222222222", 16)
	require.True(t, ok)
	sig, err := types.NewSignatureFromRSV(r, s, 0)
	require.NoError(t, err)

	data, err := EncodeBuyVoucherPOL(big.NewInt(1_000_000_000_000_000_000), big.NewInt(900_000_000_000_000_000))
	require.NoError(t, err)
	require.Equal(t, "0xe4457a8a0000000000000000000000000000000000000000000000000de0b6b3a76400000000000000000000000000000000000000000000000000000c7d713b49da0000", encoding.Hex.EncodePrefixed(data))
	data, err = EncodeBuyVoucherWithPermit(big.NewInt(1_000_000_000_000_000_000), big.NewInt(0), big.NewInt(1_800_000_000), sig)
	require.NoError(t, err)
	require.Equal(t, "0xeaf43bb50000000000000000000000000000000000000000000000000de0b6b3a76400000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000006b49d200000000000000000000000000000000000000000000000000000000000000001b11111111111111111111111111111111111111111111111111111111111111112222222222222222222222222222222222222222222222222222222222222222", encoding.Hex.EncodePrefixed(data))
	data, err = EncodeSellVoucherNewPOL(big.NewInt(500_000_000_000_000_000), big.NewInt(600_000_000_000_000_000))
	require.NoError(t, err)
	require.Equal(t, "0xe570b78b00000000000000000000000000000000000000000000000006f05b59d3b200000000000000000000000000000000000000000000000000000853a0d2313c0000", encoding.Hex.EncodePrefixed(data))
	data, err = EncodeTransferPOL(to, big.NewInt(5))
	require.NoError(t, err)
	require.Equal(t, "0xb60c76fa000000000000000000000000773760b0708a5cc369c346993a0c225d8e4043b10000000000000000000000000000000000000000000000000000000000000005", encoding.Hex.EncodePrefixed(data))
	data, err = EncodeUnbond(delegator, big.NewInt(2))
	require.NoError(t, err)
	require.Equal(t, "0x795be587000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d520000000000000000000000000000000000000000000000000000000000000002", encoding.Hex.EncodePrefixed(data))

	_, err = EncodeBuyVoucherWithPermit(big.NewInt(1), big.NewInt(0), big.NewInt(1), nil)
	require.EqualError(t, err, "stakemanager: encodeBuyVoucherWithPermit: signature is nil or empty")
	_, err = EncodeSellVoucherNewPOL(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(0))
	require.ErrorContains(t, err, "stakemanager: encodeSellVoucherNewPOL: ")
}

func TestStructDecoders(t *testing.T) {
	signer := types.MustNewAddressFromHex("0x773760b0708a5Cc369c346993a0c225D8e4043B1")
	share := types.MustNewAddressFromHex("0x13239ae75da684c73C23712B7Da385D130D3EAa1")

	validator, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256, abi.Address, abi.Address, abi.Uint8, abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256),
		big.NewInt(1), big.NewInt(2), big.NewInt(3), big.NewInt(0), big.NewInt(5), signer, share, uint8(1), big.NewInt(10), big.NewInt(11), big.NewInt(12), big.NewInt(13), big.NewInt(14))
	require.NoError(t, err)
	got, err := DecodeValidator(validator)
	require.NoError(t, err)
	require.Equal(t, "1 2 3 0 5", got.Amount.String()+" "+got.Reward.String()+" "+got.ActivationEpoch.String()+" "+got.DeactivationEpoch.String()+" "+got.JailTime.String())
	require.True(t, got.Signer.Equal(signer))
	require.True(t, got.ContractAddress.Equal(share))
	require.Equal(t, ValidatorActive, got.Status)
	require.Equal(t, "10 11 12 13 14", got.CommissionRate.String()+" "+got.LastCommissionUpdate.String()+" "+got.DelegatorsReward.String()+" "+got.DelegatedAmount.String()+" "+got.InitialRewardPerStake.String())

	pair, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint256), big.NewInt(40), big.NewInt(2))
	require.NoError(t, err)
	state, err := DecodeValidatorState(pair)
	require.NoError(t, err)
	require.Equal(t, "40 2", state.Amount.String()+" "+state.StakerCount.String())
	stake, err := DecodeTotalStake(pair)
	require.NoError(t, err)
	require.Equal(t, "40 2", stake.Amount.String()+" "+stake.ExchangeRate.String())
	rewards, err := DecodeStakeAndRewards(pair)
	require.NoError(t, err)
	require.Equal(t, "40 2", rewards.Stake.String()+" "+rewards.LiquidRewards.String())
	unbond, err := DecodeUnbond(pair)
	require.NoError(t, err)
	require.Equal(t, "40 2", unbond.Shares.String()+" "+unbond.WithdrawEpoch.String())
	legacy, err := DecodeLegacyUnbond(pair)
	require.NoError(t, err)
	require.Equal(t, "40 2", legacy.Shares.String()+" "+legacy.WithdrawEpoch.String())
	restake, err := DecodeRestakePOL(pair)
	require.NoError(t, err)
	require.Equal(t, "40 2", restake.Amount.String()+" "+restake.Reward.String())
	restake, err = DecodeRestakeAndStakePOL(pair)
	require.NoError(t, err)
	require.Equal(t, "40 2", restake.Amount.String()+" "+restake.Reward.String())

	short, err := abi.Pack(abi.NewTypes(abi.Uint256), big.NewInt(1))
	require.NoError(t, err)
	_, err = DecodeValidator(short)
	require.ErrorContains(t, err, "stakemanager: decodeValidator: ")
	_, err = DecodeValidatorState(short)
	require.ErrorContains(t, err, "stakemanager: decodeValidatorState: ")
	_, err = DecodeTotalStake(short)
	require.ErrorContains(t, err, "stakemanager: decodeTotalStake: ")
	_, err = DecodeUnbond(short)
	require.ErrorContains(t, err, "stakemanager: decodeUnbond: ")
	_, err = DecodeRestakePOL(short)
	require.ErrorContains(t, err, "stakemanager: decodeRestakePOL: ")
}

func TestSimpleDecoders(t *testing.T) {
	word, err := encoding.Hex.Decode("0x00000000000000000000000000000000000000000000000000000000000004d2")
	require.NoError(t, err)
	addr, err := encoding.Hex.Decode("0x000000000000000000000000455e53cbb86018ac2b8092fdcd39d8444affc3f6")
	require.NoError(t, err)
	one, err := encoding.Hex.Decode("0x0000000000000000000000000000000000000000000000000000000000000001")
	require.NoError(t, err)
	pol := types.MustNewAddressFromHex("0x455e53CBB86018Ac2B8092FdCd39d8444aFFC3F6")

	for _, decode := range []func([]byte) (*big.Int, error){DecodeEpoch, DecodeWithdrawalDelay, DecodeDelegatedAmount, DecodeValidatorIDOf, DecodeExchangeRate, DecodeLiquidRewards, DecodeUnbondNonce, DecodeValidatorID, DecodeBuyVoucherPOL, DecodeBuyVoucherWithPermit, DecodeRestakeAndUnstakePOL} {
		got, err := decode(word)
		require.NoError(t, err)
		require.Equal(t, "1234", got.String())
	}
	for _, decode := range []func([]byte) (*types.Address, error){DecodeToken, DecodeValidatorContract, DecodeLogger, DecodeEventsHub, DecodeStakeManager, DecodeStakingLogger} {
		got, err := decode(addr)
		require.NoError(t, err)
		require.True(t, got.Equal(pol))
	}
	for _, decode := range []func([]byte) (bool, error){DecodeDelegationEnabled, DecodeIsValidator, DecodeDelegation, DecodeIsLocked, DecodeTransferPOL} {
		got, err := decode(one)
		require.NoError(t, err)
		require.True(t, got)
	}

	_, err = DecodeDelegation(word)
	require.ErrorContains(t, err, "stakemanager: decodeDelegation: ")
	_, err = DecodeEpoch([]byte{0x01})
	require.ErrorContains(t, err, "stakemanager: decodeEpoch: ")
	_, err = DecodeToken(word[:31])
	require.ErrorContains(t, err, "stakemanager: decodeToken: ")
}

func TestExchangeRatePrecision(t *testing.T) {
	require.Equal(t, "100", ExchangeRatePrecision(big.NewInt(1)).String())
	require.Equal(t, "100", ExchangeRatePrecision(big.NewInt(7)).String())
	require.Equal(t, "100000000000000000000000000000", ExchangeRatePrecision(big.NewInt(8)).String())
	require.Equal(t, "100000000000000000000000000000", ExchangeRatePrecision(big.NewInt(210)).String())
	require.Equal(t, "100000000000000000000000000000", ExchangeRatePrecision(nil).String())
}

func TestDecodeErrorMapsRevertReasons(t *testing.T) {
	for _, tc := range []struct {
		reason string
		want   error
	}{
		{"Too much slippage", ErrSlippage},
		{"too much slippage", ErrSlippage},
		{"Delegation is disabled", ErrDelegationDisabled},
		{"Ongoing exit", ErrOngoingExit},
		{"locked", ErrLocked},
		{"Too much requested", ErrTooMuchRequested},
		{"Incomplete withdrawal period", ErrWithdrawalPending},
		{"Insufficent rewards", ErrPayoutFailed},
		{"deposit failed", ErrDepositFailed},
		{"Invalid permit", ErrInvalidPermit},
		{"ERC20Permit: invalid signature", ErrInvalidPermit},
		{"ERC20Permit: expired deadline", ErrPermitExpired},
		{"exchange rate not 1", ErrExchangeRateNotOne},
		{"Invalid contract address", ErrNotValidatorContract},
		{"ERC20: transfer amount exceeds balance", erc20.ErrInsufficientBalance},
		{"ERC20: insufficient allowance", erc20.ErrInsufficientAllowance},
	} {
		packed, err := abi.Pack(abi.NewTypes(abi.String), tc.reason)
		require.NoError(t, err)
		err = DecodeError(append([]byte{0x08, 0xc3, 0x79, 0xa0}, packed...))
		require.ErrorIs(t, err, tc.want, tc.reason)
		require.NotErrorIs(t, err, ErrUnknown, tc.reason)
	}
	require.Len(t, revertReasons, 16)
}

func TestDecodeErrorFallsBackToUnknown(t *testing.T) {
	reason, err := encoding.Hex.Decode("0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000036261640000000000000000000000000000000000000000000000000000000000")
	require.NoError(t, err)

	err = DecodeError(reason)
	require.ErrorIs(t, err, ErrUnknown)
	require.EqualError(t, err, "unknown revert: bad")
	err = DecodeError(nil)
	require.ErrorIs(t, err, ErrUnknown)
	err = DecodeError([]byte{0xde, 0xad, 0xbe, 0xef})
	require.ErrorIs(t, err, ErrUnknown)
	require.EqualError(t, err, "unknown revert: 0xdeadbeef")
}
