package savax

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
		{"cooldownPeriod", EncodeCooldownPeriod(), "0x04646a49"},
		{"fundedWithdrawalAvax", EncodeFundedWithdrawalAvax(), "0xdc007cc0"},
		{"legacyExpiryThreshold", EncodeLegacyExpiryThreshold(), "0xd4882b47"},
		{"migrationRate", EncodeMigrationRate(), "0x091f4712"},
		{"mintingPaused", EncodeMintingPaused(), "0xe1a283d6"},
		{"outstandingWithdrawalAvax", EncodeOutstandingWithdrawalAvax(), "0x9285f000"},
		{"paused", EncodeIsPaused(), "0x5c975abb"},
		{"protocolRewardShare", EncodeProtocolRewardShare(), "0x6e34637c"},
		{"protocolRewardShareRecipient", EncodeProtocolRewardShareRecipient(), "0x8f3032c2"},
		{"stakerCount", EncodeStakerCount(), "0xdff69787"},
		{"totalPooledAvax", EncodeTotalPooledAvax(), "0x629e8056"},
		{"totalPooledAvaxCap", EncodeTotalPooledAvaxCap(), "0x5cd47487"},
		{"totalShares", EncodeTotalShares(), "0x3a98ef39"},
		{"totalWithdrawalAvaxClaimed", EncodeTotalWithdrawalAvaxClaimed(), "0x21aa6426"},
		{"totalWithdrawalAvaxRequested", EncodeTotalWithdrawalAvaxRequested(), "0x036fa62b"},
		{"withdrawableAvax", EncodeWithdrawableAvax(), "0x941d2ecd"},
		{"submit", EncodeSubmit(), "0x5bcb2fc6"},
		{"redeem", EncodeRedeemAll(), "0xbe040fb0"},
		{"redeemOverdueShares", EncodeRedeemAllOverdueShares(), "0x0d10d32c"},
	} {
		require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(tc.data), tc.name)
	}
}

func TestEncodersMatchCast(t *testing.T) {
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")

	for _, tc := range []struct {
		name   string
		encode func(*big.Int) ([]byte, error)
		arg    *big.Int
		want   string
	}{
		{"getPooledAvaxByShares", EncodePooledAvaxByShares, big.NewInt(7), "0x4a36d6c10000000000000000000000000000000000000000000000000000000000000007"},
		{"getSharesByPooledAvax", EncodeSharesByPooledAvax, big.NewInt(1_000_000_000_000_000_000), "0xf1ee8d920000000000000000000000000000000000000000000000000de0b6b3a7640000"},
		{"requestUnlock", EncodeRequestUnlock, big.NewInt(7), "0xc9d2ff9d0000000000000000000000000000000000000000000000000000000000000007"},
		{"redeem", EncodeRedeem, big.NewInt(3), "0xdb006a750000000000000000000000000000000000000000000000000000000000000003"},
		{"redeemOverdueShares", EncodeRedeemOverdueShares, big.NewInt(3), "0x0f7e20480000000000000000000000000000000000000000000000000000000000000003"},
	} {
		data, err := tc.encode(tc.arg)
		require.NoError(t, err, tc.name)
		require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(data), tc.name)
	}

	data, err := EncodeUnlockRequestCount(user)
	require.NoError(t, err)
	require.Equal(t, "0xc423f9a8000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d52", encoding.Hex.EncodePrefixed(data))
	data, err = EncodeUnlockRequest(user, big.NewInt(2))
	require.NoError(t, err)
	require.Equal(t, "0xfd012e34000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d520000000000000000000000000000000000000000000000000000000000000002", encoding.Hex.EncodePrefixed(data))
	data, err = EncodeWithdrawalRequests(user, big.NewInt(0), big.NewInt(5))
	require.NoError(t, err)
	require.Equal(t, "0x4d2dc7ad000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d5200000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000005", encoding.Hex.EncodePrefixed(data))

	_, err = EncodeRequestUnlock(big.NewInt(-1))
	require.ErrorContains(t, err, "savax: encodeRequestUnlock: ")
	_, err = EncodeUnlockRequestCount(nil)
	require.ErrorContains(t, err, "savax: encodeUnlockRequestCount: ")
}

func TestStructDecoders(t *testing.T) {
	pair, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint256), big.NewInt(1_700_000_000), big.NewInt(5))
	require.NoError(t, err)
	unlock, err := DecodeUnlockRequest(pair)
	require.NoError(t, err)
	require.Equal(t, "1700000000 5", unlock.StartedAt.String()+" "+unlock.ShareAmount.String())

	list, err := abi.Pack(abi.NewTypes(abi.Slice(abi.Tuple(abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256))), [][]any{
		{big.NewInt(1), big.NewInt(2), big.NewInt(3), big.NewInt(4)},
		{big.NewInt(5), big.NewInt(6), big.NewInt(7), big.NewInt(8)},
	})
	require.NoError(t, err)
	requests, err := DecodeWithdrawalRequests(list)
	require.NoError(t, err)
	require.Equal(t, []WithdrawalRequest{
		*NewWithdrawalRequest(big.NewInt(1), big.NewInt(2), big.NewInt(3), big.NewInt(4)),
		*NewWithdrawalRequest(big.NewInt(5), big.NewInt(6), big.NewInt(7), big.NewInt(8)),
	}, requests)
	empty, err := abi.Pack(abi.NewTypes(abi.Slice(abi.Tuple(abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256))), [][]any{})
	require.NoError(t, err)
	requests, err = DecodeWithdrawalRequests(empty)
	require.NoError(t, err)
	require.Empty(t, requests)

	_, err = DecodeUnlockRequest([]byte{0x01})
	require.ErrorContains(t, err, "savax: decodeUnlockRequest: ")
	_, err = DecodeWithdrawalRequests(pair)
	require.ErrorContains(t, err, "savax: decodeWithdrawalRequests: ")
}

