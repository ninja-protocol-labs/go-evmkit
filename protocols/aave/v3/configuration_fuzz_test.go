package v3

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"
)

// go test -run '^$' -fuzz '^FuzzReserveConfigurationFieldsRoundTrip$' -fuzztime=10s ./protocols/aave/v3
func FuzzReserveConfigurationFieldsRoundTrip(f *testing.F) {
	f.Add(uint16(8050), uint16(8300), uint16(10500), uint8(18), uint16(1500), uint64(1_400_000), uint64(1_800_000), uint16(1000), uint64(0xff))
	f.Add(uint16(0), uint16(0), uint16(0), uint8(0), uint16(0), uint64(0), uint64(0), uint16(0), uint64(0))
	f.Add(uint16(65535), uint16(65535), uint16(65535), uint8(255), uint16(65535), uint64(1<<36-1), uint64(1<<36-1), uint16(65535), uint64(1)<<63)

	f.Fuzz(func(t *testing.T, ltv, threshold, bonus uint16, decimals uint8, factor uint16, borrowCap, supplyCap uint64, fee uint16, flags uint64) {
		borrowCap &= 1<<36 - 1
		supplyCap &= 1<<36 - 1
		word := new(big.Int).SetUint64(uint64(ltv))
		word.Or(word, new(big.Int).Lsh(new(big.Int).SetUint64(uint64(threshold)), 16))
		word.Or(word, new(big.Int).Lsh(new(big.Int).SetUint64(uint64(bonus)), 32))
		word.Or(word, new(big.Int).Lsh(new(big.Int).SetUint64(uint64(decimals)), 48))
		word.Or(word, new(big.Int).Lsh(new(big.Int).SetUint64(flags&0xff), 56))
		word.Or(word, new(big.Int).Lsh(new(big.Int).SetUint64(uint64(factor)), 64))
		word.Or(word, new(big.Int).Lsh(new(big.Int).SetUint64(borrowCap), 80))
		word.Or(word, new(big.Int).Lsh(new(big.Int).SetUint64(supplyCap), 116))
		word.Or(word, new(big.Int).Lsh(new(big.Int).SetUint64(uint64(fee)), 152))
		word.Or(word, new(big.Int).Lsh(new(big.Int).SetUint64(flags>>8), 168))
		before := new(big.Int).Set(word)
		c := NewReserveConfiguration(word)
		parsed, err := ParseReserveConfiguration(word)
		require.NoError(t, err)
		require.Zero(t, parsed.Data.Cmp(c.Data))

		require.Equal(t, uint64(ltv), c.LTV().Uint64())
		require.Equal(t, uint64(threshold), c.LiquidationThreshold().Uint64())
		require.Equal(t, uint64(bonus), c.LiquidationBonus().Uint64())
		require.Equal(t, uint64(decimals), c.Decimals().Uint64())
		require.Equal(t, flags&1 == 1, c.IsActive())
		require.Equal(t, flags>>1&1 == 1, c.IsFrozen())
		require.Equal(t, flags>>2&1 == 1, c.IsBorrowingEnabled())
		require.Equal(t, flags>>3&1 == 1, c.IsStableRateBorrowingEnabled())
		require.Equal(t, flags>>4&1 == 1, c.IsPaused())
		require.Equal(t, flags>>5&1 == 1, c.IsBorrowableInIsolation())
		require.Equal(t, flags>>6&1 == 1, c.IsSiloedBorrowing())
		require.Equal(t, flags>>7&1 == 1, c.IsFlashLoanEnabled())
		require.Equal(t, uint64(factor), c.ReserveFactor().Uint64())
		require.Equal(t, borrowCap, c.BorrowCap().Uint64())
		require.Equal(t, supplyCap, c.SupplyCap().Uint64())
		require.Equal(t, uint64(fee), c.LiquidationProtocolFee().Uint64())
		require.Equal(t, flags>>8&0xff, c.EModeCategory().Uint64())
		require.Equal(t, flags>>16&(1<<36-1), c.UnbackedMintCap().Uint64())
		require.Equal(t, flags>>52, c.DebtCeiling().Uint64())
		require.Zero(t, c.Data.Cmp(before))
	})
}

// go test -run '^$' -fuzz '^FuzzUserConfigurationBits$' -fuzztime=10s ./protocols/aave/v3
func FuzzUserConfigurationBits(f *testing.F) {
	f.Add([]byte{0x09})
	f.Add(make([]byte, 32))
	f.Add([]byte{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff})

	f.Fuzz(func(t *testing.T, raw []byte) {
		if len(raw) > 32 {
			raw = raw[:32]
		}
		word := new(big.Int).SetBytes(raw)
		u := NewUserConfiguration(word)

		borrowed, collateral := u.BorrowedReserveIDs(), u.CollateralReserveIDs()
		require.Equal(t, word.Sign() == 0, u.IsEmpty())
		require.Equal(t, u.IsEmpty(), len(borrowed) == 0 && len(collateral) == 0)
		rebuilt := new(big.Int)
		for _, id := range borrowed {
			ok, err := u.IsBorrowing(id)
			require.NoError(t, err)
			require.True(t, ok)
			rebuilt.SetBit(rebuilt, 2*int(id), 1)
		}
		for _, id := range collateral {
			ok, err := u.IsUsingAsCollateral(id)
			require.NoError(t, err)
			require.True(t, ok)
			rebuilt.SetBit(rebuilt, 2*int(id)+1, 1)
		}
		require.Zero(t, rebuilt.Cmp(word))
		_, err := u.IsBorrowing(MaxReservesCount)
		require.ErrorIs(t, err, ErrInvalidReserveIndex)
	})
}
