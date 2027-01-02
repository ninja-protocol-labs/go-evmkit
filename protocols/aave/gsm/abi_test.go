package gsm

import (
	"errors"
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestGSMEncodersMatchCast(t *testing.T) {
	originator := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	receiver := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	r, _ := new(big.Int).SetString("1111111111111111111111111111111111111111111111111111111111111111", 16)
	s, _ := new(big.Int).SetString("2222222222222222222222222222222222222222222222222222222222222222", 16)
	sig, err := types.NewSignatureFromRSV(r, s, 0)
	require.NoError(t, err)

	require.Equal(t, "0xb1c660f7", encoding.Hex.EncodePrefixed(EncodeGhoToken()))
	require.Equal(t, "0xe6025393", encoding.Hex.EncodePrefixed(EncodeUnderlyingAsset()))
	require.Equal(t, "0xab16b58a", encoding.Hex.EncodePrefixed(EncodePriceStrategy()))
	require.Equal(t, "0x78cf12b2", encoding.Hex.EncodePrefixed(EncodeRevision()))
	require.Equal(t, "0x3644e515", encoding.Hex.EncodePrefixed(EncodeDomainSeparator()))
	require.Equal(t, "0x8a96e304", encoding.Hex.EncodePrefixed(EncodeBuyAssetWithSigTypehash()))
	require.Equal(t, "0x6400a4af", encoding.Hex.EncodePrefixed(EncodeSellAssetWithSigTypehash()))
	require.Equal(t, "0x10ce0516", encoding.Hex.EncodePrefixed(EncodeCanSwap()))
	require.Equal(t, "0x236fc8ad", encoding.Hex.EncodePrefixed(EncodeIsFrozen()))
	require.Equal(t, "0x80bc659a", encoding.Hex.EncodePrefixed(EncodeIsSeized()))
	require.Equal(t, "0x9b745aec", encoding.Hex.EncodePrefixed(EncodeAvailableLiquidity()))
	require.Equal(t, "0x110934d6", encoding.Hex.EncodePrefixed(EncodeAvailableUnderlyingExposure()))
	require.Equal(t, "0x8fa46890", encoding.Hex.EncodePrefixed(EncodeExposureCap()))
	require.Equal(t, "0x476cce03", encoding.Hex.EncodePrefixed(EncodeCurrentBacking()))
	require.Equal(t, "0x4101d9f4", encoding.Hex.EncodePrefixed(EncodeFeeStrategy()))
	require.Equal(t, "0x7630b2b3", encoding.Hex.EncodePrefixed(EncodeGhoReserve()))
	require.Equal(t, "0xe28178cc", encoding.Hex.EncodePrefixed(EncodeGhoTreasury()))
	require.Equal(t, "0xb295a00e", encoding.Hex.EncodePrefixed(EncodeLimit()))
	require.Equal(t, "0x9abeb940", encoding.Hex.EncodePrefixed(EncodeUsed()))
	require.Equal(t, "0x1f3da150", encoding.Hex.EncodePrefixed(EncodeAccruedFees()))
	require.Equal(t, "0xdc150b2e", encoding.Hex.EncodePrefixed(EncodeGsmList()))
	require.Equal(t, "0xf8145d62", encoding.Hex.EncodePrefixed(EncodeGsmListLength()))

	data, err := EncodeNonces(originator)
	require.NoError(t, err)
	require.Equal(t, "0x7ecebe00000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d52", encoding.Hex.EncodePrefixed(data))
	data, err = EncodeAssetAmountForBuyAsset(big.NewInt(1_000_000_000_000_000_000))
	require.NoError(t, err)
	require.Equal(t, "0xaa278b030000000000000000000000000000000000000000000000000de0b6b3a7640000", encoding.Hex.EncodePrefixed(data))
	data, err = EncodeAssetAmountForSellAsset(big.NewInt(1_000_000_000_000_000_000))
	require.NoError(t, err)
	require.Equal(t, "0xa9c3ebda0000000000000000000000000000000000000000000000000de0b6b3a7640000", encoding.Hex.EncodePrefixed(data))
	data, err = EncodeGhoAmountForBuyAsset(big.NewInt(1_000_000))
	require.NoError(t, err)
	require.Equal(t, "0xcea4621300000000000000000000000000000000000000000000000000000000000f4240", encoding.Hex.EncodePrefixed(data))
	data, err = EncodeGhoAmountForSellAsset(big.NewInt(1_000_000))
	require.NoError(t, err)
	require.Equal(t, "0xc431280e00000000000000000000000000000000000000000000000000000000000f4240", encoding.Hex.EncodePrefixed(data))
	data, err = EncodeBuyAsset(big.NewInt(1_000_000), receiver)
	require.NoError(t, err)
	require.Equal(t, "0x40fb07a000000000000000000000000000000000000000000000000000000000000f4240000000000000000000000000000000000000000000000000000000000000dead", encoding.Hex.EncodePrefixed(data))
	data, err = EncodeSellAsset(big.NewInt(1_000_000), receiver)
	require.NoError(t, err)
	require.Equal(t, "0xaa443ac000000000000000000000000000000000000000000000000000000000000f4240000000000000000000000000000000000000000000000000000000000000dead", encoding.Hex.EncodePrefixed(data))
	data, err = EncodeBuyAssetWithSig(originator, big.NewInt(1_000_000), receiver, big.NewInt(1800000000), sig)
	require.NoError(t, err)
	require.Equal(t, "0x954c1c0d000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d5200000000000000000000000000000000000000000000000000000000000f4240000000000000000000000000000000000000000000000000000000000000dead000000000000000000000000000000000000000000000000000000006b49d20000000000000000000000000000000000000000000000000000000000000000a00000000000000000000000000000000000000000000000000000000000000041111111111111111111111111111111111111111111111111111111111111111122222222222222222222222222222222222222222222222222222222222222221b00000000000000000000000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(data))
	data, err = EncodeSellAssetWithSig(originator, big.NewInt(1_000_000), receiver, big.NewInt(1800000000), sig)
	require.NoError(t, err)
	require.Equal(t, "0xf493ca70000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d5200000000000000000000000000000000000000000000000000000000000f4240000000000000000000000000000000000000000000000000000000000000dead000000000000000000000000000000000000000000000000000000006b49d20000000000000000000000000000000000000000000000000000000000000000a00000000000000000000000000000000000000000000000000000000000000041111111111111111111111111111111111111111111111111111111111111111122222222222222222222222222222222222222222222222222222222222222221b00000000000000000000000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(data))
	data, err = EncodeGsmAtIndex(big.NewInt(1))
	require.NoError(t, err)
	require.Equal(t, "0x409662000000000000000000000000000000000000000000000000000000000000000001", encoding.Hex.EncodePrefixed(data))

	_, err = EncodeBuyAssetWithSig(originator, big.NewInt(1), receiver, big.NewInt(1), nil)
	require.EqualError(t, err, "gsm: encodeBuyAssetWithSig: signature is nil or empty")
	_, err = EncodeSellAssetWithSig(originator, big.NewInt(1), receiver, big.NewInt(1), &types.Signature{})
	require.EqualError(t, err, "gsm: encodeSellAssetWithSig: signature is nil or empty")
	_, err = EncodeBuyAsset(big.NewInt(-1), receiver)
	require.ErrorContains(t, err, "gsm: encodeBuyAsset: ")
	_, err = EncodeGhoAmountForSellAsset(new(big.Int).Lsh(big.NewInt(1), 256))
	require.ErrorContains(t, err, "gsm: encodeGhoAmountForSellAsset: ")
	_, err = EncodeGsmAtIndex(big.NewInt(-1))
	require.ErrorContains(t, err, "gsm: encodeGsmAtIndex: ")
}

func TestGSMDecoders(t *testing.T) {
	word, err := encoding.Hex.Decode("0x00000000000000000000000000000000000000000000000000000ae5d73ac6b8")
	require.NoError(t, err)
	one, err := encoding.Hex.Decode("0x0000000000000000000000000000000000000000000000000000000000000001")
	require.NoError(t, err)
	addr, err := encoding.Hex.Decode("0x0000000000000000000000007bc3485026ac48b6cf9baf0a377477fff5703af8")
	require.NoError(t, err)
	hash, err := encoding.Hex.Decode("0xcfb9ac928a9a202b47d70fc2e62c0dade955274336ca821ed60aeb2142af92e6")
	require.NoError(t, err)
	quote, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256), big.NewInt(999_000), big.NewInt(1_000_000_000_000_000_000), big.NewInt(999_000_999_000_999_001), big.NewInt(998_999_000_999_000))
	require.NoError(t, err)
	swap, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint256), big.NewInt(1_000_000), big.NewInt(999_000_000_000_000_000))
	require.NoError(t, err)
	backing, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint256), big.NewInt(0), big.NewInt(12_345))
	require.NoError(t, err)
	list, err := abi.Pack(abi.NewTypes(abi.Slice(abi.Address)), []types.Address{*types.MustNewAddressFromHex("0x3A3868898305f04beC7FEa77BecFf04C13444112"), *types.MustNewAddressFromHex("0x882285E62656b9623AF136Ce3078c6BdCc33F5E3")})
	require.NoError(t, err)
	usdt := types.MustNewAddressFromHex("0x7Bc3485026Ac48b6cf9BaF0A377477Fff5703Af8")

	for _, decode := range []func([]byte) (*types.Address, error){DecodeGhoToken, DecodeUnderlyingAsset, DecodePriceStrategy, DecodeFeeStrategy, DecodeGhoReserve, DecodeGhoTreasury, DecodeGsmAtIndex} {
		got, err := decode(addr)
		require.NoError(t, err)
		require.True(t, got.Equal(usdt))
	}
	for _, decode := range []func([]byte) (*big.Int, error){DecodeRevision, DecodeAvailableLiquidity, DecodeAvailableUnderlyingExposure, DecodeExposureCap, DecodeLimit, DecodeUsed, DecodeAccruedFees, DecodeNonces, DecodeGsmListLength} {
		got, err := decode(word)
		require.NoError(t, err)
		require.Equal(t, "11982274741944", got.String())
	}
	for _, decode := range []func([]byte) (bool, error){DecodeCanSwap, DecodeIsFrozen, DecodeIsSeized} {
		got, err := decode(one)
		require.NoError(t, err)
		require.True(t, got)
	}
	for _, decode := range []func([]byte) ([]byte, error){DecodeDomainSeparator, DecodeBuyAssetWithSigTypehash, DecodeSellAssetWithSigTypehash} {
		got, err := decode(hash)
		require.NoError(t, err)
		require.Equal(t, hash, got)
	}
	for _, decode := range []func([]byte) (*Quote, error){DecodeAssetAmountForBuyAsset, DecodeAssetAmountForSellAsset, DecodeGhoAmountForBuyAsset, DecodeGhoAmountForSellAsset} {
		got, err := decode(quote)
		require.NoError(t, err)
		require.Equal(t, NewQuote(big.NewInt(999_000), big.NewInt(1_000_000_000_000_000_000), big.NewInt(999_000_999_000_999_001), big.NewInt(998_999_000_999_000)), got)
	}
	for _, decode := range []func([]byte) (*Swap, error){DecodeBuyAsset, DecodeSellAsset, DecodeBuyAssetWithSig, DecodeSellAssetWithSig} {
		got, err := decode(swap)
		require.NoError(t, err)
		require.Equal(t, NewSwap(big.NewInt(1_000_000), big.NewInt(999_000_000_000_000_000)), got)
	}
	gotBacking, err := DecodeCurrentBacking(backing)
	require.NoError(t, err)
	require.Zero(t, gotBacking.Excess.Sign())
	require.Equal(t, "12345", gotBacking.Deficit.String())
	gsms, err := DecodeGsmList(list)
	require.NoError(t, err)
	require.Equal(t, []types.Address{*types.MustNewAddressFromHex("0x3A3868898305f04beC7FEa77BecFf04C13444112"), *types.MustNewAddressFromHex("0x882285E62656b9623AF136Ce3078c6BdCc33F5E3")}, gsms)
	empty, err := abi.Pack(abi.NewTypes(abi.Slice(abi.Address)), []types.Address{})
	require.NoError(t, err)
	none, err := DecodeGsmList(empty)
	require.NoError(t, err)
	require.Empty(t, none)

	dirty, err := encoding.Hex.Decode("0xff0000000000000000000000007bc3485026ac48b6cf9baf0a377477fff5703af8")
	require.NoError(t, err)
	_, err = DecodeGhoToken(dirty)
	require.ErrorContains(t, err, "gsm: decodeGhoToken: ")
	two, err := encoding.Hex.Decode("0x0000000000000000000000000000000000000000000000000000000000000002")
	require.NoError(t, err)
	_, err = DecodeCanSwap(two)
	require.ErrorContains(t, err, "gsm: decodeCanSwap: ")
	wide, err := abi.Pack(abi.NewTypes(abi.Uint256), new(big.Int).Lsh(big.NewInt(1), 128))
	require.NoError(t, err)
	_, err = DecodeExposureCap(wide)
	require.ErrorContains(t, err, "gsm: decodeExposureCap: ")
	_, err = DecodeGhoAmountForBuyAsset(swap)
	require.ErrorContains(t, err, "gsm: decodeGhoAmountForBuyAsset: ")
	_, err = DecodeSellAsset(word)
	require.ErrorContains(t, err, "gsm: decodeSellAsset: ")
	_, err = DecodeCurrentBacking(word)
	require.ErrorContains(t, err, "gsm: decodeCurrentBacking: ")
	_, err = DecodeGsmList(word)
	require.ErrorContains(t, err, "gsm: decodeGsmList: ")
	_, err = DecodeLimit([]byte{0x01})
	require.ErrorContains(t, err, "gsm: decodeLimit: ")
}

