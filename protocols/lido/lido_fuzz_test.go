package lido

import (
	"errors"
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// go test -run '^$' -fuzz '^FuzzTransferSharesFromRequestRoundTrip$' -fuzztime=10s ./protocols/lido
func FuzzTransferSharesFromRequestRoundTrip(f *testing.F) {
	f.Add([]byte{0xde, 0xad}, []byte{0xbe, 0xef}, []byte{0x05}, false)
	f.Add(make([]byte, 20), make([]byte, 20), make([]byte, 33), true)
	f.Add([]byte{}, []byte{}, []byte{}, false)

	f.Fuzz(func(t *testing.T, senderRaw, recipientRaw, sharesRaw []byte, negative bool) {
		if len(senderRaw) > 20 {
			senderRaw = senderRaw[:20]
		}
		if len(recipientRaw) > 20 {
			recipientRaw = recipientRaw[:20]
		}
		if len(sharesRaw) > 40 {
			sharesRaw = sharesRaw[:40]
		}
		steth := types.MustNewAddressFromHex("0xae7ab96520DE3A18E5e111B5EaAb095312D7fE84")
		sender := types.NewAddressFromBytes(senderRaw)
		recipient := types.NewAddressFromBytes(recipientRaw)
		shares := new(big.Int).SetBytes(sharesRaw)
		if negative {
			shares.Neg(shares)
		}

		err := NewTransferSharesFromRequest(steth, sender, recipient, shares).Validate()
		if shares.Sign() < 0 || shares.BitLen() > 256 {
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			return
		}
		require.NoError(t, err)

		calldata, err := EncodeTransferSharesFrom(sender, recipient, shares)
		require.NoError(t, err)
		vals, err := transferSharesFromFn.DecodeCall(calldata)
		require.NoError(t, err)
		require.True(t, sender.Equal(vals[0].(*types.Address)))
		require.True(t, recipient.Equal(vals[1].(*types.Address)))
		require.Zero(t, shares.Cmp(vals[2].(*big.Int)))
	})
}

// go test -run '^$' -fuzz '^FuzzSubmitAndWrapRoundTrip$' -fuzztime=10s ./protocols/lido
func FuzzSubmitAndWrapRoundTrip(f *testing.F) {
	f.Add([]byte{0xbe, 0xef}, []byte{0x03, 0x8d, 0x7e, 0xa4, 0xc6, 0x80, 0x00})
	f.Add(make([]byte, 20), make([]byte, 32))
	f.Add([]byte{}, []byte{})

	f.Fuzz(func(t *testing.T, referralRaw, amountRaw []byte) {
		if len(referralRaw) > 20 {
			referralRaw = referralRaw[:20]
		}
		if len(amountRaw) > 32 {
			amountRaw = amountRaw[:32]
		}
		referral := types.NewAddressFromBytes(referralRaw)
		amount := new(big.Int).SetBytes(amountRaw)

		submit, err := EncodeSubmit(referral)
		require.NoError(t, err)
		vals, err := submitFn.DecodeCall(submit)
		require.NoError(t, err)
		require.True(t, referral.Equal(vals[0].(*types.Address)))

		wrap, err := EncodeWrap(amount)
		require.NoError(t, err)
		vals, err = wrapFn.DecodeCall(wrap)
		require.NoError(t, err)
		require.Zero(t, amount.Cmp(vals[0].(*big.Int)))

		unwrap, err := EncodeUnwrap(amount)
		require.NoError(t, err)
		vals, err = unwrapFn.DecodeCall(unwrap)
		require.NoError(t, err)
		require.Zero(t, amount.Cmp(vals[0].(*big.Int)))
	})
}

// go test -run '^$' -fuzz '^FuzzDecodersDoNotPanic$' -fuzztime=10s ./protocols/lido
func FuzzDecodersDoNotPanic(f *testing.F) {
	f.Add([]byte{})
	f.Add(make([]byte, 32))
	f.Add(make([]byte, 224))
	f.Add(append(make([]byte, 31), 0x80))

	f.Fuzz(func(t *testing.T, data []byte) {
		if v, err := DecodeSharesOf(data); err != nil {
			require.Nil(t, v)
		}
		if v, err := DecodeGetPooledEthBySharesRoundUp(data); err != nil {
			require.Nil(t, v)
		}
		if v, err := DecodeGetStakeLimitFullInfo(data); err != nil {
			require.Nil(t, v)
		}
		if v, err := DecodeIsStakingPaused(data); err != nil {
			require.False(t, v)
		}
		if v, err := DecodeGetLidoLocator(data); err != nil {
			require.Nil(t, v)
		}
		if v, err := DecodeEIP712Domain(data); err != nil {
			require.Nil(t, v)
		}
		if v, err := DecodeStEthPerToken(data); err != nil {
			require.Nil(t, v)
		}
		if v, err := DecodeStETH(data); err != nil {
			require.Nil(t, v)
		}
	})
}

// go test -run '^$' -fuzz '^FuzzDecodeErrorDoesNotPanic$' -fuzztime=10s ./protocols/lido
func FuzzDecodeErrorDoesNotPanic(f *testing.F) {
	f.Add([]byte{})
	f.Add([]byte{0x08, 0xc3, 0x79, 0xa0})
	f.Add(append([]byte{0x08, 0xc3, 0x79, 0xa0}, make([]byte, 64)...))

	f.Fuzz(func(t *testing.T, data []byte) {
		err := DecodeError(data)
		require.Error(t, err)
		if errors.Is(err, ErrUnknown) {
			return
		}
		found := false
		for _, sentinel := range revertReasons {
			found = found || errors.Is(err, sentinel)
		}
		require.True(t, found)
	})
}

// go test -run '^$' -fuzz '^FuzzExtractEventsDoNotPanic$' -fuzztime=10s ./protocols/lido
func FuzzExtractEventsDoNotPanic(f *testing.F) {
	f.Add(uint8(0), []byte{}, []byte{})
	f.Add(uint8(1), make([]byte, 64), make([]byte, 32))
	f.Add(uint8(2), make([]byte, 32), make([]byte, 192))

	f.Fuzz(func(t *testing.T, which uint8, topicsRaw, data []byte) {
		topic0 := []string{
			"0x96a25c8ce0baabc1fdefd93e9ed25d8e092a3332f3aa9a41722b5697231d1d1a",
			"0x9d9c909296d9c674451c0c24f02cb64981eb3b727f99865939192f880a755dcb",
			"0xff08c3ef606d198e316ef5b822193c489965899eb4e3c248cea1a4626c3eda50",
		}[which%3]
		topics := []types.Hash{*types.MustNewHashFromHex(topic0)}
		for len(topicsRaw) >= 32 && len(topics) < 4 {
			topics = append(topics, *types.NewHashFromBytes(topicsRaw[:32]))
			topicsRaw = topicsRaw[32:]
		}
		logs := []core.Log{{Topics: topics, Data: data}}

		submitted, err := ExtractSubmitted(logs)
		if err != nil {
			require.Nil(t, submitted)
		}
		require.LessOrEqual(t, len(submitted), 1)
		transfers, err := ExtractTransferShares(logs)
		if err != nil {
			require.Nil(t, transfers)
		}
		require.LessOrEqual(t, len(transfers), 1)
		rebases, err := ExtractTokenRebased(logs)
		if err != nil {
			require.Nil(t, rebases)
		}
		require.LessOrEqual(t, len(rebases), 1)
	})
}
