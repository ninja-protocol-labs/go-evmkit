package kinetiq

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

// go test -run '^$' -fuzz '^FuzzInstantUnstakeRoundTrip$' -fuzztime=10s ./protocols/kinetiq
func FuzzInstantUnstakeRoundTrip(f *testing.F) {
	f.Add([]byte{0x45, 0x63, 0x91, 0x82, 0x44, 0xf4, 0x00, 0x00}, []byte{0x01}, false)
	f.Add(make([]byte, 32), []byte{}, false)
	f.Add(append([]byte{0x01}, make([]byte, 32)...), []byte{0x01}, false)
	f.Add([]byte{0x01}, []byte{0x02}, true)

	f.Fuzz(func(t *testing.T, amountRaw, minRaw []byte, negative bool) {
		if len(amountRaw) > 40 {
			amountRaw = amountRaw[:40]
		}
		if len(minRaw) > 40 {
			minRaw = minRaw[:40]
		}
		manager := types.MustNewAddressFromHex("0x393D0B87Ed38fc779FD9611144aE649BA6082109")
		amount := new(big.Int).SetBytes(amountRaw)
		if negative {
			amount.Neg(amount)
		}
		minOut := new(big.Int).SetBytes(minRaw)

		err := NewInstantUnstakeRequest(manager, amount, minOut).Validate()
		if amount.Sign() < 0 || amount.BitLen() > 256 || minOut.BitLen() > 256 {
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			return
		}
		require.NoError(t, err)

		data, err := EncodeInstantUnstake(amount, minOut)
		require.NoError(t, err)
		require.Len(t, data, 68)
		vals, err := instantUnstakeFn.DecodeCall(data)
		require.NoError(t, err)
		require.Zero(t, amount.Cmp(vals[0].(*big.Int)))
		require.Zero(t, minOut.Cmp(vals[1].(*big.Int)))
	})
}

// go test -run '^$' -fuzz '^FuzzBatchConfirmRoundTrip$' -fuzztime=10s ./protocols/kinetiq
func FuzzBatchConfirmRoundTrip(f *testing.F) {
	f.Add([]byte{0x01, 0x02, 0x03}, uint8(3))
	f.Add([]byte{}, uint8(1))
	f.Add(make([]byte, 64), uint8(8))

	f.Fuzz(func(t *testing.T, raw []byte, count uint8) {
		if len(raw) > 32 {
			raw = raw[:32]
		}
		n := int(count%8) + 1
		ids := make([]*big.Int, n)
		for i := range ids {
			ids[i] = new(big.Int).SetBytes(raw[i*len(raw)/n : (i+1)*len(raw)/n])
		}
		manager := types.MustNewAddressFromHex("0x393D0B87Ed38fc779FD9611144aE649BA6082109")
		require.NoError(t, NewBatchConfirmWithdrawalsRequest(manager, ids).Validate())

		data, err := EncodeBatchConfirmWithdrawals(ids)
		require.NoError(t, err)
		require.Len(t, data, 4+64+32*n)
		vals, err := batchConfirmWithdrawalsFn.DecodeCall(data)
		require.NoError(t, err)
		decoded, ok := vals[0].([]any)
		require.True(t, ok)
		require.Len(t, decoded, n)
		for i := range ids {
			require.Zero(t, ids[i].Cmp(decoded[i].(*big.Int)))
		}
	})
}

// go test -run '^$' -fuzz '^FuzzDecodeReturnsNeverPanic$' -fuzztime=10s ./protocols/kinetiq
func FuzzDecodeReturnsNeverPanic(f *testing.F) {
	request, err := abi.Pack(abi.NewTypes(abi.Tuple(abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256)), []any{big.NewInt(1), big.NewInt(2), big.NewInt(3), big.NewInt(4), big.NewInt(5)})
	require.NoError(f, err)
	f.Add(request)
	f.Add(make([]byte, 128))
	f.Add([]byte{0x01})
	f.Add([]byte{})

	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) > 1024 {
			data = data[:1024]
		}
		if withdrawal, err := DecodeWithdrawalRequest(data); err == nil {
			require.NotNil(t, withdrawal.Timestamp)
		}
		if quote, err := DecodePreviewInstantUnstake(data); err == nil {
			require.NotNil(t, quote.FeeRateBps)
		}
		if pool, err := DecodeInstantUnstakePool(data); err == nil {
			require.NotNil(t, pool)
		}
	})
}

// go test -run '^$' -fuzz '^FuzzDecodeErrorNeverPanics$' -fuzztime=10s ./protocols/kinetiq
func FuzzDecodeErrorNeverPanics(f *testing.F) {
	f.Add([]byte{0x86, 0x0b, 0x82, 0xa9})
	f.Add([]byte{0x27, 0x60, 0x30, 0xb5, 0xde, 0xad})
	f.Add([]byte{0x08, 0xc3, 0x79, 0xa0})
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
		require.GreaterOrEqual(t, len(data), 4)
		require.Contains(t, revertErrors, abi.Selector(data[:4]))
	})
}

// go test -run '^$' -fuzz '^FuzzExtractEventsNeverPanic$' -fuzztime=10s ./protocols/kinetiq
func FuzzExtractEventsNeverPanic(f *testing.F) {
	f.Add([]byte{0x01}, uint8(4), make([]byte, 96))
	f.Add([]byte{}, uint8(1), []byte{0x01})
	f.Add([]byte{0xff}, uint8(2), make([]byte, 224))

	f.Fuzz(func(t *testing.T, topicRaw []byte, count uint8, data []byte) {
		if len(data) > 512 {
			data = data[:512]
		}
		n := int(count % 5)
		topics := make([]types.Hash, n)
		for i := range topics {
			(&topics[i]).SetBytes(topicRaw)
		}
		if n > 0 {
			topics[0] = *types.MustNewHashFromHex("0xbf9e917c1f92e31fa45b297f9a8c22993a560478bbb765b3fc430d7fa62e083c")
		}
		logs := []core.Log{{Address: types.MustNewAddressFromHex("0x393D0B87Ed38fc779FD9611144aE649BA6082109"), Topics: topics, Data: data}}

		if events, err := ExtractWithdrawalQueued(logs); err == nil {
			for i := range events {
				require.NotNil(t, (&events[i]).WithdrawalID)
			}
		}
		if events, err := ExtractStakeReceived(logs); err == nil {
			require.Empty(t, events)
		}
		_, _ = ExtractWithdrawalConfirmed(logs)
		_, _ = ExtractInstantUnstakeExecuted(logs)
	})
}
