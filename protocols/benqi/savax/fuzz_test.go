package savax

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

// go test -run '^$' -fuzz '^FuzzRequestUnlockRoundTrip$' -fuzztime=10s ./protocols/benqi/savax
func FuzzRequestUnlockRoundTrip(f *testing.F) {
	f.Add([]byte{0x0d, 0xe0, 0xb6, 0xb3, 0xa7, 0x64, 0x00, 0x00}, false)
	f.Add(make([]byte, 32), false)
	f.Add(append([]byte{0x01}, make([]byte, 32)...), false)
	f.Add([]byte{0x01}, true)
	f.Add([]byte{}, false)

	f.Fuzz(func(t *testing.T, sharesRaw []byte, negative bool) {
		if len(sharesRaw) > 40 {
			sharesRaw = sharesRaw[:40]
		}
		savax := types.MustNewAddressFromHex("0x2b2C81e08f1Af8835a78Bb2A90AE924ACE0eA4bE")
		shares := new(big.Int).SetBytes(sharesRaw)
		if negative {
			shares.Neg(shares)
		}

		err := NewSharesRequest(savax, shares).Validate()
		if shares.Sign() < 0 || shares.BitLen() > 256 {
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			return
		}
		require.NoError(t, err)

		data, err := EncodeRequestUnlock(shares)
		require.NoError(t, err)
		require.Len(t, data, 36)
		vals, err := requestUnlockFn.DecodeCall(data)
		require.NoError(t, err)
		require.Zero(t, shares.Cmp(vals[0].(*big.Int)))
	})
}

// go test -run '^$' -fuzz '^FuzzDecodeWithdrawalRequestsNeverPanics$' -fuzztime=10s ./protocols/benqi/savax
func FuzzDecodeWithdrawalRequestsNeverPanics(f *testing.F) {
	list, err := abi.Pack(abi.NewTypes(abi.Slice(abi.Tuple(abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256))), [][]any{{big.NewInt(1), big.NewInt(2), big.NewInt(3), big.NewInt(4)}})
	require.NoError(f, err)
	f.Add(list)
	f.Add(make([]byte, 64))
	f.Add([]byte{0x01})
	f.Add([]byte{})

	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) > 1024 {
			data = data[:1024]
		}
		if requests, err := DecodeWithdrawalRequests(data); err == nil {
			for i := range requests {
				require.NotNil(t, (&requests[i]).CumulativeEnd)
			}
		}
		if unlock, err := DecodeUnlockRequest(data); err == nil {
			require.NotNil(t, unlock.ShareAmount)
		}
	})
}

// go test -run '^$' -fuzz '^FuzzDecodeErrorNeverPanics$' -fuzztime=10s ./protocols/benqi/savax
func FuzzDecodeErrorNeverPanics(f *testing.F) {
	packed, err := abi.Pack(abi.NewTypes(abi.String), "WITHDRAWAL_NOT_FUNDED")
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

// go test -run '^$' -fuzz '^FuzzExtractEventsNeverPanic$' -fuzztime=10s ./protocols/benqi/savax
func FuzzExtractEventsNeverPanic(f *testing.F) {
	f.Add([]byte{0x01}, uint8(2), make([]byte, 128))
	f.Add([]byte{}, uint8(1), []byte{0x01})
	f.Add([]byte{0xff}, uint8(3), make([]byte, 64))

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
			topics[0] = *types.MustNewHashFromHex("0x7a74e1828c0c82a2b291536f39b26a8feef6e0965de2521452f2a501aa7bc6b6")
		}
		logs := []core.Log{{Address: types.MustNewAddressFromHex("0x2b2C81e08f1Af8835a78Bb2A90AE924ACE0eA4bE"), Topics: topics, Data: data}}

		if events, err := ExtractWithdrawalRequested(logs); err == nil {
			for i := range events {
				require.NotNil(t, (&events[i]).User)
			}
		}
		if events, err := ExtractSubmitted(logs); err == nil {
			require.Empty(t, events)
		}
		_, _ = ExtractWithdrawalRedeemed(logs)
		_, _ = ExtractAccrueRewards(logs)
	})
}
