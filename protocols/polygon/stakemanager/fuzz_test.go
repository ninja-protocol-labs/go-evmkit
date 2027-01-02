package stakemanager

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

// go test -run '^$' -fuzz '^FuzzBuyVoucherRoundTrip$' -fuzztime=10s ./protocols/polygon/stakemanager
func FuzzBuyVoucherRoundTrip(f *testing.F) {
	f.Add([]byte{0x0d, 0xe0, 0xb6, 0xb3, 0xa7, 0x64, 0x00, 0x00}, []byte{0x01}, false)
	f.Add(make([]byte, 32), []byte{}, false)
	f.Add(append([]byte{0x01}, make([]byte, 32)...), []byte{0x01}, false)
	f.Add([]byte{0x01}, []byte{0x02}, true)
	f.Add([]byte{}, []byte{}, false)

	f.Fuzz(func(t *testing.T, amountRaw []byte, minRaw []byte, negative bool) {
		if len(amountRaw) > 40 {
			amountRaw = amountRaw[:40]
		}
		if len(minRaw) > 40 {
			minRaw = minRaw[:40]
		}
		share := types.MustNewAddressFromHex("0x13239ae75da684c73C23712B7Da385D130D3EAa1")
		amount := new(big.Int).SetBytes(amountRaw)
		if negative {
			amount.Neg(amount)
		}
		minShares := new(big.Int).SetBytes(minRaw)

		err := NewBuyVoucherRequest(share, amount, minShares).Validate()
		if amount.Sign() < 0 || amount.BitLen() > 256 || minShares.BitLen() > 256 {
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			return
		}
		require.NoError(t, err)

		data, err := EncodeBuyVoucherPOL(amount, minShares)
		require.NoError(t, err)
		require.Len(t, data, 68)
		vals, err := buyVoucherPOLFn.DecodeCall(data)
		require.NoError(t, err)
		require.Zero(t, amount.Cmp(vals[0].(*big.Int)))
		require.Zero(t, minShares.Cmp(vals[1].(*big.Int)))
	})
}

// go test -run '^$' -fuzz '^FuzzPermitRoundTrip$' -fuzztime=10s ./protocols/polygon/stakemanager
func FuzzPermitRoundTrip(f *testing.F) {
	f.Add([]byte{0x01}, []byte{0x11}, []byte{0x22}, byte(0))
	f.Add(make([]byte, 32), make([]byte, 32), make([]byte, 32), byte(1))
	f.Add([]byte{}, []byte{}, []byte{}, byte(2))

	f.Fuzz(func(t *testing.T, deadlineRaw []byte, rRaw []byte, sRaw []byte, v byte) {
		if len(deadlineRaw) > 40 {
			deadlineRaw = deadlineRaw[:40]
		}
		if len(rRaw) > 32 {
			rRaw = rRaw[:32]
		}
		if len(sRaw) > 32 {
			sRaw = sRaw[:32]
		}
		deadline := new(big.Int).SetBytes(deadlineRaw)
		sig, err := types.NewSignatureFromRSV(new(big.Int).SetBytes(rRaw), new(big.Int).SetBytes(sRaw), v)
		if v > 1 {
			require.Error(t, err)
			return
		}
		if err != nil {
			return
		}

		data, err := EncodeBuyVoucherWithPermit(big.NewInt(1), big.NewInt(0), deadline, sig)
		if sig.IsZero() {
			require.Error(t, err)
			return
		}
		if deadline.BitLen() > 256 {
			require.Error(t, err)
			return
		}
		require.NoError(t, err)
		vals, err := buyVoucherWithPermitFn.DecodeCall(data)
		require.NoError(t, err)
		require.Zero(t, deadline.Cmp(vals[2].(*big.Int)))
		require.Equal(t, v+27, vals[3].(uint8))
	})
}

// go test -run '^$' -fuzz '^FuzzDecodeStructsNeverPanic$' -fuzztime=10s ./protocols/polygon/stakemanager
func FuzzDecodeStructsNeverPanic(f *testing.F) {
	pair, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint256), big.NewInt(1), big.NewInt(2))
	require.NoError(f, err)
	f.Add(pair)
	f.Add(make([]byte, 13*32))
	f.Add([]byte{0x01})
	f.Add([]byte{})

	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) > 1024 {
			data = data[:1024]
		}
		if v, err := DecodeValidator(data); err == nil {
			require.NotNil(t, v.Signer)
			require.NotNil(t, v.ContractAddress)
		}
		if v, err := DecodeUnbond(data); err == nil {
			require.NotNil(t, v.Shares)
		}
		if v, err := DecodeRestakePOL(data); err == nil {
			require.NotNil(t, v.Reward)
		}
		if v, err := DecodeStakeAndRewards(data); err == nil {
			require.NotNil(t, v.LiquidRewards)
		}
	})
}

// go test -run '^$' -fuzz '^FuzzDecodeErrorNeverPanics$' -fuzztime=10s ./protocols/polygon/stakemanager
func FuzzDecodeErrorNeverPanics(f *testing.F) {
	packed, err := abi.Pack(abi.NewTypes(abi.String), "Too much slippage")
	require.NoError(f, err)
	f.Add(append([]byte{0x08, 0xc3, 0x79, 0xa0}, packed...))
	f.Add([]byte{0x08, 0xc3, 0x79, 0xa0})
	f.Add([]byte{0xde, 0xad, 0xbe, 0xef})
	f.Add([]byte{})

	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) > 1024 {
			data = data[:1024]
		}
		err := DecodeError(data)
		require.Error(t, err)
		if errors.Is(err, ErrUnknown) {
			return
		}
		reason, derr := abi.DecodeRevert(data)
		require.NoError(t, derr)
		require.Contains(t, revertReasons, reason)
	})
}

// go test -run '^$' -fuzz '^FuzzExtractEventsNeverPanic$' -fuzztime=10s ./protocols/polygon/stakemanager
func FuzzExtractEventsNeverPanic(f *testing.F) {
	f.Add([]byte{0xc9, 0xaf, 0xff, 0x09}, uint8(4), []byte{})
	f.Add([]byte{0x50, 0x2f, 0x5a, 0x66}, uint8(4), make([]byte, 64))
	f.Add([]byte{}, uint8(0), []byte{0x01})

	f.Fuzz(func(t *testing.T, topicRaw []byte, count uint8, data []byte) {
		if len(data) > 512 {
			data = data[:512]
		}
		n := int(count % 6)
		topics := make([]types.Hash, n)
		for i := range topics {
			(&topics[i]).SetBytes(topicRaw)
		}
		if n > 0 {
			topics[0] = *types.MustNewHashFromHex("0xc9afff0972d33d68c8d330fe0ebd0e9f54491ad8c59ae17330a9206f280f0865")
		}
		logs := []core.Log{{Address: types.MustNewAddressFromHex("0xa59C847Bd5aC0172Ff4FE912C5d29E5A71A7512B"), Topics: topics, Data: data}}

		if events, err := ExtractShareMinted(logs); err == nil {
			for i := range events {
				require.NotNil(t, (&events[i]).User)
			}
		}
		if events, err := ExtractShareBurnedWithID(logs); err == nil {
			require.Empty(t, events)
		}
		_, _ = ExtractSharesTransfer(logs)
		_, _ = ExtractUpdateCommissionRate(logs)
	})
}
