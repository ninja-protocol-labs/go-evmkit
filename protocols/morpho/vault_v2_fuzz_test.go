package morpho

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

// go test -run '^$' -fuzz '^FuzzForceDeallocateRoundTrip$' -fuzztime=10s ./protocols/morpho
func FuzzForceDeallocateRoundTrip(f *testing.F) {
	f.Add([]byte{0x11}, []byte{0xde, 0xad}, []byte{0x05}, []byte{0x22}, false)
	f.Add(make([]byte, 20), make([]byte, 200), make([]byte, 33), make([]byte, 20), true)
	f.Add([]byte{}, []byte{}, []byte{}, []byte{}, false)

	f.Fuzz(func(t *testing.T, adapterRaw, data, assetsRaw, onBehalfRaw []byte, negative bool) {
		if len(adapterRaw) > 20 {
			adapterRaw = adapterRaw[:20]
		}
		if len(onBehalfRaw) > 20 {
			onBehalfRaw = onBehalfRaw[:20]
		}
		if len(assetsRaw) > 40 {
			assetsRaw = assetsRaw[:40]
		}
		vault := types.MustNewAddressFromHex("0xBEEF01735c132Ada46AA9aA4c54623cAA92A64CB")
		adapter := types.NewAddressFromBytes(adapterRaw)
		onBehalf := types.NewAddressFromBytes(onBehalfRaw)
		assets := new(big.Int).SetBytes(assetsRaw)
		if negative {
			assets.Neg(assets)
		}

		err := NewForceDeallocateRequest(vault, adapter, data, assets, onBehalf).Validate()
		if assets.Sign() < 0 || assets.BitLen() > 256 || onBehalf.IsZero() {
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			return
		}
		require.NoError(t, err)

		calldata, err := EncodeVaultV2ForceDeallocate(adapter, data, assets, onBehalf)
		require.NoError(t, err)
		vals, err := forceDeallocateV2Fn.DecodeCall(calldata)
		require.NoError(t, err)
		require.True(t, adapter.Equal(vals[0].(*types.Address)))
		require.Equal(t, append([]byte{}, data...), append([]byte{}, vals[1].([]byte)...))
		require.Zero(t, assets.Cmp(vals[2].(*big.Int)))
		require.True(t, onBehalf.Equal(vals[3].(*types.Address)))

		multicall, err := EncodeVaultV2Multicall([][]byte{calldata, calldata})
		require.NoError(t, err)
		calls, err := multicallV2Fn.DecodeCall(multicall)
		require.NoError(t, err)
		require.Len(t, calls[0].([]any), 2)
		require.Equal(t, calldata, calls[0].([]any)[1].([]byte))
	})
}

// go test -run '^$' -fuzz '^FuzzVaultV2DecodersNeverPanic$' -fuzztime=10s ./protocols/morpho
func FuzzVaultV2DecodersNeverPanic(f *testing.F) {
	f.Add([]byte{})
	f.Add(make([]byte, 32))
	f.Add(make([]byte, 96))
	f.Add([]byte{0x51, 0x5b, 0x7c, 0xd9})

	f.Fuzz(func(t *testing.T, data []byte) {
		_, _ = DecodeVaultV2Owner(data)
		_, _ = DecodeVaultV2StoredTotalAssets(data)
		_, _ = DecodeVaultV2MaxRate(data)
		_, _ = DecodeVaultV2LiquidityData(data)
		_, _ = DecodeVaultV2CanSendAssets(data)
		_, _ = DecodeVaultV2AccrueInterestView(data)
		err := DecodeError(data)
		require.Error(t, err)
		if len(data) >= 4 && !errors.Is(err, ErrUnknown) {
			require.Contains(t, revertErrors, abi.Selector(data[:4]))
		}
		_, _ = ExtractForceDeallocate([]core.Log{{Topics: []types.Hash{}, Data: data}})
		_, _ = ExtractAccrueInterest([]core.Log{{Data: data}})
	})
}
