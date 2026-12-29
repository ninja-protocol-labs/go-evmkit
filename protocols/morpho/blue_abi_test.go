package morpho

import (
	"errors"
	"fmt"
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestBlueCalldataMatchesCast(t *testing.T) {
	params := NewMarketParams(
		types.MustNewAddressFromHex("0x833589fCD6eDb6E08f4c7C32D4f71b54bdA02913"),
		types.MustNewAddressFromHex("0x4200000000000000000000000000000000000006"),
		types.MustNewAddressFromHex("0xFEa2D58cEfCb9fcb597723c6bAE66fFE4193aFE4"),
		types.MustNewAddressFromHex("0x46415998764C29aB2a25CbeA6254146D50D22687"),
		big.NewInt(860_000_000_000_000_000),
	)
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	receiver := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	id := types.MustNewHashFromHex("0x8793cf302b8ffd655ab97bd1c695dbd967807e8367a65cb2f4edaf1380ba1bda")
	collateral := big.NewInt(100_000_000_000_000)
	r, ok := new(big.Int).SetString("1111111111111111111111111111111111111111111111111111111111111111", 16)
	require.True(t, ok)
	s, ok := new(big.Int).SetString("2222222222222222222222222222222222222222222222222222222222222222", 16)
	require.True(t, ok)
	sig, err := types.NewSignatureFromRSV(r, s, 0)
	require.NoError(t, err)

	supply, err := EncodeBlueSupply(params, big.NewInt(1000), big.NewInt(0), user)
	require.NoError(t, err)
	withdraw, err := EncodeBlueWithdraw(params, big.NewInt(0), big.NewInt(5_000_000), user, receiver)
	require.NoError(t, err)
	borrow, err := EncodeBlueBorrow(params, big.NewInt(1000), big.NewInt(0), user, receiver)
	require.NoError(t, err)
	repay, err := EncodeBlueRepay(params, big.NewInt(0), big.NewInt(5_000_000), user)
	require.NoError(t, err)
	supplyCollateral, err := EncodeBlueSupplyCollateral(params, collateral, user)
	require.NoError(t, err)
	withdrawCollateral, err := EncodeBlueWithdrawCollateral(params, collateral, user, receiver)
	require.NoError(t, err)
	accrue, err := EncodeBlueAccrueInterest(params)
	require.NoError(t, err)
	setAuthorization, err := EncodeBlueSetAuthorization(receiver, true)
	require.NoError(t, err)
	withSig, err := EncodeBlueSetAuthorizationWithSig(NewAuthorization(user, receiver, true, big.NewInt(3), big.NewInt(1_900_000_000)), sig)
	require.NoError(t, err)
	borrowRate, err := EncodeIrmBorrowRateView(params, NewMarket(big.NewInt(1), big.NewInt(2), big.NewInt(3), big.NewInt(4), big.NewInt(5), big.NewInt(6)))
	require.NoError(t, err)
	position, err := EncodeBluePosition(id, user)
	require.NoError(t, err)
	market, err := EncodeBlueMarket(id)
	require.NoError(t, err)
	rateAtTarget, err := EncodeIrmRateAtTarget(id)
	require.NoError(t, err)
	computed, err := params.ID()
	require.NoError(t, err)

	for _, tc := range []struct {
		name string
		got  []byte
		want string
	}{
		{"supply", supply, "0xa99aad89000000000000000000000000833589fcd6edb6e08f4c7c32d4f71b54bda029130000000000000000000000004200000000000000000000000000000000000006000000000000000000000000fea2d58cefcb9fcb597723c6bae66ffe4193afe400000000000000000000000046415998764c29ab2a25cbea6254146d50d226870000000000000000000000000000000000000000000000000bef55718ad6000000000000000000000000000000000000000000000000000000000000000003e80000000000000000000000000000000000000000000000000000000000000000000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d5200000000000000000000000000000000000000000000000000000000000001200000000000000000000000000000000000000000000000000000000000000000"},
		{"withdraw", withdraw, "0x5c2bea49000000000000000000000000833589fcd6edb6e08f4c7c32d4f71b54bda029130000000000000000000000004200000000000000000000000000000000000006000000000000000000000000fea2d58cefcb9fcb597723c6bae66ffe4193afe400000000000000000000000046415998764c29ab2a25cbea6254146d50d226870000000000000000000000000000000000000000000000000bef55718ad60000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000004c4b40000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d520000000000000000000000001111111111111111111111111111111111111111"},
		{"borrow", borrow, "0x50d8cd4b000000000000000000000000833589fcd6edb6e08f4c7c32d4f71b54bda029130000000000000000000000004200000000000000000000000000000000000006000000000000000000000000fea2d58cefcb9fcb597723c6bae66ffe4193afe400000000000000000000000046415998764c29ab2a25cbea6254146d50d226870000000000000000000000000000000000000000000000000bef55718ad6000000000000000000000000000000000000000000000000000000000000000003e80000000000000000000000000000000000000000000000000000000000000000000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d520000000000000000000000001111111111111111111111111111111111111111"},
		{"repay", repay, "0x20b76e81000000000000000000000000833589fcd6edb6e08f4c7c32d4f71b54bda029130000000000000000000000004200000000000000000000000000000000000006000000000000000000000000fea2d58cefcb9fcb597723c6bae66ffe4193afe400000000000000000000000046415998764c29ab2a25cbea6254146d50d226870000000000000000000000000000000000000000000000000bef55718ad60000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000004c4b40000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d5200000000000000000000000000000000000000000000000000000000000001200000000000000000000000000000000000000000000000000000000000000000"},
		{"supplyCollateral", supplyCollateral, "0x238d6579000000000000000000000000833589fcd6edb6e08f4c7c32d4f71b54bda029130000000000000000000000004200000000000000000000000000000000000006000000000000000000000000fea2d58cefcb9fcb597723c6bae66ffe4193afe400000000000000000000000046415998764c29ab2a25cbea6254146d50d226870000000000000000000000000000000000000000000000000bef55718ad6000000000000000000000000000000000000000000000000000000005af3107a4000000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d5200000000000000000000000000000000000000000000000000000000000001000000000000000000000000000000000000000000000000000000000000000000"},
		{"withdrawCollateral", withdrawCollateral, "0x8720316d000000000000000000000000833589fcd6edb6e08f4c7c32d4f71b54bda029130000000000000000000000004200000000000000000000000000000000000006000000000000000000000000fea2d58cefcb9fcb597723c6bae66ffe4193afe400000000000000000000000046415998764c29ab2a25cbea6254146d50d226870000000000000000000000000000000000000000000000000bef55718ad6000000000000000000000000000000000000000000000000000000005af3107a4000000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d520000000000000000000000001111111111111111111111111111111111111111"},
		{"accrueInterest", accrue, "0x151c1ade000000000000000000000000833589fcd6edb6e08f4c7c32d4f71b54bda029130000000000000000000000004200000000000000000000000000000000000006000000000000000000000000fea2d58cefcb9fcb597723c6bae66ffe4193afe400000000000000000000000046415998764c29ab2a25cbea6254146d50d226870000000000000000000000000000000000000000000000000bef55718ad60000"},
		{"setAuthorization", setAuthorization, "0xeecea00000000000000000000000000011111111111111111111111111111111111111110000000000000000000000000000000000000000000000000000000000000001"},
		{"setAuthorizationWithSig", withSig, "0x8069218f000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d5200000000000000000000000011111111111111111111111111111111111111110000000000000000000000000000000000000000000000000000000000000001000000000000000000000000000000000000000000000000000000000000000300000000000000000000000000000000000000000000000000000000713fb300000000000000000000000000000000000000000000000000000000000000001b11111111111111111111111111111111111111111111111111111111111111112222222222222222222222222222222222222222222222222222222222222222"},
		{"borrowRateView", borrowRate, "0x8c00bf6b000000000000000000000000833589fcd6edb6e08f4c7c32d4f71b54bda029130000000000000000000000004200000000000000000000000000000000000006000000000000000000000000fea2d58cefcb9fcb597723c6bae66ffe4193afe400000000000000000000000046415998764c29ab2a25cbea6254146d50d226870000000000000000000000000000000000000000000000000bef55718ad60000000000000000000000000000000000000000000000000000000000000000000100000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000003000000000000000000000000000000000000000000000000000000000000000400000000000000000000000000000000000000000000000000000000000000050000000000000000000000000000000000000000000000000000000000000006"},
		{"position", position, "0x93c520628793cf302b8ffd655ab97bd1c695dbd967807e8367a65cb2f4edaf1380ba1bda000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d52"},
		{"market", market, "0x5c60e39a8793cf302b8ffd655ab97bd1c695dbd967807e8367a65cb2f4edaf1380ba1bda"},
		{"rateAtTarget", rateAtTarget, "0x01977b578793cf302b8ffd655ab97bd1c695dbd967807e8367a65cb2f4edaf1380ba1bda"},
		{"id", computed.Bytes(), "0x8793cf302b8ffd655ab97bd1c695dbd967807e8367a65cb2f4edaf1380ba1bda"},
		{"owner", EncodeBlueOwner(), "0x8da5cb5b"},
		{"feeRecipient", EncodeBlueFeeRecipient(), "0x46904840"},
		{"DOMAIN_SEPARATOR", EncodeBlueDomainSeparator(), "0x3644e515"},
		{"price", EncodeOraclePrice(), "0xa035b1fe"},
	} {
		require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(tc.got), tc.name)
	}

	for name, encode := range map[string]func() ([]byte, error){
		"encodeBlueSupply":             func() ([]byte, error) { return EncodeBlueSupply(nil, big.NewInt(1), big.NewInt(0), user) },
		"encodeBlueWithdraw":           func() ([]byte, error) { return EncodeBlueWithdraw(nil, big.NewInt(1), big.NewInt(0), user, user) },
		"encodeBlueBorrow":             func() ([]byte, error) { return EncodeBlueBorrow(nil, big.NewInt(1), big.NewInt(0), user, user) },
		"encodeBlueRepay":              func() ([]byte, error) { return EncodeBlueRepay(nil, big.NewInt(1), big.NewInt(0), user) },
		"encodeBlueSupplyCollateral":   func() ([]byte, error) { return EncodeBlueSupplyCollateral(nil, big.NewInt(1), user) },
		"encodeBlueWithdrawCollateral": func() ([]byte, error) { return EncodeBlueWithdrawCollateral(nil, big.NewInt(1), user, user) },
		"encodeBlueAccrueInterest":     func() ([]byte, error) { return EncodeBlueAccrueInterest(nil) },
		"encodeIrmBorrowRateView":      func() ([]byte, error) { return EncodeIrmBorrowRateView(nil, NewMarket(nil, nil, nil, nil, nil, nil)) },
		"encodeBlueMarket":             func() ([]byte, error) { return EncodeBlueMarket(nil) },
		"encodeBluePosition":           func() ([]byte, error) { return EncodeBluePosition(nil, user) },
		"encodeBlueIDToMarketParams":   func() ([]byte, error) { return EncodeBlueIDToMarketParams(nil) },
		"encodeIrmRateAtTarget":        func() ([]byte, error) { return EncodeIrmRateAtTarget(nil) },
		"encodeBlueSetAuthorizationWithSig": func() ([]byte, error) {
			return EncodeBlueSetAuthorizationWithSig(NewAuthorization(user, user, true, big.NewInt(0), big.NewInt(0)), nil)
		},
	} {
		out, err := encode()
		require.Nil(t, out, name)
		require.ErrorContains(t, err, "morpho: "+name+": ", name)
	}
	_, err = EncodeIrmBorrowRateView(params, nil)
	require.EqualError(t, err, "morpho: encodeIrmBorrowRateView: market is nil")
	_, err = EncodeBlueSupply(params, new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(0), user)
	require.ErrorContains(t, err, "morpho: encodeBlueSupply: ")
}

