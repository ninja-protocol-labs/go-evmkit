package v4

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// go test -run '^$' -fuzz '^FuzzDecodeGatewayResultsNeverPanic$' -fuzztime=10s ./protocols/aave/v4
func FuzzDecodeGatewayResultsNeverPanic(f *testing.F) {
	f.Add(make([]byte, 64))
	f.Add(append(make([]byte, 32), 0xff))
	f.Add([]byte{0x01})

	f.Fuzz(func(t *testing.T, data []byte) {
		for _, decode := range []func([]byte) (*ActionResult, error){DecodeSupplyNative, DecodeSupplyAsCollateralNative, DecodeWithdrawNative, DecodeBorrowNative, DecodeRepayNative} {
			out, err := decode(data)
			if err == nil {
				require.GreaterOrEqual(t, len(data), 64)
				require.Zero(t, new(big.Int).SetBytes(data[:32]).Cmp(out.Shares))
				require.Zero(t, new(big.Int).SetBytes(data[32:64]).Cmp(out.Amount))
			}
		}
		wrapper, err := DecodeNativeTokenWrapper(data)
		if err == nil {
			require.GreaterOrEqual(t, len(data), 32)
			require.Equal(t, data[12:32], wrapper.Bytes())
		}
		_, _ = DecodeRescueGuardian(data)
		registered, err := DecodeIsSpokeRegistered(data)
		if err == nil {
			require.Equal(t, data[31] == 1, registered)
		}
	})
}

// go test -run '^$' -fuzz '^FuzzEncodeGatewayActionRoundTrip$' -fuzztime=10s ./protocols/aave/v4
func FuzzEncodeGatewayActionRoundTrip(f *testing.F) {
	f.Add(make([]byte, 20), []byte{}, []byte{0x07, 0x1a, 0xfd, 0x49, 0x8d, 0x00, 0x00})
	f.Add([]byte{0x94, 0xe7}, []byte{0xff}, []byte{0x01})
	f.Add([]byte{0x01}, make([]byte, 33), make([]byte, 32))

	f.Fuzz(func(t *testing.T, who, id, amount []byte) {
		spoke := types.NewAddressFromBytes(who)
		reserveID := new(big.Int).SetBytes(id)
		value := new(big.Int).SetBytes(amount)

		data, err := EncodeRepayNative(spoke, reserveID, value)
		if reserveID.BitLen() > 256 || value.BitLen() > 256 {
			require.ErrorIs(t, err, abi.ErrIntegerOutOfRange)
			return
		}
		require.NoError(t, err)
		require.Len(t, data, 100)
		sel := repayNativeFn.Selector()
		require.Equal(t, sel[:], data[:4])

		vals, err := repayNativeFn.DecodeCall(data)
		require.NoError(t, err)
		require.True(t, spoke.Equal(vals[0].(*types.Address)))
		require.Zero(t, reserveID.Cmp(vals[1].(*big.Int)))
		require.Zero(t, value.Cmp(vals[2].(*big.Int)))
	})
}
