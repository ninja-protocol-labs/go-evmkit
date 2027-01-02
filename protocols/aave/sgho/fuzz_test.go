package sgho

import (
	"errors"
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// go test -run '^$' -fuzz '^FuzzDepositWithPermitRoundTrip$' -fuzztime=10s ./protocols/aave/sgho
func FuzzDepositWithPermitRoundTrip(f *testing.F) {
	f.Add([]byte{0x03, 0xe8}, false)
	f.Add(make([]byte, 32), false)
	f.Add(append([]byte{0x01}, make([]byte, 32)...), false)
	f.Add(make([]byte, 33), true)
	f.Add([]byte{}, false)

	f.Fuzz(func(t *testing.T, amountRaw []byte, negative bool) {
		if len(amountRaw) > 40 {
			amountRaw = amountRaw[:40]
		}
		vault := types.MustNewAddressFromHex("0xE1753F2e00940cC31213dd92013cF019DFE4ca1d")
		receiver := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
		r, _ := new(big.Int).SetString("1111111111111111111111111111111111111111111111111111111111111111", 16)
		s, _ := new(big.Int).SetString("2222222222222222222222222222222222222222222222222222222222222222", 16)
		sig, err := types.NewSignatureFromRSV(r, s, 0)
		require.NoError(t, err)
		amount := new(big.Int).SetBytes(amountRaw)
		if negative {
			amount.Neg(amount)
		}

		err = NewDepositWithPermitRequest(vault, amount, receiver, amount, sig).Validate()
		if amount.Sign() < 0 || amount.BitLen() > 256 {
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			return
		}
		require.NoError(t, err)

		data, err := EncodeDepositWithPermit(amount, receiver, amount, sig)
		require.NoError(t, err)
		vals, err := depositWithPermitFn.DecodeCall(data)
		require.NoError(t, err)
		require.Zero(t, amount.Cmp(vals[0].(*big.Int)))
		require.True(t, vals[1].(*types.Address).Equal(receiver))
		require.Zero(t, amount.Cmp(vals[2].(*big.Int)))
	})
}

// go test -run '^$' -fuzz '^FuzzYieldCheckpointIndexAt$' -fuzztime=10s ./protocols/aave/sgho
func FuzzYieldCheckpointIndexAt(f *testing.F) {
	f.Add([]byte{0x03, 0x51, 0x6b, 0xa8, 0x89, 0x0d, 0x88, 0xfb, 0xe1, 0xaf, 0x3f, 0x58}, uint64(1798065743), uint16(441), uint64(824484), uint64(3600))
	f.Add([]byte{0x01}, uint64(0), uint16(0), uint64(0), uint64(0))
	f.Add(make([]byte, 15), uint64(1), uint16(5000), uint64(1_324_512_001), uint64(1))
	f.Add([]byte{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff}, uint64(1), uint16(65535), uint64(86400), uint64(1))

	f.Fuzz(func(t *testing.T, indexRaw []byte, lastUpdate uint64, rate uint16, elapsed uint64, later uint64) {
		if len(indexRaw) > 16 {
			indexRaw = indexRaw[:16]
		}
		lastUpdate &= 1<<40 - 1
		elapsed &= 1<<42 - 1
		later &= 1<<32 - 1
		index := new(big.Int).SetBytes(indexRaw)
		checkpoint := NewYieldCheckpoint(index, new(big.Int).SetUint64(lastUpdate), new(big.Int).SetUint64(uint64(rate)))
		at := new(big.Int).SetUint64(lastUpdate + elapsed)

		got, err := checkpoint.IndexAt(at)
		if index.BitLen() > 120 {
			require.Error(t, err)
			return
		}
		if rate == 0 {
			require.NoError(t, err)
			require.Zero(t, got.Cmp(index))
			return
		}
		if err != nil {
			require.True(t, errors.Is(err, ErrYieldIndexOverflow) || errors.Is(err, ErrValueOutOfRange), err)
			return
		}
		require.GreaterOrEqual(t, got.Cmp(index), 0)
		require.LessOrEqual(t, got.BitLen(), 120)

		next, err := checkpoint.IndexAt(new(big.Int).Add(at, new(big.Int).SetUint64(later)))
		if err == nil {
			require.GreaterOrEqual(t, next.Cmp(got), 0)
		}
	})
}

// go test -run '^$' -fuzz '^FuzzDecodersDoNotPanic$' -fuzztime=10s ./protocols/aave/sgho
func FuzzDecodersDoNotPanic(f *testing.F) {
	f.Add([]byte{})
	f.Add(make([]byte, 32))
	f.Add(make([]byte, 64))
	f.Add(append(make([]byte, 31), 0x01))
	f.Add(append([]byte{0x01}, make([]byte, 63)...))

	f.Fuzz(func(t *testing.T, data []byte) {
		for _, decode := range []func([]byte) (*big.Int, error){DecodeSupplyCap, DecodeYieldIndex, DecodeLastUpdate, DecodeDepositWithPermit} {
			if v, err := decode(data); err != nil {
				require.Nil(t, v)
			} else {
				require.LessOrEqual(t, v.BitLen(), 256)
			}
		}
		for _, decode := range []func([]byte) (*big.Int, error){DecodeTargetRate, DecodeMaxSafeRate} {
			if v, err := decode(data); err != nil {
				require.Nil(t, v)
			} else {
				require.LessOrEqual(t, v.BitLen(), 16)
			}
		}
		if v, err := DecodePendingTargetRate(data); err != nil {
			require.Nil(t, v)
		} else {
			require.LessOrEqual(t, v.Rate.BitLen(), 16)
			require.LessOrEqual(t, v.EffectiveAt.BitLen(), 40)
		}
		if v, err := DecodeGHO(data); err != nil {
			require.Nil(t, v)
		}
		if v, err := DecodeRevision(data); err != nil {
			require.Zero(t, v)
		}
		if v, err := DecodePaused(data); err != nil {
			require.False(t, v)
		}
	})
}

// go test -run '^$' -fuzz '^FuzzDecodeErrorDoesNotPanic$' -fuzztime=10s ./protocols/aave/sgho
func FuzzDecodeErrorDoesNotPanic(f *testing.F) {
	f.Add([]byte{})
	f.Add([]byte{0x6e, 0xdc, 0xc5, 0x23})
	f.Add([]byte{0x08, 0xc3, 0x79, 0xa0})
	f.Add(append([]byte{0x08, 0xc3, 0x79, 0xa0}, make([]byte, 64)...))
	f.Add([]byte{0xde, 0xad, 0xbe, 0xef, 0x00})

	f.Fuzz(func(t *testing.T, data []byte) {
		err := DecodeError(data)
		require.Error(t, err)
		if errors.Is(err, ErrUnknown) {
			return
		}
		sentinel, ok := revertErrors[[4]byte(data[:4])]
		require.True(t, ok)
		require.ErrorIs(t, err, sentinel)
	})
}

// go test -run '^$' -fuzz '^FuzzExtractEventsDoNotPanic$' -fuzztime=10s ./protocols/aave/sgho
func FuzzExtractEventsDoNotPanic(f *testing.F) {
	f.Add(uint8(0), []byte{}, make([]byte, 96))
	f.Add(uint8(1), []byte{}, make([]byte, 64))
	f.Add(uint8(2), make([]byte, 32), make([]byte, 64))
	f.Add(uint8(3), []byte{}, make([]byte, 31))

	f.Fuzz(func(t *testing.T, which uint8, topicsRaw, data []byte) {
		topic0 := []string{
			"0x5250a38a2d30d036e9551d0ffebae487372c83817a8d740854c5d4768587bf77",
			"0xa9aeed6f9e49844bdc2e29cb8d3da3c05eb6eb0f8c6ab973cffc0a6601fe0092",
			"0x9a61e8333f78bad2e6dd3a091884f2278508748ce520c24627480aa6ca00925f",
			"0x4e44c8be34d12f1b7f56b13b4bbe97e64ca37a91916f86c73412da80c21748e2",
		}[which%4]
		topics := []types.Hash{*types.MustNewHashFromHex(topic0)}
		for len(topicsRaw) >= 32 && len(topics) < 4 {
			topics = append(topics, *types.NewHashFromBytes(topicsRaw[:32]))
			topicsRaw = topicsRaw[32:]
		}
		logs := []core.Log{{Topics: topics, Data: data}}

		yields, err := ExtractYieldUpdated(logs)
		if err != nil {
			require.Nil(t, yields)
		}
		require.LessOrEqual(t, len(yields), 1)
		scheduled, err := ExtractTargetRateScheduled(logs)
		if err != nil {
			require.Nil(t, scheduled)
		}
		require.LessOrEqual(t, len(scheduled), 1)
		cancelled, err := ExtractPendingTargetRateCancelled(logs)
		if err != nil {
			require.Nil(t, cancelled)
		}
		require.LessOrEqual(t, len(cancelled), 1)
		caps, err := ExtractSupplyCapUpdated(logs)
		if err != nil {
			require.Nil(t, caps)
		}
		require.LessOrEqual(t, len(caps), 1)
	})
}