func TestBlueDecoders(t *testing.T) {
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	wide := new(big.Int).Lsh(big.NewInt(1), 128)

	market, err := abi.Pack(abi.NewTypes(abi.Uint128, abi.Uint128, abi.Uint128, abi.Uint128, abi.Uint128, abi.Uint128), big.NewInt(1), big.NewInt(2), big.NewInt(3), big.NewInt(4), big.NewInt(5), big.NewInt(6))
	require.NoError(t, err)
	m, err := DecodeBlueMarket(market)
	require.NoError(t, err)
	require.Equal(t, "[1 2 3 4 5 6]", fmt.Sprint([]*big.Int{m.TotalSupplyAssets, m.TotalSupplyShares, m.TotalBorrowAssets, m.TotalBorrowShares, m.LastUpdate, m.Fee}))
	tooWide, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256), wide, big.NewInt(2), big.NewInt(3), big.NewInt(4), big.NewInt(5), big.NewInt(6))
	require.NoError(t, err)
	_, err = DecodeBlueMarket(tooWide)
	require.ErrorContains(t, err, "morpho: decodeBlueMarket: ")
	_, err = DecodeBlueMarket(market[:160])
	require.ErrorContains(t, err, "morpho: decodeBlueMarket: ")

	position, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint128, abi.Uint128), wide, big.NewInt(8), big.NewInt(9))
	require.NoError(t, err)
	p, err := DecodeBluePosition(position)
	require.NoError(t, err)
	require.Equal(t, []string{wide.String(), "8", "9"}, []string{p.SupplyShares.String(), p.BorrowShares.String(), p.Collateral.String()})
	_, err = DecodeBluePosition(position[:64])
	require.ErrorContains(t, err, "morpho: decodeBluePosition: ")

	paramsData, err := abi.Pack(abi.NewTypes(abi.Address, abi.Address, abi.Address, abi.Address, abi.Uint256), user, user, user, user, big.NewInt(7))
	require.NoError(t, err)
	params, err := DecodeBlueIDToMarketParams(paramsData)
	require.NoError(t, err)
	require.True(t, params.Irm.Equal(user))
	require.Equal(t, "7", params.Lltv.String())
	_, err = DecodeBlueIDToMarketParams(paramsData[:128])
	require.ErrorContains(t, err, "morpho: decodeBlueIDToMarketParams: ")

	pair, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint256), big.NewInt(10), big.NewInt(11))
	require.NoError(t, err)
	out, err := DecodeBlueAssetsShares(pair)
	require.NoError(t, err)
	require.Equal(t, []string{"10", "11"}, []string{out.Assets.String(), out.Shares.String()})
	_, err = DecodeBlueAssetsShares(pair[:32])
	require.ErrorContains(t, err, "morpho: decodeBlueAssetsShares: ")

	negative, err := abi.Pack(abi.NewTypes(abi.Int256), big.NewInt(-5))
	require.NoError(t, err)
	rate, err := DecodeIrmRateAtTarget(negative)
	require.NoError(t, err)
	require.Equal(t, "-5", rate.String())

	separator := make([]byte, 32)
	separator[31] = 0xaa
	hash, err := DecodeBlueDomainSeparator(separator)
	require.NoError(t, err)
	require.Equal(t, "0x00000000000000000000000000000000000000000000000000000000000000aa", hash.String())

	word, err := abi.Pack(abi.NewTypes(abi.Uint256), big.NewInt(1))
	require.NoError(t, err)
	for name, decode := range map[string]func([]byte) (any, error){
		"decodeBlueOwner":           func(b []byte) (any, error) { return DecodeBlueOwner(b) },
		"decodeBlueFeeRecipient":    func(b []byte) (any, error) { return DecodeBlueFeeRecipient(b) },
		"decodeBlueIsIrmEnabled":    func(b []byte) (any, error) { return DecodeBlueIsIrmEnabled(b) },
		"decodeBlueIsLltvEnabled":   func(b []byte) (any, error) { return DecodeBlueIsLltvEnabled(b) },
		"decodeBlueIsAuthorized":    func(b []byte) (any, error) { return DecodeBlueIsAuthorized(b) },
		"decodeBlueNonce":           func(b []byte) (any, error) { return DecodeBlueNonce(b) },
		"decodeIrmBorrowRateView":   func(b []byte) (any, error) { return DecodeIrmBorrowRateView(b) },
		"decodeOraclePrice":         func(b []byte) (any, error) { return DecodeOraclePrice(b) },
		"decodeBlueDomainSeparator": func(b []byte) (any, error) { return DecodeBlueDomainSeparator(b) },
		"decodeIrmRateAtTarget":     func(b []byte) (any, error) { return DecodeIrmRateAtTarget(b) },
	} {
		_, err := decode(word)
		require.NoError(t, err, name)
		_, err = decode(word[:31])
		require.ErrorContains(t, err, "morpho: "+name+": ", name)
	}
}