func TestDecodeErrorMapsRevertStrings(t *testing.T) {
	for _, tc := range []struct {
		reason string
		want   error
	}{
		{"GSM_FROZEN", ErrFrozen},
		{"GSM_SEIZED", ErrSeized},
		{"ZERO_ADDRESS_NOT_VALID", ErrZeroAddress},
		{"SIGNATURE_DEADLINE_EXPIRED", ErrSignatureExpired},
		{"SIGNATURE_INVALID", ErrInvalidSignature},
		{"INVALID_AMOUNT", ErrInvalidAmount},
		{"INSUFFICIENT_AVAILABLE_EXOGENOUS_ASSET_LIQUIDITY", ErrInsufficientLiquidity},
		{"EXOGENOUS_ASSET_EXPOSURE_TOO_HIGH", ErrExposureTooHigh},
		{"LIMIT_EXCEEDED", ErrLimitExceeded},
		{"INVALID_INDEX", ErrInvalidIndex},
		{"GPv2: failed transfer", ErrTransferFailed},
		{"GPv2: failed transferFrom", ErrTransferFailed},
		{"GPv2: not a contract", ErrTransferFailed},
		{"GPv2: malformed transfer result", ErrTransferFailed},
		{"SafeCast: value doesn't fit in 128 bits", ErrValueOutOfRange},
	} {
		body, err := abi.Pack(abi.NewTypes(abi.String), tc.reason)
		require.NoError(t, err)
		data := append([]byte{0x08, 0xc3, 0x79, 0xa0}, body...)
		err = DecodeError(data)
		require.ErrorIs(t, err, tc.want, tc.reason)
		require.NotErrorIs(t, err, ErrUnknown, tc.reason)
	}
}

func TestDecodeErrorMapsCustomErrors(t *testing.T) {
	for _, tc := range []struct {
		selector string
		want     error
	}{
		{"0x6dfcc650", ErrValueOutOfRange},
		{"0xe450d38c", erc20.ErrInsufficientBalance},
		{"0xfb8f41b2", erc20.ErrInsufficientAllowance},
		{"0x96c6fd1e", erc20.ErrInvalidSender},
		{"0xec442f05", erc20.ErrInvalidReceiver},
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
	require.EqualError(t, err, "unknown revert: bad")
	require.True(t, errors.Is(DecodeError(nil), ErrUnknown))
}
