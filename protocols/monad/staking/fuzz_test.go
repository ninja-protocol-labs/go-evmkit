package staking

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

// go test -run '^$' -fuzz '^FuzzUndelegateRoundTrip$' -fuzztime=10s ./protocols/monad/staking
func FuzzUndelegateRoundTrip(f *testing.F) {
	f.Add(uint64(1), []byte{0x0d, 0xe0, 0xb6, 0xb3, 0xa7, 0x64, 0x00, 0x00}, false, uint8(0))
	f.Add(uint64(0), make([]byte, 32), false, uint8(255))
	f.Add(^uint64(0), append([]byte{0x01}, make([]byte, 32)...), false, uint8(7))
	f.Add(uint64(9), []byte{0x01}, true, uint8(1))

	f.Fuzz(func(t *testing.T, validatorID uint64, amountRaw []byte, negative bool, withdrawID uint8) {
		if len(amountRaw) > 40 {
			amountRaw = amountRaw[:40]
		}
		amount := new(big.Int).SetBytes(amountRaw)
		if negative {
			amount.Neg(amount)
		}
		req := NewUndelegateRequest(types.MustNewAddressFromHex("0x0000000000000000000000000000000000001000"), validatorID, amount, withdrawID)

		err := req.Validate()
		if amount.Sign() < 0 || amount.BitLen() > 256 {
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			return
		}
		require.NoError(t, err)

		data, err := EncodeUndelegate(req.ValidatorID, req.Amount, req.WithdrawID)
		require.NoError(t, err)
		require.Len(t, data, 100)
		vals, err := undelegateFn.DecodeCall(data)
		require.NoError(t, err)
		require.Equal(t, validatorID, vals[0])
		require.Zero(t, amount.Cmp(vals[1].(*big.Int)))
		require.Equal(t, withdrawID, vals[2])
	})
}

// go test -run '^$' -fuzz '^FuzzDecodePagesNeverPanic$' -fuzztime=10s ./protocols/monad/staking
func FuzzDecodePagesNeverPanic(f *testing.F) {
	set, err := abi.Pack(abi.NewTypes(abi.Bool, abi.Uint32, abi.Slice(abi.Uint64)), false, uint32(100), []uint64{1, 2})
	require.NoError(f, err)
	f.Add(set)
	f.Add(make([]byte, 96))
	f.Add([]byte{0x01})
	f.Add([]byte{})

	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) > 1024 {
			data = data[:1024]
		}
		if page, err := DecodeValidatorSetPage(data); err == nil {
			require.NotNil(t, page.ValidatorIDs)
		}
		if page, err := DecodeDelegations(data); err == nil {
			require.NotNil(t, page.ValidatorIDs)
		}
		if page, err := DecodeDelegators(data); err == nil {
			for i := range page.Delegators {
				require.NotNil(t, page.Delegators[i])
			}
		}
		if v, err := DecodeValidator(data); err == nil {
			require.NotNil(t, v.AuthAddress)
		}
		_, _ = DecodeDelegator(data)
		_, _ = DecodeWithdrawal(data)
	})
}

// go test -run '^$' -fuzz '^FuzzDecodeErrorNeverPanics$' -fuzztime=10s ./protocols/monad/staking
func FuzzDecodeErrorNeverPanics(f *testing.F) {
	f.Add([]byte("withdrawal not ready"))
	f.Add([]byte("insufficient stake "))
	f.Add([]byte{0xde, 0xad, 0xbe, 0xef})
	f.Add([]byte{})

	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) > 1024 {
			data = data[:1024]
		}
		err := DecodeError(data)
		require.Error(t, err)
		if errors.Is(err, ErrUnknown) {
			require.NotContains(t, revertReasons, string(data))
			return
		}
		require.Contains(t, revertReasons, string(data))
	})
}

// go test -run '^$' -fuzz '^FuzzExtractEventsNeverPanic$' -fuzztime=10s ./protocols/monad/staking
func FuzzExtractEventsNeverPanic(f *testing.F) {
	f.Add([]byte{0x09}, uint8(3), make([]byte, 96))
	f.Add([]byte{}, uint8(1), []byte{0x01})
	f.Add([]byte{0xff}, uint8(2), make([]byte, 64))

	f.Fuzz(func(t *testing.T, topicRaw []byte, count uint8, data []byte) {
		if len(data) > 512 {
			data = data[:512]
		}
		n := int(count % 4)
		topics := make([]types.Hash, n)
		for i := range topics {
			(&topics[i]).SetBytes(topicRaw)
		}
		if n > 0 {
			topics[0] = *types.MustNewHashFromHex("0x3e53c8b91747e1b72a44894db10f2a45fa632b161fdcdd3a17bd6be5482bac62")
		}
		logs := []core.Log{{Address: types.MustNewAddressFromHex("0x0000000000000000000000000000000000001000"), Topics: topics, Data: data}}

		if events, err := ExtractUndelegate(logs); err == nil {
			for i := range events {
				require.NotNil(t, (&events[i]).Delegator)
			}
		}
		if events, err := ExtractDelegate(logs); err == nil {
			require.Empty(t, events)
		}
		_, _ = ExtractWithdraw(logs)
		_, _ = ExtractEpochChanged(logs)
	})
}
