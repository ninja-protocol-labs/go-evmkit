package v4

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// go test -run '^$' -fuzz '^FuzzDecodeGiverResultsNeverPanic$' -fuzztime=10s ./protocols/aave/v4
func FuzzDecodeGiverResultsNeverPanic(f *testing.F) {
	f.Add(make([]byte, 64))
	f.Add(append(make([]byte, 32), 0xff))
	f.Add([]byte{0x01})

	f.Fuzz(func(t *testing.T, data []byte) {
		for _, decode := range []func([]byte) (*ActionResult, error){DecodeSupplyOnBehalfOf, DecodeRepayOnBehalfOf} {
			out, err := decode(data)
			if err == nil {
				require.GreaterOrEqual(t, len(data), 64)
				require.Zero(t, new(big.Int).SetBytes(data[:32]).Cmp(out.Shares))
				require.Zero(t, new(big.Int).SetBytes(data[32:64]).Cmp(out.Amount))
			}
		}
	})
}

// go test -run '^$' -fuzz '^FuzzEncodeGiverActionRoundTrip$' -fuzztime=10s ./protocols/aave/v4
func FuzzEncodeGiverActionRoundTrip(f *testing.F) {
	f.Add(make([]byte, 20), []byte{}, []byte{0x0f, 0x42, 0x40}, []byte{0x83})
	f.Add([]byte{0x94, 0xe7}, []byte{0xff}, []byte{0x01}, make([]byte, 20))
	f.Add([]byte{0x01}, make([]byte, 33), make([]byte, 32), []byte{})

	f.Fuzz(func(t *testing.T, who, id, amount, behalf []byte) {
		spoke := types.NewAddressFromBytes(who)
		user := types.NewAddressFromBytes(behalf)
		reserveID := new(big.Int).SetBytes(id)
		value := new(big.Int).SetBytes(amount)

		data, err := EncodeSupplyOnBehalfOf(spoke, reserveID, value, user)
		if reserveID.BitLen() > 256 || value.BitLen() > 256 {
			require.ErrorIs(t, err, abi.ErrIntegerOutOfRange)
			return
		}
		require.NoError(t, err)
		require.Len(t, data, 132)
		sel := supplyOnBehalfOfFn.Selector()
		require.Equal(t, sel[:], data[:4])

		vals, err := supplyOnBehalfOfFn.DecodeCall(data)
		require.NoError(t, err)
		require.True(t, spoke.Equal(vals[0].(*types.Address)))
		require.Zero(t, reserveID.Cmp(vals[1].(*big.Int)))
		require.Zero(t, value.Cmp(vals[2].(*big.Int)))
		require.True(t, user.Equal(vals[3].(*types.Address)))
	})
}
