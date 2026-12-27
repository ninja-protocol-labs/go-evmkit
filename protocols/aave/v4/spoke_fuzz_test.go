package v4

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// go test -run '^$' -fuzz '^FuzzDecodeSpokeTuplesNeverPanic$' -fuzztime=10s ./protocols/aave/v4
func FuzzDecodeSpokeTuplesNeverPanic(f *testing.F) {
	f.Add(make([]byte, 224))
	f.Add(append(make([]byte, 64), 0xff))
	f.Add([]byte{0x01})
	seed := make([]byte, 224)
	seed[127], seed[191] = 0x30, 0x03
	f.Add(seed)

	f.Fuzz(func(t *testing.T, data []byte) {
		reserve, err := DecodeGetReserve(data)
		if err == nil {
			require.GreaterOrEqual(t, len(data), 224)
			require.Equal(t, data[127], reserve.Decimals)
			require.Equal(t, data[191], reserve.Flags)
		}
		position, err := DecodeGetUserPosition(data)
		if err == nil {
			require.GreaterOrEqual(t, len(data), 160)
			require.Equal(t, data[64]&0x80 != 0, position.PremiumOffsetRay.Sign() < 0)
		}
		account, err := DecodeGetUserAccountData(data)
		if err == nil {
			require.GreaterOrEqual(t, len(data), 224)
			require.Zero(t, new(big.Int).SetBytes(data[64:96]).Cmp(account.HealthFactor))
		}
		config, err := DecodeGetReserveConfig(data)
		if err == nil {
			require.GreaterOrEqual(t, len(data), 160)
			require.Equal(t, data[63] == 1, config.Paused)
		}
		_, _ = DecodeGetDynamicReserveConfig(data)
		_, _ = DecodeGetLiquidationConfig(data)
		_, _ = DecodeGetUserDebt(data)
		_, _ = DecodeGetUserReserveStatus(data)
		result, err := DecodeRepay(data)
		if err == nil {
			require.GreaterOrEqual(t, len(data), 64)
			require.Zero(t, new(big.Int).SetBytes(data[:32]).Cmp(result.Shares))
		}
	})
}

// go test -run '^$' -fuzz '^FuzzEncodeSpokeActionRoundTrip$' -fuzztime=10s ./protocols/aave/v4
func FuzzEncodeSpokeActionRoundTrip(f *testing.F) {
	f.Add([]byte{0x07}, []byte{0x0f, 0x42, 0x40}, make([]byte, 20))
	f.Add([]byte{}, []byte{0xff}, []byte{0x83, 0x3e})
	f.Add(make([]byte, 33), make([]byte, 32), []byte{0x01})

	f.Fuzz(func(t *testing.T, id, amount, who []byte) {
		reserveID := new(big.Int).SetBytes(id)
		value := new(big.Int).SetBytes(amount)
		user := types.NewAddressFromBytes(who)

		data, err := EncodeBorrow(reserveID, value, user)
		if len(id) > 32 && reserveID.BitLen() > 256 || len(amount) > 32 && value.BitLen() > 256 {
			require.ErrorIs(t, err, abi.ErrIntegerOutOfRange)
			return
		}
		require.NoError(t, err)
		require.Len(t, data, 100)
		sel := borrowFn.Selector()
		require.Equal(t, sel[:], data[:4])

		vals, err := borrowFn.DecodeCall(data)
		require.NoError(t, err)
		require.Zero(t, reserveID.Cmp(vals[0].(*big.Int)))
		require.Zero(t, value.Cmp(vals[1].(*big.Int)))
		require.True(t, user.Equal(vals[2].(*types.Address)))
	})
}