func TestBlueRevertReasonsMapToSentinels(t *testing.T) {
	require.Len(t, blueRevertReasons, 24)
	for reason, sentinel := range blueRevertReasons {
		data, err := abi.NewError("Error", abi.NewTypes(abi.String)).Encode(reason)
		require.NoError(t, err)
		require.ErrorIs(t, DecodeError(data), sentinel, reason)
		require.False(t, errors.Is(DecodeError(data), ErrUnknown), reason)
	}

	for reason, data := range map[string]string{
		"not owner":               "0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000096e6f74206f776e65720000000000000000000000000000000000000000000000",
		"max LLTV exceeded":       "0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000116d6178204c4c5456206578636565646564000000000000000000000000000000",
		"insufficient collateral": "0x08c379a000000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000017696e73756666696369656e7420636f6c6c61746572616c000000000000000000",
		"unauthorized":            "0x08c379a00000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000000c756e617574686f72697a65640000000000000000000000000000000000000000",
		"transferFrom reverted":   "0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000157472616e7366657246726f6d2072657665727465640000000000000000000000",
	} {
		raw, err := encoding.Hex.Decode(data)
		require.NoError(t, err)
		require.ErrorIs(t, DecodeError(raw), blueRevertReasons[reason], reason)
	}

	unknown, err := abi.NewError("Error", abi.NewTypes(abi.String)).Encode("not authorized")
	require.NoError(t, err)
	require.EqualError(t, DecodeError(unknown), "unknown revert: not authorized")

	insufficient, err := abi.NewError("Error", abi.NewTypes(abi.String)).Encode("insufficient collateral")
	require.NoError(t, err)
	wrapped := fmt.Errorf("rpc: eth_call: %w", &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: []byte(`"` + encoding.Hex.EncodePrefixed(insufficient) + `"`)})
	err = MapRevertError(wrapped)
	require.ErrorIs(t, err, ErrInsufficientCollateral)
	_, isRPC := errors.AsType[*rpc.ResponseError](err)
	require.True(t, isRPC)
}
