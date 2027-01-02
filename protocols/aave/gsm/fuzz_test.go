package gsm

import (
	"errors"
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// go test -run '^$' -fuzz '^FuzzSwapWithSigRoundTrip$' -fuzztime=10s ./protocols/aave/gsm
func FuzzSwapWithSigRoundTrip(f *testing.F) {
	f.Add([]byte{0x0f, 0x42, 0x40}, false, false)
	f.Add(make([]byte, 32), false, true)
	f.Add(append([]byte{0x01}, make([]byte, 32)...), false, false)
	f.Add(make([]byte, 33), true, true)
	f.Add([]byte{}, false, false)

	f.Fuzz(func(t *testing.T, amountRaw []byte, negative bool, sell bool) {
		if len(amountRaw) > 40 {
			amountRaw = amountRaw[:40]
		}
		gsm := types.MustNewAddressFromHex("0x882285E62656b9623AF136Ce3078c6BdCc33F5E3")
		originator := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
		receiver := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
		r, _ := new(big.Int).SetString("1111111111111111111111111111111111111111111111111111111111111111", 16)
		s, _ := new(big.Int).SetString("2222222222222222222222222222222222222222222222222222222222222222", 16)
		sig, err := types.NewSignatureFromRSV(r, s, 1)
		require.NoError(t, err)
		amount := new(big.Int).SetBytes(amountRaw)
		if negative {
			amount.Neg(amount)
		}

		err = NewSwapWithSigRequest(gsm, originator, amount, receiver, amount, sig).Validate()
		if amount.Sign() < 0 || amount.BitLen() > 256 {
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			return
		}
		require.NoError(t, err)

		fn := buyAssetWithSigFn
		data, err := EncodeBuyAssetWithSig(originator, amount, receiver, amount, sig)
		if sell {
			fn = sellAssetWithSigFn
			data, err = EncodeSellAssetWithSig(originator, amount, receiver, amount, sig)
		}
		require.NoError(t, err)
		vals, err := fn.DecodeCall(data)
		require.NoError(t, err)
		require.True(t, vals[0].(*types.Address).Equal(originator))
		require.Zero(t, amount.Cmp(vals[1].(*big.Int)))
		require.True(t, vals[2].(*types.Address).Equal(receiver))
		require.Zero(t, amount.Cmp(vals[3].(*big.Int)))
		require.Equal(t, sig.LegacyBytes(), vals[4].([]byte))
		require.Equal(t, byte(28), vals[4].([]byte)[64])
	})
}

// go test -run '^$' -fuzz '^FuzzWithSigSignRecovers$' -fuzztime=10s ./protocols/aave/gsm
func FuzzWithSigSignRecovers(f *testing.F) {
	f.Add([]byte{0x5a, 0xfe}, []byte{0x0f, 0x42, 0x40}, uint64(0), uint64(1800000000), uint64(1), false)
	f.Add([]byte{0x01}, []byte{}, uint64(1)<<63, uint64(0), uint64(42161), true)
	f.Add(make([]byte, 32), make([]byte, 32), uint64(7), uint64(1), uint64(143), false)

	f.Fuzz(func(t *testing.T, keyRaw, amountRaw []byte, nonce, deadline, chainID uint64, sell bool) {
		if len(keyRaw) > 32 {
			keyRaw = keyRaw[:32]
		}
		if len(amountRaw) > 32 {
			amountRaw = amountRaw[:32]
		}
		key, err := types.NewPrivateKeyFromBig(new(big.Int).SetBytes(keyRaw))
		if err != nil {
			return
		}
		originator := core.PubkeyToAddress(key.PublicKey())
		receiver := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
		domain := NewDomain(new(big.Int).SetUint64(chainID), types.MustNewAddressFromHex("0x1aEe7A618B0CC687cCED9aB796e464062f1508CA"))
		amount := new(big.Int).SetBytes(amountRaw)

		var digest *types.Hash
		var sig *types.Signature
		if sell {
			m := NewSellAssetWithSig(originator, amount, receiver, new(big.Int).SetUint64(nonce), new(big.Int).SetUint64(deadline))
			sig, err = m.Sign(domain, key)
			require.NoError(t, err)
			digest, err = m.Hash(domain)
		} else {
			m := NewBuyAssetWithSig(originator, amount, receiver, new(big.Int).SetUint64(nonce), new(big.Int).SetUint64(deadline))
			sig, err = m.Sign(domain, key)
			require.NoError(t, err)
			digest, err = m.Hash(domain)
		}
		require.NoError(t, err)
		pub, err := sig.ECRecover(digest)
		require.NoError(t, err)
		require.True(t, core.PubkeyToAddress(pub).Equal(originator))
		other, err := NewBuyAssetWithSig(originator, amount, receiver, new(big.Int).SetUint64(nonce), new(big.Int).SetUint64(deadline)).Hash(NewDomain(new(big.Int).SetUint64(chainID), types.MustNewAddressFromHex("0x3A3868898305f04beC7FEa77BecFf04C13444112")))
		require.NoError(t, err)
		require.NotEqual(t, digest.String(), other.String())
	})
}

// go test -run '^$' -fuzz '^FuzzDecodeQuoteAndSwap$' -fuzztime=10s ./protocols/aave/gsm
func FuzzDecodeQuoteAndSwap(f *testing.F) {
	quote, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256), big.NewInt(1), big.NewInt(2), big.NewInt(3), big.NewInt(4))
	require.NoError(f, err)
	f.Add(quote)
	f.Add(quote[:64])
	f.Add([]byte{})
	f.Add(make([]byte, 129))

	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) > 512 {
			data = data[:512]
		}
		q, qErr := DecodeGhoAmountForSellAsset(data)
		sw, sErr := DecodeSellAsset(data)
		b, bErr := DecodeCurrentBacking(data)
		if qErr == nil {
			again, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256), q.AssetAmount, q.GhoAmount, q.GrossAmount, q.Fee)
			require.NoError(t, err)
			require.Equal(t, data[:128], again)
		}
		if sErr == nil {
			again, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint256), sw.AssetAmount, sw.GhoAmount)
			require.NoError(t, err)
			require.Equal(t, data[:64], again)
			require.NoError(t, bErr)
			require.Zero(t, b.Excess.Cmp(sw.AssetAmount))
			require.Zero(t, b.Deficit.Cmp(sw.GhoAmount))
		}
		if len(data) < 64 {
			require.Error(t, sErr)
			require.Error(t, bErr)
		}
	})
}

