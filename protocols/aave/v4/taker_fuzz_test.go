package v4

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// go test -run '^$' -fuzz '^FuzzDecodeTakerResultsNeverPanic$' -fuzztime=10s ./protocols/aave/v4
func FuzzDecodeTakerResultsNeverPanic(f *testing.F) {
	f.Add(make([]byte, 64))
	f.Add(append(make([]byte, 32), 0xff))
	f.Add([]byte{0x01})

	f.Fuzz(func(t *testing.T, data []byte) {
		for _, decode := range []func([]byte) (*ActionResult, error){DecodeWithdrawOnBehalfOf, DecodeBorrowOnBehalfOf} {
			out, err := decode(data)
			if err == nil {
				require.GreaterOrEqual(t, len(data), 64)
				require.Zero(t, new(big.Int).SetBytes(data[:32]).Cmp(out.Shares))
				require.Zero(t, new(big.Int).SetBytes(data[32:64]).Cmp(out.Amount))
			}
		}
		for _, decode := range []func([]byte) (*big.Int, error){DecodeWithdrawAllowance, DecodeBorrowAllowance} {
			out, err := decode(data)
			if err == nil {
				require.GreaterOrEqual(t, len(data), 32)
				require.Zero(t, new(big.Int).SetBytes(data[:32]).Cmp(out))
			}
		}
	})
}

// go test -run '^$' -fuzz '^FuzzEncodeTakerApproveRoundTrip$' -fuzztime=10s ./protocols/aave/v4
func FuzzEncodeTakerApproveRoundTrip(f *testing.F) {
	f.Add(make([]byte, 20), []byte{}, []byte{0x83}, []byte{0x0f, 0x42, 0x40})
	f.Add([]byte{0x94, 0xe7}, []byte{0xff}, make([]byte, 20), []byte{})
	f.Add([]byte{0x01}, make([]byte, 33), []byte{}, make([]byte, 32))

	f.Fuzz(func(t *testing.T, who, id, spender, amount []byte) {
		spoke := types.NewAddressFromBytes(who)
		sp := types.NewAddressFromBytes(spender)
		reserveID := new(big.Int).SetBytes(id)
		value := new(big.Int).SetBytes(amount)

		data, err := EncodeApproveBorrow(spoke, reserveID, sp, value)
		if reserveID.BitLen() > 256 || value.BitLen() > 256 {
			require.ErrorIs(t, err, abi.ErrIntegerOutOfRange)
			return
		}
		require.NoError(t, err)
		require.Len(t, data, 132)
		sel := approveBorrowFn.Selector()
		require.Equal(t, sel[:], data[:4])

		vals, err := approveBorrowFn.DecodeCall(data)
		require.NoError(t, err)
		require.True(t, spoke.Equal(vals[0].(*types.Address)))
		require.Zero(t, reserveID.Cmp(vals[1].(*big.Int)))
		require.True(t, sp.Equal(vals[2].(*types.Address)))
		require.Zero(t, value.Cmp(vals[3].(*big.Int)))
	})
}
