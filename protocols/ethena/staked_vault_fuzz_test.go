package ethena

import (
	"errors"
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// go test -run '^$' -fuzz '^FuzzCooldownRequestsRoundTrip$' -fuzztime=10s ./protocols/ethena
func FuzzCooldownRequestsRoundTrip(f *testing.F) {
	f.Add([]byte{0x03, 0xe8}, []byte{0xde, 0xad}, false)
	f.Add(make([]byte, 33), make([]byte, 20), true)
	f.Add([]byte{}, []byte{}, false)

	f.Fuzz(func(t *testing.T, amountRaw, receiverRaw []byte, negative bool) {
		if len(amountRaw) > 40 {
			amountRaw = amountRaw[:40]
		}
		if len(receiverRaw) > 20 {
			receiverRaw = receiverRaw[:20]
		}
		susde := types.MustNewAddressFromHex("0x9D39A5DE30e57443BfF2A8307A4256c8797A3497")
		receiver := types.NewAddressFromBytes(receiverRaw)
		amount := new(big.Int).SetBytes(amountRaw)
		if negative {
			amount.Neg(amount)
		}

		require.NoError(t, NewUnstakeRequest(susde, receiver).Validate())
		unstake, err := EncodeUnstake(receiver)
		require.NoError(t, err)
		vals, err := unstakeFn.DecodeCall(unstake)
		require.NoError(t, err)
		require.True(t, receiver.Equal(vals[0].(*types.Address)))

		assetsErr := NewCooldownAssetsRequest(susde, amount).Validate()
		sharesErr := NewCooldownSharesRequest(susde, amount).Validate()
		if amount.Sign() < 0 || amount.BitLen() > 256 {
			require.ErrorIs(t, assetsErr, bind.ErrInvalidRequest)
			require.ErrorIs(t, sharesErr, bind.ErrInvalidRequest)
			return
		}
		require.NoError(t, assetsErr)
		require.NoError(t, sharesErr)

		assets, err := EncodeCooldownAssets(amount)
		require.NoError(t, err)
		vals, err = cooldownAssetsFn.DecodeCall(assets)
		require.NoError(t, err)
		require.Zero(t, amount.Cmp(vals[0].(*big.Int)))

		shares, err := EncodeCooldownShares(amount)
		require.NoError(t, err)
		vals, err = cooldownSharesFn.DecodeCall(shares)
		require.NoError(t, err)
		require.Zero(t, amount.Cmp(vals[0].(*big.Int)))
	})
}

// go test -run '^$' -fuzz '^FuzzDecodersDoNotPanic$' -fuzztime=10s ./protocols/ethena
func FuzzDecodersDoNotPanic(f *testing.F) {
	f.Add([]byte{})
	f.Add(make([]byte, 32))
	f.Add(make([]byte, 64))
	f.Add(append(make([]byte, 31), 0x80))

	f.Fuzz(func(t *testing.T, data []byte) {
		if v, err := DecodeCooldownAssets(data); err != nil {
			require.Nil(t, v)
		}
		if v, err := DecodeCooldownShares(data); err != nil {
			require.Nil(t, v)
		}
		if v, err := DecodeCooldowns(data); err != nil {
			require.Nil(t, v)
		} else {
			require.LessOrEqual(t, v.CooldownEnd.BitLen(), 104)
			require.LessOrEqual(t, v.UnderlyingAmount.BitLen(), 152)
		}
		if v, err := DecodeCooldownDuration(data); err != nil {
			require.Nil(t, v)
		} else {
			require.LessOrEqual(t, v.BitLen(), 24)
		}
		if v, err := DecodeMaxCooldownDuration(data); err != nil {
			require.Nil(t, v)
		}
		if v, err := DecodeSilo(data); err != nil {
			require.Nil(t, v)
		}
		if v, err := DecodeGetUnvestedAmount(data); err != nil {
			require.Nil(t, v)
		}
		if v, err := DecodeVestingAmount(data); err != nil {
			require.Nil(t, v)
		}
		if v, err := DecodeLastDistributionTimestamp(data); err != nil {
			require.Nil(t, v)
		}
	})
}

// go test -run '^$' -fuzz '^FuzzDecodeErrorDoesNotPanic$' -fuzztime=10s ./protocols/ethena
func FuzzDecodeErrorDoesNotPanic(f *testing.F) {
	f.Add([]byte{})
	f.Add([]byte{0x08, 0xc3, 0x79, 0xa0})
	f.Add(append([]byte{0x08, 0xc3, 0x79, 0xa0}, make([]byte, 64)...))
	f.Add([]byte{0xf5, 0x0a, 0x3b, 0x52})
	f.Add([]byte{0xe8, 0xeb, 0xb0, 0x9a, 0x00})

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
		for _, sentinel := range revertErrors {
			found = found || errors.Is(err, sentinel)
		}
		require.True(t, found)
	})
}

// go test -run '^$' -fuzz '^FuzzExtractEventsDoNotPanic$' -fuzztime=10s ./protocols/ethena
func FuzzExtractEventsDoNotPanic(f *testing.F) {
	f.Add(uint8(0), []byte{}, make([]byte, 32))
	f.Add(uint8(1), []byte{}, make([]byte, 64))
	f.Add(uint8(1), make([]byte, 32), []byte{})

	f.Fuzz(func(t *testing.T, which uint8, topicsRaw, data []byte) {
		topic0 := []string{
			"0xbb28dd7cd6be6f61828ea9158a04c5182c716a946a6d2f31f4864edb87471aa6",
			"0x180eacdf7dbaeecaa983d93173b4285db2f2c0de0044697e1f932bbbb73dcaa6",
		}[which%2]
		topics := []types.Hash{*types.MustNewHashFromHex(topic0)}
		for len(topicsRaw) >= 32 && len(topics) < 4 {
			topics = append(topics, *types.NewHashFromBytes(topicsRaw[:32]))
			topicsRaw = topicsRaw[32:]
		}
		logs := []core.Log{{Topics: topics, Data: data}}

		rewards, err := ExtractRewardsReceived(logs)
		if err != nil {
			require.Nil(t, rewards)
		}
		require.LessOrEqual(t, len(rewards), 1)
		updates, err := ExtractCooldownDurationUpdated(logs)
		if err != nil {
			require.Nil(t, updates)
		}
		require.LessOrEqual(t, len(updates), 1)
	})
}
