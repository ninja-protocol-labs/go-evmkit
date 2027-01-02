package sgho

import (
	"errors"
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc2612"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc4626"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestSGhoEncodersMatchCast(t *testing.T) {
	receiver := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	r, _ := new(big.Int).SetString("1111111111111111111111111111111111111111111111111111111111111111", 16)
	s, _ := new(big.Int).SetString("2222222222222222222222222222222222222222222222222222222222222222", 16)
	sig, err := types.NewSignatureFromRSV(r, s, 0)
	require.NoError(t, err)

	require.Equal(t, "0xb8d008f3", encoding.Hex.EncodePrefixed(EncodeGHO()))
	require.Equal(t, "0x288b651c", encoding.Hex.EncodePrefixed(EncodeMaxSafeRate()))
	require.Equal(t, "0x56fae25d", encoding.Hex.EncodePrefixed(EncodeRevision()))
	require.Equal(t, "0xcc8fd393", encoding.Hex.EncodePrefixed(EncodeTargetRate()))
	require.Equal(t, "0x4d916644", encoding.Hex.EncodePrefixed(EncodePendingTargetRate()))
	require.Equal(t, "0x8f770ad0", encoding.Hex.EncodePrefixed(EncodeSupplyCap()))
	require.Equal(t, "0xfae47729", encoding.Hex.EncodePrefixed(EncodeYieldIndex()))
	require.Equal(t, "0xc0463711", encoding.Hex.EncodePrefixed(EncodeLastUpdate()))
	require.Equal(t, "0x5c975abb", encoding.Hex.EncodePrefixed(EncodePaused()))

	data, err := EncodeDepositWithPermit(big.NewInt(1_000_000_000_000_000_000), receiver, big.NewInt(1800000000), sig)
	require.NoError(t, err)
	require.Equal(t, "0x03fc97470000000000000000000000000000000000000000000000000de0b6b3a7640000000000000000000000000000000000000000000000000000000000000000dead000000000000000000000000000000000000000000000000000000006b49d200000000000000000000000000000000000000000000000000000000000000001b11111111111111111111111111111111111111111111111111111111111111112222222222222222222222222222222222222222222222222222222222222222", encoding.Hex.EncodePrefixed(data))

	_, err = EncodeDepositWithPermit(big.NewInt(1), receiver, big.NewInt(1), nil)
	require.EqualError(t, err, "sgho: encodeDepositWithPermit: signature is nil or empty")
	_, err = EncodeDepositWithPermit(big.NewInt(-1), receiver, big.NewInt(1), sig)
	require.ErrorContains(t, err, "sgho: encodeDepositWithPermit: ")
}

func TestSGhoDecoders(t *testing.T) {
	rate, err := encoding.Hex.Decode("0x00000000000000000000000000000000000000000000000000000000000001b9")
	require.NoError(t, err)
	pending, err := encoding.Hex.Decode("0x00000000000000000000000000000000000000000000000000000000000001b9000000000000000000000000000000000000000000000000000000006b2c4e4f")
	require.NoError(t, err)
	revision, err := encoding.Hex.Decode("0x0000000000000000000000000000000000000000000000000000000000000002")
	require.NoError(t, err)
	gho, err := encoding.Hex.Decode("0x00000000000000000000000040d16fc0246ad3160ccc09b8d0d3a2cd28ae6c2f")
	require.NoError(t, err)
	index, err := encoding.Hex.Decode("0x000000000000000000000000000000000000000003516ba8890d88fbe1af3f58")
	require.NoError(t, err)

	target, err := DecodeTargetRate(rate)
	require.NoError(t, err)
	require.Equal(t, "441", target.String())
	safe, err := DecodeMaxSafeRate(rate)
	require.NoError(t, err)
	require.Equal(t, "441", safe.String())
	scheduled, err := DecodePendingTargetRate(pending)
	require.NoError(t, err)
	require.Equal(t, "441", scheduled.Rate.String())
	require.Equal(t, "1798065743", scheduled.EffectiveAt.String())
	require.True(t, scheduled.Scheduled())
	rev, err := DecodeRevision(revision)
	require.NoError(t, err)
	require.Equal(t, uint64(2), rev)
	asset, err := DecodeGHO(gho)
	require.NoError(t, err)
	require.True(t, asset.Equal(types.MustNewAddressFromHex("0x40D16FC0246aD3160Ccc09B8D0D3A2cD28aE6C2f")))
	yield, err := DecodeYieldIndex(index)
	require.NoError(t, err)
	require.Equal(t, "1026886422995191777865973592", yield.String())
	supply, err := DecodeSupplyCap(index)
	require.NoError(t, err)
	require.Zero(t, supply.Cmp(yield))
	last, err := DecodeLastUpdate(revision)
	require.NoError(t, err)
	require.Equal(t, "2", last.String())
	one, err := encoding.Hex.Decode("0x0000000000000000000000000000000000000000000000000000000000000001")
	require.NoError(t, err)
	paused, err := DecodePaused(one)
	require.NoError(t, err)
	require.True(t, paused)
	shares, err := DecodeDepositWithPermit(index)
	require.NoError(t, err)
	require.Zero(t, shares.Cmp(yield))

	_, err = DecodeTargetRate(pending[32:])
	require.ErrorContains(t, err, "sgho: decodeTargetRate: ")
	_, err = DecodePendingTargetRate(rate)
	require.ErrorContains(t, err, "sgho: decodePendingTargetRate: ")
	dirty, err := encoding.Hex.Decode("0xff00000000000000000000000040d16fc0246ad3160ccc09b8d0d3a2cd28ae6c2f")
	require.NoError(t, err)
	_, err = DecodeGHO(dirty)
	require.ErrorContains(t, err, "sgho: decodeGHO: ")
	_, err = DecodeRevision(index)
	require.ErrorContains(t, err, "sgho: decodeRevision: ")
	_, err = DecodeYieldIndex([]byte{0x01})
	require.ErrorContains(t, err, "sgho: decodeYieldIndex: ")
}

func TestDecodeErrorMapsCustomErrors(t *testing.T) {
	for _, tc := range []struct {
		selector string
		want     error
	}{
		{"0x6edcc523", ErrInvalidShares},
		{"0x5704ffb5", ErrYieldIndexOverflow},
		{"0x8579befe", ErrZeroAddressNotAllowed},
		{"0xd93c0665", ErrEnforcedPause},
		{"0x752d88c0", ErrInvalidAccountNonce},
		{"0x6dfcc650", ErrValueOutOfRange},
		{"0xf645eedf", ErrInvalidSignature},
		{"0xfce698f7", ErrInvalidSignature},
		{"0xd78bce0c", ErrInvalidSignature},
		{"0xe450d38c", erc20.ErrInsufficientBalance},
		{"0xfb8f41b2", erc20.ErrInsufficientAllowance},
		{"0x96c6fd1e", erc20.ErrInvalidSender},
		{"0xec442f05", erc20.ErrInvalidReceiver},
		{"0xe602df05", erc20.ErrInvalidApprover},
		{"0x94280d62", erc20.ErrInvalidSpender},
		{"0x62791302", erc2612.ErrExpiredSignature},
		{"0x4b800e46", erc2612.ErrInvalidSigner},
		{"0x79012fb2", erc4626.ErrExceededMaxDeposit},
		{"0x284ff667", erc4626.ErrExceededMaxMint},
		{"0xfe9cceec", erc4626.ErrExceededMaxWithdraw},
		{"0xb94abeec", erc4626.ErrExceededMaxRedeem},
		{"0x5274afe7", erc4626.ErrAssetTransferFailed},
	} {
		data, err := encoding.Hex.Decode(tc.selector)
		require.NoError(t, err)
		err = DecodeError(data)
		require.ErrorIs(t, err, tc.want, tc.selector)
		require.NotErrorIs(t, err, ErrUnknown, tc.selector)
	}
}

func TestDecodeErrorFallsBackToUnknown(t *testing.T) {
	admin, err := encoding.Hex.Decode("0x30041da6")
	require.NoError(t, err)
	reason, err := encoding.Hex.Decode("0x08c379a00000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000000362616400000000000000000000000000000000000000000000000000000000")
	require.NoError(t, err)

	err = DecodeError(admin)
	require.ErrorIs(t, err, ErrUnknown)
	require.EqualError(t, err, "unknown revert: 0x30041da6")
	err = DecodeError(reason)
	require.ErrorIs(t, err, ErrUnknown)
	require.EqualError(t, err, `unknown revert: "bad"`)
	require.True(t, errors.Is(DecodeError(nil), ErrUnknown))
}
