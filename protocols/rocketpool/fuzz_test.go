package rocketpool

import (
	"errors"
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// go test -run '^$' -fuzz '^FuzzAmountRequestsRoundTrip$' -fuzztime=10s ./protocols/rocketpool
func FuzzAmountRequestsRoundTrip(f *testing.F) {
	f.Add([]byte{0x03, 0xe8}, "rocketDepositPool", false)
	f.Add(make([]byte, 33), "", true)
	f.Add([]byte{}, "rocketTokenRETH", false)

	f.Fuzz(func(t *testing.T, amountRaw []byte, name string, negative bool) {
		if len(amountRaw) > 40 {
			amountRaw = amountRaw[:40]
		}
		pool := types.MustNewAddressFromHex("0xCE15294273CFb9D9b628F4D61636623decDF4fdC")
		reth := types.MustNewAddressFromHex("0xae78736Cd615f374D3085123A210448E74Fc6393")
		amount := new(big.Int).SetBytes(amountRaw)
		if negative {
			amount.Neg(amount)
		}

		key := ContractAddressKey(name)
		getAddress, err := EncodeGetAddress(key)
		require.NoError(t, err)
		vals, err := getAddressFn.DecodeCall(getAddress)
		require.NoError(t, err)
		require.Equal(t, key[:], vals[0])

		depositErr := NewDepositRequest(pool, amount).Validate()
		burnErr := NewBurnRequest(reth, amount).Validate()
		ethErr := NewEthAmountRequest(reth, amount).Validate()
		rethErr := NewRethAmountRequest(reth, amount).Validate()
		if amount.Sign() < 0 || amount.BitLen() > 256 {
			require.ErrorIs(t, depositErr, bind.ErrInvalidRequest)
			require.ErrorIs(t, burnErr, bind.ErrInvalidRequest)
			require.ErrorIs(t, ethErr, bind.ErrInvalidRequest)
			require.ErrorIs(t, rethErr, bind.ErrInvalidRequest)
			return
		}
		require.NoError(t, depositErr)
		require.NoError(t, burnErr)
		require.NoError(t, ethErr)
		require.NoError(t, rethErr)

		for _, tc := range []struct {
			encode func(*big.Int) ([]byte, error)
			decode func([]byte) ([]any, error)
		}{
			{EncodeBurn, burnFn.DecodeCall},
			{EncodeGetEthValue, getEthValueFn.DecodeCall},
			{EncodeGetRethValue, getRethValueFn.DecodeCall},
		} {
			data, err := tc.encode(amount)
			require.NoError(t, err)
			vals, err := tc.decode(data)
			require.NoError(t, err)
			require.Zero(t, amount.Cmp(vals[0].(*big.Int)))
		}
	})
}

// go test -run '^$' -fuzz '^FuzzDecodersDoNotPanic$' -fuzztime=10s ./protocols/rocketpool
func FuzzDecodersDoNotPanic(f *testing.F) {
	f.Add([]byte{})
	f.Add(make([]byte, 32))
	f.Add(append(make([]byte, 31), 0x01))
	f.Add(append(make([]byte, 31), 0x80))

	f.Fuzz(func(t *testing.T, data []byte) {
		for _, decode := range []func([]byte) (*big.Int, error){
			DecodeGetBalance,
			DecodeGetExcessBalance,
			DecodeGetMaximumDepositAmount,
			DecodeGetEthValue,
			DecodeGetRethValue,
			DecodeGetExchangeRate,
			DecodeGetTotalCollateral,
			DecodeGetCollateralRate,
			DecodeGetMinimumDeposit,
			DecodeGetMaximumDepositPoolSize,
			DecodeGetDepositFee,
		} {
			if v, err := decode(data); err != nil {
				require.Nil(t, v)
			} else {
				require.LessOrEqual(t, v.BitLen(), 256)
			}
		}
		if v, err := DecodeGetAddress(data); err != nil {
			require.Nil(t, v)
		}
		if v, err := DecodeGetDepositEnabled(data); err != nil {
			require.False(t, v)
		}
		if v, err := DecodeGetAssignDepositsEnabled(data); err != nil {
			require.False(t, v)
		}
	})
}

// go test -run '^$' -fuzz '^FuzzDecodeErrorDoesNotPanic$' -fuzztime=10s ./protocols/rocketpool
func FuzzDecodeErrorDoesNotPanic(f *testing.F) {
	f.Add([]byte{})
	f.Add([]byte{0x08, 0xc3, 0x79, 0xa0})
	f.Add(append([]byte{0x08, 0xc3, 0x79, 0xa0}, make([]byte, 64)...))
	f.Add([]byte{0xde, 0xad, 0xbe, 0xef, 0x00})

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

// go test -run '^$' -fuzz '^FuzzExtractEventsDoNotPanic$' -fuzztime=10s ./protocols/rocketpool
func FuzzExtractEventsDoNotPanic(f *testing.F) {
	f.Add(uint8(0), make([]byte, 32), make([]byte, 64))
	f.Add(uint8(1), make([]byte, 32), make([]byte, 96))
	f.Add(uint8(2), []byte{}, make([]byte, 96))

	f.Fuzz(func(t *testing.T, which uint8, topicsRaw, data []byte) {
		topic0 := []string{
			"0x7aa1a8eb998c779420645fc14513bf058edb347d95c2fc2e6845bdc22f888631",
			"0x6155cfd0fd028b0ca77e8495a60cbe563e8bce8611f0aad6fedbdaafc05d44a2",
			"0x19783b34589160c168487dc7f9c51ae0bcefe67a47d6708fba90f6ce0366d3d1",
		}[which%3]
		topics := []types.Hash{*types.MustNewHashFromHex(topic0)}
		for len(topicsRaw) >= 32 && len(topics) < 4 {
			topics = append(topics, *types.NewHashFromBytes(topicsRaw[:32]))
			topicsRaw = topicsRaw[32:]
		}
		logs := []core.Log{{Topics: topics, Data: data}}

		deposits, err := ExtractDepositReceived(logs)
		if err != nil {
			require.Nil(t, deposits)
		}
		require.LessOrEqual(t, len(deposits), 1)
		mints, err := ExtractTokensMinted(logs)
		if err != nil {
			require.Nil(t, mints)
		}
		require.LessOrEqual(t, len(mints), 1)
		burns, err := ExtractTokensBurned(logs)
		if err != nil {
			require.Nil(t, burns)
		}
		require.LessOrEqual(t, len(burns), 1)
	})
}
