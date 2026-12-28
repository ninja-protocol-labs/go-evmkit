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
		if v, err := DecodeRequestWithdrawals(data); err != nil {
			require.Nil(t, v)
		}
		if v, err := DecodeGetWithdrawalStatus(data); err != nil {
			require.Nil(t, v)
		}
		if v, err := DecodeGetClaimableEther(data); err != nil {
			require.Nil(t, v)
		}
		if v, err := DecodeFindCheckpointHints(data); err != nil {
			require.Nil(t, v)
		}
		if v, err := DecodeIsPaused(data); err != nil {
			require.False(t, v)
		}
		if v, err := DecodeWSTETH(data); err != nil {
			require.Nil(t, v)
		}
	})
}

// go test -run '^$' -fuzz '^FuzzDecodeErrorDoesNotPanic$' -fuzztime=10s ./protocols/lido
func FuzzDecodeErrorDoesNotPanic(f *testing.F) {
	f.Add([]byte{})
	f.Add([]byte{0x08, 0xc3, 0x79, 0xa0})
	f.Add(append([]byte{0x08, 0xc3, 0x79, 0xa0}, make([]byte, 64)...))
	f.Add([]byte{0xb8, 0x9b, 0x87, 0xc8})
	f.Add(append([]byte{0x23, 0x29, 0x5f, 0x0e}, make([]byte, 64)...))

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
		for _, sentinel := range withdrawalQueueErrors {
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
	f.Add(uint8(3), make([]byte, 96), make([]byte, 64))
	f.Add(uint8(4), make([]byte, 64), make([]byte, 96))
	f.Add(uint8(5), make([]byte, 96), make([]byte, 32))

	f.Fuzz(func(t *testing.T, which uint8, topicsRaw, data []byte) {
		topic0 := []string{
			"0x96a25c8ce0baabc1fdefd93e9ed25d8e092a3332f3aa9a41722b5697231d1d1a",
			"0x9d9c909296d9c674451c0c24f02cb64981eb3b727f99865939192f880a755dcb",
			"0xff08c3ef606d198e316ef5b822193c489965899eb4e3c248cea1a4626c3eda50",
			"0xf0cb471f23fb74ea44b8252eb1881a2dca546288d9f6e90d1a0e82fe0ed342ab",
			"0x197874c72af6a06fb0aa4fab45fd39c7cb61ac0992159872dc3295207da7e9eb",
			"0x6ad26c5e238e7d002799f9a5db07e81ef14e37386ae03496d7a7ef04713e145b",
		}[which%6]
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
		requested, err := ExtractWithdrawalRequested(logs)
		if err != nil {
			require.Nil(t, requested)
		}
		require.LessOrEqual(t, len(requested), 1)
		finalized, err := ExtractWithdrawalsFinalized(logs)
		if err != nil {
			require.Nil(t, finalized)
		}
		require.LessOrEqual(t, len(finalized), 1)
		claimed, err := ExtractWithdrawalClaimed(logs)
		if err != nil {
			require.Nil(t, claimed)
		}
		require.LessOrEqual(t, len(claimed), 1)
	})
}

// go test -run '^$' -fuzz '^FuzzRequestWithdrawalsRoundTrip$' -fuzztime=10s ./protocols/lido
func FuzzRequestWithdrawalsRoundTrip(f *testing.F) {
	f.Add([]byte{0x03, 0xe8}, []byte{0x07, 0xd0}, []byte{0xbe, 0xef}, uint8(2), false)
	f.Add(make([]byte, 33), []byte{}, make([]byte, 20), uint8(1), true)
	f.Add([]byte{}, []byte{}, []byte{}, uint8(0), false)

	f.Fuzz(func(t *testing.T, firstRaw, secondRaw, ownerRaw []byte, count uint8, negative bool) {
		if len(firstRaw) > 40 {
			firstRaw = firstRaw[:40]
		}
		if len(secondRaw) > 32 {
			secondRaw = secondRaw[:32]
		}
		if len(ownerRaw) > 20 {
			ownerRaw = ownerRaw[:20]
		}
		queue := types.MustNewAddressFromHex("0x889edC2eDab5f40e902b864aD4d7AdE8E412F9B1")
		owner := types.NewAddressFromBytes(ownerRaw)
		first := new(big.Int).SetBytes(firstRaw)
		if negative {
			first.Neg(first)
		}
		amounts := []*big.Int{first, new(big.Int).SetBytes(secondRaw)}[:count%3]

		err := NewRequestWithdrawalsRequest(queue, amounts, owner).Validate()
		if len(amounts) == 0 || first.Sign() < 0 || first.BitLen() > 256 {
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			return
		}
		require.NoError(t, err)

		calldata, err := EncodeRequestWithdrawals(amounts, owner)
		require.NoError(t, err)
		vals, err := requestWithdrawalsFn.DecodeCall(calldata)
		require.NoError(t, err)
		decoded := vals[0].([]any)
		require.Len(t, decoded, len(amounts))
		for i := range amounts {
			require.Zero(t, amounts[i].Cmp(decoded[i].(*big.Int)))
		}
		require.True(t, owner.Equal(vals[1].(*types.Address)))

		wst, err := EncodeRequestWithdrawalsWstETH(amounts, owner)
		require.NoError(t, err)
		require.Equal(t, calldata[4:], wst[4:])
	})
}

// go test -run '^$' -fuzz '^FuzzClaimWithdrawalsRequestRoundTrip$' -fuzztime=10s ./protocols/lido
func FuzzClaimWithdrawalsRequestRoundTrip(f *testing.F) {
	f.Add([]byte{0x07}, []byte{0x03}, uint8(1), uint8(1), []byte{0xbe, 0xef})
	f.Add(make([]byte, 33), []byte{}, uint8(2), uint8(1), make([]byte, 20))
	f.Add([]byte{}, []byte{}, uint8(0), uint8(0), []byte{})

	f.Fuzz(func(t *testing.T, idRaw, hintRaw []byte, ids, hints uint8, recipientRaw []byte) {
		if len(idRaw) > 40 {
			idRaw = idRaw[:40]
		}
		if len(hintRaw) > 32 {
			hintRaw = hintRaw[:32]
		}
		if len(recipientRaw) > 20 {
			recipientRaw = recipientRaw[:20]
		}
		queue := types.MustNewAddressFromHex("0x889edC2eDab5f40e902b864aD4d7AdE8E412F9B1")
		recipient := types.NewAddressFromBytes(recipientRaw)
		id := new(big.Int).SetBytes(idRaw)
		hint := new(big.Int).SetBytes(hintRaw)
		requestIDs := []*big.Int{id, id, id}[:ids%4]
		hintList := []*big.Int{hint, hint, hint}[:hints%4]

		err := NewClaimWithdrawalsToRequest(queue, requestIDs, hintList, recipient).Validate()
		if len(requestIDs) == 0 || len(hintList) != len(requestIDs) || id.BitLen() > 256 {
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			require.ErrorIs(t, NewClaimWithdrawalsRequest(queue, requestIDs, hintList).Validate(), bind.ErrInvalidRequest)
			return
		}
		require.NoError(t, err)
		require.NoError(t, NewClaimWithdrawalsRequest(queue, requestIDs, hintList).Validate())

		calldata, err := EncodeClaimWithdrawalsTo(requestIDs, hintList, recipient)
		require.NoError(t, err)
		vals, err := claimWithdrawalsToFn.DecodeCall(calldata)
		require.NoError(t, err)
		decodedIDs := vals[0].([]any)
		decodedHints := vals[1].([]any)
		require.Len(t, decodedIDs, len(requestIDs))
		require.Len(t, decodedHints, len(hintList))
		for i := range requestIDs {
			require.Zero(t, id.Cmp(decodedIDs[i].(*big.Int)))
			require.Zero(t, hint.Cmp(decodedHints[i].(*big.Int)))
		}
		require.True(t, recipient.Equal(vals[2].(*types.Address)))
	})
}