// go test -run '^$' -fuzz '^FuzzDecodeErrorNeverPanics$' -fuzztime=10s ./protocols/aave/gsm
func FuzzDecodeErrorNeverPanics(f *testing.F) {
	reason, err := abi.Pack(abi.NewTypes(abi.String), "EXOGENOUS_ASSET_EXPOSURE_TOO_HIGH")
	require.NoError(f, err)
	f.Add(append([]byte{0x08, 0xc3, 0x79, 0xa0}, reason...))
	f.Add([]byte{0xfb, 0x8f, 0x41, 0xb2})
	f.Add([]byte{0x08, 0xc3, 0x79, 0xa0, 0x01})
	f.Add([]byte{})

	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) > 1024 {
			data = data[:1024]
		}
		err := DecodeError(data)
		require.Error(t, err)
		known := false
		for _, sentinel := range []error{ErrFrozen, ErrSeized, ErrZeroAddress, ErrSignatureExpired, ErrInvalidSignature, ErrInvalidAmount, ErrInsufficientLiquidity, ErrExposureTooHigh, ErrLimitExceeded, ErrTransferFailed, ErrValueOutOfRange, ErrInvalidIndex, ErrUnknown} {
			if errors.Is(err, sentinel) {
				known = true
			}
		}
		if len(data) >= 4 && customErrors[abi.Selector(data[:4])] != nil {
			known = true
		}
		require.True(t, known, err)
	})
}

// go test -run '^$' -fuzz '^FuzzExtractTradeEvents$' -fuzztime=10s ./protocols/aave/gsm
func FuzzExtractTradeEvents(f *testing.F) {
	data, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint256, abi.Uint256), big.NewInt(1), big.NewInt(2), big.NewInt(3))
	require.NoError(f, err)
	f.Add(data, uint8(3), true)
	f.Add(data[:64], uint8(3), false)
	f.Add([]byte{}, uint8(1), true)
	f.Add(data, uint8(2), false)

	f.Fuzz(func(t *testing.T, data []byte, topicCount uint8, buy bool) {
		if len(data) > 256 {
			data = data[:256]
		}
		topicCount %= 5
		gsm := types.MustNewAddressFromHex("0x1aEe7A618B0CC687cCED9aB796e464062f1508CA")
		topics := []types.Hash{*types.MustNewHashFromHex("0xefd9053c6d75eeb7635ae405072e58d5d1588e1ee0db5d212e6afcb529b975e3")}
		if buy {
			topics[0] = *types.MustNewHashFromHex("0x35b18eb91d0f8ce2968fdf81c1ed9ac429776c7260cdb8bf35c314564e714f66")
		}
		for range topicCount {
			topics = append(topics, *types.MustNewHashFromHex("0x000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d52"))
		}
		logs := []core.Log{{Address: gsm, Topics: topics, Data: data}}

		buys, buyErr := ExtractBuyAsset(logs)
		sells, sellErr := ExtractSellAsset(logs)
		require.False(t, len(buys) > 0 && len(sells) > 0)
		if topicCount != 2 {
			require.NoError(t, buyErr)
			require.NoError(t, sellErr)
			require.Empty(t, buys)
			require.Empty(t, sells)
			return
		}
		if buy && buyErr == nil {
			require.Len(t, buys, 1)
			require.True(t, (&buys[0]).Contract.Equal(gsm))
		}
		if !buy && sellErr == nil {
			require.Len(t, sells, 1)
			require.True(t, (&sells[0]).Receiver.Equal(types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")))
		}
	})
}
