package v3

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// go test -run '^$' -fuzz '^FuzzDecodeTokenDataListNeverPanics$' -fuzztime=10s ./protocols/aave/v3
func FuzzDecodeTokenDataListNeverPanics(f *testing.F) {
	f.Add(make([]byte, 64))
	f.Add(append(append(make([]byte, 31), 0x20), make([]byte, 32)...))
	f.Add([]byte{0x01})

	f.Fuzz(func(t *testing.T, data []byte) {
		for _, decode := range []func([]byte) ([]TokenData, error){DecodeGetAllReservesTokens, DecodeGetAllATokens} {
			got, err := decode(data)
			if err != nil {
				require.Nil(t, got)
				continue
			}
			require.Equal(t, append(make([]byte, 31), 0x20), data[:32])
			for _, token := range got {
				require.NotNil(t, token.TokenAddress)
			}
		}
	})
}

// go test -run '^$' -fuzz '^FuzzDecodeProtocolDataProviderStructsNeverPanic$' -fuzztime=10s ./protocols/aave/v3
func FuzzDecodeProtocolDataProviderStructsNeverPanic(f *testing.F) {
	f.Add(make([]byte, 320))
	f.Add(make([]byte, 384))
	f.Add(make([]byte, 288))
	f.Add([]byte{0x01})

	f.Fuzz(func(t *testing.T, data []byte) {
		conf, err := DecodeGetReserveConfigurationData(data)
		if err == nil {
			require.NotNil(t, conf.LTV)
			require.GreaterOrEqual(t, len(data), 320)
		}
		caps, err := DecodeGetReserveCaps(data)
		if err == nil {
			require.NotNil(t, caps.SupplyCap)
		}
		reserve, err := DecodeProtocolGetReserveData(data)
		if err == nil {
			require.NotNil(t, reserve.LiquidityIndex)
			require.Less(t, reserve.LastUpdateTimestamp, uint64(1)<<40)
		}
		user, err := DecodeGetUserReserveData(data)
		if err == nil {
			require.NotNil(t, user.CurrentATokenBalance)
			require.Less(t, user.StableRateLastUpdated, uint64(1)<<40)
		}
		tokens, err := DecodeGetReserveTokensAddresses(data)
		if err == nil {
			require.NotNil(t, tokens.ATokenAddress)
		}
	})
}