func TestSimpleDecoders(t *testing.T) {
	word, err := encoding.Hex.Decode("0x00000000000000000000000000000000000000000000000000000000000004d2")
	require.NoError(t, err)
	one, err := encoding.Hex.Decode("0x0000000000000000000000000000000000000000000000000000000000000001")
	require.NoError(t, err)
	addr, err := encoding.Hex.Decode("0x000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d52")
	require.NoError(t, err)

	for _, decode := range []func([]byte) (*big.Int, error){DecodeCooldownPeriod, DecodeTotalPooledAvax, DecodeTotalShares, DecodeFundedWithdrawalAvax, DecodePooledAvaxByShares, DecodeSharesByPooledAvax, DecodeUnlockRequestCount, DecodeSubmit} {
		got, err := decode(word)
		require.NoError(t, err)
		require.Equal(t, "1234", got.String())
	}
	for _, decode := range []func([]byte) (bool, error){DecodeMintingPaused, DecodeIsPaused} {
		got, err := decode(one)
		require.NoError(t, err)
		require.True(t, got)
	}
	recipient, err := DecodeProtocolRewardShareRecipient(addr)
	require.NoError(t, err)
	require.True(t, recipient.Equal(types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")))

	_, err = DecodeIsPaused(word)
	require.ErrorContains(t, err, "savax: decodeIsPaused: ")
	_, err = DecodeSubmit([]byte{0x01})
	require.ErrorContains(t, err, "savax: decodeSubmit: ")
}

func TestDecodeErrorMapsRevertReasons(t *testing.T) {
	for _, tc := range []struct {
		reason string
		want   error
	}{
		{"Pausable: paused", ErrPaused},
		{"Minting paused", ErrMintingPaused},
		{"ZERO_DEPOSIT", ErrZeroDeposit},
		{"TOTAL_POOLED_AVAX_CAP_EXCEEDED", ErrCapExceeded},
		{"Invalid share count", ErrInvalidShareCount},
		{"Invalid unlock amount", ErrInvalidUnlockAmount},
		{"Unlock amount too large", ErrUnlockAmountTooLarge},
		{"Invalid unlock request index", ErrInvalidUnlockIndex},
		{"Invalid unlock index", ErrInvalidUnlockIndex},
		{"Unlock request is not expired", ErrNotExpired},
		{"Unlock request is not redeemable", ErrNotRedeemable},
		{"NO_WITHDRAWAL_AVAX", ErrNoWithdrawalAvax},
		{"ZERO_WITHDRAWAL_AVAX", ErrZeroWithdrawalAvax},
		{"WITHDRAWAL_EXCEEDS_OUTSTANDING", ErrExceedsOutstanding},
		{"WITHDRAWAL_NOT_FUNDED", ErrNotFunded},
		{"AVAX transfer failed", ErrTransferFailed},
		{"Invalid withdrawal range", ErrInvalidWithdrawalRange},
		{"TRANSFER_TO_SELF", ErrTransferToSelf},
		{"TRANSFER_ZERO_VALUE", ErrZeroValue},
		{"MINT_ZERO_VALUE", ErrZeroValue},
		{"BURN_ZERO_VALUE", ErrZeroValue},
		{"TRANSFER_AMOUNT_EXCEEDS_ALLOWANCE", erc20.ErrInsufficientAllowance},
		{"TRANSFER_AMOUNT_EXCEEDS_BALANCE", erc20.ErrInsufficientBalance},
		{"BURN_AMOUNT_EXCEEDS_BALANCE", erc20.ErrInsufficientBalance},
		{"TRANSFER_FROM_THE_ZERO_ADDRESS", erc20.ErrInvalidSender},
		{"TRANSFER_TO_THE_ZERO_ADDRESS", erc20.ErrInvalidReceiver},
		{"APPROVE_FROM_ZERO_ADDRESS", erc20.ErrInvalidApprover},
		{"APPROVE_TO_ZERO_ADDRESS", erc20.ErrInvalidSpender},
	} {
		packed, err := abi.Pack(abi.NewTypes(abi.String), tc.reason)
		require.NoError(t, err)
		err = DecodeError(append([]byte{0x08, 0xc3, 0x79, 0xa0}, packed...))
		require.ErrorIs(t, err, tc.want, tc.reason)
		require.NotErrorIs(t, err, ErrUnknown, tc.reason)
	}
	require.Len(t, revertReasons, 28)

	packed, err := abi.Pack(abi.NewTypes(abi.String), "bad")
	require.NoError(t, err)
	err = DecodeError(append([]byte{0x08, 0xc3, 0x79, 0xa0}, packed...))
	require.EqualError(t, err, "unknown revert: bad")
	err = DecodeError([]byte{0xde, 0xad, 0xbe, 0xef})
	require.EqualError(t, err, "unknown revert: 0xdeadbeef")
}
