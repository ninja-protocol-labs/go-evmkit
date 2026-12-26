package v4

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// go test -run '^$' -fuzz '^FuzzDecodeHubTuplesNeverPanic$' -fuzztime=10s ./protocols/aave/v4
func FuzzDecodeHubTuplesNeverPanic(f *testing.F) {
	f.Add(make([]byte, 544))
	f.Add(make([]byte, 320))
	f.Add(append(make([]byte, 64), 0xff))
	f.Add([]byte{0x01})

	f.Fuzz(func(t *testing.T, data []byte) {
		asset, err := DecodeGetAsset(data)
		if err == nil {
			require.GreaterOrEqual(t, len(data), 544)
			require.Equal(t, data[95], asset.Decimals)
			require.Equal(t, data[5*32]&0x80 != 0, asset.PremiumOffsetRay.Sign() < 0)
			require.Zero(t, new(big.Int).SetBytes(data[:32]).Cmp(asset.Liquidity))
		}
		spoke, err := DecodeGetSpoke(data)
		if err == nil {
			require.GreaterOrEqual(t, len(data), 320)
			require.Equal(t, data[2*32]&0x80 != 0, spoke.PremiumOffsetRay.Sign() < 0)
			require.Equal(t, data[7*32+31] == 1, spoke.Active)
			require.LessOrEqual(t, spoke.AddCap.BitLen(), 40)
		}
		config, err := DecodeGetSpokeConfig(data)
		if err == nil {
			require.GreaterOrEqual(t, len(data), 160)
			require.LessOrEqual(t, config.RiskPremiumThreshold.BitLen(), 24)
		}
		premium, err := DecodeGetAssetPremiumData(data)
		if err == nil {
			require.GreaterOrEqual(t, len(data), 64)
			require.Equal(t, data[32]&0x80 != 0, premium.OffsetRay.Sign() < 0)
		}
		uad, err := DecodeGetAssetUnderlyingAndDecimals(data)
		if err == nil {
			require.GreaterOrEqual(t, len(data), 64)
			require.Equal(t, data[63], uad.Decimals)
		}
		_, _ = DecodeGetAssetConfig(data)
		_, _ = DecodeGetSpokeOwed(data)
		_, _ = DecodeMaxAllowedSpokeCap(data)
		_, _ = DecodeMaxRiskPremiumThreshold(data)
		_, _ = DecodeIsSpokeListed(data)
	})
}

// go test -run '^$' -fuzz '^FuzzEncodeHubSpokeRoundTrip$' -fuzztime=10s ./protocols/aave/v4
func FuzzEncodeHubSpokeRoundTrip(f *testing.F) {
	f.Add([]byte{0x07}, make([]byte, 20), []byte{0x0f, 0x42, 0x40})
	f.Add([]byte{}, []byte{0x94, 0xe7}, []byte{0xff})
	f.Add(make([]byte, 33), []byte{0x01}, make([]byte, 32))

	f.Fuzz(func(t *testing.T, id, who, amount []byte) {
		assetID := new(big.Int).SetBytes(id)
		value := new(big.Int).SetBytes(amount)
		spoke := types.NewAddressFromBytes(who)

		data, err := EncodeGetSpokeOwed(assetID, spoke)
		if len(id) > 32 && assetID.BitLen() > 256 {
			require.ErrorIs(t, err, abi.ErrIntegerOutOfRange)
		} else {
			require.NoError(t, err)
			require.Len(t, data, 68)
			sel := getSpokeOwedFn.Selector()
			require.Equal(t, sel[:], data[:4])
			vals, err := getSpokeOwedFn.DecodeCall(data)
			require.NoError(t, err)
			require.Zero(t, assetID.Cmp(vals[0].(*big.Int)))
			require.True(t, spoke.Equal(vals[1].(*types.Address)))
		}

		data, err = EncodePreviewRemoveByShares(assetID, value)
		if len(id) > 32 && assetID.BitLen() > 256 || len(amount) > 32 && value.BitLen() > 256 {
			require.ErrorIs(t, err, abi.ErrIntegerOutOfRange)
			return
		}
		require.NoError(t, err)
		require.Len(t, data, 68)
		vals, err := previewRemoveBySharesFn.DecodeCall(data)
		require.NoError(t, err)
		require.Zero(t, assetID.Cmp(vals[0].(*big.Int)))
		require.Zero(t, value.Cmp(vals[1].(*big.Int)))
	})
}
