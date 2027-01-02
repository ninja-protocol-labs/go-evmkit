package gsm

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip712"
)

func TestRequestsValidate(t *testing.T) {
	gsm := types.MustNewAddressFromHex("0x882285E62656b9623AF136Ce3078c6BdCc33F5E3")
	originator := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	receiver := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	r, _ := new(big.Int).SetString("1111111111111111111111111111111111111111111111111111111111111111", 16)
	s, _ := new(big.Int).SetString("2222222222222222222222222222222222222222222222222222222222222222", 16)
	sig, err := types.NewSignatureFromRSV(r, s, 0)
	require.NoError(t, err)
	wide := new(big.Int).Lsh(big.NewInt(1), 256)

	require.NoError(t, NewGSMRequest(gsm).Validate())
	require.NoError(t, NewNoncesRequest(gsm, originator).Validate())
	require.NoError(t, NewQuoteRequest(gsm, big.NewInt(0)).Validate())
	require.NoError(t, NewSwapRequest(gsm, big.NewInt(0), receiver).Validate())
	require.NoError(t, NewSwapWithSigRequest(gsm, originator, big.NewInt(1), receiver, big.NewInt(1), sig).Validate())
	require.NoError(t, NewRegistryRequest(gsm).Validate())
	require.NoError(t, NewGsmAtIndexRequest(gsm, big.NewInt(0)).Validate())

	for _, tc := range []struct {
		req  interface{ Validate() error }
		want string
	}{
		{(*GSMRequest)(nil), "invalid request: request is nil"},
		{NewGSMRequest(nil), "invalid request: contract is nil"},
		{(*NoncesRequest)(nil), "invalid request: request is nil"},
		{NewNoncesRequest(nil, originator), "invalid request: contract is nil"},
		{NewNoncesRequest(gsm, nil), "invalid request: owner is nil"},
		{(*QuoteRequest)(nil), "invalid request: request is nil"},
		{NewQuoteRequest(nil, big.NewInt(1)), "invalid request: contract is nil"},
		{NewQuoteRequest(gsm, nil), "invalid request: amount is nil"},
		{NewQuoteRequest(gsm, wide), "invalid request: amount is out of uint256 range"},
		{NewQuoteRequest(gsm, big.NewInt(-1)), "invalid request: amount is out of uint256 range"},
		{(*SwapRequest)(nil), "invalid request: request is nil"},
		{NewSwapRequest(nil, big.NewInt(1), receiver), "invalid request: contract is nil"},
		{NewSwapRequest(types.ZeroAddress(), big.NewInt(1), receiver), "invalid request: contract is the zero address"},
		{NewSwapRequest(gsm, nil, receiver), "invalid request: amount is nil"},
		{NewSwapRequest(gsm, wide, receiver), "invalid request: amount is out of uint256 range"},
		{NewSwapRequest(gsm, big.NewInt(1), nil), "invalid request: receiver is nil"},
		{NewSwapRequest(gsm, big.NewInt(1), types.ZeroAddress()), "invalid request: receiver is the zero address"},
		{(*SwapWithSigRequest)(nil), "invalid request: request is nil"},
		{NewSwapWithSigRequest(nil, originator, big.NewInt(1), receiver, big.NewInt(1), sig), "invalid request: contract is nil"},
		{NewSwapWithSigRequest(types.ZeroAddress(), originator, big.NewInt(1), receiver, big.NewInt(1), sig), "invalid request: contract is the zero address"},
		{NewSwapWithSigRequest(gsm, nil, big.NewInt(1), receiver, big.NewInt(1), sig), "invalid request: originator is nil"},
		{NewSwapWithSigRequest(gsm, types.ZeroAddress(), big.NewInt(1), receiver, big.NewInt(1), sig), "invalid request: originator is the zero address"},
		{NewSwapWithSigRequest(gsm, originator, nil, receiver, big.NewInt(1), sig), "invalid request: amount is nil"},
		{NewSwapWithSigRequest(gsm, originator, big.NewInt(-1), receiver, big.NewInt(1), sig), "invalid request: amount is out of uint256 range"},
		{NewSwapWithSigRequest(gsm, originator, big.NewInt(1), nil, big.NewInt(1), sig), "invalid request: receiver is nil"},
		{NewSwapWithSigRequest(gsm, originator, big.NewInt(1), types.ZeroAddress(), big.NewInt(1), sig), "invalid request: receiver is the zero address"},
		{NewSwapWithSigRequest(gsm, originator, big.NewInt(1), receiver, nil, sig), "invalid request: deadline is nil"},
		{NewSwapWithSigRequest(gsm, originator, big.NewInt(1), receiver, wide, sig), "invalid request: deadline is out of uint256 range"},
		{NewSwapWithSigRequest(gsm, originator, big.NewInt(1), receiver, big.NewInt(1), nil), "invalid request: signature is nil or empty"},
		{(*RegistryRequest)(nil), "invalid request: request is nil"},
		{NewRegistryRequest(nil), "invalid request: contract is nil"},
		{(*GsmAtIndexRequest)(nil), "invalid request: request is nil"},
		{NewGsmAtIndexRequest(nil, big.NewInt(0)), "invalid request: contract is nil"},
		{NewGsmAtIndexRequest(gsm, nil), "invalid request: index is nil"},
		{NewGsmAtIndexRequest(gsm, wide), "invalid request: index is out of uint256 range"},
	} {
		err := tc.req.Validate()
		require.ErrorIs(t, err, bind.ErrInvalidRequest, tc.want)
		require.EqualError(t, err, tc.want)
	}
}

