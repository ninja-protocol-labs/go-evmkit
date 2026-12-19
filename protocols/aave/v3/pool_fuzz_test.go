package v3

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// go test -run '^$' -fuzz '^FuzzPoolEncodeBorrowRoundTrip$' -fuzztime=10s ./protocols/aave/v3
func FuzzPoolEncodeBorrowRoundTrip(f *testing.F) {
	f.Add(make([]byte, 20), []byte{0x01}, uint8(2), uint16(0), make([]byte, 20))
	f.Add([]byte{0x42}, make([]byte, 32), uint8(1), uint16(65535), []byte{0xff})

	f.Fuzz(func(t *testing.T, assetRaw, amountRaw []byte, mode uint8, referral uint16, onBehalfRaw []byte) {
		if len(amountRaw) > 32 {
			amountRaw = amountRaw[len(amountRaw)-32:]
		}
		asset := types.NewAddressFromBytes(assetRaw)
		onBehalfOf := types.NewAddressFromBytes(onBehalfRaw)
		amount := new(big.Int).SetBytes(amountRaw)

		data, err := EncodeBorrow(asset, amount, InterestRateMode(mode), referral, onBehalfOf)
		require.NoError(t, err)
		sel := borrowFn.Selector()
		require.Equal(t, sel[:], data[:4])

		vals, err := borrowFn.DecodeCall(data)
		require.NoError(t, err)
		require.True(t, vals[0].(*types.Address).Equal(asset))
		require.Zero(t, amount.Cmp(vals[1].(*big.Int)))
		require.Equal(t, uint64(mode), vals[2].(*big.Int).Uint64())
		require.Equal(t, referral, vals[3].(uint16))
		require.True(t, vals[4].(*types.Address).Equal(onBehalfOf))
	})
}

// go test -run '^$' -fuzz '^FuzzPoolDecodeErrorNeverPanics$' -fuzztime=10s ./protocols/aave/v3
func FuzzPoolDecodeErrorNeverPanics(f *testing.F) {
	f.Add([]byte{0x2c, 0x52, 0x11, 0xc6})
	f.Add([]byte{0xd2, 0xf9, 0x3f, 0x12, 0x00})
	f.Add([]byte{0x08, 0xc3, 0x79, 0xa0})
	f.Add([]byte{})

	f.Fuzz(func(t *testing.T, data []byte) {
		require.Error(t, DecodeError(data))
	})
}

// go test -run '^$' -fuzz '^FuzzPoolDecodeGetReserveDataNeverPanics$' -fuzztime=10s ./protocols/aave/v3
func FuzzPoolDecodeGetReserveDataNeverPanics(f *testing.F) {
	f.Add(make([]byte, 480))
	f.Add(make([]byte, 479))
	f.Add([]byte{0x01})

	f.Fuzz(func(t *testing.T, data []byte) {
		d, err := DecodeGetReserveData(data)
		if err != nil {
			require.Nil(t, d)
			return
		}
		require.NotNil(t, d.Configuration)
		require.NotNil(t, d.ATokenAddress)
	})
}

// go test -run '^$' -fuzz '^FuzzPoolDecodeGetReservesListNeverPanics$' -fuzztime=10s ./protocols/aave/v3
func FuzzPoolDecodeGetReservesListNeverPanics(f *testing.F) {
	f.Add(append(append(make([]byte, 31), 0x20), make([]byte, 32)...))
	f.Add([]byte{0x01})

	f.Fuzz(func(t *testing.T, data []byte) {
		list, err := DecodeGetReservesList(data)
		if err != nil {
			require.Nil(t, list)
			return
		}
		for i := range list {
			require.NotNil(t, list[i])
		}
	})
}

// go test -run '^$' -fuzz '^FuzzPoolSupplyRequestValidate$' -fuzztime=10s ./protocols/aave/v3
func FuzzPoolSupplyRequestValidate(f *testing.F) {
	f.Add([]byte{0x01}, false)
	f.Add(make([]byte, 33), true)

	f.Fuzz(func(t *testing.T, amountRaw []byte, negative bool) {
		weth := types.MustNewAddressFromHex("0x4200000000000000000000000000000000000006")
		amount := new(big.Int).SetBytes(amountRaw)
		if negative {
			amount.Neg(amount)
		}

		err := NewSupplyRequest(weth, weth, amount, weth, 0).Validate()
		switch {
		case amount.Sign() < 0:
			require.EqualError(t, err, "invalid request: amount is negative")
		case amount.Sign() == 0:
			require.ErrorIs(t, err, ErrInvalidAmount)
			require.EqualError(t, err, "invalid request: invalid amount: amount is zero")
		case amount.BitLen() > 256:
			require.EqualError(t, err, "invalid request: amount exceeds uint256")
		default:
			require.NoError(t, err)
			_, err = EncodeSupply(weth, amount, weth, 0)
			require.NoError(t, err)
		}
	})
}
