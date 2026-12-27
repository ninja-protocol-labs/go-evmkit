package vrf

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
)

// go test -run '^$' -fuzz '^FuzzDecodeWrapperGetConfigNeverPanic$' -fuzztime=10s ./protocols/chainlink/vrf
func FuzzDecodeWrapperGetConfigNeverPanic(f *testing.F) {
	seed, err := abi.Pack(wrapperGetConfigFn.Outputs(), big.NewInt(-1), uint32(2), uint32(3), uint32(4), uint32(5), uint32(6), uint32(7), uint16(8), uint8(9), uint8(10), make([]byte, 32), uint8(11))
	require.NoError(f, err)
	f.Add(seed)
	f.Add(seed[:300])
	f.Add(make([]byte, 384))

	f.Fuzz(func(t *testing.T, data []byte) {
		cfg, err := DecodeWrapperGetConfig(data)
		if err != nil {
			return
		}
		require.GreaterOrEqual(t, len(data), 384)
		again, err := abi.Pack(wrapperGetConfigFn.Outputs(), cfg.FallbackWeiPerUnitLink, cfg.StalenessSeconds, cfg.FulfillmentFlatFeeNativePPM, cfg.FulfillmentFlatFeeLinkDiscountPPM, cfg.WrapperGasOverhead, cfg.CoordinatorGasOverheadNative, cfg.CoordinatorGasOverheadLink, cfg.CoordinatorGasOverheadPerWord, cfg.WrapperNativePremiumPercentage, cfg.WrapperLinkPremiumPercentage, cfg.KeyHash.Bytes(), cfg.MaxNumWords)
		require.NoError(t, err)
		require.Equal(t, data[:384], again)
	})
}

// go test -run '^$' -fuzz '^FuzzEncodeWrapperLinkRequestRoundTrip$' -fuzztime=10s ./protocols/chainlink/vrf
func FuzzEncodeWrapperLinkRequestRoundTrip(f *testing.F) {
	f.Add(uint32(200_000), uint16(3), uint32(2), EncodeExtraArgsV1(false))
	f.Add(uint32(0), uint16(0), uint32(0), []byte{})
	f.Add(uint32(1<<32-1), uint16(1<<16-1), uint32(1<<32-1), make([]byte, 100))

	f.Fuzz(func(t *testing.T, gasLimit uint32, confirmations uint16, numWords uint32, extraArgs []byte) {
		data, err := EncodeWrapperLinkRequest(gasLimit, confirmations, numWords, extraArgs)
		require.NoError(t, err)
		require.Zero(t, len(data)%32)

		vals, err := abi.Unpack(wrapperLinkRequestTypes, data)
		require.NoError(t, err)
		require.Equal(t, gasLimit, vals[0].(uint32))
		require.Equal(t, confirmations, vals[1].(uint16))
		require.Equal(t, numWords, vals[2].(uint32))
		require.Equal(t, extraArgs, vals[3].([]byte))
	})
}