func TestNewDomainMatchesMainnetSeparator(t *testing.T) {
	gsm := types.MustNewAddressFromHex("0x882285E62656b9623AF136Ce3078c6BdCc33F5E3")

	separator, err := eip712.DomainSeparator(NewDomain(big.NewInt(1), gsm))
	require.NoError(t, err)
	require.Equal(t, "0xdee1977fd1478799598bcc3811dbcb6f07058c781a29aa8ec0d00a0acb8d2717", separator.String())
}

func TestWithSigHashesMatchCast(t *testing.T) {
	domain := NewDomain(big.NewInt(1), types.MustNewAddressFromHex("0x882285E62656b9623AF136Ce3078c6BdCc33F5E3"))
	originator := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	receiver := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")

	buy, err := NewBuyAssetWithSig(originator, big.NewInt(1_000_000), receiver, big.NewInt(7), big.NewInt(1800000000)).Hash(domain)
	require.NoError(t, err)
	require.Equal(t, "0xbee45e0030685f59d3dcfcdf39314fdbf9d5730a4fbbf4e7abf9a2d8346fbca2", buy.String())
	sell, err := NewSellAssetWithSig(originator, big.NewInt(1_000_000), receiver, big.NewInt(7), big.NewInt(1800000000)).Hash(domain)
	require.NoError(t, err)
	require.Equal(t, "0x13b29f78217ff054fb04a374d269eda346e9d74873394fc35da1196334efe851", sell.String())
}

func TestWithSigSignRecoversOriginator(t *testing.T) {
	key, err := types.GeneratePrivateKey()
	require.NoError(t, err)
	originator := core.PubkeyToAddress(key.PublicKey())
	domain := NewDomain(big.NewInt(42161), types.MustNewAddressFromHex("0x1aEe7A618B0CC687cCED9aB796e464062f1508CA"))
	receiver := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")

	buy := NewBuyAssetWithSig(originator, big.NewInt(1), receiver, big.NewInt(0), big.NewInt(1800000000))
	sig, err := buy.Sign(domain, key)
	require.NoError(t, err)
	digest, err := buy.Hash(domain)
	require.NoError(t, err)
	pub, err := sig.ECRecover(digest)
	require.NoError(t, err)
	require.True(t, core.PubkeyToAddress(pub).Equal(originator))

	sell := NewSellAssetWithSig(originator, big.NewInt(1), receiver, big.NewInt(0), big.NewInt(1800000000))
	sig, err = sell.Sign(domain, key)
	require.NoError(t, err)
	digest, err = sell.Hash(domain)
	require.NoError(t, err)
	pub, err = sig.ECRecover(digest)
	require.NoError(t, err)
	require.True(t, core.PubkeyToAddress(pub).Equal(originator))

	_, err = buy.Sign(domain, nil)
	require.ErrorIs(t, err, core.ErrSignerUnset)
	_, err = sell.Sign(domain, nil)
	require.ErrorIs(t, err, core.ErrSignerUnset)
}

func TestNilWithSigHashAndSignReturnInvalidRequest(t *testing.T) {
	key, err := types.GeneratePrivateKey()
	require.NoError(t, err)
	domain := NewDomain(big.NewInt(1), types.MustNewAddressFromHex("0x882285E62656b9623AF136Ce3078c6BdCc33F5E3"))
	var buy *BuyAssetWithSig
	var sell *SellAssetWithSig

	_, err = buy.Hash(domain)
	require.EqualError(t, err, "gsm: hash: invalid request: buyAssetWithSig is nil")
	_, err = buy.Sign(domain, key)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	_, err = sell.Hash(domain)
	require.EqualError(t, err, "gsm: hash: invalid request: sellAssetWithSig is nil")
	_, err = sell.Sign(domain, key)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
}
